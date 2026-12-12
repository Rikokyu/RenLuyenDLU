package repository

import (
	"context"
	"testing"

	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/model"
)

// Runs inside the isolated TEMP-table transaction of TestReportAnalyticsPostgres.
func testITReportFixtures(t *testing.T, tx *gorm.DB) {
	t.Helper()
	ctx := context.Background()
	period := model.ReportPeriod{FromDate: "2026-08-01", ToDate: "2026-08-31"}
	summary, err := GetITReport(ctx, tx, 1, "ADMIN", period)
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.Classes) != 1 || summary.Classes[0].Name != "CT1" || summary.Classes[0].Students != 12 {
		t.Fatalf("unexpected IT class scope: %+v", summary.Classes)
	}
	if len(summary.Events) != 2 || summary.Events[0].Registered != 3 || summary.Events[1].Registered != 2 {
		t.Fatalf("registration totals must exclude other faculties, duplicates and cancelled registrations: %+v", summary.Events)
	}
	if len(summary.Students) == 0 || summary.Students[0].Registered != 2 {
		t.Fatalf("unexpected student registration ranking: %+v", summary.Students)
	}
	repo := NewReportDetailsRepository(tx)
	filter := model.ReportDetailQuery{Page: 1, PageSize: 10, ITOnly: true, Status: "unsubmitted", Export: true}
	results, err := repo.GetDetails(ctx, 1, "ADMIN", filter)
	if err != nil || results.Total != 1 || len(results.Items) != 1 || results.Items[0].ID != 11 ||
		results.Items[0].ActivityScore != nil || results.Items[0].ActivityCode != "A2" {
		t.Fatalf("unexpected IT export: %+v, %v", results, err)
	}
	results, err = repo.GetDetails(ctx, 3, "STUDENT_AFFAIRS_ASSISTANT", filter)
	if err != nil || results.Total != 0 || len(results.Classes) != 0 {
		t.Fatalf("non-IT assistant accessed IT data: %+v, %v", results, err)
	}
}

func testReportDetailsFixtures(t *testing.T, tx *gorm.DB) {
	t.Helper()
	for _, statement := range []string{
		`INSERT INTO "User"(id,firstname,lastname) VALUES (104,'Student','Four'),(105,'Student','Five')`,
		`INSERT INTO activity_registration(id,idstudent,idactivity,status,registeredat) VALUES (11,5,2,1,'2026-08-04')`,
		`UPDATE evidence SET submitat='2026-08-02 23:59:59' WHERE id=10`,
		`UPDATE activity SET score=0 WHERE id=1`,
	} {
		if err := tx.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	testITReportFixtures(t, tx)
	q := model.ReportDetailQuery{Page: 1, PageSize: 10}
	repo := NewReportDetailsRepository(tx)
	r, err := repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 6 || len(r.Items) != 6 || len(r.Classes) != 2 {
		t.Fatalf("details counts: %+v", r)
	}
	var latest, unsubmitted bool
	for _, row := range r.Items {
		if row.ID == 10 {
			latest = true
			if row.StudentID != "SV1" || row.StudentName != "Student One" || row.ClassName != "CT1" || row.ActivityScore == nil || *row.ActivityScore != 0 || row.EvidenceID == nil || *row.EvidenceID != 10 || row.Status == nil || *row.Status != 1 || row.SubmittedAt == nil || row.SubmittedAt.UTC().Hour() != 16 {
				t.Fatalf("incorrect row/timezone: %+v", row)
			}
		}
		if row.ID == 11 {
			unsubmitted = true
			if row.EvidenceID != nil || row.Status != nil || row.SubmittedAt != nil {
				t.Fatal("unsubmitted row must retain nulls")
			}
		}
	}
	if !latest || !unsubmitted {
		t.Fatal("deduplicated/latest or unsubmitted registration missing")
	}
	q.Search = "Student One"
	r, err = repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if err != nil || r.Total != 2 {
		t.Fatalf("name search: %+v %v", r, err)
	}
	q.Search = "%"
	r, err = repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if err != nil || r.Total != 0 {
		t.Fatalf("wildcard must be literal: %+v %v", r, err)
	}
	q.Search = ""
	q.ClassID = 2
	r, err = repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if err != nil || r.Total != 1 {
		t.Fatalf("class filter: %+v %v", r, err)
	}
	q.FacultyID = 1
	r, err = repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if err != nil || r.Total != 0 {
		t.Fatalf("combined incompatible filters: %+v %v", r, err)
	}
	q.FacultyID = 0
	q.MajorID = 2
	r, err = repo.GetDetails(context.Background(), 2, "STUDENT_AFFAIRS_ASSISTANT", q)
	if err != nil || r.Total != 0 || len(r.Classes) != 1 || r.Classes[0].FacultyID != 1 {
		t.Fatalf("out-of-scope class/options leak: %+v %v", r, err)
	}
	q = model.ReportDetailQuery{Page: 1, PageSize: 1}
	r, err = repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if err != nil || r.Total != 6 || len(r.Items) != 1 {
		t.Fatalf("pagination: %+v %v", r, err)
	}
	firstID := r.Items[0].ID
	q.Export = true
	exported, exportErr := repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if exportErr != nil || exported.Total != 6 || len(exported.Items) != 6 {
		t.Fatalf("export must ignore pagination: %+v %v", exported, exportErr)
	}
	q.ClassID = 2
	exported, exportErr = repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if exportErr != nil || exported.Total != 1 || len(exported.Items) != 1 {
		t.Fatalf("filtered export: %+v %v", exported, exportErr)
	}
	exported, exportErr = repo.GetDetails(context.Background(), 2, "STUDENT_AFFAIRS_ASSISTANT", q)
	if exportErr != nil || exported.Total != 0 || len(exported.Items) != 0 {
		t.Fatalf("export scope leak: %+v %v", exported, exportErr)
	}
	q.ClassID = 0
	q.Export = false
	q.Page = 2
	r, err = repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if err != nil || len(r.Items) != 1 || r.Items[0].ID == firstID {
		t.Fatalf("unstable pages: %+v %v", r, err)
	}
	q.Page = 99
	r, err = repo.GetDetails(context.Background(), 1, "ADMIN", q)
	if err != nil || r.Total != 6 || len(r.Items) != 0 {
		t.Fatalf("empty page: %+v %v", r, err)
	}
	if _, err = repo.GetDetails(context.Background(), 1, "STUDENT", q); err != ErrReportForbidden {
		t.Fatal("student must be forbidden")
	}
	testTeacherReportFixtures(t, tx)
}

func testTeacherReportFixtures(t *testing.T, tx *gorm.DB) {
	t.Helper()
	for _, statement := range []string{
		`INSERT INTO lecturer(id,iduser) VALUES (7,77)`,
		`UPDATE class SET status=1,idlecturer=7 WHERE id=2`,
		`INSERT INTO class(id,idmajor,class_code,idlecturer,status) VALUES (3,2,'KT2',7,1),(4,2,'KT3',7,0)`,
		`UPDATE evidence SET submitat='2026-08-03' WHERE id=4`,
	} {
		if err := tx.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	role := "HOMEROOM_TEACHER"
	period := model.ReportPeriod{FromDate: "2026-08-01", ToDate: "2026-08-31"}
	summary, err := GetITReport(ctx, tx, 77, role, period)
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.Classes) != 2 || summary.Classes[0].ID != 2 || summary.Classes[1].ID != 3 ||
		summary.Classes[0].Students != 1 || summary.Classes[0].Approved != 1 ||
		len(summary.Events) != 1 || summary.Events[0].Registered != 1 ||
		len(summary.Students) != 1 || summary.Students[0].Code != "SV3" ||
		len(summary.Months) != 1 || summary.Months[0].Approved != 1 {
		t.Fatalf("unexpected teacher summary: %+v", summary)
	}
	repo := NewReportDetailsRepository(tx)
	q := model.ReportDetailQuery{ITOnly: true, Page: 1, PageSize: 10}
	for _, export := range []bool{false, true} {
		q.Export = export
		q.ClassID = 0
		data, err := repo.GetDetails(ctx, 77, role, q)
		if err != nil || data.Total != 1 || len(data.Items) != 1 || data.Items[0].StudentID != "SV3" || len(data.Classes) != 2 {
			t.Fatalf("incorrect teacher data, export=%t: %+v %v", export, data, err)
		}
		q.ClassID = 1
		data, err = repo.GetDetails(ctx, 77, role, q)
		if err != nil || data.Total != 0 {
			t.Fatalf("unassigned class exposed, export=%t: %+v %v", export, data, err)
		}
	}
	summary, err = GetITReport(ctx, tx, 78, role, period)
	if err != nil || len(summary.Classes) != 0 || len(summary.Events) != 0 || len(summary.Months) != 0 {
		t.Fatalf("teacher without a class received summary data: %+v %v", summary, err)
	}
	q.ClassID = 0
	data, err := repo.GetDetails(ctx, 78, role, q)
	if err != nil || data.Total != 0 || len(data.Classes) != 0 {
		t.Fatalf("teacher without a class received detail data: %+v %v", data, err)
	}
	q.ITOnly = false
	if _, err = repo.GetDetails(ctx, 77, role, q); err != ErrReportForbidden {
		t.Fatalf("teacher accessed legacy report: %v", err)
	}
}
