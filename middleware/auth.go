package middleware

import (
	"strings"

	"github.com/muratakdere/expense-tracker/utils"

	"github.com/gofiber/fiber/v3"
)

const authenticatedUserIDKey = "authenticated_user_id"

func JWTAuth(jwtManager *utils.JWTManager) fiber.Handler {
	return func(c fiber.Ctx) error {
		authorizationHeader := c.Get("Authorization")
		if authorizationHeader == "" {
			return unauthorized(c)
		}

		tokenString, ok := strings.CutPrefix(authorizationHeader, "Bearer ")
		if !ok || tokenString == "" {
			return unauthorized(c)
		}

		claims, err := jwtManager.ValidateAccessToken(tokenString)
		if err != nil {
			return unauthorized(c)
		}

		c.Locals(authenticatedUserIDKey, claims.UserID)

		return c.Next()
	}
}

func AuthenticatedUserID(c fiber.Ctx) (uint64, bool) {
	userID, ok := c.Locals(authenticatedUserIDKey).(uint64)
	return userID, ok
}

func unauthorized(c fiber.Ctx) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": "unauthorized",
	})
}
