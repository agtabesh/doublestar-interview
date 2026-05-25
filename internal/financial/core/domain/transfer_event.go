package domain

type TransferEvent struct {
	TransactionID string
	FromAccount   string
	ToAccount     string
	Amount        int64
	Status        string
}
