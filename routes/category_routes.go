package routes

import (
	"github.com/gofiber/fiber/v2"
	httpdelivery "github.com/saniaaww/skillprof/app/delivery/http"
	"github.com/saniaaww/skillprof/config"
	"github.com/saniaaww/skillprof/middleware"
)

// RegisterCategoryRoutes registers portfolio and competency category endpoints.
//
// CATATAN: kategori dikelola oleh role admin. Saat ini seluruh endpoint hanya
// dilindungi AuthMiddleware karena role-based middleware belum tersedia dan
// JWT hanya membawa user_id. Lihat docs/database/catatan-integrasi.md.
func RegisterCategoryRoutes(
	api fiber.Router,
	categoryDelivery *httpdelivery.CategoryDelivery,
	competencyCategoryDelivery *httpdelivery.CompetencyCategoryDelivery,
	cfg config.AppConfig,
) {
	auth := middleware.AuthMiddleware(cfg)

	categories := api.Group("/categories", auth)
	categories.Post("/", categoryDelivery.Create)
	categories.Get("/", categoryDelivery.FindAll)
	categories.Get("/:id", categoryDelivery.FindByID)
	categories.Put("/:id", categoryDelivery.Update)
	categories.Delete("/:id", categoryDelivery.Delete)

	competencyCategories := api.Group("/competency-categories", auth)
	competencyCategories.Post("/", competencyCategoryDelivery.Create)
	competencyCategories.Get("/", competencyCategoryDelivery.FindAll)
	competencyCategories.Get("/:id", competencyCategoryDelivery.FindByID)
	competencyCategories.Put("/:id", competencyCategoryDelivery.Update)
	competencyCategories.Delete("/:id", competencyCategoryDelivery.Delete)
}
