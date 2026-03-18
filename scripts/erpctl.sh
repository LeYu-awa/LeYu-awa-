#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
BACKEND_DIR="$ROOT_DIR/backend"
ENV_EXAMPLE="$ROOT_DIR/.env.local.example"
ENV_LOCAL="$ROOT_DIR/.env.local"
RUNTIME_DIR="$ROOT_DIR/.runtime"
LOG_DIR="$RUNTIME_DIR/logs"
PID_DIR="$RUNTIME_DIR/pids"

mkdir -p "$LOG_DIR" "$PID_DIR"

log_info() { printf '[INFO] %s\n' "$*"; }
log_warn() { printf '[WARN] %s\n' "$*"; }
log_error() { printf '[ERROR] %s\n' "$*" >&2; }
die() { log_error "$*"; exit 1; }

command_exists() { command -v "$1" >/dev/null 2>&1; }

install_hint() {
  case "$1" in
    docker) printf 'run: bash scripts/erpctl.sh install-env' ;;
    go) printf 'install Go (recommended >= 1.22)' ;;
    node) printf 'install Node.js (recommended >= 20)' ;;
    npm) printf 'install npm with Node.js' ;;
    curl) printf 'install curl via apt/yum/apk' ;;
    python3) printf 'install python3 for static hosting' ;;
    mysql) printf 'install mysql-client if manual SQL checks are needed' ;;
    ss) printf 'install iproute2 package' ;;
    *) printf '' ;;
  esac
}

require_cmd() {
  local cmd="$1"
  if ! command_exists "$cmd"; then
    local hint
    hint="$(install_hint "$cmd")"
    if [ -n "$hint" ]; then
      die "missing command: $cmd ($hint)"
    fi
    die "missing command: $cmd"
  fi
}

safe_run() {
  if command_exists timeout; then
    timeout 8 "$@"
  else
    "$@"
  fi
}

load_env() {
  if [ -f "$ENV_LOCAL" ]; then
    set -a
    # shellcheck disable=SC1090
    source "$ENV_LOCAL"
    set +a
  fi
}

pid_file() { printf '%s/%s.pid' "$PID_DIR" "$1"; }
log_file() { printf '%s/%s.log' "$LOG_DIR" "$1"; }

read_pid() {
  local file="$1"
  if [ -f "$file" ]; then
    tr -d ' \t\r\n' <"$file"
  fi
}

pid_running() {
  local pid="$1"
  kill -0 "$pid" >/dev/null 2>&1
}

stop_service() {
  local name="$1"
  local file
  file="$(pid_file "$name")"
  if [ ! -f "$file" ]; then
    log_info "$name not running"
    return 0
  fi

  local pid
  pid="$(read_pid "$file")"
  if [ -z "$pid" ]; then
    rm -f "$file"
    log_warn "$name pid file empty, cleaned"
    return 0
  fi

  if pid_running "$pid"; then
    kill "$pid" || true
    for _ in $(seq 1 20); do
      if ! pid_running "$pid"; then
        rm -f "$file"
        log_info "$name stopped"
        return 0
      fi
      sleep 0.5
    done
    log_warn "$name did not exit in time, force kill"
    kill -9 "$pid" || true
  fi

  rm -f "$file"
  log_info "$name stopped"
}

service_status() {
  local name="$1"
  local file
  file="$(pid_file "$name")"
  if [ ! -f "$file" ]; then
    printf '%s: stopped\n' "$name"
    return 1
  fi

  local pid
  pid="$(read_pid "$file")"
  if [ -n "$pid" ] && pid_running "$pid"; then
    printf '%s: running (pid %s)\n' "$name" "$pid"
    return 0
  fi

  printf '%s: stopped (stale pid file)\n' "$name"
  return 1
}

port_in_use() {
  local port="$1"
  if command_exists ss; then
    ss -ltn "( sport = :${port} )" | awk 'NR>1 {print $4}' | grep -q ":${port}$"
    return $?
  fi
  if command_exists lsof; then
    lsof -iTCP:"$port" -sTCP:LISTEN -n -P >/dev/null 2>&1
    return $?
  fi
  require_cmd ss
}

assert_port_free() {
  local port="$1"
  local name="$2"
  if port_in_use "$port"; then
    die "$name port $port is already in use"
  fi
}

wait_http_ok() {
  local url="$1"
  local retries="${2:-30}"
  local delay="${3:-2}"
  for _ in $(seq 1 "$retries"); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep "$delay"
  done
  return 1
}

compose_cmd() {
  if command_exists docker && docker compose version >/dev/null 2>&1; then
    printf 'docker compose'
    return 0
  fi
  if command_exists docker-compose; then
    printf 'docker-compose'
    return 0
  fi
  return 1
}

ensure_env_file() {
  local required_keys
  required_keys=(
    DATABASE_HOST DATABASE_PORT DATABASE_USER DATABASE_PASSWORD DATABASE_DB
    MYSQL_CONTAINER_NAME MYSQL_ROOT_PASSWORD
    DEFAULT_ADMIN_USERNAME DEFAULT_ADMIN_PASSWORD
    BACKEND_HOST BACKEND_PORT FRONTEND_PORT VITE_APP_BASE_API
  )

  [ -f "$ENV_EXAMPLE" ] || die "missing $ENV_EXAMPLE"

  if [ ! -f "$ENV_LOCAL" ]; then
    cp "$ENV_EXAMPLE" "$ENV_LOCAL"
    log_info "created .env.local from template"
  else
    log_info ".env.local already exists"
  fi

  local key
  local patched=0
  for key in "${required_keys[@]}"; do
    if ! grep -Eq "^${key}=" "$ENV_LOCAL"; then
      local line
      line="$(grep -E "^${key}=" "$ENV_EXAMPLE" || true)"
      if [ -n "$line" ]; then
        printf '\n%s\n' "$line" >>"$ENV_LOCAL"
        patched=1
        log_warn "added missing key to .env.local: $key"
      fi
    fi
  done

  if [ "$patched" -eq 1 ]; then
    log_info "updated .env.local with missing keys"
  fi
}

doctor() {
  local pass=0
  local warn=0
  local fail=0

  check_required() {
    local cmd="$1"
    local hint="$2"
    if command_exists "$cmd"; then
      local ver='available'
      if safe_run "$cmd" --version >/dev/null 2>&1; then
        ver="$(safe_run "$cmd" --version 2>/dev/null | sed -n '1p' || echo available)"
      fi
      log_info "PASS: $cmd ($ver)"
      pass=$((pass + 1))
    else
      log_error "FAIL: $cmd not found. $hint"
      fail=$((fail + 1))
    fi
  }

  check_optional() {
    local cmd="$1"
    local hint="$2"
    if command_exists "$cmd"; then
      log_info "PASS: optional $cmd available"
      pass=$((pass + 1))
    else
      log_warn "WARN: optional $cmd missing. $hint"
      warn=$((warn + 1))
    fi
  }

  log_info "checking runtime environment..."
  check_required docker "Install Docker (or run: bash scripts/erpctl.sh install-env)."
  if safe_run docker compose version >/dev/null 2>&1 || command_exists docker-compose; then
    log_info "PASS: docker compose available"
    pass=$((pass + 1))
  else
    log_error "FAIL: docker compose not found. Install Docker Compose plugin."
    fail=$((fail + 1))
  fi

  if command_exists docker; then
    if safe_run docker info >/dev/null 2>&1; then
      log_info "PASS: docker daemon is running"
      pass=$((pass + 1))
    else
      log_warn "WARN: docker installed but daemon not running (try: sudo systemctl start docker)"
      warn=$((warn + 1))
    fi
  fi

  check_required go "Install Go (recommended >= 1.22)."
  check_required node "Install Node.js (recommended >= 20)."
  check_required npm "Install npm with Node.js."
  check_required python3 "Install python3 for frontend static hosting."
  check_required curl "Install curl for health checks."
  check_optional mysql "Install mysql-client if you need manual SQL checks."

  if [ -f "$ENV_LOCAL" ]; then
    log_info "PASS: .env.local exists"
    pass=$((pass + 1))
  else
    log_warn "WARN: .env.local missing. Run: bash scripts/erpctl.sh setup-env"
    warn=$((warn + 1))
  fi

  if [ -f "$ENV_EXAMPLE" ]; then
    log_info "PASS: .env.local.example exists"
    pass=$((pass + 1))
  else
    log_error "FAIL: .env.local.example missing"
    fail=$((fail + 1))
  fi

  log_info "doctor summary: pass=$pass warn=$warn fail=$fail"
  [ "$fail" -eq 0 ] || exit 1
}

install_env() {
  if [ "$(id -u)" -eq 0 ]; then
    SUDO=""
  elif command_exists sudo; then
    SUDO="sudo"
  else
    die "sudo is required when not running as root"
  fi

  [ -f /etc/debian_version ] || die "install-env supports Ubuntu/Debian only"

  local node_major="${NODE_MAJOR:-20}"
  local go_version="${GO_VERSION:-1.25.5}"
  local install_pm2="${INSTALL_PM2:-0}"

  apt_install() {
    $SUDO apt-get install -y "$@"
  }

  log_info "updating apt index..."
  $SUDO apt-get update -y
  log_info "installing base packages..."
  apt_install ca-certificates curl gnupg lsb-release tar python3

  if ! command_exists docker; then
    log_info "installing docker engine + compose plugin..."
    $SUDO install -m 0755 -d /etc/apt/keyrings
    curl -fsSL https://download.docker.com/linux/ubuntu/gpg | $SUDO gpg --dearmor -o /etc/apt/keyrings/docker.gpg
    $SUDO chmod a+r /etc/apt/keyrings/docker.gpg
    . /etc/os-release
    local distro_id="${ID:-ubuntu}"
    local distro_codename="${VERSION_CODENAME:-$(lsb_release -cs)}"
    printf 'deb [arch=%s signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/%s %s stable\n' \
      "$(dpkg --print-architecture)" "$distro_id" "$distro_codename" | $SUDO tee /etc/apt/sources.list.d/docker.list >/dev/null
    $SUDO apt-get update -y
    apt_install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
  else
    log_info "docker already installed"
    if ! docker compose version >/dev/null 2>&1; then
      apt_install docker-compose-plugin
    fi
  fi

  if ! command_exists node || ! command_exists npm; then
    log_info "installing Node.js ${node_major}.x ..."
    curl -fsSL "https://deb.nodesource.com/setup_${node_major}.x" | $SUDO bash -
    apt_install nodejs
  else
    log_info "node/npm already installed"
  fi

  if ! command_exists go; then
    log_info "installing Go ${go_version} ..."
    local arch
    arch="$(dpkg --print-architecture)"
    local go_arch
    case "$arch" in
      amd64) go_arch='amd64' ;;
      arm64) go_arch='arm64' ;;
      *) die "unsupported architecture for Go auto install: $arch" ;;
    esac
    local tar_file="/tmp/go${go_version}.linux-${go_arch}.tar.gz"
    curl -fL "https://go.dev/dl/go${go_version}.linux-${go_arch}.tar.gz" -o "$tar_file"
    $SUDO rm -rf /usr/local/go
    $SUDO tar -C /usr/local -xzf "$tar_file"
    $SUDO ln -sf /usr/local/go/bin/go /usr/local/bin/go
    rm -f "$tar_file"
  else
    log_info "go already installed"
  fi

  if [ "$install_pm2" = '1' ]; then
    if ! command_exists pm2; then
      log_info "installing pm2 globally..."
      $SUDO npm install -g pm2
    else
      log_info "pm2 already installed"
    fi
  else
    log_info "skip pm2 install (set INSTALL_PM2=1 to enable)"
  fi

  if [ -n "$SUDO" ] && ! id -nG "$USER" 2>/dev/null | grep -qw docker; then
    log_warn "adding $USER to docker group (re-login required)"
    $SUDO usermod -aG docker "$USER" || true
  fi

  log_info "done. run: bash scripts/erpctl.sh doctor"
}

mysql_up() {
  load_env
  local mysql_container_name="${MYSQL_CONTAINER_NAME:-erp_mysql}"
  require_cmd docker
  local compose
  compose="$(compose_cmd || true)"
  [ -n "$compose" ] || die "docker compose not found"
  [ -f "$ROOT_DIR/docker-compose.yml" ] || die "missing compose file: $ROOT_DIR/docker-compose.yml"

  log_info "starting mysql container..."
  $compose -f "$ROOT_DIR/docker-compose.yml" up -d mysql
  log_info "waiting mysql healthy..."
  for _ in $(seq 1 30); do
    local status
    status="$(docker inspect --format='{{if .State.Health}}{{.State.Health.Status}}{{else}}unknown{{end}}' "$mysql_container_name" 2>/dev/null || true)"
    if [ "$status" = 'healthy' ]; then
      log_info "mysql ready"
      return 0
    fi
    sleep 2
  done
  die "mysql not healthy yet, run: bash scripts/erpctl.sh logs mysql"
}

mysql_down() {
  load_env
  if ! command_exists docker; then
    log_warn "docker not found, skip mysql down"
    return 0
  fi
  local compose
  compose="$(compose_cmd || true)"
  if [ -z "$compose" ]; then
    log_warn "docker compose not found, skip mysql down"
    return 0
  fi
  log_info "stopping mysql container..."
  $compose -f "$ROOT_DIR/docker-compose.yml" stop mysql
  log_info "mysql stopped"
}

mysql_logs() {
  load_env
  local mysql_container_name="${MYSQL_CONTAINER_NAME:-erp_mysql}"
  require_cmd docker
  if ! docker ps -a --format '{{.Names}}' | grep -q "^${mysql_container_name}$"; then
    log_warn "mysql container ${mysql_container_name} not found"
    return 0
  fi
  docker logs --tail 200 "$mysql_container_name"
}

backend_up() {
  local mode="${1:-bg}"
  [ "$mode" = 'bg' ] || [ "$mode" = 'fg' ] || die "invalid backend mode: $mode (use bg|fg)"
  load_env

  export DATABASE_HOST="${DATABASE_HOST:-127.0.0.1}"
  export DATABASE_PORT="${DATABASE_PORT:-3306}"
  export DATABASE_USER="${DATABASE_USER:-erp_user}"
  export DATABASE_PASSWORD="${DATABASE_PASSWORD:-erp123456}"
  export DATABASE_DB="${DATABASE_DB:-erp_db}"
  export DEFAULT_ADMIN_USERNAME="${DEFAULT_ADMIN_USERNAME:-admin}"
  export DEFAULT_ADMIN_PASSWORD="${DEFAULT_ADMIN_PASSWORD:-123456}"
  export BACKEND_HOST="${BACKEND_HOST:-0.0.0.0}"
  export BACKEND_PORT="${BACKEND_PORT:-8080}"
  export ERP_SERVER_HOST="$BACKEND_HOST"
  export ERP_SERVER_PORT="$BACKEND_PORT"

  require_cmd go
  require_cmd curl

  local file
  file="$(pid_file backend)"
  local out
  out="$(log_file backend)"
  if [ -f "$file" ]; then
    local pid
    pid="$(read_pid "$file")"
    if [ -n "$pid" ] && pid_running "$pid"; then
      log_info "backend already running (pid $pid)"
      return 0
    fi
    rm -f "$file"
  fi

  assert_port_free "$BACKEND_PORT" backend

  local cmd
  cmd="cd \"$BACKEND_DIR\" && go run ."
  if [ "$mode" = 'fg' ]; then
    log_info "starting backend in foreground on :$BACKEND_PORT"
    exec bash -lc "$cmd"
  fi

  log_info "starting backend in background on :$BACKEND_PORT"
  nohup bash -lc "$cmd" >"$out" 2>&1 &
  echo "$!" >"$file"

  if wait_http_ok "http://127.0.0.1:${BACKEND_PORT}/health" 30 1; then
    log_info "backend started (pid $(read_pid "$file"))"
    log_info "log: $out"
    return 0
  fi

  stop_service backend || true
  die "backend health check failed, see log: $out"
}

backend_down() { stop_service backend; }
backend_logs() {
  local out
  out="$(log_file backend)"
  [ -f "$out" ] || { log_warn "backend log not found: $out"; return 0; }
  tail -n 200 "$out"
}

frontend_up() {
  local mode="${1:-prod}"
  local run_mode="${2:-bg}"
  [ "$mode" = 'prod' ] || [ "$mode" = 'dev' ] || die "invalid frontend mode: $mode (use prod|dev)"
  [ "$run_mode" = 'bg' ] || [ "$run_mode" = 'fg' ] || die "invalid run mode: $run_mode (use bg|fg)"

  load_env
  local frontend_port="${FRONTEND_PORT:-8081}"
  local backend_port="${BACKEND_PORT:-8080}"

  require_cmd node
  require_cmd npm
  require_cmd curl
  if [ "$mode" = 'prod' ]; then
    require_cmd python3
  fi

  local file
  file="$(pid_file frontend)"
  local out
  out="$(log_file frontend)"
  if [ -f "$file" ]; then
    local pid
    pid="$(read_pid "$file")"
    if [ -n "$pid" ] && pid_running "$pid"; then
      log_info "frontend already running (pid $pid)"
      return 0
    fi
    rm -f "$file"
  fi

  assert_port_free "$frontend_port" frontend

  local cmd
  if [ "$mode" = 'dev' ]; then
    cmd="cd \"$ROOT_DIR\" && npm install && npm run dev -- --host 0.0.0.0 --port ${frontend_port}"
  else
    cmd="cd \"$ROOT_DIR\" && npm install && VITE_APP_BASE_API=${VITE_APP_BASE_API:-http://127.0.0.1:${backend_port}} npm run build && python3 -m http.server ${frontend_port} --directory dist"
  fi

  if [ "$run_mode" = 'fg' ]; then
    log_info "starting frontend in foreground mode=${mode} port=${frontend_port}"
    exec bash -lc "$cmd"
  fi

  log_info "starting frontend in background mode=${mode} port=${frontend_port}"
  nohup bash -lc "$cmd" >"$out" 2>&1 &
  echo "$!" >"$file"

  if wait_http_ok "http://127.0.0.1:${frontend_port}" 45 1; then
    log_info "frontend started (pid $(read_pid "$file"))"
    log_info "log: $out"
    return 0
  fi

  stop_service frontend || true
  die "frontend health check failed, see log: $out"
}

frontend_down() { stop_service frontend; }
frontend_logs() {
  local out
  out="$(log_file frontend)"
  [ -f "$out" ] || { log_warn "frontend log not found: $out"; return 0; }
  tail -n 200 "$out"
}

health_check() {
  load_env
  local backend_port="${BACKEND_PORT:-8080}"
  local frontend_port="${FRONTEND_PORT:-8081}"
  local mysql_container_name="${MYSQL_CONTAINER_NAME:-erp_mysql}"
  local ok=0
  local fail=0

  check() {
    local name="$1"
    local cmd="$2"
    if bash -lc "$cmd" >/dev/null 2>&1; then
      log_info "PASS: $name"
      ok=$((ok + 1))
    else
      log_error "FAIL: $name"
      fail=$((fail + 1))
    fi
  }

  check "mysql container running" "command -v docker >/dev/null 2>&1 && docker ps --format '{{.Names}}' | grep -q '^${mysql_container_name}$'"
  check "mysql healthy" "command -v docker >/dev/null 2>&1 && [ \"$(docker inspect --format='{{if .State.Health}}{{.State.Health.Status}}{{else}}unknown{{end}}' ${mysql_container_name} 2>/dev/null)\" = \"healthy\" ]"
  check "backend /health" "curl -fsS http://127.0.0.1:${backend_port}/health"
  check "frontend reachable" "curl -fsS http://127.0.0.1:${frontend_port}"

  log_info "health summary: pass=$ok fail=$fail"
  [ "$fail" -eq 0 ] || exit 1
}

status_all() {
  load_env
  local backend_port="${BACKEND_PORT:-8080}"
  local frontend_port="${FRONTEND_PORT:-8081}"
  local mysql_container_name="${MYSQL_CONTAINER_NAME:-erp_mysql}"

  log_info "runtime status"
  service_status backend || true
  service_status frontend || true

  if command_exists docker && docker ps --format '{{.Names}}' | grep -q "^${mysql_container_name}$"; then
    local health
    health="$(docker inspect --format='{{if .State.Health}}{{.State.Health.Status}}{{else}}unknown{{end}}' "$mysql_container_name" 2>/dev/null || true)"
    printf 'mysql: running (%s)\n' "${health:-unknown}"
  else
    printf 'mysql: stopped\n'
  fi

  if port_in_use "$backend_port"; then
    printf 'backend port %s: listening\n' "$backend_port"
  else
    printf 'backend port %s: closed\n' "$backend_port"
  fi

  if port_in_use "$frontend_port"; then
    printf 'frontend port %s: listening\n' "$frontend_port"
  else
    printf 'frontend port %s: closed\n' "$frontend_port"
  fi
}

all_up() {
  local frontend_mode="${1:-prod}"
  local frontend_run_mode="${2:-bg}"
  local backend_run_mode="${3:-bg}"

  log_info "preparing env"
  ensure_env_file
  log_info "starting mysql"
  mysql_up
  log_info "starting backend (${backend_run_mode})"
  backend_up "$backend_run_mode"
  log_info "starting frontend mode=${frontend_mode} (${frontend_run_mode})"
  frontend_up "$frontend_mode" "$frontend_run_mode"
  log_info "running health check"
  health_check
}

all_down() {
  log_info "stopping frontend"
  frontend_down
  log_info "stopping backend"
  backend_down
  log_info "stopping mysql"
  mysql_down
}

usage() {
  cat <<'EOF'
Usage:
  bash scripts/erpctl.sh doctor
  bash scripts/erpctl.sh install-env
  bash scripts/erpctl.sh setup-env
  bash scripts/erpctl.sh up [prod|dev] [bg|fg] [bg|fg]
  bash scripts/erpctl.sh down
  bash scripts/erpctl.sh status
  bash scripts/erpctl.sh health
  bash scripts/erpctl.sh logs <backend|frontend|mysql>
  bash scripts/erpctl.sh mysql <up|down|logs>
  bash scripts/erpctl.sh backend <up|down|logs> [bg|fg]
  bash scripts/erpctl.sh frontend <up|down|logs> [prod|dev] [bg|fg]
EOF
}

main() {
  local cmd="${1:-}"
  shift || true

  case "$cmd" in
    doctor) doctor ;;
    install-env) install_env ;;
    setup-env) ensure_env_file ;;
    up) all_up "${1:-prod}" "${2:-bg}" "${3:-bg}" ;;
    down) all_down ;;
    status) status_all ;;
    health) health_check ;;
    logs)
      case "${1:-}" in
        backend) backend_logs ;;
        frontend) frontend_logs ;;
        mysql) mysql_logs ;;
        *) usage; exit 1 ;;
      esac
      ;;
    mysql)
      case "${1:-up}" in
        up) mysql_up ;;
        down) mysql_down ;;
        logs) mysql_logs ;;
        *) usage; exit 1 ;;
      esac
      ;;
    backend)
      case "${1:-up}" in
        up) backend_up "${2:-bg}" ;;
        down) backend_down ;;
        logs) backend_logs ;;
        *) usage; exit 1 ;;
      esac
      ;;
    frontend)
      case "${1:-up}" in
        up) frontend_up "${2:-prod}" "${3:-bg}" ;;
        down) frontend_down ;;
        logs) frontend_logs ;;
        *) usage; exit 1 ;;
      esac
      ;;
    *)
      usage
      exit 1
      ;;
  esac
}

main "$@"
