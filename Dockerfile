# Стейдж 1: Сборка
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем остальной код и собираем статический бинарник
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o taskmanager ./cmd/taskmanager/main.go

# Стейдж 2: Легковесный продакшен-образ
FROM alpine:3.19

WORKDIR /app

# Копируем бинарник и файлы миграций из первого стейджа
COPY --from=builder /app/taskmanager .
COPY --from=builder /app/pkg/db/migrations ./pkg/db/migrations

# Безопасность: запускаем от имени непривилегированного пользователя
RUN adduser -D appuser
USER appuser

EXPOSE 8080

CMD ["./taskmanager"]