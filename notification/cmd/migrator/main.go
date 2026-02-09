package main

import (
	"log/slog"
	"notification/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	m, err := migrate.New("file://migrations", cfg.Postgres.DSN)
	if err != nil {
		panic(err)
	}

	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			slog.Info("Изменений нет")
			return
		}
		panic(err)
	}

	slog.Info("Миграции применены")
}
