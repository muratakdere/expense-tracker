package routes

import (
	"time"

	"github.com/muratakdere/expense-tracker/config"
	"github.com/muratakdere/expense-tracker/handlers"
	"github.com/muratakdere/expense-tracker/middleware"
	"github.com/muratakdere/expense-tracker/repositories"
	"github.com/muratakdere/expense-tracker/services"
	"github.com/muratakdere/expense-tracker/utils"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Register(
	app *fiber.App,
	db *gorm.DB,
	cfg config.JWTConfig,
	dashboardCache services.DashboardCache,
	dashboardCacheTTL time.Duration,
	profileCache services.ProfileCache,
	profileCacheTTL time.Duration,
	loginRateLimiter services.LoginRateLimiter,
	loginRateLimitMaxAttempts int,
	loginRateLimitWindow time.Duration,
) {
	userRepository := repositories.NewUserRepository(db)
	refreshTokenRepository := repositories.NewRefreshTokenRepository(db)
	categoryRepository := repositories.NewCategoryRepository(db)
	transactionRepository := repositories.NewTransactionRepository(db)
	dashboardRepository := repositories.NewDashboardRepository(db)
	jwtManager := utils.NewJWTManager(cfg)
	authService := services.NewAuthService(userRepository, refreshTokenRepository, jwtManager, cfg.RefreshTokenTTL, profileCache, profileCacheTTL, loginRateLimiter, loginRateLimitMaxAttempts, loginRateLimitWindow)
	categoryService := services.NewCategoryService(categoryRepository)
	transactionService := services.NewTransactionService(transactionRepository, categoryRepository, dashboardCache)
	dashboardService := services.NewDashboardService(dashboardRepository, dashboardCache, dashboardCacheTTL)
	authHandler := handlers.NewAuthHandler(authService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)

	api := app.Group("/api")
	v1 := api.Group("/v1")
	auth := v1.Group("/auth")

	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)
	auth.Post("/logout", authHandler.Logout)

	protected := v1.Group("", middleware.JWTAuth(jwtManager))
	protected.Get("/profile", authHandler.Profile)
	protected.Post("/categories", categoryHandler.Create)
	protected.Get("/categories", categoryHandler.List)
	protected.Put("/categories/:id", categoryHandler.Update)
	protected.Delete("/categories/:id", categoryHandler.Delete)
	protected.Post("/transactions", transactionHandler.Create)
	protected.Get("/transactions", transactionHandler.List)
	protected.Put("/transactions/:id", transactionHandler.Update)
	protected.Delete("/transactions/:id", transactionHandler.Delete)
	protected.Get("/dashboard", dashboardHandler.Get)
}
