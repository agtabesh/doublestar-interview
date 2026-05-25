package sql

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
)

func (r *Repo) CreateLedgerEntry(ctx context.Context, entry *domain.LedgerEntry) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO ledger (id, transaction_id, from_account, to_account, amount)
		 VALUES (?, ?, ?, ?, ?)`,
		entry.ID, entry.TransactionID, entry.FromAccount, entry.ToAccount, entry.Amount)
	return err
}
