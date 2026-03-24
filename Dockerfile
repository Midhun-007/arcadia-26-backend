# --------------- BUILD STAGE --------------- #
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git make

# Download modules efficiently
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=0 for static binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o arcadia_server .

# ------------------- DEV ------------------- #
FROM golang:1.24-alpine AS dev

WORKDIR /app

# Install git and make for dev tools
RUN apk add --no-cache git make curl

# Install air for hot reload (binary release is faster/reliable)
RUN go install github.com/air-verse/air@latest

# Copy dependency files first
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Setup entrypoint script
COPY scripts/entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

# Expose port
EXPOSE 3000

ENTRYPOINT ["entrypoint.sh"]
CMD ["air", "-c", ".air.toml"]

# ----------------- DOCKER ------------------ #
FROM alpine:3.19 AS docker

WORKDIR /app

# Create a non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Copy binary from builder
COPY --from=builder /app/arcadia_server /usr/local/bin/arcadia_server
COPY --from=builder /app/config.json .
COPY --from=builder /app/.env .
COPY --from=builder /app/scripts/entrypoint.sh /usr/local/bin/entrypoint.sh

# Ensure proper permissions
RUN chmod +x /usr/local/bin/entrypoint.sh /usr/local/bin/arcadia_server && \
    mkdir -p /app/logs && \
    chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

EXPOSE 3000

ENTRYPOINT ["entrypoint.sh"]
CMD ["/usr/local/bin/arcadia_server"]
