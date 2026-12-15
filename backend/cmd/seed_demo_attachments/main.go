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
)

type asset struct {
	activityID int
	marker     string
	exclude    string
	filename   string
	objectKey  string
}

var assets = []asset{
	{1, "A32- Le Khai giang", "", "Ke-hoach-le-khai-giang-2026.pdf", "activities/1/attachments/demo-act01-khai-giang.pdf"},
	{2, "2049-KH", "", "Ke-hoach-gap-mat-quoc-khanh-Lao.pdf", "activities/2/attachments/demo-act02-quoc-khanh-lao.pdf"},
	{3, "1513-", "(1)", "Ke-hoach-hoi-thao-sinh-vien-50-nam.pdf", "activities/3/attachments/demo-act03-hoi-thao-50-nam.pdf"},
	{4, "1762-", "", "Ke-hoach-ho-tro-le-ky-niem-50-nam.pdf", "activities/4/attachments/demo-act04-ky-niem-50-nam.pdf"},
	{5, "KH 1772", "", "Ke-hoach-ky-ket-Sun-Group.pdf", "activities/5/attachments/demo-act05-sun-group.pdf"},
	{6, "1576-KH", "", "Ke-hoach-phat-trien-nhan-tai-so.pdf", "activities/6/attachments/demo-act06-nhan-tai-so.pdf"},
	{7, "FPT Talent Assessment –", "", "FPT-Talent-Assessment.pdf", "activities/7/attachments/demo-act07-fpt-assessment.pdf"},
	{8, "KH 2153", "", "Ke-hoach-diem-hen-doanh-nhan.pdf", "activities/8/attachments/demo-act08-diem-hen-doanh-nhan.pdf"},
	{9, "TB Hoc bong TA", "", "Thong-bao-hoc-bong-TA-Development.pdf", "activities/9/attachments/demo-act09-hoc-bong-ta.pdf"},
	{10, "1840-TB", "", "Thong-bao-hoc-bong-ORION-DLU.pdf", "activities/10/attachments/demo-act10-hoc-bong-orion.pdf"},
	{11, "ThongBao-OlympicToan2027", "", "Thong-bao-Olympic-Toan-2027.pdf", "activities/11/attachments/demo-act11-olympic-toan.pdf"},
	{12, "tham gia Talent Assessment.pdf", "", "Huong-dan-tham-gia-Talent-Assessment.pdf", "activities/12/attachments/demo-act12-huong-dan-assessment.pdf"},
	{13, "Dang ky VDV tham gia", "", "Mau-dang-ky-van-dong-vien-hoi-thao.doc", "activities/13/attachments/demo-act13-dang-ky-van-dong-vien.doc"},
	{14, "[1]2026_Mau Don xin", "", "Mau-don-hoc-bong-TA-Development.docx", "activities/14/attachments/demo-act14-don-hoc-bong-ta.docx"},
	{15, "1. Mau Don xin_ORION-DLU", "", "Mau-don-hoc-bong-ORION-DLU.docx", "activities/15/attachments/demo-act15-don-hoc-bong-orion.docx"},
	{16, "Screenshot 2026-12-12 120039", "", "Screenshot-trien-khai-BHYT.png", "activities/16/attachments/demo-act16-bhyt.png"},
}

func main() {
	repoRoot, err := findRepoRoot()
	if err != nil {
		log.Fatal(err)
	}
	sourceDir := filepath.Join(repoRoot, "docs", "Mau_Hoat_Dong_demo")
	files, err := os.ReadDir(sourceDir)
	if err != nil {
		log.Fatalf("read demo activity directory: %v", err)
	}

	endpoint := env("MINIO_ENDPOINT", "localhost:9002")
	accessKey := env("MINIO_ACCESS_KEY", "minioadmin")
	secretKey := env("MINIO_SECRET_KEY", "minioadmin")
	bucket := env("MINIO_BUCKET", "evidence")
	useSSL := env("MINIO_USE_SSL", "false") == "true"

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalf("create MinIO client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		log.Fatalf("check MinIO bucket %q: %v", bucket, err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{Region: "us-east-1"}); err != nil {
			log.Fatalf("create MinIO bucket %q: %v", bucket, err)
		}
	}

	for _, item := range assets {
		source, err := findAsset(files, item)
		if err != nil {
			log.Fatal(err)
		}
		path := filepath.Join(sourceDir, source)
		content, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("read %q: %v", source, err)
		}
		if len(content) == 0 || len(content) > 20*1024*1024 {
			log.Fatalf("source %q has unsupported size %d", source, len(content))
		}
		contentType, err := contentTypeFor(source)
		if err != nil {
			log.Fatalf("cannot determine content type for %q", source)
		}
		if _, err := client.PutObject(
			ctx, bucket, item.objectKey, bytes.NewReader(content), int64(len(content)),
			minio.PutObjectOptions{ContentType: contentType},
		); err != nil {
			log.Fatalf("upload %q to %q: %v", source, item.objectKey, err)
		}
		info, err := client.StatObject(ctx, bucket, item.objectKey, minio.StatObjectOptions{})
		if err != nil {
			log.Fatalf("verify uploaded object %q: %v", item.objectKey, err)
		}
		if info.Size != int64(len(content)) {
			log.Fatalf("uploaded object %q has size %d, expected %d", item.objectKey, info.Size, len(content))
		}
		fmt.Printf("%s|%s|%s|%d|%s\n", fmt.Sprintf("ACT%02d", item.activityID), source, item.filename, len(content), contentType)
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
	case ".png":
		return "image/png", nil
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
		return "", fmt.Errorf("get working directory: %w", err)
	}
	repoRoot := filepath.Clean(filepath.Join(workingDir, ".."))
	if _, err := os.Stat(filepath.Join(repoRoot, "docs", "Mau_Hoat_Dong_demo")); err != nil {
		return "", fmt.Errorf("run this command from the backend directory: %w", err)
	}
	return repoRoot, nil
}

func findAsset(files []os.DirEntry, item asset) (string, error) {
	var matches []string
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		name := file.Name()
		if strings.Contains(name, item.marker) && (item.exclude == "" || !strings.Contains(name, item.exclude)) {
			matches = append(matches, name)
		}
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("expected one source matching %q for activity ACT%02d, found %d", item.marker, item.activityID, len(matches))
	}
	return matches[0], nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
