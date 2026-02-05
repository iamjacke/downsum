#!/bin/bash

# Set environment variables directly
export SUPABASE_ENDPOINT="https://ihvzayhlnvwfauvbgino.supabase.co/storage/v1/s3"
export SUPABASE_ACCESS_KEY="a09448941dfe303f918e305aa2dc9c95"
export SUPABASE_SECRET_KEY="f86af41527b28d7866d7311320de65b2cd991ee9cdc6639fd1aec0ce20bb5af3"
export SUPABASE_REGION="eu-west-1"
export SUPABASE_BUCKET="subs"

# Run storage inspector
go run ./cmd/storage_inspect
