package repository

import (
	"context"
	"forleha/internal/notification/models"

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
			notification.Id,
			notification.UserId,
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
