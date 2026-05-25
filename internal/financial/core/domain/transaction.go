package domain

import "time"

type TransactionStatus string

const (
	TransactionPending  TransactionStatus = "PENDING"
	TransactionDebited  TransactionStatus = "DEBITED"
	TransactionCredited TransactionStatus = "CREDITED"
	TransactionRecorded TransactionStatus = "RECORDED"
	TransactionDone     TransactionStatus = "DONE"
	TransactionFailed   TransactionStatus = "FAILED"
)

type Transaction struct {
	ID          string
	Status      TransactionStatus
	FromAccount string
	ToAccount   string
	Amount      int64
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
