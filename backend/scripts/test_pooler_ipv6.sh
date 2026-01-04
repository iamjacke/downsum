#!/bin/bash

PASSWORD="r6IoCnm1HdogQqGu"

echo "Testing Supabase connection through different endpoints..."
echo ""

# Try transaction mode (port 6543)
echo "=== Transaction mode (port 6543) ==="
export SUPABASE_DB_URL="postgresql://postgres.ihvzayhlnvwfauvbgino:${PASSWORD}@aws-0-eu-central-1.pooler.supabase.com:6543/postgres"
timeout 10 go run ./cmd/supabase_inspect 2>&1 | head -5
echo ""

# Try session mode (port 5432) 
echo "=== Session mode (port 5432) ==="
export SUPABASE_DB_URL="postgresql://postgres.ihvzayhlnvwfauvbgino:${PASSWORD}@aws-0-eu-central-1.pooler.supabase.com:5432/postgres"
timeout 10 go run ./cmd/supabase_inspect 2>&1 | head -5
echo ""

# Try direct with project ref
echo "=== Direct with project ref ==="
export SUPABASE_DB_URL="postgresql://postgres.ihvzayhlnvwfauvbgino:${PASSWORD}@db.ihvzayhlnvwfauvbgino.supabase.co:5432/postgres"
timeout 10 go run ./cmd/supabase_inspect 2>&1 | head -5
echo ""

