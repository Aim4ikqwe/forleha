package jwt

import (
	"crypto/rsa"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}
type TokenData struct {
	UserId uuid.UUID
	ExpiresAt    time.Time
}

func NewJWTService(privateKeyPath string, publicKeyPath string) *JWTService {
	privateKeyRead, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil
	}
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyRead)
	if err != nil {
		return nil
	}
	publicKeyRead, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil
	}
	publicKey, err := jwt.ParseRSAPublicKeyFromPEM(publicKeyRead)
	if err != nil {
		return nil
	}
	return &JWTService{
		privateKey: privateKey,
		publicKey:  publicKey,
	}
}
func (s *JWTService) GenerateToken(userId uuid.UUID, expirationTime time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub": userId,
		"exp": time.Now().Add(expirationTime).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tokenString, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}
func (s *JWTService) ValidateToken(token string) (*TokenData, error) {
	tokenParsed, err := jwt.ParseWithClaims(token, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {

		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok { //Проверка метода подписи
			return nil, errors.New("Неверный метод подписи")
		}
		return s.publicKey, nil // если все ок отдаем ключ
	})
	if err != nil {
		return nil, err
	}
	claims, ok := tokenParsed.Claims.(jwt.MapClaims) // приводим к типу MapClaims
	if !ok || !tokenParsed.Valid {
		return nil, errors.New("Невалидный токен")
	}
	sub, err := claims.GetSubject()
	if err != nil {
		return nil, err
	}
	userId, err := uuid.Parse(sub)
	if err != nil {
		return nil, err
	}
	exp, err := claims.GetExpirationTime()
	if err != nil {
		return nil, err
	}
	return &TokenData{
		UserId:    userId,
		ExpiresAt: exp.Time,
	}, nil
}
