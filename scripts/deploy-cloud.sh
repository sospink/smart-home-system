#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUNTIME_DIR="$ROOT_DIR/.runtime"
DEPLOY_RUNTIME_DIR="$RUNTIME_DIR/deploy"

REMOTE_HOST="${REMOTE_HOST:-}"
REMOTE_USER="${REMOTE_USER:-}"
REMOTE_PASSWORD="${REMOTE_PASSWORD:-}"
REMOTE_PORT="${REMOTE_PORT:-22}"

PUBLIC_HOST="${PUBLIC_HOST:-42.240.132.79}"
DEPLOY_BASE_DIR="${DEPLOY_BASE_DIR:-/home/ubuntu/projects/smart-home-system/app}"
FRONTEND_PORT="${FRONTEND_PORT:-18080}"
GOVIEW_PORT="${GOVIEW_PORT:-18081}"
BACKEND_PORT="${BACKEND_PORT:-18082}"
AMIS_PORT="${AMIS_PORT:-18083}"
PUBLIC_BASE_URL="${PUBLIC_BASE_URL:-http://${PUBLIC_HOST}:${FRONTEND_PORT}}"

MYSQL_HOST="${MYSQL_HOST:-127.0.0.1}"
MYSQL_PORT="${MYSQL_PORT:-3306}"
MYSQL_USER="${MYSQL_USER:-root}"
MYSQL_PASSWORD="${MYSQL_PASSWORD:-root@2025}"
MYSQL_DBNAME="${MYSQL_DBNAME:-smart_home_system}"

REDIS_ADDR="${REDIS_ADDR:-127.0.0.1:6379}"
REDIS_PASSWORD="${REDIS_PASSWORD:-root@2025}"

BOOTSTRAP_ADMIN_USERNAME="${BOOTSTRAP_ADMIN_USERNAME:-admin}"
BOOTSTRAP_ADMIN_PASSWORD="${BOOTSTRAP_ADMIN_PASSWORD:-change_me}"
BOOTSTRAP_ADMIN_DISPLAY_NAME="${BOOTSTRAP_ADMIN_DISPLAY_NAME:-系统管理员}"

IDE_BASE_URL="${IDE_BASE_URL:-http://42.240.132.79:8443}"
IDE_PASSWORD="${IDE_PASSWORD:-}"
IDE_WORKSPACE_PATH="${IDE_WORKSPACE_PATH:-/home/coder/project/ide-workspace}"
IDE_WORKSPACE_HOST_PATH="${IDE_WORKSPACE_HOST_PATH:-/home/ubuntu/projects/smart-home/ide-workspace}"

if [[ -z "$IDE_PASSWORD" && -f "$RUNTIME_DIR/ide-password.txt" ]]; then
  IDE_PASSWORD="$(tr -d '\r\n' < "$RUNTIME_DIR/ide-password.txt")"
fi

RELEASE_KEEP_COUNT="${RELEASE_KEEP_COUNT:-5}"
RELEASE_NAME="$(date '+%Y%m%d-%H%M%S')"
LOCAL_STAGE_DIR="$DEPLOY_RUNTIME_DIR/$RELEASE_NAME"
REMOTE_RELEASE_DIR="$DEPLOY_BASE_DIR/releases/$RELEASE_NAME"

log() {
  printf '[云部署] %s\n' "$1"
}

fail() {
  printf '[云部署] 错误：%s\n' "$1" >&2
  exit 1
}

require_local_env() {
  [[ -n "$REMOTE_HOST" ]] || fail "请设置 REMOTE_HOST。"
  [[ -n "$REMOTE_USER" ]] || fail "请设置 REMOTE_USER。"
  [[ -n "$REMOTE_PASSWORD" ]] || fail "请设置 REMOTE_PASSWORD。"
	[[ -n "$IDE_PASSWORD" ]] || fail "请通过 IDE_PASSWORD 或 .runtime/ide-password.txt 配置在线 IDE 密码。"
}

require_local_cmd() {
  local command_name="$1"
  command -v "$command_name" >/dev/null 2>&1 || fail "当前环境缺少命令：$command_name"
}

ensure_frontend_dependencies() {
  local project_dir="$1"
  if [[ ! -d "$project_dir/node_modules" ]]; then
    log "检测到 $(basename "$project_dir") 缺少 node_modules，开始执行 pnpm install..."
    (
      cd "$project_dir"
      pnpm install --frozen-lockfile
    )
  fi
}

prepare_local_stage_dir() {
  rm -rf "$LOCAL_STAGE_DIR"
  mkdir -p \
    "$LOCAL_STAGE_DIR/backend/configs" \
    "$LOCAL_STAGE_DIR/backend/static/uploads" \
    "$LOCAL_STAGE_DIR/backend/static/amis-sdk" \
    "$LOCAL_STAGE_DIR/frontend" \
    "$LOCAL_STAGE_DIR/frontend/amis-sdk" \
    "$LOCAL_STAGE_DIR/goview" \
    "$LOCAL_STAGE_DIR/amis" \
    "$LOCAL_STAGE_DIR/ide-workspace"
}

build_backend() {
  log "开始编译 Linux 版后端二进制..."
  (
    cd "$ROOT_DIR/se-system-backend"
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$LOCAL_STAGE_DIR/backend/smart-home-system-backend" ./cmd/server
  )
  cp -R "$ROOT_DIR/se-system-backend/configs/." "$LOCAL_STAGE_DIR/backend/configs/"
}

build_frontend() {
  log "开始构建主平台前端..."
  ensure_frontend_dependencies "$ROOT_DIR/se-system-frontend"
  (
    cd "$ROOT_DIR/se-system-frontend"
    env \
      VITE_API_BASE_URL="/api/v1" \
      VITE_GOVIEW_URL="http://${PUBLIC_HOST}:${GOVIEW_PORT}" \
      VITE_AMIS_EDITOR_URL="/amis-editor" \
      pnpm build
  )
  cp -R "$ROOT_DIR/se-system-frontend/dist/." "$LOCAL_STAGE_DIR/frontend/"
}

build_goview() {
  log "开始构建 GoView 前端..."
  ensure_frontend_dependencies "$ROOT_DIR/se-goview-frontend"
  (
    cd "$ROOT_DIR/se-goview-frontend"
    env VITE_PRO_PATH="" pnpm build
  )
  cp -R "$ROOT_DIR/se-goview-frontend/dist/." "$LOCAL_STAGE_DIR/goview/"
}

build_amis() {
  log "开始构建 Amis 低代码子系统..."
  ensure_frontend_dependencies "$ROOT_DIR/se-amis-editor-frontend"
  (
    cd "$ROOT_DIR/se-amis-editor-frontend"
    rm -rf dist
    env \
      AMIS_EDITOR_ASSETS_ROOT="$ROOT_DIR/se-amis-editor-frontend/dist" \
      AMIS_EDITOR_PUBLIC_PATH="/amis-editor/" \
      pnpm build
  )
  rewrite_amis_index_for_proxy
  cp -R "$ROOT_DIR/se-amis-editor-frontend/dist/." "$LOCAL_STAGE_DIR/amis/"
  cp -R "$ROOT_DIR/se-amis-editor-frontend/node_modules/amis/sdk/." "$LOCAL_STAGE_DIR/backend/static/amis-sdk/"
  cp -R "$ROOT_DIR/se-amis-editor-frontend/node_modules/amis/sdk/." "$LOCAL_STAGE_DIR/frontend/amis-sdk/"
}

prepare_ide_workspace() {
  log "准备在线 IDE 示例工作区..."
  cp -R "$ROOT_DIR/ide-workspace/." "$LOCAL_STAGE_DIR/ide-workspace/"
}

rewrite_amis_index_for_proxy() {
  local index_file="$ROOT_DIR/se-amis-editor-frontend/dist/index.html"

  [[ -f "$index_file" ]] || fail "Amis 构建产物缺少 index.html。"
  if grep -qE '="/(css|scripts|fonts|img)/' "$index_file"; then
    log "修正 Amis 子系统静态资源路径为 /amis-editor/ 前缀..."
    node - "$index_file" <<'NODE'
const fs = require('fs');
const indexFile = process.argv[2];
let html = fs.readFileSync(indexFile, 'utf8');
html = html.replace(/(href|src)="\/(css|scripts|fonts|img)\//g, '$1="/amis-editor/$2/');
fs.writeFileSync(indexFile, html, 'utf8');
NODE
  fi
}

write_release_metadata() {
  cat >"$LOCAL_STAGE_DIR/DEPLOYMENT_INFO.txt" <<EOF
部署时间：$(date '+%Y-%m-%d %H:%M:%S')
发布编号：$RELEASE_NAME
公网主机：$PUBLIC_HOST
主平台地址：http://$PUBLIC_HOST:$FRONTEND_PORT/login
GoView 地址：http://$PUBLIC_HOST:$GOVIEW_PORT/#/login
Amis 地址：http://$PUBLIC_HOST:$AMIS_PORT/#/preview
在线 IDE 工作区：$IDE_WORKSPACE_PATH
远端后端健康检查：http://127.0.0.1:$BACKEND_PORT/healthz
EOF
}

run_remote() {
  sshpass -p "$REMOTE_PASSWORD" ssh \
    -o PreferredAuthentications=password \
    -o PubkeyAuthentication=no \
    -o StrictHostKeyChecking=no \
    -p "$REMOTE_PORT" \
    "${REMOTE_USER}@${REMOTE_HOST}" "$@"
}

upload_release() {
  log "准备远程目录..."
  run_remote "mkdir -p '$DEPLOY_BASE_DIR/releases' '$DEPLOY_BASE_DIR/shared/static/uploads/goview' '$DEPLOY_BASE_DIR/shared/logs' '$DEPLOY_BASE_DIR/shared/run' '$REMOTE_RELEASE_DIR'"

  log "上传构建产物到云服务器..."
  sshpass -p "$REMOTE_PASSWORD" rsync -az --delete \
    -e "ssh -o PreferredAuthentications=password -o PubkeyAuthentication=no -o StrictHostKeyChecking=no -p $REMOTE_PORT" \
    "$LOCAL_STAGE_DIR/" "${REMOTE_USER}@${REMOTE_HOST}:$REMOTE_RELEASE_DIR/"
}

run_remote_deploy_script() {
  local remote_script
  remote_script="$(mktemp "$DEPLOY_RUNTIME_DIR/remote-deploy.XXXXXX")"

  cat >"$remote_script" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail

sudo_run() {
  printf '%s\n' "$SUDO_PASSWORD" | sudo -S "$@"
}

wait_for_http() {
  local url="$1"
  local description="$2"
  for _ in $(seq 1 40); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      printf '[远端部署] %s 已就绪：%s\n' "$description" "$url"
      return 0
    fi
    sleep 1
  done

  printf '[远端部署] %s 启动超时：%s\n' "$description" "$url" >&2
  return 1
}

verify_existing_h5_release() {
  local mysql_password_effective
  mysql_password_effective="$(discover_mysql_password)"

  local release_code
  release_code="$(MYSQL_PWD="$mysql_password_effective" mysql -h"$MYSQL_HOST" -P"$MYSQL_PORT" -u"$MYSQL_USER" "$MYSQL_DBNAME" -Nse \
    "SELECT release_code FROM app_releases WHERE status = 'success' ORDER BY id DESC LIMIT 1;" 2>/dev/null | tr -d '\r\n')"

  if [[ -z "$release_code" ]]; then
    printf '[远端部署] 当前没有成功发布记录，跳过公开 H5 页面验证。\n'
    return 0
  fi

  wait_for_http "http://127.0.0.1:$FRONTEND_PORT/h5/$release_code" "公开 H5 发布页"
}

ensure_packages() {
  local packages=()
  command -v nginx >/dev/null 2>&1 || packages+=(nginx)
  command -v rsync >/dev/null 2>&1 || packages+=(rsync)
  command -v curl >/dev/null 2>&1 || packages+=(curl)
  command -v unzip >/dev/null 2>&1 || packages+=(unzip)
  command -v tar >/dev/null 2>&1 || packages+=(tar)
  command -v mysql >/dev/null 2>&1 || packages+=(default-mysql-client)
  command -v redis-cli >/dev/null 2>&1 || packages+=(redis-tools)

  if ((${#packages[@]} > 0)); then
    printf '[远端部署] 检测到缺少依赖，开始安装：%s\n' "${packages[*]}"
    sudo_run apt-get update
    sudo_run env DEBIAN_FRONTEND=noninteractive apt-get install -y "${packages[@]}"
  fi
}

discover_redis_password() {
  local host="${REDIS_ADDR%:*}"
  local port="${REDIS_ADDR##*:}"

  if [[ -n "$REDIS_PASSWORD" ]]; then
    if redis-cli -h "$host" -p "$port" -a "$REDIS_PASSWORD" ping >/dev/null 2>&1; then
      printf '%s' "$REDIS_PASSWORD"
      return 0
    fi
  fi

  if redis-cli -h "$host" -p "$port" ping >/dev/null 2>&1; then
    printf ''
    return 0
  fi

  printf '[远端部署] 无法连接 Redis：%s\n' "$REDIS_ADDR" >&2
  return 1
}

discover_mysql_password() {
  local candidate="$MYSQL_PASSWORD"

  if MYSQL_PWD="$candidate" mysql -h"$MYSQL_HOST" -P"$MYSQL_PORT" -u"$MYSQL_USER" -Nse 'SELECT 1' >/dev/null 2>&1; then
    printf '%s' "$candidate"
    return 0
  fi

  if MYSQL_PWD='' mysql -h"$MYSQL_HOST" -P"$MYSQL_PORT" -u"$MYSQL_USER" -Nse 'SELECT 1' >/dev/null 2>&1; then
    printf ''
    return 0
  fi

  printf '[远端部署] 无法连接 MySQL：%s:%s\n' "$MYSQL_HOST" "$MYSQL_PORT" >&2
  return 1
}

write_backend_env() {
  local minio_env_file="/opt/smart-home-system/minio/minio.env"
  local minio_access_key="minioadmin"
  local minio_secret_key="change_me"

  if [[ -f "$minio_env_file" ]]; then
    # shellcheck disable=SC1090
    source "$minio_env_file"
    minio_access_key="${MINIO_ROOT_USER:-$minio_access_key}"
    minio_secret_key="${MINIO_ROOT_PASSWORD:-$minio_secret_key}"
  fi

  local redis_password_effective
  redis_password_effective="$(discover_redis_password)"

  local mysql_password_effective
  mysql_password_effective="$(discover_mysql_password)"

  MYSQL_PWD="$mysql_password_effective" mysql -h"$MYSQL_HOST" -P"$MYSQL_PORT" -u"$MYSQL_USER" -Nse \
    "CREATE DATABASE IF NOT EXISTS \`${MYSQL_DBNAME}\` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;" >/dev/null

  cat >"$DEPLOY_BASE_DIR/shared/backend.env" <<ENVEOF
SHS_APP_ENV=cloud
SHS_APP_PUBLIC_BASE_URL=$PUBLIC_BASE_URL
SHS_HTTP_HOST=127.0.0.1
SHS_HTTP_PORT=$BACKEND_PORT
SHS_MYSQL_HOST=$MYSQL_HOST
SHS_MYSQL_PORT=$MYSQL_PORT
SHS_MYSQL_USER=$MYSQL_USER
SHS_MYSQL_PASSWORD=$mysql_password_effective
SHS_MYSQL_DBNAME=$MYSQL_DBNAME
SHS_REDIS_ADDR=$REDIS_ADDR
SHS_REDIS_PASSWORD=$redis_password_effective
SHS_BAAS_MINIO_ENDPOINT=127.0.0.1:9000
SHS_BAAS_MINIO_ACCESS_KEY=$minio_access_key
SHS_BAAS_MINIO_SECRET_KEY=$minio_secret_key
SHS_BAAS_MINIO_USE_SSL=false
SHS_JWT_SECRET=smart-home-system-cloud-secret
SHS_BOOTSTRAP_ADMIN_USERNAME=$BOOTSTRAP_ADMIN_USERNAME
SHS_BOOTSTRAP_ADMIN_PASSWORD=$BOOTSTRAP_ADMIN_PASSWORD
SHS_BOOTSTRAP_ADMIN_DISPLAY_NAME=$BOOTSTRAP_ADMIN_DISPLAY_NAME
SHS_IDE_BASE_URL=$IDE_BASE_URL
SHS_IDE_PASSWORD=$IDE_PASSWORD
SHS_IDE_WORKSPACE_PATH=$IDE_WORKSPACE_PATH
ENVEOF
}

prepare_ide_workspace() {
  mkdir -p "$IDE_WORKSPACE_HOST_PATH"
  rsync -a --delete "$REMOTE_RELEASE_DIR/ide-workspace/" "$IDE_WORKSPACE_HOST_PATH/"
  chmod -R a+rX "$IDE_WORKSPACE_HOST_PATH"
}

prepare_release_layout() {
  mkdir -p "$REMOTE_RELEASE_DIR/backend/static/uploads"
  rm -rf "$REMOTE_RELEASE_DIR/backend/static/uploads/goview"
  ln -sfn "$DEPLOY_BASE_DIR/shared/static/uploads/goview" "$REMOTE_RELEASE_DIR/backend/static/uploads/goview"
  chmod +x "$REMOTE_RELEASE_DIR/backend/smart-home-system-backend"
  chmod -R a+rX "$REMOTE_RELEASE_DIR/frontend" "$REMOTE_RELEASE_DIR/goview" "$REMOTE_RELEASE_DIR/amis" "$REMOTE_RELEASE_DIR/backend/static/amis-sdk"
  ln -sfn "$REMOTE_RELEASE_DIR" "$DEPLOY_BASE_DIR/current"
}

ensure_nginx_static_permissions() {
  local user_home
  user_home="$(getent passwd "$REMOTE_USER" | cut -d: -f6)"
  if [[ -n "$user_home" && -d "$user_home" ]]; then
    sudo_run chmod o+x "$user_home"
  fi
}

install_backend_service() {
  local temp_file
  temp_file="$(mktemp)"

  cat >"$temp_file" <<SERVICEEOF
[Unit]
Description=Smart Home System Backend
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=$REMOTE_USER
Group=$REMOTE_USER
WorkingDirectory=$DEPLOY_BASE_DIR/current/backend
EnvironmentFile=$DEPLOY_BASE_DIR/shared/backend.env
ExecStart=$DEPLOY_BASE_DIR/current/backend/smart-home-system-backend
Restart=always
RestartSec=5
TimeoutStopSec=30
NoNewPrivileges=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
SERVICEEOF

  sudo_run install -D -m 0644 "$temp_file" /etc/systemd/system/smart-home-system-backend.service
  rm -f "$temp_file"
}

install_frontend_nginx_site() {
  local temp_file
  temp_file="$(mktemp)"

  cat >"$temp_file" <<NGINXEOF
server {
    listen $FRONTEND_PORT;
    server_name _;
    root $DEPLOY_BASE_DIR/current/frontend;
    index index.html;

    access_log /var/log/nginx/smart-home-system-frontend.access.log;
    error_log /var/log/nginx/smart-home-system-frontend.error.log;

    client_max_body_size 100m;

    location ^~ /h5/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
        proxy_connect_timeout 60s;
    }

    location ^~ /amis-sdk/ {
        root $DEPLOY_BASE_DIR/current/frontend;
        try_files \$uri =404;
        expires 30d;
        add_header Cache-Control "public";
    }

    location ^~ /api/v1/ws/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
        proxy_connect_timeout 60s;
        proxy_buffering off;
    }

    location ^~ /api/v1/h5/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
        proxy_connect_timeout 60s;
    }

    location ^~ /api/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
        proxy_connect_timeout 60s;
    }

    location ^~ /static/uploads/goview/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        expires 30d;
        add_header Cache-Control "public";
    }

    location ^~ /amis-editor/ {
        proxy_pass http://127.0.0.1:$AMIS_PORT/;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
        proxy_connect_timeout 60s;
    }

    location = /healthz {
        proxy_pass http://127.0.0.1:$BACKEND_PORT/healthz;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
    }

    location / {
        try_files \$uri \$uri/ /index.html;
    }
}
NGINXEOF

  sudo_run install -D -m 0644 "$temp_file" /etc/nginx/sites-available/smart-home-system-frontend-18080.conf
  rm -f "$temp_file"
}

install_goview_nginx_site() {
  local temp_file
  temp_file="$(mktemp)"

  cat >"$temp_file" <<NGINXEOF
server {
    listen $GOVIEW_PORT;
    server_name _;
    root $DEPLOY_BASE_DIR/current/goview;
    index index.html;

    access_log /var/log/nginx/smart-home-system-goview.access.log;
    error_log /var/log/nginx/smart-home-system-goview.error.log;

    client_max_body_size 100m;

    location ^~ /api/v1/ws/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
        proxy_connect_timeout 60s;
        proxy_buffering off;
    }

    location ^~ /api/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
        proxy_connect_timeout 60s;
    }

    location ^~ /static/uploads/goview/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        expires 30d;
        add_header Cache-Control "public";
    }

    location / {
        try_files \$uri \$uri/ /index.html;
    }
}
NGINXEOF

  sudo_run install -D -m 0644 "$temp_file" /etc/nginx/sites-available/smart-home-system-goview-18081.conf
  rm -f "$temp_file"
}

install_amis_nginx_site() {
  local temp_file
  temp_file="$(mktemp)"

  cat >"$temp_file" <<NGINXEOF
server {
    listen $AMIS_PORT;
    server_name _;
    root $DEPLOY_BASE_DIR/current/amis;
    index index.html;

    access_log /var/log/nginx/smart-home-system-amis.access.log;
    error_log /var/log/nginx/smart-home-system-amis.error.log;

    client_max_body_size 100m;

    location ^~ /api/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
        proxy_connect_timeout 60s;
    }

    location ^~ /amis-editor/ {
        alias $DEPLOY_BASE_DIR/current/amis/;
        try_files \$uri \$uri/ /amis-editor/index.html;
    }

    location / {
        try_files \$uri \$uri/ /index.html;
    }
}
NGINXEOF

  sudo_run install -D -m 0644 "$temp_file" /etc/nginx/sites-available/smart-home-system-amis-18083.conf
  rm -f "$temp_file"
}

enable_nginx_sites() {
  sudo_run rm -f /etc/nginx/sites-enabled/amis-editor-demo-18083.conf
  sudo_run ln -sfn /etc/nginx/sites-available/smart-home-system-frontend-18080.conf /etc/nginx/sites-enabled/smart-home-system-frontend-18080.conf
  sudo_run ln -sfn /etc/nginx/sites-available/smart-home-system-goview-18081.conf /etc/nginx/sites-enabled/smart-home-system-goview-18081.conf
  sudo_run ln -sfn /etc/nginx/sites-available/smart-home-system-amis-18083.conf /etc/nginx/sites-enabled/smart-home-system-amis-18083.conf
}

cleanup_releases() {
  mapfile -t release_dirs < <(find "$DEPLOY_BASE_DIR/releases" -mindepth 1 -maxdepth 1 -type d | sort -r)
  if ((${#release_dirs[@]} > RELEASE_KEEP_COUNT)); then
    for old_release in "${release_dirs[@]:RELEASE_KEEP_COUNT}"; do
      rm -rf "$old_release"
    done
  fi
}

main() {
  printf '[远端部署] 开始检查并安装远端依赖...\n'
  ensure_packages

  mkdir -p "$DEPLOY_BASE_DIR/releases" "$DEPLOY_BASE_DIR/shared/static/uploads/goview" "$DEPLOY_BASE_DIR/shared/logs" "$DEPLOY_BASE_DIR/shared/run"

  printf '[远端部署] 开始写入后端环境变量...\n'
  write_backend_env

  printf '[远端部署] 开始整理发布目录...\n'
  prepare_release_layout
  prepare_ide_workspace
  ensure_nginx_static_permissions

  printf '[远端部署] 开始安装 systemd 与 Nginx 配置...\n'
  install_backend_service
  install_frontend_nginx_site
  install_goview_nginx_site
  install_amis_nginx_site
  enable_nginx_sites

  sudo_run systemctl daemon-reload
  sudo_run systemctl enable --now smart-home-system-backend.service

  sudo_run nginx -t
  sudo_run systemctl enable nginx >/dev/null 2>&1 || true
  sudo_run systemctl reload nginx || sudo_run systemctl restart nginx
  sudo_run systemctl restart smart-home-system-backend.service

  wait_for_http "http://127.0.0.1:$BACKEND_PORT/healthz" "后端服务"
  wait_for_http "http://127.0.0.1:$FRONTEND_PORT/login" "主平台前端"
  wait_for_http "http://127.0.0.1:$FRONTEND_PORT/amis-editor/" "主平台 Amis 代理"
  wait_for_http "http://127.0.0.1:$FRONTEND_PORT/amis-sdk/sdk.js" "主平台 Amis SDK 静态资源"
  verify_existing_h5_release
  wait_for_http "http://127.0.0.1:$GOVIEW_PORT/" "GoView 前端"
  wait_for_http "http://127.0.0.1:$AMIS_PORT/" "Amis 前端"

  cleanup_releases

  printf '[远端部署] 部署完成。\n'
}

main
EOF

  chmod +x "$remote_script"

  log "开始执行远端部署流程..."
  local remote_env_prefix
  printf -v remote_env_prefix '%s ' \
    "SUDO_PASSWORD=$(printf '%q' "$REMOTE_PASSWORD")" \
    "DEPLOY_BASE_DIR=$(printf '%q' "$DEPLOY_BASE_DIR")" \
    "REMOTE_RELEASE_DIR=$(printf '%q' "$REMOTE_RELEASE_DIR")" \
    "REMOTE_USER=$(printf '%q' "$REMOTE_USER")" \
    "PUBLIC_HOST=$(printf '%q' "$PUBLIC_HOST")" \
    "FRONTEND_PORT=$(printf '%q' "$FRONTEND_PORT")" \
    "GOVIEW_PORT=$(printf '%q' "$GOVIEW_PORT")" \
    "BACKEND_PORT=$(printf '%q' "$BACKEND_PORT")" \
    "AMIS_PORT=$(printf '%q' "$AMIS_PORT")" \
    "PUBLIC_BASE_URL=$(printf '%q' "$PUBLIC_BASE_URL")" \
    "MYSQL_HOST=$(printf '%q' "$MYSQL_HOST")" \
    "MYSQL_PORT=$(printf '%q' "$MYSQL_PORT")" \
    "MYSQL_USER=$(printf '%q' "$MYSQL_USER")" \
    "MYSQL_PASSWORD=$(printf '%q' "$MYSQL_PASSWORD")" \
    "MYSQL_DBNAME=$(printf '%q' "$MYSQL_DBNAME")" \
    "REDIS_ADDR=$(printf '%q' "$REDIS_ADDR")" \
    "REDIS_PASSWORD=$(printf '%q' "$REDIS_PASSWORD")" \
    "BOOTSTRAP_ADMIN_USERNAME=$(printf '%q' "$BOOTSTRAP_ADMIN_USERNAME")" \
    "BOOTSTRAP_ADMIN_PASSWORD=$(printf '%q' "$BOOTSTRAP_ADMIN_PASSWORD")" \
    "BOOTSTRAP_ADMIN_DISPLAY_NAME=$(printf '%q' "$BOOTSTRAP_ADMIN_DISPLAY_NAME")" \
    "IDE_BASE_URL=$(printf '%q' "$IDE_BASE_URL")" \
    "IDE_PASSWORD=$(printf '%q' "$IDE_PASSWORD")" \
    "IDE_WORKSPACE_PATH=$(printf '%q' "$IDE_WORKSPACE_PATH")" \
    "IDE_WORKSPACE_HOST_PATH=$(printf '%q' "$IDE_WORKSPACE_HOST_PATH")" \
    "RELEASE_KEEP_COUNT=$(printf '%q' "$RELEASE_KEEP_COUNT")"
  run_remote \
    "${remote_env_prefix}bash -s" <"$remote_script"

  rm -f "$remote_script"
}

verify_public_access() {
  log "开始执行公网访问验证..."
  curl -fsS "http://${PUBLIC_HOST}:${FRONTEND_PORT}/login" >/dev/null
  curl -fsS "http://${PUBLIC_HOST}:${FRONTEND_PORT}/amis-editor/" >/dev/null
  curl -fsS "http://${PUBLIC_HOST}:${FRONTEND_PORT}/amis-sdk/sdk.js" >/dev/null
  curl -fsS "http://${PUBLIC_HOST}:${GOVIEW_PORT}/" >/dev/null
  curl -fsS "http://${PUBLIC_HOST}:${AMIS_PORT}/" >/dev/null
}

print_summary() {
  cat <<EOF

云服务器部署完成：
- 主平台登录页：http://${PUBLIC_HOST}:${FRONTEND_PORT}/login
- GoView 登录页：http://${PUBLIC_HOST}:${GOVIEW_PORT}/#/login
- Amis 子系统：http://${PUBLIC_HOST}:${AMIS_PORT}/#/preview
- 在线 IDE 示例工作区：${IDE_WORKSPACE_PATH}
- 远端后端健康检查：http://127.0.0.1:${BACKEND_PORT}/healthz
- 远端发布目录：${REMOTE_RELEASE_DIR}
- 当前软链接：${DEPLOY_BASE_DIR}/current

默认演示账号：
- 用户名：${BOOTSTRAP_ADMIN_USERNAME}
- 密码：${BOOTSTRAP_ADMIN_PASSWORD}

下次可直接执行：
REMOTE_HOST=${REMOTE_HOST} REMOTE_USER=${REMOTE_USER} REMOTE_PASSWORD='***' ./scripts/deploy-cloud.sh
EOF
}

main() {
  require_local_env
  require_local_cmd sshpass
  require_local_cmd rsync
  require_local_cmd ssh
  require_local_cmd scp
  require_local_cmd go
  require_local_cmd pnpm
  require_local_cmd curl

  mkdir -p "$DEPLOY_RUNTIME_DIR"

  log "开始构建并打包当前版本：$RELEASE_NAME"
  prepare_local_stage_dir
  build_backend
  build_frontend
  build_goview
  build_amis
  prepare_ide_workspace
  write_release_metadata
  upload_release
  run_remote_deploy_script
  verify_public_access
  print_summary
}

main "$@"
