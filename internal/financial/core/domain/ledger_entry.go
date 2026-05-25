package domain

import "time"

type LedgerEntry struct {
	ID            string
	TransactionID string
	FromAccount   string
	ToAccount     string
	Amount        int64
	CreatedAt     time.Time
}
