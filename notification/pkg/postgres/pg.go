package postgres

import (
	"context"
	"notification/internal/config"

	"github.com/jackc/pgx/v5"
)

func NewPostgres(config *config.PostgresConfig) (*pgx.Conn, error) {
	conn, err := pgx.Connect(context.Background(), config.DSN)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(context.Background()); err != nil {
		return nil, err
	}
	return conn, nil

}
