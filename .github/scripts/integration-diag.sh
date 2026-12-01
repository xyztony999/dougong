#!/usr/bin/env bash
# 集成测试失败时收集现场。每条命令都尽力而为：任何一条出错都不影响后面的输出。
# 用法：sudo -E bash .github/scripts/integration-diag.sh
set -u

DATA_DIR=/var/lib/dougong
section() { printf '\n===== %s =====\n' "$1"; }

section "runner"
uname -a
printf 'init 进程：%s\n' "$(ps -p 1 -o comm= 2>/dev/null)"
id -un

section "systemd 状态"
systemctl is-system-running 2>&1 | head -1
systemctl status dougong --no-pager 2>&1 | head -25

section "dougong 服务日志（systemd）"
journalctl -u dougong -n 120 --no-pager 2>&1 | tail -120

section "dougong 服务日志（手工拉起时的日志文件）"
tail -120 "$DATA_DIR/dougong-smoke.log" 2>/dev/null

section "dougong CLI"
dougong version 2>&1
dougong info -config "$DATA_DIR/dougong.json" 2>&1

section "监听端口"
ss -lntp 2>/dev/null | head -30

section "nginx"
nginx -t 2>&1
ls -la /etc/nginx/sites-enabled /etc/nginx/conf.d 2>&1
for f in /etc/nginx/sites-enabled/dougong-*.conf; do
  [ -f "$f" ] && { echo "--- $f"; cat "$f"; }
done
tail -30 /var/log/nginx/error.log 2>/dev/null

section "MySQL"
mysqladmin status 2>&1
tail -30 /var/log/mysql/error.log 2>/dev/null
tail -30 /var/log/dougong-mysql.log 2>/dev/null

section "Redis"
pgrep -a redis-server 2>&1
redis-cli -h 127.0.0.1 ping 2>&1

section "面板数据目录"
ls -la "$DATA_DIR" 2>&1
