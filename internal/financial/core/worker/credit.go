package worker

import (
	"context"
	"time"

	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
	financialport "doublestar/financial/internal/financial/core/port"
)

func CreditWorker(ctx context.Context, repo financialport.Repository, idGen infra.IDGen, logger infra.Logger) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ProcessDebitedTransactions(ctx, repo, idGen, logger)
		}
	}
}

func ProcessDebitedTransactions(ctx context.Context, repo financialport.Repository, idGen infra.IDGen, logger infra.Logger) {
	var txnID string
	err := repo.WithTx(ctx, func(tx financialport.Repository) error {
		txn, err := tx.ClaimNextTransaction(ctx, domain.TransactionDebited, domain.TransactionCredited)
		if err != nil {
			return err
		}
		if txn == nil {
			return nil
		}
		txnID = txn.ID

		acct, err := tx.GetAccount(ctx, txn.ToAccount)
		if err != nil {
			if err == domain.ErrAccountNotFound {
				return Compensate(ctx, tx, txn, idGen)
			}
			return err
		}
		if acct.Status != "ACTIVE" {
			return Compensate(ctx, tx, txn, idGen)
		}

		entryID := idGen.New()
		err = tx.CreateTransactionEntry(ctx, &domain.TransactionEntry{
			ID:            entryID,
			IdempotentKey: txn.ID,
			AccountID:     txn.ToAccount,
			Amount:        txn.Amount,
			Type:          domain.EntryCredit,
		})
		if err != nil {
			return err
		}

		if err := tx.UpdateAccountBalance(ctx, txn.ToAccount, txn.Amount, acct.Version); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		logger.ErrorContext(ctx, "credit worker error",
			"error", err,
			"transaction_id", txnID,
			"step", "DEBITED->CREDITED",
		)
	}
}

func Compensate(ctx context.Context, tx financialport.Repository, txn *domain.Transaction, idGen infra.IDGen) error {
	refEntryID := idGen.New()
	if err := tx.CreateTransactionEntry(ctx, &domain.TransactionEntry{
		ID:            refEntryID,
		IdempotentKey: txn.ID,
		AccountID:     txn.FromAccount,
		Amount:        txn.Amount,
		Type:          domain.EntryRefund,
	}); err != nil {
		return err
	}

	fromAcct, err := tx.GetAccount(ctx, txn.FromAccount)
	if err != nil {
		return err
	}

	if err := tx.UpdateAccountBalance(ctx, txn.FromAccount, txn.Amount, fromAcct.Version); err != nil {
		return err
	}

	return tx.UpdateTransactionStatus(ctx, txn.ID, domain.TransactionFailed, txn.Version)
}
