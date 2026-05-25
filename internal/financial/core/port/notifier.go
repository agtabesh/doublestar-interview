package port

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
)

type Notifier interface {
	Send(ctx context.Context, n *domain.Notification) error
}
