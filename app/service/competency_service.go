package service

import (
	"context"
	"errors"
	"strings"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

var (
	ErrCompetencyInvalidInput         = errors.New("invalid input")
	ErrCompetencyNameRequired         = errors.New("competency name is required")
	ErrCompetencyCategoryMissing      = errors.New("competency category not found")
	ErrCompetencyInvalidProficiency   = errors.New("proficiency level must be one of: beginner, intermediate, advanced, expert")
	ErrCompetencyNotFound             = errors.New("competency not found")
	ErrCompetencyHasPendingValidation = errors.New("competency has a pending validation and cannot be modified or deleted")
)

type CompetencyService interface {
	Create(ctx context.Context, userID int64, req model.CreateCompetencyRequest) (*model.Competency, error)
	FindAll(ctx context.Context, userID int64) ([]model.Competency, error)
	FindByID(ctx context.Context, userID int64, id int64) (*model.Competency, error)
	Update(ctx context.Context, userID int64, id int64, req model.UpdateCompetencyRequest) (*model.Competency, error)
	Delete(ctx context.Context, userID int64, id int64) error
}

type competencyService struct {
	competencyRepo repository.CompetencyRepository
	categoryRepo   repository.CompetencyCategoryRepository
	roleRepo       repository.RoleRepository
}

func NewCompetencyService(
	competencyRepo repository.CompetencyRepository,
	categoryRepo repository.CompetencyCategoryRepository,
	roleRepo repository.RoleRepository,
) CompetencyService {
	return &competencyService{
		competencyRepo: competencyRepo,
		categoryRepo:   categoryRepo,
		roleRepo:       roleRepo,
	}
}

// Create adds a competency owned by the authenticated user.
func (s *competencyService) Create(
	ctx context.Context,
	userID int64,
	req model.CreateCompetencyRequest,
) (*model.Competency, error) {
	name, categoryID, proficiency, err := s.validateCompetencyFields(
		ctx, req.Name, req.CategoryID, req.ProficiencyLevel,
	)
	if err != nil {
		return nil, err
	}

	competency := &model.Competency{
		UserID:           userID,
		CategoryID:       categoryID,
		Name:             name,
		Description:      normalizedDescription(req.Description),
		ProficiencyLevel: proficiency,
	}

	return s.competencyRepo.Create(ctx, competency)
}

// FindAll lists competencies. Students see only their own; admins see all.
func (s *competencyService) FindAll(
	ctx context.Context,
	userID int64,
) ([]model.Competency, error) {
	isAdmin, err := isUserAdmin(ctx, s.roleRepo, userID)
	if err != nil {
		return nil, err
	}

	var ownerFilter *int64
	if !isAdmin {
		ownerFilter = &userID
	}

	return s.competencyRepo.FindAll(ctx, ownerFilter)
}

// FindByID returns a competency if the caller owns it or is admin.
// Returns ErrCompetencyNotFound for other people's data (no leak).
func (s *competencyService) FindByID(
	ctx context.Context,
	userID int64,
	id int64,
) (*model.Competency, error) {
	if id <= 0 {
		return nil, ErrCompetencyInvalidInput
	}

	competency, err := s.competencyRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrCompetencyNotFound) {
			return nil, ErrCompetencyNotFound
		}

		return nil, err
	}

	if competency.UserID != userID {
		isAdmin, err := isUserAdmin(ctx, s.roleRepo, userID)
		if err != nil {
			return nil, err
		}

		if !isAdmin {
			return nil, ErrCompetencyNotFound
		}
	}

	return competency, nil
}

// Update modifies a competency the caller owns (or admin).
func (s *competencyService) Update(
	ctx context.Context,
	userID int64,
	id int64,
	req model.UpdateCompetencyRequest,
) (*model.Competency, error) {
	if id <= 0 {
		return nil, ErrCompetencyInvalidInput
	}

	existing, err := s.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if err := s.ensureNoPendingValidation(ctx, existing.ID); err != nil {
		return nil, err
	}

	name, categoryID, proficiency, err := s.validateCompetencyFields(
		ctx, req.Name, req.CategoryID, req.ProficiencyLevel,
	)
	if err != nil {
		return nil, err
	}

	competency := &model.Competency{
		ID:               existing.ID,
		UserID:           existing.UserID,
		CategoryID:       categoryID,
		Name:             name,
		Description:      normalizedDescription(req.Description),
		ProficiencyLevel: proficiency,
	}

	return s.competencyRepo.Update(ctx, competency)
}

// Delete removes a competency the caller owns (or admin), unless it has a
// pending validation.
func (s *competencyService) Delete(
	ctx context.Context,
	userID int64,
	id int64,
) error {
	if id <= 0 {
		return ErrCompetencyInvalidInput
	}

	competency, err := s.FindByID(ctx, userID, id)
	if err != nil {
		return err
	}

	if err := s.ensureNoPendingValidation(ctx, competency.ID); err != nil {
		return err
	}

	return s.competencyRepo.Delete(ctx, competency.ID)
}

// ensureNoPendingValidation blocks changes while the competency has a pending
// validation.
func (s *competencyService) ensureNoPendingValidation(
	ctx context.Context,
	competencyID int64,
) error {
	hasPending, err := s.competencyRepo.HasPendingValidation(ctx, competencyID)
	if err != nil {
		return err
	}

	if hasPending {
		return ErrCompetencyHasPendingValidation
	}

	return nil
}

// validateCompetencyFields trims the name, checks the category exists, and
// validates the optional proficiency level.
func (s *competencyService) validateCompetencyFields(
	ctx context.Context,
	rawName string,
	categoryID int64,
	rawProficiency *string,
) (string, int64, *string, error) {
	name := strings.TrimSpace(rawName)
	if name == "" {
		return "", 0, nil, ErrCompetencyNameRequired
	}

	if categoryID <= 0 {
		return "", 0, nil, ErrCompetencyCategoryMissing
	}

	if _, err := s.categoryRepo.FindByID(ctx, categoryID); err != nil {
		if errors.Is(err, repository.ErrCompetencyCategoryNotFound) {
			return "", 0, nil, ErrCompetencyCategoryMissing
		}

		return "", 0, nil, err
	}

	proficiency, err := validateOptionalProficiency(rawProficiency)
	if err != nil {
		return "", 0, nil, err
	}

	return name, categoryID, proficiency, nil
}

// validateOptionalProficiency checks an optional proficiency level against
// the allowed enum: nil/blank -> nil, otherwise must be valid.
func validateOptionalProficiency(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}

	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil, nil
	}

	if !model.ValidProficiencyLevels[value] {
		return nil, ErrCompetencyInvalidProficiency
	}

	return &value, nil
}
