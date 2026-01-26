package service

import (
	"context"
	"fmt"
	"forleha/internal/notification/models"
	"log"
	"time"

	"github.com/google/uuid"
)

type NotificationService struct {
	notification NotificationRepository
}
type NotificationRepository interface {
	Create(ctx context.Context,notification *models.Notification) error
}
func NewNotificationService(notification NotificationRepository) *NotificationService {
	return &NotificationService{notification: notification}
}
func (n *NotificationService) SendWelcomeEmail(ctx context.Context, userID uuid.UUID, email, fullName string) error{
	sub := "Добро пожаловать в наш сервис"
	body := fmt.Sprintf("Привет, %s! Спасибо за регистрацию.", fullName)
	log.Printf(" SENDING EMAIL to %s: %s\n", email, sub)
	now := time.Now()
	notification := models.Notification{
		Id:        uuid.New(),
		UserId:    userID,
		Type:      "email",
		Subject:   sub,
		Body:      body,
		Status:    "sent",
		SentAt:    now,
		CreatedAt: now,
	}
	return n.notification.Create(ctx, &notification)
}