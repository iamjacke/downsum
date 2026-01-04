#!/bin/bash
export SUPABASE_DB_URL="postgresql://postgres:***REMOVED***@db.***REMOVED***:5432/postgres?sslmode=require"
echo "Testing DIRECT IPv6 connection to Supabase..."
go run ./cmd/supabase_inspect
