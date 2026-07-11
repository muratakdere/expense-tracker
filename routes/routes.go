package routes

import (
	"github.com/muratakdere/expense-tracker/handlers"
	"github.com/muratakdere/expense-tracker/repositories"
	"github.com/muratakdere/expense-tracker/services"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Register(app *fiber.App, db *gorm.DB) {
	userRepository := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepository)
	authHandler := handlers.NewAuthHandler(authService)

	api := app.Group("/api")
	v1 := api.Group("/v1")
	auth := v1.Group("/auth")

	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
}
