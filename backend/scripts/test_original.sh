#!/bin/bash

# Your original command with python IP resolution
IP=$(python3 -c "import socket; print(socket.getaddrinfo('db.ihvzayhlnvwfauvbgino.supabase.co', None, socket.AF_INET6)[0][4][0])")
echo "Resolved IPv6: $IP"

export SUPABASE_DB_URL="postgresql://postgres:jzFNeGGtkEPnXdPX@db.ihvzayhlnvwfauvbgino.supabase.co:5432/postgres?sslmode=require&hostaddr=${IP}"

echo "Connection string: $SUPABASE_DB_URL"
echo ""

go run ./cmd/supabase_inspect
