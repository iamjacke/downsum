#!/bin/bash

# Test direct IPv6 connection with correct credentials
export SUPABASE_DB_URL="postgresql://postgres:***REMOVED***@db.***REMOVED***:5432/postgres"

echo "Testing DIRECT IPv6 connection to Supabase PostgreSQL..."
echo "Connection string: postgresql://postgres:****@db.***REMOVED***:5432/postgres"
echo ""

go run ./cmd/supabase_inspect
