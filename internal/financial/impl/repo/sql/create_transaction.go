package sql

import (
	"context"
	"errors"

	"doublestar/financial/internal/financial/core/domain"

	"modernc.org/sqlite"
)

func (r *Repo) CreateTransaction(ctx context.Context, tx *domain.Transaction) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO transactions (id, status, from_account, to_account, amount, version)
		 VALUES (?, ?, ?, ?, ?, 1)`,
		tx.ID, string(tx.Status), tx.FromAccount, tx.ToAccount, tx.Amount)
	if err != nil {
		var se *sqlite.Error
		if errors.As(err, &se) && isConstraintError(se.Code()) {
			return domain.ErrTransactionAlreadyExists
		}
		return err
	}
	return nil
}
