package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

type fakePortfolioRepository struct {
	portfolios map[int64]*model.Portfolio
	nextID     int64
	pendingIDs map[int64]bool
	findAllFn  func(userID, categoryID *int64, page, limit int) ([]model.Portfolio, int64, error)
}

func newFakePortfolioRepository() *fakePortfolioRepository {
	return &fakePortfolioRepository{
		portfolios: map[int64]*model.Portfolio{},
		nextID:     1,
		pendingIDs: map[int64]bool{},
	}
}

func (f *fakePortfolioRepository) Create(
	_ context.Context,
	portfolio *model.Portfolio,
) (*model.Portfolio, error) {
	portfolio.ID = f.nextID
	f.nextID++

	now := time.Now()
	portfolio.CreatedAt = now
	portfolio.UpdatedAt = now

	copied := *portfolio
	f.portfolios[copied.ID] = &copied

	return &copied, nil
}

func (f *fakePortfolioRepository) FindAll(
	_ context.Context,
	userID, categoryID *int64,
	page, limit int,
) ([]model.Portfolio, int64, error) {
	if f.findAllFn != nil {
		return f.findAllFn(userID, categoryID, page, limit)
	}

	result := make([]model.Portfolio, 0)
	for _, portfolio := range f.portfolios {
		if userID != nil && portfolio.UserID != *userID {
			continue
		}

		if categoryID != nil && portfolio.CategoryID != *categoryID {
			continue
		}

		result = append(result, *portfolio)
	}

	return result, int64(len(result)), nil
}

func (f *fakePortfolioRepository) FindByID(
	_ context.Context,
	id int64,
) (*model.Portfolio, error) {
	portfolio, ok := f.portfolios[id]
	if !ok {
		return nil, repository.ErrPortfolioNotFound
	}

	copied := *portfolio
	return &copied, nil
}

func (f *fakePortfolioRepository) Update(
	_ context.Context,
	portfolio *model.Portfolio,
) (*model.Portfolio, error) {
	if _, ok := f.portfolios[portfolio.ID]; !ok {
		return nil, repository.ErrPortfolioNotFound
	}

	portfolio.UpdatedAt = time.Now()

	copied := *portfolio
	f.portfolios[copied.ID] = &copied

	return &copied, nil
}

func (f *fakePortfolioRepository) Delete(
	_ context.Context,
	id int64,
) error {
	if _, ok := f.portfolios[id]; !ok {
		return repository.ErrPortfolioNotFound
	}

	delete(f.portfolios, id)
	return nil
}

func (f *fakePortfolioRepository) HasPendingValidation(
	_ context.Context,
	portfolioID int64,
) (bool, error) {
	return f.pendingIDs[portfolioID], nil
}

type fakeCategoryRepositoryForPortfolio struct {
	ids map[int64]bool
}

func newFakeCategoryRepositoryForPortfolio() *fakeCategoryRepositoryForPortfolio {
	return &fakeCategoryRepositoryForPortfolio{ids: map[int64]bool{1: true, 2: true}}
}

func (f *fakeCategoryRepositoryForPortfolio) Create(
	_ context.Context,
	_ *model.Category,
) (*model.Category, error) {
	return nil, nil
}

func (f *fakeCategoryRepositoryForPortfolio) FindAll(
	_ context.Context,
) ([]model.Category, error) {
	return nil, nil
}

func (f *fakeCategoryRepositoryForPortfolio) FindByID(
	_ context.Context,
	id int64,
) (*model.Category, error) {
	if !f.ids[id] {
		return nil, repository.ErrCategoryNotFound
	}

	return &model.Category{ID: id, Name: "Academic"}, nil
}

func (f *fakeCategoryRepositoryForPortfolio) Update(
	_ context.Context,
	_ *model.Category,
) (*model.Category, error) {
	return nil, nil
}

func (f *fakeCategoryRepositoryForPortfolio) Delete(
	_ context.Context,
	_ int64,
) error {
	return nil
}

type fakeRoleRepository struct {
	roles map[int64]string
}

func (f *fakeRoleRepository) FindRoleNameByUserID(
	_ context.Context,
	userID int64,
) (string, error) {
	role, ok := f.roles[userID]
	if !ok {
		return "", nil
	}

	return role, nil
}

func newPortfolioServiceFixture() (PortfolioService, *fakePortfolioRepository) {
	portfolioRepo := newFakePortfolioRepository()

	svc := NewPortfolioService(
		portfolioRepo,
		newFakeCategoryRepositoryForPortfolio(),
		&fakeRoleRepository{
			roles: map[int64]string{
				1: "student",
				2: "admin",
			},
		},
	)

	return svc, portfolioRepo
}

func TestPortfolioServiceCreate(t *testing.T) {
	svc, _ := newPortfolioServiceFixture()
	ctx := context.Background()

	start := "2025-01-01"
	end := "2025-06-01"

	created, err := svc.Create(ctx, 1, model.CreatePortfolioRequest{
		Title:      "  Web App  ",
		CategoryID: 1,
		StartDate:  &start,
		EndDate:    &end,
	})
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if created.Title != "Web App" {
		t.Fatalf("Create: expected trimmed title %q, got %q", "Web App", created.Title)
	}

	if created.UserID != 1 {
		t.Fatalf("Create: expected owner 1, got %d", created.UserID)
	}

	if created.StartDate == nil || created.StartDate.Format(model.DateLayout) != "2025-01-01" {
		t.Fatalf("Create: unexpected start date %v", created.StartDate)
	}
}

func TestPortfolioServiceCreateTitleRequired(t *testing.T) {
	svc, _ := newPortfolioServiceFixture()
	ctx := context.Background()

	_, err := svc.Create(ctx, 1, model.CreatePortfolioRequest{
		Title:      "   ",
		CategoryID: 1,
	})
	if !errors.Is(err, ErrPortfolioTitleRequired) {
		t.Fatalf("expected ErrPortfolioTitleRequired, got %v", err)
	}
}

func TestPortfolioServiceCreateCategoryNotFound(t *testing.T) {
	svc, _ := newPortfolioServiceFixture()
	ctx := context.Background()

	_, err := svc.Create(ctx, 1, model.CreatePortfolioRequest{
		Title:      "X",
		CategoryID: 99,
	})
	if !errors.Is(err, ErrPortfolioCategoryNotFound) {
		t.Fatalf("expected ErrPortfolioCategoryNotFound, got %v", err)
	}
}

func TestPortfolioServiceCreateInvalidDateRange(t *testing.T) {
	svc, _ := newPortfolioServiceFixture()
	ctx := context.Background()

	start := "2025-06-01"
	end := "2025-01-01"

	_, err := svc.Create(ctx, 1, model.CreatePortfolioRequest{
		Title:      "X",
		CategoryID: 1,
		StartDate:  &start,
		EndDate:    &end,
	})
	if !errors.Is(err, ErrPortfolioInvalidDateRange) {
		t.Fatalf("expected ErrPortfolioInvalidDateRange, got %v", err)
	}
}

func TestPortfolioServiceCreateInvalidDateFormat(t *testing.T) {
	svc, _ := newPortfolioServiceFixture()
	ctx := context.Background()

	bad := "not-a-date"

	_, err := svc.Create(ctx, 1, model.CreatePortfolioRequest{
		Title:      "X",
		CategoryID: 1,
		StartDate:  &bad,
	})
	if !errors.Is(err, ErrPortfolioInvalidInput) {
		t.Fatalf("expected ErrPortfolioInvalidInput, got %v", err)
	}
}

func TestPortfolioServiceOwnership(t *testing.T) {
	svc, _ := newPortfolioServiceFixture()
	ctx := context.Background()

	created, err := svc.Create(ctx, 1, model.CreatePortfolioRequest{
		Title:      "Mine",
		CategoryID: 1,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// student 3 cannot see student 1's portfolio
	_, err = svc.FindByID(ctx, 3, created.ID)
	if !errors.Is(err, ErrPortfolioNotFound) {
		t.Fatalf("expected ErrPortfolioNotFound for foreign portfolio, got %v", err)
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
	_, err = svc.Update(ctx, 3, created.ID, model.UpdatePortfolioRequest{
		Title:      "Stolen",
		CategoryID: 1,
	})
	if !errors.Is(err, ErrPortfolioNotFound) {
		t.Fatalf("expected ErrPortfolioNotFound on foreign update, got %v", err)
	}

	// foreign student cannot delete
	if err := svc.Delete(ctx, 3, created.ID); !errors.Is(err, ErrPortfolioNotFound) {
		t.Fatalf("expected ErrPortfolioNotFound on foreign delete, got %v", err)
	}
}

func TestPortfolioServiceFindAllStudentScoped(t *testing.T) {
	svc, repo := newPortfolioServiceFixture()
	ctx := context.Background()

	// Verify the service passes the owner filter for non-admin.
	var capturedUserID *int64
	repo.findAllFn = func(userID, categoryID *int64, page, limit int) ([]model.Portfolio, int64, error) {
		capturedUserID = userID
		return []model.Portfolio{}, 0, nil
	}

	result, err := svc.FindAll(ctx, 1, model.PortfolioListRequest{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}

	if capturedUserID == nil || *capturedUserID != 1 {
		t.Fatalf("FindAll: student should be scoped to own data, got filter %v", capturedUserID)
	}

	if result.Meta.Page != 1 || result.Meta.Limit != 10 {
		t.Fatalf("FindAll: unexpected meta %+v", result.Meta)
	}
}

func TestPortfolioServiceFindAllAdminUnscoped(t *testing.T) {
	svc, repo := newPortfolioServiceFixture()
	ctx := context.Background()

	var capturedUserID *int64
	repo.findAllFn = func(userID, categoryID *int64, page, limit int) ([]model.Portfolio, int64, error) {
		capturedUserID = userID
		return []model.Portfolio{}, 5, nil
	}

	result, err := svc.FindAll(ctx, 2, model.PortfolioListRequest{Page: 2, Limit: 2})
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}

	if capturedUserID != nil {
		t.Fatalf("FindAll: admin should be unscoped, got filter %v", *capturedUserID)
	}

	if result.Meta.Total != 5 || result.Meta.TotalPages != 3 {
		t.Fatalf("FindAll: unexpected meta %+v", result.Meta)
	}
}

func TestPortfolioServiceDeleteWithPendingValidation(t *testing.T) {
	svc, repo := newPortfolioServiceFixture()
	ctx := context.Background()

	created, err := svc.Create(ctx, 1, model.CreatePortfolioRequest{
		Title:      "Mine",
		CategoryID: 1,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	repo.pendingIDs[created.ID] = true

	err = svc.Delete(ctx, 1, created.ID)
	if !errors.Is(err, ErrPortfolioHasPendingValidation) {
		t.Fatalf("expected ErrPortfolioHasPendingValidation, got %v", err)
	}
}

func TestPortfolioServiceUpdate(t *testing.T) {
	svc, _ := newPortfolioServiceFixture()
	ctx := context.Background()

	created, err := svc.Create(ctx, 1, model.CreatePortfolioRequest{
		Title:      "Old",
		CategoryID: 1,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated, err := svc.Update(ctx, 1, created.ID, model.UpdatePortfolioRequest{
		Title:      "New",
		CategoryID: 2,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Title != "New" || updated.CategoryID != 2 {
		t.Fatalf("Update: unexpected result %+v", updated)
	}

	found, err := svc.FindByID(ctx, 1, created.ID)
	if err != nil {
		t.Fatalf("FindByID after update: %v", err)
	}

	if found.Title != "New" {
		t.Fatalf("FindByID after update: expected %q, got %q", "New", found.Title)
	}
}
