package httpdelivery

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/saniaaww/skillprof/app/model"
	"github.com/saniaaww/skillprof/app/service"
)

type ValidationDelivery struct {
	validationService service.ValidationService
}

func NewValidationDelivery(validationService service.ValidationService) *ValidationDelivery {
	return &ValidationDelivery{validationService: validationService}
}

func (h *ValidationDelivery) Create(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return validationJSON(c, fiber.StatusUnauthorized, false, "Unauthorized", nil)
	}
	var req model.CreateValidationRequest
	if err := c.BodyParser(&req); err != nil {
		return validationJSON(c, fiber.StatusBadRequest, false, "Invalid request body", nil)
	}
	result, err := h.validationService.Create(c.UserContext(), userID, req)
	if err != nil {
		return handleValidationError(c, err)
	}
	return validationJSON(c, fiber.StatusCreated, true, "Validation submitted successfully", result)
}

func (h *ValidationDelivery) FindAll(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return validationJSON(c, fiber.StatusUnauthorized, false, "Unauthorized", nil)
	}
	var status *string
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		status = &raw
	}
	result, err := h.validationService.FindAll(c.UserContext(), userID, status)
	if err != nil {
		return handleValidationError(c, err)
	}
	return validationJSON(c, fiber.StatusOK, true, "Validations retrieved successfully", result)
}

func (h *ValidationDelivery) FindByID(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return validationJSON(c, fiber.StatusUnauthorized, false, "Unauthorized", nil)
	}
	id, err := parseIDParam(c)
	if err != nil {
		return validationJSON(c, fiber.StatusBadRequest, false, "Invalid validation ID", nil)
	}
	result, err := h.validationService.FindByID(c.UserContext(), userID, id)
	if err != nil {
		return handleValidationError(c, err)
	}
	return validationJSON(c, fiber.StatusOK, true, "Validation retrieved successfully", result)
}

func (h *ValidationDelivery) Decide(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return validationJSON(c, fiber.StatusUnauthorized, false, "Unauthorized", nil)
	}
	id, err := parseIDParam(c)
	if err != nil {
		return validationJSON(c, fiber.StatusBadRequest, false, "Invalid validation ID", nil)
	}
	var req model.DecideValidationRequest
	if err := c.BodyParser(&req); err != nil {
		return validationJSON(c, fiber.StatusBadRequest, false, "Invalid request body", nil)
	}
	result, err := h.validationService.Decide(c.UserContext(), userID, id, req)
	if err != nil {
		return handleValidationError(c, err)
	}
	return validationJSON(c, fiber.StatusOK, true, "Validation decision saved successfully", result)
}

func (h *ValidationDelivery) Resubmit(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return validationJSON(c, fiber.StatusUnauthorized, false, "Unauthorized", nil)
	}
	id, err := parseIDParam(c)
	if err != nil {
		return validationJSON(c, fiber.StatusBadRequest, false, "Invalid validation ID", nil)
	}
	result, err := h.validationService.Resubmit(c.UserContext(), userID, id)
	if err != nil {
		return handleValidationError(c, err)
	}
	return validationJSON(c, fiber.StatusOK, true, "Validation resubmitted successfully", result)
}

func (h *ValidationDelivery) FindHistory(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(int64)
	if !ok || userID <= 0 {
		return validationJSON(c, fiber.StatusUnauthorized, false, "Unauthorized", nil)
	}
	id, err := parseIDParam(c)
	if err != nil {
		return validationJSON(c, fiber.StatusBadRequest, false, "Invalid validation ID", nil)
	}
	result, err := h.validationService.FindHistory(c.UserContext(), userID, id)
	if err != nil {
		return handleValidationError(c, err)
	}
	return validationJSON(c, fiber.StatusOK, true, "Validation history retrieved successfully", result)
}

func handleValidationError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrValidationInvalidInput),
		errors.Is(err, service.ErrValidationTargetRequired),
		errors.Is(err, service.ErrValidationTargetNotFound),
		errors.Is(err, service.ErrValidationDecisionInvalid),
		errors.Is(err, service.ErrValidationDecisionNoteRequired),
		errors.Is(err, service.ErrValidationTransitionInvalid):
		return validationJSON(c, fiber.StatusBadRequest, false, err.Error(), nil)
	case errors.Is(err, service.ErrValidationNotFound):
		return validationJSON(c, fiber.StatusNotFound, false, "Validation not found", nil)
	case errors.Is(err, service.ErrValidationForbidden):
		return validationJSON(c, fiber.StatusNotFound, false, "Validation not found", nil)
	case errors.Is(err, service.ErrValidationDuplicatePending),
		errors.Is(err, service.ErrValidationSelfReview):
		return validationJSON(c, fiber.StatusConflict, false, err.Error(), nil)
	case errors.Is(err, service.ErrValidationValidatorRequired):
		return validationJSON(c, fiber.StatusForbidden, false, err.Error(), nil)
	default:
		return validationJSON(c, fiber.StatusInternalServerError, false, "Failed to process validation request", nil)
	}
}

func validationJSON(c *fiber.Ctx, status int, success bool, message string, data interface{}) error {
	body := fiber.Map{"success": success, "message": message}
	if data != nil {
		body["data"] = data
	}
	return c.Status(status).JSON(body)
}
