package models

import (
	"time"

	"github.com/google/uuid"
)

type Outbox struct {
	Id        uuid.UUID
	Topic     string
	Payload   string
	Status    string
	CreatedAt time.Time
	RetryCount int
}	