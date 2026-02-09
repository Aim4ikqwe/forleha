package dto

import "github.com/google/uuid"

type UserRegisteredParams struct {
    UserID     uuid.UUID `json:"user_id"`
    Email      string `json:"email"`
    FullName   string `json:"full_name"`
    ResetToken string `json:"reset_token"` 
    EventID    uuid.UUID `json:"event_id"`
}
type NotificationParams struct {
	UserID  uuid.UUID `json:"user_id"`
	Type    string    `json:"type"`
	Subject string    `json:"subject"`
	Body    string    `json:"body"`
    EventID uuid.UUID `json:"event_id"`
}
