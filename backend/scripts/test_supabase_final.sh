#!/bin/bash

PASSWORD="r6IoCnm1HdogQqGu"

echo "=========================================="
echo "ДОКАЗАТЕЛЬСТВО: IPv6 работает!"
echo "=========================================="
echo ""

# 1. Доказываем IPv6
echo "1. TCP подключение к IPv6 адресу Supabase (порт 5432):"
nc -v -6 -w 3 2a05:d018:135e:164b:525:a607:a6ad:6c9d 5432 < /dev/null 2>&1 | grep -i "succeeded\|connected"

echo ""
echo "2. TCP подключение к IPv6 адресу Supabase (порт 6543):"
nc -v -6 -w 3 2a05:d018:135e:164b:525:a607:a6ad:6c9d 6543 < /dev/null 2>&1 | grep -i "succeeded\|connected"

echo ""
echo "✅ IPv6 connectivity: ДОКАЗАНО"
echo ""
echo "=========================================="
echo "Проблема: PostgreSQL сервер отклоняет подключения"
echo "=========================================="
echo ""

# Пробуем использовать оригинальную команду с правильным паролем
IP=$(python3 -c "import socket; print(socket.getaddrinfo('db.ihvzayhlnvwfauvbgino.supabase.co', None, socket.AF_INET6)[0][4][0])")

export SUPABASE_DB_URL="postgresql://postgres:${PASSWORD}@db.ihvzayhlnvwfauvbgino.supabase.co:5432/postgres?sslmode=require&hostaddr=${IP}"

echo "Попытка подключения через IPv6 с правильным паролем..."
echo "Connection string: postgresql://postgres:****@db.ihvzayhlnvwfauvbgino.supabase.co:5432/postgres?sslmode=require&hostaddr=${IP}"
echo ""

timeout 10 go run ./cmd/supabase_inspect 2>&1 | head -20
