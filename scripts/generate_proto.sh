#!/bin/bash

# Скрипт для генерации Go кода из protobuf файлов

set -e

echo "🔄 Генерация Go кода из protobuf..."

# Создаём директорию для сгенерированного кода
mkdir -p pkg/gen/auth
mkdir -p pkg/gen/notification
mkdir -p pkg/gen/events

# Генерация с помощью buf (рекомендуемый способ)
if command -v buf &> /dev/null; then
    echo "Используем buf..."
    buf generate
    echo "✅ Генерация завершена!"
    exit 0
fi

# Альтернативная генерация через protoc
echo "buf не найден, используем protoc..."

# Проверяем наличие protoc
if ! command -v protoc &> /dev/null; then
    echo "❌ protoc не установлен!"
    echo "Установите protoc: https://grpc.io/docs/protoc-installation/"
    exit 1
fi

# Проверяем наличие плагинов
if ! command -v protoc-gen-go &> /dev/null; then
    echo "Устанавливаем protoc-gen-go..."
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
fi

if ! command -v protoc-gen-go-grpc &> /dev/null; then
    echo "Устанавливаем protoc-gen-go-grpc..."
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
fi

# Генерация для auth
protoc --proto_path=protos \
    --go_out=pkg/gen --go_opt=paths=source_relative \
    --go-grpc_out=pkg/gen --go-grpc_opt=paths=source_relative \
    protos/auth/auth.proto

# Генерация для notification
protoc --proto_path=protos \
    --go_out=pkg/gen --go_opt=paths=source_relative \
    --go-grpc_out=pkg/gen --go-grpc_opt=paths=source_relative \
    protos/notification/notification.proto

# Генерация для events
protoc --proto_path=protos \
    --go_out=pkg/gen --go_opt=paths=source_relative \
    --go-grpc_out=pkg/gen --go-grpc_opt=paths=source_relative \
    protos/events/events.proto

echo "✅ Генерация завершена!"
