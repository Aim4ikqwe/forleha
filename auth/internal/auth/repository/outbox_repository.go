package repository

import (
	"auth/internal/auth/models"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type OutboxRepository struct {
	db *pgx.Conn
}
func NewOutboxRepository(db *pgx.Conn) *OutboxRepository {
	return &OutboxRepository{db: db}
}
func (o *OutboxRepository) Insert(ctx context.Context, tx pgx.Tx, topic string, payload string) error {
	query := "INSERT INTO outbox (topic, payload, status_of, created_at) VALUES ($1, $2, $3, $4)"
	_, err := tx.Exec(ctx, query, topic, payload, "pending", time.Now())
	if err != nil {
		return err
	}
	return nil	
}
func (o *OutboxRepository) GetPending(ctx context.Context, tx pgx.Tx, limit int) ([]models.Outbox, error) {
	query := `
		SELECT id, topic, payload, status_of, created_at, retry_count
		FROM outbox 
		WHERE status_of = 'pending' AND retry_count < 5
		ORDER BY created_at 
		LIMIT $1 
		FOR UPDATE SKIP LOCKED`
	rows, err := tx.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.Outbox
	for rows.Next() {
		var item models.Outbox
		err := rows.Scan(
			&item.Id,
			&item.Topic,
			&item.Payload,
			&item.Status,
			&item.CreatedAt,
			&item.RetryCount,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
func (o *OutboxRepository) MarkProcessed(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	query := "UPDATE outbox SET status_of = 'processed' WHERE id = $1"
	_, err := tx.Exec(ctx, query, id)
	return err
}
func ( o *OutboxRepository) IncrementRetryCount(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	query := "UPDATE outbox SET retry_count = retry_count + 1, status_of = CASE WHEN retry_count + 1 >= 5 THEN 'failed' ELSE 'pending' END WHERE id = $1"
	_, err := tx.Exec(ctx, query, id)
	return err
}