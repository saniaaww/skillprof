package model

type CreateValidationRequest struct {
	PortfolioID  *int64 `json:"portfolio_id"`
	CompetencyID *int64 `json:"competency_id"`
}

type DecideValidationRequest struct {
	Status string  `json:"status"`
	Notes  *string `json:"notes"`
}

type ValidationDetail struct {
	Validation Validation          `json:"validation"`
	Portfolio  *Portfolio          `json:"portfolio,omitempty"`
	Competency *Competency         `json:"competency,omitempty"`
	Evidences  []PortfolioEvidence `json:"evidences"`
}
