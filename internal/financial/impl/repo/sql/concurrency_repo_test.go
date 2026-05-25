package sql

import (
	"sync"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"
	financialport "doublestar/financial/internal/financial/core/port"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConcurrentClaimTransaction(t *testing.T) {
	ctx, r := setupRepoWithContext(t)

	for i := 0; i < 10; i++ {
		id := string(rune('0' + i))
		r.CreateAccount(ctx, &domain.Account{ID: id, Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	}

	var wg sync.WaitGroup
	claimed := make(chan string, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := r.ClaimNextTransaction(ctx, domain.TransactionPending, domain.TransactionDebited)
			if err == nil && result != nil {
				claimed <- result.ID
			}
		}()
	}
	wg.Wait()
	close(claimed)
}

func TestWithTxAndClaimTransaction(t *testing.T) {
	ctx, r := setupRepoWithContext(t)
	now := time.Now().UTC()

	r.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	r.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"})
	r.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionPending,
		FromAccount: "A", ToAccount: "B", Amount: 100,
		Version: 1, CreatedAt: now, UpdatedAt: now,
	})

	err := r.WithTx(ctx, func(tx financialport.Repository) error {
		txn, err := tx.ClaimNextTransaction(ctx, domain.TransactionPending, domain.TransactionDebited)
		require.NoError(t, err)
		require.NotNil(t, txn)
		assert.Equal(t, domain.TransactionDebited, txn.Status)

		acct, err := tx.GetAccount(ctx, txn.FromAccount)
		require.NoError(t, err)

		err = tx.CreateTransactionEntry(ctx, &domain.TransactionEntry{
			ID: "entry-1", IdempotentKey: txn.ID,
			AccountID: txn.FromAccount, Amount: txn.Amount,
			Type: domain.EntryDebit,
		})
		require.NoError(t, err)

		err = tx.UpdateAccountBalance(ctx, txn.FromAccount, -txn.Amount, acct.Version)
		require.NoError(t, err)

		return nil
	})
	require.NoError(t, err)

	acctA, _ := r.GetAccount(ctx, "A")
	assert.Equal(t, int64(900), acctA.Balance)

	txn, _ := r.GetTransaction(ctx, "txn-1")
	assert.Equal(t, domain.TransactionDebited, txn.Status)
}
