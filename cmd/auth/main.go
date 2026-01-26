package main

import (
	grpcserver "forleha/internal/auth/grpc"
	"forleha/internal/auth/repository"
	auth "forleha/internal/auth/service"
	"forleha/internal/auth/transport"
	"forleha/internal/config"
	"forleha/pkg/jwt"
	"forleha/pkg/kafka"
	"forleha/pkg/postgres"
	"forleha/pkg/redis"
	"log"
	"net"
	"net/http"

	"google.golang.org/grpc"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}
	
	postgresClient , err := postgres.NewPostgres(&config.Postgres)
	if err != nil {
		panic(err)
	}
	jwtService := jwt.NewJWTService(config.JWT.PrivateKeyPath, config.JWT.PublicKeyPath)
	if jwtService == nil {
		panic("Не удалось создать JWT сервис")
	}
	userRepo := repository.NewUserRepository(postgresClient)
	redisClient, err := redis.NewRedis(config)
	if err != nil {
		panic(err)
	}
	
	producer, err := kafka.NewProducer(config.Kafka.Brokers)
	if err != nil {
		panic(err)
	}
	defer func(){
		if err:= producer.Close(); err != nil {
			log.Println(err)
		}
	}()
	refreshTokenRepo := repository.NewSessionRepository(redisClient)
	authService := auth.NewAuthService(userRepo,userRepo, jwtService, refreshTokenRepo, refreshTokenRepo, producer, config)
	handler := transport.NewHandler(authService)
	http.HandleFunc("/api/v1/register", handler.Register)
	http.HandleFunc("/api/v1/login", handler.Login)
	http.HandleFunc("/api/v1/logout", handler.Logout)
	http.HandleFunc("/api/v1/refresh", handler.RefreshToken)
	log.Printf("Server starting on %s", config.HTTPPort)
	go func(){
		if err := http.ListenAndServe(":"+config.HTTPPort, nil); err != nil {
			panic(err)
		}
	}()
	grpcServer := grpc.NewServer()
	authgRPCServer := grpcserver.NewServer(authService)
	authgRPCServer.RegisterServer(grpcServer)
	log.Printf("gRPC server starting on %s", config.GRPCPort)

	grpcListener, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		panic(err)
	}
	if err := grpcServer.Serve(grpcListener); err != nil {
		panic(err)
	}
}
