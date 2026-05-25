package sql

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"doublestar/financial/internal/financial/core/port"
	sqlitelib "modernc.org/sqlite/lib"
)

const timeLayout = "2006-01-02T15:04:05Z"

func isConstraintError(code int) bool {
	return code == sqlitelib.SQLITE_CONSTRAINT_PRIMARYKEY ||
		code == sqlitelib.SQLITE_CONSTRAINT_UNIQUE
}

func parseTime(s string) time.Time {
	t, err := time.Parse(timeLayout, s)
	if err != nil {
		slog.Warn("failed to parse time", "value", s, "error", err)
	}
	return t
}

type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type Repo struct {
	db DBTX
}

func New(db *sql.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) WithTx(ctx context.Context, fn func(port.Repository) error) error {
	db, ok := r.db.(*sql.DB)
	if !ok {
		return errors.New("already in a transaction")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	txRepo := &Repo{db: tx}
	if err := fn(txRepo); err != nil {
		return err
	}
	return tx.Commit()
}
