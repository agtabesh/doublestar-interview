package service

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/internal/financial/core/worker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func drainPending(ctx context.Context, srv *Service, count int) {
	for i := 0; i < count; i++ {
		worker.ProcessPendingTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	}
}

func drainDebited(ctx context.Context, srv *Service, count int) {
	for i := 0; i < count; i++ {
		worker.ProcessDebitedTransactions(ctx, srv.repo, srv.idGen, srv.logger)
	}
}

func drainCredited(ctx context.Context, srv *Service, count int) {
	for i := 0; i < count; i++ {
		worker.ProcessCreditedTransactions(ctx, srv.repo, srv.idGen, srv.notifier, srv.queue, srv.logger)
	}
}

func drainRecorded(ctx context.Context, srv *Service, count int) {
	for i := 0; i < count; i++ {
		worker.ProcessRecordedTransactions(ctx, srv.repo, srv.logger)
	}
}

func processAll(ctx context.Context, srv *Service, sagaCount int) {
	drainPending(ctx, srv, sagaCount*3)
	drainDebited(ctx, srv, sagaCount*3)
	drainCredited(ctx, srv, sagaCount*3)
	drainRecorded(ctx, srv, sagaCount*3)
}

func TestMultipleTransfers(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_ = srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 10000, Currency: "USD", Status: "ACTIVE"})

	for i := 0; i < 10; i++ {
		bid := fmt.Sprintf("B%d", i)
		_ = srv.CreateAccount(ctx, &domain.Account{ID: bid, Balance: 0, Currency: "USD", Status: "ACTIVE"})
	}

	for i := 0; i < 10; i++ {
		bid := fmt.Sprintf("B%d", i)
		_, err := srv.CreateTransfer(ctx, "A", bid, 100)
		require.NoError(t, err)
	}

	processAll(ctx, srv, 10)

	acctA, _ := srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(9000), acctA.Balance)

	for i := 0; i < 10; i++ {
		bid := fmt.Sprintf("B%d", i)
		acct, _ := srv.GetAccount(ctx, bid)
		assert.Equal(t, int64(100), acct.Balance)
	}
}

func TestConcurrentDebitWorkers(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_ = srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 10000, Currency: "USD", Status: "ACTIVE"})

	for i := 0; i < 10; i++ {
		bid := fmt.Sprintf("B%d", i)
		_ = srv.CreateAccount(ctx, &domain.Account{ID: bid, Balance: 0, Currency: "USD", Status: "ACTIVE"})
		_, _ = srv.CreateTransfer(ctx, "A", bid, 100)
	}

	drainPending(ctx, srv, 30)

	acctA, _ := srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(9000), acctA.Balance)
}

func TestConcurrentDebitWorkersGoroutines(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_ = srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 10000, Currency: "USD", Status: "ACTIVE"})

	for i := 0; i < 10; i++ {
		bid := fmt.Sprintf("B%d", i)
		_ = srv.CreateAccount(ctx, &domain.Account{ID: bid, Balance: 0, Currency: "USD", Status: "ACTIVE"})
		_, _ = srv.CreateTransfer(ctx, "A", bid, 100)
	}

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				worker.ProcessPendingTransactions(ctx, srv.repo, srv.idGen, srv.logger)
			}
		}()
	}
	wg.Wait()

	drainPending(ctx, srv, 20)

	acctA, _ := srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(9000), acctA.Balance)
}

func TestConcurrentCreditWorkers(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_ = srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 10000, Currency: "USD", Status: "ACTIVE"})

	for i := 0; i < 10; i++ {
		bid := fmt.Sprintf("B%d", i)
		_ = srv.CreateAccount(ctx, &domain.Account{ID: bid, Balance: 0, Currency: "USD", Status: "ACTIVE"})
		_, _ = srv.CreateTransfer(ctx, "A", bid, 100)
	}

	drainPending(ctx, srv, 30)

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				worker.ProcessDebitedTransactions(ctx, srv.repo, srv.idGen, srv.logger)
			}
		}()
	}
	wg.Wait()

	drainDebited(ctx, srv, 20)

	acctA, _ := srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(9000), acctA.Balance)
}

func TestConcurrentFullLifecycle(t *testing.T) {
	ctx, srv := setupServiceWithCtx(t)
	_ = srv.CreateAccount(ctx, &domain.Account{ID: "A", Balance: 10000, Currency: "USD", Status: "ACTIVE"})

	for i := 0; i < 10; i++ {
		bid := fmt.Sprintf("B%d", i)
		_ = srv.CreateAccount(ctx, &domain.Account{ID: bid, Balance: 0, Currency: "USD", Status: "ACTIVE"})
		_, err := srv.CreateTransfer(ctx, "A", bid, 100)
		require.NoError(t, err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				worker.ProcessPendingTransactions(ctx, srv.repo, srv.idGen, srv.logger)
				worker.ProcessDebitedTransactions(ctx, srv.repo, srv.idGen, srv.logger)
				worker.ProcessCreditedTransactions(ctx, srv.repo, srv.idGen, srv.notifier, srv.queue, srv.logger)
				worker.ProcessRecordedTransactions(ctx, srv.repo, srv.logger)
			}
		}()
	}
	wg.Wait()

	processAll(ctx, srv, 10)

	acctA, _ := srv.GetAccount(ctx, "A")
	assert.Equal(t, int64(9000), acctA.Balance)
}
