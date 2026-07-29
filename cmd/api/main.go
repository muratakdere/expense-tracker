package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/muratakdere/expense-tracker/cache"
	"github.com/muratakdere/expense-tracker/config"
	"github.com/muratakdere/expense-tracker/database"
	_ "github.com/muratakdere/expense-tracker/docs"
	"github.com/muratakdere/expense-tracker/handlers"
	"github.com/muratakdere/expense-tracker/middleware"
	"github.com/muratakdere/expense-tracker/routes"

	swaggo "github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
)

// @title Expense Tracker API
// @version 1.0
// @description REST API for managing users, categories, transactions, and financial dashboard data.
// @host localhost:8080
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the JWT token.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	connectionContext, cancelConnection := context.WithTimeout(context.Background(), 5*time.Second)
	databaseConnection, err := database.Open(connectionContext, cfg.Database)
	cancelConnection()
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() {
		if err := databaseConnection.Close(); err != nil {
			log.Printf("close database connection: %v", err)
		}
	}()

	log.Printf("database connection established")

	redisContext, cancelRedisConnection := context.WithTimeout(context.Background(), 5*time.Second)
	redisClient := cache.NewRedisClient(cfg.Redis)
	if err := redisClient.Ping(redisContext); err != nil {
		cancelRedisConnection()
		return fmt.Errorf("connect to redis: %w", err)
	}
	cancelRedisConnection()
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("close redis connection: %v", err)
		}
	}()

	log.Printf("redis connection established")

	if cfg.App.Environment == "development" && cfg.Database.AutoMigrate {
		if err := database.AutoMigrate(databaseConnection.GORM); err != nil {
			return fmt.Errorf("auto migrate database: %w", err)
		}

		log.Printf("database auto migration completed")
	}

	app := fiber.New()
	middleware.RegisterGlobal(app, cfg.CORS)

	app.Get("/swagger/*", swaggo.New(swaggo.Config{
		Title:                "Expense Tracker API Docs",
		PersistAuthorization: true,
	}))
	app.Get("/health", handlers.Health)

	dashboardCache := cache.NewDashboardCache(redisClient)
	profileCache := cache.NewProfileCache(redisClient)
	loginRateLimiter := cache.NewLoginRateLimiter(redisClient)
	routes.Register(app, databaseConnection.GORM, cfg.JWT, dashboardCache, cfg.Redis.DashboardCacheTTL, profileCache, cfg.Redis.ProfileCacheTTL, loginRateLimiter, cfg.Redis.LoginRateLimitMaxAttempts, cfg.Redis.LoginRateLimitWindow)

	address := fmt.Sprintf(":%d", cfg.HTTP.Port)
	log.Printf("starting API in %s mode on %s", cfg.App.Environment, address)

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- app.Listen(address)
	}()

	shutdownSignal, stopReceivingSignals := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stopReceivingSignals()

	select {
	case err := <-serverErrors:
		if err == nil {
			return nil
		}

		return fmt.Errorf("listen on %s: %w", address, err)
	case <-shutdownSignal.Done():
		log.Printf("shutdown signal received")
		stopReceivingSignals()
	}

	shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := app.ShutdownWithContext(shutdownContext); err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}

	log.Printf("server stopped gracefully")

	return nil
}
