#!/bin/bash
export PATH="/opt/homebrew/opt/postgresql@16/bin:$PATH"
export PGPASSWORD="***REMOVED***"

echo "Testing pooler connection..."
psql -h aws-0-eu-central-1.pooler.supabase.com -p 5432 -U postgres -d postgres -c "SELECT version();"
