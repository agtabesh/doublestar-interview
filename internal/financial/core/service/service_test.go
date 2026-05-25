package service

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
	financialport "doublestar/financial/internal/financial/core/port"
	"doublestar/financial/internal/financial/core/worker"
	sqlrepo "doublestar/financial/internal/financial/impl/repo/sql"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type noopQueue struct{}

func (n *noopQueue) Publish(_ context.Context, _ domain.TransferEvent) error {
	return nil
}

type noopNotifier struct{}

func (n *noopNotifier) Send(_ context.Context, _ *domain.Notification) error {
	return nil
}

func setupService(t *testing.T) *Service {
	t.Helper()
	db, cleanup, err := infra.NewSQLiteDB()
	require.NoError(t, err)
	t.Cleanup(cleanup)

	repo := sqlrepo.New(db)
	logger := slog.New(slog.DiscardHandler)
	notifier := &noopNotifier{}
	return New(repo, notifier, infra.NewIDGen(), logger, &noopQueue{})
}

func setupServiceWithCtx(t *testing.T) (context.Context, *Service) {
	t.Helper()
	return context.Background(), setupService(t)
}

func TestGetLedgerEntries(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_ = srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 1000, Currency: "USD", Status: "ACTIVE"})
	_ = srv.CreateAccount(ctx, &domain.Account{ID: "B", Balance: 0, Currency: "USD", Status: "ACTIVE"})

	txn, err := srv.CreateTransfer(ctx, "A", "B", 200)
	require.NoError(t, err)

	worker.ProcessPendingTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	worker.ProcessDebitedTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	worker.ProcessCreditedTransactions(ctx, srv.repo, srv.idGen, srv.notifier, srv.queue, srv.logger)
	worker.ProcessRecordedTransactions(ctx, srv.repo, srv.logger)

	entries, err := srv.GetLedgerEntries(ctx, financialport.LedgerFilter{TransactionID: txn.ID})
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, txn.ID, entries[0].TransactionID)
	assert.Equal(t, "A", entries[0].FromAccount)
	assert.Equal(t, "B", entries[0].ToAccount)
	assert.Equal(t, int64(200), entries[0].Amount)
}

func TestStartWorkers_ExitsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	srv := setupService(t)
	logger := slog.New(slog.DiscardHandler)
	srv.logger = logger

	wg := srv.StartWorkers(ctx)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	cancel()

	select {
	case <-done:
		// workers exited
	case <-time.After(2 * time.Second):
		t.Fatal("workers did not exit within 2s after context cancel")
	}
}
