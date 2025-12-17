FROM golang:1.23-alpine AS builder

WORKDIR /app

# Устанавливаем зависимости для компиляции
RUN apk add --no-cache gcc musl-dev

# Копируем исходный код
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Собираем приложение
RUN go build -o main ./cmd/main.go

FROM alpine:latest

WORKDIR /root/

# Устанавливаем минимальные зависимости для работы
RUN apk add --no-cache ca-certificates

COPY --from=builder /app/main .

EXPOSE 8081

CMD ["./main"]
