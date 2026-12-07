package routes

import (
	"github.com/gofiber/fiber/v2"
	httpdelivery "github.com/saniaaww/skillprof/app/delivery/http"
	"github.com/saniaaww/skillprof/config"
	"github.com/saniaaww/skillprof/middleware"
)

// RegisterValidationRoutes registers authenticated validation endpoints.
// Call this from main.go after constructing ValidationDelivery.
func RegisterValidationRoutes(
	api fiber.Router,
	validationDelivery *httpdelivery.ValidationDelivery,
	cfg config.AppConfig,
) {
	validations := api.Group("/validations", middleware.AuthMiddleware(cfg))
	validations.Post("/", validationDelivery.Create)
	validations.Get("/", validationDelivery.FindAll)
	validations.Get("/:id", validationDelivery.FindByID)
	validations.Patch("/:id/decision", validationDelivery.Decide)
	validations.Post("/:id/resubmit", validationDelivery.Resubmit)
	validations.Get("/:id/history", validationDelivery.FindHistory)
}
