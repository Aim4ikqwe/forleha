package auth

import (
	"context"
	"encoding/json"
	"errors"
	"forleha/internal/auth/models"
	"forleha/pkg/jwt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userCreator UserCreator
	userGetter  UserGetter
	tokenManager *jwt.JWTService
	accessTokenTTL time.Duration
	refreshTokenTTL time.Duration
	refreshTokenProvider RefreshTokenProvider
	refreshTokenGetter RefreshTokenGetter
	messageSender MessageSender
}
func NewAuthService(userCreator UserCreator, userGetter UserGetter, tokenManager *jwt.JWTService, accessTokenTTL time.Duration, refreshTokenTTL time.Duration, refreshTokenProvider RefreshTokenProvider, refreshTokenGetter RefreshTokenGetter, messageSender MessageSender)  *AuthService {
	return &AuthService{
		userCreator: userCreator,
		userGetter:  userGetter,
		tokenManager: tokenManager,
		accessTokenTTL: accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
		refreshTokenProvider: refreshTokenProvider,
		refreshTokenGetter: refreshTokenGetter,
		messageSender: messageSender,
	}
}
type UserCreator interface {
	CreateUser(context.Context, *models.User) error
}
type UserGetter interface {
	GetUserByEmail(context.Context, string) (*models.User, error)
}
type RefreshTokenProvider interface {
	SaveRefreshToken(context.Context, string, uuid.UUID, time.Duration) error
	DeleteRefreshToken(context.Context, string) error
}
type RefreshTokenGetter interface {
	GetUserIdByRefreshToken(context.Context, string) (uuid.UUID, error)
}
type MessageSender interface {
	SendMessage(topic string, message []byte) error
}
func (s *AuthService) Register(ctx context.Context, email string, password string, fullName string) error {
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
	if err := s.userCreator.CreateUser(ctx, user); err != nil {
		return err
	}
	msg := map[string]string {
		"user_id": user.Id.String(),
		"email": user.Email,
		"full_name": user.FullName,
	}
	msgBytes, _ := json.Marshal(msg)
	if err := s.messageSender.SendMessage("user_registered", msgBytes); err != nil {
		return err
	}
	return nil
}
func (s *AuthService) Login (ctx context.Context, email string, password string) (string,string, error) {
	user, err := s.userGetter.GetUserByEmail(ctx, email)
	if err != nil {
		return "", "", errors.New("Логин или пароль не совпадает")
	}
	ok := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if ok != nil {
		return "", "", errors.New("Логин или пароль не совпадает")
	}
	refreshToken := uuid.New()
	if err := s.refreshTokenProvider.SaveRefreshToken(ctx, refreshToken.String(), user.Id, s.refreshTokenTTL); err != nil {
		return "", "", err
	}
	token, err := s.tokenManager.GenerateToken(user.Id, s.accessTokenTTL)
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
	token, err := s.tokenManager.GenerateToken(userId, s.accessTokenTTL)
	if err != nil {
		return "", "", err
	}
	if err:= s.refreshTokenProvider.DeleteRefreshToken(ctx, refreshToken); err != nil {
		return "", "", err
	}
	refreshToken = uuid.New().String()
	if err := s.refreshTokenProvider.SaveRefreshToken(ctx, refreshToken, userId, s.refreshTokenTTL); err != nil {
		return "", "", err
	}
	
	return token, refreshToken, nil
}


