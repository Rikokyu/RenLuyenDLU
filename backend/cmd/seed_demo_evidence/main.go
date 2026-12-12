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
	"time"

	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/app"
	"renluyen-dlu-backend/internal/config"
	"renluyen-dlu-backend/internal/service"
	"renluyen-dlu-backend/internal/storage"
)

type pendingEvidence struct {
	ID     int64 `gorm:"column:id"`
	UserID int64 `gorm:"column:user_id"`
}

func main() {
	cfg := config.LoadConfig()
	db := app.InitDatabase(cfg)
	store, err := storage.NewMinIOStorage(
		cfg.MinIO.Endpoint,
		cfg.MinIO.AccessKey,
		cfg.MinIO.SecretKey,
		cfg.MinIO.Bucket,
		cfg.MinIO.UseSSL,
	)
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
	if err := db.WithContext(ctx).
		Table("evidence e").
		Select("e.id, s.iduser AS user_id").
		Joins("JOIN activity_registration ar ON ar.id = e.idacregis").
		Joins("JOIN student s ON s.id = ar.idstudent").
		Where("e.status = 0").
		Where("COALESCE(e.data, '') NOT LIKE 'data:image/%' AND COALESCE(e.data, '') NOT LIKE '%base64%'").
		Where("NOT EXISTS (SELECT 1 FROM evidence_upload eu WHERE eu.evidence_id = e.id)").
		Order("e.id").
		Find(&pending).Error; err != nil {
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
	return nil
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
