package service

import (
	"context"
	"log/slog"
	"notification/internal/notification/models"
	"os"
	"testing"

	"github.com/google/uuid"
)

type mockNotificationRepo struct{}

func (m *mockNotificationRepo) Create(ctx context.Context, n *models.Notification) error { return nil }
func (m *mockNotificationRepo) GetNotificationHistory(ctx context.Context, u uuid.UUID, l, o int32) ([]models.Notification, int32, error) {
	return nil, 0, nil
}
func (m *mockNotificationRepo) GetNotificationStatus(ctx context.Context, id uuid.UUID) (*models.Notification, error) {
	return nil, nil
}
func (m *mockNotificationRepo) IsEventProcessed(ctx context.Context, eventID uuid.UUID) (bool, error) {
	return true, nil
}
func (m *mockNotificationRepo) EnqueueNotification(ctx context.Context, eventID uuid.UUID, userID uuid.UUID, notificationType string, recipient string, messageSubject string, body string) error {
	return nil
}
func (m *mockNotificationRepo) MarkEventProcessed(ctx context.Context, eventID uuid.UUID) error {
	return nil
}
func (m *mockNotificationRepo) Health(ctx context.Context) error { return nil }

type mockAuthClient struct{}

func (m *mockAuthClient) GetUserInfo(ctx context.Context, id uuid.UUID) (string, string, error) {
	return "test@example.com", "Test User", nil
}
func (m *mockAuthClient) ValidateToken(ctx context.Context, t string) (uuid.UUID, error) {
	return uuid.New(), nil
}

type mockProvider struct {
	err error
}

func (m *mockProvider) Send(ctx context.Context, to, sub, body string) error {
	return m.err
}

func TestNotificationService_SendWelcomeEmail(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	repo := &mockNotificationRepo{}
	auth := &mockAuthClient{}
	providers := map[string]NotificationProvider{
		"email": &mockProvider{},
	}

	service := NewNotificationService(repo, auth, providers, logger)

	userID := uuid.New()
	err := service.SendWelcomeEmail(context.Background(), userID, "test@example.com", "Alexey Uhanov")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestNotificationService_SendGenericNotification(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	repo := &mockNotificationRepo{}
	auth := &mockAuthClient{}
	providers := map[string]NotificationProvider{
		"sms": &mockProvider{},
	}

	service := NewNotificationService(repo, auth, providers, logger)

	userID := uuid.New()
	err := service.SendGenericNotification(context.Background(), userID, "sms", "Subject", "Body")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestNotificationService_SendPasswordResetEmail(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	repo := &mockNotificationRepo{}
	auth := &mockAuthClient{}
	providers := map[string]NotificationProvider{
		"email": &mockProvider{},
	}

	service := NewNotificationService(repo, auth, providers, logger)

	userID := uuid.New()
	err := service.SendPasswordResetEmail(context.Background(), userID, "test@example.com", "Alexey Uhanov", "token123")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}
