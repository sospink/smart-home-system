#!/usr/bin/env bash
set -euo pipefail

source "$(cd "$(dirname "$0")" && pwd)/dev-common.sh"

ensure_runtime_dirs

stop_pid_file "$GOVIEW_PID_FILE" "GoView 大屏前端"
stop_pid_file "$AMIS_PID_FILE" "Amis 低代码前端"
stop_pid_file "$FRONTEND_PID_FILE" "前端服务"
stop_pid_file "$BACKEND_PID_FILE" "后端服务"
