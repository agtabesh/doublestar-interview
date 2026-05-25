package dto

import (
	"time"

	"doublestar/financial/internal/financial/core/domain"
)

type LedgerEntryResponse struct {
	ID            string `json:"id"`
	TransactionID string `json:"transaction_id"`
	FromAccount   string `json:"from_account"`
	ToAccount     string `json:"to_account"`
	Amount        int64  `json:"amount"`
	CreatedAt     string `json:"created_at"`
}

type LedgerListResponse struct {
	Entries []LedgerEntryResponse `json:"entries"`
}

func (r *LedgerEntryResponse) FromDomain(e *domain.LedgerEntry) {
	r.ID = e.ID
	r.TransactionID = e.TransactionID
	r.FromAccount = e.FromAccount
	r.ToAccount = e.ToAccount
	r.Amount = e.Amount
	r.CreatedAt = e.CreatedAt.Format(time.RFC3339)
}
