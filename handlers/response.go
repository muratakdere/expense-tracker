package handlers

import "github.com/gofiber/fiber/v3"

func dataResponse(c fiber.Ctx, status int, data any) error {
	return c.Status(status).JSON(fiber.Map{
		"data": data,
	})
}

func dataWithMetaResponse(c fiber.Ctx, status int, data any, meta any) error {
	return c.Status(status).JSON(fiber.Map{
		"data": data,
		"meta": meta,
	})
}

func errorResponse(c fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"error": message,
	})
}

func messageResponse(c fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"message": message,
	})
}
