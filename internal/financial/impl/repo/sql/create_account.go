package sql

import (
	"context"
	"errors"

	"doublestar/financial/internal/financial/core/domain"

	"modernc.org/sqlite"
)

func (r *Repo) CreateAccount(ctx context.Context, account *domain.Account) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO accounts (id, balance, currency, status, version) VALUES (?, ?, ?, ?, 1)`,
		account.ID, account.Balance, account.Currency, "ACTIVE")
	if err != nil {
		var se *sqlite.Error
		if errors.As(err, &se) && isConstraintError(se.Code()) {
			return domain.ErrDuplicateAccount
		}
		return err
	}
	return nil
}
