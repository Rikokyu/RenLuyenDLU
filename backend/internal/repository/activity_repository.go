package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"renluyen-dlu-backend/internal/dto"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrActivityCodeConflict            = errors.New("activity code already exists")
	ErrActivityNotOwned                = errors.New("activity is not owned by this lecturer")
	ErrActivityCategoryInvalid         = errors.New("activity category is invalid")
	ErrActivitySemesterNotFound        = errors.New("activity semester not found")
	ErrActivityRegistrationClosed      = errors.New("activity registration is closed")
	ErrActivityPeriodRequired          = errors.New("an activity period is required")
	ErrActivityPeriodClosed            = errors.New("activity period registration is closed")
	ErrActivityClassNotAllocated       = errors.New("student class is not allocated to the activity period")
	ErrActivityClassFull               = errors.New("activity class allocation is full")
	ErrActivityPeriodHasRegistrations  = errors.New("activity period has registrations")
	ErrActivityHasPendingRegistrations = errors.New("activity has pending registrations")
	ErrActivityAlreadyRegistered       = errors.New("student is already registered")
	ErrActivityFull                    = errors.New("activity has no available slots")
	ErrRegistrationNotPending          = errors.New("activity registration is not pending")
)

var clauseLockUpdate = clause.Locking{Strength: "UPDATE"}

type ActivityRepository interface {
	ListActivities(ctx context.Context, query dto.ActivityQuery) ([]dto.ActivityListItem, int64, error)
	ListActivitySemesters(ctx context.Context) ([]dto.ActivitySemester, error)
	GetActivity(ctx context.Context, id int64) (*dto.ActivityListItem, error)
	CanManageActivities(ctx context.Context, userID int64) (bool, error)
	CanManageActivity(ctx context.Context, userID, activityID int64) (bool, error)
	CreateActivity(ctx context.Context, activity dto.ActivityMutation) (*dto.ActivityListItem, error)
	UpdateActivity(ctx context.Context, id int64, activity dto.ActivityMutation) (*dto.ActivityListItem, error)
	DeleteActivity(ctx context.Context, id, userID int64) error
	RegisterStudent(ctx context.Context, activityID, userID int64, periodID *int64) (*dto.ActivityRegistrationResult, error)
	ListPendingRegistrations(ctx context.Context, activityID int64) ([]dto.ActivityRegistrationListItem, error)
	ReviewRegistration(ctx context.Context, activityID, registrationID int64, status int) error
}

func replaceActivityPeriods(tx *gorm.DB, activityID int64, periods []dto.ActivityPeriodMutation) error {
	var existing []activityPeriodRecord
	if err := tx.Table("activity_period").Where("activity_id = ?", activityID).Find(&existing).Error; err != nil {
		return err
	}
	existingIDs := make(map[int64]struct{}, len(existing))
	for _, period := range existing {
		existingIDs[period.ID] = struct{}{}
	}
	keptIDs := make(map[int64]struct{}, len(periods))
	newPeriods := make([]dto.ActivityPeriodMutation, 0, len(periods))
	for _, period := range periods {
		if period.ID == 0 {
			newPeriods = append(newPeriods, period)
			continue
		}
		if _, exists := existingIDs[period.ID]; !exists {
			return gorm.ErrRecordNotFound
		}
		result := tx.Table("activity_period").
			Where("id = ? AND activity_id = ?", period.ID, activityID).
			Updates(map[string]any{
				"name":               period.Name,
				"location":           period.Location,
				"registration_begin": period.RegistrationBegin,
				"registration_end":   period.RegistrationEnd,
				"time_begin":         period.TimeBegin,
				"time_end":           period.TimeEnd,
				"capacity":           period.Capacity,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Table("activity_period_class_allocation").
			Where("period_id = ?", period.ID).Delete(&activityClassAllocationRecord{}).Error; err != nil {
			return err
		}
		if err := saveActivityClassAllocations(tx, period.ID, period.ClassAllocations); err != nil {
			return err
		}
		keptIDs[period.ID] = struct{}{}
	}
	for periodID := range existingIDs {
		if _, keep := keptIDs[periodID]; keep {
			continue
		}
		var registrationCount int64
		if err := tx.Table("activity_registration").
			Where("period_id = ?", periodID).Count(&registrationCount).Error; err != nil {
			return err
		}
		if registrationCount > 0 {
			return ErrActivityPeriodHasRegistrations
		}
		if err := tx.Table("activity_period").Where("id = ?", periodID).Delete(&activityPeriodRecord{}).Error; err != nil {
			return err
		}
	}
	return saveActivityPeriods(tx, activityID, newPeriods)
}

func syncActivityReviewerAssignments(tx *gorm.DB, activityID, assignedBy int64, allowed *bool) error {
	var isAllowed bool
	if allowed != nil {
		isAllowed = *allowed
	} else if err := tx.Table("activity").
		Select("COALESCE(allow_class_evidence_approval, FALSE)").
		Where("id = ?", activityID).
		Scan(&isAllowed).Error; err != nil {
		return err
	}
	if !isAllowed {
		return tx.Exec(`
			UPDATE activity_reviewer_assignment
			SET is_active = FALSE, ended_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
			WHERE activity_id = ? AND is_active
		`, activityID).Error
	}

	var classIDs []int64
	if err := tx.Table("activity_period_class_allocation pca").
		Select("DISTINCT pca.class_id").
		Joins("JOIN activity_period ap ON ap.id = pca.period_id").
		Where("ap.activity_id = ?", activityID).
		Pluck("pca.class_id", &classIDs).Error; err != nil {
		return err
	}
	if len(classIDs) == 0 {
		if err := tx.Table("class").
			Select("id").
			Where("status = ?", 1).
			Pluck("id", &classIDs).Error; err != nil {
			return err
		}
	}
	if len(classIDs) == 0 {
		return nil
	}

	if err := tx.Exec(`
		UPDATE activity_reviewer_assignment
		SET is_active = FALSE, ended_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE activity_id = ? AND is_active
		  AND class_id NOT IN ?
	`, activityID, classIDs).Error; err != nil {
		return err
	}

	if err := tx.Exec(`
		INSERT INTO activity_reviewer_assignment
			(activity_id, class_id, reviewer_user_id, review_stage, assigned_by, started_at, is_active)
		SELECT DISTINCT a.id, c.id, l.iduser, 'FINAL', ?, CURRENT_TIMESTAMP, TRUE
		FROM activity a
		JOIN class c ON c.status = 1 AND c.id IN ?
		JOIN lecturer l ON l.id = c.idlecturer
		WHERE a.id = ? AND l.iduser IS NOT NULL
		  AND NOT EXISTS (
			SELECT 1 FROM activity_reviewer_assignment era
			WHERE era.activity_id = a.id
			  AND era.class_id = c.id
			  AND era.reviewer_user_id = l.iduser
			  AND era.review_stage = 'FINAL'
			  AND era.is_active
		  )
	`, assignedBy, classIDs, activityID).Error; err != nil {
		return err
	}

	return tx.Exec(`
		INSERT INTO activity_reviewer_assignment
			(activity_id, class_id, reviewer_user_id, review_stage, assigned_by, started_at, is_active)
		SELECT DISTINCT a.id, c.id, officer.iduser, 'PRELIMINARY', ?, CURRENT_TIMESTAMP, TRUE
		FROM activity a
		JOIN student officer ON COALESCE(officer.is_in_class, TRUE)
			AND officer.idclass IN ?
			AND officer.iduser IS NOT NULL
		JOIN class c ON c.id = officer.idclass
		WHERE a.id = ?
		  AND (
			COALESCE(officer.class_role_id, 0) IN (1, 2)
			OR EXISTS (
				SELECT 1 FROM user_post up
				JOIN post p ON p.id = up.idpost
				WHERE up.iduser = officer.iduser
				  AND p.status = 1
				  AND lower(p.name) IN ('lớp trưởng', 'bí thư lớp')
			)
		  )
		  AND NOT EXISTS (
			SELECT 1 FROM activity_reviewer_assignment era
			WHERE era.activity_id = a.id
			  AND era.class_id = c.id
			  AND era.reviewer_user_id = officer.iduser
			  AND era.review_stage = 'PRELIMINARY'
			  AND era.is_active
		  )
	`, assignedBy, classIDs, activityID).Error
}

type activityRepository struct {
	db *gorm.DB
}

const validActivitySchoolYearFilter = `CASE
	WHEN year ~ '^[0-9]{4}-[0-9]{4}$'
		THEN right(year, 4)::integer = left(year, 4)::integer + 1
	ELSE FALSE
END AND semester BETWEEN 1 AND 3`

func NewActivityRepository(db *gorm.DB) ActivityRepository {
	return &activityRepository{db: db}
}

func (r *activityRepository) ListActivitySemesters(ctx context.Context) ([]dto.ActivitySemester, error) {
	var semesters []dto.ActivitySemester
	err := r.db.WithContext(ctx).
		Table("school_year").
		Select("id, year, semester").
		Where(validActivitySchoolYearFilter).
		Order("year DESC, semester DESC, id DESC").
		Find(&semesters).Error
	return semesters, err
}

func validateActivitySemester(tx *gorm.DB, schoolYearID int64) error {
	var count int64
	if err := tx.Table("school_year").
		Where("id = ? AND "+validActivitySchoolYearFilter, schoolYearID).
		Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrActivitySemesterNotFound
	}
	return nil
}

const activityListSelect = `
	a.id AS id,
	a.activity_code AS activity_code,
	a.title AS title,
	COALESCE(CONCAT_WS(' ', u.firstname, u.lastname), '') AS organizer,
	COALESCE(a.activity_category, '') AS activity_category,
	COALESCE(a.participation_type, 'Tự nguyện') AS participation_type,
	a.school_year_id AS school_year_id,
	a.timebegin AS time_begin,
	a.timeend AS time_end,
	COALESCE(a.slot, 0) AS slot,
	(SELECT COUNT(*) FROM activity_registration ar
	 WHERE ar.idactivity = a.id AND COALESCE(ar.status, 0) = 1) AS registered_count,
	COALESCE(a.score, 0) AS score,
	COALESCE(a.status, 0) AS status,
	COALESCE(a.detail, '') AS detail,
	a.iduser AS user_id,
	COALESCE(a.is_draft, FALSE) AS is_draft,
	COALESCE(a.requires_registration_approval, FALSE) AS requires_approval,
	COALESCE(a.allow_class_evidence_approval, FALSE) AS allow_class_evidence_approval,
	COALESCE(
		NULLIF((
			SELECT ap.location
			FROM activity_period ap
			WHERE ap.activity_id = a.id
			ORDER BY ap.id
			LIMIT 1
		), ''),
		COALESCE(activity_location.location, '')
	) AS location
`

const activityLocationJoin = `
	LEFT JOIN LATERAL (
		SELECT NULLIF(CONCAT_WS(', ',
			NULLIF(ad.building, ''),
			NULLIF(ad.note, ''),
			NULLIF(addr.number, ''),
			NULLIF(addr.street, ''),
			NULLIF(addr.ward, ''),
			NULLIF(addr.district, ''),
			NULLIF(addr.city, '')
		), '') AS location
		FROM address_activity aa
		JOIN address_detail ad ON ad.id = aa.idadd_detail
		LEFT JOIN address addr ON addr.id = ad.idaddress
		WHERE aa.idactivity = a.id
		ORDER BY aa.idadd_detail
		LIMIT 1
	) activity_location ON TRUE
`

func (r *activityRepository) ListActivities(
	ctx context.Context,
	req dto.ActivityQuery,
) ([]dto.ActivityListItem, int64, error) {
	var items []dto.ActivityListItem
	var total int64
	query := r.db.WithContext(ctx).
		Table(`activities a`).
		Joins(`LEFT JOIN "User" u ON u.id = a.created_by`).
		Joins(`LEFT JOIN activity_categories ac ON ac.id = a.category_id`)
	if !req.IncludeArchived {
		query = query.Where(`a.status <> 'archived' AND a.status <> 'cancelled'`)
	}
	if !req.IncludeDrafts || req.DraftOwnerID == 0 {
		query = query.Where(`a.status <> 'draft'`)
	} else if req.DraftOwnerID > 0 {
		query = query.Where(`a.status <> 'draft' OR a.created_by = ?`, req.DraftOwnerID)
	}

	if req.Search != "" {
		pattern := "%" + strings.TrimSpace(req.Search) + "%"
		query = query.Where(`
			a.activity_code ILIKE ?
			OR a.activity_name ILIKE ?
			OR COALESCE(a.description, '') ILIKE ?
			OR CONCAT_WS(' ', u.firstname, u.lastname) ILIKE ?
		`, pattern, pattern, pattern, pattern)
	}
	if req.Status != nil {
		statusText := "published"
		if *req.Status == 0 {
			statusText = "cancelled"
		} else if *req.Status == 2 {
			statusText = "pending_approval"
		}
		query = query.Where(`a.status = ?`, statusText)
	}
	if req.FromDate != "" {
		query = query.Where(`EXISTS (SELECT 1 FROM activity_sessions s WHERE s.activity_id=a.id AND s.start_at >= ?::date)`, req.FromDate)
	}
	if req.ToDate != "" {
		query = query.Where(`EXISTS (SELECT 1 FROM activity_sessions s WHERE s.activity_id=a.id AND s.start_at < (?::date + INTERVAL '1 day'))`, req.ToDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Select(`
		a.id AS id,
		a.activity_code AS activity_code,
		a.activity_name AS title,
		COALESCE(CONCAT_WS(' ', u.firstname, u.lastname), '') AS organizer,
		COALESCE(ac.name, '') AS activity_category,
		COALESCE((SELECT legacy.participation_type FROM activity legacy WHERE legacy.id=a.id), 'Tự nguyện') AS participation_type,
		(SELECT legacy.school_year_id FROM activity legacy WHERE legacy.id=a.id) AS school_year_id,
		COALESCE((SELECT MIN(s.start_at) FROM activity_sessions s WHERE s.activity_id=a.id), LOCALTIMESTAMP) AS time_begin,
		COALESCE((SELECT MAX(s.end_at) FROM activity_sessions s WHERE s.activity_id=a.id), LOCALTIMESTAMP) AS time_end,
		COALESCE((SELECT SUM(s.capacity) FROM activity_sessions s WHERE s.activity_id=a.id), 0) AS slot,
		COALESCE((SELECT COUNT(*) FROM participations p JOIN activity_sessions s ON s.id=p.session_id
		 WHERE s.activity_id=a.id AND p.registration_status='approved'), 0) AS registered_count,
		COALESCE((SELECT legacy.score FROM activity legacy WHERE legacy.id=a.id), 0) AS score,
		CASE WHEN a.status='published' THEN 1 WHEN a.status='pending_approval' THEN 2 ELSE 0 END AS status,
		COALESCE(a.description, '') AS detail,
		a.created_by AS user_id,
		COALESCE((SELECT legacy.is_draft FROM activity legacy WHERE legacy.id=a.id), a.status='draft') AS is_draft,
		COALESCE((SELECT legacy.requires_registration_approval FROM activity legacy WHERE legacy.id=a.id), FALSE) AS requires_approval,
		COALESCE((SELECT legacy.allow_class_evidence_approval FROM activity legacy WHERE legacy.id=a.id), FALSE) AS allow_class_evidence_approval,
		COALESCE((SELECT s.location FROM activity_sessions s WHERE s.activity_id=a.id ORDER BY s.id LIMIT 1), '') AS location
	`).
		Order(`
			CASE
				WHEN UPPER(a.activity_code) ~ '^ACT[0-9]+$'
				THEN SUBSTRING(UPPER(a.activity_code) FROM '^ACT([0-9]+)$')::NUMERIC
				ELSE NULL
			END ASC NULLS LAST,
			UPPER(a.activity_code) ASC,
			a.id ASC
		`).
		Scan(&items).Error
	if err != nil {
		return nil, 0, err
	}
	if err := r.loadActivityPeriods(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *activityRepository) GetActivity(
	ctx context.Context,
	id int64,
) (*dto.ActivityListItem, error) {
	var item dto.ActivityListItem
	err := r.db.WithContext(ctx).
		Table(`activities a`).
		Joins(`LEFT JOIN "User" u ON u.id = a.created_by`).
		Joins(`LEFT JOIN activity_categories ac ON ac.id = a.category_id`).
		Where(`a.id = ?`, id).
		Select(`
			a.id AS id,
			a.activity_code AS activity_code,
			a.activity_name AS title,
			COALESCE(CONCAT_WS(' ', u.firstname, u.lastname), '') AS organizer,
			COALESCE(ac.name, '') AS activity_category,
			COALESCE((SELECT legacy.participation_type FROM activity legacy WHERE legacy.id=a.id), 'Tự nguyện') AS participation_type,
			(SELECT legacy.school_year_id FROM activity legacy WHERE legacy.id=a.id) AS school_year_id,
			COALESCE((SELECT MIN(s.start_at) FROM activity_sessions s WHERE s.activity_id=a.id), LOCALTIMESTAMP) AS time_begin,
			COALESCE((SELECT MAX(s.end_at) FROM activity_sessions s WHERE s.activity_id=a.id), LOCALTIMESTAMP) AS time_end,
			COALESCE((SELECT SUM(s.capacity) FROM activity_sessions s WHERE s.activity_id=a.id), 0) AS slot,
			COALESCE((SELECT COUNT(*) FROM participations p JOIN activity_sessions s ON s.id=p.session_id
			 WHERE s.activity_id=a.id AND p.registration_status='approved'), 0) AS registered_count,
			COALESCE((SELECT legacy.score FROM activity legacy WHERE legacy.id=a.id), 0) AS score,
			CASE WHEN a.status='published' THEN 1 WHEN a.status='pending_approval' THEN 2 ELSE 0 END AS status,
			COALESCE(a.description, '') AS detail,
			a.created_by AS user_id,
			COALESCE((SELECT legacy.is_draft FROM activity legacy WHERE legacy.id=a.id), a.status='draft') AS is_draft,
			COALESCE((SELECT legacy.requires_registration_approval FROM activity legacy WHERE legacy.id=a.id), FALSE) AS requires_approval,
			COALESCE((SELECT legacy.allow_class_evidence_approval FROM activity legacy WHERE legacy.id=a.id), FALSE) AS allow_class_evidence_approval,
			COALESCE((SELECT s.location FROM activity_sessions s WHERE s.activity_id=a.id ORDER BY s.id LIMIT 1), '') AS location
		`).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	if err := r.loadActivityPeriods(ctx, []dto.ActivityListItem{item}); err != nil {
		return nil, err
	}
	return &item, nil
}

type activityPeriodRecord struct {
	ID                int64     `gorm:"column:id"`
	ActivityID        int64     `gorm:"column:activity_id"`
	Name              string    `gorm:"column:name"`
	Location          string    `gorm:"column:location"`
	RegistrationBegin time.Time `gorm:"column:registration_begin"`
	RegistrationEnd   time.Time `gorm:"column:registration_end"`
	TimeBegin         time.Time `gorm:"column:time_begin"`
	TimeEnd           time.Time `gorm:"column:time_end"`
	Capacity          int       `gorm:"column:capacity"`
	RegisteredCount   int64     `gorm:"column:registered_count"`
}

type activityClassAllocationRecord struct {
	ClassCode       string `gorm:"column:class_code"`
	Capacity        int    `gorm:"column:capacity"`
	RegisteredCount int64  `gorm:"column:registered_count"`
}

func (r *activityRepository) loadActivityPeriods(ctx context.Context, items []dto.ActivityListItem) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(items))
	indexByActivity := make(map[int64]int, len(items))
	for index := range items {
		items[index].Periods = []dto.ActivityPeriod{}
		ids = append(ids, items[index].ID)
		indexByActivity[items[index].ID] = index
	}
	var periods []activityPeriodRecord
	if err := r.db.WithContext(ctx).Raw(`
		SELECT ap.id, ap.activity_id, ap.name, ap.location,
		       ap.registration_begin, ap.registration_end,
		       ap.time_begin, ap.time_end, ap.capacity,
		(SELECT COUNT(*) FROM activity_registration ar
		 WHERE ar.period_id=ap.id AND ar.status=1) AS registered_count
		FROM activity_period ap
		WHERE ap.activity_id IN ?
		ORDER BY ap.activity_id,ap.id
		`, ids).Scan(&periods).Error; err != nil {
		return err
	}
	periodIDs := make([]int64, 0, len(periods))
	for _, period := range periods {
		periodIDs = append(periodIDs, period.ID)
	}
	allocationsByPeriod := make(map[int64][]dto.ActivityClassAllocation)
	if len(periodIDs) > 0 {
		var allocations []struct {
			PeriodID        int64  `gorm:"column:period_id"`
			ClassCode       string `gorm:"column:class_code"`
			Capacity        int    `gorm:"column:capacity"`
			RegisteredCount int64  `gorm:"column:registered_count"`
		}
		if err := r.db.WithContext(ctx).Table("activity_period_class_allocation pca").
			Select(`pca.period_id, c.class_code, pca.capacity,
				(SELECT COUNT(*) FROM participations p
				 JOIN student s ON s.id=p.student_id
				 WHERE p.session_id=pca.period_id AND p.registration_status='approved' AND s.idclass=pca.class_id) AS registered_count`).
			Joins("JOIN class c ON c.id=pca.class_id").
			Where("pca.period_id IN ?", periodIDs).
			Order("c.class_code").
			Scan(&allocations).Error; err != nil {
			return err
		}
		for _, allocation := range allocations {
			allocationsByPeriod[allocation.PeriodID] = append(
				allocationsByPeriod[allocation.PeriodID],
				dto.ActivityClassAllocation{
					ClassCode:       allocation.ClassCode,
					Capacity:        allocation.Capacity,
					RegisteredCount: allocation.RegisteredCount,
				},
			)
		}
	}
	for _, period := range periods {
		index, exists := indexByActivity[period.ActivityID]
		if !exists {
			continue
		}
		items[index].Periods = append(items[index].Periods, dto.ActivityPeriod{
			ID:                period.ID,
			Name:              period.Name,
			Location:          period.Location,
			RegistrationBegin: period.RegistrationBegin,
			RegistrationEnd:   period.RegistrationEnd,
			TimeBegin:         period.TimeBegin,
			TimeEnd:           period.TimeEnd,
			Capacity:          period.Capacity,
			RegisteredCount:   period.RegisteredCount,
			ClassAllocations:  allocationsByPeriod[period.ID],
		})
	}
	attachmentsByPeriod := make(map[int64][]dto.ActivityAttachment)
	if len(periodIDs) > 0 {
		legacyPeriodToTarget := make(map[int64]int64)
		var legacyPeriods []activityPeriodRecord
		if err := r.db.WithContext(ctx).Table("activity_period").
			Select("id,activity_id").
			Where("activity_id IN ?", ids).Order("activity_id,id").Find(&legacyPeriods).Error; err != nil {
			return err
		}
		for _, targetPeriod := range periods {
			for _, legacyPeriod := range legacyPeriods {
				if targetPeriod.ActivityID == legacyPeriod.ActivityID && targetPeriod.ID == legacyPeriod.ID {
					legacyPeriodToTarget[legacyPeriod.ID] = targetPeriod.ID
				}
			}
		}
		for _, targetPeriod := range periods {
			var legacyMatches []activityPeriodRecord
			for _, legacyPeriod := range legacyPeriods {
				if legacyPeriod.ActivityID == targetPeriod.ActivityID {
					legacyMatches = append(legacyMatches, legacyPeriod)
				}
			}
			targetMatches := 0
			for _, candidate := range periods {
				if candidate.ActivityID == targetPeriod.ActivityID && candidate.ID <= targetPeriod.ID {
					targetMatches++
				}
			}
			if targetMatches > 0 && targetMatches <= len(legacyMatches) {
				legacyPeriodToTarget[legacyMatches[targetMatches-1].ID] = targetPeriod.ID
			}
		}
		var attachments []struct {
			ID          int64  `gorm:"column:id"`
			ActivityID  int64  `gorm:"column:activity_id"`
			PeriodID    int64  `gorm:"column:period_id"`
			Filename    string `gorm:"column:filename"`
			ContentType string `gorm:"column:content_type"`
			Size        int64  `gorm:"column:file_size"`
		}
		if err := r.db.WithContext(ctx).Table("activity_attachment").
			Select("id, activity_id, period_id, filename, content_type, file_size").
			Where("activity_id IN ?", ids).Order("id").Find(&attachments).Error; err != nil {
			return err
		}
		for _, attachment := range attachments {
			periodID := attachment.PeriodID
			if mapped, ok := legacyPeriodToTarget[periodID]; ok {
				periodID = mapped
			}
			attachmentsByPeriod[periodID] = append(attachmentsByPeriod[periodID], dto.ActivityAttachment{
				ID:          attachment.ID,
				PeriodID:    &periodID,
				Filename:    attachment.Filename,
				ContentType: attachment.ContentType,
				Size:        attachment.Size,
				DownloadURL: fmt.Sprintf("/api/v1/activities/%d/attachments/%d", attachment.ActivityID, attachment.ID),
			})
		}
	}
	for activityIndex := range items {
		for periodIndex := range items[activityIndex].Periods {
			period := &items[activityIndex].Periods[periodIndex]
			period.Attachments = attachmentsByPeriod[period.ID]
			if period.ClassAllocations == nil {
				period.ClassAllocations = []dto.ActivityClassAllocation{}
			}
		}
	}
	return nil
}

func syncTargetActivity(tx *gorm.DB, activityID int64, input dto.ActivityMutation) error {
	status := "published"
	if input.IsDraft != nil && *input.IsDraft {
		status = "draft"
	}
	categoryCode := "academic"
	switch input.ActivityCategory {
	case "Tình nguyện":
		categoryCode = "volunteer"
	case "Kỹ năng", "Hướng nghiệp":
		categoryCode = "skills"
	case "Văn – Thể – Mỹ", "Thể thao", "Đoàn – Hội", "Cuộc thi":
		categoryCode = "culture_sports_art"
	}
	if err := tx.Exec(`
		INSERT INTO activities(id,activity_code,activity_name,category_id,description,status,created_by,created_at,updated_at)
		SELECT ?, ?, ?, ac.id, ?, ?, ?, LOCALTIMESTAMP, LOCALTIMESTAMP
		FROM activity_categories ac
		WHERE ac.code=?
		ON CONFLICT(id) DO UPDATE SET
			activity_code=EXCLUDED.activity_code,
			activity_name=EXCLUDED.activity_name,
			category_id=EXCLUDED.category_id,
			description=EXCLUDED.description,
			status=EXCLUDED.status,
			updated_at=LOCALTIMESTAMP
	`, activityID, input.ActivityCode, input.Title, input.Detail, status, input.UserID, categoryCode).Error; err != nil {
		return err
	}
	var periods []activityPeriodRecord
	if err := tx.Table("activity_period").Where("activity_id=?", activityID).Find(&periods).Error; err != nil {
		return err
	}
	for _, period := range periods {
		if err := tx.Exec(`
			INSERT INTO activity_sessions(id,activity_id,session_name,capacity,location,specific_location,
				registration_start_at,registration_end_at,start_at,end_at,evidence_deadline_at,requires_evidence,status)
			VALUES (?, ?, ?, ?, ?, '', ?, ?, ?, ?, ?, FALSE, ?)
			ON CONFLICT(id) DO UPDATE SET
				session_name=EXCLUDED.session_name,capacity=EXCLUDED.capacity,location=EXCLUDED.location,
				registration_start_at=EXCLUDED.registration_start_at,registration_end_at=EXCLUDED.registration_end_at,
				start_at=EXCLUDED.start_at,end_at=EXCLUDED.end_at,status=EXCLUDED.status,updated_at=LOCALTIMESTAMP
		`, period.ID, activityID, period.Name, period.Capacity, period.Location,
			period.RegistrationBegin, period.RegistrationEnd, period.TimeBegin, period.TimeEnd, period.TimeEnd, status).Error; err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM session_target_classes WHERE session_id=?`, period.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO session_target_classes(session_id,class_id,capacity)
			SELECT pca.period_id,pca.class_id,pca.capacity
			FROM activity_period_class_allocation pca
			WHERE pca.period_id=?
			ON CONFLICT(session_id,class_id) DO UPDATE SET capacity=EXCLUDED.capacity
		`, period.ID).Error; err != nil {
			return err
		}
	}
	return nil
}

func saveActivityPeriods(tx *gorm.DB, activityID int64, periods []dto.ActivityPeriodMutation) error {
	if len(periods) == 0 {
		return nil
	}
	for _, period := range periods {
		record := activityPeriodRecord{
			ActivityID:        activityID,
			Name:              period.Name,
			Location:          period.Location,
			RegistrationBegin: period.RegistrationBegin,
			RegistrationEnd:   period.RegistrationEnd,
			TimeBegin:         period.TimeBegin,
			TimeEnd:           period.TimeEnd,
			Capacity:          period.Capacity,
		}
		if err := tx.Table("activity_period").Omit("RegisteredCount").Create(&record).Error; err != nil {
			return err
		}
		if err := saveActivityClassAllocations(tx, record.ID, period.ClassAllocations); err != nil {
			return err
		}
	}
	return nil
}

func saveActivityClassAllocations(
	tx *gorm.DB,
	periodID int64,
	allocations []dto.ActivityClassAllocationMutation,
) error {
	if len(allocations) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(allocations))
	for _, allocation := range allocations {
		classCode := strings.ToUpper(strings.TrimSpace(allocation.ClassCode))
		if classCode == "" || allocation.Capacity <= 0 {
			return ErrActivityClassNotAllocated
		}
		if _, exists := seen[classCode]; exists {
			return ErrActivityClassNotAllocated
		}
		seen[classCode] = struct{}{}
		var classID int64
		if err := tx.Table("class").
			Select("id").
			Where("upper(class_code) = ? AND COALESCE(status, 1) <> 0", classCode).
			Take(&classID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO activity_period_class_allocation (period_id, class_id, capacity)
			VALUES (?, ?, ?)
		`, periodID, classID, allocation.Capacity).Error; err != nil {
			return err
		}
	}
	return nil
}

func periodClassCapacity(tx *gorm.DB, periodID int64, classID *int64) (int, bool, error) {
	var allocationCount int64
	if err := tx.Table("activity_period_class_allocation").
		Where("period_id = ?", periodID).Count(&allocationCount).Error; err != nil {
		return 0, false, err
	}
	if allocationCount == 0 {
		return 0, false, nil
	}
	if classID == nil {
		return 0, true, ErrActivityClassNotAllocated
	}
	var capacity int
	err := tx.Table("activity_period_class_allocation").
		Select("capacity").
		Where("period_id = ? AND class_id = ?", periodID, *classID).
		Take(&capacity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, true, ErrActivityClassNotAllocated
	}
	if err != nil {
		return 0, true, err
	}
	return capacity, true, nil
}

func boolValue(value *bool) bool {
	return value != nil && *value
}

func (r *activityRepository) CanManageActivities(ctx context.Context, userID int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table(`"User" u`).
		Joins(`JOIN role r ON r.id = u.idrole`).
		Where(`u.id = ?`, userID).
		Where(`COALESCE(u.status, 1) <> 0 AND COALESCE(r.status, 1) <> 0`).
		Where(`(
			u.idrole IN (1, 2)
			OR (
				u.idrole = 3
				AND EXISTS (SELECT 1 FROM lecturer l WHERE l.iduser = u.id)
			)
		)`).
		Count(&count).Error
	return count > 0, err
}

func (r *activityRepository) CanManageActivity(ctx context.Context, userID, activityID int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table(`activity a`).
		Joins(`JOIN "User" u ON u.id = ?`, userID).
		Joins(`JOIN role r ON r.id = u.idrole`).
		Where(`a.id = ? AND COALESCE(a.status, 0) <> 0`, activityID).
		Where(`COALESCE(u.status, 1) <> 0 AND COALESCE(r.status, 1) <> 0`).
		Where(`(u.idrole IN (1, 2) OR (u.idrole = 3 AND a.iduser = u.id))`).
		Count(&count).Error
	return count > 0, err
}

func (r *activityRepository) CreateActivity(
	ctx context.Context,
	input dto.ActivityMutation,
) (*dto.ActivityListItem, error) {
	var id int64
	var activityCode string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`LOCK TABLE activity IN EXCLUSIVE MODE`).Error; err != nil {
			return err
		}
		if err := validateActivitySemester(tx, input.SchoolYearID); err != nil {
			return err
		}
		var nextActivityNumber int64
		if err := tx.Raw(`
			SELECT COALESCE(MAX(SUBSTRING(UPPER(activity_code) FROM '^ACT([0-9]+)$')::BIGINT), 0) + 1
			FROM activity
			WHERE UPPER(activity_code) ~ '^ACT[0-9]+$'
		`).Scan(&nextActivityNumber).Error; err != nil {
			return err
		}
		activityCode = fmt.Sprintf("ACT%02d", nextActivityNumber)
		if err := tx.Raw(`SELECT COALESCE(MAX(id), 0) + 1 FROM activity`).Scan(&id).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO activity
				(id, activity_code, title, activity_category, participation_type, timebegin, timeend, slot, detail, score, status, iduser,
				 is_draft, requires_registration_approval, allow_class_evidence_approval, school_year_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?)
		`, id, activityCode, input.Title, input.ActivityCategory, input.ParticipationType, input.TimeBegin, input.TimeEnd,
			input.Slot, input.Detail, input.Score, input.UserID,
			boolValue(input.IsDraft), boolValue(input.RequiresApproval), boolValue(input.AllowClassEvidenceApproval), input.SchoolYearID).Error; err != nil {
			return err
		}
		if len(input.Periods) == 0 {
			if err := attachActivityLocationText(tx, id, input.Location); err != nil {
				return err
			}
		}
		if err := saveActivityPeriods(tx, id, input.Periods); err != nil {
			return err
		}
		if err := syncTargetActivity(tx, id, input); err != nil {
			return err
		}
		if input.IsArchived != nil && *input.IsArchived {
			if err := tx.Exec(`UPDATE activity SET status=0,is_draft=FALSE WHERE id=?`, id).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE activities SET status='archived',updated_at=LOCALTIMESTAMP WHERE id=?`, id).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE activity_sessions SET status='archived',updated_at=LOCALTIMESTAMP WHERE activity_id=?`, id).Error; err != nil {
				return err
			}
		}
		if err := syncActivityReviewerAssignments(tx, id, input.UserID, input.AllowClassEvidenceApproval); err != nil {
			return err
		}
		if !boolValue(input.IsDraft) {
			return notifyActivityPublished(tx, id, input.UserID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetActivity(ctx, id)
}

func (r *activityRepository) UpdateActivity(
	ctx context.Context,
	id int64,
	input dto.ActivityMutation,
) (*dto.ActivityListItem, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var activity struct {
			ID      int64 `gorm:"column:id"`
			UserID  int64 `gorm:"column:iduser"`
			IsDraft bool  `gorm:"column:is_draft"`
		}
		if err := tx.Table(`activity`).
			Select(`id, iduser, COALESCE(is_draft, FALSE) AS is_draft`).
			Where(`id = ? AND COALESCE(status, 0) <> 0`, id).
			Clauses(clauseLockUpdate).
			Take(&activity).Error; err != nil {
			return err
		}
		if activity.UserID != input.UserID {
			canManageAll, err := canManageAllActivities(tx, input.UserID)
			if err != nil {
				return err
			}
			if !canManageAll {
				return ErrActivityNotOwned
			}
		}
		if err := validateActivitySemester(tx, input.SchoolYearID); err != nil {
			return err
		}
		if (input.IsDraft != nil && *input.IsDraft) ||
			(input.RequiresApproval != nil && !*input.RequiresApproval) {
			var pendingCount int64
			if err := tx.Table("activity_registration").
				Where("idactivity = ? AND status = 2", id).
				Count(&pendingCount).Error; err != nil {
				return err
			}
			if pendingCount > 0 {
				return ErrActivityHasPendingRegistrations
			}
		}
		var duplicate int64
		if err := tx.Table(`activity`).
			Where(`lower(activity_code) = lower(?) AND id <> ?`, input.ActivityCode, id).
			Count(&duplicate).Error; err != nil {
			return err
		}
		if duplicate > 0 {
			return ErrActivityCodeConflict
		}
		result := tx.Exec(`
			UPDATE activity
			SET activity_code = ?, title = ?, activity_category = ?, participation_type = ?, timebegin = ?, timeend = ?,
			    slot = ?, detail = ?, score = ?, is_draft = COALESCE(?, is_draft),
			    requires_registration_approval = COALESCE(?, requires_registration_approval),
			    allow_class_evidence_approval = COALESCE(?, allow_class_evidence_approval),
			    school_year_id = ?
			WHERE id = ? AND COALESCE(status, 0) <> 0
		`, input.ActivityCode, input.Title, input.ActivityCategory, input.ParticipationType, input.TimeBegin, input.TimeEnd,
			input.Slot, input.Detail, input.Score, input.IsDraft, input.RequiresApproval, input.AllowClassEvidenceApproval, input.SchoolYearID, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if len(input.Periods) == 0 && (input.Location != "" || input.AddressDetailID != nil) {
			if err := tx.Table(`address_activity`).
				Where(`idactivity = ?`, id).
				Delete(&struct{}{}).Error; err != nil {
				return err
			}
			if input.Location != "" {
				if err := attachActivityLocationText(tx, id, input.Location); err != nil {
					return err
				}
			} else if err := attachActivityLocation(tx, id, input.AddressDetailID); err != nil {
				return err
			}
		}
		if input.Periods != nil {
			if err := replaceActivityPeriods(tx, id, input.Periods); err != nil {
				return err
			}
		}
		if err := syncTargetActivity(tx, id, input); err != nil {
			return err
		}
		if input.IsArchived != nil && *input.IsArchived {
			if err := tx.Exec(`UPDATE activity SET status=0,is_draft=FALSE WHERE id=?`, id).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE activities SET status='archived',updated_at=LOCALTIMESTAMP WHERE id=?`, id).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE activity_sessions SET status='archived',updated_at=LOCALTIMESTAMP WHERE activity_id=?`, id).Error; err != nil {
				return err
			}
		}
		if err := syncActivityReviewerAssignments(tx, id, input.UserID, input.AllowClassEvidenceApproval); err != nil {
			return err
		}
		isDraft := activity.IsDraft
		if input.IsDraft != nil {
			isDraft = *input.IsDraft
		}
		if activity.IsDraft && !isDraft {
			return notifyActivityPublished(tx, id, input.UserID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetActivity(ctx, id)
}

func notifyActivityPublished(tx *gorm.DB, activityID, creatorID int64) error {
	return tx.Exec(`
		WITH activity_info AS (
			SELECT id, title
			FROM activity
			WHERE id = ?
		),
		allocated_classes AS (
			SELECT DISTINCT pca.class_id
			FROM activity_period_class_allocation pca
			JOIN activity_period ap ON ap.id = pca.period_id
			WHERE ap.activity_id = ?
		),
		eligible_classes AS (
			SELECT c.id
			FROM class c
			WHERE (
				EXISTS (SELECT 1 FROM allocated_classes)
				AND c.id IN (SELECT class_id FROM allocated_classes)
			) OR (
				NOT EXISTS (SELECT 1 FROM allocated_classes)
				AND c.class_code ILIKE 'ITK%'
				AND EXISTS (
					SELECT 1
					FROM student s
					JOIN "User" u ON u.id = s.iduser
					WHERE s.idclass = c.id AND COALESCE(u.status, 1) <> 0
				)
			)
		),
		recipients AS (
			SELECT DISTINCT s.iduser AS user_id
			FROM student s
			JOIN "User" u ON u.id = s.iduser
			JOIN eligible_classes ec ON ec.id = s.idclass
			WHERE COALESCE(u.status, 1) <> 0 AND COALESCE(s.is_in_class, TRUE)

			UNION

			SELECT DISTINCT l.iduser AS user_id
			FROM lecturer l
			JOIN class c ON c.idlecturer = l.id
			JOIN "User" u ON u.id = l.iduser
			JOIN eligible_classes ec ON ec.id = c.id
			WHERE COALESCE(u.status, 1) <> 0
		)
		INSERT INTO user_notification
			(user_id, event_key, related_activity_id, title, message, target_url)
		SELECT recipients.user_id,
			'activity-published:' || activity_info.id::TEXT,
			activity_info.id,
			'Hoạt động mới dành cho lớp',
			'Hoạt động "' || activity_info.title || '" vừa được đăng.',
			'/activities/' || activity_info.id::TEXT
		FROM recipients
		CROSS JOIN activity_info
		WHERE recipients.user_id <> ?
		ON CONFLICT (user_id, event_key) DO NOTHING
	`, activityID, activityID, creatorID).Error
}

func (r *activityRepository) DeleteActivity(ctx context.Context, id, userID int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var activity struct {
			UserID int64 `gorm:"column:iduser"`
		}
		err := tx.Table(`activity`).
			Select(`iduser`).
			Where(`id = ? AND COALESCE(status, 0) <> 0`, id).
			Clauses(clauseLockUpdate).
			Take(&activity).Error
		if err != nil {
			return err
		}
		if activity.UserID != userID {
			canManageAll, err := canManageAllActivities(tx, userID)
			if err != nil {
				return err
			}
			if !canManageAll {
				return ErrActivityNotOwned
			}
		}
		var pendingCount int64
		if err := tx.Table("activity_registration").
			Where("idactivity = ? AND status = 2", id).
			Count(&pendingCount).Error; err != nil {
			return err
		}
		if pendingCount > 0 {
			return ErrActivityHasPendingRegistrations
		}
		result := tx.Table(`activity`).
			Where(`id = ? AND COALESCE(status, 0) <> 0`, id).
			Update(`status`, 0)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Exec(`
			UPDATE activities SET status='archived',updated_at=LOCALTIMESTAMP WHERE id=?
		`, id).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			UPDATE activity_sessions SET status='archived',updated_at=LOCALTIMESTAMP WHERE activity_id=?
		`, id).Error; err != nil {
			return err
		}
		return nil
	})
}

func syncTargetParticipation(tx *gorm.DB, sessionID, studentID, legacyRegistrationID int64, registeredAt time.Time, status int) error {
	registrationStatus := "cancelled"
	if status == 1 {
		registrationStatus = "approved"
	} else if status == 2 {
		registrationStatus = "pending"
	} else if status == 3 {
		registrationStatus = "rejected"
	}
	var classHistoryID int64
	_ = tx.Table("student_classes").
		Select("id").Where("student_id=? AND is_current", studentID).
		Scan(&classHistoryID).Error
	return tx.Exec(`
		INSERT INTO participations(id,registration_id,session_id,student_id,student_class_history_id,registration_status,registered_at)
		VALUES (?, ?, ?, ?, NULLIF(?,0), ?, ?)
		ON CONFLICT(session_id,student_id) DO UPDATE SET
			registration_id=EXCLUDED.registration_id,
			registration_status=EXCLUDED.registration_status,
			registered_at=EXCLUDED.registered_at
	`, legacyRegistrationID, legacyRegistrationID, sessionID, studentID, classHistoryID, registrationStatus, registeredAt).Error
}

func canManageAllActivities(db *gorm.DB, userID int64) (bool, error) {
	var count int64
	err := db.Table(`"User"`).
		Where(`id = ? AND idrole IN (1, 2) AND COALESCE(status, 1) <> 0`, userID).
		Count(&count).Error
	return count > 0, err
}

func (r *activityRepository) RegisterStudent(
	ctx context.Context,
	activityID,
	userID int64,
	periodID *int64,
) (*dto.ActivityRegistrationResult, error) {
	var result dto.ActivityRegistrationResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var activity struct {
			ID               int64     `gorm:"column:id"`
			TimeEnd          time.Time `gorm:"column:timeend"`
			Slot             int       `gorm:"column:slot"`
			RequiresApproval bool      `gorm:"column:requires_registration_approval"`
		}
		if err := tx.Table(`activity`).
			Select(`id, timeend, slot, requires_registration_approval`).
			Where(`id = ? AND COALESCE(status, 0) = 1 AND COALESCE(is_draft, FALSE) = FALSE`, activityID).
			Clauses(clauseLockUpdate).
			Take(&activity).Error; err != nil {
			return err
		}
		now := time.Now()
		capacity := activity.Slot
		if periodID == nil {
			var periods []activityPeriodRecord
			if err := tx.Table("activity_period").
				Select("id").
				Where("activity_id = ?", activityID).
				Order("id").
				Find(&periods).Error; err != nil {
				return err
			}
			if len(periods) == 1 {
				periodID = &periods[0].ID
			} else if len(periods) > 1 {
				return ErrActivityPeriodRequired
			}
		}
		if periodID != nil {
			var period activityPeriodRecord
			if err := tx.Table("activity_period").
				Where("id = ? AND activity_id = ?", *periodID, activityID).
				Take(&period).Error; err != nil {
				return err
			}
			if now.Before(period.RegistrationBegin) || now.After(period.RegistrationEnd) ||
				!period.TimeEnd.After(now) {
				return ErrActivityPeriodClosed
			}
			capacity = period.Capacity
		} else {
			if !activity.TimeEnd.After(now) {
				return ErrActivityRegistrationClosed
			}
		}
		var student struct {
			ID      int64  `gorm:"column:id"`
			ClassID *int64 `gorm:"column:idclass"`
		}
		if err := tx.Table(`student s`).
			Select(`s.id, s.idclass`).
			Joins(`JOIN "User" u ON u.id = s.iduser`).
			Where(`s.iduser = ? AND COALESCE(u.status, 1) <> 0`, userID).
			Take(&student).Error; err != nil {
			return err
		}
		var studentCode string
		if err := tx.Table(`student`).Select(`student_code`).
			Where(`id = ?`, student.ID).Take(&studentCode).Error; err != nil {
			return err
		}
		var existing struct {
			ID     int64 `gorm:"column:id"`
			Status int   `gorm:"column:status"`
		}
		var activeCount int64
		if err := tx.Table(`activity_registration`).
			Where(`idactivity = ? AND idstudent = ? AND COALESCE(status, 0) IN (1, 2)`, activityID, student.ID).
			Count(&activeCount).Error; err != nil {
			return err
		}
		if activeCount > 0 {
			return ErrActivityAlreadyRegistered
		}
		err := tx.Table(`activity_registration`).
			Select(`id, status`).
			Where(`idactivity = ? AND idstudent = ?`, activityID, student.ID).
			Where(`COALESCE(status, 0) IN (0, 3)`).
			Order(`id DESC`).
			Take(&existing).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var registered int64
		countQuery := tx.Table(`activity_registration`).
			Where(`idactivity = ? AND COALESCE(status, 0) = 1`, activityID)
		if periodID != nil {
			countQuery = countQuery.Where("period_id = ?", *periodID)
		} else {
			countQuery = countQuery.Where("period_id IS NULL")
		}
		if err := countQuery.Count(&registered).Error; err != nil {
			return err
		}
		if !activity.RequiresApproval && registered >= int64(capacity) {
			return ErrActivityFull
		}
		if periodID != nil {
			classCapacity, allocated, err := periodClassCapacity(tx, *periodID, student.ClassID)
			if err != nil {
				return err
			}
			if allocated && !activity.RequiresApproval {
				var classRegistered int64
				if err := tx.Table("activity_registration ar").
					Joins("JOIN student s ON s.id = ar.idstudent").
					Where("ar.period_id = ? AND ar.status = 1 AND s.idclass = ?", *periodID, *student.ClassID).
					Count(&classRegistered).Error; err != nil {
					return err
				}
				if classRegistered >= int64(classCapacity) {
					return ErrActivityClassFull
				}
			}
		}
		registrationStatus := 1
		if activity.RequiresApproval {
			registrationStatus = 2
		}
		if err == nil {
			if updateErr := tx.Table(`activity_registration`).
				Where(`id = ?`, existing.ID).
				Updates(map[string]any{"registeredat": now, "status": registrationStatus, "period_id": periodID}).Error; updateErr != nil {
				return updateErr
			}
			result = dto.ActivityRegistrationResult{
				RegistrationID:   existing.ID,
				ActivityID:       activityID,
				StudentCode:      studentCode,
				RegisteredAt:     now,
				Status:           registrationStatus,
				RequiresApproval: activity.RequiresApproval,
				PeriodID:         periodID,
			}
			if periodID != nil {
				if err := syncTargetParticipation(tx, *periodID, student.ID, existing.ID, now, registrationStatus); err != nil {
					return err
				}
			}
			return nil
		}
		if err := tx.Exec(`LOCK TABLE activity_registration IN EXCLUSIVE MODE`).Error; err != nil {
			return err
		}
		var registrationID int64
		if err := tx.Raw(`SELECT COALESCE(MAX(id), 0) + 1 FROM activity_registration`).Scan(&registrationID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO activity_registration (id, registeredat, status, idstudent, idactivity, period_id)
			VALUES (?, ?, ?, ?, ?, ?)
		`, registrationID, now, registrationStatus, student.ID, activityID, periodID).Error; err != nil {
			return err
		}
		result = dto.ActivityRegistrationResult{
			RegistrationID:   registrationID,
			ActivityID:       activityID,
			StudentCode:      studentCode,
			RegisteredAt:     now,
			Status:           registrationStatus,
			RequiresApproval: activity.RequiresApproval,
			PeriodID:         periodID,
		}
		if periodID != nil {
			if err := syncTargetParticipation(tx, *periodID, student.ID, registrationID, now, registrationStatus); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *activityRepository) ListPendingRegistrations(
	ctx context.Context,
	activityID int64,
) ([]dto.ActivityRegistrationListItem, error) {
	var registrations []dto.ActivityRegistrationListItem
	err := r.db.WithContext(ctx).
		Table("activity_registration ar").
		Select(`
			ar.id AS id,
			s.student_code AS student_code,
			CONCAT_WS(' ', u.firstname, u.lastname) AS student_name,
			ar.registeredat AS registered_at,
			COALESCE(ap.name, '') AS period_name
		`).
		Joins("JOIN student s ON s.id = ar.idstudent").
		Joins(`JOIN "User" u ON u.id = s.iduser`).
		Joins("LEFT JOIN activity_period ap ON ap.id = ar.period_id").
		Where("ar.idactivity = ? AND ar.status = 2", activityID).
		Order("ar.registeredat ASC, ar.id ASC").
		Scan(&registrations).Error
	return registrations, err
}

func (r *activityRepository) ReviewRegistration(
	ctx context.Context,
	activityID,
	registrationID int64,
	status int,
) error {
	if status != 1 && status != 3 {
		return ErrRegistrationNotPending
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var activity struct {
			Slot int `gorm:"column:slot"`
		}
		if err := tx.Table("activity").
			Select("slot").
			Where("id = ? AND COALESCE(status, 0) = 1 AND COALESCE(is_draft, FALSE) = FALSE", activityID).
			Clauses(clauseLockUpdate).
			Take(&activity).Error; err != nil {
			return err
		}
		var registration struct {
			ID        int64  `gorm:"column:id"`
			PeriodID  *int64 `gorm:"column:period_id"`
			StudentID int64  `gorm:"column:idstudent"`
		}
		if err := tx.Table("activity_registration").
			Select("id, period_id, idstudent").
			Where("id = ? AND idactivity = ? AND status = 2", registrationID, activityID).
			Clauses(clauseLockUpdate).
			Take(&registration).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRegistrationNotPending
			}
			return err
		}
		if status == 1 {
			capacity := activity.Slot
			countQuery := tx.Table("activity_registration").
				Where("idactivity = ? AND status = 1", activityID)
			if registration.PeriodID != nil {
				var period activityPeriodRecord
				if err := tx.Table("activity_period").
					Where("id = ? AND activity_id = ?", *registration.PeriodID, activityID).
					Take(&period).Error; err != nil {
					return err
				}
				capacity = period.Capacity
				countQuery = countQuery.Where("period_id = ?", *registration.PeriodID)
			} else {
				countQuery = countQuery.Where("period_id IS NULL")
			}
			var registered int64
			if err := countQuery.Count(&registered).Error; err != nil {
				return err
			}
			if registered >= int64(capacity) {
				return ErrActivityFull
			}
			var studentClass struct {
				ClassID *int64 `gorm:"column:idclass"`
			}
			if err := tx.Table("student").Select("idclass").
				Where("id = ?", registration.StudentID).Take(&studentClass).Error; err != nil {
				return err
			}
			classCapacity, allocated, err := periodClassCapacity(tx, *registration.PeriodID, studentClass.ClassID)
			if err != nil {
				return err
			}
			if allocated {
				var classRegistered int64
				if err := tx.Table("activity_registration ar").
					Joins("JOIN student s ON s.id = ar.idstudent").
					Where("ar.period_id = ? AND ar.status = 1 AND s.idclass = ?", *registration.PeriodID, *studentClass.ClassID).
					Count(&classRegistered).Error; err != nil {
					return err
				}
				if classRegistered >= int64(classCapacity) {
					return ErrActivityClassFull
				}
			}
		}
		result := tx.Table("activity_registration").
			Where("id = ? AND idactivity = ? AND status = 2", registrationID, activityID).
			Update("status", status)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrRegistrationNotPending
		}
		if registration.PeriodID != nil {
			statusText := "rejected"
			if status == 1 {
				statusText = "approved"
			}
			if err := tx.Exec(`
				UPDATE participations SET registration_status=?,cancelled_at=CASE WHEN ?=3 THEN LOCALTIMESTAMP ELSE cancelled_at END
				WHERE id=? AND session_id=?
			`, statusText, status, registrationID, *registration.PeriodID).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func attachActivityLocation(tx *gorm.DB, activityID int64, addressDetailID *int64) error {
	if addressDetailID == nil {
		return nil
	}
	var count int64
	if err := tx.Table(`address_detail`).
		Where(`id = ?`, *addressDetailID).
		Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrRecordNotFound
	}
	var existing int64
	if err := tx.Table(`address_activity`).
		Where(`idactivity = ? AND idadd_detail = ?`, activityID, *addressDetailID).
		Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}
	return tx.Exec(`INSERT INTO address_activity (idactivity, idadd_detail) VALUES (?, ?)`,
		activityID, *addressDetailID).Error
}

func attachActivityLocationText(tx *gorm.DB, activityID int64, location string) error {
	if err := tx.Exec(`LOCK TABLE address, address_detail IN EXCLUSIVE MODE`).Error; err != nil {
		return err
	}
	var addressID, detailID int64
	if err := tx.Raw(`SELECT COALESCE(MAX(id), 0) + 1 FROM address`).Scan(&addressID).Error; err != nil {
		return err
	}
	if err := tx.Exec(`
		INSERT INTO address (id, number, street, status)
		VALUES (?, '', ?, 1)
	`, addressID, location).Error; err != nil {
		return err
	}
	if err := tx.Raw(`SELECT COALESCE(MAX(id), 0) + 1 FROM address_detail`).Scan(&detailID).Error; err != nil {
		return err
	}
	if err := tx.Exec(`
		INSERT INTO address_detail (id, building, note, idaddress)
		VALUES (?, '', '', ?)
	`, detailID, addressID).Error; err != nil {
		return err
	}
	return tx.Exec(`
		INSERT INTO address_activity (idactivity, idadd_detail)
		VALUES (?, ?)
	`, activityID, detailID).Error
}
