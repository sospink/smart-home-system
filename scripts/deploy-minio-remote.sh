#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_DIR="$ROOT_DIR/deploy/cloud/minio"

REMOTE_HOST="${REMOTE_HOST:-}"
REMOTE_USER="${REMOTE_USER:-ubuntu}"
REMOTE_PORT="${REMOTE_PORT:-22}"
REMOTE_PASSWORD="${REMOTE_PASSWORD:-}"
REMOTE_BASE_DIR="${REMOTE_BASE_DIR:-/opt/smart-home-system/minio}"
REMOTE_SERVICE_NAME="${REMOTE_SERVICE_NAME:-smart-home-minio}"

MINIO_ROOT_USER="${MINIO_ROOT_USER:-minioadmin}"
MINIO_ROOT_PASSWORD="${MINIO_ROOT_PASSWORD:-}"
MINIO_API_PORT="${MINIO_API_PORT:-9000}"
MINIO_CONSOLE_PORT="${MINIO_CONSOLE_PORT:-9001}"
MINIO_SERVER_URL="${MINIO_SERVER_URL:-}"
MINIO_BROWSER_REDIRECT_URL="${MINIO_BROWSER_REDIRECT_URL:-}"
MINIO_BUCKETS="${MINIO_BUCKETS:-smart-home-assets,smart-home-packages,smart-home-templates,smart-home-uploads}"

if [[ -z "$REMOTE_HOST" ]]; then
  echo "请先设置 REMOTE_HOST，例如：REMOTE_HOST=42.240.132.79"
  exit 1
fi

if [[ -z "$REMOTE_PASSWORD" ]]; then
  echo "请先设置 REMOTE_PASSWORD，用于 ssh 与 sudo。"
  exit 1
fi

if [[ -z "$MINIO_ROOT_PASSWORD" ]]; then
  echo "请先设置 MINIO_ROOT_PASSWORD。"
  exit 1
fi

if [[ -z "$MINIO_SERVER_URL" ]]; then
  MINIO_SERVER_URL="http://${REMOTE_HOST}:${MINIO_API_PORT}"
fi

if [[ -z "$MINIO_BROWSER_REDIRECT_URL" ]]; then
  MINIO_BROWSER_REDIRECT_URL="http://${REMOTE_HOST}:${MINIO_CONSOLE_PORT}"
fi

if ! command -v sshpass >/dev/null 2>&1; then
  echo "当前环境缺少 sshpass，无法自动执行远程部署。"
  exit 1
fi

if [[ ! -f "$COMPOSE_DIR/docker-compose.yaml" ]]; then
  echo "缺少 MinIO Compose 文件：$COMPOSE_DIR/docker-compose.yaml"
  exit 1
fi

SSH_BASE=(
  sshpass -p "$REMOTE_PASSWORD"
  ssh
  -o StrictHostKeyChecking=no
  -p "$REMOTE_PORT"
  "${REMOTE_USER}@${REMOTE_HOST}"
)

SCP_BASE=(
  sshpass -p "$REMOTE_PASSWORD"
  scp
  -O
  -o StrictHostKeyChecking=no
  -P "$REMOTE_PORT"
)

TMP_ENV_FILE="$(mktemp)"
trap 'rm -f "$TMP_ENV_FILE"' EXIT

cat >"$TMP_ENV_FILE" <<EOF
MINIO_ROOT_USER=${MINIO_ROOT_USER}
MINIO_ROOT_PASSWORD=${MINIO_ROOT_PASSWORD}
MINIO_API_PORT=${MINIO_API_PORT}
MINIO_CONSOLE_PORT=${MINIO_CONSOLE_PORT}
MINIO_SERVER_URL=${MINIO_SERVER_URL}
MINIO_BROWSER_REDIRECT_URL=${MINIO_BROWSER_REDIRECT_URL}
EOF

echo "准备远程目录..."
"${SSH_BASE[@]}" "echo '$REMOTE_PASSWORD' | sudo -S mkdir -p '$REMOTE_BASE_DIR' '$REMOTE_BASE_DIR/data' && echo '$REMOTE_PASSWORD' | sudo -S chown -R '$REMOTE_USER':'$REMOTE_USER' '$REMOTE_BASE_DIR'"

echo "上传 Compose 与环境变量..."
"${SCP_BASE[@]}" "$COMPOSE_DIR/docker-compose.yaml" "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_BASE_DIR}/docker-compose.yaml"
"${SCP_BASE[@]}" "$TMP_ENV_FILE" "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_BASE_DIR}/.env"

echo "启动 MinIO 容器..."
set +e
"${SSH_BASE[@]}" "cd '$REMOTE_BASE_DIR' && echo '$REMOTE_PASSWORD' | sudo -S docker compose up -d"
DOCKER_EXIT_CODE=$?
set -e

if [[ $DOCKER_EXIT_CODE -eq 0 ]]; then
  DEPLOY_MODE="docker"
else
  echo "Docker 部署失败，回退到官方二进制 + systemd..."
  "${SSH_BASE[@]}" "
set -euo pipefail
echo '$REMOTE_PASSWORD' | sudo -S mkdir -p /usr/local/bin '$REMOTE_BASE_DIR/data'
curl -fsSL https://dl.min.io/server/minio/release/linux-amd64/minio -o /tmp/minio
chmod +x /tmp/minio
echo '$REMOTE_PASSWORD' | sudo -S mv /tmp/minio /usr/local/bin/minio
curl -fsSL https://dl.min.io/client/mc/release/linux-amd64/mc -o /tmp/mc
chmod +x /tmp/mc
echo '$REMOTE_PASSWORD' | sudo -S mv /tmp/mc /usr/local/bin/mc
cat > '$REMOTE_BASE_DIR/minio.env' <<'EOF'
MINIO_ROOT_USER=${MINIO_ROOT_USER}
MINIO_ROOT_PASSWORD=${MINIO_ROOT_PASSWORD}
MINIO_API_PORT=${MINIO_API_PORT}
MINIO_CONSOLE_PORT=${MINIO_CONSOLE_PORT}
MINIO_SERVER_URL=${MINIO_SERVER_URL}
MINIO_BROWSER_REDIRECT_URL=${MINIO_BROWSER_REDIRECT_URL}
MINIO_VOLUMES=${REMOTE_BASE_DIR}/data
EOF
cat > /tmp/${REMOTE_SERVICE_NAME}.service <<'EOF'
[Unit]
Description=Smart Home MinIO
After=network-online.target
Wants=network-online.target

[Service]
User=${REMOTE_USER}
Group=${REMOTE_USER}
EnvironmentFile=${REMOTE_BASE_DIR}/minio.env
WorkingDirectory=${REMOTE_BASE_DIR}
ExecStart=/usr/local/bin/minio server \${MINIO_VOLUMES} --address :\${MINIO_API_PORT} --console-address :\${MINIO_CONSOLE_PORT}
Restart=always
RestartSec=5
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF
echo '$REMOTE_PASSWORD' | sudo -S mv /tmp/${REMOTE_SERVICE_NAME}.service /etc/systemd/system/${REMOTE_SERVICE_NAME}.service
echo '$REMOTE_PASSWORD' | sudo -S systemctl daemon-reload
echo '$REMOTE_PASSWORD' | sudo -S systemctl enable --now ${REMOTE_SERVICE_NAME}
"
  DEPLOY_MODE="systemd"
fi

echo "初始化存储桶..."
"${SSH_BASE[@]}" "
set -euo pipefail
if command -v /usr/local/bin/mc >/dev/null 2>&1; then
  MC_CMD=/usr/local/bin/mc
else
  MC_CMD='echo $REMOTE_PASSWORD | sudo -S docker run --rm --network host -e MC_HOST_local=http://${MINIO_ROOT_USER}:${MINIO_ROOT_PASSWORD}@127.0.0.1:${MINIO_API_PORT} minio/mc'
fi
if [[ \"$DEPLOY_MODE\" = \"systemd\" ]]; then
  /usr/local/bin/mc alias set local http://127.0.0.1:${MINIO_API_PORT} ${MINIO_ROOT_USER} ${MINIO_ROOT_PASSWORD}
  for bucket in $(echo '$MINIO_BUCKETS' | tr ',' ' '); do
    /usr/local/bin/mc mb --ignore-existing local/\${bucket}
  done
else
  echo '$REMOTE_PASSWORD' | sudo -S docker run --rm --network host -e MC_HOST_local='http://${MINIO_ROOT_USER}:${MINIO_ROOT_PASSWORD}@127.0.0.1:${MINIO_API_PORT}' minio/mc mb --ignore-existing \$(printf 'local/%s ' $(echo '$MINIO_BUCKETS' | tr ',' ' '))
fi
"

echo "查询运行状态..."
if [[ "$DEPLOY_MODE" = "docker" ]]; then
  "${SSH_BASE[@]}" "cd '$REMOTE_BASE_DIR' && echo '$REMOTE_PASSWORD' | sudo -S docker compose ps"
else
  "${SSH_BASE[@]}" "echo '$REMOTE_PASSWORD' | sudo -S systemctl status ${REMOTE_SERVICE_NAME} --no-pager --lines=20"
fi

cat <<EOF

MinIO 已部署完成：
- API 地址：${MINIO_SERVER_URL}
- 控制台地址：${MINIO_BROWSER_REDIRECT_URL}
- Root 用户：${MINIO_ROOT_USER}
- 已创建桶：${MINIO_BUCKETS}
- 部署方式：${DEPLOY_MODE}

常用命令：
- 查看状态：REMOTE_HOST=${REMOTE_HOST} REMOTE_PASSWORD='***' ./scripts/remote-minio-status.sh
- 查看日志：REMOTE_HOST=${REMOTE_HOST} REMOTE_PASSWORD='***' ./scripts/remote-minio-logs.sh
EOF
