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
func (r *NotificationRepository)Create(ctx context.Context, notification *models.Notification)error{
		query := `INSERT INTO notifications (id, user_id, type, subject, body, status, sent_at, created_at) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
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
