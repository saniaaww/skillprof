package routes

import (
	"github.com/gofiber/fiber/v2"
	httpdelivery "github.com/saniaaww/skillprof/app/delivery/http"
	"github.com/saniaaww/skillprof/config"
	"github.com/saniaaww/skillprof/middleware"
)

// RegisterCompetencyRoutes registers competency endpoints.
// Semua endpoint memakai AuthMiddleware; user_id diambil dari token.
func RegisterCompetencyRoutes(
	api fiber.Router,
	competencyDelivery *httpdelivery.CompetencyDelivery,
	cfg config.AppConfig,
) {
	auth := middleware.AuthMiddleware(cfg)

	competencies := api.Group("/competencies", auth)
	competencies.Post("/", competencyDelivery.Create)
	competencies.Get("/", competencyDelivery.FindAll)
	competencies.Get("/:id", competencyDelivery.FindByID)
	competencies.Put("/:id", competencyDelivery.Update)
	competencies.Delete("/:id", competencyDelivery.Delete)
}
