#!/usr/bin/env bash
set -euo pipefail

source "$(cd "$(dirname "$0")" && pwd)/dev-common.sh"

ensure_runtime_dirs
resolve_backend_health_url

echo "基础服务："
print_container_status "InfluxDB" "$INFLUXDB_CONTAINER" "127.0.0.1:18086"
print_container_status "EMQX" "$EMQX_CONTAINER" "127.0.0.1:11883 / 18084"
print_container_status "MinIO" "$MINIO_CONTAINER" "127.0.0.1:19000 / 19001"
print_container_status "Redis" "$REDIS_CONTAINER" "127.0.0.1:16379"
print_container_status "MySQL" "$MYSQL_CONTAINER" "127.0.0.1:13306"

echo
echo "应用服务："

print_status_line "GoView 大屏前端" "$GOVIEW_PID_FILE" "$GOVIEW_HEALTH_URL"
print_status_line "Amis 低代码前端" "$AMIS_PID_FILE" "$AMIS_HEALTH_URL"
print_status_line "前端服务" "$FRONTEND_PID_FILE" "$FRONTEND_HEALTH_URL"
print_status_line "后端服务" "$BACKEND_PID_FILE" "$BACKEND_HEALTH_URL"

echo
echo "日志文件："
echo "  GoView：$GOVIEW_LOG_FILE"
echo "  Amis：$AMIS_LOG_FILE"
echo "  前端：$FRONTEND_LOG_FILE"
echo "  后端：$BACKEND_LOG_FILE"
