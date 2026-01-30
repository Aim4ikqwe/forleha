package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort        string
	GRPCPort        string
	AuthServiceAddr string
	Postgres        PostgresConfig
	Kafka           KafkaConfig
	Notification    NotificationConfig
}

type PostgresConfig struct {
	DSN string
}

type KafkaConfig struct {
	Brokers            []string
	TopicRegister      string
	TopicPasswordReset string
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

	HTTPPort := os.Getenv("NOTIFICATION_HTTP_PORT")
	GRPCPort := os.Getenv("NOTIFICATION_GRPC_PORT")
	AuthServiceAddr := os.Getenv("AUTH_SERVICE_ADDR")

	PostgresDSN := os.Getenv("POSTGRES_DSN")

	KafkaBrokersStr := os.Getenv("KAFKA_BROKERS")
	KafkaBrokers := strings.Split(KafkaBrokersStr, ",")
	KafkaTopicRegister := os.Getenv("KAFKA_TOPIC_REGISTER")
	KafkaTopicPasswordReset := os.Getenv("KAFKA_TOPIC_PASSWORD_RESET")
	SmtpHost := os.Getenv("SMTP_HOST")
	SmtpPortStr := os.Getenv("SMTP_PORT")
	SmtpPort, _ := strconv.Atoi(SmtpPortStr)
	SmtpUser := os.Getenv("SMTP_USER")
	SmtpPass := os.Getenv("SMTP_PASS")
	SmsApiKey := os.Getenv("SMS_API_KEY")
	SmsApiUrl := os.Getenv("SMS_API_URL")
	FcmServerKey := os.Getenv("FCM_SERVER_KEY")

	return &Config{
		HTTPPort:        HTTPPort,
		GRPCPort:        GRPCPort,
		AuthServiceAddr: AuthServiceAddr,
		Postgres: PostgresConfig{
			DSN: PostgresDSN,
		},
		Kafka: KafkaConfig{
			Brokers:            KafkaBrokers,
			TopicRegister:      KafkaTopicRegister,
			TopicPasswordReset: KafkaTopicPasswordReset,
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
