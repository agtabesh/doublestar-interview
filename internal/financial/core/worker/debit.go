package worker

import (
	"context"
	"time"

	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
	financialport "doublestar/financial/internal/financial/core/port"
)

func DebitWorker(ctx context.Context, repo financialport.Repository, idGen infra.IDGen, logger infra.Logger) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ProcessPendingTransactions(ctx, repo, idGen, logger)
		}
	}
}

func ProcessPendingTransactions(ctx context.Context, repo financialport.Repository, idGen infra.IDGen, logger infra.Logger) {
	var txnID string
	err := repo.WithTx(ctx, func(tx financialport.Repository) error {
		txn, err := tx.ClaimNextTransaction(ctx, domain.TransactionPending, domain.TransactionDebited)
		if err != nil {
			return err
		}
		if txn == nil {
			return nil
		}
		txnID = txn.ID

		acct, err := tx.GetAccount(ctx, txn.FromAccount)
		if err != nil {
			if err == domain.ErrAccountNotFound {
				return tx.UpdateTransactionStatus(ctx, txn.ID, domain.TransactionFailed, txn.Version)
			}
			return err
		}

		if acct.Balance < txn.Amount {
			return tx.UpdateTransactionStatus(ctx, txn.ID, domain.TransactionFailed, txn.Version)
		}

		entryID := idGen.New()
		err = tx.CreateTransactionEntry(ctx, &domain.TransactionEntry{
			ID:            entryID,
			IdempotentKey: txn.ID,
			AccountID:     txn.FromAccount,
			Amount:        txn.Amount,
			Type:          domain.EntryDebit,
		})
		if err != nil {
			return err
		}

		if err := tx.UpdateAccountBalance(ctx, txn.FromAccount, -txn.Amount, acct.Version); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		logger.ErrorContext(ctx, "debit worker error",
			"error", err,
			"transaction_id", txnID,
			"step", "PENDING->DEBITED",
		)
	}
}
