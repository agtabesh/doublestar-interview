package worker

import (
	"context"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/internal/financial/core/port"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessCreditedTransactions_Success(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 800, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 200, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionCredited,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessCreditedTransactions(ctx, repo, idGen, notifier, queue, logger)

	txn, err := repo.GetTransaction(ctx, "txn-1")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionRecorded, txn.Status)

	entries, err := repo.GetLedgerEntries(ctx, port.LedgerFilter{TransactionID: "txn-1"})
	require.NoError(t, err)
	assert.Len(t, entries, 1)
	assert.Equal(t, int64(200), entries[0].Amount)
	assert.Equal(t, "A", entries[0].FromAccount)
	assert.Equal(t, "B", entries[0].ToAccount)

	assert.Equal(t, 1, notifier.count(), "should send one notification")
	assert.Equal(t, 1, queue.count(), "should publish one event")
}

func TestProcessCreditedTransactions_NoTransaction(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)

	ProcessCreditedTransactions(ctx, repo, idGen, notifier, queue, logger)

	assert.Equal(t, 0, notifier.count())
	assert.Equal(t, 0, queue.count())
}

func TestRecordWorker_ExitsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		RecordWorker(ctx, nil, nil, nil, nil, nil)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("RecordWorker did not exit after context cancel")
	}
}

func TestProcessCreditedTransactions_Idempotent(t *testing.T) {
	ctx, repo, notifier, queue, idGen, logger := setupWorkerTest(t)

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 800, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 200, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-1", Status: domain.TransactionCredited,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessCreditedTransactions(ctx, repo, idGen, notifier, queue, logger)
	ProcessCreditedTransactions(ctx, repo, idGen, notifier, queue, logger)

	txn, _ := repo.GetTransaction(ctx, "txn-1")
	assert.Equal(t, domain.TransactionRecorded, txn.Status)

	entries, _ := repo.GetLedgerEntries(ctx, port.LedgerFilter{TransactionID: "txn-1"})
	assert.Len(t, entries, 1)

	assert.Equal(t, 1, notifier.count(), "should send only one notification")
	assert.Equal(t, 1, queue.count(), "should publish only one event")
}
