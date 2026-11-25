# Build stage
FROM golang:alpine AS builder

WORKDIR /app

# Install git and ca-certificates for downloading dependencies
RUN apk add --no-cache git ca-certificates

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the runner binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/runner ./cmd/runner

# Final minimal runtime image
FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/bin/runner /app/runner
COPY --from=builder /app/a.log /app/a.log
COPY --from=builder /app/example.log /app/example.log

ENV S3_ENDPOINT="minio:9000" \
    S3_USE_SSL="false" \
    S3_BUCKET_NAME="rtc-logs"

ENTRYPOINT ["/app/runner"]
