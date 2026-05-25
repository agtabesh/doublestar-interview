package middleware

import "github.com/gofiber/fiber/v3"

func APIKeyAuth() fiber.Handler {
	return func(c fiber.Ctx) error {
		key := c.Get("API-Key")
		if key == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(map[string]any{
				"error": "missing API-Key header",
			})
		}
		return c.Next()
	}
}
