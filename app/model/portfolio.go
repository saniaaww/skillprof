package model

import "time"

type Portfolio struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	CategoryID  int64      `json:"category_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	StartDate   *time.Time `json:"start_date,omitempty"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type PortfolioEvidence struct {
	ID           int64     `json:"id"`
	PortfolioID  int64     `json:"portfolio_id"`
	Title        string    `json:"title"`
	Description  *string   `json:"description,omitempty"`
	FileURL      *string   `json:"file_url,omitempty"`
	EvidenceType *string   `json:"evidence_type,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
