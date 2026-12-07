package service

import (
	"context"
	"errors"
	"strings"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

const (
	RoleValidator = "validator"
	RoleStudent   = "student"
)

var (
	ErrValidationInvalidInput         = errors.New("invalid validation request")
	ErrValidationTargetRequired       = errors.New("exactly one of portfolio_id or competency_id is required")
	ErrValidationTargetNotFound       = errors.New("portfolio or competency not found")
	ErrValidationNotFound             = errors.New("validation not found")
	ErrValidationDuplicatePending     = errors.New("this item already has a pending validation")
	ErrValidationForbidden            = errors.New("you are not allowed to access this validation")
	ErrValidationValidatorRequired    = errors.New("only validators or admins can decide a validation")
	ErrValidationSelfReview           = errors.New("validators cannot review their own submissions")
	ErrValidationDecisionInvalid      = errors.New("decision must be approved, rejected, or revision_required")
	ErrValidationDecisionNoteRequired = errors.New("notes are required for rejected or revision_required decisions")
	ErrValidationTransitionInvalid    = errors.New("invalid validation status transition")
)

type ValidationService interface {
	Create(ctx context.Context, userID int64, req model.CreateValidationRequest) (*model.Validation, error)
	FindAll(ctx context.Context, userID int64, status *string) ([]model.Validation, error)
	FindByID(ctx context.Context, userID, id int64) (*model.ValidationDetail, error)
	Decide(ctx context.Context, userID, id int64, req model.DecideValidationRequest) (*model.Validation, error)
	Resubmit(ctx context.Context, userID, id int64) (*model.Validation, error)
	FindHistory(ctx context.Context, userID, id int64) ([]model.ValidationHistory, error)
}

type validationService struct {
	validationRepo repository.ValidationRepository
	portfolioRepo  repository.PortfolioRepository
	competencyRepo repository.CompetencyRepository
	evidenceRepo   repository.EvidenceRepository
	roleRepo       repository.RoleRepository
}

func NewValidationService(
	validationRepo repository.ValidationRepository,
	portfolioRepo repository.PortfolioRepository,
	competencyRepo repository.CompetencyRepository,
	evidenceRepo repository.EvidenceRepository,
	roleRepo repository.RoleRepository,
) ValidationService {
	return &validationService{
		validationRepo: validationRepo,
		portfolioRepo:  portfolioRepo,
		competencyRepo: competencyRepo,
		evidenceRepo:   evidenceRepo,
		roleRepo:       roleRepo,
	}
}

func (s *validationService) Create(
	ctx context.Context, userID int64, req model.CreateValidationRequest,
) (*model.Validation, error) {
	if userID <= 0 {
		return nil, ErrValidationInvalidInput
	}
	if (req.PortfolioID == nil) == (req.CompetencyID == nil) {
		return nil, ErrValidationTargetRequired
	}

	v := &model.Validation{UserID: userID}
	if req.PortfolioID != nil {
		if *req.PortfolioID <= 0 {
			return nil, ErrValidationTargetNotFound
		}
		p, err := s.portfolioRepo.FindByID(ctx, *req.PortfolioID)
		if err != nil || p.UserID != userID {
			return nil, ErrValidationTargetNotFound
		}
		pending, err := s.validationRepo.HasPendingPortfolio(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		if pending {
			return nil, ErrValidationDuplicatePending
		}
		v.PortfolioID = req.PortfolioID
	} else {
		if *req.CompetencyID <= 0 {
			return nil, ErrValidationTargetNotFound
		}
		c, err := s.competencyRepo.FindByID(ctx, *req.CompetencyID)
		if err != nil || c.UserID != userID {
			return nil, ErrValidationTargetNotFound
		}
		pending, err := s.validationRepo.HasPendingCompetency(ctx, c.ID)
		if err != nil {
			return nil, err
		}
		if pending {
			return nil, ErrValidationDuplicatePending
		}
		v.CompetencyID = req.CompetencyID
	}
	return s.validationRepo.Create(ctx, v, userID)
}

func (s *validationService) FindAll(
	ctx context.Context, userID int64, status *string,
) ([]model.Validation, error) {
	if status != nil {
		value := strings.TrimSpace(*status)
		if !validValidationStatus(value) {
			return nil, ErrValidationInvalidInput
		}
		status = &value
	}
	role, err := s.roleRepo.FindRoleNameByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	var ownerID *int64
	if role != RoleValidator && role != RoleAdmin {
		ownerID = &userID
	}
	return s.validationRepo.FindAll(ctx, ownerID, status)
}

func (s *validationService) FindByID(
	ctx context.Context, userID, id int64,
) (*model.ValidationDetail, error) {
	if id <= 0 {
		return nil, ErrValidationInvalidInput
	}
	v, err := s.validationRepo.FindByID(ctx, id)
	if errors.Is(err, repository.ErrValidationNotFound) {
		return nil, ErrValidationNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := s.ensureCanView(ctx, userID, v); err != nil {
		return nil, err
	}

	detail := &model.ValidationDetail{
		Validation: *v,
		Evidences:  make([]model.PortfolioEvidence, 0),
	}
	if v.PortfolioID != nil {
		p, err := s.portfolioRepo.FindByID(ctx, *v.PortfolioID)
		if err != nil {
			return nil, err
		}
		detail.Portfolio = p
		detail.Evidences, err = s.evidenceRepo.FindByPortfolioID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
	}
	if v.CompetencyID != nil {
		c, err := s.competencyRepo.FindByID(ctx, *v.CompetencyID)
		if err != nil {
			return nil, err
		}
		detail.Competency = c
	}
	return detail, nil
}

func (s *validationService) Decide(
	ctx context.Context, userID, id int64, req model.DecideValidationRequest,
) (*model.Validation, error) {
	if id <= 0 {
		return nil, ErrValidationInvalidInput
	}
	role, err := s.roleRepo.FindRoleNameByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if role != RoleValidator && role != RoleAdmin {
		return nil, ErrValidationValidatorRequired
	}
	status := strings.TrimSpace(req.Status)
	if status != model.ValidationStatusApproved &&
		status != model.ValidationStatusRejected &&
		status != model.ValidationStatusRevisionRequired {
		return nil, ErrValidationDecisionInvalid
	}
	notes := normalizeValidationNotes(req.Notes)
	if (status == model.ValidationStatusRejected ||
		status == model.ValidationStatusRevisionRequired) && notes == nil {
		return nil, ErrValidationDecisionNoteRequired
	}
	current, err := s.validationRepo.FindByID(ctx, id)
	if errors.Is(err, repository.ErrValidationNotFound) {
		return nil, ErrValidationNotFound
	}
	if err != nil {
		return nil, err
	}
	if current.UserID == userID {
		return nil, ErrValidationSelfReview
	}
	if !validValidationTransition(current.Status, status) {
		return nil, ErrValidationTransitionInvalid
	}
	updated, err := s.validationRepo.Decide(ctx, id, userID, status, notes)
	if errors.Is(err, repository.ErrValidationStateConflict) {
		return nil, ErrValidationTransitionInvalid
	}
	return updated, err
}

func (s *validationService) Resubmit(
	ctx context.Context, userID, id int64,
) (*model.Validation, error) {
	if id <= 0 {
		return nil, ErrValidationInvalidInput
	}
	current, err := s.validationRepo.FindByID(ctx, id)
	if errors.Is(err, repository.ErrValidationNotFound) {
		return nil, ErrValidationNotFound
	}
	if err != nil {
		return nil, err
	}
	if current.UserID != userID {
		return nil, ErrValidationForbidden
	}
	if current.Status != model.ValidationStatusRevisionRequired {
		return nil, ErrValidationTransitionInvalid
	}
	updated, err := s.validationRepo.Resubmit(ctx, id, userID)
	if errors.Is(err, repository.ErrValidationStateConflict) {
		return nil, ErrValidationTransitionInvalid
	}
	return updated, err
}

func (s *validationService) FindHistory(
	ctx context.Context, userID, id int64,
) ([]model.ValidationHistory, error) {
	v, err := s.validationRepo.FindByID(ctx, id)
	if errors.Is(err, repository.ErrValidationNotFound) {
		return nil, ErrValidationNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := s.ensureCanView(ctx, userID, v); err != nil {
		return nil, err
	}
	return s.validationRepo.FindHistory(ctx, id)
}

func (s *validationService) ensureCanView(
	ctx context.Context, userID int64, v *model.Validation,
) error {
	if v.UserID == userID {
		return nil
	}
	role, err := s.roleRepo.FindRoleNameByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if role != RoleValidator && role != RoleAdmin {
		return ErrValidationForbidden
	}
	return nil
}

func validValidationStatus(status string) bool {
	return status == model.ValidationStatusPending ||
		status == model.ValidationStatusApproved ||
		status == model.ValidationStatusRejected ||
		status == model.ValidationStatusRevisionRequired
}

func validValidationTransition(from, to string) bool {
	switch from {
	case model.ValidationStatusPending:
		return to == model.ValidationStatusApproved ||
			to == model.ValidationStatusRejected ||
			to == model.ValidationStatusRevisionRequired
	case model.ValidationStatusRevisionRequired:
		return to == model.ValidationStatusPending
	default:
		return false
	}
}

func normalizeValidationNotes(raw *string) *string {
	if raw == nil {
		return nil
	}
	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil
	}
	return &value
}
