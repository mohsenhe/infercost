#!/usr/bin/env bash
# generate-proto.sh — Generate Go code from protobuf definitions.
# Usage: bash scripts/generate-proto.sh
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PROTO_DIR="$REPO_ROOT/proto"
AGENT_OUT="$REPO_ROOT/agent/pkg/telemetrypb"
BACKEND_OUT="$REPO_ROOT/backend/pkg/telemetrypb"

# Determine include path for well-known types.
# If protoc was installed from a zip, the include/ dir lives next to the binary.
PROTOC_BIN="$(which protoc)"
PROTOC_DIR="$(dirname "$PROTOC_BIN")"
# Try sibling include dir first (zip-based install), fall back to /tmp/protoc
if [ -d "$PROTOC_DIR/../include" ]; then
  WKT_INCLUDE="$PROTOC_DIR/../include"
elif [ -d "/tmp/protoc/include" ]; then
  WKT_INCLUDE="/tmp/protoc/include"
else
  echo "ERROR: Cannot find protobuf well-known types include directory" >&2
  exit 1
fi

echo "==> Repo root:   $REPO_ROOT"
echo "==> Proto dir:   $PROTO_DIR"
echo "==> WKT include: $WKT_INCLUDE"

# Ensure output directories exist.
mkdir -p "$AGENT_OUT"
mkdir -p "$BACKEND_OUT"

echo "==> Generating Go code from telemetry.proto ..."
protoc \
  --proto_path="$PROTO_DIR" \
  --proto_path="$WKT_INCLUDE" \
  --go_out="$AGENT_OUT" \
  --go_opt=module=github.com/kubecostai/agent/pkg/telemetrypb \
  --go-grpc_out="$AGENT_OUT" \
  --go-grpc_opt=module=github.com/kubecostai/agent/pkg/telemetrypb \
  telemetry/v1/telemetry.proto

echo "==> Generated files in agent/pkg/telemetrypb:"
ls -la "$AGENT_OUT"

echo "==> Copying generated files to backend/pkg/telemetrypb ..."
cp "$AGENT_OUT"/*.go "$BACKEND_OUT/"

echo "==> Generated files in backend/pkg/telemetrypb:"
ls -la "$BACKEND_OUT"

echo "==> Done."
