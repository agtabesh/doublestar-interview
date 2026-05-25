package service

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
)

func (s *Service) CreateAccount(ctx context.Context, account *domain.Account) error {
	return s.repo.CreateAccount(ctx, account)
}
