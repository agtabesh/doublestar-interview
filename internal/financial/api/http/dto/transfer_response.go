package dto

import (
	"time"

	"doublestar/financial/internal/financial/core/domain"
)

type TransferResponse struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

func (r *TransferResponse) FromDomain(s *domain.Transaction) {
	r.TransactionID = s.ID
	r.Status = string(s.Status)
	r.CreatedAt = s.CreatedAt.Format(time.RFC3339)
}
