package service

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

var (
	ErrEvidenceInvalidInput         = errors.New("invalid input")
	ErrEvidenceTitleRequired        = errors.New("evidence title is required")
	ErrEvidenceInvalidType          = errors.New("evidence type must be one of: certificate, document, photo, link")
	ErrEvidenceInvalidFileURL       = errors.New("file_url must be a valid http(s) URL")
	ErrEvidenceNotFound             = errors.New("evidence not found")
	ErrEvidencePortfolioNotFound    = errors.New("portfolio not found")
	ErrEvidenceHasPendingValidation = errors.New("evidence cannot be modified while its validation is pending")
)

type EvidenceService interface {
	Create(ctx context.Context, userID, portfolioID int64, req model.CreateEvidenceRequest) (*model.PortfolioEvidence, error)
	FindByPortfolioID(ctx context.Context, userID, portfolioID int64) ([]model.PortfolioEvidence, error)
	FindByID(ctx context.Context, userID, id int64) (*model.PortfolioEvidence, error)
	Update(ctx context.Context, userID, id int64, req model.UpdateEvidenceRequest) (*model.PortfolioEvidence, error)
	Delete(ctx context.Context, userID, id int64) error
}

type evidenceService struct {
	evidenceRepo  repository.EvidenceRepository
	portfolioRepo repository.PortfolioRepository
	roleRepo      repository.RoleRepository
}

func NewEvidenceService(
	evidenceRepo repository.EvidenceRepository,
	portfolioRepo repository.PortfolioRepository,
	roleRepo repository.RoleRepository,
) EvidenceService {
	return &evidenceService{
		evidenceRepo:  evidenceRepo,
		portfolioRepo: portfolioRepo,
		roleRepo:      roleRepo,
	}
}

// Create adds evidence to a portfolio the caller owns (or admin).
func (s *evidenceService) Create(
	ctx context.Context,
	userID, portfolioID int64,
	req model.CreateEvidenceRequest,
) (*model.PortfolioEvidence, error) {
	if _, err := s.checkPortfolioAccess(ctx, userID, portfolioID); err != nil {
		return nil, err
	}

	title, fileURL, evidenceType, err := s.validateEvidenceFields(
		req.Title, req.FileURL, req.EvidenceType,
	)
	if err != nil {
		return nil, err
	}

	evidence := &model.PortfolioEvidence{
		PortfolioID:  portfolioID,
		Title:        title,
		Description:  normalizedDescription(req.Description),
		FileURL:      fileURL,
		EvidenceType: evidenceType,
	}

	return s.evidenceRepo.Create(ctx, evidence)
}

// FindByPortfolioID lists evidence of a portfolio the caller owns (or admin).
func (s *evidenceService) FindByPortfolioID(
	ctx context.Context,
	userID, portfolioID int64,
) ([]model.PortfolioEvidence, error) {
	if _, err := s.checkPortfolioAccess(ctx, userID, portfolioID); err != nil {
		return nil, err
	}

	return s.evidenceRepo.FindByPortfolioID(ctx, portfolioID)
}

// FindByID returns evidence if the caller owns its portfolio (or admin).
func (s *evidenceService) FindByID(
	ctx context.Context,
	userID, id int64,
) (*model.PortfolioEvidence, error) {
	if id <= 0 {
		return nil, ErrEvidenceInvalidInput
	}

	evidence, err := s.evidenceRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrEvidenceNotFound) {
			return nil, ErrEvidenceNotFound
		}

		return nil, err
	}

	if _, err := s.checkPortfolioAccess(ctx, userID, evidence.PortfolioID); err != nil {
		if errors.Is(err, ErrEvidencePortfolioNotFound) {
			return nil, ErrEvidenceNotFound
		}

		return nil, err
	}

	return evidence, nil
}

// Update modifies evidence of a portfolio the caller owns (or admin).
func (s *evidenceService) Update(
	ctx context.Context,
	userID, id int64,
	req model.UpdateEvidenceRequest,
) (*model.PortfolioEvidence, error) {
	if id <= 0 {
		return nil, ErrEvidenceInvalidInput
	}

	evidence, err := s.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if err := s.ensureNoPendingValidation(ctx, evidence.PortfolioID); err != nil {
		return nil, err
	}

	title, fileURL, evidenceType, err := s.validateEvidenceFields(
		req.Title, req.FileURL, req.EvidenceType,
	)
	if err != nil {
		return nil, err
	}

	evidence.Title = title
	evidence.Description = normalizedDescription(req.Description)
	evidence.FileURL = fileURL
	evidence.EvidenceType = evidenceType

	return s.evidenceRepo.Update(ctx, evidence)
}

// Delete removes evidence of a portfolio the caller owns (or admin).
func (s *evidenceService) Delete(
	ctx context.Context,
	userID, id int64,
) error {
	if id <= 0 {
		return ErrEvidenceInvalidInput
	}

	evidence, err := s.FindByID(ctx, userID, id)
	if err != nil {
		return err
	}

	if err := s.ensureNoPendingValidation(ctx, evidence.PortfolioID); err != nil {
		return err
	}

	return s.evidenceRepo.Delete(ctx, evidence.ID)
}

// checkPortfolioAccess verifies the caller owns the portfolio or is admin.
func (s *evidenceService) checkPortfolioAccess(
	ctx context.Context,
	userID, portfolioID int64,
) (*model.Portfolio, error) {
	if portfolioID <= 0 {
		return nil, ErrEvidencePortfolioNotFound
	}

	portfolio, err := s.portfolioRepo.FindByID(ctx, portfolioID)
	if err != nil {
		if errors.Is(err, repository.ErrPortfolioNotFound) {
			return nil, ErrEvidencePortfolioNotFound
		}

		return nil, err
	}

	if portfolio.UserID != userID {
		isAdmin, err := isUserAdmin(ctx, s.roleRepo, userID)
		if err != nil {
			return nil, err
		}

		if !isAdmin {
			return nil, ErrEvidencePortfolioNotFound
		}
	}

	return portfolio, nil
}

// ensureNoPendingValidation blocks evidence changes while the portfolio has a
// pending validation.
func (s *evidenceService) ensureNoPendingValidation(
	ctx context.Context,
	portfolioID int64,
) error {
	hasPending, err := s.portfolioRepo.HasPendingValidation(ctx, portfolioID)
	if err != nil {
		return err
	}

	if hasPending {
		return ErrEvidenceHasPendingValidation
	}

	return nil
}

// validateEvidenceFields validates title, optional URL, and optional type.
func (s *evidenceService) validateEvidenceFields(
	rawTitle string,
	rawFileURL, rawEvidenceType *string,
) (string, *string, *string, error) {
	title := strings.TrimSpace(rawTitle)
	if title == "" {
		return "", nil, nil, ErrEvidenceTitleRequired
	}

	fileURL, err := validateOptionalURL(rawFileURL)
	if err != nil {
		return "", nil, nil, err
	}

	evidenceType, err := validateOptionalEvidenceType(rawEvidenceType)
	if err != nil {
		return "", nil, nil, err
	}

	return title, fileURL, evidenceType, nil
}

// validateOptionalURL checks an optional URL: nil/blank -> nil, otherwise
// must be a valid http(s) URL.
func validateOptionalURL(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}

	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil, nil
	}

	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, ErrEvidenceInvalidFileURL
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, ErrEvidenceInvalidFileURL
	}

	return &value, nil
}

// validateOptionalEvidenceType checks an optional evidence type against the
// allowed enum: nil/blank -> nil, otherwise must be valid.
func validateOptionalEvidenceType(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}

	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil, nil
	}

	if !model.ValidEvidenceTypes[value] {
		return nil, ErrEvidenceInvalidType
	}

	return &value, nil
}
