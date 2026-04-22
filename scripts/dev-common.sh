#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUNTIME_DIR="$ROOT_DIR/.runtime"
LOG_DIR="$RUNTIME_DIR/logs"
BIN_DIR="$RUNTIME_DIR/bin"

BACKEND_DIR="$ROOT_DIR/se-system-backend"
FRONTEND_DIR="$ROOT_DIR/se-system-frontend"
AMIS_DIR="$ROOT_DIR/se-amis-editor-frontend"

BACKEND_PID_FILE="$RUNTIME_DIR/backend.pid"
FRONTEND_PID_FILE="$RUNTIME_DIR/frontend.pid"
AMIS_PID_FILE="$RUNTIME_DIR/amis.pid"

BACKEND_LOG_FILE="$LOG_DIR/backend.log"
FRONTEND_LOG_FILE="$LOG_DIR/frontend.log"
AMIS_LOG_FILE="$LOG_DIR/amis.log"
BACKEND_BIN_FILE="$BIN_DIR/smart-home-backend"

BACKEND_HEALTH_URL="http://127.0.0.1:8080/healthz"
FRONTEND_HEALTH_URL="http://127.0.0.1:5173/login"
AMIS_HEALTH_URL="http://127.0.0.1:18083/"

ensure_runtime_dirs() {
  mkdir -p "$LOG_DIR" "$BIN_DIR"
}

sync_amis_sdk_assets() {
  local source_dir="$AMIS_DIR/node_modules/amis/sdk"
  local target_dir="$BACKEND_DIR/static/amis-sdk"

  if [[ ! -d "$source_dir" ]]; then
    echo "未找到 Amis SDK 资源目录：$source_dir，请先在 se-amis-editor-frontend 执行 pnpm install"
    return 0
  fi

  mkdir -p "$target_dir"
  rsync -a --delete "$source_dir/" "$target_dir/"
  echo "已同步公开 H5 所需 Amis SDK 资源到：$target_dir"
}

load_backend_defaults() {
  local minio_password_file="$RUNTIME_DIR/minio-root-password.txt"
  local default_minio_secret="change_me"
  if [[ -f "$minio_password_file" ]]; then
    default_minio_secret="$(tr -d '\r\n' < "$minio_password_file")"
  fi

  export SHS_MYSQL_HOST="${SHS_MYSQL_HOST:-42.240.132.79}"
  export SHS_MYSQL_PORT="${SHS_MYSQL_PORT:-3306}"
  export SHS_MYSQL_USER="${SHS_MYSQL_USER:-root}"
  export SHS_MYSQL_PASSWORD="${SHS_MYSQL_PASSWORD:-root@2025}"
  export SHS_MYSQL_DBNAME="${SHS_MYSQL_DBNAME:-smart_home_system}"
  export SHS_REDIS_ADDR="${SHS_REDIS_ADDR:-42.240.132.79:6379}"
  export SHS_REDIS_PASSWORD="${SHS_REDIS_PASSWORD:-root@2025}"
  export SHS_JWT_SECRET="${SHS_JWT_SECRET:-smart-home-system-dev-secret}"
  export SHS_BOOTSTRAP_ADMIN_USERNAME="${SHS_BOOTSTRAP_ADMIN_USERNAME:-admin}"
  export SHS_BOOTSTRAP_ADMIN_PASSWORD="${SHS_BOOTSTRAP_ADMIN_PASSWORD:-change_me}"
  export SHS_BOOTSTRAP_ADMIN_DISPLAY_NAME="${SHS_BOOTSTRAP_ADMIN_DISPLAY_NAME:-系统管理员}"
  export SHS_BAAS_MINIO_ENDPOINT="${SHS_BAAS_MINIO_ENDPOINT:-42.240.132.79:9000}"
  export SHS_BAAS_MINIO_ACCESS_KEY="${SHS_BAAS_MINIO_ACCESS_KEY:-minioadmin}"
  export SHS_BAAS_MINIO_SECRET_KEY="${SHS_BAAS_MINIO_SECRET_KEY:-$default_minio_secret}"
  export SHS_BAAS_MINIO_USE_SSL="${SHS_BAAS_MINIO_USE_SSL:-false}"
}

read_pid() {
  local pid_file="$1"
  if [[ -f "$pid_file" ]]; then
    cat "$pid_file"
  fi
}

is_pid_running() {
  local pid="$1"
  if [[ -z "${pid:-}" ]]; then
    return 1
  fi

  kill -0 "$pid" >/dev/null 2>&1
}

stop_pid_file() {
  local pid_file="$1"
  local service_name="$2"
  local pid
  pid="$(read_pid "$pid_file")"

  if ! is_pid_running "$pid"; then
    rm -f "$pid_file"
    echo "$service_name 未运行"
    return 0
  fi

  kill "$pid" >/dev/null 2>&1 || true

  for _ in $(seq 1 20); do
    if ! is_pid_running "$pid"; then
      rm -f "$pid_file"
      echo "$service_name 已停止"
      return 0
    fi
    sleep 0.5
  done

  kill -9 "$pid" >/dev/null 2>&1 || true
  rm -f "$pid_file"
  echo "$service_name 已强制停止"
}

wait_for_http() {
  local url="$1"
  local service_name="$2"

  for _ in $(seq 1 40); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      echo "$service_name 已就绪：$url"
      return 0
    fi
    sleep 1
  done

  echo "$service_name 启动超时，请查看日志："
  return 1
}

print_status_line() {
  local service_name="$1"
  local pid_file="$2"
  local url="$3"
  local pid
  pid="$(read_pid "$pid_file")"

  if is_pid_running "$pid"; then
    echo "${service_name}：运行中（PID ${pid}）"
  else
    echo "${service_name}：未运行"
  fi

  if curl -fsS "$url" >/dev/null 2>&1; then
    echo "  健康检查：正常 -> $url"
  else
    echo "  健康检查：失败 -> $url"
  fi
}
