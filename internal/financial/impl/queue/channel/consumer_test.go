package channel

import (
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type spyLogger struct {
	sync.Mutex
	infos []string
}

func (s *spyLogger) Debug(msg string, args ...any)                           {}
func (s *spyLogger) DebugContext(_ context.Context, msg string, args ...any) {}
func (s *spyLogger) Error(msg string, args ...any)                           {}
func (s *spyLogger) ErrorContext(_ context.Context, msg string, args ...any) {}
func (s *spyLogger) Info(msg string, args ...any)                            {}
func (s *spyLogger) InfoContext(_ context.Context, msg string, args ...any) {
	s.Lock()
	defer s.Unlock()
	s.infos = append(s.infos, msg)
}
func (s *spyLogger) Warn(msg string, args ...any)                           {}
func (s *spyLogger) WarnContext(_ context.Context, msg string, args ...any) {}

func TestNewConsumer(t *testing.T) {
	q := NewQueue(10)
	logger := slog.New(slog.DiscardHandler)
	c := NewConsumer(q, logger)
	assert.NotNil(t, c)
}

func TestConsumerStart_ExitsOnCancel(t *testing.T) {
	q := NewQueue(10)
	logger := slog.New(slog.DiscardHandler)
	c := NewConsumer(q, logger)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	c.Start(ctx)
	<-ctx.Done()
}

func TestConsumerStart_PublishAndConsume(t *testing.T) {
	q := NewQueue(10)
	log := &spyLogger{}
	c := NewConsumer(q, log)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c.Start(ctx)

	time.Sleep(10 * time.Millisecond)

	err := q.Publish(ctx, domain.TransferEvent{
		TransactionID: "txn-1",
		FromAccount:   "A",
		ToAccount:     "B",
		Amount:        200,
		Status:        "COMPLETED",
	})
	require.NoError(t, err)

	time.Sleep(20 * time.Millisecond)

	log.Lock()
	assert.Contains(t, log.infos, "transfer completed")
	log.Unlock()
}
