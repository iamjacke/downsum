#!/bin/sh
set -e

# If LITESTREAM_S3_BUCKET is not set, skip Litestream and run the app directly
if [ -z "$LITESTREAM_S3_BUCKET" ]; then
  echo "[entrypoint] LITESTREAM_S3_BUCKET not set, running without replication"
  exec /app/app "$@"
fi

echo "[entrypoint] Litestream replication enabled"

# Restore database from S3 if it doesn't exist locally
if [ ! -f /data/subtitles.db ]; then
  echo "[entrypoint] No local database found, restoring from S3..."
  litestream restore -if-replica-exists -o /data/subtitles.db /data/subtitles.db || {
    echo "[entrypoint] No backup found in S3, starting fresh"
  }
fi

# Run the app wrapped by Litestream (continuous replication)
exec litestream replicate -exec "/app/app $*"
