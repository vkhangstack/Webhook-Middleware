# Multi-stage Dockerfile using Debian
# Stage 1: Build the Go application
FROM golang:1.25.3-bookworm AS builder

# Set working directory
WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the entire source code
COPY . .

# Build the application
# CGO is required for SQLite
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o webhook-server ./cmd/server

# Stage 2: Create the runtime image
FROM debian:bookworm-slim

# Install runtime dependencies
RUN apt-get update && apt-get install -y \
    ca-certificates \
    sqlite3 \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user for security
RUN useradd -m -u 1000 -s /bin/bash appuser

# Create necessary directories
RUN mkdir -p /app/data && chown -R appuser:appuser /app

# Set working directory
WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/webhook-server .

# Copy any additional files if needed (optional)
# COPY --from=builder /app/config ./config

# Change ownership to non-root user
RUN chown appuser:appuser /app/webhook-server

# Switch to non-root user
USER appuser

# Expose the application port
EXPOSE 8080

# Run the application
CMD ["/app/webhook-server"]
