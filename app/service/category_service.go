package service

import (
	"context"
	"errors"
	"strings"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

var (
	ErrCategoryInvalidInput            = errors.New("category name is required")
	ErrCategoryAlreadyExists           = errors.New("category name already exists")
	ErrCategoryNotFound                = errors.New("category not found")
	ErrCategoryStillInUse              = errors.New("category is still in use")
	ErrCompetencyCategoryInvalidInput  = errors.New("competency category name is required")
	ErrCompetencyCategoryAlreadyExists = errors.New("competency category name already exists")
	ErrCompetencyCategoryNotFound      = errors.New("competency category not found")
	ErrCompetencyCategoryStillInUse    = errors.New("competency category is still in use")
)

type CategoryService interface {
	Create(ctx context.Context, req model.CreateCategoryRequest) (*model.Category, error)
	FindAll(ctx context.Context) ([]model.Category, error)
	FindByID(ctx context.Context, id int64) (*model.Category, error)
	Update(ctx context.Context, id int64, req model.UpdateCategoryRequest) (*model.Category, error)
	Delete(ctx context.Context, id int64) error
}

type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) CategoryService {
	return &categoryService{
		categoryRepo: categoryRepo,
	}
}

// Create adds a new portfolio category.
func (s *categoryService) Create(
	ctx context.Context,
	req model.CreateCategoryRequest,
) (*model.Category, error) {
	name, err := normalizedCategoryName(req.Name)
	if err != nil {
		return nil, err
	}

	category := &model.Category{
		Name:        name,
		Description: normalizedDescription(req.Description),
	}

	created, err := s.categoryRepo.Create(ctx, category)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNameExists) {
			return nil, ErrCategoryAlreadyExists
		}

		return nil, err
	}

	return created, nil
}

// FindAll returns every portfolio category.
func (s *categoryService) FindAll(
	ctx context.Context,
) ([]model.Category, error) {
	return s.categoryRepo.FindAll(ctx)
}

// FindByID returns a single portfolio category.
func (s *categoryService) FindByID(
	ctx context.Context,
	id int64,
) (*model.Category, error) {
	if id <= 0 {
		return nil, ErrCategoryInvalidInput
	}

	category, err := s.categoryRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return nil, ErrCategoryNotFound
		}

		return nil, err
	}

	return category, nil
}

// Update modifies an existing portfolio category.
func (s *categoryService) Update(
	ctx context.Context,
	id int64,
	req model.UpdateCategoryRequest,
) (*model.Category, error) {
	if id <= 0 {
		return nil, ErrCategoryInvalidInput
	}

	name, err := normalizedCategoryName(req.Name)
	if err != nil {
		return nil, err
	}

	category := &model.Category{
		ID:          id,
		Name:        name,
		Description: normalizedDescription(req.Description),
	}

	updated, err := s.categoryRepo.Update(ctx, category)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return nil, ErrCategoryNotFound
		}

		if errors.Is(err, repository.ErrCategoryNameExists) {
			return nil, ErrCategoryAlreadyExists
		}

		return nil, err
	}

	return updated, nil
}

// Delete removes a portfolio category that is no longer referenced.
func (s *categoryService) Delete(
	ctx context.Context,
	id int64,
) error {
	if id <= 0 {
		return ErrCategoryInvalidInput
	}

	err := s.categoryRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return ErrCategoryNotFound
		}

		if errors.Is(err, repository.ErrCategoryInUse) {
			return ErrCategoryStillInUse
		}

		return err
	}

	return nil
}

// normalizedCategoryName trims and validates a category name.
func normalizedCategoryName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", ErrCategoryInvalidInput
	}

	return name, nil
}

// normalizedDescription trims an optional description, mapping blank to nil.
func normalizedDescription(raw *string) *string {
	if raw == nil {
		return nil
	}

	description := strings.TrimSpace(*raw)
	if description == "" {
		return nil
	}

	return &description
}
