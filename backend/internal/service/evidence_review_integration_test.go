package service

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"

	"renluyen-dlu-backend/internal/dto"
	"renluyen-dlu-backend/internal/repository"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRejectEvidenceRequiresValidReason(t *testing.T) {
	reviewer := NewEvidenceService(nil)
	for _, reason := range []string{"", " \t\n", strings.Repeat("ế", 1001)} {
		_, err := reviewer.UpdateEvidenceStatus(context.Background(), dto.UpdateStatusReq{
			EvidenceID: 1, Status: 2, RejectionReason: reason,
		})
		if err == nil {
			t.Fatal("expected invalid rejection reason to be rejected before writing")
		}
	}
}

func TestReviewOnlyPendingEvidences(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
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
	if err := tx.Exec("CREATE TEMP TABLE evidence (id bigint PRIMARY KEY, status integer NOT NULL, rejection_reason text NOT NULL DEFAULT '') ON COMMIT DROP").Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("INSERT INTO evidence (id, status) VALUES (1, 0), (2, 1), (3, 2), (4, 0)").Error; err != nil {
		t.Fatal(err)
	}

	reviewer := NewEvidenceService(repository.NewEvidenceRepository(tx))
	ctx := context.Background()
	ids := []int64{3, 1, 2, 1}
	result, err := reviewer.ApproveEvidenceList(ctx, ids)
	if want := (dto.EvidenceReviewResult{UpdatedCount: 1, SkippedCount: 2}); err != nil || result != want {
		t.Fatalf("batch review: got %+v, err %v, want %+v", result, err, want)
	}
	result, err = reviewer.ApproveEvidenceList(ctx, ids)
	if want := (dto.EvidenceReviewResult{SkippedCount: 3}); err != nil || result != want {
		t.Fatalf("replayed review: got %+v, err %v, want %+v", result, err, want)
	}
	result, err = reviewer.UpdateEvidenceStatus(ctx, dto.UpdateStatusReq{EvidenceID: 3, Status: 1})
	if want := (dto.EvidenceReviewResult{SkippedCount: 1}); err != nil || result != want {
		t.Fatalf("single review of rejected evidence: got %+v, err %v, want %+v", result, err, want)
	}
	result, err = reviewer.UpdateEvidenceStatus(ctx, dto.UpdateStatusReq{EvidenceID: 4, Status: 2, RejectionReason: "  Ảnh chưa rõ  "})
	if want := (dto.EvidenceReviewResult{UpdatedCount: 1}); err != nil || result != want {
		t.Fatalf("reject pending evidence: got %+v, err %v, want %+v", result, err, want)
	}
	result, err = reviewer.UpdateEvidenceStatus(ctx, dto.UpdateStatusReq{EvidenceID: 4, Status: 2, RejectionReason: "Lý do thay thế"})
	if want := (dto.EvidenceReviewResult{SkippedCount: 1}); err != nil || result != want {
		t.Fatalf("retry rejection: got %+v, err %v, want %+v", result, err, want)
	}
	var reason string
	if err := tx.Raw("SELECT rejection_reason FROM evidence WHERE id = 4").Scan(&reason).Error; err != nil || reason != "Ảnh chưa rõ" {
		t.Fatalf("stored reason: got %q, err %v", reason, err)
	}

	var statuses []int
	if err := tx.Table("evidence").Order("id").Pluck("status", &statuses).Error; err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 1, 2, 2}; !reflect.DeepEqual(statuses, want) {
		t.Fatalf("stored statuses: got %v, want %v", statuses, want)
	}
}
