package notifyservice

import (
	"context"
	"testing"

	"doublestar/financial/internal/financial/core/domain"
	"github.com/stretchr/testify/assert"
)

type mockIDGen struct {
	id string
}

func (m *mockIDGen) New() string {
	return m.id
}

func TestNew(t *testing.T) {
	s := New(&mockIDGen{}, &mockNotifier{})
	assert.NotNil(t, s)
}

type mockNotifier struct{}

func (m *mockNotifier) Send(_ context.Context, _ *domain.Notification) error {
	return nil
}
