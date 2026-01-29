package main

import (
	"context"
	grpcserver "forleha/internal/auth/grpc"
	"forleha/internal/auth/repository"
	auth "forleha/internal/auth/service"
	"forleha/internal/auth/transport"
	"forleha/internal/config"
	"forleha/pkg/jwt"
	"forleha/pkg/kafka"
	"forleha/pkg/postgres"
	"forleha/pkg/redis"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
)

func main() {
	// 1. Инициализация логгера
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	config, err := config.LoadConfig()
	if err != nil {
		slog.Error("Не удалось загрузить конфигурацию", "error", err)
		os.Exit(1)
	}

	// 2. Подключение к БД
	postgresClient, err := postgres.NewPostgres(&config.Postgres)
	if err != nil {
		slog.Error("Ошибка подключения к PostgreSQL", "error", err)
		os.Exit(1)
	}

	jwtService := jwt.NewJWTService(config.JWT.PrivateKeyPath, config.JWT.PublicKeyPath)
	if jwtService == nil {
		slog.Error("Не удалось инициализировать JWT сервис")
		os.Exit(1)
	}

	userRepo := repository.NewUserRepository(postgresClient)

	// 3. Redis
	redisClient, err := redis.NewRedis(config)
	if err != nil {
		slog.Error("Ошибка подключения к Redis", "error", err)
		os.Exit(1)
	}

	// 4. Kafka Producer
	producer, err := kafka.NewProducer(config.Kafka.Brokers)
	if err != nil {
		slog.Error("Ошибка создания Kafka producer", "error", err)
		os.Exit(1)
	}

	refreshTokenRepo := repository.NewSessionRepository(redisClient)
	authService := auth.NewAuthService(userRepo, userRepo, jwtService, refreshTokenRepo, refreshTokenRepo, producer, userRepo, config, logger, userRepo)

	// 5. Настройка HTTP
	handler := transport.NewHandler(authService)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/register", handler.Register)
	mux.HandleFunc("POST /api/v1/login", handler.Login)
	mux.HandleFunc("POST /api/v1/logout", handler.Logout)
	mux.HandleFunc("POST /api/v1/refresh", handler.RefreshToken)
	mux.HandleFunc("GET /api/v1/profile", handler.GetProfile)
	mux.HandleFunc("POST /api/v1/request-password-reset", handler.RequestPasswordReset)
	mux.HandleFunc("POST /api/v1/confirm-password-reset", handler.PasswordReset)
	mux.HandleFunc("GET /api/v1/health", handler.Health)
	mux.HandleFunc("GET /api/v1/ready", handler.Ready)

	httpServer := &http.Server{
		Addr:    ":" + config.HTTPPort,
		Handler: mux,
	}

	// 6. gRPC
	grpcServer := grpc.NewServer()
	authgRPCServer := grpcserver.NewServer(authService)
	authgRPCServer.RegisterServer(grpcServer)

	serverErrors := make(chan error, 1)

	// Запуск HTTP сервера
	go func() {
		slog.Info("Запуск HTTP сервера", "port", config.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrors <- err
		}
	}()

	// Запуск gRPC сервера
	go func() {
		grpcListener, err := net.Listen("tcp", ":"+config.GRPCPort)
		if err != nil {
			serverErrors <- err
			return
		}
		slog.Info("Запуск gRPC сервера", "port", config.GRPCPort)
		if err := grpcServer.Serve(grpcListener); err != nil {
			serverErrors <- err
		}
	}()

	// 7. Graceful Shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		slog.Error("Критическая ошибка при запуске серверов", "error", err)
	case sig := <-shutdown:
		slog.Info("Начало плановой остановки сервиса", "signal", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Останавливаем HTTP
		if err := httpServer.Shutdown(ctx); err != nil {
			slog.Error("Ошибка при остановке HTTP сервера", "error", err)
		}

		// Останавливаем gRPC
		grpcServer.GracefulStop()

		// Закрываем внешние ресурсы
		_ = producer.Close()
		slog.Info("Сервис успешно остановлен")
	}
}
