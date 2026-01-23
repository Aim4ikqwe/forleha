package jwt

import (
	"crypto/rsa"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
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
func (s *JWTService) GenerateToken(userId uuid.UUID, expirationTime time.Duration) (string, error){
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