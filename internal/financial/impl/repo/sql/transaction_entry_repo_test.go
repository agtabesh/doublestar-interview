package sql

import (
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"
	"github.com/stretchr/testify/require"
)

func TestCreateTransactionEntry(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})

	err := r.CreateTransactionEntry(ctx, &domain.TransactionEntry{
		ID: "entry-1", IdempotentKey: "txn-1", AccountID: "A",
		Amount: 100, Type: domain.EntryDebit, CreatedAt: time.Now().UTC(),
	})
	require.NoError(t, err)
}

func TestCreateTransactionEntryDuplicateIdempotentKey(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})

	err := r.CreateTransactionEntry(ctx, &domain.TransactionEntry{
		ID: "entry-1", IdempotentKey: "txn-1", AccountID: "A",
		Amount: 100, Type: domain.EntryDebit, CreatedAt: time.Now().UTC(),
	})
	require.NoError(t, err)

	err = r.CreateTransactionEntry(ctx, &domain.TransactionEntry{
		ID: "entry-2", IdempotentKey: "txn-1", AccountID: "A",
		Amount: 100, Type: domain.EntryDebit, CreatedAt: time.Now().UTC(),
	})
	require.Error(t, err)
}

func TestCreateTransactionEntryDifferentTypesSameKey(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})

	err := r.CreateTransactionEntry(ctx, &domain.TransactionEntry{
		ID: "entry-1", IdempotentKey: "txn-1", AccountID: "A",
		Amount: 100, Type: domain.EntryDebit, CreatedAt: time.Now().UTC(),
	})
	require.NoError(t, err)

	err = r.CreateTransactionEntry(ctx, &domain.TransactionEntry{
		ID: "entry-2", IdempotentKey: "txn-1", AccountID: "A",
		Amount: 100, Type: domain.EntryRefund, CreatedAt: time.Now().UTC(),
	})
	require.NoError(t, err)
}
