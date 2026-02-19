# ==== Golang build stage ====
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache \
    gcc \
    musl-dev \
    sqlite-libs \
    git

WORKDIR /app

# Copy Go modules for dependency caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -o app ./cmd/server

# ==== Litestream stage ====
FROM litestream/litestream:0.5 AS litestream

# ==== Final runtime image ====
FROM alpine:3.21

# Install runtime dependencies
RUN apk add --no-cache \
    sqlite-libs \
    ca-certificates \
    tzdata \
    python3 \
    py3-pip \
    ffmpeg && \
    pip3 install --no-cache-dir --break-system-packages yt-dlp

WORKDIR /app

# Copy Litestream binary
COPY --from=litestream /usr/local/bin/litestream /usr/local/bin/litestream

# Copy binary from builder
COPY --from=builder /app/app .

# Copy configuration and database migrations
COPY --from=builder /app/config ./config
COPY --from=builder /app/db ./db
COPY --from=builder /app/storage ./storage

# Copy Litestream config and entrypoint
COPY litestream.yml /etc/litestream.yml
COPY scripts/entrypoint.sh /app/entrypoint.sh

# Create directories for runtime data
RUN mkdir -p /data && \
    mkdir -p /tmp/yt-dlp && \
    chmod +x /app/entrypoint.sh

EXPOSE 8080

# Run as non-root user for security
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser && \
    chown -R appuser:appuser /app && \
    chown -R appuser:appuser /data && \
    chown -R appuser:appuser /tmp/yt-dlp

USER appuser

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --spider -q http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/entrypoint.sh"]
