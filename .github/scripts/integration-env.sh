#!/usr/bin/env bash
# 集成测试的环境准备（目标：GitHub Actions 的 ubuntu runner，以 root 运行——工作流里经 sudo 调用）。
#
# 做四件事：
#   1. 装 nginx / MySQL / Redis 并跑起来（面板要接管的就是这些真实服务）
#   2. 探测 systemd 与 D-Bus 能力，如实记录——托管 runner 上哪些 systemd 类能力测不了
#   3. 用 install.sh 装面板并启动；systemd 不可用时跳过 install.sh 的服务步骤，手工拉起
#   4. 等面板可访问，把冒烟脚本要用的参数写进环境文件
#
# 用法：sudo bash .github/scripts/integration-env.sh [面板二进制] [环境文件] [步骤摘要文件]
#   后两个参数在 GitHub Actions 里传 $GITHUB_ENV 与 $GITHUB_STEP_SUMMARY——显式传而不用
#   sudo -E，因为 sudo 是否允许保留环境取决于 sudoers 策略。
#   环境文件缺省：$GITHUB_ENV，再缺省 /tmp/dougong-integration.env
# 环境文件里写入：
#   SMOKE_BASE_URL            面板地址（http://127.0.0.1:<端口>）
#   SMOKE_SYSTEMD / SMOKE_DBUS 1 = 该能力可用并已真实执行，0 = 已跳过
#   SMOKE_DB_USER / SMOKE_DB_PASS / SMOKE_REDIS_PASS   冒烟用的数据库账号（每次运行随机生成）
#   SMOKE_ADMIN_USER / SMOKE_ADMIN_PASSWORD            冒烟与 e2e 用的面板管理员账号（密码每次随机生成）
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BIN="${1:-$ROOT/out/dougong-linux-amd64}"
ENV_FILE="${2:-${GITHUB_ENV:-${INTEGRATION_ENV_FILE:-/tmp/dougong-integration.env}}}"
SUMMARY_FILE="${3:-${GITHUB_STEP_SUMMARY:-}}"
WEBROOT=/var/www/dougong-smoke
TLS_DIR=/etc/nginx/ssl
DATA_DIR=/var/lib/dougong
# 预置的 HTTPS 站点：用来验证面板的证书扫描能把存量证书纳管进来。
TLS_DOMAIN=tls.dougong.test
TLS_PORT=18443

SMOKE_SYSTEMD=0
SMOKE_DBUS=0
SMOKE_BASE_URL=""
SMOKE_DB_USER=dougong_ci
SMOKE_DB_PASS=""
SMOKE_REDIS_PASS=""
SMOKE_ADMIN_USER="${SMOKE_ADMIN_USER:-admin}"
SMOKE_ADMIN_PASSWORD="${SMOKE_ADMIN_PASSWORD:-$(openssl rand -hex 16)}"

say() { printf '>> %s\n' "$*"; }
skip() { printf 'SKIP  %s\n' "$*"; }

# ---------------------------------------------------------------- 1. 依赖服务

install_packages() {
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq
  # 镜像里预装了其中一部分；没装的这里补齐。mysql-client / redis-tools 是面板连库要用的客户端；
  # cron 让「计划任务」相关用例在真有 crontab 的环境里跑（没有 crontab 时面板返回空清单，不报错）。
  apt-get install -y -qq nginx mysql-server mysql-client redis-server redis-tools cron openssl >/dev/null
}

prepare_nginx() {
  # 静态站点根目录：面板建站后 nginx 应当能把它服出来。
  mkdir -p "$WEBROOT"
  printf '<!doctype html><html><body>dougong-integration-smoke</body></html>\n' > "$WEBROOT/index.html"

  # 自签证书 + 预置 HTTPS server 块（conf.d 是面板的扫描目录之一）。
  mkdir -p "$TLS_DIR"
  openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj "/CN=$TLS_DOMAIN" \
    -keyout "$TLS_DIR/dougong-smoke.key" -out "$TLS_DIR/dougong-smoke.crt" >/dev/null 2>&1
  chmod 0600 "$TLS_DIR/dougong-smoke.key"
  cat > "/etc/nginx/conf.d/dougong-smoke-tls.conf" <<EOF
server {
    listen 127.0.0.1:$TLS_PORT ssl;
    server_name $TLS_DOMAIN;
    ssl_certificate     $TLS_DIR/dougong-smoke.crt;
    ssl_certificate_key $TLS_DIR/dougong-smoke.key;
    root $WEBROOT;
    index index.html;
}
EOF
  # 上一次运行留下的面板建站配置会让「建站」步骤报站点已存在；清掉保证可重复运行。
  rm -f /etc/nginx/sites-enabled/dougong-smoke.dougong.test.conf /etc/nginx/conf.d/dougong-smoke.dougong.test.conf

  if [ "$SMOKE_SYSTEMD" = 1 ]; then
    systemctl restart nginx
  else
    # 已在运行就重载，没在运行才启动（支持在同一台机器上重复运行）。
    nginx -s reload 2>/dev/null || nginx
  fi
  nginx -t
  wait_for "nginx HTTPS 站点就绪" 15 curl -fsSk "https://127.0.0.1:$TLS_PORT/"
  curl -fsSk "https://127.0.0.1:$TLS_PORT/" | grep -q dougong-integration-smoke
}

start_mysql() {
  # 不依赖 root 的认证方式：不同镜像的 MySQL 给 root 配的认证插件并不一致（有的 auth_socket 免密，
  # 有的带随机密码），所以既不用 root 探活也不用 root 建号，而是用 --init-file 让 mysqld 在启动时
  # 直接建好冒烟账号，再用这个账号（TCP + 密码，与面板的连接方式相同）做就绪探测。
  # init 文件放在数据目录下并属主 mysql：AppArmor 的 mysqld 配置允许读那里，/tmp 未必。
  SMOKE_DB_PASS="$(openssl rand -hex 16)"
  local init=/var/lib/mysql/dougong-ci-init.sql host
  for host in 127.0.0.1 localhost ::1; do
    # shellcheck disable=SC2016  -- $host 需要在这里展开成 SQL 字面量
    printf "CREATE USER IF NOT EXISTS '%s'@'%s' IDENTIFIED BY '%s';\nGRANT ALL PRIVILEGES ON *.* TO '%s'@'%s' WITH GRANT OPTION;\n" \
      "$SMOKE_DB_USER" "$host" "$SMOKE_DB_PASS" "$SMOKE_DB_USER" "$host" >> "$init"
  done
  chown mysql:mysql "$init" && chmod 0600 "$init"
  if [ "$SMOKE_SYSTEMD" = 1 ]; then
    # 仍交给 systemd 启动（停服务会连带清掉 /var/run/mysqld，手工拉起会因建不了 socket 锁文件而退出）：
    # 用 drop-in 覆盖 ExecStart 带上 --init-file。
    local dropin=/etc/systemd/system/mysql.service.d/10-dougong-ci.conf
    mkdir -p "$(dirname "$dropin")"
    printf '[Service]\nExecStart=\nExecStart=/usr/sbin/mysqld --init-file=%s\n' "$init" > "$dropin"
    systemctl daemon-reload
    systemctl restart mysql
  else
    # 没有 systemd：发行版包已初始化好数据目录，直接后台拉起；socket 目录要自己建。
    mkdir -p /var/run/mysqld && chown mysql:mysql /var/run/mysqld
    nohup mysqld --user=mysql --init-file="$init" >/var/log/dougong-mysql.log 2>&1 &
  fi
  wait_for "MySQL 就绪（冒烟账号可登录）" 120 \
    env MYSQL_PWD="$SMOKE_DB_PASS" mysql --protocol=TCP -h 127.0.0.1 -P 3306 -u "$SMOKE_DB_USER" -e 'SELECT 1'
  rm -f "$init"
  MYSQL_PWD="$SMOKE_DB_PASS" mysql --protocol=TCP -h 127.0.0.1 -P 3306 -u "$SMOKE_DB_USER" -e 'SELECT 1' >/dev/null
}

start_redis() {
  # 不用发行版的服务单元：冒烟需要 requirepass（面板保存 Redis 凭据时密码不能为空），
  # 自己起一个参数明确的实例，有没有 systemd 都一样。
  if [ "$SMOKE_SYSTEMD" = 1 ]; then
    systemctl stop redis-server 2>/dev/null || true
  fi
  SMOKE_REDIS_PASS="$(openssl rand -hex 16)"
  redis-server --bind 127.0.0.1 --port 6379 --requirepass "$SMOKE_REDIS_PASS" \
    --save '' --appendonly no --daemonize yes
  wait_for "Redis 就绪" 30 env REDISCLI_AUTH="$SMOKE_REDIS_PASS" redis-cli -h 127.0.0.1 ping
  REDISCLI_AUTH="$SMOKE_REDIS_PASS" redis-cli -h 127.0.0.1 ping | grep -q PONG
}

# wait_for <名称> <秒数> <命令…>：每秒试一次命令，能跑通即返回；超时则报出名称并退出。
wait_for() {
  local what="$1" tries="$2"
  shift 2
  local i
  for ((i = 0; i < tries; i++)); do
    if "$@" >/dev/null 2>&1; then
      say "$what"
      return 0
    fi
    sleep 1
  done
  echo "等了 $tries 秒 $what 仍未就绪：$*" >&2
  return 1
}

# ---------------------------------------------------------------- 2. 能力探测

probe_systemd() {
  # systemd 是 1 号进程且 systemctl 能答话才算可用。is-system-running 返回 1 是 degraded
  # （个别预置单元没起来），启动我们自己的单元不受影响，所以 0 和 1 都算可用。
  if [ "$(ps -p 1 -o comm= 2>/dev/null || true)" = "systemd" ] && command -v systemctl >/dev/null 2>&1; then
    local state
    state="$(systemctl is-system-running >/dev/null 2>&1 && echo 0 || echo $?)"
    if [ "$state" -le 1 ]; then
      SMOKE_SYSTEMD=1
    fi
  fi
  # 面板的服务管理经系统 D-Bus 总线读 systemd，不起 systemd 的环境里多半也没有这个套接字。
  if [ -S /run/dbus/system_bus_socket ]; then
    SMOKE_DBUS=1
  fi
  say "systemd 能力：$SMOKE_SYSTEMD；D-Bus 能力：$SMOKE_DBUS"
}

# ---------------------------------------------------------------- 3. 安装面板

install_panel() {
  [ -f "$BIN" ] || { echo "找不到面板二进制：$BIN" >&2; return 1; }
  if [ "$SMOKE_SYSTEMD" = 1 ]; then
    say "systemd 可用：按真实安装流程执行 install.sh"
    DOUGONG_LANG=en bash "$ROOT/install.sh" "$BIN"
  else
    skip "install.sh 的 systemd 步骤（写 unit、enable、restart）：本环境没有可用的 systemd，改为手工安装二进制并后台拉起"
    install -m 0755 "$BIN" /usr/local/bin/dougong.new
    mv -f /usr/local/bin/dougong.new /usr/local/bin/dougong
    mkdir -p "$DATA_DIR"
    chmod 0700 "$DATA_DIR"
    nohup /usr/local/bin/dougong start -config "$DATA_DIR/dougong.json" >"$DATA_DIR/dougong-smoke.log" 2>&1 &
  fi
}

wait_panel() {
  # 监听端口是安装时随机生成的高位端口，从面板自己的 CLI 读出来。
  local port="" i
  for ((i = 0; i < 30; i++)); do
    port="$(/usr/local/bin/dougong info -config "$DATA_DIR/dougong.json" 2>/dev/null | sed -n 's/.*端口 \([0-9][0-9]*\).*/\1/p' | head -1)"
    if [ -n "$port" ]; then break; fi
    sleep 1
  done
  if [ -z "$port" ]; then
    echo "读不到面板监听端口（dougong info 没有输出）" >&2
    return 1
  fi
  SMOKE_BASE_URL="http://127.0.0.1:$port"
  wait_for "面板可访问 $SMOKE_BASE_URL" 30 curl -fsS "$SMOKE_BASE_URL/auth/init/check"
}

# ---------------------------------------------------------------- 4. 产出

write_env() {
  : > "$ENV_FILE"
  local name
  for name in SMOKE_BASE_URL SMOKE_SYSTEMD SMOKE_DBUS SMOKE_DB_USER SMOKE_DB_PASS SMOKE_REDIS_PASS \
    SMOKE_ADMIN_USER SMOKE_ADMIN_PASSWORD; do
    printf '%s=%s\n' "$name" "${!name}" >> "$ENV_FILE"
  done
  say "冒烟参数已写入 $ENV_FILE"
}

# 托管 runner 上测不了的 systemd 类能力，在这里说清楚，不留给读日志的人去猜。
write_summary() {
  if [ -z "$SUMMARY_FILE" ]; then return 0; fi
  local install_state="已跳过" service_state="已跳过"
  if [ "$SMOKE_SYSTEMD" = 1 ]; then install_state="已真实执行"; fi
  if [ "$SMOKE_DBUS" = 1 ]; then service_state="已真实执行"; fi
  {
    printf '## 集成测试：systemd 类能力在本机的覆盖情况\n\n'
    printf '| 能力 | 本次运行 | 说明 |\n|---|---|---|\n'
    printf '| nginx / MySQL / Redis 实联 | 已验证 | 真实安装并连接 |\n'
    printf '| install.sh 安装、由 systemd 拉起服务 | %s | 取决于 runner 是否以 systemd 为 1 号进程 |\n' "$install_state"
    printf '| 面板服务管理（经 D-Bus 读 systemd 单元） | %s | 取决于系统 D-Bus 总线是否可用 |\n' "$service_state"
    printf '| 开机自启、重启后恢复 | 未验证 | 托管 runner 不能重启，需要自建 runner 或实机 |\n'
    printf '| 环境管理（装包、配软件源）、Python 项目与 PM2 的 systemd 服务 | 未验证 | 会改动 runner 的包系统，不在冒烟范围 |\n'
    printf '| 终端（PTY）、容器的写操作、计划任务与备份的实际执行 | 未验证 | 依赖真实登录会话 / Docker 写操作 / 长时间任务 |\n'
  } >> "$SUMMARY_FILE"
}

# ---------------------------------------------------------------- 主流程

say "以 $(id -un) 身份运行；内核 $(uname -r)"
install_packages
probe_systemd
prepare_nginx
start_mysql
start_redis
install_panel
wait_panel
write_env
write_summary
say "环境就绪：$SMOKE_BASE_URL"
