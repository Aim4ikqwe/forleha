package main

import (
	"context"
	"os/signal"
	"syscall"

	"forleha/internal/config"
	"forleha/internal/notification/events"
	"forleha/pkg/kafka"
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
	handlerKafka := &events.ConsumerHandler{}
	if err := consumer.Start(ctx, []string{config.Kafka.TopicRegister}, handlerKafka); err != nil {
		panic(err)
	}
}