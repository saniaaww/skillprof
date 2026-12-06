package routes

import (
	"github.com/gofiber/fiber/v2"
	httpdelivery "github.com/saniaaww/skillprof/app/delivery/http"
	"github.com/saniaaww/skillprof/config"
	"github.com/saniaaww/skillprof/middleware"
)

// RegisterEvidenceRoutes registers evidence endpoints.
// Semua endpoint memakai AuthMiddleware; user_id diambil dari token.
func RegisterEvidenceRoutes(
	api fiber.Router,
	evidenceDelivery *httpdelivery.EvidenceDelivery,
	cfg config.AppConfig,
) {
	auth := middleware.AuthMiddleware(cfg)

	portfolioEvidences := api.Group("/portfolios/:id/evidences", auth)
	portfolioEvidences.Post("/", evidenceDelivery.Create)
	portfolioEvidences.Get("/", evidenceDelivery.FindByPortfolioID)

	evidences := api.Group("/evidences", auth)
	evidences.Get("/:id", evidenceDelivery.FindByID)
	evidences.Put("/:id", evidenceDelivery.Update)
	evidences.Delete("/:id", evidenceDelivery.Delete)
}
