package worker

import (
	"context"
	"time"

	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
	financialport "doublestar/financial/internal/financial/core/port"
)

func NotifyWorker(ctx context.Context, repo financialport.Repository, logger infra.Logger) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ProcessRecordedTransactions(ctx, repo, logger)
		}
	}
}

func ProcessRecordedTransactions(ctx context.Context, repo financialport.Repository, logger infra.Logger) {
	var txnID string
	err := repo.WithTx(ctx, func(tx financialport.Repository) error {
		txn, err := tx.ClaimNextTransaction(ctx, domain.TransactionRecorded, domain.TransactionDone)
		if err != nil {
			return err
		}
		if txn == nil {
			return nil
		}
		txnID = txn.ID
		return nil
	})
	if err != nil {
		logger.ErrorContext(ctx, "notify worker error",
			"error", err,
			"transaction_id", txnID,
			"step", "RECORDED->DONE",
		)
	}
}
