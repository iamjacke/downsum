# ==== Node build stage (frontend) ====
FROM node:20-alpine as nodebuilder

WORKDIR /app/frontend

COPY frontend/package.json frontend/package-lock.json ./
RUN npm cache clean --force && npm install

COPY frontend/ ./
RUN npm run build

# ==== Golang build stage (backend + copy frontend dist) ====
FROM golang:1.23-alpine as builder

RUN apk add --no-cache gcc musl-dev
RUN apk add --no-cache git python3 py3-pip curl bash
RUN apk add --no-cache sqlite-libs

# Install just (universal command runner)
RUN curl -sSL https://just.systems/install.sh | bash -s -- --to /usr/local/bin

# Install yt-dlp
RUN python3 -m venv /venv
RUN /venv/bin/pip install --upgrade pip && /venv/bin/pip install yt-dlp

WORKDIR /app

COPY backend/ ./backend/
COPY storage/ ./storage/
COPY justfile ./
COPY backend/config/prod.yaml ./backend/config/
COPY backend/config/dev.yaml ./backend/config/
COPY backend/config.yaml ./backend/
COPY backend/db/ ./backend/db/

# Build backend
WORKDIR /app/backend
RUN go mod tidy
RUN CGO_ENABLED=1 go build -o app ./cmd/server

# ==== Final runtime image ====
FROM alpine:latest

RUN apk add --no-cache sqlite-libs
RUN apk add --no-cache python3 py3-pip curl bash
RUN curl -sSL https://just.systems/install.sh | bash -s -- --to /usr/local/bin
RUN python3 -m venv /venv
RUN /venv/bin/pip install --upgrade pip && /venv/bin/pip install yt-dlp

WORKDIR /app
COPY --from=builder /app/backend/app .
COPY --from=nodebuilder /app/frontend/dist ./frontend/dist
COPY --from=builder /app/storage ./storage
COPY --from=builder /app/justfile ./
#COPY --from=builder /app/backend/.env .env
COPY --from=builder /app/backend/config.yaml .
COPY --from=builder /app/backend/data/storage ./data/storage
COPY --from=builder /app/storage ./data/storage
COPY --from=builder /app/backend/db/ ./db/

EXPOSE 8080

CMD ["./app"]
