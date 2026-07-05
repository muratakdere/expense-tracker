package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/muratakdere/expense-tracker/config"
	"github.com/muratakdere/expense-tracker/database"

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

	app := fiber.New()

	app.Get("/health", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "ok",
		})
	})

	address := fmt.Sprintf(":%d", cfg.HTTP.Port)
	log.Printf("starting API in %s mode on %s", cfg.App.Environment, address)

	if err := app.Listen(address); err != nil {
		return fmt.Errorf("listen on %s: %w", address, err)
	}

	return nil
}
