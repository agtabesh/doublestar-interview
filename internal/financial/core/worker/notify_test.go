package worker

import (
	"context"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessRecordedTransactions_Success(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue
	_ = idGen

	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionRecorded,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessRecordedTransactions(ctx, repo, logger)

	txn, err := repo.GetTransaction(ctx, "txn-1")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionDone, txn.Status)
}

func TestProcessRecordedTransactions_NoTransaction(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue
	_ = idGen

	ProcessRecordedTransactions(ctx, repo, logger)

	_, err := repo.GetTransaction(ctx, "nonexistent")
	assert.ErrorIs(t, err, domain.ErrTransactionNotFound)
}

func TestNotifyWorker_ExitsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		NotifyWorker(ctx, nil, nil)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("NotifyWorker did not exit after context cancel")
	}
}

func TestProcessRecordedTransactions_Idempotent(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)
	_, _ = notifier, queue
	_ = idGen

	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionRecorded,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessRecordedTransactions(ctx, repo, logger)
	ProcessRecordedTransactions(ctx, repo, logger)

	txn, _ := repo.GetTransaction(ctx, "txn-1")
	assert.Equal(t, domain.TransactionDone, txn.Status)
}
