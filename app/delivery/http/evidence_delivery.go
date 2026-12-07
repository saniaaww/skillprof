package httpdelivery

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/service"
)

type EvidenceDelivery struct {
	evidenceService service.EvidenceService
}

func NewEvidenceDelivery(evidenceService service.EvidenceService) *EvidenceDelivery {
	return &EvidenceDelivery{
		evidenceService: evidenceService,
	}
}

// Create adds evidence to a portfolio.
func (h *EvidenceDelivery) Create(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
		})
	}

	portfolioID, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid portfolio ID",
		})
	}

	var req model.CreateEvidenceRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	evidence, err := h.evidenceService.Create(
		c.UserContext(), userID, portfolioID, req,
	)
	if err != nil {
		return handleEvidenceError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Evidence created successfully",
		"data":    evidence,
	})
}

// FindByPortfolioID lists evidence of a portfolio.
func (h *EvidenceDelivery) FindByPortfolioID(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
		})
	}

	portfolioID, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid portfolio ID",
		})
	}

	evidences, err := h.evidenceService.FindByPortfolioID(
		c.UserContext(), userID, portfolioID,
	)
	if err != nil {
		return handleEvidenceError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Evidences retrieved successfully",
		"data":    evidences,
	})
}

// FindByID returns a single evidence.
func (h *EvidenceDelivery) FindByID(c *fiber.Ctx) error {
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
			"message": "Invalid evidence ID",
		})
	}

	evidence, err := h.evidenceService.FindByID(c.UserContext(), userID, id)
	if err != nil {
		return handleEvidenceError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Evidence retrieved successfully",
		"data":    evidence,
	})
}

// Update modifies an existing evidence.
func (h *EvidenceDelivery) Update(c *fiber.Ctx) error {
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
			"message": "Invalid evidence ID",
		})
	}

	var req model.UpdateEvidenceRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	evidence, err := h.evidenceService.Update(c.UserContext(), userID, id, req)
	if err != nil {
		return handleEvidenceError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Evidence updated successfully",
		"data":    evidence,
	})
}

// Delete removes an evidence.
func (h *EvidenceDelivery) Delete(c *fiber.Ctx) error {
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
			"message": "Invalid evidence ID",
		})
	}

	if err := h.evidenceService.Delete(c.UserContext(), userID, id); err != nil {
		return handleEvidenceError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Evidence deleted successfully",
	})
}

// handleEvidenceError maps evidence service errors to HTTP responses.
func handleEvidenceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrEvidenceInvalidInput),
		errors.Is(err, service.ErrEvidenceTitleRequired),
		errors.Is(err, service.ErrEvidenceInvalidType),
		errors.Is(err, service.ErrEvidenceInvalidFileURL):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})

	case errors.Is(err, service.ErrEvidenceNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Evidence not found",
		})

	case errors.Is(err, service.ErrEvidencePortfolioNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Portfolio not found",
		})

	case errors.Is(err, service.ErrEvidenceHasPendingValidation):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})

	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to process evidence request",
		})
	}
}
