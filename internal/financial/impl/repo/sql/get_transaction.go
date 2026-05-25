package sql

import (
	"context"
	"database/sql"

	"doublestar/financial/internal/financial/core/domain"
)

func (r *Repo) GetTransaction(ctx context.Context, id string) (*domain.Transaction, error) {
	var s domain.Transaction
	var createdAt, updatedAt string
	err := r.db.QueryRowContext(ctx,
		`SELECT id, status, from_account, to_account, amount, version, created_at, updated_at
		 FROM transactions WHERE id = ?`, id).Scan(
		&s.ID, &s.Status, &s.FromAccount, &s.ToAccount, &s.Amount, &s.Version, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrTransactionNotFound
	}
	if err != nil {
		return nil, err
	}
	s.CreatedAt = parseTime(createdAt)
	s.UpdatedAt = parseTime(updatedAt)
	return &s, nil
}
