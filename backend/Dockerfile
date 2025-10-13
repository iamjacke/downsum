# ==== Golang build stage ====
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

COPY go.mod go.sum ./
RUN go mod download

COPY . .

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
COPY --from=builder /app/app .
COPY --from=builder /app/config ./config
COPY --from=builder /app/config.yaml .
COPY --from=builder /app/data ./data
COPY --from=builder /app/storage ./storage
COPY --from=builder /app/db ./db
COPY --from=builder /app/justfile ./justfile

EXPOSE 8080

CMD ["./app"]
