package worker

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
	sqlrepo "doublestar/financial/internal/financial/impl/repo/sql"

	"github.com/stretchr/testify/require"
)

type spyNotifier struct {
	mu            sync.Mutex
	notifications []*domain.Notification
}

func (s *spyNotifier) Send(_ context.Context, n *domain.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notifications = append(s.notifications, n)
	return nil
}

func (s *spyNotifier) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.notifications)
}

type spyQueue struct {
	mu     sync.Mutex
	events []domain.TransferEvent
}

func (s *spyQueue) Publish(_ context.Context, event domain.TransferEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
	return nil
}

func (s *spyQueue) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.events)
}

func setupWorkerTest(t *testing.T) (context.Context, *sqlrepo.Repo, *spyNotifier, *spyQueue, infra.IDGen, infra.Logger) {
	t.Helper()
	db, cleanup, err := infra.NewSQLiteDB()
	require.NoError(t, err)
	t.Cleanup(cleanup)

	repo := sqlrepo.New(db)
	logger := slog.New(slog.DiscardHandler)
	notifier := &spyNotifier{}
	queue := &spyQueue{}
	return context.Background(), repo, notifier, queue, infra.NewIDGen(), logger
}
