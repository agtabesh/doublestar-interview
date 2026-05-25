package worker

import (
	"context"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"
	financialport "doublestar/financial/internal/financial/core/port"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessDebitedTransactions_Success(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 800, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionDebited,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessDebitedTransactions(ctx, repo, idGen, logger)

	txn, err := repo.GetTransaction(ctx, "txn-1")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionCredited, txn.Status)

	acctB, _ := repo.GetAccount(ctx, "B")
	assert.Equal(t, int64(200), acctB.Balance)

	acctA, _ := repo.GetAccount(ctx, "A")
	assert.Equal(t, int64(800), acctA.Balance)
}

func TestProcessDebitedTransactions_TargetNotFound(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 800, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionDebited,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessDebitedTransactions(ctx, repo, idGen, logger)

	txn, err := repo.GetTransaction(ctx, "txn-1")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionFailed, txn.Status)

	acctA, _ := repo.GetAccount(ctx, "A")
	assert.Equal(t, int64(1000), acctA.Balance, "refund restores balance")
}

func TestProcessDebitedTransactions_NoTransaction(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue

	ProcessDebitedTransactions(ctx, repo, idGen, logger)
}

func TestProcessDebitedTransactions_Idempotent(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 800, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionDebited,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessDebitedTransactions(ctx, repo, idGen, logger)
	ProcessDebitedTransactions(ctx, repo, idGen, logger)

	txn, _ := repo.GetTransaction(ctx, "txn-1")
	assert.Equal(t, domain.TransactionCredited, txn.Status)

	acctB, _ := repo.GetAccount(ctx, "B")
	assert.Equal(t, int64(200), acctB.Balance)
}

func TestCreditWorker_ExitsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		CreditWorker(ctx, nil, nil, nil)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("CreditWorker did not exit after context cancel")
	}
}

func TestCompensate(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue
	_ = logger

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 800, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionDebited,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	err := repo.WithTx(ctx, func(tx financialport.Repository) error {
		txn, err := tx.GetTransaction(ctx, "txn-1")
		require.NoError(t, err)

		return Compensate(ctx, tx, txn, idGen)
	})
	require.NoError(t, err)

	txn, _ := repo.GetTransaction(ctx, "txn-1")
	assert.Equal(t, domain.TransactionFailed, txn.Status)

	acctA, _ := repo.GetAccount(ctx, "A")
	assert.Equal(t, int64(1000), acctA.Balance, "refund restores balance")
}
