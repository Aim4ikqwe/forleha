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
	authClient AuthClient
}
type NotificationRepository interface {
	Create(ctx context.Context,notification *models.Notification) error
	GetNotificationHistory(ctx context.Context, userID uuid.UUID, limit int32, offset int32) (notifications []models.Notification, totalCount int32, err error)
	GetNotificationStatus(ctx context.Context, notificationID uuid.UUID) (*models.Notification, error)
}
type AuthClient interface{
	GetUserInfo(ctx context.Context, userID uuid.UUID) (email string, fullName string, err error)
}
func NewNotificationService(notification NotificationRepository, authClient AuthClient) *NotificationService {
	return &NotificationService{notification: notification, authClient: authClient}
}
func (n *NotificationService) SendWelcomeEmail(ctx context.Context, userID uuid.UUID, email, fullName string) error{
	sub := "Добро пожаловать в наш сервис"
	body := fmt.Sprintf("Привет, %s! Спасибо за регистрацию.", fullName)
	log.Printf(" SENDING EMAIL to %s: %s\n", email, sub)
	now := time.Now()
	notification := models.Notification{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      "email",
		Subject:   sub,
		Body:      body,
		Status:    "sent",
		SentAt:    now,
		CreatedAt: now,
	}
	return n.notification.Create(ctx, &notification)
}
func (n *NotificationService) SendGenericNotification(ctx context.Context, userID uuid.UUID, typee string, subject string, body string) error{
	email, _, err := n.authClient.GetUserInfo(ctx, userID)
	if err != nil {
		return err
	}
	log.Printf(" SENDING EMAIL to %s: %s\n", email, subject)
	now := time.Now()
	notification := models.Notification{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      typee,
		Subject:   subject,
		Body:      body,
		Status:    "sent",
		SentAt:    now,
		CreatedAt: now,
	}
	return n.notification.Create(ctx, &notification)
}
func (n *NotificationService) GetNotificationHistory(ctx context.Context, userID uuid.UUID, limit int32, offset int32) (notifications []models.Notification, totalCount int32, err error){
	return n.notification.GetNotificationHistory(ctx, userID, limit, offset)
}
func (n *NotificationService) GetNotificationStatus(ctx context.Context, notificationID uuid.UUID) (*models.Notification, error){
	return n.notification.GetNotificationStatus(ctx, notificationID)
}
func (n *NotificationService) SendPasswordResetEmail(ctx context.Context, userID uuid.UUID, email, fullName string, resetToken string) error{
	sub := "Сброс пароля"
	body := fmt.Sprintf("Привет, %s! Ваш токен: %s", fullName, resetToken)
	now := time.Now()
	notification := models.Notification{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      "email",
		Subject:   sub,
		Body:      body,
		Status:    "sent",
		SentAt:    now,
		CreatedAt: now,
	}
	return n.notification.Create(ctx, &notification)
}
