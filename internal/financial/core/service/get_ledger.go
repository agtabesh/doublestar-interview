package service

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/internal/financial/core/port"
)

func (s *Service) GetLedgerEntries(ctx context.Context, filter port.LedgerFilter) ([]domain.LedgerEntry, error) {
	return s.repo.GetLedgerEntries(ctx, filter)
}
