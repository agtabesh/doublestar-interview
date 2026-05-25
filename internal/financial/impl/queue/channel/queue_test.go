package channel

import (
	"context"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/pkg/breaker"

	"github.com/sony/gobreaker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQueue_Publish_Ok(t *testing.T) {
	q := NewQueue(10)
	err := q.Publish(context.Background(), domain.TransferEvent{TransactionID: "1"})
	require.NoError(t, err)
}

func TestQueue_Publish_Many(t *testing.T) {
	q := NewQueue(100)
	for i := range 50 {
		err := q.Publish(context.Background(), domain.TransferEvent{TransactionID: "t"})
		require.NoError(t, err, "iteration %d", i)
	}
}

func TestQueue_Publish_ContextCancelled(t *testing.T) {
	q := NewQueue(0) // unbuffered
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := q.Publish(ctx, domain.TransferEvent{TransactionID: "1"})
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestQueue_Publish_CircuitBreakerOpens(t *testing.T) {
	cb := breaker.NewWithSettings[struct{}]("queue-test", gobreaker.Settings{
		Interval:    1 * time.Minute,
		Timeout:     50 * time.Millisecond,
		MaxRequests: 1,
		ReadyToTrip: func(c gobreaker.Counts) bool {
			return c.TotalFailures >= 3
		},
	})

	q := &Queue{
		ch:      make(chan domain.TransferEvent),
		breaker: cb,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// 3 failures to trip the circuit
	for i := range 3 {
		err := q.Publish(ctx, domain.TransferEvent{TransactionID: "t"})
		require.Error(t, err, "iteration %d", i)
	}

	// Circuit is open — should fail fast even with a valid context
	err := q.Publish(context.Background(), domain.TransferEvent{TransactionID: "t"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "circuit breaker is open")
}

func TestQueue_Subscribe(t *testing.T) {
	q := NewQueue(10)
	_ = q.Publish(context.Background(), domain.TransferEvent{TransactionID: "1"})

	ch := q.Subscribe()
	event := <-ch
	assert.Equal(t, "1", event.TransactionID)
}

func TestQueue_SubscribeOrderPreserved(t *testing.T) {
	q := NewQueue(10)
	for i := range 5 {
		id := string(rune('0' + i))
		_ = q.Publish(context.Background(), domain.TransferEvent{TransactionID: id})
	}

	ch := q.Subscribe()
	for i := range 5 {
		event := <-ch
		assert.Equal(t, string(rune('0'+i)), event.TransactionID, "order mismatch at index %d", i)
	}
}
