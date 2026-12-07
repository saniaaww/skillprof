package httpdelivery

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/service"
)

type CompetencyDelivery struct {
	competencyService service.CompetencyService
}

func NewCompetencyDelivery(competencyService service.CompetencyService) *CompetencyDelivery {
	return &CompetencyDelivery{
		competencyService: competencyService,
	}
}

// Create handles competency creation.
func (h *CompetencyDelivery) Create(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
		})
	}

	var req model.CreateCompetencyRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	competency, err := h.competencyService.Create(c.UserContext(), userID, req)
	if err != nil {
		return handleCompetencyError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Competency created successfully",
		"data":    competency,
	})
}

// FindAll lists competencies.
func (h *CompetencyDelivery) FindAll(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
		})
	}

	competencies, err := h.competencyService.FindAll(c.UserContext(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve competencies",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Competencies retrieved successfully",
		"data":    competencies,
	})
}

// FindByID returns a single competency.
func (h *CompetencyDelivery) FindByID(c *fiber.Ctx) error {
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
			"message": "Invalid competency ID",
		})
	}

	competency, err := h.competencyService.FindByID(c.UserContext(), userID, id)
	if err != nil {
		return handleCompetencyError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Competency retrieved successfully",
		"data":    competency,
	})
}

// Update modifies an existing competency.
func (h *CompetencyDelivery) Update(c *fiber.Ctx) error {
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
			"message": "Invalid competency ID",
		})
	}

	var req model.UpdateCompetencyRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	competency, err := h.competencyService.Update(c.UserContext(), userID, id, req)
	if err != nil {
		return handleCompetencyError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Competency updated successfully",
		"data":    competency,
	})
}

// Delete removes a competency.
func (h *CompetencyDelivery) Delete(c *fiber.Ctx) error {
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
			"message": "Invalid competency ID",
		})
	}

	if err := h.competencyService.Delete(c.UserContext(), userID, id); err != nil {
		return handleCompetencyError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Competency deleted successfully",
	})
}

// handleCompetencyError maps competency service errors to HTTP responses.
func handleCompetencyError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrCompetencyInvalidInput),
		errors.Is(err, service.ErrCompetencyNameRequired),
		errors.Is(err, service.ErrCompetencyCategoryMissing),
		errors.Is(err, service.ErrCompetencyInvalidProficiency):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})

	case errors.Is(err, service.ErrCompetencyNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Competency not found",
		})

	case errors.Is(err, service.ErrCompetencyHasPendingValidation):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})

	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to process competency request",
		})
	}
}
