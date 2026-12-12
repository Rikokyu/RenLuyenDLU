package model

import "time"

type EvidenceStatus int

const (
	EvidenceStatusPending         EvidenceStatus = 0
	EvidenceStatusApproved        EvidenceStatus = 1
	EvidenceStatusRejected        EvidenceStatus = 2
	EvidenceStatusNeedsSupplement EvidenceStatus = 3
)

// Evidence follows the database key and relationship: each evidence row
// belongs to an Activity_Registration row through IdAcRegis.
type Evidence struct {
	SubmitAt                  *time.Time `gorm:"column:submitat" json:"submitted_at"`
	ID                        int64      `gorm:"primaryKey;column:id" json:"id"`
	Data                      string     `gorm:"column:data" json:"data"`
	Status                    int        `gorm:"column:status" json:"status"`
	RejectionReason           string     `gorm:"column:rejection_reason" json:"rejection_reason,omitempty"`
	IdAcRegis                 int64      `gorm:"column:idacregis" json:"id_ac_regis"`
	RegistrationEvidenceCount int64      `gorm:"column:registration_evidence_count;->;-:migration" json:"registration_evidence_count,omitempty"`

	Registration  ActivityRegistration `gorm:"foreignKey:IdAcRegis;references:ID" json:"registration"`
	ReviewHistory []EvidenceReview     `gorm:"foreignKey:EvidenceID" json:"review_history,omitempty"`
}

func (Evidence) TableName() string { return "evidence" }

type EvidenceReview struct {
	ID             int64          `gorm:"primaryKey" json:"id"`
	EvidenceID     int64          `json:"evidence_id"`
	ReviewerID     int64          `json:"reviewer_id"`
	ReviewerName   string         `gorm:"->;-:migration" json:"reviewer_name"`
	ReviewedAt     time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"reviewed_at"`
	PreviousStatus EvidenceStatus `json:"previous_status"`
	NewStatus      EvidenceStatus `json:"new_status"`
	Reason         string         `json:"reason"`
}

func (EvidenceReview) TableName() string { return "evidence_review" }
