package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/repository"
)

type fakeEvidenceRepository struct {
	evidences map[int64]*model.PortfolioEvidence
	nextID    int64
}

func newFakeEvidenceRepository() *fakeEvidenceRepository {
	return &fakeEvidenceRepository{
		evidences: map[int64]*model.PortfolioEvidence{},
		nextID:    1,
	}
}

func (f *fakeEvidenceRepository) Create(
	_ context.Context,
	evidence *model.PortfolioEvidence,
) (*model.PortfolioEvidence, error) {
	evidence.ID = f.nextID
	f.nextID++

	now := time.Now()
	evidence.CreatedAt = now
	evidence.UpdatedAt = now

	copied := *evidence
	f.evidences[copied.ID] = &copied

	return &copied, nil
}

func (f *fakeEvidenceRepository) FindByPortfolioID(
	_ context.Context,
	portfolioID int64,
) ([]model.PortfolioEvidence, error) {
	result := make([]model.PortfolioEvidence, 0)

	for _, evidence := range f.evidences {
		if evidence.PortfolioID == portfolioID {
			result = append(result, *evidence)
		}
	}

	return result, nil
}

func (f *fakeEvidenceRepository) FindByID(
	_ context.Context,
	id int64,
) (*model.PortfolioEvidence, error) {
	evidence, ok := f.evidences[id]
	if !ok {
		return nil, repository.ErrEvidenceNotFound
	}

	copied := *evidence
	return &copied, nil
}

func (f *fakeEvidenceRepository) Update(
	_ context.Context,
	evidence *model.PortfolioEvidence,
) (*model.PortfolioEvidence, error) {
	if _, ok := f.evidences[evidence.ID]; !ok {
		return nil, repository.ErrEvidenceNotFound
	}

	evidence.UpdatedAt = time.Now()

	copied := *evidence
	f.evidences[copied.ID] = &copied

	return &copied, nil
}

func (f *fakeEvidenceRepository) Delete(
	_ context.Context,
	id int64,
) error {
	if _, ok := f.evidences[id]; !ok {
		return repository.ErrEvidenceNotFound
	}

	delete(f.evidences, id)
	return nil
}

func newEvidenceServiceFixture() (EvidenceService, *fakePortfolioRepository, *fakeEvidenceRepository) {
	portfolioRepo := newFakePortfolioRepository()
	evidenceRepo := newFakeEvidenceRepository()

	svc := NewEvidenceService(
		evidenceRepo,
		portfolioRepo,
		&fakeRoleRepository{
			roles: map[int64]string{
				1: "student",
				2: "admin",
			},
		},
	)

	return svc, portfolioRepo, evidenceRepo
}

func seedPortfolioForEvidence(t *testing.T, portfolioRepo *fakePortfolioRepository) *model.Portfolio {
	t.Helper()

	now := time.Now()
	portfolio := &model.Portfolio{
		ID:         portfolioRepo.nextID,
		UserID:     1,
		CategoryID: 1,
		Title:      "Web App",
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	portfolioRepo.nextID++
	portfolioRepo.portfolios[portfolio.ID] = portfolio

	return portfolio
}

func TestEvidenceServiceCreate(t *testing.T) {
	svc, portfolioRepo, _ := newEvidenceServiceFixture()
	ctx := context.Background()

	portfolio := seedPortfolioForEvidence(t, portfolioRepo)

	fileURL := "https://example.com/cert.pdf"
	evidenceType := model.EvidenceTypeCertificate

	created, err := svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title:        "  Sertifikat  ",
		FileURL:      &fileURL,
		EvidenceType: &evidenceType,
	})
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if created.Title != "Sertifikat" {
		t.Fatalf("Create: expected trimmed title %q, got %q", "Sertifikat", created.Title)
	}

	if created.PortfolioID != portfolio.ID {
		t.Fatalf("Create: expected portfolio %d, got %d", portfolio.ID, created.PortfolioID)
	}

	if created.EvidenceType == nil || *created.EvidenceType != "certificate" {
		t.Fatalf("Create: unexpected evidence type %v", created.EvidenceType)
	}
}

func TestEvidenceServiceCreateOwnership(t *testing.T) {
	svc, portfolioRepo, _ := newEvidenceServiceFixture()
	ctx := context.Background()

	portfolio := seedPortfolioForEvidence(t, portfolioRepo)

	// student 3 does not own portfolio 1
	_, err := svc.Create(ctx, 3, portfolio.ID, model.CreateEvidenceRequest{
		Title: "X",
	})
	if !errors.Is(err, ErrEvidencePortfolioNotFound) {
		t.Fatalf("expected ErrEvidencePortfolioNotFound, got %v", err)
	}

	// admin can
	if _, err := svc.Create(ctx, 2, portfolio.ID, model.CreateEvidenceRequest{
		Title: "X",
	}); err != nil {
		t.Fatalf("admin Create: unexpected error: %v", err)
	}
}

func TestEvidenceServiceCreateTitleRequired(t *testing.T) {
	svc, portfolioRepo, _ := newEvidenceServiceFixture()
	ctx := context.Background()

	portfolio := seedPortfolioForEvidence(t, portfolioRepo)

	_, err := svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title: "   ",
	})
	if !errors.Is(err, ErrEvidenceTitleRequired) {
		t.Fatalf("expected ErrEvidenceTitleRequired, got %v", err)
	}
}

func TestEvidenceServiceInvalidType(t *testing.T) {
	svc, portfolioRepo, _ := newEvidenceServiceFixture()
	ctx := context.Background()

	portfolio := seedPortfolioForEvidence(t, portfolioRepo)

	badType := "invoice"

	_, err := svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title:        "X",
		EvidenceType: &badType,
	})
	if !errors.Is(err, ErrEvidenceInvalidType) {
		t.Fatalf("expected ErrEvidenceInvalidType, got %v", err)
	}
}

func TestEvidenceServiceInvalidURL(t *testing.T) {
	svc, portfolioRepo, _ := newEvidenceServiceFixture()
	ctx := context.Background()

	portfolio := seedPortfolioForEvidence(t, portfolioRepo)

	badURL := "not-a-url"

	_, err := svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title:   "X",
		FileURL: &badURL,
	})
	if !errors.Is(err, ErrEvidenceInvalidFileURL) {
		t.Fatalf("expected ErrEvidenceInvalidFileURL, got %v", err)
	}

	ftpURL := "ftp://example.com/x.pdf"

	_, err = svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title:   "X",
		FileURL: &ftpURL,
	})
	if !errors.Is(err, ErrEvidenceInvalidFileURL) {
		t.Fatalf("expected ErrEvidenceInvalidFileURL for non-http scheme, got %v", err)
	}
}

func TestEvidenceServiceFindByIDOwnership(t *testing.T) {
	svc, portfolioRepo, evidenceRepo := newEvidenceServiceFixture()
	ctx := context.Background()

	portfolio := seedPortfolioForEvidence(t, portfolioRepo)

	created, err := svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title: "Sertifikat",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	_ = evidenceRepo

	// owner can
	if _, err := svc.FindByID(ctx, 1, created.ID); err != nil {
		t.Fatalf("owner FindByID: unexpected error: %v", err)
	}

	// admin can
	if _, err := svc.FindByID(ctx, 2, created.ID); err != nil {
		t.Fatalf("admin FindByID: unexpected error: %v", err)
	}

	// foreign student gets 404
	_, err = svc.FindByID(ctx, 3, created.ID)
	if !errors.Is(err, ErrEvidenceNotFound) {
		t.Fatalf("expected ErrEvidenceNotFound for foreign access, got %v", err)
	}
}

func TestEvidenceServiceUpdateAndDelete(t *testing.T) {
	svc, portfolioRepo, _ := newEvidenceServiceFixture()
	ctx := context.Background()

	portfolio := seedPortfolioForEvidence(t, portfolioRepo)

	created, err := svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title: "Old",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated, err := svc.Update(ctx, 1, created.ID, model.UpdateEvidenceRequest{
		Title: "New",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Title != "New" {
		t.Fatalf("Update: expected %q, got %q", "New", updated.Title)
	}

	if err := svc.Delete(ctx, 1, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = svc.FindByID(ctx, 1, created.ID)
	if !errors.Is(err, ErrEvidenceNotFound) {
		t.Fatalf("expected ErrEvidenceNotFound after delete, got %v", err)
	}
}

func TestEvidenceServiceBlockedByPendingValidation(t *testing.T) {
	svc, portfolioRepo, _ := newEvidenceServiceFixture()
	ctx := context.Background()

	portfolio := seedPortfolioForEvidence(t, portfolioRepo)

	created, err := svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title: "Sertifikat",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	portfolioRepo.pendingIDs[portfolio.ID] = true

	_, err = svc.Update(ctx, 1, created.ID, model.UpdateEvidenceRequest{Title: "New"})
	if !errors.Is(err, ErrEvidenceHasPendingValidation) {
		t.Fatalf("Update: expected ErrEvidenceHasPendingValidation, got %v", err)
	}

	err = svc.Delete(ctx, 1, created.ID)
	if !errors.Is(err, ErrEvidenceHasPendingValidation) {
		t.Fatalf("Delete: expected ErrEvidenceHasPendingValidation, got %v", err)
	}
}

func TestEvidenceServiceFindByPortfolioID(t *testing.T) {
	svc, portfolioRepo, _ := newEvidenceServiceFixture()
	ctx := context.Background()

	portfolio := seedPortfolioForEvidence(t, portfolioRepo)

	if _, err := svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title: "A",
	}); err != nil {
		t.Fatalf("Create A: %v", err)
	}

	if _, err := svc.Create(ctx, 1, portfolio.ID, model.CreateEvidenceRequest{
		Title: "B",
	}); err != nil {
		t.Fatalf("Create B: %v", err)
	}

	list, err := svc.FindByPortfolioID(ctx, 1, portfolio.ID)
	if err != nil {
		t.Fatalf("FindByPortfolioID: %v", err)
	}

	if len(list) != 2 {
		t.Fatalf("FindByPortfolioID: expected 2 evidences, got %d", len(list))
	}

	_, err = svc.FindByPortfolioID(ctx, 3, portfolio.ID)
	if !errors.Is(err, ErrEvidencePortfolioNotFound) {
		t.Fatalf("expected ErrEvidencePortfolioNotFound for foreign access, got %v", err)
	}
}
