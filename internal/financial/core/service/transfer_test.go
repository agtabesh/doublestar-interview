package service

import (
	"context"
	"testing"

	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/internal/financial/core/worker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateTransfer(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	srv.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"})

	txn, err := srv.CreateTransfer(ctx, "A", "B", 200)
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionPending, txn.Status)
	assert.Equal(t, "A", txn.FromAccount)
	assert.Equal(t, "B", txn.ToAccount)
	assert.Equal(t, int64(200), txn.Amount)
}

func TestCreateTransferSelfTransfer(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_, err := srv.CreateTransfer(ctx, "A", "A", 100)
	assert.ErrorIs(t, err, domain.ErrSelfTransfer)
}

func TestCreateTransferInvalidAmount(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_, err := srv.CreateTransfer(ctx, "A", "B", 0)
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)

	_, err = srv.CreateTransfer(ctx, "A", "B", -50)
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)
}

func TestCreateTransferIdempotency(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	srv.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"})

	txn1, err := srv.CreateTransfer(ctx, "A", "B", 200)
	require.NoError(t, err)

	txn2, err := srv.CreateTransfer(ctx, "A", "B", 200)
	require.NoError(t, err)
	assert.Equal(t, txn1.ID, txn2.ID, "same transfer within 5min produces same transaction_id")
}

func TestGetTransaction(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	srv.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"})

	txn, _ := srv.CreateTransfer(ctx, "A", "B", 200)

	fetched, err := srv.GetTransaction(ctx, txn.ID)
	require.NoError(t, err)
	assert.Equal(t, txn.ID, fetched.ID)
	assert.Equal(t, domain.TransactionPending, fetched.Status)
}

func TestGetTransactionNotFound(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_, err := srv.GetTransaction(ctx, "nonexistent")
	assert.ErrorIs(t, err, domain.ErrTransactionNotFound)
}

func TestFullLifecycle(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	srv.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"})

	txn, _ := srv.CreateTransfer(ctx, "A", "B", 200)
	txnID := txn.ID

	require.Equal(t, domain.TransactionPending, mustGetStatus(t, ctx, srv, txnID))

	worker.ProcessPendingTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	require.Equal(t, domain.TransactionDebited, mustGetStatus(t, ctx, srv, txnID))

	worker.ProcessDebitedTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	require.Equal(t, domain.TransactionCredited, mustGetStatus(t, ctx, srv, txnID))

	worker.ProcessCreditedTransactions(ctx, srv.repo, srv.idGen, srv.notifier, srv.queue, srv.logger)
	require.Equal(t, domain.TransactionRecorded, mustGetStatus(t, ctx, srv, txnID))

	worker.ProcessRecordedTransactions(ctx, srv.repo, srv.logger)
	require.Equal(t, domain.TransactionDone, mustGetStatus(t, ctx, srv, txnID))

	acctA, _ := srv.GetAccount(ctx, "A")
	acctB, _ := srv.GetAccount(ctx, "B")
	assert.Equal(t, int64(800), acctA.Balance)
	assert.Equal(t, int64(200), acctB.Balance)
}

func TestInsufficientFunds(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 100, Currency: "USD", Status: "ACTIVE"})
	srv.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"})

	txn, _ := srv.CreateTransfer(ctx, "A", "B", 200)

	worker.ProcessPendingTransactions(ctx, srv.repo, srv.idGen, srv.logger)

	fetched, _ := srv.GetTransaction(ctx, txn.ID)
	assert.Equal(t, domain.TransactionFailed, fetched.Status)

	acctA, _ := srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(100), acctA.Balance)
}

func TestCompensationOnFailedCredit(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})

	txn, _ := srv.CreateTransfer(ctx, "A", "B", 200)

	worker.ProcessPendingTransactions(ctx, srv.repo, srv.idGen, srv.logger)

	fetched, _ := srv.GetTransaction(ctx, txn.ID)
	assert.Equal(t, domain.TransactionDebited, fetched.Status)

	acctA, _ := srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(800), acctA.Balance)

	worker.ProcessDebitedTransactions(ctx, srv.repo, srv.idGen, srv.logger)

	fetched, _ = srv.GetTransaction(ctx, txn.ID)
	assert.Equal(t, domain.TransactionFailed, fetched.Status)

	acctA, _ = srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(1000), acctA.Balance, "refund restores original balance")
}

func TestIdempotentCreateTransfer(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	srv.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"})

	txn1, _ := srv.CreateTransfer(ctx, "A", "B", 200)
	txn2, _ := srv.CreateTransfer(ctx, "A", "B", 200)
	assert.Equal(t, txn1.ID, txn2.ID)

	worker.ProcessPendingTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	worker.ProcessDebitedTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	worker.ProcessCreditedTransactions(ctx, srv.repo, srv.idGen, srv.notifier, srv.queue, srv.logger)
	worker.ProcessRecordedTransactions(ctx, srv.repo, srv.logger)

	acctA, _ := srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(800), acctA.Balance, "only one transfer processed")
}

func TestCreateTransfer_ConcurrentIdempotency(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_ = srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	_ = srv.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"})

	const goroutines = 10
	type result struct {
		txn *domain.Transaction
		err error
	}
	results := make(chan result, goroutines)

	for range goroutines {
		go func() {
			txn, err := srv.CreateTransfer(ctx, "A", "B", 200)
			results <- result{txn, err}
		}()
	}

	seen := make(map[string]int)
	for range goroutines {
		r := <-results
		require.NoError(t, r.err)
		seen[r.txn.ID]++
	}

	require.Len(t, seen, 1, "all goroutines must produce the same transaction ID")
	for id, count := range seen {
		assert.Equal(t, goroutines, count, "transaction %s was returned %d times", id, count)
	}

	worker.ProcessPendingTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	worker.ProcessDebitedTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	worker.ProcessCreditedTransactions(ctx, srv.repo, srv.idGen, srv.notifier, srv.queue, srv.logger)
	worker.ProcessRecordedTransactions(ctx, srv.repo, srv.logger)

	acctA, _ := srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(800), acctA.Balance, "only one transfer should be processed")
}

func mustGetStatus(t *testing.T, ctx context.Context, srv *Service, id string) domain.TransactionStatus {
	txn, err := srv.GetTransaction(ctx, id)
	require.NoError(t, err)
	return txn.Status
}
