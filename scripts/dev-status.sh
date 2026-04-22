#!/usr/bin/env bash
set -euo pipefail

source "$(cd "$(dirname "$0")" && pwd)/dev-common.sh"

ensure_runtime_dirs

print_status_line "Amis 低代码前端" "$AMIS_PID_FILE" "$AMIS_HEALTH_URL"
print_status_line "前端服务" "$FRONTEND_PID_FILE" "$FRONTEND_HEALTH_URL"
print_status_line "后端服务" "$BACKEND_PID_FILE" "$BACKEND_HEALTH_URL"

echo
echo "日志文件："
echo "  Amis：$AMIS_LOG_FILE"
echo "  前端：$FRONTEND_LOG_FILE"
echo "  后端：$BACKEND_LOG_FILE"
