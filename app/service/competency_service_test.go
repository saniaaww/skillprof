package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

type fakeCompetencyRepository struct {
	competencies map[int64]*model.Competency
	nextID       int64
	pendingIDs   map[int64]bool
	findAllFn    func(userID *int64) ([]model.Competency, error)
}

func newFakeCompetencyRepository() *fakeCompetencyRepository {
	return &fakeCompetencyRepository{
		competencies: map[int64]*model.Competency{},
		nextID:       1,
		pendingIDs:   map[int64]bool{},
	}
}

func (f *fakeCompetencyRepository) Create(
	_ context.Context,
	competency *model.Competency,
) (*model.Competency, error) {
	competency.ID = f.nextID
	f.nextID++

	now := time.Now()
	competency.CreatedAt = now
	competency.UpdatedAt = now

	copied := *competency
	f.competencies[copied.ID] = &copied

	return &copied, nil
}

func (f *fakeCompetencyRepository) FindAll(
	_ context.Context,
	userID *int64,
) ([]model.Competency, error) {
	if f.findAllFn != nil {
		return f.findAllFn(userID)
	}

	result := make([]model.Competency, 0)

	for _, competency := range f.competencies {
		if userID != nil && competency.UserID != *userID {
			continue
		}

		result = append(result, *competency)
	}

	return result, nil
}

func (f *fakeCompetencyRepository) FindByID(
	_ context.Context,
	id int64,
) (*model.Competency, error) {
	competency, ok := f.competencies[id]
	if !ok {
		return nil, repository.ErrCompetencyNotFound
	}

	copied := *competency
	return &copied, nil
}

func (f *fakeCompetencyRepository) Update(
	_ context.Context,
	competency *model.Competency,
) (*model.Competency, error) {
	if _, ok := f.competencies[competency.ID]; !ok {
		return nil, repository.ErrCompetencyNotFound
	}

	competency.UpdatedAt = time.Now()

	copied := *competency
	f.competencies[copied.ID] = &copied

	return &copied, nil
}

func (f *fakeCompetencyRepository) Delete(
	_ context.Context,
	id int64,
) error {
	if _, ok := f.competencies[id]; !ok {
		return repository.ErrCompetencyNotFound
	}

	delete(f.competencies, id)
	return nil
}

func (f *fakeCompetencyRepository) HasPendingValidation(
	_ context.Context,
	competencyID int64,
) (bool, error) {
	return f.pendingIDs[competencyID], nil
}

type fakeCompetencyCategoryRepositoryStub struct {
	ids map[int64]bool
}

func newFakeCompetencyCategoryRepositoryStub() *fakeCompetencyCategoryRepositoryStub {
	return &fakeCompetencyCategoryRepositoryStub{ids: map[int64]bool{1: true, 2: true}}
}

func (f *fakeCompetencyCategoryRepositoryStub) Create(
	_ context.Context,
	_ *model.CompetencyCategory,
) (*model.CompetencyCategory, error) {
	return nil, nil
}

func (f *fakeCompetencyCategoryRepositoryStub) FindAll(
	_ context.Context,
) ([]model.CompetencyCategory, error) {
	return nil, nil
}

func (f *fakeCompetencyCategoryRepositoryStub) FindByID(
	_ context.Context,
	id int64,
) (*model.CompetencyCategory, error) {
	if !f.ids[id] {
		return nil, repository.ErrCompetencyCategoryNotFound
	}

	return &model.CompetencyCategory{ID: id, Name: "Programming"}, nil
}

func (f *fakeCompetencyCategoryRepositoryStub) Update(
	_ context.Context,
	_ *model.CompetencyCategory,
) (*model.CompetencyCategory, error) {
	return nil, nil
}

func (f *fakeCompetencyCategoryRepositoryStub) Delete(
	_ context.Context,
	_ int64,
) error {
	return nil
}

func newCompetencyServiceFixture() (CompetencyService, *fakeCompetencyRepository) {
	competencyRepo := newFakeCompetencyRepository()

	svc := NewCompetencyService(
		competencyRepo,
		newFakeCompetencyCategoryRepositoryStub(),
		&fakeRoleRepository{
			roles: map[int64]string{
				1: "student",
				2: "admin",
			},
		},
	)

	return svc, competencyRepo
}

func TestCompetencyServiceCreate(t *testing.T) {
	svc, _ := newCompetencyServiceFixture()
	ctx := context.Background()

	level := model.ProficiencyIntermediate

	created, err := svc.Create(ctx, 1, model.CreateCompetencyRequest{
		Name:             "  Go Programming  ",
		CategoryID:       1,
		ProficiencyLevel: &level,
	})
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if created.Name != "Go Programming" {
		t.Fatalf("Create: expected trimmed name %q, got %q", "Go Programming", created.Name)
	}

	if created.UserID != 1 {
		t.Fatalf("Create: expected owner 1, got %d", created.UserID)
	}

	if created.ProficiencyLevel == nil || *created.ProficiencyLevel != "intermediate" {
		t.Fatalf("Create: unexpected proficiency %v", created.ProficiencyLevel)
	}
}

func TestCompetencyServiceCreateNameRequired(t *testing.T) {
	svc, _ := newCompetencyServiceFixture()
	ctx := context.Background()

	_, err := svc.Create(ctx, 1, model.CreateCompetencyRequest{
		Name:       "  ",
		CategoryID: 1,
	})
	if !errors.Is(err, ErrCompetencyNameRequired) {
		t.Fatalf("expected ErrCompetencyNameRequired, got %v", err)
	}
}

func TestCompetencyServiceCreateCategoryNotFound(t *testing.T) {
	svc, _ := newCompetencyServiceFixture()
	ctx := context.Background()

	_, err := svc.Create(ctx, 1, model.CreateCompetencyRequest{
		Name:       "X",
		CategoryID: 99,
	})
	if !errors.Is(err, ErrCompetencyCategoryMissing) {
		t.Fatalf("expected ErrCompetencyCategoryMissing, got %v", err)
	}
}

func TestCompetencyServiceCreateInvalidProficiency(t *testing.T) {
	svc, _ := newCompetencyServiceFixture()
	ctx := context.Background()

	bad := "master"

	_, err := svc.Create(ctx, 1, model.CreateCompetencyRequest{
		Name:             "X",
		CategoryID:       1,
		ProficiencyLevel: &bad,
	})
	if !errors.Is(err, ErrCompetencyInvalidProficiency) {
		t.Fatalf("expected ErrCompetencyInvalidProficiency, got %v", err)
	}
}

func TestCompetencyServiceOwnership(t *testing.T) {
	svc, _ := newCompetencyServiceFixture()
	ctx := context.Background()

	created, err := svc.Create(ctx, 1, model.CreateCompetencyRequest{
		Name:       "Go",
		CategoryID: 1,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// foreign student -> not found
	_, err = svc.FindByID(ctx, 3, created.ID)
	if !errors.Is(err, ErrCompetencyNotFound) {
		t.Fatalf("expected ErrCompetencyNotFound for foreign access, got %v", err)
	}

	// admin can
	if _, err := svc.FindByID(ctx, 2, created.ID); err != nil {
		t.Fatalf("admin FindByID: unexpected error: %v", err)
	}

	// owner can
	if _, err := svc.FindByID(ctx, 1, created.ID); err != nil {
		t.Fatalf("owner FindByID: unexpected error: %v", err)
	}

	// foreign student cannot update
	_, err = svc.Update(ctx, 3, created.ID, model.UpdateCompetencyRequest{
		Name:       "Stolen",
		CategoryID: 1,
	})
	if !errors.Is(err, ErrCompetencyNotFound) {
		t.Fatalf("expected ErrCompetencyNotFound on foreign update, got %v", err)
	}

	// foreign student cannot delete
	if err := svc.Delete(ctx, 3, created.ID); !errors.Is(err, ErrCompetencyNotFound) {
		t.Fatalf("expected ErrCompetencyNotFound on foreign delete, got %v", err)
	}
}

func TestCompetencyServiceFindAllScoping(t *testing.T) {
	svc, repo := newCompetencyServiceFixture()
	ctx := context.Background()

	var capturedUserID *int64
	repo.findAllFn = func(userID *int64) ([]model.Competency, error) {
		capturedUserID = userID
		return []model.Competency{}, nil
	}

	// student scoped to self
	if _, err := svc.FindAll(ctx, 1); err != nil {
		t.Fatalf("FindAll student: %v", err)
	}

	if capturedUserID == nil || *capturedUserID != 1 {
		t.Fatalf("FindAll: student should be scoped, got %v", capturedUserID)
	}

	// admin unscoped
	if _, err := svc.FindAll(ctx, 2); err != nil {
		t.Fatalf("FindAll admin: %v", err)
	}

	if capturedUserID != nil {
		t.Fatalf("FindAll: admin should be unscoped, got %v", *capturedUserID)
	}
}

func TestCompetencyServiceUpdateAndDelete(t *testing.T) {
	svc, _ := newCompetencyServiceFixture()
	ctx := context.Background()

	created, err := svc.Create(ctx, 1, model.CreateCompetencyRequest{
		Name:       "Go",
		CategoryID: 1,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated, err := svc.Update(ctx, 1, created.ID, model.UpdateCompetencyRequest{
		Name:       "Go Advanced",
		CategoryID: 2,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Name != "Go Advanced" || updated.CategoryID != 2 {
		t.Fatalf("Update: unexpected result %+v", updated)
	}

	if err := svc.Delete(ctx, 1, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = svc.FindByID(ctx, 1, created.ID)
	if !errors.Is(err, ErrCompetencyNotFound) {
		t.Fatalf("expected ErrCompetencyNotFound after delete, got %v", err)
	}
}

func TestCompetencyServiceBlockedByPendingValidation(t *testing.T) {
	svc, repo := newCompetencyServiceFixture()
	ctx := context.Background()

	created, err := svc.Create(ctx, 1, model.CreateCompetencyRequest{
		Name:       "Go",
		CategoryID: 1,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	repo.pendingIDs[created.ID] = true

	_, err = svc.Update(ctx, 1, created.ID, model.UpdateCompetencyRequest{
		Name:       "New",
		CategoryID: 1,
	})
	if !errors.Is(err, ErrCompetencyHasPendingValidation) {
		t.Fatalf("Update: expected ErrCompetencyHasPendingValidation, got %v", err)
	}

	err = svc.Delete(ctx, 1, created.ID)
	if !errors.Is(err, ErrCompetencyHasPendingValidation) {
		t.Fatalf("Delete: expected ErrCompetencyHasPendingValidation, got %v", err)
	}
}
