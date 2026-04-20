#!/usr/bin/env bash
set -euo pipefail

source "$(cd "$(dirname "$0")" && pwd)/dev-common.sh"

ensure_runtime_dirs

stop_pid_file "$FRONTEND_PID_FILE" "前端服务"
stop_pid_file "$BACKEND_PID_FILE" "后端服务"

