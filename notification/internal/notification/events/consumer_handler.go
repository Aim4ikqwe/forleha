package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"notification/internal/notification/dto"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
)

type ConsumerHandler struct {
	sender Senderer
}

func NewConsumerHandler(sender Senderer) *ConsumerHandler {
	return &ConsumerHandler{sender: sender}
}

type Senderer interface {
	IsEventProcessed(ctx context.Context, eventID uuid.UUID) (bool, error)
	MarkEventProcessed(ctx context.Context, eventID uuid.UUID) error
	EnqueueNotification(ctx context.Context, eventID uuid.UUID, userID uuid.UUID, notificationType string, recipient string, messageSubject string, body string) error
}

func (h *ConsumerHandler) Setup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (h *ConsumerHandler) Cleanup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (h *ConsumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var params dto.UserRegisteredParams
		if err := json.Unmarshal(msg.Value, &params); err != nil {
			slog.Warn("failed to decode kafka message", "topic", msg.Topic, "error", err.Error())
			session.MarkMessage(msg, "bad_payload")
			continue
		}

		if params.EventID == uuid.Nil || params.UserID == uuid.Nil {
			slog.Warn("invalid kafka payload: missing event_id or user_id", "topic", msg.Topic)
			session.MarkMessage(msg, "bad_payload")
			continue
		}

		processed, err := h.sender.IsEventProcessed(context.Background(), params.EventID)
		if err != nil {
			return err
		}
		if processed {
			session.MarkMessage(msg, "duplicate")
			continue
		}

		var notificationType, recipient, subject, body string
		switch msg.Topic {
		case "password_reset":
			notificationType = "email"
			recipient = params.Email
			subject = "Password reset"
			body = fmt.Sprintf("Hi, %s! Your reset token: %s", params.FullName, params.ResetToken)
		case "user_registered":
			notificationType = "email"
			recipient = params.Email
			subject = "Welcome to our service"
			body = fmt.Sprintf("Hi, %s! Thanks for registering.", params.FullName)
		default:
			session.MarkMessage(msg, "unknown_topic")
			continue
		}

		if err := h.sender.EnqueueNotification(context.Background(), params.EventID, params.UserID, notificationType, recipient, subject, body); err != nil {
			
			return err
		}
		if err := h.sender.MarkEventProcessed(context.Background(), params.EventID); err != nil {
			return err
		}

		session.MarkMessage(msg, "")
	}
	return nil
}
