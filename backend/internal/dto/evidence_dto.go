package dto

import (
	"time"

	"renluyen-dlu-backend/internal/model"
)

// EvidenceQueryReq chứa thông tin lọc tìm kiếm từ Frontend
type EvidenceQueryReq struct {
	Search        string     `form:"search"`
	Status        *int       `form:"status"`
	FacultyID     *int64     `form:"faculty_id"`
	MajorID       *int64     `form:"major_id"`
	ClassID       *int64     `form:"class_id"`
	FromDate      *time.Time `form:"from_date" time_format:"2006-01-02"`
	ToDate        *time.Time `form:"to_date" time_format:"2006-01-02"`
	SchoolYearID  *int64     `form:"school_year_id" binding:"omitempty,gt=0"`
	SchoolYear    string     `form:"school_year" binding:"omitempty,len=9"`
	Semester      *int       `form:"semester" binding:"omitempty,min=1,max=3"`
	Page          int        `form:"page" binding:"omitempty,min=1,max=1000000"`
	PageSize      int        `form:"page_size" binding:"omitempty,min=1,max=100"`
	SortBy        string     `form:"sort_by" binding:"omitempty,oneof=name score date"`
	SortDirection string     `form:"sort_direction" binding:"omitempty,oneof=asc desc"`
}

type EvidencePagination struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

type EvidenceFilterOptions struct {
	Faculties   []model.Faculty    `json:"faculties"`
	Majors      []model.Major      `json:"majors"`
	Classes     []model.Class      `json:"classes"`
	SchoolYears []model.SchoolYear `json:"school_years"`
}

// EvidenceStats cấu trúc phản hồi 4 ô thống kê
type EvidenceStats struct {
	Total    int64 `json:"total"`
	Pending  int64 `json:"pending"`
	Approved int64 `json:"approved"`
	Rejected int64 `json:"rejected"`
}

// UpdateStatusReq cấu trúc body cho API đổi trạng thái
type UpdateStatusReq struct {
	EvidenceID      int64  `json:"evidence_id" binding:"required,gt=0"`
	Status          int    `json:"status"` // 1: Duyệt, 2: Từ chối, 3: Cần bổ sung
	RejectionReason string `json:"rejection_reason"`
}

type ApproveEvidencesReq struct {
	EvidenceIDs []int64 `json:"evidence_ids" binding:"required,min=1,dive,gt=0"`
}

type EvidenceReviewResult struct {
	UpdatedCount int64 `json:"updated_count"`
	SkippedCount int64 `json:"skipped_count"`
}
