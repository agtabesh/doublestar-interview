package dto

import (
	"time"

	"doublestar/financial/internal/financial/core/domain"
)

type TransactionResponse struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	FromAccount string `json:"from_account"`
	ToAccount   string `json:"to_account"`
	Amount      int64  `json:"amount"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (r *TransactionResponse) FromDomain(s *domain.Transaction) {
	r.ID = s.ID
	r.Status = string(s.Status)
	r.FromAccount = s.FromAccount
	r.ToAccount = s.ToAccount
	r.Amount = s.Amount
	r.CreatedAt = s.CreatedAt.Format(time.RFC3339)
	r.UpdatedAt = s.UpdatedAt.Format(time.RFC3339)
}
