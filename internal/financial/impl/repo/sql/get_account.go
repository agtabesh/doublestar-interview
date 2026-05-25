package sql

import (
	"context"
	"database/sql"

	"doublestar/financial/internal/financial/core/domain"
)

func (r *Repo) GetAccount(ctx context.Context, id string) (*domain.Account, error) {
	var a domain.Account
	var createdAt, updatedAt string
	err := r.db.QueryRowContext(ctx,
		`SELECT id, balance, currency, status, version, created_at, updated_at
		 FROM accounts WHERE id = ?`, id).Scan(&a.ID, &a.Balance, &a.Currency, &a.Status, &a.Version, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	parseTime(createdAt)
	parseTime(updatedAt)
	return &a, nil
}
