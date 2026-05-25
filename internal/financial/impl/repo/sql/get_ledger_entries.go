package sql

import (
	"context"
	"strings"

	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/internal/financial/core/port"
)

func (r *Repo) GetLedgerEntries(ctx context.Context, filter port.LedgerFilter) ([]domain.LedgerEntry, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	query := `SELECT id, transaction_id, from_account, to_account, amount, created_at FROM ledger`
	var conditions []string
	var args []any

	if filter.TransactionID != "" {
		conditions = append(conditions, "transaction_id = ?")
		args = append(args, filter.TransactionID)
	}
	if filter.AccountID != "" {
		conditions = append(conditions, "(from_account = ? OR to_account = ?)")
		args = append(args, filter.AccountID, filter.AccountID)
	}
	if filter.From != nil {
		conditions = append(conditions, "created_at >= ?")
		args = append(args, filter.From.UTC().Format(timeLayout))
	}
	if filter.To != nil {
		conditions = append(conditions, "created_at <= ?")
		args = append(args, filter.To.UTC().Format(timeLayout))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY created_at DESC"

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.LedgerEntry
	for rows.Next() {
		var e domain.LedgerEntry
		var createdAt string
		if err := rows.Scan(&e.ID, &e.TransactionID, &e.FromAccount, &e.ToAccount, &e.Amount, &createdAt); err != nil {
			return nil, err
		}
		e.CreatedAt = parseTime(createdAt)
		result = append(result, e)
	}
	return result, rows.Err()
}
