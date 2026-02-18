#!/bin/sh
set -e

# Restore SQLite database from S3 via Litestream
# Usage: ./scripts/litestream-restore.sh [output_path]
#
# Requires environment variables (from .env):
#   S3_ACCESS_KEY_ID, S3_SECRET_KEY, S3_REGION, S3_ENDPOINT, S3_BUCKET

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BACKEND_DIR="$(dirname "$SCRIPT_DIR")"
OUTPUT_PATH="${1:-$BACKEND_DIR/data/subtitles.db}"

# Load .env if present
if [ -f "$BACKEND_DIR/.env" ]; then
  set -a
  . "$BACKEND_DIR/.env"
  set +a
fi

# Map S3 vars to Litestream env vars
export LITESTREAM_ACCESS_KEY_ID="${S3_ACCESS_KEY_ID}"
export LITESTREAM_SECRET_ACCESS_KEY="${S3_SECRET_KEY}"

if [ -z "$LITESTREAM_ACCESS_KEY_ID" ] || [ -z "$S3_BUCKET" ]; then
  echo "Error: S3 credentials not set. Check .env file."
  exit 1
fi

# Check if litestream is installed
if ! command -v litestream >/dev/null 2>&1; then
  echo "Litestream not found. Install it:"
  echo "  brew install benbjohnson/litestream/litestream"
  exit 1
fi

# Backup existing DB if present
if [ -f "$OUTPUT_PATH" ]; then
  BACKUP="$OUTPUT_PATH.backup.$(date +%Y%m%d_%H%M%S)"
  echo "Backing up existing database to $BACKUP"
  cp "$OUTPUT_PATH" "$BACKUP"
fi

# Create a temporary config for restore that maps to local output path
TMPCONF=$(mktemp /tmp/litestream-restore.XXXXXX.yml)
cat > "$TMPCONF" <<EOF
dbs:
  - path: ${OUTPUT_PATH}
    replicas:
      - type: s3
        bucket: ${S3_BUCKET}
        path: litestream/subtitles.db
        endpoint: ${S3_ENDPOINT}
        region: ${S3_REGION:-us-east-1}
        force-path-style: true
EOF

echo "Restoring database from S3..."
echo "  Endpoint: $S3_ENDPOINT"
echo "  Bucket:   $S3_BUCKET"
echo "  Path:     litestream/subtitles.db"
echo "  Output:   $OUTPUT_PATH"

litestream restore -config "$TMPCONF" "$OUTPUT_PATH"

rm -f "$TMPCONF"

echo "Restore complete: $OUTPUT_PATH"
echo "Size: $(du -h "$OUTPUT_PATH" | cut -f1)"
