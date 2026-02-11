package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notification/internal/config"
	"notification/internal/notification/events"
	grpcserver "notification/internal/notification/grpc"
	"notification/internal/notification/grpc/client"
	"notification/internal/notification/repository"
	"notification/internal/notification/service"
	"notification/internal/notification/transport"
	"notification/pkg/kafka"
	"notification/pkg/postgres"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	config, err := config.LoadConfig()
	if err != nil {
		slog.Error("Не удалось загрузить конфигурацию", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := postgres.NewPostgres(&config.Postgres)
	if err != nil {
		slog.Error("Ошибка подключения к Postgres", "error", err)
		os.Exit(1)
	}
	consumer, err := kafka.NewConsumer(config.Kafka.Brokers)
	if err != nil {
		slog.Error("Ошибка создания Kafka consumer", "error", err)
		os.Exit(1)
	}

	repo := repository.NewNotificationRepository(db)
	authClient, err := client.NewAuthClient(config.AuthServiceAddr)
	if err != nil {
		slog.Error("Ошибка создания клиента сервиса авторизации", "error", err)
		os.Exit(1)
	}
	providers := map[string]service.NotificationProvider{
		"email": service.NewEmailProvider(
			config.Notification.SmtpHost,
			config.Notification.SmtpPort,
			config.Notification.SmtpUser,
			config.Notification.SmtpPass,
			logger,
		),
		"push": service.NewPushProvider(config.Notification.FcmServerKey, logger),
		"sms":  service.NewSmsProvider(config.Notification.SmsApiKey, config.Notification.SmsApiUrl, logger),
	}
	notservice := service.NewNotificationService(repo, authClient, providers, logger)

	server := grpc.NewServer()
	notifServer := grpcserver.NewServer(notservice, notservice, authClient)
	notifServer.RegisterServer(server)
	reflection.Register(server)

	serverErrors := make(chan error, 1)

	go func() {
		lis, err := net.Listen("tcp", ":"+config.GRPCPort)
		if err != nil {
			serverErrors <- err
			return
		}
		slog.Info("Запуск gRPC сервера", "port", config.GRPCPort)
		if err := server.Serve(lis); err != nil {
			serverErrors <- err
		}
	}()

	handlerKafka := events.NewConsumerHandler(notservice)
	go func() {
		topics := []string{config.Kafka.TopicRegister, config.Kafka.TopicPasswordReset}
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			slog.Info("Запуск Kafka consumer", "topics", topics)
			err := consumer.Start(ctx, topics, handlerKafka)
			if err == nil || errors.Is(err, context.Canceled) {
				return
			}

			slog.Error("Kafka consumer остановился, перезапускаем через 5 секунд", "error", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
		}
	}()

	handler := transport.NewHandler(notservice)
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/notifications/send", handler.SendNotification)
	mux.Handle("GET /api/v1/notifications/history", handler.AuthMiddleware(http.HandlerFunc(handler.GetNotificationHistory)))
	mux.HandleFunc("GET /api/v1/notifications/{id}", handler.GetNotificationStatus)
	mux.HandleFunc("GET /api/v1/health", handler.Health)
	mux.HandleFunc("GET /api/v1/ready", handler.Ready)

	httpServer := &http.Server{
		Addr:    ":" + config.HTTPPort,
		Handler: mux,
	}
	relay := service.NewOutboxRelay(repo, providers)
	go func() {
		if err := relay.Start(ctx); err != nil {
			slog.Error("Ошибка запуска relayer", "error", err)
		}
	}()

	go func() {
		slog.Info("Запуск HTTP сервера нотификаций", "port", config.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrors <- err
		}
	}()

	select {
	case err := <-serverErrors:
		slog.Error("Критическая ошибка сервера", "error", err)
	case <-ctx.Done():
		slog.Info("Получен сигнал завершения, останавливаем сервис...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			slog.Error("Ошибка при остановке HTTP сервера", "error", err)
		}

		server.GracefulStop()

		time.Sleep(1 * time.Second)
		slog.Info("Сервис успешно остановлен")
	}
}
