package sql

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
)

func (r *Repo) UpdateTransactionStatus(ctx context.Context, id string, status domain.TransactionStatus, version int64) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE transactions SET status = ?, version = version + 1, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		 WHERE id = ? AND version = ?`,
		string(status), id, version)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrOptimisticLock
	}
	return nil
}
