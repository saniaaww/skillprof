package httpdelivery

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/service"
)

type PortfolioDelivery struct {
	portfolioService service.PortfolioService
}

func NewPortfolioDelivery(portfolioService service.PortfolioService) *PortfolioDelivery {
	return &PortfolioDelivery{
		portfolioService: portfolioService,
	}
}

// Create handles portfolio creation.
func (h *PortfolioDelivery) Create(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
		})
	}

	var req model.CreatePortfolioRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	portfolio, err := h.portfolioService.Create(c.UserContext(), userID, req)
	if err != nil {
		return handlePortfolioError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Portfolio created successfully",
		"data":    portfolio,
	})
}

// FindAll lists portfolios with pagination and optional category filter.
func (h *PortfolioDelivery) FindAll(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
		})
	}

	page, err := parsePositiveQueryInt(c.Query("page", "1"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid page parameter",
		})
	}

	limit, err := parsePositiveQueryInt(c.Query("limit", "10"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid limit parameter",
		})
	}

	req := model.PortfolioListRequest{
		Page:  page,
		Limit: limit,
	}

	if rawCategory := c.Query("category_id"); rawCategory != "" {
		categoryID, err := strconv.ParseInt(rawCategory, 10, 64)
		if err != nil || categoryID < 1 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "Invalid category_id parameter",
			})
		}

		req.CategoryID = &categoryID
	}

	result, err := h.portfolioService.FindAll(c.UserContext(), userID, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve portfolios",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Portfolios retrieved successfully",
		"data":    result.Data,
		"meta":    result.Meta,
	})
}

// FindByID returns a single portfolio.
func (h *PortfolioDelivery) FindByID(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
		})
	}

	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid portfolio ID",
		})
	}

	portfolio, err := h.portfolioService.FindByID(c.UserContext(), userID, id)
	if err != nil {
		return handlePortfolioError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Portfolio retrieved successfully",
		"data":    portfolio,
	})
}

// Update modifies an existing portfolio.
func (h *PortfolioDelivery) Update(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
		})
	}

	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid portfolio ID",
		})
	}

	var req model.UpdatePortfolioRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	portfolio, err := h.portfolioService.Update(c.UserContext(), userID, id, req)
	if err != nil {
		return handlePortfolioError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Portfolio updated successfully",
		"data":    portfolio,
	})
}

// Delete removes a portfolio.
func (h *PortfolioDelivery) Delete(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
		})
	}

	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid portfolio ID",
		})
	}

	if err := h.portfolioService.Delete(c.UserContext(), userID, id); err != nil {
		return handlePortfolioError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Portfolio deleted successfully",
	})
}

// handlePortfolioError maps portfolio service errors to HTTP responses.
func handlePortfolioError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrPortfolioInvalidInput),
		errors.Is(err, service.ErrPortfolioTitleRequired),
		errors.Is(err, service.ErrPortfolioCategoryNotFound),
		errors.Is(err, service.ErrPortfolioInvalidDateRange):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})

	case errors.Is(err, service.ErrPortfolioNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Portfolio not found",
		})

	case errors.Is(err, service.ErrPortfolioHasPendingValidation):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})

	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to process portfolio request",
		})
	}
}

// parsePositiveQueryInt parses a query parameter as a positive integer.
func parsePositiveQueryInt(raw string) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}

	if value < 1 {
		return 0, errors.New("must be positive")
	}

	return value, nil
}
