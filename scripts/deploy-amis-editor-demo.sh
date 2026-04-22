#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEMO_DIR="$ROOT_DIR/.runtime/amis-editor-demo"
BUILD_DIR="$DEMO_DIR/.dist-cloud"

REMOTE_HOST="${REMOTE_HOST:-42.240.132.79}"
REMOTE_USER="${REMOTE_USER:-ubuntu}"
REMOTE_PASSWORD="${REMOTE_PASSWORD:-root@2025}"
REMOTE_PORT="${REMOTE_PORT:-22}"

PUBLIC_HOST="${PUBLIC_HOST:-42.240.132.79}"
AMIS_PORT="${AMIS_PORT:-18083}"
DEPLOY_BASE_DIR="${DEPLOY_BASE_DIR:-/home/ubuntu/projects/amis-editor-demo}"
RELEASE_KEEP_COUNT="${RELEASE_KEEP_COUNT:-5}"

RELEASE_NAME="$(date '+%Y%m%d-%H%M%S')"
REMOTE_RELEASE_DIR="$DEPLOY_BASE_DIR/releases/$RELEASE_NAME"
REMOTE_CURRENT_LINK="$DEPLOY_BASE_DIR/current"
REMOTE_WEB_ROOT="$REMOTE_CURRENT_LINK/site"
REMOTE_NGINX_CONF_NAME="amis-editor-demo-${AMIS_PORT}.conf"
REMOTE_NGINX_CONF_PATH="/etc/nginx/sites-available/$REMOTE_NGINX_CONF_NAME"
REMOTE_NGINX_ENABLED_PATH="/etc/nginx/sites-enabled/$REMOTE_NGINX_CONF_NAME"

log() {
  printf '[Amis部署] %s\n' "$1"
}

fail() {
  printf '[Amis部署] 错误：%s\n' "$1" >&2
  exit 1
}

require_local_cmd() {
  local command_name="$1"
  command -v "$command_name" >/dev/null 2>&1 || fail "当前环境缺少命令：$command_name"
}

run_remote() {
  sshpass -p "$REMOTE_PASSWORD" ssh \
    -o PreferredAuthentications=password \
    -o PubkeyAuthentication=no \
    -o StrictHostKeyChecking=no \
    -p "$REMOTE_PORT" \
    "${REMOTE_USER}@${REMOTE_HOST}" "$@"
}

prepare_local_env() {
  [[ -d "$DEMO_DIR" ]] || fail "未找到官方 demo 目录：$DEMO_DIR"

  require_local_cmd sshpass
  require_local_cmd rsync
  require_local_cmd npm

  if [[ ! -d "$DEMO_DIR/node_modules" ]]; then
    log "检测到 amis-editor-demo 缺少依赖，开始安装..."
    (
      cd "$DEMO_DIR"
      npm install --legacy-peer-deps
    )
  fi
}

build_demo() {
  log "开始构建 amis-editor-demo 生产产物..."
  rm -rf "$BUILD_DIR"

  (
    cd "$DEMO_DIR"
    env \
      AMIS_DEMO_ASSETS_ROOT="$BUILD_DIR" \
      AMIS_DEMO_PUBLIC_PATH="/" \
      npm run build
  )

  [[ -f "$BUILD_DIR/index.html" ]] || fail "构建完成后未找到 index.html"
}

upload_release() {
  log "创建远端发布目录..."
  run_remote "mkdir -p '$DEPLOY_BASE_DIR/releases' '$REMOTE_RELEASE_DIR'"

  log "上传 amis-editor-demo 构建产物..."
  sshpass -p "$REMOTE_PASSWORD" rsync -az --delete \
    -e "ssh -o PreferredAuthentications=password -o PubkeyAuthentication=no -o StrictHostKeyChecking=no -p $REMOTE_PORT" \
    "$BUILD_DIR/" "${REMOTE_USER}@${REMOTE_HOST}:$REMOTE_RELEASE_DIR/site/"
}

run_remote_deploy() {
  local remote_script
  remote_script="$(mktemp "$ROOT_DIR/.runtime/amis-remote-deploy.XXXXXX")"

  cat >"$remote_script" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail

sudo_run() {
  printf '%s\n' "$SUDO_PASSWORD" | sudo -S "$@"
}

write_nginx_conf() {
  local temp_conf
  temp_conf="$(mktemp)"

  cat >"$temp_conf" <<NGINX_CONF
server {
    listen ${AMIS_PORT};
    listen [::]:${AMIS_PORT};
    server_name ${PUBLIC_HOST};

    root ${REMOTE_WEB_ROOT};
    index index.html;

    access_log /var/log/nginx/amis-editor-demo-${AMIS_PORT}.access.log;
    error_log /var/log/nginx/amis-editor-demo-${AMIS_PORT}.error.log;

    location / {
        try_files \$uri \$uri/ /index.html;
    }

    location ~* \.(js|css|png|jpg|jpeg|gif|svg|ico|ttf|woff|woff2|map)$ {
        expires 7d;
        add_header Cache-Control "public";
        try_files \$uri =404;
    }
}
NGINX_CONF

  sudo_run cp "$temp_conf" "$REMOTE_NGINX_CONF_PATH"
  rm -f "$temp_conf"
}

cleanup_old_releases() {
  mapfile -t old_releases < <(find "$DEPLOY_BASE_DIR/releases" -mindepth 1 -maxdepth 1 -type d | sort)
  local release_count="${#old_releases[@]}"
  if ((release_count <= RELEASE_KEEP_COUNT)); then
    return 0
  fi

  local delete_count=$((release_count - RELEASE_KEEP_COUNT))
  for ((index = 0; index < delete_count; index++)); do
    rm -rf "${old_releases[$index]}"
  done
}

wait_for_http() {
  local url="$1"
  for _ in $(seq 1 40); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
  done

  return 1
}

command -v nginx >/dev/null 2>&1 || {
  sudo_run apt-get update
  sudo_run env DEBIAN_FRONTEND=noninteractive apt-get install -y nginx
}

mkdir -p "$DEPLOY_BASE_DIR/releases"
ln -sfn "$REMOTE_RELEASE_DIR" "$REMOTE_CURRENT_LINK"

write_nginx_conf

if [[ ! -L "$REMOTE_NGINX_ENABLED_PATH" ]]; then
  sudo_run ln -s "$REMOTE_NGINX_CONF_PATH" "$REMOTE_NGINX_ENABLED_PATH"
fi

sudo_run nginx -t
sudo_run systemctl reload nginx

wait_for_http "http://127.0.0.1:${AMIS_PORT}/#/test"

cleanup_old_releases

printf '[远端部署] 访问地址：http://%s:%s/#/test\n' "$PUBLIC_HOST" "$AMIS_PORT"
EOF

  chmod +x "$remote_script"

  log "执行远端部署脚本..."
  sshpass -p "$REMOTE_PASSWORD" scp \
    -o PreferredAuthentications=password \
    -o PubkeyAuthentication=no \
    -o StrictHostKeyChecking=no \
    -P "$REMOTE_PORT" \
    "$remote_script" "${REMOTE_USER}@${REMOTE_HOST}:/tmp/amis-remote-deploy.sh" >/dev/null

  run_remote \
    "export SUDO_PASSWORD='$REMOTE_PASSWORD' DEPLOY_BASE_DIR='$DEPLOY_BASE_DIR' REMOTE_RELEASE_DIR='$REMOTE_RELEASE_DIR' REMOTE_CURRENT_LINK='$REMOTE_CURRENT_LINK' REMOTE_WEB_ROOT='$REMOTE_WEB_ROOT' REMOTE_NGINX_CONF_PATH='$REMOTE_NGINX_CONF_PATH' REMOTE_NGINX_ENABLED_PATH='$REMOTE_NGINX_ENABLED_PATH' PUBLIC_HOST='$PUBLIC_HOST' AMIS_PORT='$AMIS_PORT' RELEASE_KEEP_COUNT='$RELEASE_KEEP_COUNT'; bash /tmp/amis-remote-deploy.sh"

  rm -f "$remote_script"
}

verify_deployment() {
  log "开始验证远端访问..."
  run_remote "curl -I 'http://127.0.0.1:${AMIS_PORT}/#/test'"
  curl -I "http://${PUBLIC_HOST}:${AMIS_PORT}/#/test"
}

main() {
  prepare_local_env
  build_demo
  upload_release
  run_remote_deploy
  verify_deployment

  log "部署完成。"
  log "官方 Demo 访问地址：http://${PUBLIC_HOST}:${AMIS_PORT}/#/test"
  log "远端发布目录：$REMOTE_RELEASE_DIR"
}

main "$@"
