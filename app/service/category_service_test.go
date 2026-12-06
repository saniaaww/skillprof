package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

type fakeCategoryRepository struct {
	categories map[int64]*model.Category
	nextID     int64
}

func newFakeCategoryRepository() *fakeCategoryRepository {
	return &fakeCategoryRepository{
		categories: map[int64]*model.Category{},
		nextID:     1,
	}
}

func (f *fakeCategoryRepository) Create(
	_ context.Context,
	category *model.Category,
) (*model.Category, error) {
	for _, existing := range f.categories {
		if existing.Name == category.Name {
			return nil, repository.ErrCategoryNameExists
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

func (f *fakeCategoryRepository) FindAll(
	_ context.Context,
) ([]model.Category, error) {
	result := make([]model.Category, 0, len(f.categories))
	for _, category := range f.categories {
		result = append(result, *category)
	}

	return result, nil
}

func (f *fakeCategoryRepository) FindByID(
	_ context.Context,
	id int64,
) (*model.Category, error) {
	category, ok := f.categories[id]
	if !ok {
		return nil, repository.ErrCategoryNotFound
	}

	copied := *category
	return &copied, nil
}

func (f *fakeCategoryRepository) Update(
	_ context.Context,
	category *model.Category,
) (*model.Category, error) {
	existing, ok := f.categories[category.ID]
	if !ok {
		return nil, repository.ErrCategoryNotFound
	}

	for _, other := range f.categories {
		if other.ID != category.ID && other.Name == category.Name {
			return nil, repository.ErrCategoryNameExists
		}
	}

	existing.Name = category.Name
	existing.Description = category.Description
	existing.UpdatedAt = time.Now()

	copied := *existing
	return &copied, nil
}

func (f *fakeCategoryRepository) Delete(
	_ context.Context,
	id int64,
) error {
	if _, ok := f.categories[id]; !ok {
		return repository.ErrCategoryNotFound
	}

	delete(f.categories, id)
	return nil
}

func TestCategoryServiceCreateAndFind(t *testing.T) {
	svc := NewCategoryService(newFakeCategoryRepository())
	ctx := context.Background()

	description := "Kegiatan akademik"

	created, err := svc.Create(ctx, model.CreateCategoryRequest{
		Name:        "  Academic  ",
		Description: &description,
	})
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if created.Name != "Academic" {
		t.Fatalf("Create: expected trimmed name %q, got %q", "Academic", created.Name)
	}

	if created.ID <= 0 {
		t.Fatalf("Create: expected positive ID, got %d", created.ID)
	}

	found, err := svc.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("FindByID: unexpected error: %v", err)
	}

	if found.Name != "Academic" {
		t.Fatalf("FindByID: expected name %q, got %q", "Academic", found.Name)
	}

	all, err := svc.FindAll(ctx)
	if err != nil {
		t.Fatalf("FindAll: unexpected error: %v", err)
	}

	if len(all) != 1 {
		t.Fatalf("FindAll: expected 1 category, got %d", len(all))
	}
}

func TestCategoryServiceCreateValidation(t *testing.T) {
	svc := NewCategoryService(newFakeCategoryRepository())
	ctx := context.Background()

	_, err := svc.Create(ctx, model.CreateCategoryRequest{Name: "   "})
	if !errors.Is(err, ErrCategoryInvalidInput) {
		t.Fatalf("expected ErrCategoryInvalidInput, got %v", err)
	}
}

func TestCategoryServiceCreateDuplicate(t *testing.T) {
	svc := NewCategoryService(newFakeCategoryRepository())
	ctx := context.Background()

	if _, err := svc.Create(ctx, model.CreateCategoryRequest{Name: "Project"}); err != nil {
		t.Fatalf("first Create: unexpected error: %v", err)
	}

	_, err := svc.Create(ctx, model.CreateCategoryRequest{Name: "Project"})
	if !errors.Is(err, ErrCategoryAlreadyExists) {
		t.Fatalf("expected ErrCategoryAlreadyExists, got %v", err)
	}
}

func TestCategoryServiceUpdate(t *testing.T) {
	svc := NewCategoryService(newFakeCategoryRepository())
	ctx := context.Background()

	created, err := svc.Create(ctx, model.CreateCategoryRequest{Name: "Project"})
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	updated, err := svc.Update(ctx, created.ID, model.UpdateCategoryRequest{
		Name: "Software Project",
	})
	if err != nil {
		t.Fatalf("Update: unexpected error: %v", err)
	}

	if updated.Name != "Software Project" {
		t.Fatalf("Update: expected %q, got %q", "Software Project", updated.Name)
	}

	_, err = svc.Update(ctx, 9999, model.UpdateCategoryRequest{Name: "X"})
	if !errors.Is(err, ErrCategoryNotFound) {
		t.Fatalf("expected ErrCategoryNotFound, got %v", err)
	}
}

func TestCategoryServiceDelete(t *testing.T) {
	svc := NewCategoryService(newFakeCategoryRepository())
	ctx := context.Background()

	created, err := svc.Create(ctx, model.CreateCategoryRequest{Name: "Project"})
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	if err := svc.Delete(ctx, created.ID); !errors.Is(err, ErrCategoryNotFound) {
		t.Fatalf("expected ErrCategoryNotFound after delete, got %v", err)
	}
}

func TestCategoryServiceBlankDescriptionBecomesNil(t *testing.T) {
	svc := NewCategoryService(newFakeCategoryRepository())
	ctx := context.Background()

	blank := "   "

	created, err := svc.Create(ctx, model.CreateCategoryRequest{
		Name:        "Academic",
		Description: &blank,
	})
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if created.Description != nil {
		t.Fatalf("expected nil description, got %q", *created.Description)
	}
}
