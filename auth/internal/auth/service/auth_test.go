package auth

import (
	"auth/internal/auth/models"
	"auth/internal/config"
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type mockAuthDeps struct{}
type mockTx struct{
	pgx.Tx
}
func (m *mockTx) Commit(ctx context.Context) error   { return nil }
func (m *mockTx) Rollback(ctx context.Context) error { return nil }
func (m *mockAuthDeps) CreateUser(ctx context.Context,tx pgx.Tx, u *models.User) error { return nil }
func (m *mockAuthDeps) GetUserByEmail(ctx context.Context, e string) (*models.User, error) {
	return nil, nil
}
type mockDB struct{}
func (m *mockDB) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	return &mockTx{}, nil 
}
func (m *mockAuthDeps) GetUserById(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return nil, nil
}
func (m *mockAuthDeps) SaveRefreshToken(ctx context.Context, t string, id uuid.UUID, d time.Duration) error {
	return nil
}
func (m *mockAuthDeps) DeleteRefreshToken(ctx context.Context, t string) error { return nil }
func (m *mockAuthDeps) GetUserIdByRefreshToken(ctx context.Context, t string) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (m *mockAuthDeps) SendMessage(topic string, msg []byte) error                       { return nil }
func (m *mockAuthDeps) UpdatePassword(ctx context.Context, id uuid.UUID, h string) error { return nil }
func (m *mockAuthDeps) Health(ctx context.Context) error                                 { return nil }
func (m *mockAuthDeps) Insert(ctx context.Context, tx pgx.Tx, topic string, payload string) error { return nil }

func TestAuthService_Register(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	mockDeps := &mockAuthDeps{}
	cfg := &config.Config{
		Kafka: config.KafkaConfig{TopicRegister: "test_topic"},
	}
	db := &mockDB{}	
	service := NewAuthService(db, mockDeps, mockDeps, nil, mockDeps, mockDeps, mockDeps, mockDeps, cfg, logger, mockDeps, mockDeps)

	tests := []struct {
		name     string
		email    string
		password string
		fullName string
		wantErr  bool
	}{
		{
			name:     "Success registration",
			email:    "test@example.com",
			password: "password123",
			fullName: "Ivan Ivanov",
			wantErr:  false,
		},
		{
			name:     "Invalid email",
			email:    "invalid-email",
			password: "password123",
			fullName: "Ivan Ivanov",
			wantErr:  true,
		},
		{
			name:     "Short password",
			email:    "test@example.com",
			password: "short",
			fullName: "Ivan Ivanov",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.Register(context.Background(), tt.email, tt.password, tt.fullName)
			if (err != nil) != tt.wantErr {
				t.Errorf("Register() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
