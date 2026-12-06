package routes

import (
	"github.com/gofiber/fiber/v2"
	httpdelivery "github.com/saniaaww/skillprof/app/delivery/http"
	"github.com/saniaaww/skillprof/config"
	"github.com/saniaaww/skillprof/middleware"
)

// RegisterPortfolioRoutes registers portfolio endpoints.
// Semua endpoint memakai AuthMiddleware; user_id diambil dari token.
func RegisterPortfolioRoutes(
	api fiber.Router,
	portfolioDelivery *httpdelivery.PortfolioDelivery,
	cfg config.AppConfig,
) {
	auth := middleware.AuthMiddleware(cfg)

	portfolios := api.Group("/portfolios", auth)
	portfolios.Post("/", portfolioDelivery.Create)
	portfolios.Get("/", portfolioDelivery.FindAll)
	portfolios.Get("/:id", portfolioDelivery.FindByID)
	portfolios.Put("/:id", portfolioDelivery.Update)
	portfolios.Delete("/:id", portfolioDelivery.Delete)
}
