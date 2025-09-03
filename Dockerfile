FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git bash gcc musl-dev

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the API server
RUN go build -o main ./cmd/api

# Build the transaction processor
RUN go build -o processor ./cmd/processor

# Build tests
RUN go test -c -o unit-test ./tests/unit/...
RUN go test -c -o integration-test ./tests/integration/...
RUN go test -c -o feature-test ./tests/feature/...

# Final stage
FROM alpine:3.18

WORKDIR /app

# Install dependencies
RUN apk add --no-cache bash postgresql-client

# Copy binaries from builder
COPY --from=builder /app/main .
COPY --from=builder /app/processor .
COPY --from=builder /app/unit-test .
COPY --from=builder /app/integration-test .
COPY --from=builder /app/feature-test .

# Copy wait-for-it script first
COPY scripts/wait-for-it.sh /usr/local/bin/
RUN chmod +x /usr/local/bin/wait-for-it.sh

# Copy other initialization scripts
COPY scripts/ /scripts/
RUN chmod +x /scripts/*.sh

# Create non-root user
RUN adduser -D -g '' appuser
USER appuser

# Health check
HEALTHCHECK --interval=30s --timeout=30s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

EXPOSE 8080

CMD ["./main"]