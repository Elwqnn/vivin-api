package user

import (
	"vivin-api/internal/user/handlers"
	"vivin-api/internal/user/handlers/dto"
	"vivin-api/pkg/config"
	"vivin-api/pkg/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RegisterUserRoutes(api fiber.Router, cfg *config.Config, db *gorm.DB) {
	userHandler := handlers.InitUserHandler(db)

	// does middleware on api group apply to all routes in the group? (cuz its not a pointer)
	api.Use(middleware.RequireJWT(cfg.JWTSecret))
	api.Use(middleware.RequireRole("user", "admin"))

	users := api.Group("/users")
	{
		users.Get("/me", userHandler.GetMe)
		users.Put("/me", middleware.ValidateRequest(new(dto.UpdateUserRequest)), userHandler.UpdateMe)
	}
}

func RegisterAuthRoutes(api fiber.Router, cfg *config.Config, db *gorm.DB) {
	authHandler := handlers.InitAuthHandler(cfg, db)

	auth := api.Group("/auth")
	{
		auth.Post("/register", middleware.ValidateRequest(new(dto.RegisterRequest)), authHandler.Register)
		auth.Post("/login", middleware.ValidateRequest(new(dto.LoginRequest)), authHandler.Login)
		auth.Get("/oauth/:provider", authHandler.OAuthSignIn)
		auth.Get("/callback/:provider", authHandler.OAuthCallback)
		auth.Post("/logout", middleware.RequireJWT(cfg.JWTSecret), authHandler.Logout)
		auth.Get("/session", middleware.RequireJWT(cfg.JWTSecret), authHandler.CheckSession)
	}
}
