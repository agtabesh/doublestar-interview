package infra

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func NewSQLiteDB() (*sql.DB, func(), error) {
	db, err := sql.Open("sqlite", "file:financial?mode=memory&cache=shared&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, nil, fmt.Errorf("open sqlite: %w", err)
	}

	if err := createTables(db); err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("create tables: %w", err)
	}

	return db, func() { db.Close() }, nil
}

func createTables(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS accounts (
			id TEXT NOT NULL PRIMARY KEY,
			balance INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'ACTIVE',
			currency TEXT NOT NULL DEFAULT 'USD',
			version INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
			updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
			CHECK(balance >= 0)
		)`,
		`CREATE TABLE IF NOT EXISTS transactions (
			id TEXT NOT NULL PRIMARY KEY,
			status TEXT NOT NULL DEFAULT 'PENDING',
			from_account TEXT NOT NULL,
			to_account TEXT NOT NULL,
			amount INTEGER NOT NULL,
			version INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
			updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tx_status ON transactions(status)`,
		`CREATE TABLE IF NOT EXISTS transaction_entries (
			id TEXT NOT NULL PRIMARY KEY,
			idempotent_key TEXT NOT NULL,
			account_id TEXT NOT NULL,
			amount INTEGER NOT NULL,
			type TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'COMPLETED',
			created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
			version INTEGER NOT NULL DEFAULT 1,
			FOREIGN KEY (account_id) REFERENCES accounts(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_te_account ON transaction_entries(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_te_key ON transaction_entries(idempotent_key)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_te_idempotent ON transaction_entries(idempotent_key, account_id, type)`,
		`CREATE TABLE IF NOT EXISTS ledger (
			id TEXT NOT NULL PRIMARY KEY,
			transaction_id TEXT NOT NULL,
			from_account TEXT NOT NULL,
			to_account TEXT NOT NULL,
			amount INTEGER NOT NULL,
			created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ledger_txn ON ledger(transaction_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ledger_from ON ledger(from_account)`,
		`CREATE INDEX IF NOT EXISTS idx_ledger_to ON ledger(to_account)`,
		`CREATE INDEX IF NOT EXISTS idx_ledger_created ON ledger(created_at)`,
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("exec %q: %w", stmt[:60], err)
		}
	}
	return nil
}
