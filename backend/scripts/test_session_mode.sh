#!/bin/bash

PASSWORD="r6IoCnm1HdogQqGu"

echo "Testing different connection modes..."
echo ""

echo "=== Session Mode через Pooler (IPv4) ==="
export SUPABASE_DB_URL="postgresql://postgres.ihvzayhlnvwfauvbgino:${PASSWORD}@aws-0-eu-central-1.pooler.supabase.com:5432/postgres"
timeout 15 go run ./cmd/supabase_inspect 2>&1 | head -10
echo ""

echo "=== Session Mode через Pooler (IPv6 if available) ==="  
# Попробуем узнать, есть ли у pooler IPv6
dig AAAA aws-0-eu-central-1.pooler.supabase.com @8.8.8.8 +short | head -3

