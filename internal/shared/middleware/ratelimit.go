package middleware

import (
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
)

type slidingWindow struct {
	mu       sync.Mutex
	windows  map[string][]time.Time
	requests int
	window   time.Duration
	enabled  bool
}

func RateLimiter(enabled bool, requests int, window time.Duration) fiber.Handler {
	sw := &slidingWindow{
		windows:  make(map[string][]time.Time),
		requests: requests,
		window:   window,
		enabled:  enabled,
	}
	return func(c fiber.Ctx) error {
		if !sw.enabled {
			return c.Next()
		}

		key := c.Get("API-Key")
		if key == "" {
			return c.Next()
		}

		now := time.Now()
		cutoff := now.Add(-sw.window)

		sw.mu.Lock()
		timestamps := sw.windows[key]

		active := timestamps[:0]
		for _, t := range timestamps {
			if t.After(cutoff) {
				active = append(active, t)
			}
		}

		if len(active) >= sw.requests {
			sw.windows[key] = active
			sw.mu.Unlock()
			return c.Status(fiber.StatusTooManyRequests).JSON(map[string]any{
				"error": "rate limit exceeded",
			})
		}

		active = append(active, now)
		sw.windows[key] = active
		sw.mu.Unlock()

		return c.Next()
	}
}
