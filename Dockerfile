# syntax=docker/dockerfile:1

# === Builder stage: Go + Frontend + yt-dlp + just ===
FROM golang:1.23-alpine as builder

# Install build tools: git, npm, nodejs, python3, pip, just, yt-dlp, etc.
RUN apk add --no-cache \
      git \
      npm \
      nodejs \
      python3 \
      py3-pip \
      curl \
      bash

# Install just (universal command runner)
RUN curl -sSL https://just.systems/install.sh | bash -s -- --to /usr/local/bin

# Install yt-dlp (Python version is preferred for compatibility)
RUN pip3 install --upgrade pip && pip3 install yt-dlp

WORKDIR /app

# Copy project files
COPY backend/ ./backend/
COPY storage/ ./storage/
COPY frontend/ ./frontend/
COPY justfile ./
COPY package.json ./
COPY package-lock.json ./

# Build frontend
RUN just build-frontend

# Build backend
WORKDIR /app/backend
RUN go mod tidy
RUN go build -o app .

# === Final image ===
FROM alpine:latest

# Install runtime dependencies (python3, just, yt-dlp for CLI tools etc.)
RUN apk add --no-cache python3 py3-pip curl bash
RUN curl -sSL https://just.systems/install.sh | bash -s -- --to /usr/local/bin
RUN pip3 install yt-dlp

WORKDIR /app
COPY --from=builder /app/backend/app .
COPY --from=builder /app/frontend/dist ./frontend/dist
COPY --from=builder /app/storage ./storage
COPY --from=builder /app/justfile ./
COPY --from=builder /app/backend/.env .env

EXPOSE 8080

CMD ["./app"]