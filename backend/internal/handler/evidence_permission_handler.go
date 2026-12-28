package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type EvidencePermissionHandler struct {
	db *gorm.DB
}

type evidencePermissionActivity struct {
	ID             int64   `json:"id"`
	ActivityCode   string  `json:"activityCode"`
	Title          string  `json:"title"`
	TimeBegin      string  `json:"timeBegin"`
	TimeEnd        string  `json:"timeEnd"`
	ScopeMode      string  `json:"scopeMode"`
	TargetClassIDs []int64 `json:"-"`
}

type evidencePermissionCandidate struct {
	UserID      int64  `json:"userId"`
	Name        string `json:"name"`
	StudentCode string `json:"studentCode,omitempty"`
	ClassCode   string `json:"classCode"`
	ClassID     int64  `json:"classId"`
	Type        string `json:"type"`
	Assigned    bool   `json:"assigned"`
	Stage       string `json:"stage"`
}

type evidencePermissionMutation struct {
	Stage    string `json:"stage" binding:"required,oneof=PRELIMINARY FINAL"`
	UserID   int64  `json:"userId" binding:"required,gt=0"`
	ClassID  int64  `json:"classId" binding:"required,gt=0"`
	IsActive *bool  `json:"isActive"`
}

func NewEvidencePermissionHandler(db *gorm.DB) *EvidencePermissionHandler {
	return &EvidencePermissionHandler{db: db}
}

func (h *EvidencePermissionHandler) RunningActivities(c *gin.Context) {
	var activities []evidencePermissionActivity
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT a.id,a.activity_code,a.title,
		       to_char(a.timebegin,'YYYY-MM-DD"T"HH24:MI:SS') AS time_begin,
		       to_char(a.timeend,'YYYY-MM-DD"T"HH24:MI:SS') AS time_end,
		       CASE WHEN EXISTS (
		         SELECT 1 FROM activity_period ap
		         JOIN activity_period_class_allocation pca ON pca.period_id=ap.id
		         WHERE ap.activity_id=a.id
		       ) THEN 'CLASS' ELSE 'ALL' END AS scope_mode
		FROM activity a
		WHERE COALESCE(a.status,0)=1
		  AND COALESCE(a.is_draft,false)=false
		  AND a.timebegin<=LOCALTIMESTAMP AND a.timeend>LOCALTIMESTAMP
		ORDER BY a.timebegin,a.id
	`).Scan(&activities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể tải danh sách hoạt động đang diễn ra"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Lấy danh sách hoạt động đang diễn ra thành công", "total": len(activities), "data": activities})
}

func (h *EvidencePermissionHandler) Candidates(c *gin.Context) {
	activityID, ok := positivePathID(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mã hoạt động không hợp lệ"})
		return
	}
	var targetClassIDs []int64
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT DISTINCT pca.class_id
		FROM activity_period ap
		JOIN activity_period_class_allocation pca ON pca.period_id=ap.id
		WHERE ap.activity_id=? ORDER BY pca.class_id
	`, activityID).Scan(&targetClassIDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể tải phân bổ lớp"})
		return
	}

	classFilter := ""
	args := []any{}
	if len(targetClassIDs) > 0 {
		classFilter = "AND c.id IN ?"
		args = append(args, targetClassIDs)
	}

	var students []evidencePermissionCandidate
	studentQuery := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT officer.iduser AS user_id,
		       CONCAT_WS(' ',u.firstname,u.lastname) AS name,
		       COALESCE(officer.student_code,'') AS student_code,
		       c.class_code,c.id AS class_id,'STUDENT_REVIEWER' AS type,
		       EXISTS(
		         SELECT 1 FROM activity_reviewer_assignment era
		         WHERE era.activity_id=? AND era.class_id=c.id
		           AND era.reviewer_user_id=officer.iduser
		           AND era.review_stage='PRELIMINARY' AND era.is_active
		       ) AS assigned,
		       'PRELIMINARY' AS stage
		FROM student officer
		JOIN "User" u ON u.id=officer.iduser
		JOIN class c ON c.id=officer.idclass
		WHERE COALESCE(officer.is_in_class,true)
		  AND (
		    COALESCE(officer.class_role_id,0) IN (1,2)
		    OR EXISTS (
		      SELECT 1 FROM user_post up JOIN post p ON p.id=up.idpost
		      WHERE up.iduser=officer.iduser AND p.status=1
		        AND lower(p.name) IN ('lớp trưởng','bí thư lớp')
		    )
		  )
		  `+classFilter+`
		ORDER BY c.class_code,name
	`, append([]any{activityID}, args...)...).Scan(&students)
	if studentQuery.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể tải danh sách ban cán sự"})
		return
	}

	var lecturers []evidencePermissionCandidate
	lecturerQuery := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT l.iduser AS user_id,
		       CONCAT_WS(' ',u.firstname,u.lastname) AS name,
		       '' AS student_code,c.class_code,c.id AS class_id,'LECTURER' AS type,
		       EXISTS(
		         SELECT 1 FROM activity_reviewer_assignment era
		         WHERE era.activity_id=? AND era.class_id=c.id
		          AND era.reviewer_user_id=l.iduser
		          AND era.review_stage='FINAL' AND era.is_active
		       ) AS assigned,'FINAL' AS stage
		FROM lecturer l
		JOIN "User" u ON u.id=l.iduser
		JOIN class c ON c.idlecturer=l.id
		WHERE COALESCE(c.status,1)=1
		  `+classFilter+`
		ORDER BY c.class_code,name
	`, append([]any{activityID}, args...)...).Scan(&lecturers)
	if lecturerQuery.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể tải danh sách giảng viên chủ nhiệm"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Lấy danh sách người được cấp quyền thành công", "total": len(students) + len(lecturers), "data": gin.H{"classes": len(targetClassIDs), "students": students, "lecturers": lecturers}})
}

func (h *EvidencePermissionHandler) Mutate(c *gin.Context) {
	activityID, ok := positivePathID(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mã hoạt động không hợp lệ"})
		return
	}
	var input evidencePermissionMutation
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Dữ liệu phân quyền không hợp lệ"})
		return
	}
	active := true
	if input.IsActive != nil {
		active = *input.IsActive
	}
	assignedBy := c.GetInt64("userID")
	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		var valid int64
		if err := tx.Raw(`SELECT COUNT(*) FROM activity WHERE id=? AND COALESCE(status,0)=1 AND COALESCE(is_draft,false)=false`, activityID).Scan(&valid).Error; err != nil {
			return err
		}
		if valid == 0 {
			return gorm.ErrRecordNotFound
		}
		if active {
			if err := tx.Exec(`
				INSERT INTO activity_reviewer_assignment(activity_id,class_id,reviewer_user_id,review_stage,assigned_by,started_at,is_active)
				VALUES(?,?,?,?,?,CURRENT_TIMESTAMP,true)
				ON CONFLICT(activity_id,class_id,reviewer_user_id,review_stage) WHERE is_active DO UPDATE SET
				  assigned_by=EXCLUDED.assigned_by,started_at=CURRENT_TIMESTAMP,updated_at=CURRENT_TIMESTAMP
			`, activityID, input.ClassID, input.UserID, input.Stage, assignedBy).Error; err != nil {
				return err
			}
			eventKey := fmt.Sprintf("evidence-permission:%d:%d:%s", activityID, input.ClassID, input.Stage)
			stageText := "duyệt chính thức"
			if input.Stage == "PRELIMINARY" {
				stageText = "sơ duyệt"
			}
			message := fmt.Sprintf("Bạn được cấp quyền %s minh chứng cho hoạt động #%d.", stageText, activityID)
			return tx.Exec(`
				INSERT INTO user_notification(user_id,event_key,related_activity_id,title,message,target_url)
				VALUES(?, ?, ?, 'Bạn được cấp quyền duyệt minh chứng', ?, '/evidence')
				ON CONFLICT(user_id,event_key) DO UPDATE SET
					related_activity_id=EXCLUDED.related_activity_id,
					title=EXCLUDED.title,
					message=EXCLUDED.message,
					target_url=EXCLUDED.target_url
			`, input.UserID, eventKey, activityID, message).Error
		}
		return tx.Exec(`
			UPDATE activity_reviewer_assignment SET is_active=false,ended_at=CURRENT_TIMESTAMP,updated_at=CURRENT_TIMESTAMP
			WHERE activity_id=? AND class_id=? AND reviewer_user_id=? AND review_stage=?
		`, activityID, input.ClassID, input.UserID, input.Stage).Error
	})
	if err != nil {
		log.Printf("cannot mutate evidence review permission activity=%d class=%d user=%d stage=%s: %v",
			activityID, input.ClassID, input.UserID, input.Stage, err)
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Không tìm thấy hoạt động"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể cập nhật phân quyền"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Cập nhật phân quyền duyệt minh chứng thành công"})
}

func positivePathID(c *gin.Context, key string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(key), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
