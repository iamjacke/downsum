# ==== s6-overlay download stage ====
FROM alpine:3.21 AS s6-download
ARG S6_OVERLAY_VERSION=3.2.0.2
RUN apk add --no-cache xz curl && \
    curl -sSL "https://github.com/just-containers/s6-overlay/releases/download/v${S6_OVERLAY_VERSION}/s6-overlay-noarch.tar.xz" \
         -o /tmp/s6-noarch.tar.xz && \
    curl -sSL "https://github.com/just-containers/s6-overlay/releases/download/v${S6_OVERLAY_VERSION}/s6-overlay-x86_64.tar.xz" \
         -o /tmp/s6-arch.tar.xz && \
    curl -sSL "https://github.com/just-containers/s6-overlay/releases/download/v${S6_OVERLAY_VERSION}/s6-overlay-symlinks-noarch.tar.xz" \
         -o /tmp/s6-symlinks.tar.xz && \
    mkdir -p /s6root && \
    tar -C /s6root -Jxpf /tmp/s6-noarch.tar.xz && \
    tar -C /s6root -Jxpf /tmp/s6-arch.tar.xz && \
    tar -C /s6root -Jxpf /tmp/s6-symlinks.tar.xz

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

# Copy s6-overlay
COPY --from=s6-download /s6root /

# Copy Litestream binary
COPY --from=litestream /usr/local/bin/litestream /usr/local/bin/litestream

# Copy binary from builder
COPY --from=builder /app/app .

# Copy configuration and database migrations
COPY --from=builder /app/config ./config
COPY --from=builder /app/db ./db

# Copy Litestream config
COPY litestream.yml /etc/litestream.yml

# Copy s6 service definitions and scripts
COPY etc/ /etc/

# Create directories for runtime data
RUN mkdir -p /app/data && \
    mkdir -p /app/storage && \
    mkdir -p /tmp/yt-dlp && \
    chmod +x /etc/s6-overlay/scripts/litestream-restore.sh && \
    chmod +x /etc/s6-overlay/s6-rc.d/svc-litestream/run && \
    chmod +x /etc/s6-overlay/s6-rc.d/svc-litestream/finish && \
    chmod +x /etc/s6-overlay/s6-rc.d/svc-app/run && \
    chmod +x /etc/s6-overlay/s6-rc.d/svc-app/finish

EXPOSE 8080

# s6-overlay runs as root (PID 1), drops to appuser per-service via s6-setuidgid
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser && \
    chown -R appuser:appuser /app && \
    chown -R appuser:appuser /tmp/yt-dlp

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget --spider -q http://localhost:8080/health || exit 1

ENTRYPOINT ["/init"]
