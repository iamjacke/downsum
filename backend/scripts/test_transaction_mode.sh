#!/bin/bash

PASSWORD="r6IoCnm1HdogQqGu"

echo "Testing Supabase Transaction Mode (port 6543) через IPv6..."
echo ""

# Transaction mode через IPv6
export SUPABASE_DB_URL="postgresql://postgres:${PASSWORD}@db.ihvzayhlnvwfauvbgino.supabase.co:6543/postgres"

echo "Connection string: postgresql://postgres:****@db.ihvzayhlnvwfauvbgino.supabase.co:6543/postgres"
echo ""

go run ./cmd/supabase_inspect

