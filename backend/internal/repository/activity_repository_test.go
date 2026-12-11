package repository

import (
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestActivityPeriodInsertOmitsComputedRegistrationCount(t *testing.T) {
	db, err := gorm.Open(
		postgres.Open("host=localhost user=postgres dbname=postgres sslmode=disable"),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true},
	)
	if err != nil {
		t.Fatalf("open dry-run database: %v", err)
	}

	record := activityPeriodRecord{
		ActivityID:        1,
		Name:              "Test",
		Location:          "Thư viện",
		RegistrationBegin: time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC),
		RegistrationEnd:   time.Date(2026, time.December, 2, 8, 0, 0, 0, time.UTC),
		TimeBegin:         time.Date(2026, time.December, 3, 8, 0, 0, 0, time.UTC),
		TimeEnd:           time.Date(2026, time.December, 3, 10, 0, 0, 0, time.UTC),
		Capacity:          10,
		RegisteredCount:   4,
	}
	result := db.Table("activity_period").Omit("RegisteredCount").Create(&record)
	if result.Error != nil {
		t.Fatalf("build activity period insert: %v", result.Error)
	}
	if strings.Contains(result.Statement.SQL.String(), "registered_count") {
		t.Fatalf("activity period insert included computed column: %s", result.Statement.SQL.String())
	}
}
