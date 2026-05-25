package http

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandlerCreateAccount(t *testing.T) {
	app, _ := setupController(t)
	body := `{"id":"A","currency":"USD","balance":1000}`
	req := httptest.NewRequest("POST", "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, resp.StatusCode)
}

func TestHandlerCreateAccountMissingID(t *testing.T) {
	app, _ := setupController(t)
	body := `{"currency":"USD","balance":1000}`
	req := httptest.NewRequest("POST", "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestHandlerCreateAccountNegativeBalance(t *testing.T) {
	app, _ := setupController(t)
	body := `{"id":"A","currency":"USD","balance":-100}`
	req := httptest.NewRequest("POST", "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestHandlerCreateAccountDefaultCurrency(t *testing.T) {
	app, _ := setupController(t)
	body := `{"id":"A","balance":100}`
	req := httptest.NewRequest("POST", "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, resp.StatusCode)
}

func TestHandlerCreateDuplicate(t *testing.T) {
	app, _ := setupController(t)
	body := `{"id":"A","currency":"USD","balance":100}`

	req := httptest.NewRequest("POST", "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)
	app.Test(req)

	req2 := httptest.NewRequest("POST", "/accounts", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	withAPIKey(req2)
	resp, err := app.Test(req2)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusConflict, resp.StatusCode)
}

func TestHandlerCreateAccountInvalidBody(t *testing.T) {
	app, _ := setupController(t)
	req := httptest.NewRequest("POST", "/accounts", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	withAPIKey(req)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}
