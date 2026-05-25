package notifyservice

import (
	"context"
	"time"

	"doublestar/financial/internal/financial/core/domain"
)

func (s *Service) Send(ctx context.Context, notif *domain.Notification) error {
	if notif.ID == "" {
		notif.ID = s.idGen.New()
	}
	if notif.CreatedAt.IsZero() {
		notif.CreatedAt = time.Now()
	}
	return s.notifier.Send(ctx, notif)
}
