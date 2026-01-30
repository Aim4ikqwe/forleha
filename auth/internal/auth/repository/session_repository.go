package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type SessionRepository struct {
	client *redis.Client
}

func NewSessionRepository(client *redis.Client) *SessionRepository {
	return &SessionRepository{client: client}
}
func (r *SessionRepository) SaveRefreshToken(ctx context.Context, refreshToken string, userId uuid.UUID, ttl time.Duration) error {
	if err := r.client.Set(ctx, refreshToken, userId.String(), ttl).Err(); err != nil {
		return err
	}
	return nil
}
func (r *SessionRepository) GetUserIdByRefreshToken(ctx context.Context, refreshToken string) (uuid.UUID, error) {
	userId, err := r.client.Get(ctx, refreshToken).Result()
	if err != nil {
		return uuid.UUID{}, err
	}
	return uuid.Parse(userId)
}
func (r *SessionRepository) DeleteRefreshToken(ctx context.Context, refreshToken string) error {
	if err := r.client.Del(ctx, refreshToken).Err(); err != nil {
		return err
	}
	return nil
}
func (r *SessionRepository) Health(ctx context.Context) error {
	if err := r.client.Ping(ctx).Err(); err != nil {
		return err
	}
	return nil
}

