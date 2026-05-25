package sql

import (
	"context"
	"database/sql"

	"doublestar/financial/internal/financial/core/domain"
)

func (r *Repo) ClaimNextTransaction(ctx context.Context, fromStatus, toStatus domain.TransactionStatus) (*domain.Transaction, error) {
	var id string
	err := r.db.QueryRowContext(ctx,
		`SELECT id FROM transactions WHERE status = ? ORDER BY created_at ASC LIMIT 1`,
		string(fromStatus)).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	result, err := r.db.ExecContext(ctx,
		`UPDATE transactions SET status = ?, version = version + 1, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		 WHERE id = ? AND status = ?`,
		string(toStatus), id, string(fromStatus))
	if err != nil {
		return nil, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, nil
	}

	var s domain.Transaction
	var createdAt, updatedAt string
	err = r.db.QueryRowContext(ctx,
		`SELECT id, status, from_account, to_account, amount, version, created_at, updated_at
		 FROM transactions WHERE id = ?`, id).Scan(
		&s.ID, &s.Status, &s.FromAccount, &s.ToAccount, &s.Amount, &s.Version, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	s.CreatedAt = parseTime(createdAt)
	s.UpdatedAt = parseTime(updatedAt)
	return &s, nil
}
