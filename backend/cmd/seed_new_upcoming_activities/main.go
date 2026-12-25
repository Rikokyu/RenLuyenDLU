package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type demoActivity struct {
	Code        string
	Title       string
	Category    string
	CategoryID  int64
	Description string
	Location    string
	TimeBegin   time.Time
	TimeEnd     time.Time
	Slot        int
	Files       []demoFile
}

type demoFile struct {
	Filename string
}

func main() {
	repoRoot, err := findRepoRoot()
	if err != nil {
		log.Fatal(err)
	}

	location, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		log.Fatal(err)
	}
	registerBegin := time.Date(2026, 12, 25, 9, 5, 0, 0, location)
	registerEnd := time.Date(2026, 12, 26, 12, 0, 0, 0, location)

	activities := []demoActivity{
		{
			Code:        "ACT22",
			Title:       "Chính sách tín dụng hỗ trợ sinh viên có hoàn cảnh khó khăn",
			Category:    "Kỹ năng",
			CategoryID:  3,
			Description: "Hướng dẫn triển khai chính sách tín dụng hỗ trợ sinh viên học đại học, cao đẳng và trung cấp chuyên nghiệp theo Quyết định 157/2007/QĐ-TTg.",
			Location:    "Phòng hội thảo A - Trường Đại học Đà Lạt",
			TimeBegin:   time.Date(2026, 12, 26, 13, 30, 0, 0, location),
			TimeEnd:     time.Date(2026, 12, 26, 16, 30, 0, 0, location),
			Slot:        100,
			Files:       []demoFile{{Filename: "0. 2256_HD-ĐHĐL_thuc hien chinh sach tin dung HSSV_15.12.2026.pdf"}},
		},
		{
			Code:        "ACT23",
			Title:       "Hội thảo phòng, chống HIV/AIDS và dịch bệnh",
			Category:    "Tình nguyện",
			CategoryID:  2,
			Description: "Thực hiện kế hoạch phòng chống dịch bệnh và HIV/AIDS năm 2026, tuyên truyền an toàn sức khỏe và tầm soát dịch bệnh cho sinh viên.",
			Location:    "Hội trường - Trường Đại học Đà Lạt",
			TimeBegin:   time.Date(2026, 12, 26, 13, 30, 0, 0, location),
			TimeEnd:     time.Date(2026, 12, 26, 16, 30, 0, 0, location),
			Slot:        200,
			Files:       []demoFile{{Filename: "2215_KH-ĐHĐL_ke hoach phong chong dich benh va HIV AIDS 2026.pdf"}},
		},
		{
			Code:        "ACT24",
			Title:       "Đăng ký xét học bổng Tập đoàn Sun Group năm học 2026-2027",
			Category:    "Học thuật",
			CategoryID:  1,
			Description: "Thông báo đăng ký xét học bổng Tập đoàn Sun Group cho sinh viên đại học chính quy khóa K47, K48, K49; giá trị học bổng 5.000.000 đồng/suất.",
			Location:    "Phòng Khoa Công nghệ Thông tin",
			TimeBegin:   time.Date(2026, 12, 26, 14, 0, 0, 0, location),
			TimeEnd:     time.Date(2026, 12, 26, 17, 0, 0, 0, location),
			Slot:        300,
			Files: []demoFile{
				{Filename: "2320_TB-ĐHĐL_SUNGROUP.pdf"},
				{Filename: "1. Mau Don xin_SUNGROUP.docx"},
				{Filename: "2. Mau Học bổng tài trợ_SUNGROUP.xlsx"},
			},
		},
		{
			Code:        "ACT25",
			Title:       "Thông báo khen thưởng sinh viên năm học 2025-2026",
			Category:    "Học thuật",
			CategoryID:  1,
			Description: "Thông báo danh sách và thủ tục khen thưởng sinh viên năm học 2025-2026 theo Quyết định 1519/QĐ-ĐHĐL.",
			Location:    "Hội trường - Trường Đại học Đà Lạt",
			TimeBegin:   time.Date(2026, 12, 26, 14, 30, 0, 0, location),
			TimeEnd:     time.Date(2026, 12, 26, 16, 30, 0, 0, location),
			Slot:        250,
			Files:       []demoFile{{Filename: "1519-QĐ-ĐHĐL_Khen thuong NH_2025-2026.pdf"}},
		},
	}

	db, err := openDatabase()
	if err != nil {
		log.Fatal(err)
	}

	for _, activity := range activities {
		var count int64
		if err := db.Table("activity").Where("activity_code = ?", activity.Code).Count(&count).Error; err != nil {
			log.Fatal(err)
		}
		if count > 0 {
			log.Fatalf("activity code %s already exists", activity.Code)
		}
	}

	minioClient, err := newMinIOClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	bucket := env("MINIO_BUCKET", "evidence")
	if err := ensureBucket(ctx, minioClient, bucket); err != nil {
		log.Fatal(err)
	}

	uploadedKeys := make([]string, 0)
	for _, activity := range activities {
		id := activityID(activity.Code)
		sourceDir := filepath.Join(repoRoot, "docs", "Mau_Hoat_Dong_demo", "Moi")
		for _, file := range activity.Files {
			sourcePath := filepath.Join(sourceDir, file.Filename)
			content, err := os.ReadFile(sourcePath)
			if err != nil {
				cleanupObjects(ctx, minioClient, bucket, uploadedKeys)
				log.Fatalf("read %q: %v", sourcePath, err)
			}
			if len(content) == 0 || len(content) > 20*1024*1024 {
				cleanupObjects(ctx, minioClient, bucket, uploadedKeys)
				log.Fatalf("source %q has unsupported size %d", sourcePath, len(content))
			}
			contentType, err := contentTypeFor(file.Filename)
			if err != nil {
				cleanupObjects(ctx, minioClient, bucket, uploadedKeys)
				log.Fatal(err)
			}
			objectKey := fmt.Sprintf("activities/%d/attachments/%s", id, strings.ReplaceAll(file.Filename, " ", "-"))
			if _, err := minioClient.PutObject(ctx, bucket, objectKey, bytes.NewReader(content), int64(len(content)),
				minio.PutObjectOptions{ContentType: contentType}); err != nil {
				cleanupObjects(ctx, minioClient, bucket, uploadedKeys)
				log.Fatalf("upload %q: %v", file.Filename, err)
			}
			uploadedKeys = append(uploadedKeys, objectKey)
		}
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		for _, activity := range activities {
			id := activityID(activity.Code)
			periodID := id
			sessionID := id

			if err := tx.Exec(`
				INSERT INTO activity (
					id, activity_code, title, timebegin, timeend, slot, detail, score, status, iduser,
					is_draft, requires_registration_approval, allow_class_evidence_approval,
					activity_category, participation_type, school_year_id, updated_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, 0, 1, 1, FALSE, FALSE, TRUE, ?, 'Tự nguyện', 4, CURRENT_TIMESTAMP)
				ON CONFLICT (id) DO NOTHING
			`, id, activity.Code, activity.Title, activity.TimeBegin, activity.TimeEnd, activity.Slot,
				activity.Description, activity.Category).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				INSERT INTO activities (
					id, activity_code, activity_name, category_id, organizing_unit_id,
					participation_mode, description, objectives, status, created_by,
					created_at, updated_at
				) VALUES (?, ?, ?, ?, 2, 'hybrid', ?, ?, 'published', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				ON CONFLICT (id) DO NOTHING
			`, id, activity.Code, activity.Title, activity.CategoryID, activity.Description,
				"Khuyến khích sinh viên tham gia và hoàn thành minh chứng trong thời gian quy định.").Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				INSERT INTO activity_period (
					id, activity_id, name, location, registration_begin, registration_end,
					time_begin, time_end, capacity, updated_at
				) VALUES (?, ?, 'Đợt duy nhất', ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
				ON CONFLICT (id) DO NOTHING
			`, periodID, id, activity.Location, registerBegin, registerEnd,
				activity.TimeBegin, activity.TimeEnd, activity.Slot).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				INSERT INTO activity_sessions (
					id, activity_id, session_name, academic_year, semester, capacity, location,
					specific_location, registration_start_at, registration_end_at, start_at, end_at,
					evidence_deadline_at, requires_evidence, status, created_at, updated_at
				) VALUES (?, ?, 'Đợt duy nhất', '2026-2027', 1, ?, ?, ?, ?, ?, ?, ?, ?, TRUE, 'published', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				ON CONFLICT (id) DO NOTHING
			`, sessionID, id, activity.Slot, activity.Location, activity.Location,
				registerBegin, registerEnd, activity.TimeBegin, activity.TimeEnd, activity.TimeEnd).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				INSERT INTO activity_period_class_allocation (period_id, class_id, capacity)
				SELECT ?, id, 100 FROM class WHERE status = 1
				ON CONFLICT (period_id, class_id) DO UPDATE SET capacity = EXCLUDED.capacity
			`, periodID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`
				INSERT INTO session_target_classes (session_id, class_id, capacity)
				SELECT ?, id, 100 FROM class WHERE status = 1
				ON CONFLICT (session_id, class_id) DO UPDATE SET capacity = EXCLUDED.capacity
			`, sessionID).Error; err != nil {
				return err
			}

			for _, file := range activity.Files {
				sourcePath := filepath.Join(repoRoot, "docs", "Mau_Hoat_Dong_demo", "Moi", file.Filename)
				content, err := os.ReadFile(sourcePath)
				if err != nil {
					return err
				}
				contentType, err := contentTypeFor(file.Filename)
				if err != nil {
					return err
				}
				objectKey := fmt.Sprintf("activities/%d/attachments/%s", id, strings.ReplaceAll(file.Filename, " ", "-"))
				if err := tx.Exec(`
					INSERT INTO activity_attachment (
						activity_id, created_by, filename, content_type, file_size, object_key, period_id, updated_at
					) VALUES (?, 1, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
					ON CONFLICT (object_key) DO NOTHING
				`, id, file.Filename, contentType, len(content), objectKey, periodID).Error; err != nil {
					return err
				}
				if err := tx.Exec(`
					INSERT INTO activity_attachments (
						activity_id, attachment_type, file_name, storage_key, mime_type,
						file_size, sort_order, uploaded_by, updated_at
					) VALUES (?, 'file', ?, ?, ?, ?, 0, 1, CURRENT_TIMESTAMP)
					ON CONFLICT (storage_key) DO NOTHING
				`, id, file.Filename, objectKey, contentType, len(content)).Error; err != nil {
					return err
				}
			}

		}
		return nil
	})
	if err != nil {
		cleanupObjects(ctx, minioClient, bucket, uploadedKeys)
		log.Fatal(err)
	}

	fmt.Printf("Seeded 4 upcoming activities ACT22-ACT25 for 2026-12-26.\n")
}

func activityID(code string) int64 {
	switch code {
	case "ACT22":
		return 22
	case "ACT23":
		return 23
	case "ACT24":
		return 24
	case "ACT25":
		return 25
	default:
		return 0
	}
}

func openDatabase() (*gorm.DB, error) {
	host := env("DB_HOST", "localhost")
	port := env("DB_PORT", "5434")
	user := env("DB_USER", "postgres")
	password := env("DB_PASSWORD", "postgres")
	name := env("DB_NAME", "renluyen_dlu")
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, name)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func newMinIOClient() (*minio.Client, error) {
	endpoint := env("MINIO_ENDPOINT", "localhost:9002")
	accessKey := env("MINIO_ACCESS_KEY", "minioadmin")
	secretKey := env("MINIO_SECRET_KEY", "minioadmin")
	useSSL := strings.EqualFold(env("MINIO_USE_SSL", "false"), "true")
	return minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
}

func ensureBucket(ctx context.Context, client *minio.Client, bucket string) error {
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	return client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
}

func cleanupObjects(ctx context.Context, client *minio.Client, bucket string, keys []string) {
	for _, key := range keys {
		_ = client.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{})
	}
}

func contentTypeFor(filename string) (string, error) {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".pdf":
		return "application/pdf", nil
	case ".doc":
		return "application/msword", nil
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document", nil
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
	default:
		contentType := mime.TypeByExtension(filepath.Ext(filename))
		if contentType == "" {
			return "", fmt.Errorf("unsupported file extension %q", filepath.Ext(filename))
		}
		return contentType, nil
	}
}

func findRepoRoot() (string, error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	repoRoot := filepath.Clean(filepath.Join(workingDir, ".."))
	if _, err := os.Stat(filepath.Join(repoRoot, "docs", "Mau_Hoat_Dong_demo", "Moi")); err != nil {
		return "", fmt.Errorf("run this command from the backend directory: %w", err)
	}
	return repoRoot, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
