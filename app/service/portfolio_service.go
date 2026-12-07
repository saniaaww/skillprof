package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

var (
	ErrPortfolioInvalidInput         = errors.New("invalid input")
	ErrPortfolioTitleRequired        = errors.New("portfolio title is required")
	ErrPortfolioCategoryNotFound     = errors.New("portfolio category not found")
	ErrPortfolioInvalidDateRange     = errors.New("end date must not be earlier than start date")
	ErrPortfolioNotFound             = errors.New("portfolio not found")
	ErrPortfolioHasPendingValidation = errors.New("portfolio has a pending validation and cannot be deleted")
)

type PortfolioService interface {
	Create(ctx context.Context, userID int64, req model.CreatePortfolioRequest) (*model.Portfolio, error)
	FindAll(ctx context.Context, userID int64, req model.PortfolioListRequest) (*model.PortfolioListResponse, error)
	FindByID(ctx context.Context, userID int64, id int64) (*model.Portfolio, error)
	Update(ctx context.Context, userID int64, id int64, req model.UpdatePortfolioRequest) (*model.Portfolio, error)
	Delete(ctx context.Context, userID int64, id int64) error
}

type portfolioService struct {
	portfolioRepo repository.PortfolioRepository
	categoryRepo  repository.CategoryRepository
	roleRepo      repository.RoleRepository
}

func NewPortfolioService(
	portfolioRepo repository.PortfolioRepository,
	categoryRepo repository.CategoryRepository,
	roleRepo repository.RoleRepository,
) PortfolioService {
	return &portfolioService{
		portfolioRepo: portfolioRepo,
		categoryRepo:  categoryRepo,
		roleRepo:      roleRepo,
	}
}

// Create adds a new portfolio owned by the authenticated user.
func (s *portfolioService) Create(
	ctx context.Context,
	userID int64,
	req model.CreatePortfolioRequest,
) (*model.Portfolio, error) {
	title, categoryID, startDate, endDate, err := s.validatePortfolioFields(
		ctx, req.Title, req.CategoryID, req.StartDate, req.EndDate,
	)
	if err != nil {
		return nil, err
	}

	portfolio := &model.Portfolio{
		UserID:      userID,
		CategoryID:  categoryID,
		Title:       title,
		Description: normalizedDescription(req.Description),
		StartDate:   startDate,
		EndDate:     endDate,
	}

	return s.portfolioRepo.Create(ctx, portfolio)
}

// FindAll lists portfolios. Students see only their own; admins see all.
func (s *portfolioService) FindAll(
	ctx context.Context,
	userID int64,
	req model.PortfolioListRequest,
) (*model.PortfolioListResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}

	limit := req.Limit
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	isAdmin, err := isUserAdmin(ctx, s.roleRepo, userID)
	if err != nil {
		return nil, err
	}

	var ownerFilter *int64
	if !isAdmin {
		ownerFilter = &userID
	}

	portfolios, total, err := s.portfolioRepo.FindAll(
		ctx, ownerFilter, req.CategoryID, page, limit,
	)
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if total == 0 {
		totalPages = 0
	}

	return &model.PortfolioListResponse{
		Data: portfolios,
		Meta: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// FindByID returns a portfolio if the caller owns it or is admin.
// Returns ErrPortfolioNotFound for other people's portfolios (no data leak).
func (s *portfolioService) FindByID(
	ctx context.Context,
	userID int64,
	id int64,
) (*model.Portfolio, error) {
	if id <= 0 {
		return nil, ErrPortfolioInvalidInput
	}

	portfolio, err := s.portfolioRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrPortfolioNotFound) {
			return nil, ErrPortfolioNotFound
		}

		return nil, err
	}

	if portfolio.UserID != userID {
		isAdmin, err := isUserAdmin(ctx, s.roleRepo, userID)
		if err != nil {
			return nil, err
		}

		if !isAdmin {
			return nil, ErrPortfolioNotFound
		}
	}

	return portfolio, nil
}

// Update modifies a portfolio the caller owns (or admin).
func (s *portfolioService) Update(
	ctx context.Context,
	userID int64,
	id int64,
	req model.UpdatePortfolioRequest,
) (*model.Portfolio, error) {
	if id <= 0 {
		return nil, ErrPortfolioInvalidInput
	}

	existing, err := s.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	title, categoryID, startDate, endDate, err := s.validatePortfolioFields(
		ctx, req.Title, req.CategoryID, req.StartDate, req.EndDate,
	)
	if err != nil {
		return nil, err
	}

	portfolio := &model.Portfolio{
		ID:          existing.ID,
		UserID:      existing.UserID,
		CategoryID:  categoryID,
		Title:       title,
		Description: normalizedDescription(req.Description),
		StartDate:   startDate,
		EndDate:     endDate,
	}

	return s.portfolioRepo.Update(ctx, portfolio)
}

// Delete removes a portfolio the caller owns (or admin), unless it has a
// pending validation.
func (s *portfolioService) Delete(
	ctx context.Context,
	userID int64,
	id int64,
) error {
	if id <= 0 {
		return ErrPortfolioInvalidInput
	}

	portfolio, err := s.FindByID(ctx, userID, id)
	if err != nil {
		return err
	}

	hasPending, err := s.portfolioRepo.HasPendingValidation(ctx, portfolio.ID)
	if err != nil {
		return err
	}

	if hasPending {
		return ErrPortfolioHasPendingValidation
	}

	return s.portfolioRepo.Delete(ctx, portfolio.ID)
}

// validatePortfolioFields trims the title, checks the category exists, and
// parses the optional date range.
func (s *portfolioService) validatePortfolioFields(
	ctx context.Context,
	rawTitle string,
	categoryID int64,
	rawStartDate, rawEndDate *string,
) (string, int64, *time.Time, *time.Time, error) {
	title := strings.TrimSpace(rawTitle)
	if title == "" {
		return "", 0, nil, nil, ErrPortfolioTitleRequired
	}

	if categoryID <= 0 {
		return "", 0, nil, nil, ErrPortfolioCategoryNotFound
	}

	if _, err := s.categoryRepo.FindByID(ctx, categoryID); err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return "", 0, nil, nil, ErrPortfolioCategoryNotFound
		}

		return "", 0, nil, nil, err
	}

	startDate, err := parseOptionalDate(rawStartDate)
	if err != nil {
		return "", 0, nil, nil, ErrPortfolioInvalidInput
	}

	endDate, err := parseOptionalDate(rawEndDate)
	if err != nil {
		return "", 0, nil, nil, ErrPortfolioInvalidInput
	}

	if startDate != nil && endDate != nil && endDate.Before(*startDate) {
		return "", 0, nil, nil, ErrPortfolioInvalidDateRange
	}

	return title, categoryID, startDate, endDate, nil
}

// parseOptionalDate parses a YYYY-MM-DD string into *time.Time.
// Blank or nil input returns nil.
func parseOptionalDate(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}

	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(model.DateLayout, value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}
