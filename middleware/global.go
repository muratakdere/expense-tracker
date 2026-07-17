package middleware

import (
	"time"

	"github.com/muratakdere/expense-tracker/config"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	fiberrecover "github.com/gofiber/fiber/v3/middleware/recover"
)

func RegisterGlobal(app *fiber.App, cfg config.CORSConfig) {
	app.Use(fiberrecover.New(fiberrecover.Config{
		PanicHandler: func(c fiber.Ctx, recovered any) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "internal server error",
			})
		},
	}))

	app.Use(logger.New(logger.Config{
		Format:        "[${time}] ${status} - ${latency} ${method} ${path}\n",
		TimeFormat:    time.RFC3339,
		DisableColors: true,
	}))

	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.AllowedOrigins,
		AllowMethods: []string{
			fiber.MethodGet,
			fiber.MethodPost,
			fiber.MethodPut,
			fiber.MethodDelete,
			fiber.MethodOptions,
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
		},
	}))
}
