#!/bin/sh
set -e

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
PROTO_DIR="$ROOT_DIR/proto"
OUT_DIR="$ROOT_DIR"
MODULE_PATH="github.com/Jacke/downsum"

if ! command -v protoc >/dev/null 2>&1; then
  echo "protoc not found. Install it and re-run." >&2
  exit 1
fi

if ! command -v protoc-gen-go >/dev/null 2>&1; then
  echo "protoc-gen-go not found. Install it with: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest" >&2
  exit 1
fi

if ! command -v protoc-gen-go-grpc >/dev/null 2>&1; then
  echo "protoc-gen-go-grpc not found. Install it with: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest" >&2
  exit 1
fi

protoc \
  -I "$PROTO_DIR" \
  --go_out="$OUT_DIR" --go_opt=module="$MODULE_PATH" \
  --go-grpc_out="$OUT_DIR" --go-grpc_opt=module="$MODULE_PATH" \
  "$PROTO_DIR/downsub/v1/downsub.proto"
