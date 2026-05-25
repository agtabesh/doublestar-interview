package port

import (
	"context"

	"doublestar/financial/internal/financial/core/domain"
)

type Queue interface {
	Publish(ctx context.Context, event domain.TransferEvent) error
}
