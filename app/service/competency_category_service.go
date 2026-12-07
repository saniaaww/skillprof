package service

import (
	"context"
	"errors"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

type CompetencyCategoryService interface {
	Create(ctx context.Context, req model.CreateCompetencyCategoryRequest) (*model.CompetencyCategory, error)
	FindAll(ctx context.Context) ([]model.CompetencyCategory, error)
	FindByID(ctx context.Context, id int64) (*model.CompetencyCategory, error)
	Update(ctx context.Context, id int64, req model.UpdateCompetencyCategoryRequest) (*model.CompetencyCategory, error)
	Delete(ctx context.Context, id int64) error
}

type competencyCategoryService struct {
	categoryRepo repository.CompetencyCategoryRepository
}

func NewCompetencyCategoryService(
	categoryRepo repository.CompetencyCategoryRepository,
) CompetencyCategoryService {
	return &competencyCategoryService{
		categoryRepo: categoryRepo,
	}
}

// Create adds a new competency category.
func (s *competencyCategoryService) Create(
	ctx context.Context,
	req model.CreateCompetencyCategoryRequest,
) (*model.CompetencyCategory, error) {
	name, err := normalizedCategoryName(req.Name)
	if err != nil {
		return nil, ErrCompetencyCategoryInvalidInput
	}

	category := &model.CompetencyCategory{
		Name:        name,
		Description: normalizedDescription(req.Description),
	}

	created, err := s.categoryRepo.Create(ctx, category)
	if err != nil {
		if errors.Is(err, repository.ErrCompetencyCategoryNameExists) {
			return nil, ErrCompetencyCategoryAlreadyExists
		}

		return nil, err
	}

	return created, nil
}

// FindAll returns every competency category.
func (s *competencyCategoryService) FindAll(
	ctx context.Context,
) ([]model.CompetencyCategory, error) {
	return s.categoryRepo.FindAll(ctx)
}

// FindByID returns a single competency category.
func (s *competencyCategoryService) FindByID(
	ctx context.Context,
	id int64,
) (*model.CompetencyCategory, error) {
	if id <= 0 {
		return nil, ErrCompetencyCategoryInvalidInput
	}

	category, err := s.categoryRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrCompetencyCategoryNotFound) {
			return nil, ErrCompetencyCategoryNotFound
		}

		return nil, err
	}

	return category, nil
}

// Update modifies an existing competency category.
func (s *competencyCategoryService) Update(
	ctx context.Context,
	id int64,
	req model.UpdateCompetencyCategoryRequest,
) (*model.CompetencyCategory, error) {
	if id <= 0 {
		return nil, ErrCompetencyCategoryInvalidInput
	}

	name, err := normalizedCategoryName(req.Name)
	if err != nil {
		return nil, ErrCompetencyCategoryInvalidInput
	}

	category := &model.CompetencyCategory{
		ID:          id,
		Name:        name,
		Description: normalizedDescription(req.Description),
	}

	updated, err := s.categoryRepo.Update(ctx, category)
	if err != nil {
		if errors.Is(err, repository.ErrCompetencyCategoryNotFound) {
			return nil, ErrCompetencyCategoryNotFound
		}

		if errors.Is(err, repository.ErrCompetencyCategoryNameExists) {
			return nil, ErrCompetencyCategoryAlreadyExists
		}

		return nil, err
	}

	return updated, nil
}

// Delete removes a competency category that is no longer referenced.
func (s *competencyCategoryService) Delete(
	ctx context.Context,
	id int64,
) error {
	if id <= 0 {
		return ErrCompetencyCategoryInvalidInput
	}

	err := s.categoryRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrCompetencyCategoryNotFound) {
			return ErrCompetencyCategoryNotFound
		}

		if errors.Is(err, repository.ErrCompetencyCategoryInUse) {
			return ErrCompetencyCategoryStillInUse
		}

		return err
	}

	return nil
}
