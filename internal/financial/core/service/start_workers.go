package service

import (
	"context"

	"doublestar/financial/internal/financial/core/worker"
	"golang.org/x/sync/errgroup"
)

func (s *Service) StartWorkers(ctx context.Context) *errgroup.Group {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		worker.DebitWorker(ctx, s.repo, s.idGen, s.logger)
		return nil
	})

	g.Go(func() error {
		worker.CreditWorker(ctx, s.repo, s.idGen, s.logger)
		return nil
	})

	g.Go(func() error {
		worker.RecordWorker(ctx, s.repo, s.idGen, s.notifier, s.queue, s.logger)
		return nil
	})

	g.Go(func() error {
		worker.NotifyWorker(ctx, s.repo, s.logger)
		return nil
	})

	return g
}
