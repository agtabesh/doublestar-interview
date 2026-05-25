package channel

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/pkg/breaker"
)

type Queue struct {
	ch      chan domain.TransferEvent
	breaker *breaker.CircuitBreaker[struct{}]
}

func NewQueue(bufferSize int) *Queue {
	return &Queue{
		ch:      make(chan domain.TransferEvent, bufferSize),
		breaker: breaker.New[struct{}]("queue"),
	}
}

func (q *Queue) Publish(ctx context.Context, event domain.TransferEvent) error {
	_, err := q.breaker.Execute(func() (struct{}, error) {
		select {
		case q.ch <- event:
			return struct{}{}, nil
		case <-ctx.Done():
			return struct{}{}, ctx.Err()
		}
	})
	return err
}

func (q *Queue) Subscribe() <-chan domain.TransferEvent {
	return q.ch
}
