# syntax=docker/dockerfile:1
FROM golang:1.23-alpine as builder

WORKDIR /app
COPY backend/ ./backend/
COPY storage/ ./storage/
WORKDIR /app/backend

RUN go mod tidy
RUN go build -o app .

# --- Final image
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/backend/app .
COPY .env .env

EXPOSE 8080

CMD ["./app"]