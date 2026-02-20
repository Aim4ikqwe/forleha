package repository

import (
	"context"
	"errors"
	"notification/internal/notification/models"

	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type NotificationRepository struct {
	db *pgx.Conn
}

func NewNotificationRepository(db *pgx.Conn) *NotificationRepository {
	return &NotificationRepository{db: db}
}
func (r *NotificationRepository) Create(ctx context.Context, notification *models.Notification) error {
	query := `INSERT INTO notifications (id, user_id, type, subject, body, status, sent_at, created_at) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			  ON CONFLICT (id) DO NOTHING`
	_, err := r.db.Exec(ctx, query,
		notification.ID,
		notification.UserID,
		notification.Type,
		notification.Subject,
		notification.Body,
		notification.Status,
		notification.SentAt,
		notification.CreatedAt,
	)
	if err != nil {
		return err
	}
	return nil
}
func (r *NotificationRepository) GetNotificationHistory(ctx context.Context, userID uuid.UUID, limit int32, offset int32) (notifications []models.Notification, totalCount int32, err error) {
	countQuery := `SELECT COUNT(*) FROM notifications WHERE user_id = $1`
	err = r.db.QueryRow(ctx, countQuery, userID).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("could not count notifications: %w", err)
	}
	query := `
		SELECT id, user_id, type, subject, body, status, sent_at, created_at 
		FROM notifications 
		WHERE user_id = $1 
		ORDER BY created_at DESC 
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("could not query notifications: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(
			&n.ID, &n.UserID, &n.Type, &n.Subject, &n.Body, &n.Status, &n.SentAt, &n.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("could not scan notification: %w", err)
		}
		notifications = append(notifications, n)
	}
	return notifications, totalCount, nil
}
func (r *NotificationRepository) GetNotificationStatus(ctx context.Context, notificationID uuid.UUID) (*models.Notification, error) {
	query := `
		SELECT id, user_id, type, subject, body, status, sent_at, created_at 
		FROM notifications 
		WHERE id = $1`

	var n models.Notification
	err := r.db.QueryRow(ctx, query, notificationID).Scan(
		&n.ID, &n.UserID, &n.Type, &n.Subject, &n.Body, &n.Status, &n.SentAt, &n.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("could not get notification status: %w", err)
	}
	return &n, nil
}
func (r *NotificationRepository) Health(ctx context.Context) error {
	if err := r.db.Ping(ctx); err != nil {
		return err
	}
	return nil
}
func (r *NotificationRepository) IsEventProcessed(ctx context.Context, eventID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM processed_events WHERE event_id = $1)`
	var exists bool
	if err := r.db.QueryRow(ctx, query, eventID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *NotificationRepository) MarkEventProcessed(ctx context.Context, eventID uuid.UUID) error {
	query := `INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING`
	_, err := r.db.Exec(ctx, query, eventID)
	return err
}
func (r *NotificationRepository) EnqueueNotification(ctx context.Context, eventID uuid.UUID, userID uuid.UUID, notificationType string, recipient string, messageSubject string, body string) error {
	query := `INSERT INTO notification_outbox
	
        (event_id, user_id, notification_type, recipient, message_subject, body, delivery_status)
        VALUES ($1, $2, $3, $4, $5, $6, 'pending')
        ON CONFLICT (event_id) DO NOTHING`
	_, err := r.db.Exec(ctx, query, eventID, userID, notificationType, recipient, messageSubject, body)
	return err
}

func (r *NotificationRepository) GetPendingOutbox(ctx context.Context, limit int) ([]models.NotificationOutboxItem, error) {
	query := `SELECT id, event_id, user_id, notification_type, recipient, message_subject, body, retry_count
		FROM notification_outbox
		WHERE delivery_status = 'pending' AND next_retry_at <= NOW()
		ORDER BY created_at
		LIMIT $1`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.NotificationOutboxItem
	for rows.Next() {
		var item models.NotificationOutboxItem
		if err := rows.Scan(
			&item.ID,
			&item.EventID,
			&item.UserID,
			&item.NotificationType,
			&item.Recipient,
			&item.MessageSubject,
			&item.Body,
			&item.RetryCount,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *NotificationRepository) MarkOutboxSent(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE notification_outbox
		SET delivery_status = 'sent', sent_at = NOW(), last_error = NULL
		WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *NotificationRepository) MarkOutboxRetry(ctx context.Context, id uuid.UUID, lastErr string) error {
	query := `UPDATE notification_outbox
		SET retry_count = retry_count + 1,
			last_error = $2,
			next_retry_at = NOW() + INTERVAL '30 seconds',
			delivery_status = CASE WHEN retry_count + 1 >= 5 THEN 'failed' ELSE 'pending' END
		WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, lastErr)
	return err
}
