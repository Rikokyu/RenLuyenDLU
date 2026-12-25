package dto

import "time"

type ActivityQuery struct {
	Search          string `form:"search"`
	Status          *int   `form:"status"`
	FromDate        string `form:"from_date"`
	ToDate          string `form:"to_date"`
	IncludeDrafts   bool   `form:"include_drafts"`
	IncludeArchived bool   `form:"include_archived"`
	DraftOwnerID    int64  `form:"-"`
}

type ActivityMutation struct {
	ActivityCode               string                   `json:"activityCode"`
	Title                      string                   `json:"title" binding:"required"`
	ActivityCategory           string                   `json:"activityCategory" binding:"required"`
	ParticipationType          string                   `json:"participationType" binding:"required"`
	SchoolYearID               int64                    `json:"schoolYearId" binding:"required,gt=0"`
	TimeBegin                  time.Time                `json:"timeBegin" binding:"required"`
	TimeEnd                    time.Time                `json:"timeEnd" binding:"required"`
	Slot                       int                      `json:"slot" binding:"required,gt=0"`
	Detail                     string                   `json:"detail"`
	Score                      int                      `json:"score" binding:"gte=0"`
	Location                   string                   `json:"location"`
	IsDraft                    *bool                    `json:"isDraft"`
	IsArchived                 *bool                    `json:"isArchived"`
	RequiresApproval           *bool                    `json:"requiresApproval"`
	AllowClassEvidenceApproval *bool                    `json:"allowClassEvidenceApproval"`
	Periods                    []ActivityPeriodMutation `json:"periods"`
	UserID                     int64                    `json:"-"`
	AddressDetailID            *int64                   `json:"addressDetailId"`
}

type ActivitySemester struct {
	ID       int64  `json:"id"`
	Year     string `json:"year"`
	Semester int    `json:"semester"`
}

type ActivityPeriodMutation struct {
	ID                int64                             `json:"id"`
	Name              string                            `json:"name"`
	Location          string                            `json:"location"`
	RegistrationBegin time.Time                         `json:"registrationBegin"`
	RegistrationEnd   time.Time                         `json:"registrationEnd"`
	TimeBegin         time.Time                         `json:"timeBegin"`
	TimeEnd           time.Time                         `json:"timeEnd"`
	Capacity          int                               `json:"capacity"`
	ClassAllocations  []ActivityClassAllocationMutation `json:"classAllocations"`
}

type ActivityClassAllocationMutation struct {
	ClassCode string `json:"classCode"`
	Capacity  int    `json:"capacity"`
}

type ActivityPeriod struct {
	ID                int64                     `json:"id"`
	Name              string                    `json:"name"`
	Location          string                    `json:"location"`
	RegistrationBegin time.Time                 `json:"registrationBegin"`
	RegistrationEnd   time.Time                 `json:"registrationEnd"`
	TimeBegin         time.Time                 `json:"timeBegin"`
	TimeEnd           time.Time                 `json:"timeEnd"`
	Capacity          int                       `json:"capacity"`
	RegisteredCount   int64                     `json:"registeredCount"`
	ClassAllocations  []ActivityClassAllocation `json:"classAllocations"`
	Attachments       []ActivityAttachment      `json:"attachments,omitempty"`
}

type ActivityClassAllocation struct {
	ClassCode       string `json:"classCode"`
	Capacity        int    `json:"capacity"`
	RegisteredCount int64  `json:"registeredCount"`
}

type ActivityAttachment struct {
	ID          int64  `json:"id"`
	PeriodID    *int64 `json:"periodId,omitempty"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"downloadUrl"`
}

type ActivityListItem struct {
	ID                         int64            `json:"id"`
	ActivityCode               string           `json:"activityCode"`
	Title                      string           `json:"title"`
	Organizer                  string           `json:"organizer"`
	ActivityCategory           string           `json:"activityCategory" gorm:"column:activity_category"`
	ParticipationType          string           `json:"participationType" gorm:"column:participation_type"`
	SchoolYearID               *int64           `json:"schoolYearId" gorm:"column:school_year_id"`
	TimeBegin                  time.Time        `json:"timeBegin"`
	TimeEnd                    time.Time        `json:"timeEnd"`
	Slot                       int              `json:"slot"`
	RegisteredCount            int64            `json:"registeredCount"`
	Score                      int              `json:"score"`
	Status                     int              `json:"status"`
	Detail                     string           `json:"detail"`
	Location                   string           `json:"location"`
	UserID                     int64            `json:"userId"`
	IsDraft                    bool             `json:"isDraft"`
	RequiresApproval           bool             `json:"requiresApproval"`
	AllowClassEvidenceApproval bool             `json:"allowClassEvidenceApproval" gorm:"column:allow_class_evidence_approval"`
	Periods                    []ActivityPeriod `json:"periods" gorm:"-"`
}

type ActivityRegistrationResult struct {
	RegistrationID   int64     `json:"registrationId"`
	ActivityID       int64     `json:"activityId"`
	StudentCode      string    `json:"studentCode"`
	RegisteredAt     time.Time `json:"registeredAt"`
	Status           int       `json:"status"`
	RequiresApproval bool      `json:"requiresApproval"`
	PeriodID         *int64    `json:"periodId,omitempty"`
}

type ActivityRegistrationMutation struct {
	PeriodID *int64 `json:"periodId"`
}

type ActivityRegistrationReviewMutation struct {
	Status int `json:"status" binding:"oneof=1 3"`
}

type ActivityRegistrationListItem struct {
	ID           int64     `json:"id"`
	StudentCode  string    `json:"studentCode"`
	StudentName  string    `json:"studentName"`
	RegisteredAt time.Time `json:"registeredAt"`
	PeriodName   string    `json:"periodName"`
}
