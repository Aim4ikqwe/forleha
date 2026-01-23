package main

import (
	"fmt"
	auth "forleha/internal/auth/service"
	"forleha/internal/config"
	"forleha/internal/auth/transport"
	"forleha/internal/auth/repository"
	"forleha/pkg/jwt"
	"forleha/pkg/postgres"
	"log"
	"net/http"
	"time"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}
	fmt.Println(config)
	postgresClient , err := postgres.NewPostgres(&config.Postgres)
	if err != nil {
		panic(err)
	}
	fmt.Println(postgresClient)
	jwtService := jwt.NewJWTService(config.JWT.PrivateKeyPath, config.JWT.PublicKeyPath)
	if jwtService == nil {
		panic("Не удалось создать JWT сервис")
	}
	ttl, _ := time.ParseDuration(config.JWT.AccessTokenExpiration)
	userRepo := repository.NewUserRepository(postgresClient)
	authService := auth.NewAuthService(userRepo,userRepo, jwtService, ttl)
	handler := transport.NewHandler(authService)
	http.HandleFunc("/api/v1/register", handler.Register)
	http.HandleFunc("/api/v1/login", handler.Login)

	log.Printf("Server starting on %s", config.HTTPPort)
	if err := http.ListenAndServe(":"+config.HTTPPort, nil); err != nil {
		panic(err)
	}
}
