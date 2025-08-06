package organization

import (
	"vivin-api/internal/organization/handlers"
	"vivin-api/internal/organization/handlers/dto"
	"vivin-api/pkg/config"
	"vivin-api/pkg/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RegisterOrganizationRoutes(api fiber.Router, cfg *config.Config, db *gorm.DB) {
	orgHandler := handlers.InitOrganizationHandler(db)

	orgs := api.Group("/organizations")
	{
		// Public routes
		orgs.Get("/", orgHandler.GetAll)
		orgs.Get("/:id", orgHandler.GetByID)

		// Protected routes
		orgs.Use(middleware.RequireRole("user", "admin"))
		orgs.Use(middleware.RequireJWT(cfg.JWTSecret))
		orgs.Post("/", middleware.ValidateRequest(new(dto.CreateOrganizationRequest)), orgHandler.Create)
		orgs.Put("/:id", middleware.ValidateRequest(new(dto.UpdateOrganizationRequest)), orgHandler.Update)
		orgs.Delete("/:id", orgHandler.Delete)

		// Member management
		orgs.Post("/:id/users/:userId", orgHandler.AddUser)
		orgs.Delete("/:id/users/:userId", orgHandler.RemoveUser)

		// Verification
		orgs.Post("/:id/verify", middleware.RequireRole("admin"), orgHandler.Verify)
	}
}
