package sql

import (
	"testing"

	"doublestar/financial/internal/financial/core/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAccount(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	err := r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	require.NoError(t, err)
}

func TestGetAccount(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})

	acct, err := r.GetAccount(ctx, "A")
	require.NoError(t, err)
	assert.Equal(t, "A", acct.ID)
	assert.Equal(t, int64(1000), acct.Balance)
	assert.Equal(t, "USD", acct.Currency)
	assert.Equal(t, "ACTIVE", acct.Status)
	assert.Equal(t, int64(1), acct.Version)
}

func TestGetAccountNotFound(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	_, err := r.GetAccount(ctx, "NONEXISTENT")
	assert.ErrorIs(t, err, domain.ErrAccountNotFound)
}

func TestCreateDuplicateAccount(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 100, Currency: "USD", Status: "ACTIVE"})
	err := r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 200, Currency: "USD", Status: "ACTIVE"})
	assert.ErrorIs(t, err, domain.ErrDuplicateAccount)
}

func TestUpdateAccountBalance(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})

	err := r.UpdateAccountBalance(ctx, "A", -300, 1)
	require.NoError(t, err)

	acct, _ := r.GetAccount(ctx, "A")
	assert.Equal(t, int64(700), acct.Balance)
	assert.Equal(t, int64(2), acct.Version)
}

func TestUpdateAccountBalanceOptimisticLock(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})

	err := r.UpdateAccountBalance(ctx, "A", -300, 999)
	assert.ErrorIs(t, err, domain.ErrOptimisticLock)

	acct, _ := r.GetAccount(ctx, "A")
	assert.Equal(t, int64(1000), acct.Balance)
}

func TestUpdateAccountBalanceInsufficientFunds(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 100, Currency: "USD", Status: "ACTIVE"})

	err := r.UpdateAccountBalance(ctx, "A", -200, 1)
	require.Error(t, err, "CHECK constraint should prevent negative balance")
}
