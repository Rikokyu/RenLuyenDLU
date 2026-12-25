package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/service"
	"renluyen-dlu-backend/internal/storage"
)

type pendingEvidence struct {
	ID     int64 `gorm:"column:id"`
	UserID int64 `gorm:"column:user_id"`
}

func main() {
	db, err := openSeedDatabase()
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	store, err := openSeedStorage()
	if err != nil {
		log.Fatalf("create MinIO storage: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := store.EnsureBucket(ctx); err != nil {
		log.Fatalf("ensure MinIO bucket: %v", err)
	}

	repoRoot, err := findRepoRoot()
	if err != nil {
		log.Fatal(err)
	}
	imageDir := filepath.Join(repoRoot, "docs", "demo_evidence")
	firstImage, err := os.ReadFile(filepath.Join(imageDir, "demo-evidence-activity.png"))
	if err != nil {
		log.Fatalf("read demo evidence image: %v", err)
	}
	secondImage, err := os.ReadFile(filepath.Join(imageDir, "demo-evidence-teamwork.png"))
	if err != nil {
		log.Fatalf("read demo evidence image: %v", err)
	}

	var pending []pendingEvidence
	pendingQuery := db.WithContext(ctx).
		Table("evidence e").
		Select("e.id, s.iduser AS user_id").
		Joins("JOIN activity_registration ar ON ar.id = e.idacregis").
		Joins("JOIN student s ON s.id = ar.idstudent").
		Where("e.status = 0").
		Where("COALESCE(e.data, '') NOT LIKE 'data:image/%' AND COALESCE(e.data, '') NOT LIKE '%base64%'").
		Where("NOT EXISTS (SELECT 1 FROM evidence_upload eu WHERE eu.evidence_id = e.id)")
	if activityIDs := demoEvidenceActivityIDs(); len(activityIDs) > 0 {
		pendingQuery = pendingQuery.Where("ar.idactivity IN ?", activityIDs)
	}
	if err := pendingQuery.Order("e.id").Find(&pending).Error; err != nil {
		log.Fatalf("list pending evidence without uploaded images: %v", err)
	}

	attached := 0
	for _, evidence := range pending {
		if err := attachImages(ctx, db, store, evidence, firstImage, secondImage); err != nil {
			log.Fatalf("attach demo images to evidence %d: %v", evidence.ID, err)
		}
		attached++
	}
	fmt.Printf("Attached two clearly labeled demo images to %d pending evidence records.\n", attached)
}

func attachImages(
	ctx context.Context,
	db *gorm.DB,
	store storage.Storage,
	evidence pendingEvidence,
	firstImage []byte,
	secondImage []byte,
) error {
	firstKey := fmt.Sprintf("evidence/demo/pending-%d/image-1.png", evidence.ID)
	secondKey := fmt.Sprintf("evidence/demo/pending-%d/image-2.png", evidence.ID)
	if err := store.Put(ctx, firstKey, "image/png", firstImage); err != nil {
		return fmt.Errorf("upload first image: %w", err)
	}
	if err := store.Put(ctx, secondKey, "image/png", secondImage); err != nil {
		if cleanupErr := store.Delete(ctx, firstKey); cleanupErr != nil {
			return fmt.Errorf("upload second image: %w; cleanup first image: %v", err, cleanupErr)
		}
		return fmt.Errorf("upload second image: %w", err)
	}

	metadata, err := json.Marshal([]service.EvidenceImageMetadata{{
		Filename:  "demo-evidence-teamwork.png",
		MIME:      "image/png",
		SHA256:    checksum(secondImage),
		ObjectKey: secondKey,
	}})
	if err != nil {
		return cleanupDemoImages(ctx, store, firstKey, secondKey, err)
	}

	result := db.WithContext(ctx).Exec(`
		INSERT INTO evidence_upload
			(evidence_id, created_by, request_key, filename, mime_type, sha256, object_key, additional_images)
		VALUES (?, ?, ?, ?, 'image/png', ?, ?, CAST(? AS jsonb))
		ON CONFLICT (evidence_id) DO NOTHING
	`, evidence.ID, evidence.UserID, fmt.Sprintf("demo-evidence-%d", evidence.ID),
		"demo-evidence-activity.png", checksum(firstImage), firstKey, string(metadata))
	if result.Error != nil {
		return cleanupDemoImages(ctx, store, firstKey, secondKey, result.Error)
	}
	if result.RowsAffected == 0 {
		return cleanupDemoImages(ctx, store, firstKey, secondKey, fmt.Errorf("evidence already has an uploaded image"))
	}
	modern := db.WithContext(ctx).Exec(`
		INSERT INTO evidences (
			id, participation_id, submitted_by, storage_key, file_name, mime_type,
			file_size, sha256, status, submitted_at, updated_at
		)
		SELECT
			e.id,
			p.id,
			?,
			?,
			'demo-evidence-activity.png',
			'image/png',
			?,
			?,
			'pending',
			LOCALTIMESTAMP,
			LOCALTIMESTAMP
		FROM evidence e
		JOIN activity_registration ar ON ar.id=e.idacregis
		JOIN participations p ON p.registration_id=ar.id
		WHERE e.id=?
		ON CONFLICT (id) DO UPDATE SET
			participation_id=EXCLUDED.participation_id,
			submitted_by=EXCLUDED.submitted_by,
			storage_key=EXCLUDED.storage_key,
			file_name=EXCLUDED.file_name,
			mime_type=EXCLUDED.mime_type,
			file_size=EXCLUDED.file_size,
			sha256=EXCLUDED.sha256,
			status='pending',
			submitted_at=LOCALTIMESTAMP,
			updated_at=LOCALTIMESTAMP
	`, evidence.UserID, firstKey, len(firstImage), checksum(firstImage), evidence.ID)
	if modern.Error != nil {
		return cleanupDemoImages(ctx, store, firstKey, secondKey, modern.Error)
	}
	return nil
}

func demoEvidenceActivityIDs() []int64 {
	raw := strings.TrimSpace(os.Getenv("DEMO_EVIDENCE_ACTIVITY_IDS"))
	if raw == "" {
		return nil
	}
	ids := make([]int64, 0)
	for _, part := range strings.Split(raw, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func cleanupDemoImages(ctx context.Context, store storage.Storage, firstKey, secondKey string, cause error) error {
	var cleanupErrors []error
	if err := store.Delete(ctx, firstKey); err != nil {
		cleanupErrors = append(cleanupErrors, err)
	}
	if err := store.Delete(ctx, secondKey); err != nil {
		cleanupErrors = append(cleanupErrors, err)
	}
	if len(cleanupErrors) > 0 {
		return fmt.Errorf("%w; cleanup failed: %v", cause, cleanupErrors)
	}
	return cause
}

func checksum(content []byte) string {
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}

func findRepoRoot() (string, error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	repoRoot := filepath.Clean(filepath.Join(workingDir, ".."))
	if _, err := os.Stat(filepath.Join(repoRoot, "docs", "demo_evidence")); err != nil {
		return "", fmt.Errorf("run this command from the backend directory: %w", err)
	}
	return repoRoot, nil
}

func openSeedDatabase() (*gorm.DB, error) {
	host := env("DB_HOST", "localhost")
	port := env("DB_PORT", "5434")
	user := env("DB_USER", "postgres")
	password := env("DB_PASSWORD", "postgres")
	name := env("DB_NAME", "renluyen_dlu")
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, name)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func openSeedStorage() (*storage.MinIOStorage, error) {
	endpoint := env("MINIO_ENDPOINT", "localhost:9002")
	accessKey := env("MINIO_ACCESS_KEY", "minioadmin")
	secretKey := env("MINIO_SECRET_KEY", "minioadmin")
	bucket := env("MINIO_BUCKET", "evidence")
	useSSL := strings.EqualFold(env("MINIO_USE_SSL", "false"), "true")
	return storage.NewMinIOStorage(endpoint, accessKey, secretKey, bucket, useSSL)
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
