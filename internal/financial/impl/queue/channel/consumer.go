package channel

import (
	"context"

	"doublestar/financial/infra"
)

type Consumer struct {
	queue  *Queue
	logger infra.Logger
}

func NewConsumer(queue *Queue, logger infra.Logger) *Consumer {
	return &Consumer{queue: queue, logger: logger}
}

func (c *Consumer) Start(ctx context.Context) {
	ch := c.queue.Subscribe()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				c.logger.ErrorContext(ctx, "queue consumer panicked", "recover", r)
			}
		}()
		for {
			select {
			case <-ctx.Done():
				return
			case event := <-ch:
				c.logger.InfoContext(ctx, "transfer completed",
					"transaction_id", event.TransactionID,
					"from", event.FromAccount,
					"to", event.ToAccount,
					"amount", event.Amount,
					"status", event.Status,
				)
			}
		}
	}()
}
