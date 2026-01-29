package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forleha/internal/config"
	"forleha/internal/notification/events"
	grpcserver "forleha/internal/notification/grpc"
	"forleha/internal/notification/grpc/client"
	"forleha/internal/notification/repository"
	"forleha/internal/notification/service"
	"forleha/internal/notification/transport"
	"forleha/pkg/kafka"
	"forleha/pkg/postgres"

	"google.golang.org/grpc"
)

func main() {
	// 1. Логгер
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	config, err := config.LoadConfig()
	if err != nil {
		slog.Error("Не удалось загрузить конфигурацию", "error", err)
		os.Exit(1)
	}

	// 2. Ресурсы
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

	// 3. gRPC сервер
	server := grpc.NewServer()
	notifServer := grpcserver.NewServer(notservice, notservice)
	notifServer.RegisterServer(server)

	serverErrors := make(chan error, 1)

	go func() {
		lis, err := net.Listen("tcp", ":"+config.NotificationGRPCPort)
		if err != nil {
			serverErrors <- err
			return
		}
		slog.Info("Запуск gRPC сервера", "port", config.GRPCPort)
		if err := server.Serve(lis); err != nil {
			serverErrors <- err
		}
	}()

	// 4. Kafka Consumer
	handlerKafka := events.NewConsumerHandler(notservice)
	go func() {
		slog.Info("Запуск Kafka consumer", "topic", config.Kafka.TopicRegister)
		if err := consumer.Start(ctx, []string{config.Kafka.TopicRegister, config.Kafka.TopicPasswordReset}, handlerKafka); err != nil {
			slog.Error("Ошибка Kafka consumer", "error", err)
		}
	}()

	// 5. Настройка HTTP сервера
	handler := transport.NewHandler(notservice)
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/notifications/send", handler.SendNotification)
	mux.Handle("GET /api/v1/notifications/history", handler.AuthMiddleware(http.HandlerFunc(handler.GetNotificationHistory)))
	mux.HandleFunc("GET /api/v1/notifications/{id}", handler.GetNotificationStatus)
	mux.HandleFunc("GET /api/v1/health", handler.Health)
	mux.HandleFunc("GET /api/v1/ready", handler.Ready)

	httpServer := &http.Server{
		Addr:    ":" + config.NotificationHTTPPort,
		Handler: mux,
	}

	// Запуск HTTP сервера
	go func() {
		slog.Info("Запуск HTTP сервера нотификаций", "port", config.NotificationHTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrors <- err
		}
	}()

	// 6. Graceful Shutdown
	select {
	case err := <-serverErrors:
		slog.Error("Критическая ошибка сервера", "error", err)
	case <-ctx.Done():
		slog.Info("Получен сигнал завершения, останавливаем сервис...")

		// Останавливаем HTTP
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			slog.Error("Ошибка при остановке HTTP сервера", "error", err)
		}

		// Останавливаем gRPC
		server.GracefulStop()

		time.Sleep(1 * time.Second)
		slog.Info("Сервис успешно остановлен")
	}
}
