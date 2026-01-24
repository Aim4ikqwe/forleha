package main

import (
    "forleha/internal/config"
    "log"
    "github.com/golang-migrate/migrate/v4"
    _ "github.com/golang-migrate/migrate/v4/database/postgres" 
    _ "github.com/golang-migrate/migrate/v4/source/file"      
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}
	m, err := migrate.New("file://migrations", config.Postgres.DSN)
	if err != nil {
		panic(err)
	}
	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			log.Println("No changes")
			return
		} else {
			panic(err)
		}
	} else {
		log.Println("Миграциии применены")
	}
}