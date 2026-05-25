package service

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
)

func (s *Service) GetTransaction(ctx context.Context, id string) (*domain.Transaction, error) {
	return s.repo.GetTransaction(ctx, id)
}
