package worker

import (
	"context"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessPendingTransactions_Success(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionPending,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessPendingTransactions(ctx, repo, idGen, logger)

	txn, err := repo.GetTransaction(ctx, "txn-1")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionDebited, txn.Status)

	acct, _ := repo.GetAccount(ctx, "A")
	assert.Equal(t, int64(800), acct.Balance)

	acctB, _ := repo.GetAccount(ctx, "B")
	assert.Equal(t, int64(0), acctB.Balance)
}

func TestProcessPendingTransactions_InsufficientFunds(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 100, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionPending,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessPendingTransactions(ctx, repo, idGen, logger)

	txn, err := repo.GetTransaction(ctx, "txn-1")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionFailed, txn.Status)

	acct, _ := repo.GetAccount(ctx, "A")
	assert.Equal(t, int64(100), acct.Balance)
}

func TestProcessPendingTransactions_NoTransaction(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue

	ProcessPendingTransactions(ctx, repo, idGen, logger)
}

func TestProcessPendingTransactions_SourceNotFound(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue

	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionPending,
		FromAccount: "NONEXIST", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessPendingTransactions(ctx, repo, idGen, logger)

	txn, err := repo.GetTransaction(ctx, "txn-1")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionFailed, txn.Status)
}

func TestDebitWorker_ExitsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		DebitWorker(ctx, nil, nil, nil)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("DebitWorker did not exit after context cancel")
	}
}

func TestProcessPendingTransactions_IdempotentTx(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionPending,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessPendingTransactions(ctx, repo, idGen, logger)
	ProcessPendingTransactions(ctx, repo, idGen, logger)

	txn, _ := repo.GetTransaction(ctx, "txn-1")
	assert.Equal(t, domain.TransactionDebited, txn.Status)

	acct, _ := repo.GetAccount(ctx, "A")
	assert.Equal(t, int64(800), acct.Balance)
}
