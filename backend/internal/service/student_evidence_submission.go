package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"path"
	"strings"
	"time"

	"gorm.io/gorm"
	"renluyen-dlu-backend/internal/model"
	"renluyen-dlu-backend/internal/storage"
)

var ErrRegistrationUnavailable = errors.New("Hoạt động không thuộc danh sách đăng ký của sinh viên.")
var ErrEvidenceRequestConflict = errors.New("Yêu cầu đã được sử dụng cho minh chứng khác. Vui lòng mở lại biểu mẫu.")

var ErrEvidenceAlreadySubmitted = errors.New("Hoạt động này đã có minh chứng.")
var ErrEvidenceCannotResubmit = errors.New("Minh chứng không còn ở lần yêu cầu bổ sung này. Vui lòng mở lại chi tiết.")
var ErrEvidenceStorageUnavailable = errors.New("evidence object storage is unavailable")

const evidenceStoragePutTimeout = 10 * time.Second

type EvidenceSubmission struct {
	UserID, ActorID, RegistrationID int64
	EvidenceID, SupplementReviewID  int64
	RequestKey, Filename, MIME      string
	Content                         []byte
	AdditionalImages                []EvidenceImage
}

type EvidenceImage struct {
	Filename, MIME string
	Content        []byte
}

type EvidenceImageMetadata struct {
	Filename  string `json:"filename"`
	MIME      string `json:"mime"`
	SHA256    string `json:"sha256"`
	ObjectKey string `json:"objectKey"`
}

func sameEvidenceImages(storedJSON []byte, images []EvidenceImageMetadata) bool {
	var stored []EvidenceImageMetadata
	if err := json.Unmarshal(storedJSON, &stored); err != nil || len(stored) != len(images) {
		return false
	}
	for index, image := range images {
		if stored[index].Filename != image.Filename || stored[index].MIME != image.MIME || stored[index].SHA256 != image.SHA256 {
			return false
		}
	}
	return true
}

type evidenceData struct {
	Filename   string `json:"filename"`
	MIME       string `json:"mime"`
	DataURL    string `json:"dataUrl"`
	SHA256     string `json:"sha256"`
	RequestKey string `json:"requestKey"`
	ActorID    int64  `json:"actorId"`
}

func SaveEvidenceSubmission(
	ctx context.Context,
	db *gorm.DB,
	objectStorage storage.Storage,
	input EvidenceSubmission,
) (id int64, replayed bool, err error) {
	storageContext, cancelStorage := context.WithTimeout(ctx, evidenceStoragePutTimeout)
	defer cancelStorage()

	digest := fmt.Sprintf("%x", sha256.Sum256(input.Content))
	// Each attempt owns its object, so rollback cleanup cannot delete a retry's file.
	var attempt [16]byte
	if _, err = rand.Read(attempt[:]); err != nil {
		return
	}
	objectKey := evidenceObjectKey(input.ActorID, input.RequestKey+hex.EncodeToString(attempt[:]), input.MIME)
	images := make([]EvidenceImageMetadata, len(input.AdditionalImages))
	for index, image := range input.AdditionalImages {
		images[index] = EvidenceImageMetadata{
			Filename:  image.Filename,
			MIME:      image.MIME,
			SHA256:    fmt.Sprintf("%x", sha256.Sum256(image.Content)),
			ObjectKey: evidenceObjectKey(input.ActorID, input.RequestKey+hex.EncodeToString(attempt[:])+fmt.Sprint(index), image.MIME),
		}
	}
	imagesJSON, err := json.Marshal(images)
	if err != nil {
		return id, replayed, err
	}
	var uploadedKeys []string
	var replacedKeys []string
	putImage := func(key, mediaType string, content []byte) error {
		if err := objectStorage.Put(storageContext, key, mediaType, content); err != nil {
			return fmt.Errorf("%w: %w", ErrEvidenceStorageUnavailable, err)
		}
		uploadedKeys = append(uploadedKeys, key)
		return nil
	}
	readyToCommit := false

	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		lockKey := fmt.Sprintf("evidence:%d:%s", input.ActorID, input.RequestKey)
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtextextended(?, 0))`, lockKey).Error; err != nil {
			return err
		}

		var registration struct{ ID, StudentID, ActivityID int64 }
		registrationQuery := tx.Table("activity_registration ar").
			Select("ar.id, ar.idstudent AS student_id, ar.idactivity AS activity_id").
			Joins("JOIN student s ON s.id=ar.idstudent").
			Where("s.iduser=?", input.UserID)
		if input.EvidenceID != 0 {
			registrationQuery = registrationQuery.Joins("JOIN evidence e ON e.idacregis=ar.id").Where("e.id=?", input.EvidenceID)
		} else {
			registrationQuery = registrationQuery.Where("ar.id=? AND ar.status=1", input.RegistrationID)
		}
		err := registrationQuery.Take(&registration).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRegistrationUnavailable
		}
		if err != nil {
			return err
		}

		// Serialize submissions for the activity even when multiple registrations exist.
		activityLock := fmt.Sprintf("evidence-activity:%d:%d", registration.StudentID, registration.ActivityID)
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtextextended(?, 0))`, activityLock).Error; err != nil {
			return err
		}

		var existing struct {
			ID               int64
			RegistrationID   int64
			Filename         string
			SHA256           string
			AdditionalImages []byte
		}
		result := tx.Table("evidence_upload eu").
			Select("e.id, e.idacregis AS registration_id, eu.filename, eu.sha256, eu.additional_images").
			Joins("JOIN evidence e ON e.id=eu.evidence_id").
			Where("eu.created_by=? AND eu.request_key=?", input.ActorID, input.RequestKey).
			Take(&existing)
		if result.Error == nil {
			if existing.SHA256 != digest || existing.Filename != input.Filename || existing.RegistrationID != registration.ID ||
				(input.EvidenceID != 0 && existing.ID != input.EvidenceID) ||
				!sameEvidenceImages(existing.AdditionalImages, images) {
				return ErrEvidenceRequestConflict
			}
			id, replayed = existing.ID, true
			return nil
		}
		if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return result.Error
		}

		if input.EvidenceID != 0 {
			var current struct {
				Status           model.EvidenceStatus
				ObjectKey        string
				AdditionalImages []byte
			}
			if err := tx.Raw(`SELECT e.status, COALESCE(eu.object_key, '') AS object_key,
				COALESCE(eu.additional_images, '[]'::jsonb) AS additional_images
				FROM evidence e LEFT JOIN evidence_upload eu ON eu.evidence_id=e.id
				WHERE e.id=? AND e.idacregis=? FOR UPDATE OF e`, input.EvidenceID, registration.ID).Take(&current).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrRegistrationUnavailable
				}
				return err
			}
			if current.Status != model.EvidenceStatusNeedsSupplement {
				return ErrEvidenceCannotResubmit
			}
			var latestReviewID int64
			if err := tx.Raw("SELECT COALESCE(MAX(id), 0) FROM evidence_review WHERE evidence_id=? AND new_status=?",
				input.EvidenceID, model.EvidenceStatusNeedsSupplement).Scan(&latestReviewID).Error; err != nil {
				return err
			}
			if latestReviewID != input.SupplementReviewID {
				return ErrEvidenceCannotResubmit
			}
			if current.ObjectKey != "" {
				replacedKeys = append(replacedKeys, current.ObjectKey)
			}
			var oldImages []EvidenceImageMetadata
			if err := json.Unmarshal(current.AdditionalImages, &oldImages); err != nil {
				return err
			}
			for _, image := range oldImages {
				if image.ObjectKey != "" {
					replacedKeys = append(replacedKeys, image.ObjectKey)
				}
			}
		} else {
			// Support retrying requests created before object metadata was introduced.
			type existingRow struct {
				ID   int64
				Data string
			}
			var rows []existingRow
			if err := tx.Raw(
				`SELECT id, data FROM evidence WHERE idacregis = ? AND data LIKE ?`,
				registration.ID, `%"`+input.RequestKey+`"%`,
			).Scan(&rows).Error; err != nil {
				return err
			}
			for _, row := range rows {
				var stored evidenceData
				if err := json.Unmarshal([]byte(row.Data), &stored); err != nil {
					continue
				}
				if stored.RequestKey == input.RequestKey && stored.ActorID == input.ActorID {
					if stored.SHA256 != digest || stored.Filename != input.Filename || len(images) > 0 {
						return ErrEvidenceRequestConflict
					}
					id, replayed = row.ID, true
					return nil
				}
			}

			var alreadySubmitted bool
			if err := tx.Raw(`SELECT EXISTS (
			SELECT 1 FROM evidence e
			JOIN activity_registration ar ON ar.id=e.idacregis
			WHERE ar.idstudent=? AND ar.idactivity=?
		)`, registration.StudentID, registration.ActivityID).Scan(&alreadySubmitted).Error; err != nil {
				return err
			}
			if alreadySubmitted {
				return ErrEvidenceAlreadySubmitted
			}
		}

		if err := putImage(objectKey, input.MIME, input.Content); err != nil {
			return fmt.Errorf("không thể lưu ảnh vào MinIO: %w", err)
		}
		for index, image := range images {
			if err := putImage(image.ObjectKey, image.MIME, input.AdditionalImages[index].Content); err != nil {
				return fmt.Errorf("không thể lưu ảnh vào MinIO: %w", err)
			}
		}

		if input.EvidenceID != 0 {
			id = input.EvidenceID
			if err := tx.Exec("UPDATE evidence SET submitat=LOCALTIMESTAMP, data=?, status=?, rejection_reason='' WHERE id=?",
				input.Filename, model.EvidenceStatusPending, id).Error; err != nil {
				return err
			}
			if err := tx.Exec(`
				UPDATE evidences SET status='pending',rejection_reason='',submitted_at=LOCALTIMESTAMP,
					storage_key=?,file_name=?,mime_type=?,file_size=?,sha256=?,updated_at=LOCALTIMESTAMP
				WHERE id=?`,
				objectKey, input.Filename, input.MIME, len(input.Content), digest, id).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.EvidenceReview{EvidenceID: id, ReviewerID: input.ActorID,
				PreviousStatus: model.EvidenceStatusNeedsSupplement, NewStatus: model.EvidenceStatusPending}).Error; err != nil {
				return err
			}
		} else if err := tx.Raw(
			`INSERT INTO evidence (submitat, data, status, idacregis) VALUES (LOCALTIMESTAMP, ?, 0, ?) RETURNING id`,
			input.Filename, registration.ID,
		).Scan(&id).Error; err != nil {
			return err
		}

		if err := tx.Exec(
			`INSERT INTO evidence_upload (evidence_id, created_by, request_key, filename, mime_type, sha256, object_key, additional_images)
			VALUES (?, ?, ?, ?, ?, ?, ?, CAST(? AS jsonb))
			ON CONFLICT (evidence_id) DO UPDATE SET created_by=EXCLUDED.created_by, request_key=EXCLUDED.request_key,
			filename=EXCLUDED.filename, mime_type=EXCLUDED.mime_type, sha256=EXCLUDED.sha256,
			object_key=EXCLUDED.object_key, additional_images=EXCLUDED.additional_images, content=NULL`,
			id, input.ActorID, input.RequestKey, input.Filename, input.MIME, digest, objectKey, string(imagesJSON),
		).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO evidences(id,participation_id,submitted_by,storage_key,file_name,mime_type,file_size,sha256,
				status,submitted_at,updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'pending', LOCALTIMESTAMP, LOCALTIMESTAMP)
			ON CONFLICT(id) DO UPDATE SET
				storage_key=EXCLUDED.storage_key,file_name=EXCLUDED.file_name,mime_type=EXCLUDED.mime_type,
				file_size=EXCLUDED.file_size,sha256=EXCLUDED.sha256,status='pending',
				rejection_reason='',updated_at=LOCALTIMESTAMP
		`, id, registration.ID, input.ActorID, objectKey, input.Filename, input.MIME, len(input.Content), digest).Error; err != nil {
			return err
		}
		readyToCommit = true
		return nil
	})

	if err == nil && len(replacedKeys) > 0 {
		cleanupContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, key := range replacedKeys {
			if cleanupErr := objectStorage.Delete(cleanupContext, key); cleanupErr != nil {
				log.Printf("cannot remove replaced evidence object %s: %v", key, cleanupErr)
			}
		}
	}
	// A lost COMMIT response does not prove rollback. Preserve the object in that
	// case: the database may already reference it and a retry can recover the row.
	if err != nil && len(uploadedKeys) > 0 && !readyToCommit {
		cleanupContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, key := range uploadedKeys {
			if cleanupErr := objectStorage.Delete(cleanupContext, key); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("không thể dọn ảnh MinIO sau khi lưu DB thất bại: %w", cleanupErr))
			}
		}
	}
	return
}

func evidenceObjectKey(actorID int64, requestKey, mimeType string) string {
	extension := ".img"
	switch strings.ToLower(strings.TrimSpace(mimeType)) {
	case "image/jpeg":
		extension = ".jpg"
	case "image/png":
		extension = ".png"
	default:
		if extensions, err := mime.ExtensionsByType(mimeType); err == nil && len(extensions) > 0 {
			extension = extensions[0]
		}
	}
	requestDigest := sha256.Sum256([]byte(requestKey))
	return path.Join("evidence", fmt.Sprint(actorID), hex.EncodeToString(requestDigest[:])+strings.ToLower(extension))
}
