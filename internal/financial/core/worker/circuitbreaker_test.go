package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"doublestar/financial/internal/financial/core/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failQueue struct{}

func (f *failQueue) Publish(_ context.Context, _ domain.TransferEvent) error {
	return errors.New("circuit breaker is open")
}

type failNotifier struct{}

func (f *failNotifier) Send(_ context.Context, _ *domain.Notification) error {
	return errors.New("notifier down")
}

func TestProcessCreditedTransactions_QueueFailureRollsBack(t *testing.T) {
	ctx, repo, notifier, _, idGen, logger := setupWorkerTest(t)

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 800, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 200, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-queue-fail", Status: domain.TransactionCredited,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessCreditedTransactions(ctx, repo, idGen, notifier, &failQueue{}, logger)

	txn, err := repo.GetTransaction(ctx, "txn-queue-fail")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionCredited, txn.Status, "should stay CREDITED on queue failure")
}

func TestProcessCreditedTransactions_NotifierFailureDoesNotBlock(t *testing.T) {
	ctx, repo, _, queue, idGen, logger := setupWorkerTest(t)

	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 800, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 200, Currency: "USD", Status: "ACTIVE"}))
	require.NoError(t, repo.CreateTransaction(ctx, &domain.Transaction{
		ID: "txn-notif-fail", Status: domain.TransactionCredited,
		FromAccount: "A", ToAccount: "B", Amount: 200,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))

	ProcessCreditedTransactions(ctx, repo, idGen, &failNotifier{}, queue, logger)

	txn, err := repo.GetTransaction(ctx, "txn-notif-fail")
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionRecorded, txn.Status, "should advance despite notifier failure")
}
