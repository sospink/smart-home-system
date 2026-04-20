#!/usr/bin/env bash
set -euo pipefail

REMOTE_HOST="${REMOTE_HOST:-}"
REMOTE_USER="${REMOTE_USER:-ubuntu}"
REMOTE_PORT="${REMOTE_PORT:-22}"
REMOTE_PASSWORD="${REMOTE_PASSWORD:-}"
REMOTE_BASE_DIR="${REMOTE_BASE_DIR:-/opt/smart-home-system/minio}"
REMOTE_SERVICE_NAME="${REMOTE_SERVICE_NAME:-smart-home-minio}"

if [[ -z "$REMOTE_HOST" || -z "$REMOTE_PASSWORD" ]]; then
  echo "请设置 REMOTE_HOST 与 REMOTE_PASSWORD。"
  exit 1
fi

sshpass -p "$REMOTE_PASSWORD" ssh -o StrictHostKeyChecking=no -p "$REMOTE_PORT" "${REMOTE_USER}@${REMOTE_HOST}" "
if [[ -f '$REMOTE_BASE_DIR/docker-compose.yaml' ]] && echo '$REMOTE_PASSWORD' | sudo -S docker ps --format '{{.Names}}' | grep -q '^smart-home-minio$'; then
  cd '$REMOTE_BASE_DIR' && echo '$REMOTE_PASSWORD' | sudo -S docker compose ps && echo '$REMOTE_PASSWORD' | sudo -S docker compose logs --tail=20
else
  echo '$REMOTE_PASSWORD' | sudo -S systemctl status ${REMOTE_SERVICE_NAME} --no-pager --lines=20
fi
"
