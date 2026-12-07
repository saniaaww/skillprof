package httpdelivery

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/service"
)

type CategoryDelivery struct {
	categoryService service.CategoryService
}

func NewCategoryDelivery(categoryService service.CategoryService) *CategoryDelivery {
	return &CategoryDelivery{
		categoryService: categoryService,
	}
}

// Create handles portfolio category creation.
func (h *CategoryDelivery) Create(c *fiber.Ctx) error {
	var req model.CreateCategoryRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	category, err := h.categoryService.Create(c.UserContext(), req)
	if err != nil {
		return handleCategoryError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Category created successfully",
		"data":    category,
	})
}

// FindAll returns all portfolio categories.
func (h *CategoryDelivery) FindAll(c *fiber.Ctx) error {
	categories, err := h.categoryService.FindAll(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve categories",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Categories retrieved successfully",
		"data":    categories,
	})
}

// FindByID returns a single portfolio category.
func (h *CategoryDelivery) FindByID(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid category ID",
		})
	}

	category, err := h.categoryService.FindByID(c.UserContext(), id)
	if err != nil {
		return handleCategoryError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Category retrieved successfully",
		"data":    category,
	})
}

// Update modifies an existing portfolio category.
func (h *CategoryDelivery) Update(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid category ID",
		})
	}

	var req model.UpdateCategoryRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	category, err := h.categoryService.Update(c.UserContext(), id, req)
	if err != nil {
		return handleCategoryError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Category updated successfully",
		"data":    category,
	})
}

// Delete removes a portfolio category.
func (h *CategoryDelivery) Delete(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid category ID",
		})
	}

	if err := h.categoryService.Delete(c.UserContext(), id); err != nil {
		return handleCategoryError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Category deleted successfully",
	})
}

// handleCategoryError maps category service errors to HTTP responses.
func handleCategoryError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrCategoryInvalidInput):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})

	case errors.Is(err, service.ErrCategoryNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Category not found",
		})

	case errors.Is(err, service.ErrCategoryAlreadyExists):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"message": "Category name already exists",
		})

	case errors.Is(err, service.ErrCategoryStillInUse):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"message": "Category is still used by existing portfolios",
		})

	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to process category request",
		})
	}
}

// parseIDParam parses the :id path parameter as a positive int64.
func parseIDParam(c *fiber.Ctx) (int64, error) {
	return strconv.ParseInt(c.Params("id"), 10, 64)
}
