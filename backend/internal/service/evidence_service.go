package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"renluyen-dlu-backend/internal/dto"
	"renluyen-dlu-backend/internal/model"
	"renluyen-dlu-backend/internal/repository"
)

type EvidenceService interface {
	GetEvidences(ctx context.Context, req dto.EvidenceQueryReq) ([]model.Evidence, dto.EvidencePagination, error)
	GetEvidenceFilterOptions(ctx context.Context) (*dto.EvidenceFilterOptions, error)
	GetEvidenceStats(ctx context.Context) (*dto.EvidenceStats, error)
	GetEvidenceDetail(ctx context.Context, evidenceID int64) (*model.Evidence, error)
	UpdateEvidenceStatus(ctx context.Context, reviewerID int64, req dto.UpdateStatusReq) (dto.EvidenceReviewResult, error)
	ApproveEvidenceList(ctx context.Context, reviewerID int64, evidenceIDs []int64) (dto.EvidenceReviewResult, error)
	SubmitEvidence(ctx context.Context, userID, activityID int64, data string) error
	GetStudentEvidence(ctx context.Context, userID, activityID int64) (*model.Evidence, error)
}

type evidenceService struct {
	repo repository.EvidenceRepository
}

func NewEvidenceService(repo repository.EvidenceRepository) EvidenceService {
	return &evidenceService{repo: repo}
}

// 1. Lấy danh sách minh chứng
func (s *evidenceService) GetEvidences(ctx context.Context, req dto.EvidenceQueryReq) ([]model.Evidence, dto.EvidencePagination, error) {
	req.Search = strings.TrimSpace(req.Search)
	return s.repo.GetEvidences(ctx, req)
}

func (s *evidenceService) GetEvidenceFilterOptions(ctx context.Context) (*dto.EvidenceFilterOptions, error) {
	return s.repo.GetEvidenceFilterOptions(ctx)
}

// 2. Thống kê 4 ô
func (s *evidenceService) GetEvidenceStats(ctx context.Context) (*dto.EvidenceStats, error) {
	statsMap, err := s.repo.GetEvidenceStats(ctx)
	if err != nil {
		return nil, err
	}

	// Chuyển đổi từ map[string]int64 sang *dto.EvidenceStats
	return &dto.EvidenceStats{
		Total:    statsMap["total"],
		Pending:  statsMap["pending"],
		Approved: statsMap["approved"],
		Rejected: statsMap["rejected"],
	}, nil
}

// 3. Xem chi tiết minh chứng
func (s *evidenceService) GetEvidenceDetail(ctx context.Context, evidenceID int64) (*model.Evidence, error) {
	return s.repo.GetEvidenceDetail(ctx, evidenceID)
}

// 4. Cập nhật trạng thái duyệt/từ chối
func (s *evidenceService) UpdateEvidenceStatus(ctx context.Context, reviewerID int64, req dto.UpdateStatusReq) (dto.EvidenceReviewResult, error) {
	reviewStatus := model.EvidenceStatus(req.Status)
	if reviewStatus != model.EvidenceStatusApproved && reviewStatus != model.EvidenceStatusRejected && reviewStatus != model.EvidenceStatusNeedsSupplement {
		return dto.EvidenceReviewResult{}, fmt.Errorf("trạng thái minh chứng phải là 1 (duyệt), 2 (từ chối) hoặc 3 (cần bổ sung)")
	}
	var reason string
	if reviewStatus != model.EvidenceStatusApproved {
		reason = strings.TrimSpace(req.RejectionReason)
		if reason == "" {
			return dto.EvidenceReviewResult{}, fmt.Errorf("vui lòng nhập lý do từ chối hoặc yêu cầu bổ sung minh chứng")
		}
		if utf8.RuneCountInString(reason) > 1000 {
			return dto.EvidenceReviewResult{}, fmt.Errorf("lý do tối đa 1000 ký tự")
		}
	}
	return s.reviewPendingEvidences(ctx, reviewerID, []int64{req.EvidenceID}, reviewStatus, reason)
}

func (s *evidenceService) ApproveEvidenceList(ctx context.Context, reviewerID int64, evidenceIDs []int64) (dto.EvidenceReviewResult, error) {
	if len(evidenceIDs) == 0 {
		return dto.EvidenceReviewResult{}, fmt.Errorf("chưa có minh chứng nào trong danh sách để duyệt")
	}
	seen := make(map[int64]struct{}, len(evidenceIDs))
	uniqueIDs := make([]int64, 0, len(evidenceIDs))
	for _, evidenceID := range evidenceIDs {
		if evidenceID <= 0 {
			return dto.EvidenceReviewResult{}, fmt.Errorf("mã minh chứng không hợp lệ")
		}
		if _, exists := seen[evidenceID]; exists {
			continue
		}
		seen[evidenceID] = struct{}{}
		uniqueIDs = append(uniqueIDs, evidenceID)
	}
	return s.reviewPendingEvidences(ctx, reviewerID, uniqueIDs, model.EvidenceStatusApproved, "")
}

func (s *evidenceService) reviewPendingEvidences(ctx context.Context, reviewerID int64, evidenceIDs []int64, status model.EvidenceStatus, rejectionReason string) (dto.EvidenceReviewResult, error) {
	if reviewerID <= 0 {
		return dto.EvidenceReviewResult{}, fmt.Errorf("không xác định được người xử lý minh chứng")
	}
	updatedCount, err := s.repo.ReviewPendingEvidences(ctx, reviewerID, evidenceIDs, status, rejectionReason)
	if err != nil {
		return dto.EvidenceReviewResult{}, err
	}
	return dto.EvidenceReviewResult{
		UpdatedCount: updatedCount,
		SkippedCount: int64(len(evidenceIDs)) - updatedCount,
	}, nil
}

func (s *evidenceService) SubmitEvidence(
	ctx context.Context,
	userID,
	activityID int64,
	data string,
) error {
	const maximumEvidenceBytes = 5 * 1024 * 1024
	if userID <= 0 || activityID <= 0 {
		return fmt.Errorf("mã tài khoản và hoạt động không hợp lệ")
	}
	parts := strings.SplitN(data, ",", 2)
	if len(parts) != 2 || !strings.HasSuffix(parts[0], ";base64") {
		return fmt.Errorf("minh chứng phải là ảnh JPEG hoặc PNG hợp lệ")
	}
	var expectedType string
	switch parts[0] {
	case "data:image/jpeg;base64":
		expectedType = "image/jpeg"
	case "data:image/png;base64":
		expectedType = "image/png"
	default:
		return fmt.Errorf("chỉ chấp nhận ảnh JPEG hoặc PNG")
	}
	decoded, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil || len(decoded) == 0 {
		return fmt.Errorf("không thể đọc dữ liệu ảnh minh chứng")
	}
	if len(decoded) > maximumEvidenceBytes {
		return fmt.Errorf("ảnh minh chứng không được vượt quá 5 MB")
	}
	if detectedType := http.DetectContentType(decoded); !strings.HasPrefix(detectedType, expectedType) {
		return fmt.Errorf("định dạng ảnh không khớp với nội dung tệp")
	}
	return s.repo.SubmitEvidence(ctx, userID, activityID, data)
}

func (s *evidenceService) GetStudentEvidence(
	ctx context.Context,
	userID,
	activityID int64,
) (*model.Evidence, error) {
	if userID <= 0 || activityID <= 0 {
		return nil, fmt.Errorf("mã tài khoản và hoạt động không hợp lệ")
	}
	return s.repo.GetStudentEvidence(ctx, userID, activityID)
}

var (
	ErrEvidenceNotRegistered = repository.ErrEvidenceNotRegistered
	ErrEvidenceWindowClosed  = repository.ErrEvidenceWindowClosed
)
