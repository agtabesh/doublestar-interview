package sql

import (
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/internal/financial/core/port"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateLedgerEntry(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	now := time.Now().UTC()

	err := r.CreateLedgerEntry(ctx, &domain.LedgerEntry{
		ID: "ledger-1", TransactionID: "txn-1",
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: now,
	})
	require.NoError(t, err)
}

func TestGetLedgerEntriesByTransactionID(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	now := time.Now().UTC()

	r.CreateLedgerEntry(ctx, &domain.LedgerEntry{
		ID: "ledger-1", TransactionID: "txn-1",
		FromAccount: "A", ToAccount: "B", Amount: 200, CreatedAt: now,
	})

	entries, err := r.GetLedgerEntries(ctx, port.LedgerFilter{TransactionID: "txn-1"})
	require.NoError(t, err)
	assert.Len(t, entries, 1)
	assert.Equal(t, "A", entries[0].FromAccount)
}

func TestGetLedgerEntriesByAccount(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	now := time.Now().UTC()

	r.CreateLedgerEntry(ctx, &domain.LedgerEntry{
		ID: "ledger-1", TransactionID: "txn-1",
		FromAccount: "A", ToAccount: "B", Amount: 200, CreatedAt: now,
	})
	r.CreateLedgerEntry(ctx, &domain.LedgerEntry{
		ID: "ledger-2", TransactionID: "txn-2",
		FromAccount: "C", ToAccount: "A", Amount: 100, CreatedAt: now,
	})

	entries, err := r.GetLedgerEntries(ctx, port.LedgerFilter{AccountID: "A"})
	require.NoError(t, err)
	assert.Len(t, entries, 2)
}

func TestGetLedgerEntriesByDateRange(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	now := time.Now().UTC()

	r.CreateLedgerEntry(ctx, &domain.LedgerEntry{
		ID: "ledger-1", TransactionID: "txn-1",
		FromAccount: "A", ToAccount: "B", Amount: 200, CreatedAt: now,
	})

	from := now.Add(-time.Hour)
	to := now.Add(time.Hour)

	entries, err := r.GetLedgerEntries(ctx, port.LedgerFilter{From: &from, To: &to})
	require.NoError(t, err)
	assert.Len(t, entries, 1)
}

func TestGetLedgerEntriesLimit(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	now := time.Now().UTC()

	for i := 0; i < 5; i++ {
		r.CreateLedgerEntry(ctx, &domain.LedgerEntry{
			ID: "ledger-" + string(rune('0'+i)), TransactionID: "txn-" + string(rune('0'+i)),
			FromAccount: "A", ToAccount: "B", Amount: 100, CreatedAt: now,
		})
	}

	entries, err := r.GetLedgerEntries(ctx, port.LedgerFilter{Limit: 2})
	require.NoError(t, err)
	assert.Len(t, entries, 2)
}

func TestGetLedgerEntriesEmpty(t *testing.T) {
	ctx, r := setupRepoWithContext(t)

	entries, err := r.GetLedgerEntries(ctx, port.LedgerFilter{})
	require.NoError(t, err)
	assert.Empty(t, entries)
}
