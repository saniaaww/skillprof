package model

import "time"

type Competency struct {
	ID               int64     `json:"id"`
	UserID           int64     `json:"user_id"`
	CategoryID       int64     `json:"category_id"`
	Name             string    `json:"name"`
	Description      *string   `json:"description,omitempty"`
	ProficiencyLevel *string   `json:"proficiency_level,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
