package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"

	"renluyen-dlu-backend/internal/repository"
	"renluyen-dlu-backend/internal/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	maxActivityAttachmentSize  = 20 * 1024 * 1024
	maxActivityAttachmentCount = 10
)

type ActivityAttachmentHandler struct {
	db      *gorm.DB
	repo    repository.ActivityRepository
	storage storage.Storage
}

type activityAttachment struct {
	ID          int64  `json:"id" gorm:"column:id"`
	ActivityID  int64  `json:"-" gorm:"column:activity_id"`
	PeriodID    *int64 `json:"periodId,omitempty" gorm:"column:period_id"`
	CreatedBy   int64  `json:"-" gorm:"column:created_by"`
	Filename    string `json:"filename" gorm:"column:filename"`
	ContentType string `json:"contentType" gorm:"column:content_type"`
	Size        int64  `json:"size" gorm:"column:file_size"`
	ObjectKey   string `json:"-" gorm:"column:object_key"`
}

func (activityAttachment) TableName() string {
	return "activity_attachment"
}

type activityAttachmentResponse struct {
	ID          int64  `json:"id"`
	PeriodID    *int64 `json:"periodId,omitempty"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"downloadUrl"`
}

func NewActivityAttachmentHandler(
	db *gorm.DB,
	repo repository.ActivityRepository,
	objectStorage storage.Storage,
) *ActivityAttachmentHandler {
	return &ActivityAttachmentHandler{db: db, repo: repo, storage: objectStorage}
}

func (h *ActivityAttachmentHandler) List(c *gin.Context) {
	activityID, ok := attachmentActivityID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mã hoạt động không hợp lệ"})
		return
	}
	activity, err := h.repo.GetActivity(c.Request.Context(), activityID)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	if activity.IsDraft && !canViewActivityDraft(c, activity.UserID) {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Không tìm thấy hoạt động"})
		return
	}
	var attachments []activityAttachment
	query := h.db.WithContext(c.Request.Context()).Where("activity_id = ?", activityID)
	if rawPeriodID := c.Query("period_id"); rawPeriodID != "" {
		periodID, err := strconv.ParseInt(rawPeriodID, 10, 64)
		if err != nil || periodID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mã đợt hoạt động không hợp lệ"})
			return
		}
		query = query.Where("period_id = ?", periodID)
	}
	if err := query.Order("id ASC").Find(&attachments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể tải danh sách tệp đính kèm"})
		return
	}
	response := make([]activityAttachmentResponse, 0, len(attachments))
	for _, attachment := range attachments {
		response = append(response, attachmentResponse(activityID, attachment))
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": response})
}

func (h *ActivityAttachmentHandler) Upload(c *gin.Context) {
	activityID, ok := attachmentActivityID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mã hoạt động không hợp lệ"})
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
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Bạn không có quyền quản lý hoạt động này"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxActivityAttachmentCount*maxActivityAttachmentSize+1*1024*1024)
	form, err := c.MultipartForm()
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"status": "error", "message": "Tổng dung lượng tệp đính kèm vượt giới hạn"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Dữ liệu tệp đính kèm không hợp lệ"})
		return
	}
	defer form.RemoveAll()
	files := form.File["files"]
	if len(files) == 0 || len(files) > maxActivityAttachmentCount {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Chọn từ 1 đến 10 tệp đính kèm"})
		return
	}
	var periodID *int64
	if rawPeriodID := c.Query("period_id"); rawPeriodID != "" {
		id, parseErr := strconv.ParseInt(rawPeriodID, 10, 64)
		if parseErr != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mã đợt hoạt động không hợp lệ"})
			return
		}
		var count int64
		if err := h.db.WithContext(c.Request.Context()).Table("activity_period").
			Where("id = ? AND activity_id = ?", id, activityID).Count(&count).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể kiểm tra đợt hoạt động"})
			return
		}
		if count == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Đợt hoạt động không thuộc hoạt động này"})
			return
		}
		periodID = &id
	} else if rawPeriodIndex := c.Query("period_index"); rawPeriodIndex != "" {
		periodIndex, parseErr := strconv.Atoi(rawPeriodIndex)
		if parseErr != nil || periodIndex < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Vị trí đợt hoạt động không hợp lệ"})
			return
		}
		var period struct {
			ID int64 `gorm:"column:id"`
		}
		result := h.db.WithContext(c.Request.Context()).Table("activity_period").
			Select("id").
			Where("activity_id = ?", activityID).
			Order("id ASC").
			Offset(periodIndex).
			Limit(1).
			Find(&period)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể tìm đợt hoạt động"})
			return
		}
		if result.RowsAffected == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Không tìm thấy đợt hoạt động đã chọn"})
			return
		}
		periodID = &period.ID
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Vui lòng chọn đợt cho tệp đính kèm"})
		return
	}

	uploadedObjects := make([]string, 0, len(files))
	records := make([]activityAttachment, 0, len(files))
	for _, header := range files {
		if header.Size <= 0 || header.Size > maxActivityAttachmentSize {
			h.cleanupUploaded(c, uploadedObjects)
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mỗi tệp phải có dung lượng từ 1 byte đến 20 MB"})
			return
		}
		file, openErr := header.Open()
		if openErr != nil {
			h.cleanupUploaded(c, uploadedObjects)
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Không thể mở tệp đính kèm"})
			return
		}
		data, readErr := io.ReadAll(io.LimitReader(file, maxActivityAttachmentSize+1))
		closeErr := file.Close()
		if readErr != nil || closeErr != nil || len(data) == 0 || len(data) > maxActivityAttachmentSize {
			h.cleanupUploaded(c, uploadedObjects)
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Không thể đọc tệp hoặc tệp vượt quá 20 MB"})
			return
		}
		objectID, idErr := randomAttachmentID()
		if idErr != nil {
			h.cleanupUploaded(c, uploadedObjects)
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể chuẩn bị tệp đính kèm"})
			return
		}
		filename := safeAttachmentFilename(header.Filename)
		objectKey := fmt.Sprintf("activities/%d/attachments/%s", activityID, objectID)
		contentType := http.DetectContentType(data)
		if putErr := h.storage.Put(c.Request.Context(), objectKey, contentType, data); putErr != nil {
			h.cleanupUploaded(c, uploadedObjects)
			writeAttachmentUploadStorageError(c, putErr)
			return
		}
		uploadedObjects = append(uploadedObjects, objectKey)
		records = append(records, activityAttachment{
			ActivityID:  activityID,
			PeriodID:    periodID,
			CreatedBy:   userID,
			Filename:    filename,
			ContentType: contentType,
			Size:        int64(len(data)),
			ObjectKey:   objectKey,
		})
	}

	if err := h.db.WithContext(c.Request.Context()).Create(&records).Error; err != nil {
		h.cleanupUploaded(c, uploadedObjects)
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể lưu thông tin tệp đính kèm"})
		return
	}
	response := make([]activityAttachmentResponse, 0, len(records))
	for _, record := range records {
		response = append(response, attachmentResponse(activityID, record))
	}
	c.JSON(http.StatusCreated, gin.H{"status": "success", "data": response})
}

func (h *ActivityAttachmentHandler) Download(c *gin.Context) {
	activityID, ok := attachmentActivityID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mã hoạt động không hợp lệ"})
		return
	}
	attachmentID, err := strconv.ParseInt(c.Param("attachmentID"), 10, 64)
	if err != nil || attachmentID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Mã tệp đính kèm không hợp lệ"})
		return
	}
	activity, err := h.repo.GetActivity(c.Request.Context(), activityID)
	if err != nil {
		writeActivityError(c, err)
		return
	}
	if activity.IsDraft && !canViewActivityDraft(c, activity.UserID) {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Không tìm thấy hoạt động"})
		return
	}
	var attachment activityAttachment
	if err := h.db.WithContext(c.Request.Context()).
		Where("activity_id = ? AND id = ?", activityID, attachmentID).Take(&attachment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Không tìm thấy tệp đính kèm"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể tìm tệp đính kèm"})
		return
	}
	object, err := h.storage.Get(c.Request.Context(), attachment.ObjectKey)
	if err != nil {
		writeAttachmentDownloadStorageError(c, err)
		return
	}
	defer object.Close()
	data, err := io.ReadAll(io.LimitReader(object, maxActivityAttachmentSize+1))
	if err != nil {
		writeAttachmentDownloadStorageError(c, fmt.Errorf("read activity attachment from storage: %w", errors.Join(storage.ErrStorageUnavailable, err)))
		return
	}
	if len(data) > maxActivityAttachmentSize {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể đọc tệp đính kèm"})
		return
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": attachment.Filename})
	c.Header("Content-Disposition", disposition)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, attachment.ContentType, data)
}

func writeAttachmentDownloadStorageError(c *gin.Context, err error) {
	if errors.Is(err, storage.ErrObjectNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"code":    "attachment_not_found",
			"message": "Không tìm thấy tệp đính kèm trong kho lưu trữ.",
		})
		return
	}
	log.Printf("activity attachment storage download failed: %v", err)
	c.JSON(http.StatusBadGateway, gin.H{
		"status":  "error",
		"code":    "storage_unavailable",
		"message": "Không thể tải tệp từ kho lưu trữ. Vui lòng thử lại sau.",
	})
}

func writeAttachmentUploadStorageError(c *gin.Context, err error) {
	log.Printf("activity attachment storage upload failed: %v", err)
	c.JSON(http.StatusServiceUnavailable, gin.H{
		"status":  "error",
		"code":    "storage_unavailable",
		"message": "Kho lưu trữ tệp tạm thời không khả dụng. Chưa ghi nhận tệp; vui lòng thử lại sau.",
	})
}

func (h *ActivityAttachmentHandler) cleanupUploaded(c *gin.Context, objectKeys []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, objectKey := range objectKeys {
		if err := h.storage.Delete(ctx, objectKey); err != nil {
			log.Printf("activity attachment cleanup failed for %q: %v", objectKey, err)
			c.Error(fmt.Errorf("cleanup failed activity attachment %q: %w", objectKey, err))
		}
	}
}

func attachmentActivityID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	return id, err == nil && id > 0
}

func attachmentResponse(activityID int64, attachment activityAttachment) activityAttachmentResponse {
	return activityAttachmentResponse{
		ID:          attachment.ID,
		PeriodID:    attachment.PeriodID,
		Filename:    attachment.Filename,
		ContentType: attachment.ContentType,
		Size:        attachment.Size,
		DownloadURL: fmt.Sprintf("/api/v1/activities/%d/attachments/%d", activityID, attachment.ID),
	}
}

func randomAttachmentID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}

func safeAttachmentFilename(filename string) string {
	filename = strings.ReplaceAll(filename, `\`, "/")
	filename = strings.TrimSpace(path.Base(filename))
	filename = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, filename)
	if filename == "" || filename == "." || filename == ".." || filename == "/" {
		return "tep-dinh-kem"
	}
	if runes := []rune(filename); len(runes) > 255 {
		filename = string(runes[:255])
	}
	return filename
}
