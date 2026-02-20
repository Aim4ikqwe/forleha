# forleha

Микросервисный backend на Go из двух сервисов:
- `auth` — регистрация, логин, refresh/logout, профиль, reset password.
- `notification` — отправка уведомлений, история, статус, обработка событий из Kafka.

Инфраструктура: PostgreSQL, Redis, Kafka, Docker Compose.

## Архитектура

- `auth`:
  - HTTP API на `:8080`
  - gRPC API на `:50051`
  - хранение пользователей в PostgreSQL
  - refresh-сессии в Redis
  - JWT access/refresh
  - outbox-паттерн для событий в Kafka (`user_registered`, `password_reset`)
- `notification`:
  - HTTP API на `:8081`
  - gRPC API на `:50052`
  - consumer Kafka по темам `user_registered`, `password_reset`
  - `processed_events` для идемпотентности
  - notification outbox + relay для надёжной доставки
  - провайдеры: email, sms, push

## Структура репозитория
  
- `auth/` — сервис авторизации
- `notification/` — сервис уведомлений
- `docker-compose.yml` — локальное окружение
- `Makefile` — команды запуска, миграций и тестов

## Требования

- Docker + Docker Compose
- GNU Make
- Go `1.25` (если запускать без Docker)

## Быстрый старт (Docker)

1. Проверьте переменные в `auth/.env` и `notification/.env`.
2. Поднимите сервисы:

```bash
make up-build
```

3. Проверка состояния:

```bash
make ps
make logs
```

4. Остановка:

```bash
make down
```

## Полезные команды

```bash
make up                     # старт auth + notification
make up-build               # старт с пересборкой
make migrate-up             # применить миграции обоих сервисов
make migrate-down           # откатить миграции обоих сервисов
make test                   # тесты auth + notification
make postgres               # psql внутрь контейнера БД
make down-v                 # стоп + удаление volumes
```

## Конфигурация

### `auth/.env`

- `HTTP_PORT` — HTTP порт (по умолчанию `8080`)
- `GRPC_PORT` — gRPC порт (по умолчанию `50051`)
- `POSTGRES_DSN` — строка подключения к PostgreSQL
- `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB` — Redis
- `KAFKA_BROKERS` — список брокеров через запятую
- `KAFKA_TOPIC_REGISTER` — тема регистрации (`user_registered`)
- `KAFKA_TOPIC_PASSWORD_RESET` — тема reset password (`password_reset`)
- `JWT_PRIVATE_KEY_PATH`, `JWT_PUBLIC_KEY_PATH` — пути до ключей
- `ACCESS_TOKEN_EXPIRATION`, `REFRESH_TOKEN_EXPIRATION` — TTL токенов

Генерация ключей (локально, при необходимости):

```bash
cd auth
go run cmd/genkeys/main.go
```

### `notification/.env`

- `NOTIFICATION_HTTP_PORT` — HTTP порт (по умолчанию `8081`)
- `NOTIFICATION_GRPC_PORT` — gRPC порт (по умолчанию `50052`)
- `AUTH_SERVICE_ADDR` — адрес gRPC auth-сервиса
- `POSTGRES_DSN` — строка подключения к PostgreSQL
- `KAFKA_BROKERS` — список брокеров через запятую
- `KAFKA_TOPIC_REGISTER` — тема регистрации
- `KAFKA_TOPIC_PASSWORD_RESET` — тема reset password
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` — SMTP
- `SMS_API_KEY`, `SMS_API_URL` — SMS провайдер
- `FCM_SERVER_KEY` — push (FCM)

## HTTP API

### Auth (`http://localhost:8080`)

- `POST /api/v1/register`
- `POST /api/v1/login`
- `POST /api/v1/logout`
- `POST /api/v1/refresh`
- `GET /api/v1/profile`
- `POST /api/v1/request-password-reset`
- `POST /api/v1/confirm-password-reset`
- `GET /api/v1/health`
- `GET /api/v1/ready`

### Notification (`http://localhost:8081`)

- `POST /api/v1/notifications/send`
- `GET /api/v1/notifications/history`
- `GET /api/v1/notifications/{id}`
- `GET /api/v1/health`
- `GET /api/v1/ready`

## gRPC

- `auth`: `localhost:50051`
- `notification`: `localhost:50052`

Proto-сгенерированные файлы:
- `auth/pkg/gen/auth/`
- `notification/pkg/gen/auth/`
- `notification/pkg/gen/notification/`

## Локальный запуск без Docker

Нужно отдельно поднять PostgreSQL, Redis и Kafka, затем:

```bash
cd auth
go run ./cmd/auth
```

```bash
cd notification
go run ./cmd/notification
```

Миграции:

```bash
cd auth
go run ./cmd/migrator

cd ../notification
go run ./cmd/migrator
```

## Тесты

```bash
make test
```

Или по сервисам:

```bash
make test-auth
make test-notification
```

## Примечания

- В `notification/.env` должны быть рабочие SMTP/SMS/FCM креды, иначе отправка может падать и уходить в retry.
- Если стартуете в Docker, адреса вида `localhost` внутри контейнеров не подходят; используются значения из `docker-compose.yml` (например `auth:50051`, `kafka:9092`, `db:5432`).
- Для продакшена вынесите секреты из `.env` и не храните чувствительные ключи в репозитории.
