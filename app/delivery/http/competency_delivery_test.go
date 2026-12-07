package httpdelivery

import (
	"context"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/service"
)

type fakeCompetencyService struct {
	createResult *model.Competency
	createErr    error
	findAllRes   []model.Competency
	findByIDRes  *model.Competency
	findByIDErr  error
	updateRes    *model.Competency
	updateErr    error
	deleteErr    error
}

func (f *fakeCompetencyService) Create(
	_ context.Context,
	_ int64,
	_ model.CreateCompetencyRequest,
) (*model.Competency, error) {
	return f.createResult, f.createErr
}

func (f *fakeCompetencyService) FindAll(
	_ context.Context,
	_ int64,
) ([]model.Competency, error) {
	return f.findAllRes, nil
}

func (f *fakeCompetencyService) FindByID(
	_ context.Context,
	_ int64,
	_ int64,
) (*model.Competency, error) {
	return f.findByIDRes, f.findByIDErr
}

func (f *fakeCompetencyService) Update(
	_ context.Context,
	_ int64,
	_ int64,
	_ model.UpdateCompetencyRequest,
) (*model.Competency, error) {
	return f.updateRes, f.updateErr
}

func (f *fakeCompetencyService) Delete(
	_ context.Context,
	_ int64,
	_ int64,
) error {
	return f.deleteErr
}

func competencyApp(delivery *CompetencyDelivery) *fiber.App {
	app := fiber.New()

	app.Post("/competencies", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.Create(c)
	})
	app.Get("/competencies", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.FindAll(c)
	})
	app.Get("/competencies/:id", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.FindByID(c)
	})
	app.Put("/competencies/:id", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.Update(c)
	})
	app.Delete("/competencies/:id", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.Delete(c)
	})

	return app
}

func TestCompetencyDeliveryCreate(t *testing.T) {
	delivery := NewCompetencyDelivery(&fakeCompetencyService{
		createResult: &model.Competency{ID: 1, Name: "Go"},
	})
	app := competencyApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodPost, "/competencies",
		`{"name":"Go","category_id":1}`)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestCompetencyDeliveryCreateValidation(t *testing.T) {
	delivery := NewCompetencyDelivery(&fakeCompetencyService{
		createErr: service.ErrCompetencyInvalidProficiency,
	})
	app := competencyApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodPost, "/competencies",
		`{"name":"Go","category_id":1,"proficiency_level":"master"}`)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCompetencyDeliveryFindAll(t *testing.T) {
	delivery := NewCompetencyDelivery(&fakeCompetencyService{
		findAllRes: []model.Competency{{ID: 1, Name: "Go"}},
	})
	app := competencyApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/competencies", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestCompetencyDeliveryFindByIDNotFound(t *testing.T) {
	delivery := NewCompetencyDelivery(&fakeCompetencyService{
		findByIDErr: service.ErrCompetencyNotFound,
	})
	app := competencyApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/competencies/1", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestCompetencyDeliveryInvalidID(t *testing.T) {
	delivery := NewCompetencyDelivery(&fakeCompetencyService{})
	app := competencyApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/competencies/abc", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCompetencyDeliveryDeletePending(t *testing.T) {
	delivery := NewCompetencyDelivery(&fakeCompetencyService{
		deleteErr: service.ErrCompetencyHasPendingValidation,
	})
	app := competencyApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodDelete, "/competencies/1", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}
