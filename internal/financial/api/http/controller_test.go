package http

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"doublestar/financial/config"
	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
	financialsvc "doublestar/financial/internal/financial/core/service"
	sqlrepo "doublestar/financial/internal/financial/impl/repo/sql"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

type noopQueue struct{}

func (n *noopQueue) Publish(_ context.Context, _ domain.TransferEvent) error {
	return nil
}

type noopNotifier struct{}

func (n *noopNotifier) Send(_ context.Context, _ *domain.Notification) error {
	return nil
}

func setupController(t *testing.T) (*fiber.App, *financialsvc.Service) {
	t.Helper()
	app := infra.NewFiberApp(config.Config{
		RateLimitEnabled:   false,
		RateLimitRequests:  100,
		RateLimitWindowSec: 60,
	})

	db, cleanup, err := infra.NewSQLiteDB()
	require.NoError(t, err)
	t.Cleanup(cleanup)

	repo := sqlrepo.New(db)
	logger := slog.New(slog.DiscardHandler)
	notifier := &noopNotifier{}
	srv := financialsvc.New(repo, notifier, infra.NewIDGen(), logger, &noopQueue{})
	New(app, srv)
	return app, srv
}

func withAPIKey(req *http.Request) *http.Request {
	req.Header.Set("API-Key", "test-key")
	return req
}

func TestHealthEndpoint(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestHandlerMissingAPIKey(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("POST", "/accounts", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestHandlerInvalidBody(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("POST", "/accounts", nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}
