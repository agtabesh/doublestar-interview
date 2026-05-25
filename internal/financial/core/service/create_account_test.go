package service

import (
	"testing"

	"doublestar/financial/internal/financial/core/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAccount(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	err := srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	require.NoError(t, err)

	acct, err := srv.GetAccount(ctx, "A")
	require.NoError(t, err)
	assert.Equal(t, "A", acct.ID)
	assert.Equal(t, int64(1000), acct.Balance)
}

func TestCreateAccountDuplicate(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	require.NoError(t, srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 100, Currency: "USD", Status: "ACTIVE"}))
	err := srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 200, Currency: "USD", Status: "ACTIVE"})
	assert.ErrorIs(t, err, domain.ErrDuplicateAccount)
}

func TestGetAccountNotFound(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_, err := srv.GetAccount(ctx, "NONEXISTENT")
	assert.ErrorIs(t, err, domain.ErrAccountNotFound)
}
