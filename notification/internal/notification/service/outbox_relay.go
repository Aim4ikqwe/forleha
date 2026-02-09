package service

import (
	"context"
	"fmt"
	"log/slog"
	"notification/internal/notification/models"
	"time"

	"github.com/google/uuid"
)

type OutboxRelayer interface {
	GetPendingOutbox(ctx context.Context, limit int) ([]models.NotificationOutboxItem, error)
	Create(ctx context.Context, notification *models.Notification) error
	MarkOutboxSent(ctx context.Context, id uuid.UUID) error
	MarkOutboxRetry(ctx context.Context, id uuid.UUID, lastErr string) error
}

type OutboxRelay struct {
	providers     map[string]NotificationProvider
	outboxRelayer OutboxRelayer
}

func NewOutboxRelay(outboxRelayer OutboxRelayer, providers map[string]NotificationProvider) *OutboxRelay {
	return &OutboxRelay{outboxRelayer: outboxRelayer, providers: providers}
}

func (o *OutboxRelay) ProcessOutbox(ctx context.Context) error {
	items, err := o.outboxRelayer.GetPendingOutbox(ctx, 10)
	if err != nil {
		return err
	}

	for _, item := range items {
		if item.UserID == uuid.Nil {
			err := fmt.Errorf("missing user_id for event %s", item.EventID)
			if retryErr := o.outboxRelayer.MarkOutboxRetry(ctx, item.ID, err.Error()); retryErr != nil {
				slog.Error("failed to mark outbox retry", "outbox_id", item.ID, "error", retryErr.Error())
			}
			slog.Error("invalid outbox item", "outbox_id", item.ID, "error", err.Error())
			continue
		}

		provider, ok := o.providers[item.NotificationType]
		if !ok {
			err := fmt.Errorf("provider not found: %s", item.NotificationType)
			if retryErr := o.outboxRelayer.MarkOutboxRetry(ctx, item.ID, err.Error()); retryErr != nil {
				slog.Error("failed to mark outbox retry", "outbox_id", item.ID, "error", retryErr.Error())
			}
			slog.Error("notification provider not found", "notification_type", item.NotificationType)
			continue
		}

		if err := provider.Send(ctx, item.Recipient, item.MessageSubject, item.Body); err != nil {
			if retryErr := o.outboxRelayer.MarkOutboxRetry(ctx, item.ID, err.Error()); retryErr != nil {
				slog.Error("failed to mark outbox retry", "outbox_id", item.ID, "error", retryErr.Error())
			}
			slog.Error("failed to send notification from outbox", "outbox_id", item.ID, "error", err.Error())
			continue
		}

		now := time.Now()
		if err := o.outboxRelayer.Create(ctx, &models.Notification{
			ID:        item.EventID,
			UserID:    item.UserID,
			Type:      item.NotificationType,
			Subject:   item.MessageSubject,
			Body:      item.Body,
			Status:    "sent",
			SentAt:    now,
			CreatedAt: now,
		}); err != nil {
			if retryErr := o.outboxRelayer.MarkOutboxRetry(ctx, item.ID, err.Error()); retryErr != nil {
				slog.Error("failed to mark outbox retry", "outbox_id", item.ID, "error", retryErr.Error())
			}
			slog.Error("failed to persist notification history", "outbox_id", item.ID, "error", err.Error())
			continue
		}

		if err := o.outboxRelayer.MarkOutboxSent(ctx, item.ID); err != nil {
			return err
		}
	}
	return nil
}

func (o *OutboxRelay) Start(ctx context.Context) error {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := o.ProcessOutbox(ctx); err != nil {
				slog.Error("outbox relay iteration failed", "error", err.Error())
			}
		}
	}
}
