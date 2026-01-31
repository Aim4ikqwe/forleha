package auth

import (
	"context"
	"log/slog"
	"time"

	"auth/internal/auth/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type OutboxRelay struct {
	db *pgx.Conn
	outboxRepository OutboxRepository
	messageSender MessageSender
	log *slog.Logger
}

func NewOutboxRelay(db *pgx.Conn, outboxRepository OutboxRepository, messageSender MessageSender, log *slog.Logger) *OutboxRelay {
	return &OutboxRelay{db: db, outboxRepository: outboxRepository, messageSender: messageSender, log: log}
}
type OutboxRepository interface {
	GetPending(ctx context.Context, tx pgx.Tx, limit int) ([]models.Outbox, error)
	MarkProcessed(ctx context.Context, tx pgx.Tx, id uuid.UUID) error
	IncrementRetryCount(ctx context.Context, tx pgx.Tx, id uuid.UUID) error
}

func (o *OutboxRelay) ProcessMessages(ctx context.Context) error {
	tx, err := o.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	outboxMessages, err := o.outboxRepository.GetPending(ctx, tx, 10)
	if err != nil {
		return err
	}
	for _, outboxMessage := range outboxMessages {
		if err := o.messageSender.SendMessage(outboxMessage.Topic, []byte(outboxMessage.Payload)); err != nil {
			if err := o.outboxRepository.IncrementRetryCount(ctx, tx, outboxMessage.Id); err != nil {
				return err
			}
			continue
		}
		if err := o.outboxRepository.MarkProcessed(ctx, tx, outboxMessage.Id); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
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
			if err := o.ProcessMessages(ctx); err != nil {
				o.log.Error("Failed to process outbox messages", "error", err.Error())
			}
		}
	}
}
