#!/bin/bash

PASSWORD="***REMOVED***"
HOST="db.***REMOVED***"

echo "Testing Supabase connection with SSL certificate..."
echo ""

echo "=== Using sslmode=verify-full ==="
export SUPABASE_DB_URL="postgresql://postgres:${PASSWORD}@${HOST}:5432/postgres?sslmode=verify-full"
go run ./cmd/supabase_inspect 2>&1 | head -20

