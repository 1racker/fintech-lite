FROM golang:1.25-alpine AS builder

RUN apk add --no-cache build-base gcc musl-dev sqlite-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-w -s" -o fintech-lite ./cmd/fintech-lite

FROM alpine:latest

RUN apk add --no-cache sqlite libc6-compat && \
    adduser -D -g '' appuser && \
    mkdir -p /app/data && \
    chown -R appuser:appuser /app

USER appuser
WORKDIR /app

COPY --from=builder --chown=appuser:appuser /app/fintech-lite .

RUN mkdir -p data && chown appuser:appuser data

EXPOSE 8080

CMD ["./fintech-lite"]