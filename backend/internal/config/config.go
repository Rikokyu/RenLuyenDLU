package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config chứa toàn bộ tham số cấu hình của ứng dụng
type Config struct {
	AppPort                   string
	AppEnv                    string
	DBHost                    string
	DBPort                    string
	DBUser                    string
	DBPass                    string
	DBName                    string
	DBSSLMode                 string
	DBMaxOpenConns            int
	JWTSecret                 string
	JWTExpireHours            int
	GoogleClientID            string
	ActivityIntegrationAPIKey string
	CORSAllowedOrigins        []string
	MinIO                     MinIOConfig
}

// LoadConfig đọc cấu hình từ .env hoặc môi trường Docker/OS
func LoadConfig() *Config {
	envFiles := []string{}
	if _, err := os.Stat(".env"); err == nil {
		envFiles = append(envFiles, ".env")
	}
	if _, err := os.Stat(filepath.Join("..", "docker-compose.yml")); err == nil {
		rootEnv := filepath.Join("..", ".env")
		if _, err := os.Stat(rootEnv); err == nil {
			envFiles = append(envFiles, rootEnv)
		}
	}
	if len(envFiles) == 0 {
		log.Println("Lưu ý: Không tìm thấy file .env, hệ thống sẽ sử dụng biến môi trường từ OS/Docker.")
	} else if err := godotenv.Load(envFiles...); err != nil {
		log.Printf("Không thể đọc cấu hình môi trường: %v", err)
	}

	jwtExpire, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))
	jwtSecret := getEnv("JWT_SECRET", "")
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET phải được cấu hình với ít nhất 32 ký tự.")
	}
	activityIntegrationAPIKey := getEnv("ACTIVITY_INTEGRATION_API_KEY", "")
	if activityIntegrationAPIKey != "" && len(activityIntegrationAPIKey) < 32 {
		log.Fatal("ACTIVITY_INTEGRATION_API_KEY phải có ít nhất 32 ký tự.")
	}
	corsAllowedOrigins := splitCommaSeparated(
		getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173"),
	)
	for _, origin := range corsAllowedOrigins {
		if origin == "*" {
			log.Fatal("CORS_ALLOWED_ORIGINS phải liệt kê origin cụ thể, không được dùng wildcard.")
		}
	}

	cfg := &Config{
		AppPort:                   getEnv("PORT", "8080"),
		AppEnv:                    getEnv("APP_ENV", "development"),
		DBHost:                    getEnv("DB_HOST", "localhost"),
		DBPort:                    getEnv("DB_PORT", "5432"),
		DBUser:                    getEnv("DB_USER", "postgres"),
		DBPass:                    getEnv("DB_PASSWORD", "postgres"),
		DBName:                    getEnv("DB_NAME", "renluyen_dlu"),
		DBSSLMode:                 getEnv("DB_SSLMODE", "disable"),
		DBMaxOpenConns:            getPositiveInt("DB_MAX_OPEN_CONNS", 50),
		JWTSecret:                 jwtSecret,
		JWTExpireHours:            jwtExpire,
		GoogleClientID:            getEnv("GOOGLE_CLIENT_ID", ""),
		ActivityIntegrationAPIKey: activityIntegrationAPIKey,
		CORSAllowedOrigins:        corsAllowedOrigins,
		MinIO:                     loadMinIOConfig(),
	}

	return cfg
}

func getPositiveInt(key string, fallback int) int {
	value, exists := os.LookupEnv(key)
	if !exists || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed <= 0 {
		log.Fatalf("%s must be a positive integer", key)
	}
	return parsed
}

// GetDatabaseURL trả về chuỗi kết nối dạng URL chuẩn của PostgreSQL
func (c *Config) GetDatabaseURL() string {
	return fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=%s&TimeZone=Asia/Ho_Chi_Minh",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode,
	)
}

// getEnv đọc giá trị biến môi trường, nếu trống sẽ lấy giá trị mặc định (fallback)
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}

func splitCommaSeparated(value string) []string {
	parts := strings.Split(value, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			values = append(values, part)
		}
	}
	return values
}
