package handler

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"renluyen-dlu-backend/internal/dto"
	"renluyen-dlu-backend/internal/repository"
	"renluyen-dlu-backend/internal/service"
	"renluyen-dlu-backend/internal/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ActivityHandler struct {
	service service.ActivityService
	repo    repository.ActivityRepository
}

func NewActivityHandler(activityService service.ActivityService, activityRepo repository.ActivityRepository) *ActivityHandler {
	return &ActivityHandler{service: activityService, repo: activityRepo}
}

func (h *ActivityHandler) ListActivities(c *gin.Context) {
	var query dto.ActivityQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Bộ lọc hoạt động không hợp lệ"})
		return
	}
	query.IncludeDrafts = false
	query.IncludeArchived = false
	query.DraftOwnerID = 0
	role, _ := c.Get("role")
	if roleName, ok := role.(string); ok {
		switch roleName {
		case "ADMIN", "STUDENT_AFFAIRS_ASSISTANT":
			query.IncludeDrafts = true
			query.DraftOwnerID = -1
			if c.Query("include_archived") == "true" {
				query.IncludeArchived = true
			}
		case "HOMEROOM_TEACHER":
			query.IncludeDrafts = true
			query.DraftOwnerID = c.GetInt64("userID")
		}
	}
	items, total, err := h.service.ListActivities(c.Request.Context(), query)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   items,
		"total":  total,
	})
}

func (h *ActivityHandler) ListSemesters(c *gin.Context) {
	semesters, err := h.repo.ListActivitySemesters(c.Request.Context())
	if err != nil {
		writeActivityError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": semesters})
}

func (h *ActivityHandler) GetActivity(c *gin.Context) {
	id, err := activityPathID(c)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	item, err := h.service.GetActivity(c.Request.Context(), id)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	if item.IsDraft && !canViewActivityDraft(c, item.UserID) {
		writeActivityError(c, gorm.ErrRecordNotFound)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": item})
}

func (h *ActivityHandler) CreateActivity(c *gin.Context) {
	var input dto.ActivityMutation
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Dữ liệu hoạt động không hợp lệ: " + err.Error()})
		return
	}
	userID, ok := activityAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Phiên đăng nhập không hợp lệ"})
		return
	}
	input.UserID = userID
	item, err := h.service.CreateActivity(c.Request.Context(), input)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "success", "data": item})
}

func (h *ActivityHandler) UpdateActivity(c *gin.Context) {
	id, err := activityPathID(c)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	var input dto.ActivityMutation
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Dữ liệu hoạt động không hợp lệ: " + err.Error()})
		return
	}
	userID, ok := activityAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Phiên đăng nhập không hợp lệ"})
		return
	}
	input.UserID = userID
	item, err := h.service.UpdateActivity(c.Request.Context(), id, input)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": item})
}

func (h *ActivityHandler) DeleteActivity(c *gin.Context) {
	id, err := activityPathID(c)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	userID, ok := activityAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Phiên đăng nhập không hợp lệ"})
		return
	}
	if err := h.service.DeleteActivity(c.Request.Context(), id, userID); err != nil {
		writeActivityError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Đã ngừng hoạt động; dữ liệu đăng ký được giữ lại"})
}

func (h *ActivityHandler) RegisterStudent(c *gin.Context) {
	id, err := activityPathID(c)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	userID, ok := activityAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Phiên đăng nhập không hợp lệ"})
		return
	}
	var input dto.ActivityRegistrationMutation
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Đợt đăng ký không hợp lệ"})
			return
		}
	}
	result, err := h.service.RegisterStudent(c.Request.Context(), id, userID, input.PeriodID)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	message := "Đăng ký hoạt động thành công."
	if result.RequiresApproval {
		message = "Đã gửi đăng ký, vui lòng chờ duyệt."
	}
	c.JSON(http.StatusCreated, gin.H{"status": "success", "message": message, "data": result})
}

func (h *ActivityHandler) ListPendingRegistrations(c *gin.Context) {
	activityID, err := activityPathID(c)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	userID, ok := activityAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Phiên đăng nhập không hợp lệ"})
		return
	}
	allowed, err := h.repo.CanManageActivity(c.Request.Context(), userID, activityID)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Bạn không có quyền duyệt đăng ký hoạt động này"})
		return
	}
	items, err := h.repo.ListPendingRegistrations(c.Request.Context(), activityID)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": items})
}

func (h *ActivityHandler) ReviewRegistration(c *gin.Context) {
	activityID, err := activityPathID(c)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	registrationID, err := strconv.ParseInt(c.Param("registrationID"), 10, 64)
	if err != nil || registrationID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mã đăng ký không hợp lệ"})
		return
	}
	userID, ok := activityAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Phiên đăng nhập không hợp lệ"})
		return
	}
	allowed, err := h.repo.CanManageActivity(c.Request.Context(), userID, activityID)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Bạn không có quyền duyệt đăng ký hoạt động này"})
		return
	}
	var input dto.ActivityRegistrationReviewMutation
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Trạng thái duyệt đăng ký không hợp lệ"})
		return
	}
	if err := h.repo.ReviewRegistration(c.Request.Context(), activityID, registrationID, input.Status); err != nil {
		writeActivityError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Đã cập nhật trạng thái đăng ký"})
}

func (h *ActivityHandler) UploadActivityImage(c *gin.Context) {
	id, err := activityPathID(c)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	userID, ok := activityAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Phiên đăng nhập không hợp lệ"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 6*1024*1024)
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"status": "error", "message": "Ảnh phải có dung lượng tối đa 5 MB"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Vui lòng chọn ảnh hoạt động"})
		return
	}
	defer file.Close()
	if header.Size <= 0 || header.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Ảnh phải có dung lượng từ 1 byte đến 5 MB"})
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, 5*1024*1024+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Không thể đọc tệp ảnh"})
		return
	}
	contentType, err := h.service.UploadActivityImage(c.Request.Context(), userID, id, data)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":      "success",
		"contentType": contentType,
	})
}

func (h *ActivityHandler) GetActivityImage(c *gin.Context) {
	id, err := activityPathID(c)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	activity, err := h.service.GetActivity(c.Request.Context(), id)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	if activity.IsDraft && !canViewActivityDraft(c, activity.UserID) {
		writeActivityError(c, gorm.ErrRecordNotFound)
		return
	}
	data, contentType, err := h.service.GetActivityImage(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrImageNotFound) {
			c.Status(http.StatusNoContent)
			return
		}
		writeActivityError(c, err)
		return
	}
	c.Data(http.StatusOK, contentType, data)
}

func canViewActivityDraft(c *gin.Context, ownerID int64) bool {
	role, _ := c.Get("role")
	roleName, _ := role.(string)
	if roleName == "ADMIN" || roleName == "STUDENT_AFFAIRS_ASSISTANT" {
		return true
	}
	return roleName == "HOMEROOM_TEACHER" && c.GetInt64("userID") == ownerID
}

func activityPathID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, service.ErrInvalidActivity
	}
	return id, nil
}

func activityAuthenticatedUserID(c *gin.Context) (int64, bool) {
	value, exists := c.Get("userID")
	userID, ok := value.(int64)
	return userID, exists && ok && userID > 0
}

func writeActivityError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	message := "Không thể xử lý yêu cầu hoạt động"
	switch {
	case errors.Is(err, service.ErrInvalidActivity):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, service.ErrInvalidActivityImage):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, storage.ErrStorageUnavailable):
		status, message = http.StatusServiceUnavailable, "Kho lưu trữ ảnh tạm thời không khả dụng. Vui lòng thử lại sau."
	case errors.Is(err, storage.ErrImageNotFound):
		status, message = http.StatusNotFound, "Hoạt động chưa có ảnh minh họa"
	case errors.Is(err, service.ErrNotActivityManager):
		status, message = http.StatusForbidden, "Tài khoản quản lý hoạt động đang hoạt động mới được thực hiện thao tác này"
	case errors.Is(err, service.ErrActivityNotOwned):
		status, message = http.StatusForbidden, "Bạn không có quyền quản lý hoạt động này"
	case errors.Is(err, service.ErrActivityCodeConflict):
		status, message = http.StatusConflict, "Mã hoạt động đã tồn tại"
	case errors.Is(err, service.ErrActivitySemesterNotFound):
		status, message = http.StatusBadRequest, "Học kỳ không hợp lệ"
	case errors.Is(err, service.ErrActivityCategoryInvalid):
		status, message = http.StatusBadRequest, "Danh mục hoạt động không hợp lệ"
	case errors.Is(err, service.ErrActivityAlreadyRegistered):
		status, message = http.StatusConflict, "Sinh viên đã đăng ký hoạt động này"
	case errors.Is(err, service.ErrActivityFull):
		status, message = http.StatusConflict, "Hoạt động đã đủ số lượng đăng ký"
	case errors.Is(err, service.ErrActivityRegistrationClosed):
		status, message = http.StatusConflict, "Hoạt động đã kết thúc, không thể đăng ký"
	case errors.Is(err, service.ErrActivityPeriodRequired):
		status, message = http.StatusBadRequest, "Vui lòng chọn một đợt hoạt động"
	case errors.Is(err, service.ErrActivityPeriodClosed):
		status, message = http.StatusConflict, "Đợt này chưa mở hoặc đã đóng đăng ký"
	case errors.Is(err, service.ErrActivityClassNotAllocated):
		status, message = http.StatusForbidden, "Lớp của bạn không được phân bổ vào đợt hoạt động này"
	case errors.Is(err, service.ErrActivityClassFull):
		status, message = http.StatusConflict, "Lớp của bạn đã hết số chỗ được phân bổ trong đợt này"
	case errors.Is(err, service.ErrActivityPeriodHasRegistrations):
		status, message = http.StatusConflict, "Không thể xóa đợt đã có đăng ký"
	case errors.Is(err, service.ErrActivityHasPendingRegistrations):
		status, message = http.StatusConflict, "Hãy xử lý các đăng ký đang chờ duyệt trước khi ngừng hoạt động hoặc tắt yêu cầu duyệt"
	case errors.Is(err, service.ErrRegistrationNotPending):
		status, message = http.StatusConflict, "Đăng ký không còn ở trạng thái chờ duyệt"
	case errors.Is(err, gorm.ErrRecordNotFound):
		status, message = http.StatusNotFound, "Không tìm thấy hoạt động hoặc hồ sơ sinh viên"
	}
	if status >= http.StatusInternalServerError {
		log.Printf("activity API failure [%s]: %v", c.FullPath(), err)
	}
	c.JSON(status, gin.H{"status": "error", "message": message})
}
