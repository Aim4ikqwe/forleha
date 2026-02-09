package auth

import (
	"auth/internal/auth/models"
	"auth/internal/config"
	"auth/pkg/jwt"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"net/mail"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	db TransactionManager
	userCreator          UserCreator
	userGetter           UserGetter
	tokenManager         *jwt.JWTService
	refreshTokenProvider RefreshTokenProvider
	refreshTokenGetter   RefreshTokenGetter
	messageSender        MessageSender
	passwordUpdater      PasswordUpdater
	config               *config.Config
	logger               *slog.Logger
	userHealth           UserHealth
	outbox               OutboxInserter	
}


func NewAuthService(db TransactionManager,userCreator UserCreator, userGetter UserGetter, tokenManager *jwt.JWTService, refreshTokenProvider RefreshTokenProvider, refreshTokenGetter RefreshTokenGetter, messageSender MessageSender, passwordUpdater PasswordUpdater, config *config.Config, logger *slog.Logger, userHealth UserHealth, outbox OutboxInserter) *AuthService {
	return &AuthService{
		db:db,
		userCreator:          userCreator,
		userGetter:           userGetter,
		tokenManager:         tokenManager,
		refreshTokenProvider: refreshTokenProvider,
		refreshTokenGetter:   refreshTokenGetter,
		messageSender:        messageSender,
		config:               config,
		passwordUpdater:      passwordUpdater,
		logger:               logger,
		userHealth:           userHealth,
		outbox:               outbox,
	}
}
type OutboxInserter interface {
	Insert(ctx context.Context, tx pgx.Tx, topic string, payload string) error
}
type TransactionManager interface {
	BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error)
}
type UserCreator interface {
	CreateUser(ctx context.Context,tx  pgx.Tx, user *models.User) error
}
type UserHealth interface {
	Health(ctx context.Context) error
}
type UserGetter interface {
	GetUserByEmail(context.Context, string) (*models.User, error)
	GetUserById(context.Context, uuid.UUID) (*models.User, error)
}
type RefreshTokenProvider interface {
	SaveRefreshToken(context.Context, string, uuid.UUID, time.Duration) error
	DeleteRefreshToken(context.Context, string) error
	Health(ctx context.Context) error
}
type RefreshTokenGetter interface {
	GetUserIdByRefreshToken(context.Context, string) (uuid.UUID, error)
}
type MessageSender interface {
	SendMessage(topic string, message []byte) error
}
type PasswordUpdater interface {
	UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error
}

func (s *AuthService) Register(ctx context.Context, email string, password string, fullName string) error {

	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("некорректный формат email")
	}

	if len(password) < 8 {
		return errors.New("пароль должен быть не менее 8 символов")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := &models.User{
		Id:           uuid.New(),
		Email:        email,
		PasswordHash: string(passwordHash),
		FullName:     fullName,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := s.userCreator.CreateUser(ctx, tx, user); err != nil {
		s.logger.Error("User registration failed", "email", email, "error", err.Error())
		return err
	}
	msg := map[string]string{
		"user_id":   user.Id.String(),
		"email":     user.Email,
		"full_name": user.FullName,
		"event_id": uuid.New().String(),
	}
	msgBytes, _ := json.Marshal(msg)
if err := s.outbox.Insert(ctx, tx, s.config.Kafka.TopicRegister, string(msgBytes)); err != nil {
	return err	
} 
 if err := tx.Commit(ctx); err != nil {
	return err
}
return nil
}
func (s *AuthService) Login(ctx context.Context, email string, password string) (string, string, error) {
	user, err := s.userGetter.GetUserByEmail(ctx, email)
	if err != nil {
		s.logger.Warn("Login attempt failed", "email", email, "reason", "user_not_found")
		return "", "", errors.New("Логин или пароль не совпадает")
	}
	ok := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if ok != nil {
		s.logger.Warn("Login attempt failed", "email", email, "reason", "invalid_password")
		return "", "", errors.New("Логин или пароль не совпадает")
	}
	refreshToken := uuid.New()
	refreshTokenDuration, err := time.ParseDuration(s.config.JWT.RefreshTokenExpiration)
	if err != nil {
		return "", "", err
	}
	if err := s.refreshTokenProvider.SaveRefreshToken(ctx, refreshToken.String(), user.Id, refreshTokenDuration); err != nil {
		return "", "", err
	}
	accessTokenDuration, err := time.ParseDuration(s.config.JWT.AccessTokenExpiration)
	if err != nil {
		return "", "", err
	}
	token, err := s.tokenManager.GenerateToken(user.Id, accessTokenDuration)
	if err != nil {
		return "", "", err
	}
	return token, refreshToken.String(), nil
}
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if err := s.refreshTokenProvider.DeleteRefreshToken(ctx, refreshToken); err != nil {
		return err
	}
	return nil
}
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (string, string, error) {
	userId, err := s.refreshTokenGetter.GetUserIdByRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", "", err
	}
	accessTokenDuration, err := time.ParseDuration(s.config.JWT.AccessTokenExpiration)
	if err != nil {
		return "", "", err
	}
	token, err := s.tokenManager.GenerateToken(userId, accessTokenDuration)
	if err != nil {
		return "", "", err
	}
	if err := s.refreshTokenProvider.DeleteRefreshToken(ctx, refreshToken); err != nil {
		return "", "", err
	}
	refreshToken = uuid.New().String()
	refreshTokenDuration, err := time.ParseDuration(s.config.JWT.RefreshTokenExpiration)
	if err != nil {
		return "", "", err
	}
	if err := s.refreshTokenProvider.SaveRefreshToken(ctx, refreshToken, userId, refreshTokenDuration); err != nil {
		return "", "", err
	}

	return token, refreshToken, nil
}
func (s *AuthService) ValidateToken(ctx context.Context, token string) (*models.User, time.Time, error) {
	tokenValidate, err := s.tokenManager.ValidateToken(token)
	if err != nil {
		return nil, time.Time{}, err
	}
	user, err := s.userGetter.GetUserById(ctx, tokenValidate.UserId)
	if err != nil {
		return nil, time.Time{}, err
	}
	return user, tokenValidate.ExpiresAt, nil
}
func (s *AuthService) GetUserInfoById(ctx context.Context, userId uuid.UUID) (*models.User, error) {
	return s.userGetter.GetUserById(ctx, userId)
}
func (s *AuthService) RequestPasswordReset(ctx context.Context, email string) error {
	user, err := s.userGetter.GetUserByEmail(ctx, email)
	if err != nil {
		return nil
	}
	resetToken := uuid.New().String()
	msg := map[string]string{
		"user_id":     user.Id.String(),
		"email":       user.Email,
		"full_name":   user.FullName,
		"reset_token": resetToken,
		"event_id": uuid.New().String(),
	}
	msgBytes, _ := json.Marshal(msg)
		tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := s.outbox.Insert(ctx, tx, s.config.Kafka.TopicPasswordReset, string(msgBytes)); err != nil {
		return err
	}
	
	if err := s.refreshTokenProvider.SaveRefreshToken(ctx, resetToken, user.Id, time.Minute*15); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}
func (s *AuthService) ConfirmPasswordReset(ctx context.Context, token string, newPassword string) error {
	userId, err := s.refreshTokenGetter.GetUserIdByRefreshToken(ctx, token)
	if err != nil {
		return err
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.passwordUpdater.UpdatePassword(ctx, userId, string(passwordHash)); err != nil {
	
		return err
	}
	if err := s.refreshTokenProvider.DeleteRefreshToken(ctx, token); err != nil {
		return err
	}
	return nil
}
func (s *AuthService) Health(ctx context.Context) error {
	if err := s.userHealth.Health(ctx); err != nil {
		return err
	}
	if err := s.refreshTokenProvider.Health(ctx); err != nil {
		return err
	}
	return nil
}
