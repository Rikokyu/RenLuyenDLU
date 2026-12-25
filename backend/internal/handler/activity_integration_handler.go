package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	integrationDefaultPageSize = 100
	integrationMaximumPageSize = 500
)

type activityIntegrationHandler struct {
	db *gorm.DB
}

type activityIntegrationFilters struct {
	Page         int
	PageSize     int
	ActivityID   int64
	StudentCode  string
	YearStudy    string
	TermID       string
	Search       string
	UpdatedSince *time.Time
}

func NewActivityIntegrationHandler(db *gorm.DB) *activityIntegrationHandler {
	return &activityIntegrationHandler{db: db}
}

func (h *activityIntegrationHandler) Activities(c *gin.Context) {
	h.list(c, "Lấy danh sách hoạt động tích hợp thành công",
		`activity a
		 LEFT JOIN school_year sy ON sy.id = a.school_year_id`,
		`a.id AS activity_id,
		 a.activity_code,
		 a.title AS activity_name,
		 a.activity_category,
		 COALESCE(a.activity_category IN ('Tình nguyện', 'Học thuật', 'Văn – Thể – Mỹ', 'Kỹ năng', 'Công tác sinh viên'), FALSE) AS activity_category_valid,
		 a.participation_type,
		 COALESCE(a.participation_type IN ('Bắt buộc', 'Tự nguyện'), FALSE) AS participation_type_valid,
		 a.school_year_id,
		 COALESCE(sy.year, '') AS year_study,
		 CASE WHEN sy.semester IS NULL THEN NULL
		      ELSE 'HK' || LPAD(sy.semester::text, 2, '0') END AS term_id,
		 (a.school_year_id IS NOT NULL AND sy.year IS NOT NULL AND sy.semester BETWEEN 1 AND 3) AS academic_period_valid,
		 a.timebegin AS start_time,
		 a.timeend AS end_time,
		 CASE
		      WHEN a.status = 0 THEN 'cancelled'
		      WHEN a.status = 1 THEN 'active'
		      ELSE 'unknown' END AS activity_status,
		 a.status AS activity_status_code,
		 a.is_draft,
		 a.updated_at`,
		`a.id`, `a.updated_at`, `sy.year`, `sy.semester`,
		`CONCAT_WS(' ', a.activity_code, a.title)`, "")
}

func (h *activityIntegrationHandler) ActivityPeriods(c *gin.Context) {
	h.list(c, "Lấy danh sách đợt hoạt động tích hợp thành công",
		`activity_period ap
		 JOIN activity a ON a.id = ap.activity_id
		 LEFT JOIN school_year sy ON sy.id = a.school_year_id`,
		`ap.id AS period_id,
		 ap.activity_id,
		 a.activity_code,
		 a.title AS activity_name,
		 a.school_year_id,
		 COALESCE(sy.year, '') AS year_study,
		 CASE WHEN sy.semester IS NULL THEN NULL
		      ELSE 'HK' || LPAD(sy.semester::text, 2, '0') END AS term_id,
		 ap.name AS period_name,
		 ap.registration_begin,
		 ap.registration_end,
		 ap.time_begin AS start_time,
		 ap.time_end AS end_time,
		 ap.capacity,
		 ap.updated_at`,
		`ap.activity_id`, `ap.updated_at`, `sy.year`, `sy.semester`,
		`CONCAT_WS(' ', a.activity_code, a.title)`, "")
}

func (h *activityIntegrationHandler) ActivityRegistrations(c *gin.Context) {
	h.list(c, "Lấy danh sách đăng ký hoạt động tích hợp thành công",
		`activity_registration ar
		 JOIN student st ON st.id = ar.idstudent
		 JOIN activity a ON a.id = ar.idactivity
		 LEFT JOIN participations p ON p.registration_id = ar.id AND p.student_id = ar.idstudent
		 LEFT JOIN school_year sy ON sy.id = a.school_year_id`,
		`ar.id AS registration_id,
		 p.id AS participation_id,
		 ar.idactivity AS activity_id,
		 ar.period_id,
		 ar.idstudent AS student_id,
		 st.student_code,
		 ar.registeredat AS registered_at,
		 ar.status AS registration_status_code,
		 CASE ar.status
		      WHEN 1 THEN 'approved'
		      WHEN 2 THEN 'pending'
		      WHEN 3 THEN 'rejected'
		      ELSE 'cancelled' END AS registration_status,
		 a.school_year_id,
		 COALESCE(sy.year, '') AS year_study,
		 CASE WHEN sy.semester IS NULL THEN NULL
		      ELSE 'HK' || LPAD(sy.semester::text, 2, '0') END AS term_id,
		 ar.updated_at`,
		`ar.idactivity`, `ar.updated_at`, `sy.year`, `sy.semester`,
		`CONCAT_WS(' ', a.activity_code, a.title, st.student_code)`, `st.student_code`)
}

func (h *activityIntegrationHandler) Participations(c *gin.Context) {
	h.list(c, "Lấy danh sách lượt tham gia tích hợp thành công",
		`participations p
		 JOIN activity_sessions ses ON ses.id = p.session_id
		 JOIN activities a ON a.id = ses.activity_id
		 JOIN student st ON st.id = p.student_id
		 LEFT JOIN activity_registration ar ON ar.id = p.registration_id
		 LEFT JOIN student_classes sc ON sc.id = p.student_class_history_id
		 LEFT JOIN class cl ON cl.id = sc.class_id
		 LEFT JOIN activity legacy ON legacy.id = a.id
		 LEFT JOIN school_year sy ON sy.id = legacy.school_year_id`,
		`p.id AS participation_id,
		 ar.id AS registration_id,
		 a.id AS activity_id,
		 p.session_id AS period_id,
		 p.student_id,
		 st.student_code,
		 p.student_class_history_id,
		 sc.class_id,
		 cl.class_code,
		 p.is_assigned,
		 p.registration_status,
		 p.attendance_status,
		 p.completion_status,
		 p.registered_at,
		 p.cancelled_at,
		 p.checked_in_at,
		 p.completed_at,
		 p.updated_at,
		 legacy.school_year_id,
		 COALESCE(sy.year, '') AS year_study,
		 CASE WHEN sy.semester IS NULL THEN NULL
		      ELSE 'HK' || LPAD(sy.semester::text, 2, '0') END AS term_id,
		 to_jsonb(array_remove(ARRAY[
		   CASE WHEN p.attendance_status = 'present' AND p.checked_in_at IS NULL
		        THEN 'present_without_checked_in_at' END,
		   CASE WHEN p.completion_status = 'completed' AND p.attendance_status <> 'present'
		        THEN 'completed_without_present_attendance' END,
		   CASE WHEN p.completion_status = 'completed' AND p.completed_at IS NULL
		        THEN 'completed_without_completed_at' END,
		   CASE WHEN p.completion_status = 'completed' AND ses.requires_evidence
		          AND (
		            SELECT ev.status
		            FROM evidences ev
		            WHERE ev.participation_id = p.id
		            ORDER BY ev.submitted_at DESC NULLS LAST, ev.id DESC
		            LIMIT 1
		          ) IS DISTINCT FROM 'approved'
		        THEN 'completed_without_approved_evidence' END
		 ], NULL)) AS state_warnings`,
		`a.id`, `p.updated_at`, `sy.year`, `sy.semester`,
		`CONCAT_WS(' ', a.activity_code, a.activity_name, st.student_code)`, `st.student_code`)
}

func (h *activityIntegrationHandler) Evidences(c *gin.Context) {
	h.list(c, "Lấy danh sách minh chứng tích hợp thành công",
		`evidences ev
		 JOIN participations p ON p.id = ev.participation_id
		 JOIN activity_sessions ses ON ses.id = p.session_id
		 JOIN activities a ON a.id = ses.activity_id
		 JOIN student st ON st.id = p.student_id
		 LEFT JOIN activity_registration ar ON ar.id = p.registration_id
		 LEFT JOIN activity legacy ON legacy.id = a.id
		 LEFT JOIN school_year sy ON sy.id = legacy.school_year_id`,
		`ev.id AS evidence_id,
		 ev.participation_id,
		 ar.id AS registration_id,
		 a.id AS activity_id,
		 p.session_id AS period_id,
		 p.student_id,
		 st.student_code,
		 ev.file_name,
		 ev.mime_type,
		 ev.file_size,
		 ev.status AS evidence_status,
		 ev.rejection_reason,
		 ev.submitted_at,
		 ev.updated_at,
		 legacy.school_year_id,
		 COALESCE(sy.year, '') AS year_study,
		 CASE WHEN sy.semester IS NULL THEN NULL
		      ELSE 'HK' || LPAD(sy.semester::text, 2, '0') END AS term_id`,
		`a.id`, `ev.updated_at`, `sy.year`, `sy.semester`,
		`CONCAT_WS(' ', a.activity_code, a.activity_name, st.student_code)`, `st.student_code`)
}

func (h *activityIntegrationHandler) ActivityAttachments(c *gin.Context) {
	h.list(c, "Lấy danh sách tệp hoạt động tích hợp thành công",
		`activity_attachment aa
		 JOIN activity a ON a.id = aa.activity_id
		 LEFT JOIN school_year sy ON sy.id = a.school_year_id`,
		`aa.id AS attachment_id,
		 aa.activity_id,
		 aa.period_id,
		 a.activity_code,
		 a.title AS activity_name,
		 a.school_year_id,
		 COALESCE(sy.year, '') AS year_study,
		 CASE WHEN sy.semester IS NULL THEN NULL
		      ELSE 'HK' || LPAD(sy.semester::text, 2, '0') END AS term_id,
		 aa.filename,
		 aa.content_type,
		 aa.file_size,
		 aa.created_at,
		 aa.updated_at`,
		`aa.activity_id`, `aa.updated_at`, `sy.year`, `sy.semester`,
		`CONCAT_WS(' ', a.activity_code, a.title)`, "")
}

func (h *activityIntegrationHandler) Students(c *gin.Context) {
	h.list(c, "Lấy danh sách sinh viên tích hợp thành công",
		`student st
		 LEFT JOIN class cl ON cl.id = st.idclass
		 LEFT JOIN "User" u ON u.id = st.iduser`,
		`st.id AS student_id,
		 st.student_code,
		 COALESCE(CONCAT_WS(' ', u.firstname, u.lastname), '') AS full_name,
		 st.idclass AS class_id,
		 cl.class_code,
		 st.academic_status,
		 st.is_in_class,
		 st.updated_at`,
		"", `st.updated_at`, "", "",
		`CONCAT_WS(' ', st.student_code, cl.class_code)`, `st.student_code`)
}

func (h *activityIntegrationHandler) StudentClassHistory(c *gin.Context) {
	studentCode := strings.TrimSpace(c.Param("studentCode"))
	if studentCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "student_code không được để trống"})
		return
	}
	if queryStudentCode := strings.TrimSpace(c.Query("student_code")); queryStudentCode != "" && queryStudentCode != studentCode {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "student_code phải khớp với mã trên đường dẫn"})
		return
	}
	filters, err := parseActivityIntegrationFilters(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	filters.StudentCode = studentCode
	h.listWithFilters(c, "Lấy lịch sử lớp sinh viên thành công",
		`student_classes sc
		 JOIN student st ON st.id = sc.student_id
		 JOIN class cl ON cl.id = sc.class_id`,
		`sc.id AS student_class_history_id,
		 sc.student_id,
		 st.student_code,
		 sc.class_id,
		 cl.class_code,
		 sc.started_at,
		 sc.ended_at,
		 sc.is_current,
		 sc.updated_at`,
		`st.id`, `sc.updated_at`, "", "",
		`CONCAT_WS(' ', st.student_code, cl.class_code)`, `st.student_code`, filters)
}

func (h *activityIntegrationHandler) list(
	c *gin.Context,
	message string,
	table string,
	selection string,
	activityIDColumn string,
	updatedAtColumn string,
	yearColumn string,
	semesterColumn string,
	searchExpression string,
	studentCodeColumn string,
) {
	filters, err := parseActivityIntegrationFilters(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	h.listWithFilters(c, message, table, selection, activityIDColumn, updatedAtColumn,
		yearColumn, semesterColumn, searchExpression, studentCodeColumn, filters)
}

func (h *activityIntegrationHandler) listWithFilters(
	c *gin.Context,
	message string,
	table string,
	selection string,
	activityIDColumn string,
	updatedAtColumn string,
	yearColumn string,
	semesterColumn string,
	searchExpression string,
	studentCodeColumn string,
	filters activityIntegrationFilters,
) {
	if filters.ActivityID > 0 && activityIDColumn == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "activity_id không áp dụng cho endpoint này"})
		return
	}
	if filters.StudentCode != "" && studentCodeColumn == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "student_code không áp dụng cho endpoint này"})
		return
	}
	if filters.YearStudy != "" && yearColumn == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "year_study không áp dụng cho endpoint này"})
		return
	}
	if filters.TermID != "" && semesterColumn == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "term_id không áp dụng cho endpoint này"})
		return
	}
	if filters.UpdatedSince != nil && updatedAtColumn == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "updated_since không áp dụng cho endpoint này"})
		return
	}
	if filters.Search != "" && searchExpression == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "search không áp dụng cho endpoint này"})
		return
	}
	query := h.db.WithContext(c.Request.Context()).Table(table)
	if filters.ActivityID > 0 && activityIDColumn != "" {
		query = query.Where(activityIDColumn+" = ?", filters.ActivityID)
	}
	if filters.StudentCode != "" && studentCodeColumn != "" {
		query = query.Where(studentCodeColumn+" = ?", filters.StudentCode)
	}
	if filters.YearStudy != "" && yearColumn != "" {
		query = query.Where(yearColumn+" = ?", filters.YearStudy)
	}
	if filters.TermID != "" && semesterColumn != "" {
		semester, _ := strconv.Atoi(strings.TrimPrefix(filters.TermID, "HK"))
		query = query.Where(semesterColumn+" = ?", semester)
	}
	if filters.UpdatedSince != nil && updatedAtColumn != "" {
		query = query.Where(updatedAtColumn+" >= ?", *filters.UpdatedSince)
	}
	if filters.Search != "" && searchExpression != "" {
		pattern := "%" + filters.Search + "%"
		query = query.Where(searchExpression+" ILIKE ?", pattern)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Không thể đếm dữ liệu tích hợp"})
		return
	}
	items := make([]map[string]any, 0)
	offset := (filters.Page - 1) * filters.PageSize
	if err := query.Select(selection).
		Order(updatedAtColumn + " ASC").
		Order("1 ASC").
		Limit(filters.PageSize).
		Offset(offset).
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Không thể tải dữ liệu tích hợp"})
		return
	}
	normalizedItems, err := normalizeIntegrationRows(items)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Không thể chuẩn hóa dữ liệu tích hợp"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"message":   message,
		"page":      filters.Page,
		"page_size": filters.PageSize,
		"total":     total,
		"data":      normalizedItems,
	})
}

func normalizeIntegrationRows(items []map[string]any) ([]map[string]any, error) {
	for _, item := range items {
		for key, value := range item {
			var encoded []byte
			switch typed := value.(type) {
			case []byte:
				if key != "state_warnings" {
					item[key] = string(typed)
					continue
				}
				encoded = typed
			case string:
				if key != "state_warnings" {
					continue
				}
				encoded = []byte(typed)
			default:
				continue
			}
			if key != "state_warnings" {
				continue
			}
			var warnings []string
			if err := json.Unmarshal(encoded, &warnings); err != nil {
				return nil, fmt.Errorf("decode state_warnings: %w", err)
			}
			item[key] = warnings
		}
	}
	return items, nil
}

func parseActivityIntegrationFilters(c *gin.Context) (activityIntegrationFilters, error) {
	filters := activityIntegrationFilters{Page: 1, PageSize: integrationDefaultPageSize}
	if value := c.Query("page"); value != "" {
		page, err := strconv.Atoi(value)
		if err != nil || page < 1 || page > 1_000_000 {
			return filters, fmt.Errorf("page phải là số nguyên từ 1 đến 1000000")
		}
		filters.Page = page
	}
	if value := c.Query("page_size"); value != "" {
		pageSize, err := strconv.Atoi(value)
		if err != nil || pageSize < 1 || pageSize > integrationMaximumPageSize {
			return filters, fmt.Errorf("page_size phải nằm trong khoảng 1 đến %d", integrationMaximumPageSize)
		}
		filters.PageSize = pageSize
	}
	if value := c.Query("activity_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id < 1 {
			return filters, fmt.Errorf("activity_id phải là số nguyên dương")
		}
		filters.ActivityID = id
	}
	filters.StudentCode = strings.TrimSpace(c.Query("student_code"))
	filters.Search = strings.TrimSpace(c.Query("search"))
	filters.YearStudy = strings.TrimSpace(c.Query("year_study"))
	if filters.YearStudy != "" {
		start, end, ok := strings.Cut(filters.YearStudy, "-")
		if !ok || len(start) != 4 || len(end) != 4 {
			return filters, fmt.Errorf("year_study phải có dạng YYYY-YYYY")
		}
		if _, err := strconv.Atoi(start + end); err != nil {
			return filters, fmt.Errorf("year_study phải có dạng YYYY-YYYY")
		}
	}
	filters.TermID = strings.ToUpper(strings.TrimSpace(c.Query("term_id")))
	if filters.TermID != "" && filters.TermID != "HK01" && filters.TermID != "HK02" && filters.TermID != "HK03" {
		return filters, fmt.Errorf("term_id phải là HK01, HK02 hoặc HK03")
	}
	if value := strings.TrimSpace(c.Query("updated_since")); value != "" {
		updatedSince, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return filters, fmt.Errorf("updated_since phải có định dạng RFC3339")
		}
		filters.UpdatedSince = &updatedSince
	}
	return filters, nil
}
