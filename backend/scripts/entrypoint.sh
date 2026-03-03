#!/bin/sh
set -e

# Map S3 vars to Litestream vars (avoids duplicating env variables)
export LITESTREAM_S3_BUCKET="${LITESTREAM_S3_BUCKET:-$S3_BUCKET}"
export LITESTREAM_S3_ENDPOINT="${LITESTREAM_S3_ENDPOINT:-$S3_ENDPOINT}"
export LITESTREAM_S3_REGION="${LITESTREAM_S3_REGION:-$S3_REGION}"
export LITESTREAM_ACCESS_KEY_ID="${LITESTREAM_ACCESS_KEY_ID:-$S3_ACCESS_KEY_ID}"
export LITESTREAM_SECRET_ACCESS_KEY="${LITESTREAM_SECRET_ACCESS_KEY:-$S3_SECRET_KEY}"

# If LITESTREAM_S3_BUCKET is not set, skip Litestream and run the app directly
if [ -z "$LITESTREAM_S3_BUCKET" ]; then
  echo "[entrypoint] LITESTREAM_S3_BUCKET not set, running without replication"
  exec /app/app "$@"
fi

echo "[entrypoint] Litestream replication enabled"

# Restore database from S3 if it doesn't exist locally
if [ ! -f /app/data/subtitles.db ]; then
  echo "[entrypoint] No local database found, restoring from S3..."
  litestream restore -if-replica-exists -o /app/data/subtitles.db /app/data/subtitles.db || {
    echo "[entrypoint] No backup found in S3, starting fresh"
  }
fi

# Run the app wrapped by Litestream (continuous replication)
exec litestream replicate -exec "/app/app $*"
