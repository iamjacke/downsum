FROM golang:1.22 AS builder

WORKDIR /app
COPY . .
RUN go build -o app ./backend/main.go

FROM python:3.11-slim

# Установим зависимости Python
RUN apt-get update && apt-get install -y ffmpeg
COPY --from=builder /app/app /app/app
COPY ./scripts /app/scripts
COPY ./storage /app/storage
COPY ./main.py /app/main.py
WORKDIR /app

# Установим необходимые библиотеки Python
RUN pip install --no-cache-dir youtube_dl

ENV PORT=8080
EXPOSE 8080

CMD ["./app"]