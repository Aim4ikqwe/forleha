package redis

import (
	"context"
	"github.com/redis/go-redis/v9"
	"forleha/internal/config"
)

func NewRedis(config *config.Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     config.Redis.Addr,
		Password: config.Redis.Password,
		DB:       config.Redis.DB,
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		panic(err)
	}
	return client, nil
}