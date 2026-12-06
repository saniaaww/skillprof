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

type fakePortfolioService struct {
	createResult *model.Portfolio
	createErr    error
	findAllResp  *model.PortfolioListResponse
	findByIDRes  *model.Portfolio
	findByIDErr  error
	deleteErr    error
	updateErr    error
}

func (f *fakePortfolioService) Create(
	_ context.Context,
	_ int64,
	_ model.CreatePortfolioRequest,
) (*model.Portfolio, error) {
	return f.createResult, f.createErr
}

func (f *fakePortfolioService) FindAll(
	_ context.Context,
	_ int64,
	_ model.PortfolioListRequest,
) (*model.PortfolioListResponse, error) {
	if f.findAllResp == nil {
		return &model.PortfolioListResponse{
			Data: []model.Portfolio{},
			Meta: model.PaginationMeta{Page: 1, Limit: 10, Total: 0, TotalPages: 0},
		}, nil
	}

	return f.findAllResp, nil
}

func (f *fakePortfolioService) FindByID(
	_ context.Context,
	_ int64,
	_ int64,
) (*model.Portfolio, error) {
	return f.findByIDRes, f.findByIDErr
}

func (f *fakePortfolioService) Update(
	_ context.Context,
	_ int64,
	_ int64,
	_ model.UpdatePortfolioRequest,
) (*model.Portfolio, error) {
	if f.updateErr != nil {
		return nil, f.updateErr
	}

	return &model.Portfolio{ID: 1, Title: "Updated"}, nil
}

func (f *fakePortfolioService) Delete(
	_ context.Context,
	_ int64,
	_ int64,
) error {
	return f.deleteErr
}

func portfolioApp(delivery *PortfolioDelivery) *fiber.App {
	app := fiber.New()

	app.Post("/portfolios", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.Create(c)
	})
	app.Get("/portfolios", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.FindAll(c)
	})
	app.Get("/portfolios/:id", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.FindByID(c)
	})
	app.Put("/portfolios/:id", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.Update(c)
	})
	app.Delete("/portfolios/:id", func(c *fiber.Ctx) error {
		c.Locals("user_id", int64(1))
		return delivery.Delete(c)
	})

	return app
}

func doPortfolioRequest(t *testing.T, app *fiber.App, method, path, body string) *http.Response {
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

func TestPortfolioDeliveryCreate(t *testing.T) {
	delivery := NewPortfolioDelivery(&fakePortfolioService{
		createResult: &model.Portfolio{ID: 1, Title: "Web App"},
	})
	app := portfolioApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodPost, "/portfolios",
		`{"title":"Web App","category_id":1}`)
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

func TestPortfolioDeliveryCreateBadRequest(t *testing.T) {
	delivery := NewPortfolioDelivery(&fakePortfolioService{
		createErr: service.ErrPortfolioTitleRequired,
	})
	app := portfolioApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodPost, "/portfolios",
		`{"title":"","category_id":1}`)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestPortfolioDeliveryFindAllWithMeta(t *testing.T) {
	delivery := NewPortfolioDelivery(&fakePortfolioService{
		findAllResp: &model.PortfolioListResponse{
			Data: []model.Portfolio{{ID: 1, Title: "Web App"}},
			Meta: model.PaginationMeta{Page: 1, Limit: 10, Total: 1, TotalPages: 1},
		},
	})
	app := portfolioApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/portfolios?page=1&limit=10&category_id=1", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var payload struct {
		Meta model.PaginationMeta `json:"meta"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if payload.Meta.Total != 1 {
		t.Fatalf("expected meta.total 1, got %d", payload.Meta.Total)
	}
}

func TestPortfolioDeliveryFindByIDNotFound(t *testing.T) {
	delivery := NewPortfolioDelivery(&fakePortfolioService{
		findByIDErr: service.ErrPortfolioNotFound,
	})
	app := portfolioApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/portfolios/1", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestPortfolioDeliveryFindByIDInvalidID(t *testing.T) {
	delivery := NewPortfolioDelivery(&fakePortfolioService{})
	app := portfolioApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/portfolios/abc", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestPortfolioDeliveryDeletePendingValidation(t *testing.T) {
	delivery := NewPortfolioDelivery(&fakePortfolioService{
		deleteErr: service.ErrPortfolioHasPendingValidation,
	})
	app := portfolioApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodDelete, "/portfolios/1", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestPortfolioDeliveryInvalidPageParam(t *testing.T) {
	delivery := NewPortfolioDelivery(&fakePortfolioService{})
	app := portfolioApp(delivery)

	resp := doPortfolioRequest(t, app, http.MethodGet, "/portfolios?page=abc", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}
