SHELL := powershell.exe
.SHELLFLAGS := -NoProfile -ExecutionPolicy Bypass -Command

.PHONY: help up up-build down down-v ps logs clean-orphans \
	migrate-up migrate-auth-up migrate-notification-up \
	migrate-auth-down migrate-notification-down migrate-down \
	test test-auth test-notification postgres

help:
	@Write-Host "Available targets:"
	@Write-Host "  make up                    - start auth + notification"
	@Write-Host "  make up-build              - build and start auth + notification"
	@Write-Host "  make down                  - stop and remove containers"
	@Write-Host "  make down-v                - stop and remove containers + volumes"
	@Write-Host "  make ps                    - list project containers"
	@Write-Host "  make logs                  - follow auth + notification logs"
	@Write-Host "  make clean-orphans         - remove orphan containers"
	@Write-Host "  make migrate-up            - apply auth + notification migrations"
	@Write-Host "  make migrate-down          - rollback all auth + notification migrations"
	@Write-Host "  make test                  - run tests in auth + notification"
	@Write-Host "  make postgres              - open psql in db container"

up:
	docker compose up -d auth notification

up-build:
	docker compose up -d --build auth notification

down:
	docker compose down

down-v:
	docker compose down -v --remove-orphans

ps:
	docker compose ps

logs:
	docker compose logs -f --tail=200 auth notification

clean-orphans:
	docker compose down --remove-orphans

migrate-up: migrate-auth-up migrate-notification-up

migrate-auth-up:
	docker compose up auth-migrate

migrate-notification-up:
	docker compose up notification-migrate

migrate-down: migrate-auth-down migrate-notification-down

migrate-auth-down:
	docker compose run --rm auth-migrate -path=/migrations/ '-database=postgres://postgres:postgres@db:5432/forleha?sslmode=disable&x-migrations-table=schema_migrations_auth' down -all

migrate-notification-down:
	docker compose run --rm notification-migrate -path=/migrations/ '-database=postgres://postgres:postgres@db:5432/forleha?sslmode=disable&x-migrations-table=schema_migrations_notification' down -all

test: test-auth test-notification

test-auth:
	cd auth; go test ./...

test-notification:
	cd notification; go test ./...

postgres:
	docker compose exec db psql -U postgres -d forleha
