package app

import (
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestMigrateAuthenticationPreservesExistingPasswords(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL authentication migration tests")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()

	if err := tx.Exec(`CREATE TEMP TABLE "User" (
		id BIGINT PRIMARY KEY,
		password TEXT NOT NULL,
		password_changed BOOLEAN NOT NULL DEFAULT FALSE
	)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec(`
		INSERT INTO "User" (id, password)
		VALUES (1, crypt('existing-qa-password', gen_salt('bf', 10)))
	`).Error; err != nil {
		t.Fatal(err)
	}

	if err := migrateAuthentication(tx); err != nil {
		t.Fatal(err)
	}

	var preserved bool
	if err := tx.Raw(`
		SELECT password = crypt(?, password)
		FROM "User"
		WHERE id = 1
	`, "existing-qa-password").Scan(&preserved).Error; err != nil {
		t.Fatal(err)
	}
	if !preserved {
		t.Fatal("authentication migration changed an existing account password")
	}
}

func TestMigrateDatabaseIsIdempotent(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL database migration tests")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for attempt := 0; attempt < 2; attempt++ {
		if err := migrateDatabase(db); err != nil {
			t.Fatalf("migration attempt %d failed: %v", attempt+1, err)
		}
	}
}
