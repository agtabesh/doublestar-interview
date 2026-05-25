package service

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
)

func (s *Service) GetAccount(ctx context.Context, id string) (*domain.Account, error) {
	return s.repo.GetAccount(ctx, id)
}
