package sql

import (
	"context"
	"testing"
	"time"

	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
	financialport "doublestar/financial/internal/financial/core/port"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRepo(t *testing.T) *Repo {
	t.Helper()
	db, cleanup, err := infra.NewSQLiteDB()
	require.NoError(t, err)
	t.Cleanup(cleanup)
	return New(db)
}

func setupRepoWithContext(t *testing.T) (context.Context, *Repo) {
	t.Helper()
	return context.Background(), setupRepo(t)
}

func TestUpdateTransactionStatus_Success(t *testing.T) {
	ctx, repo := setupRepoWithContext(t)
	now := time.Now().UTC()
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionPending,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: now, UpdatedAt: now,
	}))

	err := repo.UpdateTransactionStatus(ctx, "txn-1", domain.TransactionDebited, 1)
	require.NoError(t, err)

	txn, err := repo.GetTransaction(ctx, "txn-1")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionDebited, txn.Status)
	assert.Equal(t, int64(2), txn.Version)
}

func TestUpdateTransactionStatus_OptimisticLock(t *testing.T) {
	ctx, repo := setupRepoWithContext(t)
	now := time.Now().UTC()
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-2", Status: domain.TransactionPending,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: now, UpdatedAt: now,
	}))

	err := repo.UpdateTransactionStatus(ctx, "txn-2", domain.TransactionDebited, 999)
	assert.ErrorIs(t, err, domain.ErrOptimisticLock)
}

func TestCreateTransaction_Success(t *testing.T) {
	ctx, repo := setupRepoWithContext(t)
	now := time.Now().UTC()
	err := repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-3", Status: domain.TransactionPending,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: now, UpdatedAt: now,
	})
	require.NoError(t, err)

	txn, err := repo.GetTransaction(ctx, "txn-3")
	require.NoError(t, err)
	assert.Equal(t, "txn-3", txn.ID)
}

func TestCreateTransaction_Duplicate(t *testing.T) {
	ctx, repo := setupRepoWithContext(t)
	now := time.Now().UTC()
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-4", Status: domain.TransactionPending,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: now, UpdatedAt: now,
	}))

	err := repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-4", Status: domain.TransactionPending,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: now, UpdatedAt: now,
	})
	assert.ErrorIs(t, err, domain.ErrTransactionAlreadyExists)
}

func TestWithTx_AlreadyInTx(t *testing.T) {
	ctx, repo := setupRepoWithContext(t)

	err := repo.WithTx(ctx, func(tx financialport.Repository) error {
		return tx.WithTx(ctx, func(tx2 financialport.Repository) error {
			return nil
		})
	})
	assert.ErrorContains(t, err, "already in a transaction")
}

func TestParseTime_Invalid(t *testing.T) {
	result := parseTime("not-a-valid-timestamp")
	assert.True(t, result.IsZero())
}

func TestParseTime_Valid(t *testing.T) {
	result := parseTime("2025-01-01T00:00:00Z")
	assert.False(t, result.IsZero())
	assert.Equal(t, 2025, result.Year())
}
