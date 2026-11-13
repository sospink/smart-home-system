#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUNTIME_DIR="$ROOT_DIR/.runtime"
LOG_DIR="$RUNTIME_DIR/logs"
BIN_DIR="$RUNTIME_DIR/bin"

BACKEND_DIR="$ROOT_DIR/se-system-backend"
FRONTEND_DIR="$ROOT_DIR/se-system-frontend"
AMIS_DIR="$ROOT_DIR/se-amis-editor-frontend"
GOVIEW_DIR="$ROOT_DIR/se-goview-frontend"

MYSQL_CONTAINER="smart-home-system-local-mysql"
REDIS_CONTAINER="smart-home-system-local-redis"
MINIO_CONTAINER="smart-home-system-local-minio"
EMQX_CONTAINER="smart-home-system-local-emqx"
INFLUXDB_CONTAINER="smart-home-system-local-influxdb"

BACKEND_PID_FILE="$RUNTIME_DIR/backend.pid"
FRONTEND_PID_FILE="$RUNTIME_DIR/frontend.pid"
AMIS_PID_FILE="$RUNTIME_DIR/amis.pid"
GOVIEW_PID_FILE="$RUNTIME_DIR/goview.pid"

BACKEND_LOG_FILE="$LOG_DIR/backend.log"
FRONTEND_LOG_FILE="$LOG_DIR/frontend.log"
AMIS_LOG_FILE="$LOG_DIR/amis.log"
GOVIEW_LOG_FILE="$LOG_DIR/goview.log"
BACKEND_BIN_FILE="$BIN_DIR/smart-home-backend"

BACKEND_PORT="${SHS_HTTP_PORT:-8082}"
FRONTEND_PORT="${SHS_FRONTEND_PORT:-8081}"
BACKEND_HEALTH_URL="http://127.0.0.1:${BACKEND_PORT}/healthz"
FRONTEND_HEALTH_URL="http://127.0.0.1:${FRONTEND_PORT}/login"
AMIS_HEALTH_URL="http://127.0.0.1:18083/"
GOVIEW_HEALTH_URL="http://127.0.0.1:3001/"
EMQX_HEALTH_URL="http://127.0.0.1:18084/status"
INFLUXDB_HEALTH_URL="http://127.0.0.1:18086/health"

ensure_runtime_dirs() {
  mkdir -p "$LOG_DIR" "$BIN_DIR"
}

ensure_secret_file() {
  local target_file="$1"
  if [[ -s "$target_file" ]]; then
    return 0
  fi

  umask 077
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex 24 > "$target_file"
  else
    printf '%s' "$(date +%s)-$RANDOM-$RANDOM" > "$target_file"
  fi
}

ensure_container_running() {
  local container_name="$1"
  shift

  if docker inspect "$container_name" >/dev/null 2>&1; then
    if [[ "$(docker inspect -f '{{.State.Running}}' "$container_name")" != "true" ]]; then
      docker start "$container_name" >/dev/null
      echo "$container_name 已重新启动"
    else
      echo "$container_name 已在运行"
    fi
    return 0
  fi

  docker run -d --name "$container_name" "$@" >/dev/null
  echo "$container_name 已创建并启动"
}

ensure_emqx_configuration_current() {
  if ! docker inspect "$EMQX_CONTAINER" >/dev/null 2>&1; then
    return 0
  fi

  # EMQX 5 需要显式启用文件授权源；旧容器缺少该配置时保留数据卷并重建容器。
  if docker inspect "$EMQX_CONTAINER" --format '{{range .Config.Env}}{{println .}}{{end}}' |
    grep -qx 'EMQX_AUTHORIZATION__SOURCES__1__TYPE=file'; then
    return 0
  fi

  docker rm -f "$EMQX_CONTAINER" >/dev/null
  echo "$EMQX_CONTAINER 授权配置已更新，容器已重建（数据卷保留）"
}

wait_for_tcp() {
  local host="$1"
  local port="$2"
  local service_name="$3"

  for _ in $(seq 1 60); do
    if nc -z "$host" "$port" >/dev/null 2>&1; then
      echo "$service_name 已就绪：${host}:${port}"
      return 0
    fi
    sleep 1
  done
  echo "$service_name TCP 健康检查超时：${host}:${port}"
  return 1
}

wait_for_container_healthy() {
  local container_name="$1"
  local service_name="$2"

  for _ in $(seq 1 60); do
    local status
    status="$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$container_name" 2>/dev/null || true)"
    if [[ "$status" == "healthy" || "$status" == "running" ]]; then
      echo "$service_name 容器状态正常"
      return 0
    fi
    if [[ "$status" == "unhealthy" || "$status" == "exited" || "$status" == "dead" ]]; then
      echo "$service_name 容器状态异常：$status"
      docker logs --tail 40 "$container_name" || true
      return 1
    fi
    sleep 1
  done
  echo "$service_name 容器健康检查超时"
  return 1
}

ensure_local_infrastructure() {
  if ! command -v docker >/dev/null 2>&1 || ! docker info >/dev/null 2>&1; then
    echo "Docker 未运行，无法启动本地基础服务"
    return 1
  fi

  local minio_password_file="$RUNTIME_DIR/minio-root-password.txt"
  local influx_token_file="$RUNTIME_DIR/influxdb-token.txt"
  local mqtt_password_file="$RUNTIME_DIR/mqtt-password.txt"
  local mqtt_bootstrap_file="$RUNTIME_DIR/emqx-auth-bootstrap.csv"
  local mqtt_acl_file="$RUNTIME_DIR/emqx-acl.conf"
  ensure_secret_file "$minio_password_file"
  ensure_secret_file "$influx_token_file"
  ensure_secret_file "$mqtt_password_file"
  local minio_password
  local influx_token
  local mqtt_password
  minio_password="$(tr -d '\r\n' < "$minio_password_file")"
  influx_token="$(tr -d '\r\n' < "$influx_token_file")"
  mqtt_password="$(tr -d '\r\n' < "$mqtt_password_file")"
  printf 'user_id,password,is_superuser\nsmart-home-backend,%s,false\n' "$mqtt_password" > "$mqtt_bootstrap_file"
  printf '{allow, {username, "smart-home-backend"}, all, ["smart-home/#"]}.\n{deny, all}.\n' > "$mqtt_acl_file"
  chmod 600 "$mqtt_bootstrap_file" "$mqtt_acl_file"

  ensure_container_running "$MYSQL_CONTAINER" \
    -p 127.0.0.1:13306:3306 \
    -e MYSQL_ROOT_PASSWORD=root@2025 \
    -e MYSQL_DATABASE=smart_home_system \
    -v smart-home-system-local-mysql-data:/var/lib/mysql \
    --health-cmd='mysqladmin ping -h 127.0.0.1 -uroot -p"$MYSQL_ROOT_PASSWORD" --silent' \
    --health-interval=5s --health-timeout=3s --health-retries=30 \
    mysql:8.0

  ensure_container_running "$REDIS_CONTAINER" \
    -p 127.0.0.1:16379:6379 \
    -v smart-home-system-local-redis-data:/data \
    --health-cmd='redis-cli -a root@2025 ping | grep PONG' \
    --health-interval=5s --health-timeout=3s --health-retries=30 \
    redis:7-alpine redis-server --appendonly yes --requirepass root@2025

  ensure_container_running "$MINIO_CONTAINER" \
    -p 127.0.0.1:19000:9000 -p 127.0.0.1:19001:9001 \
    -e MINIO_ROOT_USER=minioadmin -e "MINIO_ROOT_PASSWORD=$minio_password" \
    -v smart-home-system-local-minio-data:/data \
    --health-cmd='curl -fsS http://127.0.0.1:9000/minio/health/live' \
    --health-interval=5s --health-timeout=3s --health-retries=30 \
    minio/minio:latest server /data --console-address :9001

	ensure_emqx_configuration_current
  ensure_container_running "$EMQX_CONTAINER" \
    -p 127.0.0.1:11883:1883 -p 127.0.0.1:18084:18083 \
	    -e EMQX_AUTHENTICATION__1__MECHANISM=password_based \
	    -e EMQX_AUTHENTICATION__1__BACKEND=built_in_database \
	    -e EMQX_AUTHENTICATION__1__USER_ID_TYPE=username \
	    -e EMQX_AUTHENTICATION__1__PASSWORD_HASH_ALGORITHM__NAME=sha256 \
	    -e EMQX_AUTHENTICATION__1__BOOTSTRAP_FILE=/opt/emqx/etc/auth-built-in-db-bootstrap.csv \
	    -e EMQX_AUTHENTICATION__1__BOOTSTRAP_TYPE=plain \
	    -e EMQX_AUTHORIZATION__NO_MATCH=deny \
	    -e EMQX_AUTHORIZATION__SOURCES__1__TYPE=file \
	    -e EMQX_AUTHORIZATION__SOURCES__1__ENABLE=true \
	    -e EMQX_AUTHORIZATION__SOURCES__1__PATH=/opt/emqx/etc/acl.conf \
	    -v "$mqtt_bootstrap_file:/opt/emqx/etc/auth-built-in-db-bootstrap.csv:ro" \
	    -v "$mqtt_acl_file:/opt/emqx/etc/acl.conf:ro" \
    -v smart-home-system-local-emqx-data:/opt/emqx/data \
    -v smart-home-system-local-emqx-log:/opt/emqx/log \
    emqx/emqx:5.8.8

  ensure_container_running "$INFLUXDB_CONTAINER" \
    -p 127.0.0.1:18086:8086 \
    -e DOCKER_INFLUXDB_INIT_MODE=setup \
    -e DOCKER_INFLUXDB_INIT_USERNAME=admin \
    -e DOCKER_INFLUXDB_INIT_PASSWORD=root@2025 \
    -e DOCKER_INFLUXDB_INIT_ORG=smart-home-system \
    -e DOCKER_INFLUXDB_INIT_BUCKET=telemetry \
    -e DOCKER_INFLUXDB_INIT_RETENTION=4320h \
    -e "DOCKER_INFLUXDB_INIT_ADMIN_TOKEN=$influx_token" \
    -v smart-home-system-local-influxdb-data:/var/lib/influxdb2 \
    -v smart-home-system-local-influxdb-config:/etc/influxdb2 \
    --health-cmd='curl -fsS http://127.0.0.1:8086/health' \
    --health-interval=5s --health-timeout=3s --health-retries=30 \
    influxdb:2.7.12

  wait_for_container_healthy "$MYSQL_CONTAINER" "MySQL"
  wait_for_container_healthy "$REDIS_CONTAINER" "Redis"
  wait_for_container_healthy "$MINIO_CONTAINER" "MinIO"
  wait_for_tcp 127.0.0.1 11883 "EMQX MQTT Broker"
  wait_for_http "$EMQX_HEALTH_URL" "EMQX 控制台"
  wait_for_container_healthy "$INFLUXDB_CONTAINER" "InfluxDB"
  wait_for_http "$INFLUXDB_HEALTH_URL" "InfluxDB"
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
  local home_assistant_token_file="$RUNTIME_DIR/home-assistant-token"
	local ide_base_url_file="$RUNTIME_DIR/ide-base-url.txt"
	local ide_password_file="$RUNTIME_DIR/ide-password.txt"
	local influx_token_file="$RUNTIME_DIR/influxdb-token.txt"
	local mqtt_password_file="$RUNTIME_DIR/mqtt-password.txt"
  local default_minio_secret="change_me"
  local default_home_assistant_token=""
	local default_ide_base_url=""
	local default_ide_password=""
	local default_influx_token=""
	local default_mqtt_password=""
  if [[ -f "$minio_password_file" ]]; then
    default_minio_secret="$(tr -d '\r\n' < "$minio_password_file")"
  fi
  if [[ -f "$home_assistant_token_file" ]]; then
    default_home_assistant_token="$(tr -d '\r\n' < "$home_assistant_token_file")"
  fi
	if [[ -f "$ide_base_url_file" ]]; then
		default_ide_base_url="$(tr -d '\r\n' < "$ide_base_url_file")"
	fi
	if [[ -f "$ide_password_file" ]]; then
		default_ide_password="$(tr -d '\r\n' < "$ide_password_file")"
	fi
	if [[ -f "$influx_token_file" ]]; then
		default_influx_token="$(tr -d '\r\n' < "$influx_token_file")"
	fi
	if [[ -f "$mqtt_password_file" ]]; then
		default_mqtt_password="$(tr -d '\r\n' < "$mqtt_password_file")"
	fi

  export SHS_HTTP_PORT="${SHS_HTTP_PORT:-$BACKEND_PORT}"
  export SHS_APP_PUBLIC_BASE_URL="${SHS_APP_PUBLIC_BASE_URL:-http://localhost:${FRONTEND_PORT}}"
  # 本地开发默认使用项目隔离容器，云端与其它环境可继续通过同名环境变量覆盖。
  export SHS_MYSQL_HOST="${SHS_MYSQL_HOST:-127.0.0.1}"
  export SHS_MYSQL_PORT="${SHS_MYSQL_PORT:-13306}"
  export SHS_MYSQL_USER="${SHS_MYSQL_USER:-root}"
  export SHS_MYSQL_PASSWORD="${SHS_MYSQL_PASSWORD:-root@2025}"
  export SHS_MYSQL_DBNAME="${SHS_MYSQL_DBNAME:-smart_home_system}"
  export SHS_REDIS_ADDR="${SHS_REDIS_ADDR:-127.0.0.1:16379}"
  export SHS_REDIS_PASSWORD="${SHS_REDIS_PASSWORD:-root@2025}"
  export SHS_JWT_SECRET="${SHS_JWT_SECRET:-smart-home-system-dev-secret}"
  export SHS_BOOTSTRAP_ADMIN_USERNAME="${SHS_BOOTSTRAP_ADMIN_USERNAME:-admin}"
  export SHS_BOOTSTRAP_ADMIN_PASSWORD="${SHS_BOOTSTRAP_ADMIN_PASSWORD:-change_me}"
  export SHS_BOOTSTRAP_ADMIN_DISPLAY_NAME="${SHS_BOOTSTRAP_ADMIN_DISPLAY_NAME:-系统管理员}"
  export SHS_BAAS_MINIO_ENDPOINT="${SHS_BAAS_MINIO_ENDPOINT:-127.0.0.1:19000}"
  export SHS_BAAS_MINIO_ACCESS_KEY="${SHS_BAAS_MINIO_ACCESS_KEY:-minioadmin}"
  export SHS_BAAS_MINIO_SECRET_KEY="${SHS_BAAS_MINIO_SECRET_KEY:-$default_minio_secret}"
  export SHS_BAAS_MINIO_USE_SSL="${SHS_BAAS_MINIO_USE_SSL:-false}"
  export SHS_HOME_ASSISTANT_TOKEN="${SHS_HOME_ASSISTANT_TOKEN:-$default_home_assistant_token}"
	export SHS_IDE_BASE_URL="${SHS_IDE_BASE_URL:-$default_ide_base_url}"
	export SHS_IDE_PASSWORD="${SHS_IDE_PASSWORD:-$default_ide_password}"
	export SHS_MQTT_ENABLED="${SHS_MQTT_ENABLED:-true}"
	export SHS_MQTT_BROKER_URL="${SHS_MQTT_BROKER_URL:-tcp://127.0.0.1:11883}"
	export SHS_MQTT_CLIENT_ID="${SHS_MQTT_CLIENT_ID:-smart-home-system-backend}"
	export SHS_MQTT_USERNAME="${SHS_MQTT_USERNAME:-smart-home-backend}"
	export SHS_MQTT_PASSWORD="${SHS_MQTT_PASSWORD:-$default_mqtt_password}"
	export SHS_INFLUXDB_ENABLED="${SHS_INFLUXDB_ENABLED:-true}"
	export SHS_INFLUXDB_URL="${SHS_INFLUXDB_URL:-http://127.0.0.1:18086}"
	export SHS_INFLUXDB_TOKEN="${SHS_INFLUXDB_TOKEN:-$default_influx_token}"
	export SHS_INFLUXDB_ORG="${SHS_INFLUXDB_ORG:-smart-home-system}"
	export SHS_INFLUXDB_BUCKET="${SHS_INFLUXDB_BUCKET:-telemetry}"
	export SHS_INFLUXDB_RETENTION_DAYS="${SHS_INFLUXDB_RETENTION_DAYS:-180}"
}

print_container_status() {
  local service_name="$1"
  local container_name="$2"
  local published_port="$3"
  local status
  status="$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$container_name" 2>/dev/null || true)"
  if [[ -z "$status" ]]; then
    echo "${service_name}：未创建"
    return 0
  fi
  echo "${service_name}：${status}（${published_port}）"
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

  for _ in $(seq 1 90); do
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

resolve_backend_health_url() {
  local backend_pid
  backend_pid="$(read_pid "$BACKEND_PID_FILE")"
  if ! is_pid_running "$backend_pid" || curl -fsS "$BACKEND_HEALTH_URL" >/dev/null 2>&1; then
    return 0
  fi
  if ! command -v lsof >/dev/null 2>&1; then
    return 0
  fi

  local detected_port
  detected_port="$(
    lsof -nP -a -p "$backend_pid" -iTCP -sTCP:LISTEN -Fn 2>/dev/null |
      sed -n 's/^n.*:\([0-9][0-9]*\)$/\1/p' |
	      head -n 1 || true
  )"
  if [[ -n "$detected_port" ]]; then
    BACKEND_PORT="$detected_port"
    BACKEND_HEALTH_URL="http://127.0.0.1:${BACKEND_PORT}/healthz"
  fi
}
