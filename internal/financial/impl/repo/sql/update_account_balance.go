package sql

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
)

func (r *Repo) UpdateAccountBalance(ctx context.Context, id string, delta int64, expectedVersion int64) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE accounts SET balance = balance + ?, version = version + 1, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		 WHERE id = ? AND version = ?`,
		delta, id, expectedVersion)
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
