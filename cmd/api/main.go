package main

import (
	"fmt"
	"log"

	"github.com/muratakdere/expense-tracker/config"

	"github.com/gofiber/fiber/v3"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	app := fiber.New()

	app.Get("/health", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "ok",
		})
	})

	address := fmt.Sprintf(":%d", cfg.HTTP.Port)
	log.Printf("starting API in %s mode on %s", cfg.App.Environment, address)

	log.Fatal(app.Listen(address))
}
