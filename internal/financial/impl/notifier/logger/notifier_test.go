package logger

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/pkg/breaker"

	"github.com/sony/gobreaker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotifier_Send_Ok(t *testing.T) {
	n := New(slog.New(slog.DiscardHandler))
	err := n.Send(context.Background(), &domain.Notification{
		ID:   "n1",
		Body: "test notification",
	})
	require.NoError(t, err)
}

func TestNotifier_Send_WithMetadata(t *testing.T) {
	n := New(slog.New(slog.DiscardHandler))
	err := n.Send(context.Background(), &domain.Notification{
		ID:      "n2",
		Type:    "transfer.completed",
		Subject: "Transfer Done",
		Body:    "transfer completed successfully",
		Metadata: map[string]string{
			"tx_id":  "abc123",
			"amount": "500",
		},
	})
	require.NoError(t, err)
}

func TestNotifier_Send_Many(t *testing.T) {
	n := New(slog.New(slog.DiscardHandler))
	for i := range 20 {
		err := n.Send(context.Background(), &domain.Notification{
			ID:   "n",
			Body: "test",
		})
		require.NoError(t, err, "iteration %d", i)
	}
}

func TestNotifier_Send_CircuitBreakerPassesThroughError(t *testing.T) {
	cb := breaker.NewWithSettings[struct{}]("notifier-test-err", gobreaker.Settings{
		Interval:    1 * time.Minute,
		Timeout:     50 * time.Millisecond,
		MaxRequests: 1,
		ReadyToTrip: func(c gobreaker.Counts) bool {
			return c.TotalFailures >= 2
		},
	})

	mockErr := errors.New("send failure")
	n := &Notifier{
		logger:  slog.New(slog.DiscardHandler),
		breaker: cb,
	}

	// Trip the breaker by calling Execute directly on the inner breaker
	for range 2 {
		_, err := n.breaker.Execute(func() (struct{}, error) {
			return struct{}{}, mockErr
		})
		require.Error(t, err)
	}

	// Circuit is open — Send should return circuit open error
	err := n.Send(context.Background(), &domain.Notification{
		ID:   "n1",
		Body: "test",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "circuit breaker is open")
}
