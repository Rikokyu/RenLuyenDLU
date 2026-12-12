package repository

import (
	"context"

	"gorm.io/gorm"
)

type evidenceReviewClassesKey struct{}

func EvidenceReviewClasses(ctx context.Context, db *gorm.DB, userID int64, role string) ([]int64, error) {
	var classIDs []int64
	query := db.WithContext(ctx).Table("class c").Where("c.status = ?", 1)
	switch role {
	case "HOMEROOM_TEACHER":
		query = query.Joins("JOIN lecturer l ON l.id = c.idlecturer").Where("l.iduser = ?", userID)
	case "CLASS_OFFICER", "STUDENT":
		query = query.Joins("JOIN student officer ON officer.idclass = c.id").
			Where("officer.iduser = ? AND COALESCE(officer.is_in_class, TRUE)", userID).
			Where(`(officer.class_role_id IN (1, 2) OR (
				COALESCE(officer.class_role_id, 0) = 0 AND EXISTS (
					SELECT 1 FROM user_post up JOIN post p ON p.id = up.idpost
					WHERE up.iduser = officer.iduser AND p.status = 1
					  AND lower(p.name) IN ('lớp trưởng', 'bí thư lớp')
				)
			))`)
	default:
		return nil, nil
	}
	err := query.Distinct().Pluck("c.id", &classIDs).Error
	return classIDs, err
}

func WithEvidenceReviewClasses(ctx context.Context, classIDs []int64) context.Context {
	return context.WithValue(ctx, evidenceReviewClassesKey{}, classIDs)
}

func RestrictEvidenceReview(db *gorm.DB, evidenceTable string) *gorm.DB {
	classIDs, restricted := db.Statement.Context.Value(evidenceReviewClassesKey{}).([]int64)
	if !restricted {
		return db
	}
	registrations := db.Session(&gorm.Session{NewDB: true}).Table("activity_registration ar").
		Select("ar.id").Joins("JOIN student s ON s.id = ar.idstudent").
		Where("s.idclass IN ?", classIDs)
	activitiesWithClassReview := db.Session(&gorm.Session{NewDB: true}).Table("activity_registration review_ar").
		Select("review_ar.id").
		Joins("JOIN activity review_activity ON review_activity.id = review_ar.idactivity").
		Where("COALESCE(review_activity.allow_class_evidence_approval, FALSE)")
	return db.Where(evidenceTable+".idacregis IN (?)", registrations).
		Where(evidenceTable+".idacregis IN (?)", activitiesWithClassReview)
}
