package app

import (
	"fmt"
	"log"
	"time"

	"renluyen-dlu-backend/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDatabase(cfg *config.Config) *gorm.DB {
	dbURL := cfg.GetDatabaseURL()

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Kết nối Database thất bại: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("❌ Không thể PING tới Database: %v", err)
	}
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	maxIdleConns := cfg.DBMaxOpenConns
	if maxIdleConns > 10 {
		maxIdleConns = 10
	}
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("❌ Không thể PING tới Database: %v", err)
	}
	if err := migrateDatabase(db); err != nil {
		log.Fatalf("❌ Không thể cập nhật schema database: %v", err)
	}
	fmt.Println("========================================")
	fmt.Println("✅ KẾT NỐI DATABASE THÀNH CÔNG!")
	fmt.Println("========================================")

	return db
}

func migrateDatabase(db *gorm.DB) error {
	migrations := []struct {
		name string
		run  func(*gorm.DB) error
	}{
		{name: "schema xác thực", run: migrateAuthentication},
		{name: "trường nhập sinh viên", run: migrateStudentImportFields},
		{name: "RBAC và menu", run: MigrateRBACAndMenus},
		{name: "schema hoạt động mục tiêu", run: MigrateActivityTargetSchema},
		{name: "lưu trữ minh chứng", run: MigrateEvidenceUploads},
		{name: "tệp hoạt động", run: MigrateActivityAttachments},
		{name: "quy trình hoạt động", run: MigrateActivityWorkflow},
		{name: "schema API tích hợp hoạt động", run: MigrateActivityIntegrationSchema},
		{name: "thông báo", run: MigrateNotifications},
	}
	for _, migration := range migrations {
		if err := migration.run(db); err != nil {
			return fmt.Errorf("%s: %w", migration.name, err)
		}
	}
	return nil
}

func migrateStudentImportFields(db *gorm.DB) error {
	return db.Exec(`
		ALTER TABLE student
			ADD COLUMN IF NOT EXISTS is_in_class BOOLEAN NOT NULL DEFAULT TRUE,
			ADD COLUMN IF NOT EXISTS class_role_id INTEGER NOT NULL DEFAULT 0,
			ADD COLUMN IF NOT EXISTS study_program_id TEXT NOT NULL DEFAULT ''
	`).Error
}

func migrateManagerStudentProfile(db *gorm.DB) error {
	if err := db.Exec(`
		ALTER TABLE "User"
			ADD COLUMN IF NOT EXISTS birth_country TEXT NOT NULL DEFAULT '',
			ADD COLUMN IF NOT EXISTS birth_province TEXT NOT NULL DEFAULT '',
			ADD COLUMN IF NOT EXISTS birth_ward TEXT NOT NULL DEFAULT '',
			ADD COLUMN IF NOT EXISTS home_address TEXT NOT NULL DEFAULT ''
	`).Error; err != nil {
		return err
	}
	return db.Exec(`
		ALTER TABLE student
			ADD COLUMN IF NOT EXISTS academic_status TEXT NOT NULL DEFAULT 'STUDYING'
				CHECK (academic_status IN ('STUDYING', 'LEAVE', 'RESERVED', 'SUSPENDED', 'GRADUATED', 'OTHER'))
	`).Error
}

func migrateAuthentication(db *gorm.DB) error {
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS pgcrypto`).Error; err != nil {
		return err
	}
	if err := db.Exec(`
		ALTER TABLE "User"
			ADD COLUMN IF NOT EXISTS responsiblefaculty TEXT NOT NULL DEFAULT '',
			ADD COLUMN IF NOT EXISTS password_changed BOOLEAN NOT NULL DEFAULT FALSE
	`).Error; err != nil {
		return err
	}
	return nil
}
