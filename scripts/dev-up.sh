#!/usr/bin/env bash
set -euo pipefail

source "$(cd "$(dirname "$0")" && pwd)/dev-common.sh"

ensure_runtime_dirs
ensure_local_infrastructure
load_backend_defaults
sync_amis_sdk_assets

backend_pid="$(read_pid "$BACKEND_PID_FILE")"
frontend_pid="$(read_pid "$FRONTEND_PID_FILE")"
amis_pid="$(read_pid "$AMIS_PID_FILE")"
goview_pid="$(read_pid "$GOVIEW_PID_FILE")"

if is_pid_running "$backend_pid"; then
  echo "后端已在运行（PID ${backend_pid}）"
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

# 子前端启动后会立即请求会话和平台数据源，先等待后端健康，避免首屏代理连接被拒绝。
resolve_backend_health_url
wait_for_http "$BACKEND_HEALTH_URL" "后端服务" || {
  tail -n 50 "$BACKEND_LOG_FILE" || true
  exit 1
}

if is_pid_running "$frontend_pid"; then
  echo "前端已在运行（PID ${frontend_pid}）"
else
  echo "启动前端服务..."
  python3 "$ROOT_DIR/scripts/dev-launch.py" \
    "$FRONTEND_PID_FILE" \
    "$FRONTEND_LOG_FILE" \
    "$FRONTEND_DIR" \
    env \
      VITE_DEV_PORT="$FRONTEND_PORT" \
      VITE_DEV_PROXY_TARGET="http://127.0.0.1:${BACKEND_PORT}" \
      npm run dev -- --host 0.0.0.0 >/dev/null
fi

if is_pid_running "$amis_pid"; then
  echo "Amis 低代码前端已在运行（PID ${amis_pid}）"
else
  echo "启动 Amis 低代码前端..."
  python3 "$ROOT_DIR/scripts/dev-launch.py" \
    "$AMIS_PID_FILE" \
    "$AMIS_LOG_FILE" \
    "$AMIS_DIR" \
    env \
      AMIS_EDITOR_DEV_HOST=0.0.0.0 \
      AMIS_EDITOR_DEV_API_TARGET="http://127.0.0.1:${BACKEND_PORT}" \
      npm run dev >/dev/null
fi

if is_pid_running "$goview_pid"; then
  echo "GoView 大屏前端已在运行（PID ${goview_pid}）"
else
  echo "启动 GoView 大屏前端..."
  python3 "$ROOT_DIR/scripts/dev-launch.py" \
    "$GOVIEW_PID_FILE" \
    "$GOVIEW_LOG_FILE" \
    "$GOVIEW_DIR" \
    env \
      VITE_DEV_PORT=3001 \
      VITE_DEV_PATH="http://127.0.0.1:${BACKEND_PORT}" \
      npm run dev >/dev/null
fi

wait_for_http "$FRONTEND_HEALTH_URL" "前端服务" || {
  tail -n 50 "$FRONTEND_LOG_FILE" || true
  exit 1
}

wait_for_http "$AMIS_HEALTH_URL" "Amis 低代码前端" || {
  tail -n 50 "$AMIS_LOG_FILE" || true
  exit 1
}

wait_for_http "$GOVIEW_HEALTH_URL" "GoView 大屏前端" || {
  tail -n 50 "$GOVIEW_LOG_FILE" || true
  exit 1
}

echo
echo "本地开发环境已启动："
echo "  前端：http://localhost:${FRONTEND_PORT}"
echo "  后端：http://localhost:${BACKEND_PORT}"
echo "  Amis：http://localhost:18083"
echo "  GoView：http://localhost:3001"
echo "  EMQX 控制台：http://localhost:18084"
echo "  InfluxDB：http://localhost:18086"
echo "  后端健康检查：http://localhost:${BACKEND_PORT}/healthz"
echo
echo "常用命令："
echo "  make dev-status   查看运行状态"
echo "  make dev-logs     查看实时日志"
echo "  make dev-down     停止前后端、Amis 与 GoView"
