package service

import (
	"context"
	"time"

	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
)

func (s *Service) CreateTransfer(ctx context.Context, from, to string, amount int64) (*domain.Transaction, error) {
	if from == to {
		return nil, domain.ErrSelfTransfer
	}
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	txID := infra.GenerateSagaID(from, to, amount)

	existing, err := s.repo.GetTransaction(ctx, txID)
	if err == nil {
		return existing, nil
	}

	now := time.Now().UTC()
	tx := &domain.Transaction{
		ID:          txID,
		Status:      domain.TransactionPending,
		FromAccount: from,
		ToAccount:   to,
		Amount:      amount,
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		if err == domain.ErrTransactionAlreadyExists {
			existing, err := s.repo.GetTransaction(ctx, txID)
			if err != nil {
				return nil, err
			}
			return existing, nil
		}
		return nil, err
	}

	return tx, nil
}
