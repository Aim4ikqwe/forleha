@echo off
REM Скрипт для генерации Go кода из protobuf файлов (Windows)

echo 🔄 Генерация Go кода из protobuf...

REM Создаём директории для сгенерированного кода
if not exist "pkg\gen\auth" mkdir pkg\gen\auth
if not exist "pkg\gen\notification" mkdir pkg\gen\notification
if not exist "pkg\gen\events" mkdir pkg\gen\events

REM Пробуем использовать buf
where buf >nul 2>nul
if %ERRORLEVEL% EQU 0 (
    echo Используем buf...
    buf generate
    echo ✅ Генерация завершена!
    exit /b 0
)

echo buf не найден, используем protoc...

REM Проверяем наличие protoc
where protoc >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo ❌ protoc не установлен!
    echo Установите protoc: https://grpc.io/docs/protoc-installation/
    exit /b 1
)

REM Устанавливаем плагины если их нет
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

REM Генерация для auth
protoc --proto_path=protos ^
    --go_out=pkg/gen --go_opt=paths=source_relative ^
    --go-grpc_out=pkg/gen --go-grpc_opt=paths=source_relative ^
    protos/auth/auth.proto

REM Генерация для notification
protoc --proto_path=protos ^
    --go_out=pkg/gen --go_opt=paths=source_relative ^
    --go-grpc_out=pkg/gen --go-grpc_opt=paths=source_relative ^
    protos/notification/notification.proto

REM Генерация для events
protoc --proto_path=protos ^
    --go_out=pkg/gen --go_opt=paths=source_relative ^
    --go-grpc_out=pkg/gen --go-grpc_opt=paths=source_relative ^
    protos/events/events.proto

echo ✅ Генерация завершена!
