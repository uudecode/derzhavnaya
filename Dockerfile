FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server cmd/server/main.go


# Этап 2: Финальный минималистичный образ
FROM alpine:3.25

# Добавляем часовые пояса и сертификаты (нужны для S3/HTTPS)
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 app \
    && adduser -S -D -H -u 10001 -G app app

WORKDIR /app

COPY --from=builder --chmod=0555 /app/server .
COPY --from=builder --chmod=0444 /app/config.toml .
COPY --chmod=0444 glossary.json /glossary.json
RUN chmod 0555 /app /app/server \
    && chmod 0444 /app/config.toml /glossary.json
USER 10001:10001
EXPOSE 8080
CMD ["./server"]
