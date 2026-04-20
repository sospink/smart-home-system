#!/usr/bin/env bash
set -euo pipefail

source "$(cd "$(dirname "$0")" && pwd)/dev-common.sh"

ensure_runtime_dirs
touch "$FRONTEND_LOG_FILE" "$BACKEND_LOG_FILE"

service_name="${1:-all}"

case "$service_name" in
  frontend)
    tail -n 80 -f "$FRONTEND_LOG_FILE"
    ;;
  backend)
    tail -n 80 -f "$BACKEND_LOG_FILE"
    ;;
  all)
    tail -n 80 -f "$BACKEND_LOG_FILE" "$FRONTEND_LOG_FILE"
    ;;
  *)
    echo "用法：./scripts/dev-logs.sh [frontend|backend|all]"
    exit 1
    ;;
esac

