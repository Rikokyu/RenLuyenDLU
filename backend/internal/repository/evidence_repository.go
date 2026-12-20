package repository

import (
	"context"
	"errors"

	"renluyen-dlu-backend/internal/dto"
	"renluyen-dlu-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrEvidenceNotRegistered = errors.New("student is not registered for this activity")
	ErrEvidenceWindowClosed  = errors.New("evidence can only be submitted while the activity is running")
)

type EvidenceRepository interface {
	GetEvidences(ctx context.Context, req dto.EvidenceQueryReq) ([]model.Evidence, dto.EvidencePagination, error)
	GetEvidenceFilterOptions(ctx context.Context) (*dto.EvidenceFilterOptions, error)
	GetEvidenceStats(ctx context.Context) (map[string]int64, error)
	GetEvidenceDetail(ctx context.Context, evidenceID int64) (*model.Evidence, error)
	ReviewPendingEvidences(ctx context.Context, reviewerID int64, evidenceIDs []int64, status model.EvidenceStatus, rejectionReason string) (int64, error)
	SubmitEvidence(ctx context.Context, userID, activityID int64, data string) error
	GetStudentEvidence(ctx context.Context, userID, activityID int64) (*model.Evidence, error)
}

type evidenceRepository struct{ db *gorm.DB }

func NewEvidenceRepository(db *gorm.DB) EvidenceRepository {
	return &evidenceRepository{db: db}
}

func (r *evidenceRepository) GetEvidences(ctx context.Context, req dto.EvidenceQueryReq) ([]model.Evidence, dto.EvidencePagination, error) {
	evidences := []model.Evidence{}
	query := r.db.WithContext(ctx).Model(&model.Evidence{}).
		Joins("JOIN activity_registration ar ON ar.id = evidence.idacregis").
		Joins("JOIN student s ON s.id = ar.idstudent").
		Joins(`JOIN "User" u ON u.id = s.iduser`).
		Joins("JOIN activity a ON a.id = ar.idactivity")
	query = RestrictEvidenceReview(query, "evidence")

	if req.Search != "" {
		pattern := "%" + req.Search + "%"
		query = query.Where(`(a.title ILIKE ? OR a.activity_code ILIKE ? OR s.student_code ILIKE ? OR u.firstname ILIKE ? OR u.lastname ILIKE ? OR CONCAT(u.lastname, ' ', u.firstname) ILIKE ? OR CONCAT(u.firstname, ' ', u.lastname) ILIKE ?)`, pattern, pattern, pattern, pattern, pattern, pattern, pattern)
	}
	if req.FromDate != nil {
		query = query.Where("evidence.submitat >= ?", req.FromDate)
	}
	if toDate := req.ToDate; toDate != nil {
		endExclusive := toDate.AddDate(0, 0, 1)
		query = query.Where("evidence.submitat < ?", endExclusive)
	}
	if req.Status != nil {
		query = query.Where("evidence.status = ?", *req.Status)
	}
	query = FilterEvidenceAcademicPeriod(query, req.SchoolYear, req.Semester)
	if req.SchoolYearID != nil {
		// Match the academic calendar used by reports, based on the activity start date.
		query = query.Where(`EXISTS (
			SELECT 1 FROM school_year sy
			CROSS JOIN LATERAL (
				SELECT EXTRACT(YEAR FROM a.timebegin)::int -
					CASE WHEN EXTRACT(MONTH FROM a.timebegin) < 8 THEN 1 ELSE 0 END AS start_year
			) academic
			WHERE sy.id = ?
			  AND sy.year = CONCAT(academic.start_year, '-', academic.start_year + 1)
			  AND sy.semester = CASE WHEN EXTRACT(MONTH FROM a.timebegin) BETWEEN 2 AND 7 THEN 2 ELSE 1 END
		)`, *req.SchoolYearID)
	}
	if req.ClassID != nil {
		query = query.Where("s.idclass = ?", *req.ClassID)
	}
	if req.FacultyID != nil || req.MajorID != nil {
		query = query.Joins("JOIN class c ON c.id = s.idclass").
			Joins("JOIN major m ON m.id = c.idmajor")
		if req.MajorID != nil {
			query = query.Where("c.idmajor = ?", *req.MajorID)
		}
		if req.FacultyID != nil {
			query = query.Where("m.idfaculty = ?", *req.FacultyID)
		}
	}
	pagination := dto.EvidencePagination{Page: max(1, req.Page), PageSize: req.PageSize}
	if pagination.PageSize < 1 || pagination.PageSize > 100 {
		pagination.PageSize = 20
	}
	if err := query.Session(&gorm.Session{}).Count(&pagination.Total).Error; err != nil {
		return nil, pagination, err
	}
	lastPage := max(1, int((pagination.Total+int64(pagination.PageSize)-1)/int64(pagination.PageSize)))
	pagination.Page = min(pagination.Page, lastPage)
	sortColumn := "evidence.submitat"
	switch req.SortBy {
	case "name":
		sortColumn = "LOWER(CONCAT_WS(' ', u.lastname, u.firstname))"
	case "score":
		sortColumn = "a.score"
	}
	direction := " ASC"
	if req.SortDirection == "desc" {
		direction = " DESC"
	}
	err := query.Select(`evidence.*, (
			SELECT COUNT(*) FROM evidence related WHERE related.idacregis = evidence.idacregis
		) AS registration_evidence_count`).
		Preload("Registration.Student.User").
		Preload("Registration.Student.Class.Major.Faculty").
		Preload("Registration.Student.Class.ClassYears", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", 1).Order("idyear DESC")
		}).
		Preload("Registration.Student.Class.ClassYears.Year").
		Preload("Registration.Activity").
		Order(sortColumn + direction + " NULLS LAST, evidence.id" + direction).
		Limit(pagination.PageSize).Offset((pagination.Page - 1) * pagination.PageSize).
		Find(&evidences).Error
	return evidences, pagination, err
}

// FilterEvidenceAcademicPeriod applies the academic calendar to the joined activity (a).
func FilterEvidenceAcademicPeriod(query *gorm.DB, schoolYear string, semester *int) *gorm.DB {
	if schoolYear != "" || semester != nil {
		// The evidence calendar treats July as the summer semester.
		query = query.Joins(`CROSS JOIN LATERAL (
			SELECT EXTRACT(YEAR FROM a.timebegin)::int -
				CASE WHEN EXTRACT(MONTH FROM a.timebegin) < 8 THEN 1 ELSE 0 END AS start_year,
				CASE
					WHEN EXTRACT(MONTH FROM a.timebegin) = 7 THEN 3
					WHEN EXTRACT(MONTH FROM a.timebegin) BETWEEN 2 AND 6 THEN 2
					ELSE 1
				END AS semester
		) evidence_period`).Where("a.timebegin IS NOT NULL")
		if schoolYear != "" {
			query = query.Where("CONCAT(evidence_period.start_year, '-', evidence_period.start_year + 1) = ?", schoolYear)
		}
		if semester != nil {
			query = query.Where("evidence_period.semester = ?", *semester)
		}
	}
	return query
}

func (r *evidenceRepository) GetEvidenceFilterOptions(ctx context.Context) (*dto.EvidenceFilterOptions, error) {
	var options dto.EvidenceFilterOptions
	db := r.db.WithContext(ctx)
	faculties := db.Where("status = ?", 1).Order("name ASC")
	majors := db.Where("status = ?", 1).Order("name ASC")
	classes := db.Where("status = ?", 1).Order("name ASC")
	if classIDs, restricted := ctx.Value(evidenceReviewClassesKey{}).([]int64); restricted {
		classes = classes.Where("id IN ?", classIDs)
		majors = majors.Where("id IN (?)", db.Table("class").Select("idmajor").Where("id IN ?", classIDs))
		faculties = faculties.Where("id IN (?)", db.Table("class c").Select("m.idfaculty").
			Joins("JOIN major m ON m.id = c.idmajor").Where("c.id IN ?", classIDs))
	}
	if err := faculties.Find(&options.Faculties).Error; err != nil {
		return nil, err
	}
	if err := majors.Find(&options.Majors).Error; err != nil {
		return nil, err
	}
	if err := classes.Find(&options.Classes).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Order("year DESC, semester DESC, id DESC").Find(&options.SchoolYears).Error; err != nil {
		return nil, err
	}
	return &options, nil
}

func (r *evidenceRepository) GetEvidenceStats(ctx context.Context) (map[string]int64, error) {
	type stat struct {
		Status int
		Count  int64
	}
	var rows []stat
	err := RestrictEvidenceReview(r.db.WithContext(ctx).Model(&model.Evidence{}), "evidence").
		Select("status, COUNT(*) AS count").Group("status").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	stats := map[string]int64{"total": 0, "pending": 0, "approved": 0, "rejected": 0}
	for _, row := range rows {
		stats["total"] += row.Count
		switch row.Status {
		case 0:
			stats["pending"] = row.Count
		case 1:
			stats["approved"] = row.Count
		case 2:
			stats["rejected"] = row.Count
		}
	}
	return stats, nil
}

func (r *evidenceRepository) GetEvidenceDetail(ctx context.Context, evidenceID int64) (*model.Evidence, error) {
	var evidence model.Evidence
	err := RestrictEvidenceReview(r.db.WithContext(ctx), "evidence").
		Preload("ReviewHistory", func(db *gorm.DB) *gorm.DB {
			return db.Select(`evidence_review.*, CONCAT_WS(' ', reviewer.firstname, reviewer.lastname) AS reviewer_name`).
				Joins(`JOIN "User" reviewer ON reviewer.id = evidence_review.reviewer_id`).
				Order("evidence_review.id DESC")
		}).
		Preload("Registration.Student.User").
		Preload("Registration.Student.Class.Major.Faculty").
		Preload("Registration.Student.Class.ClassYears", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", 1).Order("idyear DESC")
		}).
		Preload("Registration.Student.Class.ClassYears.Year").
		Preload("Registration.Activity").
		First(&evidence, "id = ?", evidenceID).Error
	if err != nil {
		return nil, err
	}
	return &evidence, nil
}

func (r *evidenceRepository) ReviewPendingEvidences(ctx context.Context, reviewerID int64, evidenceIDs []int64, status model.EvidenceStatus, rejectionReason string) (int64, error) {
	var updatedCount int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing []model.Evidence
		if err := RestrictEvidenceReview(tx.Model(&model.Evidence{}), "evidence").Select("id", "status").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id IN ?", evidenceIDs).Order("id").Find(&existing).Error; err != nil {
			return err
		}
		if len(existing) != len(evidenceIDs) {
			return gorm.ErrRecordNotFound
		}
		result := tx.Model(&model.Evidence{}).
			Where("id IN ? AND status = ?", evidenceIDs, model.EvidenceStatusPending).
			Updates(map[string]any{"status": status, "rejection_reason": rejectionReason})
		if result.Error != nil {
			return result.Error
		}
		updatedCount = result.RowsAffected
		if updatedCount == 0 {
			return nil
		}
		history := make([]model.EvidenceReview, 0, updatedCount)
		for _, evidence := range existing {
			if evidence.Status == int(model.EvidenceStatusPending) {
				history = append(history, model.EvidenceReview{
					EvidenceID: evidence.ID, ReviewerID: reviewerID, PreviousStatus: model.EvidenceStatus(evidence.Status),
					NewStatus: status, Reason: rejectionReason,
				})
			}
		}
		if err := tx.CreateInBatches(&history, 100).Error; err != nil {
			return err
		}
		for _, evidence := range existing {
			if evidence.Status != int(model.EvidenceStatusPending) {
				continue
			}
			previousStatus := "pending"
			newStatus := "pending"
			if status == model.EvidenceStatusApproved {
				newStatus = "approved"
			} else if status == model.EvidenceStatusRejected {
				newStatus = "rejected"
			} else if status == model.EvidenceStatusNeedsSupplement {
				newStatus = "revision_required"
			}
			modernEvidence := tx.Exec(`
				UPDATE evidences SET status=?,rejection_reason=?,updated_at=LOCALTIMESTAMP
				WHERE id=?
			`, newStatus, rejectionReason, evidence.ID)
			if modernEvidence.Error != nil {
				return modernEvidence.Error
			}
			if modernEvidence.RowsAffected > 0 {
				if err := tx.Exec(`
					INSERT INTO evidence_reviews(evidence_id,reviewer_user_id,stage,previous_status,new_status,reason,reviewed_at)
					VALUES (?, ?, 'final', ?, ?, ?, LOCALTIMESTAMP)
				`, evidence.ID, reviewerID, previousStatus, newStatus, rejectionReason).Error; err != nil {
					return err
				}
			}
			if status == model.EvidenceStatusApproved {
				if err := tx.Exec(`
					INSERT INTO user_notification(user_id,event_key,related_activity_id,title,message,target_url)
					SELECT s.iduser,
					       'evidence-approved:'||e.id::text,
					       ar.idactivity,
					       'Minh chứng đã được duyệt',
					       'Minh chứng cho hoạt động "'||a.title||'" đã được duyệt.',
					       '/evidence'
					FROM evidence e
					JOIN activity_registration ar ON ar.id=e.idacregis
					JOIN student s ON s.id=ar.idstudent
					JOIN activity a ON a.id=ar.idactivity
					WHERE e.id=?
					ON CONFLICT(user_id,event_key) DO NOTHING
				`, evidence.ID).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	return updatedCount, err
}

func (r *evidenceRepository) SubmitEvidence(
	ctx context.Context,
	userID,
	activityID int64,
	data string,
) error {
	var registration struct {
		ID       int64 `gorm:"column:id"`
		Opened   bool  `gorm:"column:opened"`
		NotEnded bool  `gorm:"column:not_ended"`
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Table(`activity_registration ar`).
			Select(`ar.id, a.timebegin <= NOW() AS opened, a.timeend > NOW() AS not_ended`).
			Joins(`JOIN student s ON s.id = ar.idstudent`).
			Joins(`JOIN activity a ON a.id = ar.idactivity`).
			Where(`s.iduser = ? AND ar.idactivity = ? AND COALESCE(ar.status, 0) = 1 AND COALESCE(a.status, 0) <> 0`,
				userID, activityID).
			Clauses(clause.Locking{
				Strength: "UPDATE",
				Table:    clause.Table{Name: "ar"},
			}).
			Take(&registration).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrEvidenceNotRegistered
		}
		if err != nil {
			return err
		}
		if !registration.Opened || !registration.NotEnded {
			return ErrEvidenceWindowClosed
		}

		var evidenceID int64
		if err := tx.Table(`evidence`).
			Select(`id`).
			Where(`idacregis = ?`, registration.ID).
			Order(`id DESC`).
			Limit(1).
			Scan(&evidenceID).Error; err != nil {
			return err
		}
		if evidenceID != 0 {
			return tx.Exec(`
				UPDATE evidence
				SET data = ?, status = 0, submitat = NOW()
				WHERE id = ?
			`, data, evidenceID).Error
		}
		if err := tx.Exec(`LOCK TABLE evidence IN EXCLUSIVE MODE`).Error; err != nil {
			return err
		}
		if err := tx.Raw(`SELECT COALESCE(MAX(id), 0) + 1 FROM evidence`).Scan(&evidenceID).Error; err != nil {
			return err
		}
		return tx.Exec(`
			INSERT INTO evidence (id, submitat, data, status, idacregis)
			VALUES (?, NOW(), ?, 0, ?)
		`, evidenceID, data, registration.ID).Error
	})
}

func (r *evidenceRepository) GetStudentEvidence(
	ctx context.Context,
	userID,
	activityID int64,
) (*model.Evidence, error) {
	var evidence model.Evidence
	err := r.db.WithContext(ctx).Table(`evidence e`).
		Select(`e.id, e.data, e.status, e.idacregis`).
		Joins(`JOIN activity_registration ar ON ar.id = e.idacregis`).
		Joins(`JOIN student s ON s.id = ar.idstudent`).
		Joins(`JOIN activity a ON a.id = ar.idactivity`).
		Where(`s.iduser = ? AND ar.idactivity = ? AND COALESCE(ar.status, 0) = 1 AND a.timeend <= NOW()`,
			userID, activityID).
		Order(`e.id DESC`).
		Take(&evidence).Error
	if err != nil {
		return nil, err
	}
	return &evidence, nil
}
