#!/usr/bin/env bash
set -euo pipefail

source "$(cd "$(dirname "$0")" && pwd)/dev-common.sh"

ensure_runtime_dirs
load_backend_defaults
sync_amis_sdk_assets

backend_pid="$(read_pid "$BACKEND_PID_FILE")"
frontend_pid="$(read_pid "$FRONTEND_PID_FILE")"
amis_pid="$(read_pid "$AMIS_PID_FILE")"

if is_pid_running "$backend_pid"; then
  echo "后端已在运行（PID $backend_pid）"
else
  echo "启动后端服务..."
  (
    cd "$BACKEND_DIR"
    go build -o "$BACKEND_BIN_FILE" ./cmd/server
  )
  python3 "$ROOT_DIR/scripts/dev-launch.py" \
    "$BACKEND_PID_FILE" \
    "$BACKEND_LOG_FILE" \
    "$BACKEND_DIR" \
    "$BACKEND_BIN_FILE" >/dev/null
fi

if is_pid_running "$frontend_pid"; then
  echo "前端已在运行（PID $frontend_pid）"
else
  echo "启动前端服务..."
  python3 "$ROOT_DIR/scripts/dev-launch.py" \
    "$FRONTEND_PID_FILE" \
    "$FRONTEND_LOG_FILE" \
    "$FRONTEND_DIR" \
    npm run dev -- --host 0.0.0.0 >/dev/null
fi

if is_pid_running "$amis_pid"; then
  echo "Amis 低代码前端已在运行（PID $amis_pid）"
else
  echo "启动 Amis 低代码前端..."
  python3 "$ROOT_DIR/scripts/dev-launch.py" \
    "$AMIS_PID_FILE" \
    "$AMIS_LOG_FILE" \
    "$AMIS_DIR" \
    env AMIS_EDITOR_DEV_HOST=0.0.0.0 npm run dev >/dev/null
fi

wait_for_http "$BACKEND_HEALTH_URL" "后端服务" || {
  tail -n 50 "$BACKEND_LOG_FILE" || true
  exit 1
}

wait_for_http "$FRONTEND_HEALTH_URL" "前端服务" || {
  tail -n 50 "$FRONTEND_LOG_FILE" || true
  exit 1
}

wait_for_http "$AMIS_HEALTH_URL" "Amis 低代码前端" || {
  tail -n 50 "$AMIS_LOG_FILE" || true
  exit 1
}

echo
echo "本地开发环境已启动："
echo "  前端：http://localhost:5173"
echo "  后端：http://localhost:8080"
echo "  Amis：http://localhost:18083"
echo "  后端健康检查：http://localhost:8080/healthz"
echo
echo "常用命令："
echo "  make dev-status   查看运行状态"
echo "  make dev-logs     查看实时日志"
echo "  make dev-down     停止前后端与 Amis"
