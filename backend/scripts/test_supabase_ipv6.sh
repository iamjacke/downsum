#!/bin/bash

# Test Supabase connection through IPv6 proxy

# Try with host parameter to allow SSL validation for the real hostname
export SUPABASE_DB_URL="postgresql://postgres:jzFNeGGtkEPnXdPX@localhost:5433/postgres?sslmode=require&host=db.ihvzayhlnvwfauvbgino.supabase.co"

echo "Testing Supabase connection through IPv6 proxy (socat)..."
echo "Connection string: $SUPABASE_DB_URL"
echo ""

go run ./cmd/supabase_inspect
