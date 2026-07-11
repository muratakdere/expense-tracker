package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/muratakdere/expense-tracker/config"
	"github.com/muratakdere/expense-tracker/database"
	"github.com/muratakdere/expense-tracker/routes"

	"github.com/gofiber/fiber/v3"
)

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

	if cfg.App.Environment == "development" {
		if err := database.AutoMigrate(databaseConnection.GORM); err != nil {
			return fmt.Errorf("auto migrate database: %w", err)
		}

		log.Printf("database auto migration completed")
	}

	app := fiber.New()

	app.Get("/health", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "ok",
		})
	})
	routes.Register(app, databaseConnection.GORM, cfg.JWT)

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
