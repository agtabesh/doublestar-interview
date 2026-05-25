package http

import (
	"net/http/httptest"
	"strings"
	"testing"

	"doublestar/financial/internal/financial/core/domain"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandlerGetAccount(t *testing.T) {
	app, srv := setupController(t)
	srv.CreateAccount(t.Context(), &domain.Account{ID: "A", Currency: "USD", Balance: 500, Status: "ACTIVE"})

	req := httptest.NewRequest("GET", "/accounts/A", nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestHandlerGetAccountNotFound(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("GET", "/accounts/NONEXISTENT", nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}

func TestHandlerTransferSuccess(t *testing.T) {
	app, srv := setupController(t)
	srv.CreateAccount(t.Context(), &domain.Account{ID: "A", Currency: "USD", Balance: 1000, Status: "ACTIVE"})
	srv.CreateAccount(t.Context(), &domain.Account{ID: "B", Currency: "USD", Balance: 0, Status: "ACTIVE"})

	body := `{"from":"A","to":"B","amount":200}`
	req := httptest.NewRequest("POST", "/transactions/transfer", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestHandlerTransferSelfTransfer(t *testing.T) {
	app, srv := setupController(t)
	srv.CreateAccount(t.Context(), &domain.Account{ID: "A", Currency: "USD", Balance: 1000, Status: "ACTIVE"})

	body := `{"from":"A","to":"A","amount":100}`
	req := httptest.NewRequest("POST", "/transactions/transfer", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestHandlerTransferInvalidAmount(t *testing.T) {
	app, srv := setupController(t)
	srv.CreateAccount(t.Context(), &domain.Account{ID: "A", Currency: "USD", Balance: 1000, Status: "ACTIVE"})
	srv.CreateAccount(t.Context(), &domain.Account{ID: "B", Currency: "USD", Balance: 0, Status: "ACTIVE"})

	body := `{"from":"A","to":"B","amount":-50}`
	req := httptest.NewRequest("POST", "/transactions/transfer", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestHandlerTransferInvalidBody(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("POST", "/transactions/transfer", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestHandlerGetTransactionNotFound(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("GET", "/transactions/nonexistent", nil)
	withAPIKey(req)
	resp, _ := app.Test(req)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}

func TestHandlerGetTransactionSuccess(t *testing.T) {
	app, srv := setupController(t)
	srv.CreateAccount(t.Context(), &domain.Account{ID: "A", Currency: "USD", Balance: 1000, Status: "ACTIVE"})
	srv.CreateAccount(t.Context(), &domain.Account{ID: "B", Currency: "USD", Balance: 0, Status: "ACTIVE"})

	txn, _ := srv.CreateTransfer(t.Context(), "A", "B", 200)

	req := httptest.NewRequest("GET", "/transactions/"+txn.ID, nil)
	withAPIKey(req)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
