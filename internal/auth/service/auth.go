package auth

import (
	"context"
	"errors"
	"forleha/internal/auth/models"
	"time"
	"forleha/pkg/jwt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userCreator UserCreator
	userGetter  UserGetter
	tokenManager *jwt.JWTService
	ttl time.Duration

}
func NewAuthService(userCreator UserCreator, userGetter UserGetter, tokenManager *jwt.JWTService, ttl time.Duration)  *AuthService {
	return &AuthService{
		userCreator: userCreator,
		userGetter:  userGetter,
		tokenManager: tokenManager,
		ttl: ttl,
	}
}
type UserCreator interface {
	CreateUser(context.Context, *models.User) error
}
type UserGetter interface {
	GetUserByEmail(context.Context, string) (*models.User, error)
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
	return s.userCreator.CreateUser(ctx, user)
}
func (s *AuthService) Login (ctx context.Context, email string, password string) (string, error) {
	user, err := s.userGetter.GetUserByEmail(ctx, email)
	if err != nil {
		return "", errors.New("Логин или пароль не совпадает")
	}
	ok := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if ok != nil {
		return "", errors.New("Логин или пароль не совпадает")
	}
	token, err := s.tokenManager.GenerateToken(user.Id, s.ttl)
	if err != nil {
		return "", err
	}
	return token, nil
}
