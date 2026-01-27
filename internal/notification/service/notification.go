package service

import (
	"context"
	"errors"
	"fmt"
	"forleha/internal/notification/models"
	
	"time"

	"github.com/google/uuid"
)

type NotificationService struct {
	notification NotificationRepository
	authClient   AuthClient
	providers map[string]NotificationProvider
}

type NotificationRepository interface {
	Create(ctx context.Context, notification *models.Notification) error
	GetNotificationHistory(ctx context.Context, userID uuid.UUID, limit int32, offset int32) (notifications []models.Notification, totalCount int32, err error)
	GetNotificationStatus(ctx context.Context, notificationID uuid.UUID) (*models.Notification, error)
}

type AuthClient interface {
	GetUserInfo(ctx context.Context, userID uuid.UUID) (email string, fullName string, err error)
	ValidateToken(ctx context.Context, token string) (uuid.UUID, error)
}
type NotificationProvider interface {
	Send(ctx context.Context, to string, sub string, body string) error
}
func NewNotificationService(notification NotificationRepository, authClient AuthClient, providers map[string]NotificationProvider) *NotificationService {
	return &NotificationService{notification: notification, authClient: authClient, providers: providers}
}

func (n *NotificationService) SendWelcomeEmail(ctx context.Context, userID uuid.UUID, email, fullName string) error {
	sub := "Добро пожаловать в наш сервис"
	body := fmt.Sprintf("Привет, %s! Спасибо за регистрацию.", fullName)
	if err := n.send(ctx, "email", email, sub, body); err != nil {
		return err
	}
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

func (n *NotificationService) SendGenericNotification(ctx context.Context, userID uuid.UUID, typee string, subject string, body string) error {
	email, _, err := n.authClient.GetUserInfo(ctx, userID)
	if err != nil {
		return err
	}
	err = n.send(ctx, typee, email, subject, body)
	if err != nil {
		return err
	}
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

func (n *NotificationService) GetNotificationHistory(ctx context.Context, userID uuid.UUID, limit int32, offset int32) (notifications []models.Notification, totalCount int32, err error) {
	return n.notification.GetNotificationHistory(ctx, userID, limit, offset)
}

func (n *NotificationService) GetNotificationStatus(ctx context.Context, notificationID uuid.UUID) (*models.Notification, error) {
	return n.notification.GetNotificationStatus(ctx, notificationID)
}

func (n *NotificationService) ValidateToken(ctx context.Context, token string) (uuid.UUID, error) {
	return n.authClient.ValidateToken(ctx, token)
}

func (n *NotificationService) SendPasswordResetEmail(ctx context.Context, userID uuid.UUID, email, fullName string, resetToken string) error {
	sub := "Сброс пароля"
	body := fmt.Sprintf("Привет, %s! Ваш токен: %s", fullName, resetToken)
	err := n.send(ctx, "email", email, sub, body)
	if err != nil {
		return err
	}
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
func (n *NotificationService) send(ctx context.Context, typee string, to string, sub string, body string) error {
	provider, ok := n.providers[typee]
	if !ok {
		return errors.New("provider not found")
	}
	return provider.Send(ctx, to, sub, body)
}
