package model

const (
	ProficiencyBeginner     = "beginner"
	ProficiencyIntermediate = "intermediate"
	ProficiencyAdvanced     = "advanced"
	ProficiencyExpert       = "expert"
)

var ValidProficiencyLevels = map[string]bool{
	ProficiencyBeginner:     true,
	ProficiencyIntermediate: true,
	ProficiencyAdvanced:     true,
	ProficiencyExpert:       true,
}

type CreateCompetencyRequest struct {
	Name             string  `json:"name"`
	CategoryID       int64   `json:"category_id"`
	Description      *string `json:"description"`
	ProficiencyLevel *string `json:"proficiency_level"`
}

type UpdateCompetencyRequest struct {
	Name             string  `json:"name"`
	CategoryID       int64   `json:"category_id"`
	Description      *string `json:"description"`
	ProficiencyLevel *string `json:"proficiency_level"`
}
