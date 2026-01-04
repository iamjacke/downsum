#!/bin/bash
export SUPABASE_DB_URL="postgresql://postgres:jzFNeGGtkEPnXdPX@db.ihvzayhlnvwfauvbgino.supabase.co:5432/postgres?sslmode=require"
echo "Testing DIRECT IPv6 connection to Supabase..."
go run ./cmd/supabase_inspect
