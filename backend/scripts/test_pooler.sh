#!/bin/bash
export SUPABASE_DB_URL="postgresql://postgres:jzFNeGGtkEPnXdPX@aws-0-eu-central-1.pooler.supabase.com:5432/postgres?sslmode=require"
echo "Testing Supabase Pooler connection (IPv4)..."
go run ./cmd/supabase_inspect
