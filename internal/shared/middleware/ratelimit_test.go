package middleware

import (
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRateLimitApp(enabled bool, requests int, window time.Duration) *fiber.App {
	app := fiber.New()
	app.Use(RateLimiter(enabled, requests, window))
	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})
	return app
}

func TestRateLimiterWithinLimit(t *testing.T) {
	app := setupRateLimitApp(true, 5, time.Minute)
	for range 5 {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("API-Key", "key-1")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	}
}

func TestRateLimiterExceedsLimit(t *testing.T) {
	app := setupRateLimitApp(true, 3, time.Minute)
	for range 3 {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("API-Key", "key-1")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	}
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "key-1")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
}

func TestRateLimiterWindowReset(t *testing.T) {
	app := setupRateLimitApp(true, 2, 100*time.Millisecond)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "key-1")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	req = httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "key-1")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	req = httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "key-1")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)

	time.Sleep(150 * time.Millisecond)

	req = httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "key-1")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestRateLimiterDisabled(t *testing.T) {
	app := setupRateLimitApp(false, 3, time.Minute)

	for range 10 {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("API-Key", "key-1")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	}
}

func TestRateLimiterEmptyKeyPasses(t *testing.T) {
	app := setupRateLimitApp(true, 1, time.Minute)

	for range 5 {
		req := httptest.NewRequest("GET", "/test", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	}
}

func TestRateLimiterDifferentKeysIndependent(t *testing.T) {
	app := setupRateLimitApp(true, 2, time.Minute)

	for range 2 {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("API-Key", "key-a")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	}

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "key-a")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)

	for range 2 {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("API-Key", "key-b")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	}

	req = httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "key-b")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
}

func TestRateLimiterConcurrentSafety(t *testing.T) {
	app := setupRateLimitApp(true, 50, time.Minute)

	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest("GET", "/test", nil)
			req.Header.Set("API-Key", "concurrent-key")
			resp, err := app.Test(req)
			require.NoError(t, err)
			assert.Equal(t, fiber.StatusOK, resp.StatusCode)
		}()
	}
	wg.Wait()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API-Key", "concurrent-key")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
}
