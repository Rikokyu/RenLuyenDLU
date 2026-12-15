package repository

import (
	"context"
	"database/sql"
	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/model"
)

const itFacultyCode = "CT"

type ITReportClass struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Major     string `json:"major"`
	Students  int64  `json:"students"`
	Submitted int64  `json:"submitted"`
	Approved  int64  `json:"approved"`
}

type ITReportMonth struct {
	Month     string `json:"month"`
	Submitted int64  `json:"submitted"`
	Approved  int64  `json:"approved"`
}

type ITReportStatus struct {
	Status int   `json:"status"`
	Total  int64 `json:"total"`
}

type ITReportEvent struct {
	ID         int64  `json:"id"`
	Code       string `json:"code"`
	Title      string `json:"title"`
	EventDate  string `json:"eventDate"`
	Registered int64  `json:"registered"`
}

type ITReportStudent struct {
	ID         int64  `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	ClassName  string `json:"className"`
	Registered int64  `json:"registered"`
	Approved   int64  `json:"approved"`
}

type ITReport struct {
	ScopeName string             `json:"scopeName"`
	Period    model.ReportPeriod `json:"period"`
	Classes   []ITReportClass    `json:"classes"`
	Months    []ITReportMonth    `json:"months"`
	Statuses  []ITReportStatus   `json:"statuses"`
	Events    []ITReportEvent    `json:"events"`
	Students  []ITReportStudent  `json:"students"`
}

func resolveScopedReport(ctx context.Context, tx *gorm.DB, userID int64, role string) (dashboardScope, error) {
	if role == "HOMEROOM_TEACHER" {
		classIDs, err := EvidenceReviewClasses(ctx, tx, userID, role)
		if err == nil && len(classIDs) == 0 {
			var fallback []int64
			if scanErr := tx.Table("class c").
				Joins("JOIN lecturer l ON l.id=c.idlecturer").
				Where("l.iduser=? AND c.status=1", userID).
				Distinct().Pluck("c.id", &fallback).Error; scanErr == nil {
				classIDs = fallback
			}
		}
		return dashboardScope{name: "Lớp phụ trách", studentPredicate: "c.id IN ?", studentArgs: []any{classIDs}}, err
	}
	if role != "ADMIN" && role != "STUDENT_AFFAIRS_ASSISTANT" {
		return dashboardScope{}, ErrReportForbidden
	}
	scope, err := (&dashboardRepository{db: tx}).resolveDashboardScope(ctx, userID, role)
	if err != nil {
		return dashboardScope{}, err
	}
	scope.name = "Khoa Công nghệ thông tin"
	scope.studentPredicate = "(" + scope.studentPredicateOrTrue() + ") AND f.faculty_code=?"
	scope.studentArgs = append(scope.studentArgs, itFacultyCode)
	return scope, nil
}

func GetITReport(ctx context.Context, db *gorm.DB, userID int64, role string, period model.ReportPeriod) (*ITReport, error) {
	result := &ITReport{Period: period, Classes: []ITReportClass{}, Months: []ITReportMonth{}, Statuses: []ITReportStatus{}, Events: []ITReportEvent{}, Students: []ITReportStudent{}}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scope, err := resolveScopedReport(ctx, tx, userID, role)
		if err != nil {
			return err
		}
		result.ScopeName = scope.name
		cte := `WITH scoped_classes AS (
   SELECT c.id, COALESCE(NULLIF(c.class_code,''),c.name,'') AS name, COALESCE(m.name,'') AS major
   FROM class c LEFT JOIN major m ON m.id=c.idmajor LEFT JOIN faculty f ON f.id=m.idfaculty
   WHERE ` + scope.studentPredicateOrTrue() + `
  ), scoped_students AS (
   SELECT s.id,s.student_code,s.iduser,s.idclass FROM student s JOIN scoped_classes c ON c.id=s.idclass
  ), registrations AS (
   SELECT DISTINCT ON (ar.idstudent,ar.idactivity) ar.id,ar.idstudent,ar.idactivity
   FROM activity_registration ar JOIN scoped_students s ON s.id=ar.idstudent
   JOIN activity a ON a.id=ar.idactivity AND COALESCE(a.status,0)<>0
   WHERE COALESCE(ar.status,0)=1
   ORDER BY ar.idstudent,ar.idactivity,ar.registeredat DESC,ar.id DESC
  ), period_registrations AS (
   SELECT r.*,a.activity_code,a.title,a.timebegin FROM registrations r JOIN activity a ON a.id=r.idactivity
   WHERE a.timebegin>=?::date AND a.timebegin<?::date+INTERVAL '1 day'
  ), evidence_records AS (
   SELECT r.idstudent,e.submitat,e.status FROM registrations r JOIN LATERAL (
    SELECT ev.submitat,ev.status FROM evidence ev WHERE ev.idacregis=r.id ORDER BY ev.id DESC LIMIT 1
   ) e ON TRUE
   WHERE e.submitat>=?::date AND e.submitat<?::date+INTERVAL '1 day'
  ) `
		args := append([]any{}, scope.studentArgs...)
		args = append(args, period.FromDate, period.ToDate, period.FromDate, period.ToDate)
		queries := []struct {
			target any
			sql    string
		}{
			{&result.Classes, `SELECT c.id,c.name,c.major,COUNT(DISTINCT s.id) AS students,
    COUNT(e.idstudent) AS submitted,COUNT(e.idstudent) FILTER (WHERE e.status=1) AS approved
    FROM scoped_classes c LEFT JOIN scoped_students s ON s.idclass=c.id
    LEFT JOIN evidence_records e ON e.idstudent=s.id GROUP BY c.id,c.name,c.major ORDER BY c.name,c.id`},
			{&result.Months, `SELECT TO_CHAR(submitat,'YYYY-MM') AS month,COUNT(*) AS submitted,
    COUNT(*) FILTER (WHERE status=1) AS approved FROM evidence_records GROUP BY 1 ORDER BY 1`},
			{&result.Statuses, `SELECT status,total FROM (
    SELECT CASE WHEN status IN (0,1,2,3) THEN status ELSE -2 END AS status,COUNT(*) AS total FROM evidence_records GROUP BY 1
    UNION ALL SELECT -1,COUNT(*) FROM period_registrations r
    WHERE NOT EXISTS (SELECT 1 FROM evidence e WHERE e.idacregis=r.id)
   ) stats ORDER BY status`},
			{&result.Events, `SELECT idactivity AS id,activity_code AS code,title,
    TO_CHAR(timebegin,'YYYY-MM-DD') AS event_date,COUNT(*) AS registered
    FROM period_registrations GROUP BY idactivity,activity_code,title,timebegin ORDER BY registered DESC,idactivity`},
			{&result.Students, `SELECT s.id,s.student_code AS code,CONCAT_WS(' ',u.firstname,u.lastname) AS name,
    c.name AS class_name,r.registered,COALESCE(e.approved,0) AS approved
    FROM (SELECT idstudent,COUNT(*) AS registered FROM period_registrations GROUP BY idstudent) r
    JOIN scoped_students s ON s.id=r.idstudent JOIN scoped_classes c ON c.id=s.idclass
    JOIN "User" u ON u.id=s.iduser
    LEFT JOIN (SELECT idstudent,COUNT(*) AS approved FROM evidence_records WHERE status=1 GROUP BY idstudent) e ON e.idstudent=s.id
    ORDER BY r.registered DESC,approved DESC,s.id LIMIT 5`},
		}
		for _, query := range queries {
			if err := tx.Raw(cte+query.sql, args...).Scan(query.target).Error; err != nil {
				return err
			}
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return result, err
}
