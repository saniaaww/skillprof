package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

type fakeCompetencyCategoryRepository struct {
	categories map[int64]*model.CompetencyCategory
	nextID     int64
}

func newFakeCompetencyCategoryRepository() *fakeCompetencyCategoryRepository {
	return &fakeCompetencyCategoryRepository{
		categories: map[int64]*model.CompetencyCategory{},
		nextID:     1,
	}
}

func (f *fakeCompetencyCategoryRepository) Create(
	_ context.Context,
	category *model.CompetencyCategory,
) (*model.CompetencyCategory, error) {
	for _, existing := range f.categories {
		if existing.Name == category.Name {
			return nil, repository.ErrCompetencyCategoryNameExists
		}
	}

	category.ID = f.nextID
	f.nextID++

	now := time.Now()
	category.CreatedAt = now
	category.UpdatedAt = now

	copied := *category
	f.categories[copied.ID] = &copied

	return &copied, nil
}

func (f *fakeCompetencyCategoryRepository) FindAll(
	_ context.Context,
) ([]model.CompetencyCategory, error) {
	result := make([]model.CompetencyCategory, 0, len(f.categories))
	for _, category := range f.categories {
		result = append(result, *category)
	}

	return result, nil
}

func (f *fakeCompetencyCategoryRepository) FindByID(
	_ context.Context,
	id int64,
) (*model.CompetencyCategory, error) {
	category, ok := f.categories[id]
	if !ok {
		return nil, repository.ErrCompetencyCategoryNotFound
	}

	copied := *category
	return &copied, nil
}

func (f *fakeCompetencyCategoryRepository) Update(
	_ context.Context,
	category *model.CompetencyCategory,
) (*model.CompetencyCategory, error) {
	existing, ok := f.categories[category.ID]
	if !ok {
		return nil, repository.ErrCompetencyCategoryNotFound
	}

	for _, other := range f.categories {
		if other.ID != category.ID && other.Name == category.Name {
			return nil, repository.ErrCompetencyCategoryNameExists
		}
	}

	existing.Name = category.Name
	existing.Description = category.Description
	existing.UpdatedAt = time.Now()

	copied := *existing
	return &copied, nil
}

func (f *fakeCompetencyCategoryRepository) Delete(
	_ context.Context,
	id int64,
) error {
	if _, ok := f.categories[id]; !ok {
		return repository.ErrCompetencyCategoryNotFound
	}

	delete(f.categories, id)
	return nil
}

func TestCompetencyCategoryServiceCreateAndFind(t *testing.T) {
	svc := NewCompetencyCategoryService(newFakeCompetencyCategoryRepository())
	ctx := context.Background()

	created, err := svc.Create(ctx, model.CreateCompetencyCategoryRequest{
		Name: "Programming",
	})
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	found, err := svc.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("FindByID: unexpected error: %v", err)
	}

	if found.Name != "Programming" {
		t.Fatalf("FindByID: expected %q, got %q", "Programming", found.Name)
	}

	all, err := svc.FindAll(ctx)
	if err != nil {
		t.Fatalf("FindAll: unexpected error: %v", err)
	}

	if len(all) != 1 {
		t.Fatalf("FindAll: expected 1 category, got %d", len(all))
	}
}

func TestCompetencyCategoryServiceCreateValidation(t *testing.T) {
	svc := NewCompetencyCategoryService(newFakeCompetencyCategoryRepository())
	ctx := context.Background()

	_, err := svc.Create(ctx, model.CreateCompetencyCategoryRequest{Name: ""})
	if !errors.Is(err, ErrCompetencyCategoryInvalidInput) {
		t.Fatalf("expected ErrCompetencyCategoryInvalidInput, got %v", err)
	}
}

func TestCompetencyCategoryServiceCreateDuplicate(t *testing.T) {
	svc := NewCompetencyCategoryService(newFakeCompetencyCategoryRepository())
	ctx := context.Background()

	if _, err := svc.Create(ctx, model.CreateCompetencyCategoryRequest{Name: "Leadership"}); err != nil {
		t.Fatalf("first Create: unexpected error: %v", err)
	}

	_, err := svc.Create(ctx, model.CreateCompetencyCategoryRequest{Name: "Leadership"})
	if !errors.Is(err, ErrCompetencyCategoryAlreadyExists) {
		t.Fatalf("expected ErrCompetencyCategoryAlreadyExists, got %v", err)
	}
}

func TestCompetencyCategoryServiceUpdateNotFound(t *testing.T) {
	svc := NewCompetencyCategoryService(newFakeCompetencyCategoryRepository())
	ctx := context.Background()

	_, err := svc.Update(ctx, 9999, model.UpdateCompetencyCategoryRequest{Name: "X"})
	if !errors.Is(err, ErrCompetencyCategoryNotFound) {
		t.Fatalf("expected ErrCompetencyCategoryNotFound, got %v", err)
	}
}

func TestCompetencyCategoryServiceDeleteNotFound(t *testing.T) {
	svc := NewCompetencyCategoryService(newFakeCompetencyCategoryRepository())
	ctx := context.Background()

	err := svc.Delete(ctx, 9999)
	if !errors.Is(err, ErrCompetencyCategoryNotFound) {
		t.Fatalf("expected ErrCompetencyCategoryNotFound, got %v", err)
	}
}
