package sql

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
)

func (r *Repo) CreateTransactionEntry(ctx context.Context, entry *domain.TransactionEntry) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO transaction_entries (id, idempotent_key, account_id, amount, type, status, version)
		 VALUES (?, ?, ?, ?, ?, 'COMPLETED', 1)`,
		entry.ID, entry.IdempotentKey, entry.AccountID, entry.Amount, string(entry.Type))
	return err
}
