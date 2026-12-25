package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/app"
	"renluyen-dlu-backend/internal/dto"
	"renluyen-dlu-backend/internal/model"
	"renluyen-dlu-backend/internal/repository"
	"renluyen-dlu-backend/internal/service"
)

type evidenceTestStorage map[string][]byte

func (s evidenceTestStorage) Put(_ context.Context, key, mime string, content []byte) error {
	s[key] = append([]byte(nil), content...)
	return nil
}
func (s evidenceTestStorage) Get(_ context.Context, key string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(s[key])), nil
}
func (s evidenceTestStorage) Delete(_ context.Context, key string) error { delete(s, key); return nil }

type evidenceUnavailableStorage struct{}

func (evidenceUnavailableStorage) Put(context.Context, string, string, []byte) error {
	return errors.New("MinIO unavailable")
}
func (evidenceUnavailableStorage) Get(context.Context, string) (io.ReadCloser, error) {
	return nil, errors.New("MinIO unavailable")
}
func (evidenceUnavailableStorage) Delete(context.Context, string) error { return nil }

func TestSubmissionDatabaseAndManagerReadback(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.MigrateEvidenceUploads(db); err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	var registration struct {
		ID          int64
		UserID      int64  `gorm:"column:user_id"`
		StudentCode string `gorm:"column:student_code"`
	}
	if err := tx.Table("activity_registration ar").Select("ar.id, s.iduser AS user_id, s.student_code").Joins("JOIN student s ON s.id=ar.idstudent").Where(`ar.status=1 AND NOT EXISTS (
		SELECT 1 FROM evidence e JOIN activity_registration submitted ON submitted.id=e.idacregis
		WHERE submitted.idstudent=ar.idstudent AND submitted.idactivity=ar.idactivity
	)`).Take(&registration).Error; err != nil {
		t.Fatal(err)
	}
	// Keep the registration date different from the actual submission date.
	if err := tx.Exec("UPDATE activity_registration SET registeredat='2000-01-01' WHERE id=?", registration.ID).Error; err != nil {
		t.Fatal(err)
	}
	store := evidenceTestStorage{}
	input := service.EvidenceSubmission{UserID: registration.UserID, ActorID: registration.UserID, RegistrationID: registration.ID, RequestKey: fmt.Sprintf("integration-%d", time.Now().UnixNano()), Filename: "integration.png", MIME: "image/png", Content: []byte("test object bytes")}
	input.AdditionalImages = []service.EvidenceImage{
		{Filename: "second.png", MIME: "image/png", Content: []byte("second object bytes")},
	}
	pngContent := &bytes.Buffer{}
	if err := png.Encode(pngContent, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	multipartBody := &bytes.Buffer{}
	form := multipart.NewWriter(multipartBody)
	if err := form.WriteField("registration_id", fmt.Sprint(registration.ID)); err != nil {
		t.Fatal(err)
	}
	if err := form.WriteField("request_key", input.RequestKey); err != nil {
		t.Fatal(err)
	}
	imagePart, err := form.CreateFormFile("file", "storage-outage.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := imagePart.Write(pngContent.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.POST("/student-evidences", func(c *gin.Context) {
		c.Set("userID", registration.UserID)
		c.Set("role", "STUDENT")
	}, StudentEvidenceCreate(tx, evidenceUnavailableStorage{}))
	request := httptest.NewRequest(http.MethodPost, "/student-evidences", multipartBody)
	request.Header.Set("Content-Type", form.FormDataContentType())
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	var storageError struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &storageError); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusServiceUnavailable || storageError.Code != "storage_unavailable" ||
		!strings.Contains(storageError.Message, "thử lại sau") {
		t.Fatalf("unexpected storage outage response: %d %s", response.Code, response.Body.String())
	}
	var persistedUploads int64
	if err := tx.Table("evidence_upload").Where("request_key = ?", input.RequestKey).Count(&persistedUploads).Error; err != nil {
		t.Fatal(err)
	}
	if persistedUploads != 0 {
		t.Fatalf("failed storage request persisted %d upload records", persistedUploads)
	}

	id, replayed, err := service.SaveEvidenceSubmission(context.Background(), tx, store, input)
	if err != nil || replayed || id <= 0 {
		t.Fatalf("save: id=%d replayed=%v error=%v", id, replayed, err)
	}
	var row struct {
		Status                                      int
		Idacregis, CreatedBy                        int64
		Data, Filename, MIMEType, SHA256, ObjectKey string
		Submitat                                    time.Time
	}
	if err := tx.Table("evidence e").Select("e.*, eu.created_by, eu.filename, eu.mime_type, eu.sha256, eu.object_key").Joins("JOIN evidence_upload eu ON eu.evidence_id=e.id").Where("e.id=?", id).Take(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.Status != 0 || row.Idacregis != registration.ID || row.CreatedBy != input.ActorID || row.Data != input.Filename || row.Filename != input.Filename || row.MIMEType != input.MIME || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256(input.Content)) || row.Submitat.IsZero() || !bytes.Equal(store[row.ObjectKey], input.Content) {
		t.Fatalf("incorrect stored metadata: %+v", row)
	}
	retryID, replayed, err := service.SaveEvidenceSubmission(context.Background(), tx, store, input)
	if err != nil || !replayed || retryID != id || len(store) != 2 {
		t.Fatalf("retry duplicated submission: %d %v %v", retryID, replayed, err)
	}
	changed := input
	changed.AdditionalImages = []service.EvidenceImage{
		{Filename: "second.png", MIME: "image/png", Content: []byte("different image")},
	}
	if _, _, err := service.SaveEvidenceSubmission(context.Background(), tx, store, changed); !errors.Is(err, service.ErrEvidenceRequestConflict) || len(store) != 2 {
		t.Fatalf("reused key should reject changed attachments: %v", err)
	}
	duplicate := input
	duplicate.RequestKey += "-new"
	if _, _, err := service.SaveEvidenceSubmission(context.Background(), tx, store, duplicate); !errors.Is(err, service.ErrEvidenceAlreadySubmitted) || len(store) != 2 {
		t.Fatalf("new request for the same activity should be blocked: %v", err)
	}
	repo := repository.NewEvidenceRepository(tx)
	if err := tx.Exec("INSERT INTO evidence (idacregis, submitat, data, status) VALUES (?, LOCALTIMESTAMP, 'older.png', 2)", registration.ID).Error; err != nil {
		t.Fatal(err)
	}
	day := time.Date(row.Submitat.Year(), row.Submitat.Month(), row.Submitat.Day(), 0, 0, 0, 0, row.Submitat.Location())
	pendingStatus := 0
	evidences, pagination, err := repo.GetEvidences(context.Background(), dto.EvidenceQueryReq{Search: registration.StudentCode, Status: &pendingStatus, FromDate: &day, ToDate: &day, PageSize: 100, SortDirection: "desc"})
	if err != nil {
		t.Fatal(err)
	}
	if len(evidences) == 0 || pagination.Total < 1 || pagination.PageSize != 100 {
		t.Fatalf("incorrect evidence pagination: %+v", pagination)
	}
	found := false
	for _, evidence := range evidences {
		if evidence.ID == id {
			found = evidence.SubmitAt != nil && evidence.Registration.ID == registration.ID
			if evidence.RegistrationEvidenceCount < 2 {
				t.Fatal("duplicate count omitted rejected evidence hidden by the status filter")
			}
		}
	}
	if !found {
		t.Fatal("manager date filter omitted newly submitted evidence")
	}
	r := gin.New()
	r.GET("/evidences/:id/file", ManagerEvidenceFile(tx, store))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", fmt.Sprintf("/evidences/%d/file", id), nil))
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), input.Content) || w.Header().Get("Content-Type") != input.MIME {
		t.Fatalf("manager file response: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", fmt.Sprintf("/evidences/%d/file?list=1", id), nil))
	var listed struct{ Data []string }
	if err := json.Unmarshal(w.Body.Bytes(), &listed); err != nil || w.Code != 200 ||
		len(listed.Data) != 2 || listed.Data[0] != input.Filename || listed.Data[1] != input.AdditionalImages[0].Filename {
		t.Fatalf("image list response: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", fmt.Sprintf("/evidences/%d/file?index=1", id), nil))
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), input.AdditionalImages[0].Content) {
		t.Fatalf("second image response: %d %s", w.Code, w.Body.String())
	}
	ctx := context.Background()
	if count, err := repo.ReviewPendingEvidences(ctx, registration.UserID, []int64{id}, model.EvidenceStatusNeedsSupplement, "Bổ sung ảnh toàn cảnh"); count != 1 || err != nil {
		t.Fatalf("request supplement: count=%d error=%v", count, err)
	}
	var reviewID int64
	if err := tx.Raw("SELECT id FROM evidence_review WHERE evidence_id=? AND new_status=3", id).Scan(&reviewID).Error; err != nil || reviewID <= 0 {
		t.Fatalf("supplement review ID=%d error=%v", reviewID, err)
	}
	resubmission := input
	resubmission.EvidenceID = id
	resubmission.RegistrationID = 0
	resubmission.RequestKey += "-supplement"
	resubmission.Content = []byte("replacement object")
	resubmission.AdditionalImages = nil
	if _, _, err := service.SaveEvidenceSubmission(ctx, tx, store, resubmission); !errors.Is(err, service.ErrEvidenceCannotResubmit) || len(store) != 2 {
		t.Fatalf("stale edit should leave attachments untouched: %v", err)
	}
	resubmission.SupplementReviewID = reviewID
	resubmittedID, replayed, err := service.SaveEvidenceSubmission(ctx, tx, store, resubmission)
	if err != nil || replayed || resubmittedID != id || len(store) != 1 {
		t.Fatalf("resubmit: id=%d replayed=%v objects=%d error=%v", resubmittedID, replayed, len(store), err)
	}
	resubmittedID, replayed, err = service.SaveEvidenceSubmission(ctx, tx, store, resubmission)
	if err != nil || !replayed || resubmittedID != id || len(store) != 1 {
		t.Fatalf("resubmit retry: id=%d replayed=%v objects=%d error=%v", resubmittedID, replayed, len(store), err)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", fmt.Sprintf("/evidences/%d/file", id), nil))
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), resubmission.Content) {
		t.Fatalf("replacement image response: %d %s", w.Code, w.Body.String())
	}
	r.DELETE("/student-evidences/:id", func(c *gin.Context) {
		c.Set("userID", registration.UserID)
		c.Set("role", "STUDENT")
	}, StudentEvidenceCancel(tx, store))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("DELETE", fmt.Sprintf("/student-evidences/%d", id), nil))
	if w.Code != 200 || len(store) != 0 {
		t.Fatalf("cancel response: %d %s, remaining objects=%d", w.Code, w.Body.String(), len(store))
	}
}
