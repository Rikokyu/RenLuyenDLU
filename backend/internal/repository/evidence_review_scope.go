package repository

import (
	"context"

	"gorm.io/gorm"
)

type evidenceReviewClassesKey struct{}
type evidenceReviewAssignmentScope struct {
	ClassIDs []int64
	UserID   int64
	Stage    string
}

func EvidenceReviewClasses(ctx context.Context, db *gorm.DB, userID int64, role string) ([]int64, error) {
	var classIDs []int64
	query := db.WithContext(ctx).Table("class c").Where("c.status = ?", 1)
	switch role {
	case "HOMEROOM_TEACHER":
		query = query.Joins("JOIN activity_reviewer_assignment era ON era.class_id = c.id").
			Where("era.reviewer_user_id = ? AND era.review_stage = 'FINAL' AND era.is_active", userID).
			Where("(era.started_at <= CURRENT_TIMESTAMP AND (era.ended_at IS NULL OR era.ended_at >= CURRENT_TIMESTAMP))")
	case "CLASS_OFFICER":
		query = query.Joins("JOIN activity_reviewer_assignment era ON era.class_id = c.id").
			Where("era.reviewer_user_id = ? AND era.review_stage = 'PRELIMINARY' AND era.is_active", userID).
			Where("(era.started_at <= CURRENT_TIMESTAMP AND (era.ended_at IS NULL OR era.ended_at >= CURRENT_TIMESTAMP))")
	default:
		return nil, nil
	}
	err := query.Distinct().Pluck("c.id", &classIDs).Error
	return classIDs, err
}

func WithEvidenceReviewClasses(ctx context.Context, classIDs []int64) context.Context {
	return context.WithValue(ctx, evidenceReviewClassesKey{}, evidenceReviewAssignmentScope{ClassIDs: classIDs})
}

func WithEvidenceReviewAssignmentScope(ctx context.Context, classIDs []int64, userID int64, stage string) context.Context {
	return context.WithValue(ctx, evidenceReviewClassesKey{}, evidenceReviewAssignmentScope{
		ClassIDs: classIDs,
		UserID:   userID,
		Stage:    stage,
	})
}

func RestrictEvidenceReview(db *gorm.DB, evidenceTable string) *gorm.DB {
	scope, restricted := db.Statement.Context.Value(evidenceReviewClassesKey{}).(evidenceReviewAssignmentScope)
	if !restricted {
		return db
	}
	registrations := db.Session(&gorm.Session{NewDB: true}).Table("activity_registration ar").
		Select("ar.id").Joins("JOIN student s ON s.id = ar.idstudent").
		Where("s.idclass IN ?", scope.ClassIDs)
	if scope.Stage == "PRELIMINARY" {
		registrations = registrations.Where(`
			NOT (
				COALESCE(s.class_role_id, 0) IN (1, 2)
				OR EXISTS (
					SELECT 1
					FROM user_post up
					JOIN post p ON p.id = up.idpost
					WHERE up.iduser = s.iduser
					  AND p.status = 1
					  AND lower(p.name) IN ('lớp trưởng', 'bí thư lớp')
				)
			)
		`)
	}
	assignments := db.Session(&gorm.Session{NewDB: true}).Table("activity_reviewer_assignment era").
		Select("era.activity_id").
		Where("era.is_active").
		Where("era.class_id IN ?", scope.ClassIDs).
		Where("(era.started_at <= CURRENT_TIMESTAMP AND (era.ended_at IS NULL OR era.ended_at >= CURRENT_TIMESTAMP))")
	if scope.UserID != 0 {
		assignments = assignments.Where("era.reviewer_user_id = ?", scope.UserID)
	}
	if scope.Stage != "" {
		assignments = assignments.Where("era.review_stage = ?", scope.Stage)
	}
	activitiesWithAssignment := db.Session(&gorm.Session{NewDB: true}).Table("activity_registration review_ar").
		Select("review_ar.id").
		Joins("JOIN student review_student ON review_student.id = review_ar.idstudent").
		Where("review_ar.idactivity IN (?)", assignments.Select("era.activity_id")).
		Where("review_student.idclass IN ?", scope.ClassIDs)
	if scope.UserID != 0 {
		activitiesWithAssignment = activitiesWithAssignment.
			Where("NOT EXISTS (SELECT 1 FROM student self_student WHERE self_student.id=review_student.id AND self_student.iduser=?)", scope.UserID)
	}
	return db.Where(evidenceTable+".idacregis IN (?)", registrations).
		Where(evidenceTable+".idacregis IN (?)", activitiesWithAssignment)
}
