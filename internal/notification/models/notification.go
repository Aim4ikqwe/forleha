package models

import (
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	Id        uuid.UUID
	UserId    uuid.UUID
	Type      string
	Subject   string
	Body      string
	Status    string
	SentAt    time.Time
	CreatedAt time.Time
}
