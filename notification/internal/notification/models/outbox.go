package models

import "github.com/google/uuid"

type NotificationOutboxItem struct {
	ID               uuid.UUID
	EventID          uuid.UUID
	UserID           uuid.UUID
	NotificationType string
	Recipient        string
	MessageSubject   string
	Body             string
	RetryCount       int
}
