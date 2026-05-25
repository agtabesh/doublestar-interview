package notifyservice

import (
	"context"
	"sync"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type notifierSpy struct {
	mu    sync.Mutex
	sent  []*domain.Notification
	errFn func() error
}

func (s *notifierSpy) Send(_ context.Context, n *domain.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, n)
	if s.errFn != nil {
		return s.errFn()
	}
	return nil
}

func (s *notifierSpy) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sent)
}

func TestSend_FillsID(t *testing.T) {
	gen := &mockIDGen{id: "test-id-1"}
	notif := &notifierSpy{}
	svc := New(gen, notif)

	n := &domain.Notification{}
	err := svc.Send(context.Background(), n)
	require.NoError(t, err)
	assert.Equal(t, "test-id-1", n.ID)
}

func TestSend_KeepsExistingID(t *testing.T) {
	gen := &mockIDGen{id: "should-not-be-used"}
	notif := &notifierSpy{}
	svc := New(gen, notif)

	n := &domain.Notification{ID: "existing-id"}
	err := svc.Send(context.Background(), n)
	require.NoError(t, err)
	assert.Equal(t, "existing-id", n.ID)
}

func TestSend_FillsCreatedAt(t *testing.T) {
	gen := &mockIDGen{id: "test-id-2"}
	notif := &notifierSpy{}
	svc := New(gen, notif)

	n := &domain.Notification{}
	err := svc.Send(context.Background(), n)
	require.NoError(t, err)
	assert.False(t, n.CreatedAt.IsZero())
}

func TestSend_KeepsExistingCreatedAt(t *testing.T) {
	gen := &mockIDGen{id: "test-id-3"}
	notif := &notifierSpy{}
	svc := New(gen, notif)

	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	n := &domain.Notification{CreatedAt: now}
	err := svc.Send(context.Background(), n)
	require.NoError(t, err)
	assert.Equal(t, now, n.CreatedAt)
}

func TestSend_DelegatesToNotifier(t *testing.T) {
	gen := &mockIDGen{id: "test-id-4"}
	notif := &notifierSpy{}
	svc := New(gen, notif)

	n := &domain.Notification{Type: "test", Body: "hello"}
	err := svc.Send(context.Background(), n)
	require.NoError(t, err)
	assert.Equal(t, 1, notif.count())
	assert.Equal(t, "test", notif.sent[0].Type)
}
