#!/bin/bash

PASSWORD="r6IoCnm1HdogQqGu"
HOST="db.ihvzayhlnvwfauvbgino.supabase.co"

echo "Testing different SSL modes for Supabase PostgreSQL..."
echo ""

for SSLMODE in disable require prefer verify-ca verify-full; do
    echo "=== Testing sslmode=$SSLMODE ==="
    export SUPABASE_DB_URL="postgresql://postgres:${PASSWORD}@${HOST}:5432/postgres?sslmode=${SSLMODE}"
    timeout 10 go run ./cmd/supabase_inspect 2>&1 | head -5
    echo ""
done
