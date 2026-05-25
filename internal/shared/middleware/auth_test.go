package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupApp() *fiber.App {
	app := fiber.New()
	app.Use(APIKeyAuth())
	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})
	return app
}

func TestAuthMiddlewareValidKey(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "some-valid-key")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestAuthMiddlewareMissingKey(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestAuthMiddlewareEmptyKey(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestAuthMiddlewareAnyKeyAccepted(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "any-string-works")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
