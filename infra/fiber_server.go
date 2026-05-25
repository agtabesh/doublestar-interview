package infra

import (
	"time"

	"doublestar/financial/config"
	"doublestar/financial/internal/shared/middleware"

	"github.com/gofiber/fiber/v3"
)

func NewFiberApp(cfg config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		IdleTimeout: 10 * time.Second,
	})
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(map[string]string{"status": "ok"})
	})
	app.Use(middleware.APIKeyAuth())
	app.Use(middleware.RateLimiter(
		cfg.RateLimitEnabled,
		cfg.RateLimitRequests,
		time.Duration(cfg.RateLimitWindowSec)*time.Second,
	))
	return app
}
