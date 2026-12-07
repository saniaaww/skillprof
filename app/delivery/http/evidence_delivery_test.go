package httpdelivery

import (
	"context"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/service"
)

type fakeEvidenceService struct {
	createResult *model.PortfolioEvidence
	createErr    error
	listResult   []model.PortfolioEvidence
	listErr      error
	findByIDRes  *model.PortfolioEvidence
	findByIDErr  error
	updateRes    *model.PortfolioEvidence
	updateErr    error
	deleteErr    error
}

func (f *fakeEvidenceService) Create(
	_ context.Context,
	_ int64,
	_ int64,
	_ model.CreateEvidenceRequest,
) (*model.PortfolioEvidence, error) {
	return f.createResult, f.createErr
}

func (f *fakeEvidenceService) FindByPortfolioID(
	_ context.Context,
	_ int64,
	_ int64,
) ([]model.PortfolioEvidence, error) {
	return f.listResult, f.listErr
}

func (f *fakeEvidenceService) FindByID(
	_ context.Context,
	_ int64,
	_ int64,
) (*model.PortfolioEvidence, error) {
	return f.findByIDRes, f.findByIDErr
}

func (f *fakeEvidenceService) Update(
	_ context.Context,
	_ int64,
	_ int64,
	_ model.UpdateEvidenceRequest,
) (*model.PortfolioEvidence, error) {
	return f.updateRes, f.updateErr
}

func (f *fakeEvidenceService) Delete(
	_ context.Context,
	_ int64,
	_ int64,
) error {
	return f.deleteErr
}

func evidenceApp(delivery *EvidenceDelivery) *fiber.App {
	app := fiber.New()

	app.Post("/portfolios/:id/evidences", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.Create(c)
	})
	app.Get("/portfolios/:id/evidences", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.FindByPortfolioID(c)
	})
	app.Get("/evidences/:id", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.FindByID(c)
	})
	app.Put("/evidences/:id", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.Update(c)
	})
	app.Delete("/evidences/:id", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.Delete(c)
	})

	return app
}

func TestEvidenceDeliveryCreate(t *testing.T) {
	delivery := NewEvidenceDelivery(&fakeEvidenceService{
		createResult: &model.PortfolioEvidence{ID: 1, Title: "Sertifikat"},
	})
	app := evidenceApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodPost, "/portfolios/1/evidences",
		`{"title":"Sertifikat","evidence_type":"certificate"}`)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestEvidenceDeliveryCreateValidation(t *testing.T) {
	delivery := NewEvidenceDelivery(&fakeEvidenceService{
		createErr: service.ErrEvidenceInvalidType,
	})
	app := evidenceApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodPost, "/portfolios/1/evidences",
		`{"title":"X","evidence_type":"invoice"}`)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestEvidenceDeliveryCreateForeignPortfolio(t *testing.T) {
	delivery := NewEvidenceDelivery(&fakeEvidenceService{
		createErr: service.ErrEvidencePortfolioNotFound,
	})
	app := evidenceApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodPost, "/portfolios/99/evidences",
		`{"title":"X"}`)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestEvidenceDeliveryFindByPortfolioID(t *testing.T) {
	delivery := NewEvidenceDelivery(&fakeEvidenceService{
		listResult: []model.PortfolioEvidence{{ID: 1, Title: "A"}},
	})
	app := evidenceApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/portfolios/1/evidences", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestEvidenceDeliveryFindByIDNotFound(t *testing.T) {
	delivery := NewEvidenceDelivery(&fakeEvidenceService{
		findByIDErr: service.ErrEvidenceNotFound,
	})
	app := evidenceApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/evidences/1", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestEvidenceDeliveryUpdateConflictPending(t *testing.T) {
	delivery := NewEvidenceDelivery(&fakeEvidenceService{
		updateErr: service.ErrEvidenceHasPendingValidation,
	})
	app := evidenceApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodPut, "/evidences/1",
		`{"title":"New"}`)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestEvidenceDeliveryDelete(t *testing.T) {
	delivery := NewEvidenceDelivery(&fakeEvidenceService{})
	app := evidenceApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodDelete, "/evidences/1", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestEvidenceDeliveryInvalidID(t *testing.T) {
	delivery := NewEvidenceDelivery(&fakeEvidenceService{})
	app := evidenceApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/evidences/abc", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}
