#!/bin/bash

export PATH="/opt/homebrew/opt/postgresql@16/bin:$PATH"
export PGPASSWORD="r6IoCnm1HdogQqGu"

HOST="db.ihvzayhlnvwfauvbgino.supabase.co"

echo "=========================================="
echo "Тест подключения к PostgreSQL через IPv6"
echo "=========================================="
echo ""

echo "=== Тест 1: Прямое подключение (порт 5432) ==="
psql -h $HOST -p 5432 -U postgres -d postgres -c "SELECT version();" 2>&1 | head -10

echo ""
echo "=== Тест 2: Transaction mode (порт 6543) ==="
psql -h $HOST -p 6543 -U postgres -d postgres -c "SELECT version();" 2>&1 | head -10

echo ""
echo "=== Тест 3: С указанием IPv6 напрямую ==="
psql -h "[2a05:d018:135e:164b:525:a607:a6ad:6c9d]" -p 5432 -U postgres -d postgres -c "SELECT version();" 2>&1 | head -10

echo ""
echo "=========================================="
