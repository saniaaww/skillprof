package model

import "time"

const (
	ValidationStatusPending          = "pending"
	ValidationStatusApproved         = "approved"
	ValidationStatusRejected         = "rejected"
	ValidationStatusRevisionRequired = "revision_required"
)

type Validation struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"user_id"`
	PortfolioID  *int64     `json:"portfolio_id,omitempty"`
	CompetencyID *int64     `json:"competency_id,omitempty"`
	ValidatorID  *int64     `json:"validator_id,omitempty"`
	Status       string     `json:"status"`
	Notes        *string    `json:"notes,omitempty"`
	SubmittedAt  *time.Time `json:"submitted_at,omitempty"`
	ReviewedAt   *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type ValidationHistory struct {
	ID             int64     `json:"id"`
	ValidationID   int64     `json:"validation_id"`
	ChangedBy      int64     `json:"changed_by"`
	PreviousStatus *string   `json:"previous_status,omitempty"`
	NewStatus      string    `json:"new_status"`
	Notes          *string   `json:"notes,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}
