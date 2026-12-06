package httpdelivery

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/service"
)

type fakeCategoryService struct {
	createErr error
}

func (f *fakeCategoryService) Create(
	_ context.Context,
	_ model.CreateCategoryRequest,
) (*model.Category, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}

	return &model.Category{ID: 1, Name: "Academic"}, nil
}

func (f *fakeCategoryService) FindAll(
	_ context.Context,
) ([]model.Category, error) {
	return []model.Category{{ID: 1, Name: "Academic"}}, nil
}

func (f *fakeCategoryService) FindByID(
	_ context.Context,
	_ int64,
) (*model.Category, error) {
	return &model.Category{ID: 1, Name: "Academic"}, nil
}

func (f *fakeCategoryService) Update(
	_ context.Context,
	_ int64,
	_ model.UpdateCategoryRequest,
) (*model.Category, error) {
	return &model.Category{ID: 1, Name: "Academic"}, nil
}

func (f *fakeCategoryService) Delete(
	_ context.Context,
	_ int64,
) error {
	return nil
}

func doRequest(t *testing.T, app *fiber.App, method, path, body string) *http.Response {
	t.Helper()

	req, err := http.NewRequest(method, path, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	if body != "" {
		req.Header.Set("Content-Type", "application/json")
		req.Body = io.NopCloser(strings.NewReader(body))
		req.ContentLength = int64(len(body))
	}

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}

	return resp
}

func TestCategoryDeliveryCreate(t *testing.T) {
	app := fiber.New()
	delivery := NewCategoryDelivery(&fakeCategoryService{})

	app.Post("/categories", delivery.Create)

	resp := doRequest(t, app, http.MethodPost, "/categories", `{"name":"Academic"}`)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if payload["success"] != true {
		t.Fatalf("expected success true, got %v", payload["success"])
	}
}

func TestCategoryDeliveryCreateConflict(t *testing.T) {
	app := fiber.New()
	delivery := NewCategoryDelivery(&fakeCategoryService{
		createErr: service.ErrCategoryAlreadyExists,
	})

	app.Post("/categories", delivery.Create)

	resp := doRequest(t, app, http.MethodPost, "/categories", `{"name":"Academic"}`)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestCategoryDeliveryFindByIDInvalidParam(t *testing.T) {
	app := fiber.New()
	delivery := NewCategoryDelivery(&fakeCategoryService{})

	app.Get("/categories/:id", delivery.FindByID)

	resp := doRequest(t, app, http.MethodGet, "/categories/abc", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCompetencyCategoryDeliveryFindAll(t *testing.T) {
	app := fiber.New()

	service := &fakeCompetencyCategoryService{}
	delivery := NewCompetencyCategoryDelivery(service)

	app.Get("/competency-categories", delivery.FindAll)

	resp := doRequest(t, app, http.MethodGet, "/competency-categories", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

type fakeCompetencyCategoryService struct{}

func (f *fakeCompetencyCategoryService) Create(
	_ context.Context,
	_ model.CreateCompetencyCategoryRequest,
) (*model.CompetencyCategory, error) {
	return &model.CompetencyCategory{ID: 1, Name: "Programming"}, nil
}

func (f *fakeCompetencyCategoryService) FindAll(
	_ context.Context,
) ([]model.CompetencyCategory, error) {
	return []model.CompetencyCategory{{ID: 1, Name: "Programming"}}, nil
}

func (f *fakeCompetencyCategoryService) FindByID(
	_ context.Context,
	_ int64,
) (*model.CompetencyCategory, error) {
	return &model.CompetencyCategory{ID: 1, Name: "Programming"}, nil
}

func (f *fakeCompetencyCategoryService) Update(
	_ context.Context,
	_ int64,
	_ model.UpdateCompetencyCategoryRequest,
) (*model.CompetencyCategory, error) {
	return &model.CompetencyCategory{ID: 1, Name: "Programming"}, nil
}

func (f *fakeCompetencyCategoryService) Delete(
	_ context.Context,
	_ int64,
) error {
	return nil
}
