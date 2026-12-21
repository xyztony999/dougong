#!/usr/bin/env bash
# ============================================================================
# 斗拱 Dougong 安装 / 升级脚本 / Install & upgrade script
# 可审计：每一行可读，零遥测，仅访问 GitHub Releases。
# Auditable: every line readable, zero telemetry, GitHub Releases only.
#
# 用法 / Usage:
#   curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
#   bash install.sh                            # 同上（从 GitHub Releases 装最新版）
#   bash install.sh ./dougong-linux-amd64      # 从本地二进制安装（离线 / 测试）
#   DOUGONG_LANG=en bash install.sh            # 非交互指定语言（zh|en；交互终端会询问）
#   DOUGONG_MIRROR=https://ghproxy.com sudo -E bash install.sh      # 国内加速前缀（三源统一）
#   DOUGONG_VERSION=v0.1.2 DOUGONG_MIRROR=... sudo -E bash install.sh  # 指定版本（跳过 API 查询）
#   DOUGONG_SKIP_SIGSTORE=1 bash install.sh  # 显式跳过 Sigstore 签名校验（仍校验 sha256；无 cosign 时的逃生口）
#
# 重复执行 = 升级：替换二进制并重启服务；配置与数据目录（/var/lib/dougong）不动。
# Re-running = upgrade: binary replaced & service restarted; config and the
# data dir (/var/lib/dougong) are left untouched.
# 卸载 / Uninstall:
#   systemctl disable --now dougong && rm -f /usr/local/bin/dougong \
#     /etc/systemd/system/dougong.service
# ============================================================================
set -euo pipefail

REPO="xyztony999/dougong"
BIN="/usr/local/bin/dougong"
DATA_DIR="/var/lib/dougong"
UNIT="/etc/systemd/system/dougong.service"

# ── 网络源 / Network sources ────────────────────────────────────────────────
# 国内服务器连 GitHub 常 RST——两条自助通道：
#   DOUGONG_MIRROR=https://ghproxy.com  拼接式加速前缀（对 github/raw/api 三源
#                                       统一生效；也可用任何同协议镜像）
#   DOUGONG_VERSION=v0.1.2              直接指定版本，跳过 api.github.com 最新版
#                                       查询（镜像不代理 API 时用这个）
# Mainland servers often get RST towards GitHub — two knobs:
#   DOUGONG_MIRROR: prefix-style accelerator applied to all three hosts
#   DOUGONG_VERSION: pin a version, skipping the api.github.com query
MIRROR="${DOUGONG_MIRROR:-}"
GH_BASE="https://github.com"
RAW_BASE="https://raw.githubusercontent.com"
API_BASE="https://api.github.com"
if [ -n "$MIRROR" ]; then
  GH_BASE="$MIRROR/$GH_BASE"
  RAW_BASE="$MIRROR/$RAW_BASE"
  API_BASE="$MIRROR/$API_BASE"
fi
# 短超时+有限重试：直连被 RST 时快速失败给出指引，而非挂死几分钟。
# Short timeout + bounded retries: fail fast with guidance instead of hanging.
CURL_OPTS="--connect-timeout 8 --retry 2 --retry-delay 2"

# ── Sigstore 发布签名 / Release signature ───────────────────────────────────
# 身份与颁发方以 .github/workflows/release.yml 顶部 env 为准（与面板在线更新
# internal/service/panel/updatetypes.go 的 sigstoreGitHubIssuer / sigstoreIdentityFmt
# 逐字一致）；改了这里要同步改两处与 SECURITY.md。
SIGSTORE_ISSUER="https://token.actions.githubusercontent.com"
PACKAGE="dougong-linux-amd64.tar.gz"
BUNDLE="$PACKAGE.sigstore.json"

# ── 0) 语言选择 / Language selection ────────────────────────────────────────
# 优先级：DOUGONG_LANG 环境变量 > 交互询问（经 /dev/tty——curl|bash 的 stdin 是
# 脚本管道，不能直接 read；无终端的非交互场景回退默认 zh）。
# Priority: DOUGONG_LANG env > interactive prompt (via /dev/tty; stdin is the
# script pipe under `curl | bash`) > default zh for non-interactive runs.
LANG_SEL="${DOUGONG_LANG:-}"
if [ -z "$LANG_SEL" ]; then
  # 探测放子壳、read 先置 stderr 抑制再打开 tty——重定向从左到右生效，
  # 顺序错了会把「无控制终端」报错泄漏到输出（Git Bash 实测坑）。
  if [ -e /dev/tty ] && (exec 3</dev/tty) 2>/dev/null; then
    printf '选择语言 / Select language: 1) 中文  2) English [1]: '
    sel=""
    IFS= read -r sel 2>/dev/null < /dev/tty || sel=1
    case "$sel" in
      2 | en | EN | english | English) LANG_SEL="en" ;;
      *) LANG_SEL="zh" ;; # 回车/EOF/其他输入 → 默认中文
    esac
  else
    LANG_SEL="zh" # /dev/tty 不可用（CI/容器等全非交互环境）→ 默认中文
  fi
fi

# msg "中文" "English" —— 按所选语言输出一行。
# set -u 防护（v0.1.15 实机修复）：用 ${n:-} 取值，单参数调用不再 unbound variable；
# 英文缺第二参数时回退第一参数（旧混合中英串兼容），中文恒用第一参数。
msg() {
  if [ "$LANG_SEL" = "en" ]; then printf '%s\n' "${2:-${1:-}}"; else printf '%s\n' "${1:-}"; fi
}

# ── 1) 前置检查 / Preflight ─────────────────────────────────────────────────
[ "$(id -u)" -eq 0 ] || { msg "错误：请以 root 运行（sudo bash install.sh）" "Error: run as root (sudo bash install.sh)"; exit 1; }
command -v systemctl >/dev/null 2>&1 || {
  msg "错误：需要 systemd（Debian 11+ / Ubuntu 20.04+ / RHEL 9 系）" "Error: systemd required (Debian 11+ / Ubuntu 20.04+ / RHEL 9 family)"
  exit 1
}

# ── 2) 获取二进制 / Fetch the binary ────────────────────────────────────────
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
if [ "${1:-}" != "" ]; then
  msg ">> 使用本地二进制：$1" ">> Using local binary: $1"
  msg "提示：本地二进制模式不做 sha256 / Sigstore 校验（文件由你提供，请自行确认来源）。" \
      "Note: local binary mode performs no sha256 / Sigstore verification (you supplied the file; trust it yourself)."
  cp "$1" "$TMP/dougong"
else
  # 签名校验策略：默认 fail-closed；仅 DOUGONG_SKIP_SIGSTORE 严格等于 1 时跳过（sha256 始终校验）。
  # Signature policy: fail-closed by default; skipped only when DOUGONG_SKIP_SIGSTORE is exactly "1".
  if [ "${DOUGONG_SKIP_SIGSTORE:-}" = "1" ]; then
    msg "警告：已按 DOUGONG_SKIP_SIGSTORE=1 跳过 Sigstore 签名校验（仍会校验 sha256）。" \
        "Warning: DOUGONG_SKIP_SIGSTORE=1 set — skipping Sigstore signature verification (sha256 is still checked)."
  elif ! command -v cosign >/dev/null 2>&1; then
    msg "错误：未找到 cosign，无法校验发布包的 Sigstore 签名。请安装 cosign（https://github.com/sigstore/cosign）后重试；如环境确无法安装，可显式设置 DOUGONG_SKIP_SIGSTORE=1 跳过签名校验（sha256 仍会校验）。" \
        "Error: cosign not found — cannot verify the release Sigstore signature. Install cosign (https://github.com/sigstore/cosign) and retry; if that is not possible here, set DOUGONG_SKIP_SIGSTORE=1 explicitly to skip signature verification (sha256 is still checked)."
    msg "     curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo DOUGONG_SKIP_SIGSTORE=1 bash" \
        "     curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo DOUGONG_SKIP_SIGSTORE=1 bash"
    msg "     DOUGONG_SKIP_SIGSTORE=1 sudo -E bash install.sh" \
        "     DOUGONG_SKIP_SIGSTORE=1 sudo -E bash install.sh"
    exit 1
  fi
  # 网络失败指引（直连 RST / 镜像不支持 API 等场景的统一出口）。
  # Unified guidance for network failures (direct RST, mirror without API).
  net_fail_hint() {
    msg "" ""
    msg "无法访问 GitHub（国内服务器常见 RST）。三种解法：" \
        "Cannot reach GitHub (mainland servers often get RST). Three ways out:"
    msg "  1) 加镜像前缀重试 / Retry with a mirror prefix:" \
        "     1) Retry with a mirror prefix:"
    msg "     DOUGONG_MIRROR=https://ghproxy.com bash install.sh" \
        "     DOUGONG_MIRROR=https://ghproxy.com bash install.sh"
    msg "  2) 指定版本跳过 API 查询（镜像不代理 api.github.com 时）/" \
        "     2) Pin a version to skip the API query (mirrors often don't proxy it):"
    msg "     DOUGONG_VERSION=v0.1.2 DOUGONG_MIRROR=https://ghproxy.com bash install.sh" \
        "     DOUGONG_VERSION=v0.1.2 DOUGONG_MIRROR=https://ghproxy.com bash install.sh"
    msg "  3) 本地模式（本地下载后上传，零外网依赖）/" \
        "     3) Local mode (download elsewhere, upload — zero WAN dependency):"
    msg "     bash install.sh ./dougong-linux-amd64" \
        "     bash install.sh ./dougong-linux-amd64"
  }
  if [ -n "${DOUGONG_VERSION:-}" ]; then
    VER="$DOUGONG_VERSION"
    msg ">> 使用指定版本：$VER" ">> Pinned version: $VER"
  else
    msg ">> 查询最新版本（GitHub Releases API）…" ">> Querying the latest release (GitHub Releases API)..."
    VER="$(curl -fsSL $CURL_OPTS "$API_BASE/repos/$REPO/releases/latest" \
          | grep -oE '"tag_name": *"[^"]+"' | head -1 | cut -d'"' -f4)" || { net_fail_hint; exit 1; }
    [ -n "$VER" ] || { net_fail_hint; exit 1; }
    msg ">> 最新版本：$VER" ">> Latest version: $VER"
  fi
  # 版本格式校验：拒绝空格、斜杠、空串及非 v 开头，防止异常值进入 URL 与签名身份。
  # Validate the tag shape before it enters any URL or the signature identity.
  if ! printf '%s' "$VER" | grep -Eq '^v[0-9][0-9A-Za-z._+-]*$'; then
    msg "错误：版本号格式无效：$VER（应为形如 v0.8.0 的 Release tag）。" \
        "Error: invalid version \"$VER\" (expected a release tag such as v0.8.0)."
    exit 1
  fi
  msg ">> 下载 $PACKAGE 与 sha256sums.txt …" ">> Downloading $PACKAGE and sha256sums.txt..."
  curl -fsSL $CURL_OPTS -o "$TMP/$PACKAGE" "$GH_BASE/$REPO/releases/download/$VER/$PACKAGE" || { net_fail_hint; exit 1; }
  curl -fsSL $CURL_OPTS -o "$TMP/sha256sums.txt" "$GH_BASE/$REPO/releases/download/$VER/sha256sums.txt" || { net_fail_hint; exit 1; }
  msg ">> sha256 校验：" ">> sha256 verification:"
  # 包名与 sha256sums.txt 完全一致才能命中；--ignore-missing 跳过未下载的
  # arm64 条目（校验数必须 ≥1，否则说明文件名对不上——立即失败）。
  # The tarball is saved under its release name so the amd64 entry actually
  # verifies; --ignore-missing skips the (not downloaded) arm64 entry — at
  # least one file MUST verify or the install aborts.
  (cd "$TMP" && sha256sum -c sha256sums.txt --ignore-missing) || {
    msg "错误：sha256 校验失败，已中止安装（二进制未替换）。请确认下载源/镜像完整。" \
        "Error: sha256 verification failed — install aborted (binary not replaced). Check the download source/mirror."
    exit 1
  }
  # Sigstore 签名校验（仅未显式跳过时；在解包与替换二进制之前，失败不落地）。
  # Sigstore verification (unless explicitly skipped) — runs before unpack/install.
  if [ "${DOUGONG_SKIP_SIGSTORE:-}" != "1" ]; then
    msg ">> 下载签名包：$BUNDLE …" ">> Downloading signature bundle: $BUNDLE..."
    if ! curl -fsSL $CURL_OPTS -o "$TMP/$BUNDLE" "$GH_BASE/$REPO/releases/download/$VER/$BUNDLE"; then
      msg "错误：下载签名包失败（$BUNDLE）。该版本可能早于签名引入（v0.7.0 起提供签名包），或镜像未同步签名包。请检查版本与镜像；若确需安装无签名旧版，请显式设置 DOUGONG_SKIP_SIGSTORE=1 重试（sha256 仍会校验）。" \
          "Error: failed to download signature bundle ($BUNDLE). This release may predate signing (bundles are provided from v0.7.0), or the mirror lacks the bundle. Check the version and mirror; to install an unsigned older release intentionally, set DOUGONG_SKIP_SIGSTORE=1 explicitly (sha256 is still checked)."
      exit 1
    fi
    SIGSTORE_IDENTITY="https://github.com/$REPO/.github/workflows/release.yml@refs/tags/$VER"
    msg ">> Sigstore 签名校验：" ">> Sigstore signature verification:"
    if ! cosign verify-blob "$TMP/$PACKAGE" \
        --bundle "$TMP/$BUNDLE" \
        --certificate-identity "$SIGSTORE_IDENTITY" \
        --certificate-oidc-issuer "$SIGSTORE_ISSUER"; then
      msg "错误：Sigstore 签名校验失败，已中止安装（二进制未替换）。请确认版本号与下载源正确，并检查能否访问 Sigstore 信任根（首次校验需联网）；cosign 版本过旧时请升级后重试。" \
          "Error: Sigstore signature verification failed — install aborted (binary not replaced). Check the version and download source, and verify network access to the Sigstore trust root (needed on first verification); upgrade cosign if it is too old."
      exit 1
    fi
    msg ">> Sigstore 签名校验通过。" ">> Sigstore signature verified."
  fi
  tar -xzf "$TMP/$PACKAGE" -C "$TMP"
  [ -f "$TMP/dougong-linux-amd64" ] || { msg "错误：包内无 dougong-linux-amd64" "Error: dougong-linux-amd64 missing from the archive"; exit 1; }
  mv "$TMP/dougong-linux-amd64" "$TMP/dougong"
fi

# ── 3) 安装二进制（先写 .new 再原子替换，失败不留半成品）──────────────────────
# Atomic binary replace via a .new staging file — no half-written state.
install -m 0755 "$TMP/dougong" "$BIN.new"
mv -f "$BIN.new" "$BIN"
msg ">> 二进制已安装：$BIN" ">> Binary installed: $BIN"

# ── 4) 数据目录（dougong.json 配置 / SQLite / 密钥；升级永不触碰）────────────
# Data dir (config / SQLite / keys) — never touched on upgrades.
mkdir -p "$DATA_DIR"
chmod 0700 "$DATA_DIR"

# ── 5) systemd unit（仅首次写入；已存在则保留，尊重用户改动）──────────────────
# Written once on first install; an existing unit is preserved as-is.
# 注：刻意不加 ProtectSystem/NoNewPrivileges 等沙箱指令——面板的职责就是管理
# 全机（nginx 配置写入、任意路径文件操作、su 语义 PTY），沙箱化会破坏功能本身。
# Note: no sandbox directives by design — the panel's job is managing the
# whole machine (nginx config writes, file access everywhere, su-style PTY).
if [ ! -f "$UNIT" ]; then
cat > "$UNIT" <<'EOF'
[Unit]
Description=Dougong server panel (斗拱)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=/var/lib/dougong
ExecStart=/usr/local/bin/dougong start
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF
  msg ">> 已写入 systemd unit：$UNIT" ">> systemd unit written: $UNIT"
fi

# ── 6) 启动 / 重启 ──────────────────────────────────────────────────────────
systemctl daemon-reload
systemctl enable dougong >/dev/null
systemctl restart dougong
sleep 1
# 访问地址话术经 CLI 读取面板配置（绑定域名仅列域名；已初始化不再说"完成初始化向导"）。
# CLI 失败（旧版二进制等）回退到解析启动日志的旧行为。
if VISIT="$(dougong visit-urls -config /var/lib/dougong/dougong.json 2>/dev/null)"; then
  msg ">> 完成。" ">> Done."
  echo "$VISIT" | sed 's/^/     /'
else
  msg ">> 完成。浏览器访问以下地址完成初始化向导（默认随机高位端口）：" ">> Done. Open one of the addresses below to run the first-time wizard (random high port by default):"
  LISTEN="$(journalctl -u dougong -n 20 --no-pager 2>/dev/null | grep -oE 'addr=[0-9.]+:[0-9]+.*tls=(true|false)' | tail -1)"
  ADDR="$(echo "$LISTEN" | grep -oE 'addr=[0-9.]+:[0-9]+' | cut -d= -f2)"
  SCHEME="http"
  echo "$LISTEN" | grep -q 'tls=true' && SCHEME="https"
  if [ -n "$ADDR" ]; then
    HOST_PART="${ADDR%%:*}"; PORT="${ADDR##*:}"
    if [ "$HOST_PART" = "0.0.0.0" ]; then
      for ip in $(hostname -I 2>/dev/null); do echo "     ${SCHEME}://${ip}:${PORT}/"; done
    else
      echo "     ${SCHEME}://${ADDR}/"
    fi
  else
    journalctl -u dougong -n 10 --no-pager
  fi
fi
msg ">> 升级=重复执行本脚本；服务管理=systemctl status/restart dougong。" ">> Re-run this script to upgrade; manage with systemctl status/restart dougong."
