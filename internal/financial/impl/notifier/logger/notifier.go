package logger

import (
	"context"

	"doublestar/financial/infra"
	"doublestar/financial/internal/financial/core/domain"
	"doublestar/financial/pkg/breaker"
)

type Notifier struct {
	logger  infra.Logger
	breaker *breaker.CircuitBreaker[struct{}]
}

func New(logger infra.Logger) *Notifier {
	return &Notifier{
		logger:  logger,
		breaker: breaker.New[struct{}]("notifier"),
	}
}

func (n *Notifier) Send(ctx context.Context, notif *domain.Notification) error {
	_, err := n.breaker.Execute(func() (struct{}, error) {
		args := make([]any, 0, len(notif.Metadata)*2+6)
		args = append(args,
			"notification_id", notif.ID,
			"type", notif.Type,
			"subject", notif.Subject,
		)
		for k, v := range notif.Metadata {
			args = append(args, k, v)
		}
		n.logger.InfoContext(ctx, notif.Body, args...)
		return struct{}{}, nil
	})
	return err
}
