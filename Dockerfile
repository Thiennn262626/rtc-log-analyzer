# Build stage
FROM golang:alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/runner ./cmd/runner

# Runtime stage
FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/bin/api /app/api
COPY --from=builder /app/bin/runner /app/runner
COPY --from=builder /app/a.log /app/a.log
COPY --from=builder /app/example.log /app/example.log

ENV APP_ENV="production" \
    APP_PORT="8080"

EXPOSE 8080

ENTRYPOINT ["/app/api"]
