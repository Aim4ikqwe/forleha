package events

import (
	"context"
	"encoding/json"
	"notification/internal/notification/dto"
	"log"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
)

type ConsumerHandler struct {
	sender Senderer
}
func NewConsumerHandler(sender Senderer) *ConsumerHandler {
	return &ConsumerHandler{sender: sender}
}
type Senderer interface{
	SendWelcomeEmail(ctx context.Context, userID uuid.UUID, email, fullName string) error
	SendPasswordResetEmail(ctx context.Context, userID uuid.UUID, email, fullName string, resetToken string) error
}
func (h *ConsumerHandler) Setup(session sarama.ConsumerGroupSession) error {
	return nil
}
func (h *ConsumerHandler) Cleanup(session sarama.ConsumerGroupSession) error {
	return nil
}
func (h *ConsumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	var params dto.UserRegisteredParams
	for msg := range claim.Messages() {
		
		if err := json.Unmarshal(msg.Value, &params); err != nil {
			log.Println(err)
			continue
		}
		userId, err := uuid.Parse(params.UserID)
		if err != nil {
			log.Println(err)
			continue
		}
		if msg.Topic == "password_reset" {
			if err := h.sender.SendPasswordResetEmail(context.Background(), userId, params.Email, params.FullName, params.ResetToken); err != nil {
				log.Println(err)
				continue
			}
		}
		if msg.Topic == "user_registered" {
			if err := h.sender.SendWelcomeEmail(context.Background(), userId, params.Email, params.FullName); err != nil {
				log.Println(err)
				continue
			}
		}
		session.MarkMessage(msg, "")
	}
	return nil
}
