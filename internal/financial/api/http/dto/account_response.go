package dto

import "doublestar/financial/internal/financial/core/domain"

type AccountResponse struct {
	ID       string `json:"id"`
	Balance  int64  `json:"balance"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

func (r *AccountResponse) FromDomain(a *domain.Account) {
	r.ID = a.ID
	r.Balance = a.Balance
	r.Currency = a.Currency
	r.Status = a.Status
}
