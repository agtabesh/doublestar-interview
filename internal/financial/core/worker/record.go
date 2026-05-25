package worker

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
	financialport "doublestar/financial/internal/financial/core/port"
)

func RecordWorker(ctx context.Context, repo financialport.Repository, idGen infra.IDGen, notifier financialport.Notifier, queue financialport.Queue, logger infra.Logger) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ProcessCreditedTransactions(ctx, repo, idGen, notifier, queue, logger)
		}
	}
}

func ProcessCreditedTransactions(ctx context.Context, repo financialport.Repository, idGen infra.IDGen, notifier financialport.Notifier, queue financialport.Queue, logger infra.Logger) {
	var txnID string
	err := repo.WithTx(ctx, func(tx financialport.Repository) error {
		txn, err := tx.ClaimNextTransaction(ctx, domain.TransactionCredited, domain.TransactionRecorded)
		if err != nil {
			return err
		}
		if txn == nil {
			return nil
		}
		txnID = txn.ID

		if err := notifier.Send(ctx, &domain.Notification{
			ID:      idGen.New(),
			Type:    "transfer.completed",
			Subject: "Transfer Completed",
			Body:    fmt.Sprintf("transfer of $%d from %s to %s completed", txn.Amount, txn.FromAccount, txn.ToAccount),
			Metadata: map[string]string{
				"transaction_id": txn.ID,
				"from_account":   txn.FromAccount,
				"to_account":     txn.ToAccount,
				"amount":         strconv.FormatInt(txn.Amount, 10),
			},
			CreatedAt: time.Now().UTC(),
		}); err != nil {
			logger.ErrorContext(ctx, "failed to send notification",
				"error", err,
				"transaction_id", txn.ID,
			)
		}

		if err := queue.Publish(ctx, domain.TransferEvent{
			TransactionID: txn.ID,
			FromAccount:   txn.FromAccount,
			ToAccount:     txn.ToAccount,
			Amount:        txn.Amount,
			Status:        "COMPLETED",
		}); err != nil {
			return err
		}

		if err := tx.CreateLedgerEntry(ctx, &domain.LedgerEntry{
			ID:            idGen.New(),
			TransactionID: txn.ID,
			FromAccount:   txn.FromAccount,
			ToAccount:     txn.ToAccount,
			Amount:        txn.Amount,
			CreatedAt:     time.Now().UTC(),
		}); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		logger.ErrorContext(ctx, "record worker error",
			"error", err,
			"transaction_id", txnID,
			"step", "CREDITED->RECORDED",
		)
	}
}
