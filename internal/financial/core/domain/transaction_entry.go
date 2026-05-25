package domain

import "time"

type EntryType string

const (
	EntryDebit  EntryType = "DEBIT"
	EntryCredit EntryType = "CREDIT"
	EntryRefund EntryType = "REFUND"
)

type TransactionEntry struct {
	ID            string
	IdempotentKey string
	AccountID     string
	Amount        int64
	Type          EntryType
	CreatedAt     time.Time
	Version       int64
}
