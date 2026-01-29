package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort             string
	GRPCPort             string
	NotificationHTTPPort string
	NotificationGRPCPort string
	AuthServiceAddr      string
	Postgres             PostgresConfig
	Redis                RedisConfig
	Kafka                KafkaConfig
	JWT                  JWTConfig
	Notification         NotificationConfig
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

type NotificationConfig struct {
	SmtpHost     string
	SmtpPort     int
	SmtpUser     string
	SmtpPass     string
	SmsApiKey    string
	SmsApiUrl    string
	FcmServerKey string
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
	}

	HTTPPort := os.Getenv("HTTP_PORT")
	GRPCPort := os.Getenv("GRPC_PORT")
	NotificationHTTPPort := os.Getenv("NOTIFICATION_HTTP_PORT")
	NotificationGRPCPort := os.Getenv("NOTIFICATION_GRPC_PORT")
	AuthServiceAddr := os.Getenv("AUTH_SERVICE_ADDR")

	PostgresDSN := os.Getenv("POSTGRES_DSN")

	RedisAddr := os.Getenv("REDIS_ADDR")
	RedisPassword := os.Getenv("REDIS_PASSWORD")
	RedisDBStr := os.Getenv("REDIS_DB")
	RedisDB, _ := strconv.Atoi(RedisDBStr)

	KafkaBrokersStr := os.Getenv("KAFKA_BROKERS")
	KafkaBrokers := strings.Split(KafkaBrokersStr, ",")
	KafkaTopicRegister := os.Getenv("KAFKA_TOPIC_REGISTER")
	KafkaTopicPasswordReset := os.Getenv("KAFKA_TOPIC_PASSWORD_RESET")

	JWTPrivateKeyPath := os.Getenv("JWT_PRIVATE_KEY_PATH")
	JWTPublicKeyPath := os.Getenv("JWT_PUBLIC_KEY_PATH")
	AccessTokenExpiration := os.Getenv("ACCESS_TOKEN_EXPIRATION")
	RefreshTokenExpiration := os.Getenv("REFRESH_TOKEN_EXPIRATION")

	// Notification Config
	SmtpHost := os.Getenv("SMTP_HOST")
	SmtpPortStr := os.Getenv("SMTP_PORT")
	SmtpPort, _ := strconv.Atoi(SmtpPortStr)
	SmtpUser := os.Getenv("SMTP_USER")
	SmtpPass := os.Getenv("SMTP_PASS")
	SmsApiKey := os.Getenv("SMS_API_KEY")
	SmsApiUrl := os.Getenv("SMS_API_URL")
	FcmServerKey := os.Getenv("FCM_SERVER_KEY")

	return &Config{
		HTTPPort:             HTTPPort,
		GRPCPort:             GRPCPort,
		NotificationHTTPPort: NotificationHTTPPort,
		NotificationGRPCPort: NotificationGRPCPort,
		AuthServiceAddr:      AuthServiceAddr,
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
		Notification: NotificationConfig{
			SmtpHost:     SmtpHost,
			SmtpPort:     SmtpPort,
			SmtpUser:     SmtpUser,
			SmtpPass:     SmtpPass,
			SmsApiKey:    SmsApiKey,
			SmsApiUrl:    SmsApiUrl,
			FcmServerKey: FcmServerKey,
		},
	}, nil
}
