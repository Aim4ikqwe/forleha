package main

import (
	"context"
	"os/signal"
	"syscall"

	"forleha/internal/config"
	"forleha/internal/notification/events"
	"forleha/internal/notification/repository"
	"forleha/internal/notification/service"
	"forleha/pkg/kafka"
	"forleha/pkg/postgres"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}
	consumer, err := kafka.NewConsumer(config.Kafka.Brokers)
	if err != nil {
		panic(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	db, err := postgres.NewPostgres(&config.Postgres)
	if err != nil {
		panic(err)
	}
	repo := repository.NewNotificationRepository(db)
	sender := service.NewNotificationService(repo)
	handlerKafka := events.NewConsumerHandler(sender)
	if err := consumer.Start(ctx, []string{config.Kafka.TopicRegister}, handlerKafka); err != nil {
		panic(err)
	}
}