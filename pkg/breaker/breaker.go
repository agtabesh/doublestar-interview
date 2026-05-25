package breaker

import (
	"log/slog"
	"time"

	"github.com/sony/gobreaker"
)

type CircuitBreaker[T any] struct {
	cb *gobreaker.CircuitBreaker
}

func New[T any](name string) *CircuitBreaker[T] {
	return NewWithSettings[T](name, gobreaker.Settings{
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		MaxRequests: 3,
		ReadyToTrip: func(c gobreaker.Counts) bool {
			const failureRatio = 0.50
			const minSamples = 10

			failures := float64(c.TotalFailures)
			total := float64(c.Requests)
			if total < minSamples {
				return false
			}
			return failures/total >= failureRatio
		},
		OnStateChange: func(name string, from, to gobreaker.State) {
			slog.Debug("circuit breaker state changed",
				"name", name,
				"from", from.String(),
				"to", to.String(),
			)
		},
	})
}

func NewWithSettings[T any](name string, settings gobreaker.Settings) *CircuitBreaker[T] {
	settings.Name = name
	return &CircuitBreaker[T]{
		cb: gobreaker.NewCircuitBreaker(settings),
	}
}
