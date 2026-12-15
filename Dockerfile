FROM golang:1.26.12-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server cmd/server/main.go


# Prepare the runtime tree here: scratch has no shell or chmod.
# Time zone data is embedded by internal/schedule (time/tzdata).
RUN mkdir -p /runtime/app /runtime/etc/ssl/certs /runtime/tmp \
    && cp /app/server /app/config.toml /runtime/app/ \
    && cp /app/glossary.json /runtime/glossary.json \
    && cp /etc/ssl/certs/ca-certificates.crt /runtime/etc/ssl/certs/ \
    && chmod 0555 /runtime /runtime/app /runtime/app/server \
    && chmod 0755 /runtime/etc /runtime/etc/ssl /runtime/etc/ssl/certs \
    && chmod 0444 /runtime/app/config.toml /runtime/glossary.json /runtime/etc/ssl/certs/ca-certificates.crt \
    && chmod 1777 /runtime/tmp

FROM scratch
COPY --from=builder /runtime/ /
WORKDIR /app
USER 10001:10001
EXPOSE 8080
CMD ["./server"]
