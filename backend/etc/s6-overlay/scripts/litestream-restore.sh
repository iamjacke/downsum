#!/usr/bin/with-contenv sh
set -e

export LITESTREAM_S3_BUCKET="${LITESTREAM_S3_BUCKET:-$S3_BUCKET}"
export LITESTREAM_S3_ENDPOINT="${LITESTREAM_S3_ENDPOINT:-$S3_ENDPOINT}"
export LITESTREAM_S3_REGION="${LITESTREAM_S3_REGION:-$S3_REGION}"
export LITESTREAM_ACCESS_KEY_ID="${LITESTREAM_ACCESS_KEY_ID:-$S3_ACCESS_KEY_ID}"
export LITESTREAM_SECRET_ACCESS_KEY="${LITESTREAM_SECRET_ACCESS_KEY:-$S3_SECRET_KEY}"

if [ -z "$LITESTREAM_S3_BUCKET" ]; then
    echo "[litestream-restore] LITESTREAM_S3_BUCKET not set, skipping restore"
    exit 0
fi

if [ -f /app/data/subtitles.db ]; then
    echo "[litestream-restore] Database already exists, skipping restore"
    exit 0
fi

echo "[litestream-restore] Attempting restore from S3..."
litestream restore -if-replica-exists -o /app/data/subtitles.db /app/data/subtitles.db && \
    echo "[litestream-restore] Restore complete" || \
    echo "[litestream-restore] No replica found, starting fresh"

exit 0
