#!/bin/bash

IPV6_ADDR="2a05:d018:135e:164b:525:a607:a6ad:6c9d"
HOST="db.ihvzayhlnvwfauvbgino.supabase.co"

echo "=========================================="
echo "Проверка IPv6 подключения к Supabase"
echo "=========================================="
echo ""

echo "Цель: $HOST"
echo "IPv6: $IPV6_ADDR"
echo ""

echo "=== 1. Ping IPv6 адреса (5 пакетов) ==="
ping6 -c 5 $IPV6_ADDR

echo ""
echo "=== 2. TCP подключение к порту 5432 ==="
nc -v -6 -w 5 $IPV6_ADDR 5432 < /dev/null

echo ""
echo "=== 3. TCP подключение к порту 6543 ==="
nc -v -6 -w 5 $IPV6_ADDR 6543 < /dev/null

echo ""
echo "=== 4. Проверка PostgreSQL протокола ==="
# Отправляем PostgreSQL startup message
timeout 5 bash -c "echo -ne '\x00\x00\x00\x08\x04\xd2\x16\x2f' | nc -6 $IPV6_ADDR 5432" 2>&1 | head -10 || echo "Connection closed"

echo ""
echo "=== 5. Traceroute к IPv6 адресу ==="
traceroute6 -m 10 $IPV6_ADDR 2>&1 | head -15

echo ""
echo "=========================================="
echo "Итоги:"
echo "=========================================="
