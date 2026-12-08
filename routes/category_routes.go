package routes

import (
	"github.com/gofiber/fiber/v2"

	httpdelivery "github.com/saniaaww/skillprof/app/delivery/http"
	"github.com/saniaaww/skillprof/app/repository"
	"github.com/saniaaww/skillprof/config"
	"github.com/saniaaww/skillprof/middleware"
)

// RegisterCategoryRoutes registers portfolio and competency category endpoints.
func RegisterCategoryRoutes(
	api fiber.Router,
	categoryDelivery *httpdelivery.CategoryDelivery,
	competencyCategoryDelivery *httpdelivery.CompetencyCategoryDelivery,
	cfg config.AppConfig,
	roleRepo repository.RoleRepository,
) {
	auth := middleware.AuthMiddleware(cfg)
	adminOnly := middleware.RoleMiddleware(roleRepo, "admin")

	// Portfolio Categories
	categories := api.Group("/categories", auth)

	// All authenticated users can view categories.
	categories.Get("/", categoryDelivery.FindAll)
	categories.Get("/:id", categoryDelivery.FindByID)

	// Only admin can manage categories.
	categories.Post("/", adminOnly, categoryDelivery.Create)
	categories.Put("/:id", adminOnly, categoryDelivery.Update)
	categories.Delete("/:id", adminOnly, categoryDelivery.Delete)

	// Competency Categories
	competencyCategories := api.Group("/competency-categories", auth)

	// All authenticated users can view competency categories.
	competencyCategories.Get("/", competencyCategoryDelivery.FindAll)
	competencyCategories.Get("/:id", competencyCategoryDelivery.FindByID)

	// Only admin can manage competency categories.
	competencyCategories.Post("/", adminOnly, competencyCategoryDelivery.Create)
	competencyCategories.Put("/:id", adminOnly, competencyCategoryDelivery.Update)
	competencyCategories.Delete("/:id", adminOnly, competencyCategoryDelivery.Delete)
}
