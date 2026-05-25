package http

import (
	"net/http/httptest"
	"testing"

	"doublestar/financial/internal/financial/core/domain"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandlerGetLedger_MissingAPIKey(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("GET", "/ledger", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestHandlerGetLedger_Empty(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("GET", "/ledger", nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestHandlerGetLedger_ByTransactionID(t *testing.T) {
	app, srv := setupController(t)
	require.NoError(t, srv.CreateAccount(t.Context(), &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, srv.CreateAccount(t.Context(), &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"}))

	txn, err := srv.CreateTransfer(t.Context(), "A", "B", 200)
	require.NoError(t, err)

	req := httptest.NewRequest("GET", "/ledger?transaction_id="+txn.ID, nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestHandlerGetLedger_ByAccountID(t *testing.T) {
	app, srv := setupController(t)
	require.NoError(t, srv.CreateAccount(t.Context(), &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, srv.CreateAccount(t.Context(), &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"}))
	_, err := srv.CreateTransfer(t.Context(), "A", "B", 200)
	require.NoError(t, err)

	req := httptest.NewRequest("GET", "/ledger?account_id=A", nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestHandlerGetLedger_InvalidDate(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("GET", "/ledger?from=invalid-date", nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestHandlerGetLedger_Limit(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("GET", "/ledger?limit=5", nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestHandlerGetLedger_InvalidLimit(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("GET", "/ledger?limit=-1", nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode, "invalid limit falls back to default")
}
