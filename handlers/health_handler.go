package handlers

import "github.com/gofiber/fiber/v3"

// Health godoc
// @Summary Health check
// @Description Returns a simple status response to confirm that the API is running.
// @Tags Health
// @Produce json
// @Success 200 {object} dto.HealthResponse
// @Router /health [get]
func Health(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "ok",
	})
}
