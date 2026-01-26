package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort string
	GRPCPort string
	AuthServiceAddr string
	Postgres PostgresConfig
	Redis    RedisConfig
	Kafka    KafkaConfig
	JWT      JWTConfig
}
type PostgresConfig struct {
	DSN string
}
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}
type KafkaConfig struct {
	Brokers            []string
	TopicRegister      string
	TopicPasswordReset string
}
type JWTConfig struct {
	PrivateKeyPath         string
	PublicKeyPath          string
	AccessTokenExpiration  string
	RefreshTokenExpiration string
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, err
	}
	HTTPPort := os.Getenv("HTTP_PORT")
	GRPCPort := os.Getenv("GRPC_PORT")
	PostgresDSN := os.Getenv("POSTGRES_DSN")
	RedisAddr := os.Getenv("REDIS_ADDR")
	RedisPassword := os.Getenv("REDIS_PASSWORD")
	RedisDBStr := os.Getenv("REDIS_DB")
	RedisDB, err := strconv.Atoi(RedisDBStr)
	if err != nil {
		RedisDB = 0
	}

	KafkaBrokersStr := os.Getenv("KAFKA_BROKERS")
	KafkaBrokers := strings.Split(KafkaBrokersStr, ",")
	AuthServiceAddr := os.Getenv("AUTH_SERVICE_ADDR")
	KafkaTopicRegister := os.Getenv("KAFKA_TOPIC_REGISTER")
	KafkaTopicPasswordReset := os.Getenv("KAFKA_TOPIC_PASSWORD_RESET")
	JWTPrivateKeyPath := os.Getenv("JWT_PRIVATE_KEY_PATH")
	JWTPublicKeyPath := os.Getenv("JWT_PUBLIC_KEY_PATH")
	AccessTokenExpiration := os.Getenv("ACCESS_TOKEN_EXPIRATION")
	RefreshTokenExpiration := os.Getenv("REFRESH_TOKEN_EXPIRATION")
	return &Config{
		HTTPPort: HTTPPort,
		GRPCPort: GRPCPort,
		AuthServiceAddr: AuthServiceAddr,
		Postgres: PostgresConfig{
			DSN: PostgresDSN,
		},
		Redis: RedisConfig{
			Addr:     RedisAddr,
			Password: RedisPassword,
			DB:       RedisDB,
		},
		Kafka: KafkaConfig{
			Brokers:            KafkaBrokers,
			TopicRegister:      KafkaTopicRegister,
			TopicPasswordReset: KafkaTopicPasswordReset,
		},
		JWT: JWTConfig{
			PrivateKeyPath:         JWTPrivateKeyPath,
			PublicKeyPath:          JWTPublicKeyPath,
			AccessTokenExpiration:  AccessTokenExpiration,
			RefreshTokenExpiration: RefreshTokenExpiration,
		},
	}, nil
}
