package repository

import (
	"context"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/app"
	"renluyen-dlu-backend/internal/dto"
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

func TestGetActivityIncludesPeriods(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	var activityID int64
	err = db.Table("activities a").
		Select("a.id").
		Joins("JOIN activity_period ap ON ap.activity_id = a.id").
		Order("a.id").
		Take(&activityID).Error
	if err != nil {
		t.Skipf("no activity with periods available: %v", err)
	}

	activity, err := NewActivityRepository(db).GetActivity(context.Background(), activityID)
	if err != nil {
		t.Fatal(err)
	}
	if len(activity.Periods) == 0 {
		t.Fatalf("GetActivity(%d) returned no periods", activityID)
	}
}

func TestListActivitiesSearchDoesNotIncludeArchivedMatches(t *testing.T) {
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

	marker := "QA-ARCHIVED-FILTER-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	var expectedID int64
	for _, status := range []string{"archived", "published"} {
		code := marker + "-" + status
		var id int64
		if err := tx.Raw(`
			INSERT INTO activities(activity_code,activity_name,status)
			VALUES (?, ?, ?) RETURNING id
		`, code, marker+" activity", status).Scan(&id).Error; err != nil {
			t.Fatal(err)
		}
		if status == "published" {
			expectedID = id
		}
	}

	items, total, err := NewActivityRepository(tx).ListActivities(
		context.Background(),
		dto.ActivityQuery{Search: marker},
	)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != expectedID {
		gotIDs := make([]int64, 0, len(items))
		for _, item := range items {
			gotIDs = append(gotIDs, item.ID)
		}
		t.Fatalf("search returned IDs=%v total=%d, want only active ID %d", gotIDs, total, expectedID)
	}
}

func TestSyncActivityReviewerAssignmentsPreservesManualPermissionsWhenUnset(t *testing.T) {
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

	if err := tx.Exec(`CREATE TEMP TABLE activity (id BIGINT, allow_class_evidence_approval BOOLEAN) ON COMMIT DROP`).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec(`CREATE TEMP TABLE activity_reviewer_assignment (
		activity_id BIGINT,
		is_active BOOLEAN,
		ended_at TIMESTAMPTZ,
		updated_at TIMESTAMPTZ
	) ON COMMIT DROP`).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec(`INSERT INTO activity (id, allow_class_evidence_approval) VALUES (1, FALSE)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec(`INSERT INTO activity_reviewer_assignment (activity_id, is_active) VALUES (1, TRUE)`).Error; err != nil {
		t.Fatal(err)
	}

	if err := syncActivityReviewerAssignments(tx, 1, 1, nil); err != nil {
		t.Fatal(err)
	}
	var active bool
	if err := tx.Table("activity_reviewer_assignment").Select("is_active").Where("activity_id = ?", 1).Scan(&active).Error; err != nil {
		t.Fatal(err)
	}
	if !active {
		t.Fatal("manual reviewer permission was revoked when the activity setting was omitted")
	}
}

func TestListActivitySemestersExcludesClassCohorts(t *testing.T) {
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

	if err := tx.Exec(`CREATE TEMP TABLE school_year (id BIGINT, year TEXT, semester INTEGER) ON COMMIT DROP`).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec(`
		INSERT INTO school_year (id, year, semester) VALUES
			(1, '2026-2027', 1),
			(2, '46', 1),
			(3, '2026-2028', 1),
			(4, '2026-2027', 4),
			(5, '2026-2027', 2)
	`).Error; err != nil {
		t.Fatal(err)
	}

	semesters, err := NewActivityRepository(tx).ListActivitySemesters(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []dto.ActivitySemester{
		{ID: 5, Year: "2026-2027", Semester: 2},
		{ID: 1, Year: "2026-2027", Semester: 1},
	}
	if !reflect.DeepEqual(semesters, want) {
		t.Fatalf("ListActivitySemesters() = %+v, want %+v", semesters, want)
	}
}

func TestNotifyActivityPublishedTargetsAllocatedClassesOnce(t *testing.T) {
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
	if err := app.MigrateNotifications(tx); err != nil {
		t.Fatal(err)
	}

	var activity struct {
		ID     int64
		UserID int64 `gorm:"column:user_id"`
	}
	err = tx.Table("activity a").
		Select("a.id, a.iduser AS user_id").
		Joins("JOIN activity_period ap ON ap.activity_id = a.id").
		Joins("JOIN activity_period_class_allocation pca ON pca.period_id = ap.id").
		Where("COALESCE(a.is_draft, FALSE) = FALSE AND COALESCE(a.status, 0) <> 0").
		Order("a.id").
		Take(&activity).Error
	if err != nil {
		t.Skipf("no published class-allocated activity available: %v", err)
	}

	var expected []int64
	err = tx.Raw(`
		WITH allocated_classes AS (
			SELECT DISTINCT pca.class_id
			FROM activity_period_class_allocation pca
			JOIN activity_period ap ON ap.id = pca.period_id
			WHERE ap.activity_id = ?
		),
		recipients AS (
			SELECT DISTINCT s.iduser AS user_id
			FROM student s
			JOIN "User" u ON u.id = s.iduser
			JOIN allocated_classes ac ON ac.class_id = s.idclass
			WHERE COALESCE(u.status, 1) <> 0 AND COALESCE(s.is_in_class, TRUE)
			UNION
			SELECT DISTINCT l.iduser AS user_id
			FROM lecturer l
			JOIN class c ON c.idlecturer = l.id
			JOIN "User" u ON u.id = l.iduser
			JOIN allocated_classes ac ON ac.class_id = c.id
			WHERE COALESCE(u.status, 1) <> 0
		)
		SELECT user_id FROM recipients WHERE user_id <> ? ORDER BY user_id
	`, activity.ID, activity.UserID).Scan(&expected).Error
	if err != nil {
		t.Fatal(err)
	}
	if len(expected) == 0 {
		t.Skip("selected activity has no active class recipients")
	}

	if err := notifyActivityPublished(tx, activity.ID, activity.UserID); err != nil {
		t.Fatal(err)
	}
	eventKey := "activity-published:" + strconv.FormatInt(activity.ID, 10)
	var actual []int64
	if err := tx.Table("user_notification").
		Where("event_key = ?", eventKey).
		Order("user_id").
		Pluck("user_id", &actual).Error; err != nil {
		t.Fatal(err)
	}
	sort.Slice(actual, func(i, j int) bool { return actual[i] < actual[j] })
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("notification recipients differ from allocated classes: got %d recipients, want %d", len(actual), len(expected))
	}
	if err := notifyActivityPublished(tx, activity.ID, activity.UserID); err != nil {
		t.Fatal(err)
	}
	var duplicateCount int64
	if err := tx.Table("user_notification").Where("event_key = ?", eventKey).Count(&duplicateCount).Error; err != nil {
		t.Fatal(err)
	}
	if duplicateCount != int64(len(expected)) {
		t.Fatalf("repeated publish created duplicate notifications: got %d, want %d", duplicateCount, len(expected))
	}
}
