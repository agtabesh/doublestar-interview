package port

import (
	"context"
	"time"

	"doublestar/financial/internal/financial/core/domain"
)

type LedgerFilter struct {
	TransactionID string
	AccountID     string
	From          *time.Time
	To            *time.Time
	Limit         int
}

type AccountRepo interface {
	CreateAccount(ctx context.Context, account *domain.Account) error
	GetAccount(ctx context.Context, id string) (*domain.Account, error)
	UpdateAccountBalance(ctx context.Context, id string, delta int64, expectedVersion int64) error
}

type TransactionRepo interface {
	CreateTransaction(ctx context.Context, tx *domain.Transaction) error
	GetTransaction(ctx context.Context, id string) (*domain.Transaction, error)
	ClaimNextTransaction(ctx context.Context, fromStatus, toStatus domain.TransactionStatus) (*domain.Transaction, error)
	UpdateTransactionStatus(ctx context.Context, id string, status domain.TransactionStatus, version int64) error
	CreateTransactionEntry(ctx context.Context, entry *domain.TransactionEntry) error
}

type LedgerRepo interface {
	CreateLedgerEntry(ctx context.Context, entry *domain.LedgerEntry) error
	GetLedgerEntries(ctx context.Context, filter LedgerFilter) ([]domain.LedgerEntry, error)
}

type Repository interface {
	AccountRepo
	TransactionRepo
	LedgerRepo
	WithTx(ctx context.Context, fn func(Repository) error) error
}
