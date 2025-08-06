package tournament

import (
	"vivin-api/internal/tournament/handlers"
	"vivin-api/internal/tournament/handlers/dto"
	"vivin-api/pkg/config"
	"vivin-api/pkg/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)


func RegisterTournamentRoutes(api fiber.Router, cfg *config.Config, db *gorm.DB) {
	tournamentHandler := handlers.InitTournamentHandler(db)

	tournaments := api.Group("/tournaments")
	{
		// Public routes
		tournaments.Get("/", tournamentHandler.GetAll)
		tournaments.Get("/:id", tournamentHandler.GetByID)

		// Protected routes
		tournaments.Use(middleware.RequireRole("user", "admin"))
		tournaments.Use(middleware.RequireJWT(cfg.JWTSecret))
		tournaments.Post("/", middleware.ValidateRequest(new(dto.CreateTournamentRequest)), tournamentHandler.Create)
		tournaments.Put("/:id", middleware.ValidateRequest(new(dto.UpdateTournamentRequest)), tournamentHandler.Update)
		tournaments.Delete("/:id", tournamentHandler.Delete)

		// Participant management
		tournaments.Post("/:id/participants/:userId", tournamentHandler.AddParticipant)
		tournaments.Delete("/:id/participants/:userId", tournamentHandler.RemoveParticipant)

		// Verification
		tournaments.Post("/:id/verify", middleware.RequireRole("admin"), tournamentHandler.Verify)
	}
}