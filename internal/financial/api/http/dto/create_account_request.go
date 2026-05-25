package dto

import "doublestar/financial/internal/financial/core/domain"

type CreateAccountRequest struct {
	ID       string `json:"id"`
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
}

func (r *CreateAccountRequest) ToDomain() *domain.Account {
	currency := r.Currency
	if currency == "" {
		currency = "USD"
	}
	return &domain.Account{
		ID:       r.ID,
		Balance:  r.Balance,
		Currency: currency,
		Status:   "ACTIVE",
	}
}
