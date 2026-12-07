package httpdelivery

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/service"
)

type CompetencyCategoryDelivery struct {
	categoryService service.CompetencyCategoryService
}

func NewCompetencyCategoryDelivery(
	categoryService service.CompetencyCategoryService,
) *CompetencyCategoryDelivery {
	return &CompetencyCategoryDelivery{
		categoryService: categoryService,
	}
}

// Create handles competency category creation.
func (h *CompetencyCategoryDelivery) Create(c *fiber.Ctx) error {
	var req model.CreateCompetencyCategoryRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	category, err := h.categoryService.Create(c.UserContext(), req)
	if err != nil {
		return handleCompetencyCategoryError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Competency category created successfully",
		"data":    category,
	})
}

// FindAll returns all competency categories.
func (h *CompetencyCategoryDelivery) FindAll(c *fiber.Ctx) error {
	categories, err := h.categoryService.FindAll(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve competency categories",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Competency categories retrieved successfully",
		"data":    categories,
	})
}

// FindByID returns a single competency category.
func (h *CompetencyCategoryDelivery) FindByID(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid competency category ID",
		})
	}

	category, err := h.categoryService.FindByID(c.UserContext(), id)
	if err != nil {
		return handleCompetencyCategoryError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Competency category retrieved successfully",
		"data":    category,
	})
}

// Update modifies an existing competency category.
func (h *CompetencyCategoryDelivery) Update(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid competency category ID",
		})
	}

	var req model.UpdateCompetencyCategoryRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	category, err := h.categoryService.Update(c.UserContext(), id, req)
	if err != nil {
		return handleCompetencyCategoryError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Competency category updated successfully",
		"data":    category,
	})
}

// Delete removes a competency category.
func (h *CompetencyCategoryDelivery) Delete(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid competency category ID",
		})
	}

	if err := h.categoryService.Delete(c.UserContext(), id); err != nil {
		return handleCompetencyCategoryError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Competency category deleted successfully",
	})
}

// handleCompetencyCategoryError maps service errors to HTTP responses.
func handleCompetencyCategoryError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrCompetencyCategoryInvalidInput):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})

	case errors.Is(err, service.ErrCompetencyCategoryNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Competency category not found",
		})

	case errors.Is(err, service.ErrCompetencyCategoryAlreadyExists):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"message": "Competency category name already exists",
		})

	case errors.Is(err, service.ErrCompetencyCategoryStillInUse):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"message": "Competency category is still used by existing competencies",
		})

	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to process competency category request",
		})
	}
}
