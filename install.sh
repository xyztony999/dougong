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
#   DOUGONG_SKIP_SIGSTORE=1 bash install.sh  # 显式跳过 Sigstore 签名校验（仍校验 sha256；自动安装 cosign 失败时的逃生口）
#   缺少 cosign 时脚本会自动检测架构，从 cosign 官方 Release 下载校验并安装到 /usr/local/bin/cosign（自愈；受 DOUGONG_MIRROR 镜像前缀控制）
#
# 重复执行 = 升级：替换二进制并重启服务；配置与数据目录（/var/lib/dougong）不动。
# Re-running = upgrade: binary replaced & service restarted; config and the
# data dir (/var/lib/dougong) are left untouched.
# 卸载 / Uninstall:
#   systemctl disable --now dougong && rm -f /usr/local/bin/dougong \
#     /etc/systemd/system/dougong.service
# ============================================================================
#
# 仅展示层开关（不影响功能/退出码）/ Presentation-only knobs (no functional effect):
#   DOUGONG_COLOR=auto|always|never  颜色（默认 auto；always 仅调试预览，NO_COLOR 非空/TERM=dumb 仍禁用）
#   DOUGONG_ASCII=1                  强制 ASCII 符号与分隔线 / force ASCII symbols & rule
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
# --speed-limit/--speed-time：传输停滞（低于 1KB/s 持续 60s）时中止并重试，避免大文件下载挂死。
# Short timeout + bounded retries: fail fast with guidance instead of hanging.
# --speed-limit/--speed-time: abort and retry a stalled transfer (< 1KB/s for 60s).
CURL_OPTS="--connect-timeout 8 --retry 2 --retry-delay 2 --speed-limit 1024 --speed-time 60"

# ── Sigstore 发布签名 / Release signature ───────────────────────────────────
# 身份与颁发方以 .github/workflows/release.yml 顶部 env 为准（与面板在线更新
# internal/service/panel/updatetypes.go 的 sigstoreGitHubIssuer / sigstoreIdentityFmt
# 逐字一致）；改了这里要同步改两处与 SECURITY.md。
SIGSTORE_ISSUER="https://token.actions.githubusercontent.com"
PACKAGE="dougong-linux-amd64.tar.gz"
BUNDLE="$PACKAGE.sigstore.json"

# ── 终端输出样式（仅展示层；不改变功能、参数、退出码与校验逻辑）──────────────
# 颜色（auto）：locale 为 UTF-8、stdout 为 TTY、未设非空 NO_COLOR、TERM 非 dumb/空 时启用。
# DOUGONG_COLOR=auto|always|never（always 仅调试/预览，非 TTY 也输出；NO_COLOR 非空、
# TERM=dumb 与非 UTF-8 始终禁用颜色）；DOUGONG_ASCII=1 强制 ASCII 符号与分隔线。
STYLE_COLOR=0
STYLE_UNICODE=0
STYLE_256=0
_loc="${LC_ALL:-${LC_CTYPE:-${LANG:-}}}"
_loc_utf8=0
case "$_loc" in
  *[Uu][Tt][Ff]-8* | *[Uu][Tt][Ff]8*) _loc_utf8=1 ;;
esac
_term_dumb=0
if [ "${TERM:-}" = "dumb" ]; then
  _term_dumb=1
fi
if [ "$_loc_utf8" = 1 ] && [ "$_term_dumb" = 0 ] && [ -z "${NO_COLOR:-}" ]; then
  case "${DOUGONG_COLOR:-auto}" in
    never) ;;
    always) STYLE_COLOR=1 ;;
    *)
      if [ -t 1 ] && [ -n "${TERM:-}" ]; then
        STYLE_COLOR=1
      fi
      ;;
  esac
fi
if [ "$STYLE_COLOR" = 1 ]; then
  case "${TERM:-}" in *256color*) STYLE_256=1 ;; esac
  case "${COLORTERM:-}" in truecolor | 24bit) STYLE_256=1 ;; esac
fi
if [ "$_loc_utf8" = 1 ] && [ -n "${TERM:-}" ] && [ "$_term_dumb" = 0 ] && [ "${DOUGONG_ASCII:-0}" != 1 ]; then
  if [ -t 1 ] || [ "${DOUGONG_COLOR:-auto}" = always ]; then
    STYLE_UNICODE=1
  fi
fi

# 令牌：16 色默认；256 色在支持时自动启用。朱砂红（品牌/印记）、墨青石（结构/步骤）、
# 石绿（通过）、琥珀（警告）、墨灰（分隔/次要）。背景色只用于标志与阶段序号胶囊。
C_RESET=''; C_BOLD=''; C_BRAND=''; C_OK=''; C_WARN=''; C_ERR=''; C_MUTED=''
C_RED=''; C_SLATE=''; C_DIM=''; C_WHITE=''; C_PILL=''; C_RED_BG=''; C_SLATE_BG=''
if [ "$STYLE_COLOR" = 1 ]; then
  C_RESET=$'\033[0m'
  C_BOLD=$'\033[1m'
  if [ "$STYLE_256" = 1 ]; then
    C_BRAND=$'\033[1;38;5;166m'
    C_RED=$'\033[38;5;166m'
    C_SLATE=$'\033[38;5;109m'
    C_OK=$'\033[38;5;72m'
    C_WARN=$'\033[38;5;179m'
    C_ERR=$'\033[1;38;5;160m'
    C_MUTED=$'\033[38;5;245m'
    C_DIM=$'\033[38;5;240m'
    C_WHITE=$'\033[1m'
    C_PILL=$'\033[1;38;5;231;48;5;166m'
    C_RED_BG=$'\033[48;5;166m'
    C_SLATE_BG=$'\033[48;5;109m'
  else
    C_BRAND=$'\033[1;31m'
    C_RED=$'\033[31m'
    C_SLATE=$'\033[36m'
    C_OK=$'\033[32m'
    C_WARN=$'\033[33m'
    C_ERR=$'\033[1;31m'
    C_MUTED=$'\033[90m'
    C_DIM=$'\033[90m'
    C_WHITE=$'\033[1m'
    C_PILL=$'\033[1;37;41m'
    C_RED_BG=$'\033[41m'
    C_SLATE_BG=$'\033[46m'
  fi
fi
if [ "$STYLE_UNICODE" = 1 ]; then
  S_BRAND='✦'; S_STEP='▸'; S_OK='✓'; S_WARN='⚠'; S_ERR='✘'; S_NOTE='·'; S_RULE_RED='━━━━━━━━'; S_RULE='─'
  S_CARD_TL='╭'; S_CARD_TR='╮'; S_CARD_BL='╰'; S_CARD_BR='╯'; S_CARD_H='─'; S_CARD_V='│'
else
  S_BRAND='*'; S_STEP='>'; S_OK='[ok]'; S_WARN='[!]'; S_ERR='[x]'; S_NOTE='-'; S_RULE_RED='========'; S_RULE='-'
  S_CARD_TL='+'; S_CARD_TR='+'; S_CARD_BL='+'; S_CARD_BR='+'; S_CARD_H='-'; S_CARD_V='|'
fi

# pick <中文> <English> —— 复用 msg 的语言选择与缺参回退规则，只取文本（去掉换行）
pick() { printf '%s' "$(msg "${1:-}" "${2:-}")"; }
CARD_INNER=59

# ui_width <文本> —— 终端显示宽度（ASCII 1 列，非 ASCII 2 列），用于卡片边框与分隔线对齐。
ui_width() {
  local LC_ALL=C s="${1:-}" w=0 i=0 n b
  n=${#s}
  for ((i = 0; i < n; i++)); do
    b="${s:i:1}"
    case "$b" in
      [$'\x01'-$'\x7f']) w=$((w + 1)) ;;
      [$'\xc0'-$'\xff']) w=$((w + 2)) ;;
    esac
  done
  printf '%s' "$w"
}

ui_repeat() { # <字符> <次数>
  local ch="${1:-}" n="${2:-0}" out
  printf -v out '%*s' "$n" ''
  printf '%s' "${out// /$ch}"
}

# 「墨印斗拱」版式：左侧像素斗拱图版（源自 docs/assets/logo.svg）+ 右侧品牌字样；
# 阶段用朱砂胶囊序号与细分隔线；结束时以带边框的完成卡片呈现访问地址。
say_logo_header() {
  local rows=(
    " RRRRRRRRRRRRRRRRRR " " RRRRRRRRRRRRRRRRRR "
    "  SSS   SSS   SSS   " "  SSS   SSS   SSS   "
    "  RRRRRRRRRRRRRRRR  " "  RRRRRRRRRRRRRRRR  "
    "     SSS    SSS     " "     SSS    SSS     "
    "    RRRRRRRRRRRR    " "    RRRRRRRRRRRR    "
    "       SSSSSS       " "       SSSSSS       "
    "        SSSS        " "        SRRS        "
  )
  local line x a b fg bg out right
  for ((line = 0; line < 7; line++)); do
    out=""
    for ((x = 0; x < 20; x++)); do
      a="${rows[line * 2]:x:1}"
      b="${rows[line * 2 + 1]:x:1}"
      fg=""; bg=""
      case "$a" in
        R) fg="$C_RED"; bg="$C_RED_BG" ;;
        S) fg="$C_SLATE"; bg="$C_SLATE_BG" ;;
      esac
      if [ "$a" = " " ] && [ "$b" = " " ]; then
        out+=" "
      elif [ "$a" = "$b" ]; then
        out+="${fg}█${C_RESET}"
      elif [ "$a" = " " ]; then
        case "$b" in
          R) fg="$C_RED" ;;
          S) fg="$C_SLATE" ;;
        esac
        out+="${fg}▄${C_RESET}"
      elif [ "$b" = " " ]; then
        out+="${fg}▀${C_RESET}"
      else
        case "$b" in
          R) bg="$C_RED_BG" ;;
          S) bg="$C_SLATE_BG" ;;
        esac
        out+="${fg}${bg}▀${C_RESET}"
      fi
    done
    right=""
    case "$line" in
      2) right="  ${C_BRAND}斗拱${C_RESET}  ${C_WHITE}D O U G O N G${C_RESET}" ;;
      3) right="  ${C_MUTED}服务器面板安装与升级${C_RESET}" ;;
      4) right="  ${C_MUTED}Server panel install & upgrade${C_RESET}" ;;
    esac
    if [ -n "$right" ]; then
      printf '  %s  %s\n' "$out" "$right"
    else
      printf '  %s\n' "$out"
    fi
  done
}

say_text_header() {
  printf '  %s%s%s  %s斗拱 Dougong%s\n' \
    "$C_BRAND" "$S_BRAND" "$C_RESET" "$C_BRAND" "$C_RESET"
  printf '  %s服务器面板安装与升级  /  Server panel install & upgrade%s\n' "$C_MUTED" "$C_RESET"
}

say_banner() {
  if [ "$STYLE_COLOR" = 1 ] && [ "$STYLE_UNICODE" = 1 ]; then
    say_logo_header
  else
    say_text_header
  fi
  printf '  %s%s%s%s%s%s\n' \
    "$C_RED" "$S_RULE_RED" "$C_RESET" "$C_DIM" "$(ui_repeat "$S_RULE" 53)" "$C_RESET"
}

say_stage() { # <序号 如 1/3> <中文标题> <English title>
  local idx="${1:-}" title tw fill
  title="$(pick "${2:-}" "${3:-}")"
  tw=$(ui_width "$title")
  fill=$((63 - 2 - 5 - 2 - tw - 2))
  [ "$fill" -lt 0 ] && fill=0
  printf '\n'
  if [ "$STYLE_COLOR" = 1 ] && [ "$STYLE_UNICODE" = 1 ]; then
    printf '  %s %s %s  %s%s%s  %s%s%s\n' \
      "$C_PILL" "$idx" "$C_RESET" \
      "$C_WHITE" "$title" "$C_RESET" \
      "$C_DIM" "$(ui_repeat "$S_RULE" "$fill")" "$C_RESET"
  else
    printf '  %s[%s]%s  %s%s%s  %s%s%s\n' \
      "$C_BRAND" "$idx" "$C_RESET" \
      "$C_WHITE" "$title" "$C_RESET" \
      "$C_DIM" "$(ui_repeat "$S_RULE" "$fill")" "$C_RESET"
  fi
  printf '\n'
}

say_step() { # <中文> <English>：进行中动作（▸ / >）
  printf '    %s%s%s  %s\n' "$C_SLATE" "$S_STEP" "$C_RESET" "$(pick "${1:-}" "${2:-}")"
}

say_step_val() { # <中文前缀> <English prefix> <重点值>
  local label
  label="$(pick "${1:-}" "${2:-}")"
  label="${label% }"
  printf '    %s%s%s  %s %s%s%s\n' "$C_SLATE" "$S_STEP" "$C_RESET" \
    "$label" "$C_WHITE" "${3:-}" "$C_RESET"
}

say_ok() { # <中文> <English>：成功结果（石绿勾 + 正文）
  printf '    %s%s%s  %s\n' "$C_OK" "$S_OK" "$C_RESET" "$(pick "${1:-}" "${2:-}")"
}

say_ok_val() { # <中文标签> <English label> <重点值>：石绿勾、标签默认、值粗体高亮
  local label
  label="$(pick "${1:-}" "${2:-}")"
  label="${label% }"
  printf '    %s%s%s  %s %s%s%s\n' "$C_OK" "$S_OK" "$C_RESET" \
    "$label" "$C_WHITE" "${3:-}" "$C_RESET"
}

say_warn() { # <中文> <English>：琥珀符号，正文默认前景色
  printf '    %s%s%s  %s\n' "$C_WARN" "$S_WARN" "$C_RESET" "$(pick "${1:-}" "${2:-}")"
}

say_err() { # <中文> <English>：红符号，正文默认前景色
  printf '    %s%s%s  %s\n' "$C_ERR" "$S_ERR" "$C_RESET" "$(pick "${1:-}" "${2:-}")"
}

say_note() { # <中文> <English>：弱化提示（· / -）
  printf '    %s%s%s  %s%s%s\n' "$C_MUTED" "$S_NOTE" "$C_RESET" "$C_MUTED" "$(pick "${1:-}" "${2:-}")" "$C_RESET"
}

# 完成卡片：按显示宽度对齐右边框；正文 / 地址 / 备注三级层次。
ui_card_inner() { # <visit-urls 原始文本> -> 输出卡片内宽
  local text="${1:-}" line body w need inner=59 seen_url=0
  while IFS= read -r line; do
    body="${line#"${line%%[![:space:]]*}"}"
    [ -z "$body" ] && continue
    w=$(ui_width "$body")
    case "$body" in
      http://* | https://*)
        w=$((w + 4))
        seen_url=1
        ;;
      *)
        if [ "$seen_url" = 1 ]; then w=$((w + 4)); else w=$((w + 2)); fi
        ;;
    esac
    need=$((w + 2))
    [ "$need" -gt "$inner" ] && inner="$need"
  done <<< "$text"
  printf '%s' "$inner"
}

say_card_row() { # <缩进列数> <无样式等宽文本> <带色内容>
  local lead="${1:-0}" plain="${2:-}" styled="${3:-}" pw pad
  pw=$(ui_width "$plain")
  pad=$((CARD_INNER - lead - pw))
  [ "$pad" -lt 0 ] && pad=0
  printf '  %s%s%s%*s%s%*s%s%s%s\n' \
    "$C_DIM" "$S_CARD_V" "$C_RESET" "$lead" "" "$styled" "$pad" "" "$C_DIM" "$S_CARD_V" "$C_RESET"
}

say_finish_card() { # <访问说明原始多行文本 / 回退地址块>
  local text="${1:-}" line body seen_url=0 title th fill
  CARD_INNER=$(ui_card_inner "$text")
  title="$(pick "完成" "Done")"
  th=$(ui_width "$title")
  fill=$((CARD_INNER - 3 - th))
  [ "$fill" -lt 0 ] && fill=0
  printf '  %s%s%s%s %s%s%s %s%s%s%s\n' \
    "$C_DIM" "$S_CARD_TL" "$S_CARD_H" "$C_RESET" \
    "$C_OK" "$title" "$C_RESET" \
    "$C_DIM" "$(ui_repeat "$S_CARD_H" "$fill")" "$S_CARD_TR" "$C_RESET"
  while IFS= read -r line; do
    body="${line#"${line%%[![:space:]]*}"}"
    if [ -z "$body" ]; then
      printf '  %s%s%s%*s%s%s%s\n' "$C_DIM" "$S_CARD_V" "$C_RESET" "$CARD_INNER" "" "$C_DIM" "$S_CARD_V" "$C_RESET"
      continue
    fi
    case "$body" in
      http://* | https://*)
        say_card_row 2 "  $body" "$C_RED$S_STEP$C_RESET $C_WHITE$body$C_RESET"
        seen_url=1
        ;;
      *)
        if [ "$seen_url" = 1 ]; then
          say_card_row 4 "$body" "$C_MUTED$body$C_RESET"
        else
          say_card_row 2 "$body" "$body"
        fi
        ;;
    esac
  done <<< "$text"
  printf '  %s%s%s%s%s\n' \
    "$C_DIM" "$S_CARD_BL" "$(ui_repeat "$S_CARD_H" "$CARD_INNER")" "$S_CARD_BR" "$C_RESET"
}

say_footer() { # <中文> <English>：收尾脚注
  printf '\n  %s%s%s\n' "$C_MUTED" "$(pick "${1:-}" "${2:-}")" "$C_RESET"
}

say_banner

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
    printf '\n  %s%s%s  %s选择语言 / Select language%s  1) 中文  2) English  %s[1]%s: ' \
      "$C_BRAND" "$S_STEP" "$C_RESET" "$C_WHITE" "$C_RESET" "$C_MUTED" "$C_RESET"
    sel=""
    IFS= read -r sel 2>/dev/null < /dev/tty || sel=1
    # stdout 非 TTY 时终端回显不在输出流里，补一个换行避免后续输出黏在提示行尾。
    # When stdout is not a TTY the terminal echo is not in the output stream;
    # add a newline so the next line starts cleanly.
    if [ ! -t 1 ]; then printf '\n'; fi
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
[ "$(id -u)" -eq 0 ] || { say_err "错误：请以 root 运行（sudo bash install.sh）" "Error: run as root (sudo bash install.sh)"; exit 1; }
command -v systemctl >/dev/null 2>&1 || {
  say_err "错误：需要 systemd（Debian 11+ / Ubuntu 20.04+ / RHEL 9 系）" "Error: systemd required (Debian 11+ / Ubuntu 20.04+ / RHEL 9 family)"
  exit 1
}

# ensure_cosign —— 验签工具自愈 / cosign bootstrap
# 发布签名校验需要 cosign。本机已有就直接用；没有就自动检测架构，从 cosign
# 官方 GitHub Release 下载对应二进制（同受 DOUGONG_MIRROR 镜像前缀控制；能拿到
# 官方 cosign_checksums.txt 时先核验 sha256），安装到 /usr/local/bin/cosign 并
# 立即用于本次验签。自动安装失败才中止，给出手动安装与 DOUGONG_SKIP_SIGSTORE=1 指引。
# 成功时设置全局 COSIGN_BIN 并返回 0；失败返回 1（原因/指引已打印）。
# Needs cosign for signature verification; when absent, fetch the official release
# binary (arch-detected, checksum-checked when the manifest is available) and
# install it to /usr/local/bin/cosign. Sets COSIGN_BIN on success.
ensure_cosign() {
  if command -v cosign >/dev/null 2>&1; then
    COSIGN_BIN="$(command -v cosign)"
    return 0
  fi
  local arch_raw arch dir
  arch_raw="$(uname -m)"
  case "$arch_raw" in
    x86_64 | amd64) arch="amd64" ;;
    aarch64 | arm64) arch="arm64" ;;
    *)
      say_err "错误：未找到 cosign，且自动安装不支持当前架构（$arch_raw）。请手动安装 cosign（https://github.com/sigstore/cosign）后重试；如暂时无法安装，可显式设置 DOUGONG_SKIP_SIGSTORE=1 跳过签名校验（sha256 仍会校验）。" \
          "Error: cosign not found and auto-install does not support this architecture ($arch_raw). Install cosign manually (https://github.com/sigstore/cosign) and retry; if that is not possible right now, set DOUGONG_SKIP_SIGSTORE=1 explicitly to skip signature verification (sha256 is still checked)."
      return 1
      ;;
  esac
  dir="$TMP/cosign"
  mkdir -p "$dir"
  say_step "未找到 cosign，自动从 cosign 官方 Release 下载安装（cosign-linux-$arch）…" \
      "cosign not found — downloading the official release binary (cosign-linux-$arch)..."
  if ! curl -fsSL $CURL_OPTS -o "$dir/cosign-linux-$arch" "$GH_BASE/sigstore/cosign/releases/latest/download/cosign-linux-$arch"; then
    say_err "错误：cosign 自动下载失败（无法访问 GitHub，或镜像未同步 cosign）。请手动安装 cosign（https://github.com/sigstore/cosign）后重试；如暂时无法安装，可显式设置 DOUGONG_SKIP_SIGSTORE=1 跳过签名校验（sha256 仍会校验）。" \
        "Error: downloading cosign failed (GitHub unreachable, or the mirror lacks cosign). Install cosign manually (https://github.com/sigstore/cosign) and retry; if that is not possible right now, set DOUGONG_SKIP_SIGSTORE=1 explicitly to skip signature verification (sha256 is still checked)."
    msg "     curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo DOUGONG_SKIP_SIGSTORE=1 bash" \
        "     curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo DOUGONG_SKIP_SIGSTORE=1 bash"
    msg "     DOUGONG_SKIP_SIGSTORE=1 sudo -E bash install.sh" \
        "     DOUGONG_SKIP_SIGSTORE=1 sudo -E bash install.sh"
    return 1
  fi
  # 官方校验清单：拿得到就核验 sha256（不符即失败）；拿不到则继续（下面还会实跑 version）。
  # Official checksum manifest: verify when available; otherwise continue (binary is still smoke-run below).
  if curl -fsSL $CURL_OPTS -o "$dir/cosign_checksums.txt" "$GH_BASE/sigstore/cosign/releases/latest/download/cosign_checksums.txt"; then
    if ! (cd "$dir" && grep -E "[[:space:]]cosign-linux-$arch\$" cosign_checksums.txt | sha256sum -c - >/dev/null 2>&1); then
      say_err "错误：自动下载的 cosign 与官方校验清单 cosign_checksums.txt 不符，已中止安装。" \
          "Error: the downloaded cosign does not match the official cosign_checksums.txt — aborted."
      return 1
    fi
  else
    say_note "提示：未能获取 cosign_checksums.txt，跳过对 cosign 二进制的 sha256 核验。" \
        "Note: cosign_checksums.txt unavailable — skipping the sha256 check of the cosign binary."
  fi
  chmod 0755 "$dir/cosign-linux-$arch"
  if ! "$dir/cosign-linux-$arch" version >/dev/null 2>&1; then
    say_err "错误：自动下载的 cosign 无法运行（架构不匹配或文件损坏）。请手动安装 cosign 后重试，或显式设置 DOUGONG_SKIP_SIGSTORE=1 跳过签名校验（sha256 仍会校验）。" \
        "Error: the downloaded cosign binary does not run (wrong architecture or corrupted). Install cosign manually and retry, or set DOUGONG_SKIP_SIGSTORE=1 explicitly to skip signature verification (sha256 is still checked)."
    return 1
  fi
  if install -m 0755 "$dir/cosign-linux-$arch" /usr/local/bin/cosign 2>/dev/null; then
    COSIGN_BIN="/usr/local/bin/cosign"
    say_ok "已自动安装 cosign 到 /usr/local/bin/cosign（后续升级直接复用）。" \
        "cosign installed to /usr/local/bin/cosign (reused by later upgrades)."
  else
    COSIGN_BIN="$dir/cosign-linux-$arch"
    say_note "提示：无法写入 /usr/local/bin，本次用临时 cosign 完成验签（下次运行会再次自动下载）。" \
        "Note: /usr/local/bin is not writable — using the temporary cosign for this run (it will be downloaded again next time)."
  fi
  return 0
}

# ── 2) 获取二进制 / Fetch the binary ────────────────────────────────────────
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
say_stage "1/3" "获取安装包" "Fetch package"
if [ "${1:-}" != "" ]; then
  say_step_val "使用本地二进制：" "Using local binary: " "$1"
  say_note "提示：本地二进制模式不做 sha256 / Sigstore 校验（文件由你提供，请自行确认来源）。" \
      "Note: local binary mode performs no sha256 / Sigstore verification (you supplied the file; trust it yourself)."
  cp "$1" "$TMP/dougong"
else
  # 签名校验策略：默认校验；仅 DOUGONG_SKIP_SIGSTORE 严格等于 1 时跳过（sha256 始终校验）。
  # 缺少 cosign 时由 ensure_cosign 自动下载安装（自愈）；自动安装失败才中止（fail-closed）。
  # Signature policy: verify by default; skipped only when DOUGONG_SKIP_SIGSTORE is exactly "1".
  # When cosign is missing, ensure_cosign downloads and installs the official binary.
  if [ "${DOUGONG_SKIP_SIGSTORE:-}" = "1" ]; then
    say_warn "警告：已按 DOUGONG_SKIP_SIGSTORE=1 跳过 Sigstore 签名校验（仍会校验 sha256）。" \
        "Warning: DOUGONG_SKIP_SIGSTORE=1 set — skipping Sigstore signature verification (sha256 is still checked)."
  fi
  # 网络失败指引（直连 RST / 镜像不支持 API 等场景的统一出口）。
  # Unified guidance for network failures (direct RST, mirror without API).
  net_fail_hint() {
    msg "" ""
    say_err "无法访问 GitHub（国内服务器常见 RST）。三种解法：" \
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
    say_step_val "使用指定版本：" "Pinned version: " "$VER"
  else
    say_step "查询最新版本（GitHub Releases API）…" "Querying the latest release (GitHub Releases API)..."
    VER="$(curl -fsSL $CURL_OPTS "$API_BASE/repos/$REPO/releases/latest" \
          | grep -oE '"tag_name": *"[^"]+"' | head -1 | cut -d'"' -f4)" || { net_fail_hint; exit 1; }
    [ -n "$VER" ] || { net_fail_hint; exit 1; }
    say_step_val "最新版本：" "Latest version: " "$VER"
  fi
  # 版本格式校验：拒绝空格、斜杠、空串及非 v 开头，防止异常值进入 URL 与签名身份。
  # Validate the tag shape before it enters any URL or the signature identity.
  if ! printf '%s' "$VER" | grep -Eq '^v[0-9][0-9A-Za-z._+-]*$'; then
    say_err "错误：版本号格式无效：$VER（应为形如 v0.8.0 的 Release tag）。" \
        "Error: invalid version \"$VER\" (expected a release tag such as v0.8.0)."
    exit 1
  fi
  say_step "下载 $PACKAGE 与 sha256sums.txt …" "Downloading $PACKAGE and sha256sums.txt..."
  curl -fsSL $CURL_OPTS -o "$TMP/$PACKAGE" "$GH_BASE/$REPO/releases/download/$VER/$PACKAGE" || { net_fail_hint; exit 1; }
  curl -fsSL $CURL_OPTS -o "$TMP/sha256sums.txt" "$GH_BASE/$REPO/releases/download/$VER/sha256sums.txt" || { net_fail_hint; exit 1; }
  # 包名与 sha256sums.txt 完全一致才能命中；--ignore-missing 跳过未下载的
  # arm64 条目（校验数必须 ≥1，否则说明文件名对不上——立即失败）。
  # The tarball is saved under its release name so the amd64 entry actually
  # verifies; --ignore-missing skips the (not downloaded) arm64 entry — at
  # least one file MUST verify or the install aborts.
  # sha256sum 的逐行输出收进结果行（失败时原样缩进展示，便于定位）。
  if ! SHA_OUT="$(cd "$TMP" && sha256sum -c sha256sums.txt --ignore-missing 2>&1)"; then
    while IFS= read -r sha_line; do
      if [ -n "$sha_line" ]; then printf '       %s\n' "$sha_line"; fi
    done <<< "$SHA_OUT"
    say_err "错误：sha256 校验失败，已中止安装（二进制未替换）。请确认下载源/镜像完整。" \
        "Error: sha256 verification failed — install aborted (binary not replaced). Check the download source/mirror."
    exit 1
  fi
  say_ok_val "sha256 校验通过：" "sha256 verified: " "$PACKAGE"
  # Sigstore 签名校验（仅未显式跳过时；在解包与替换二进制之前，失败不落地）。
  # Sigstore verification (unless explicitly skipped) — runs before unpack/install.
  if [ "${DOUGONG_SKIP_SIGSTORE:-}" != "1" ]; then
    say_step_val "下载签名包：" "Downloading signature bundle: " "$BUNDLE"
    if ! curl -fsSL $CURL_OPTS -o "$TMP/$BUNDLE" "$GH_BASE/$REPO/releases/download/$VER/$BUNDLE"; then
      say_err "错误：下载签名包失败（$BUNDLE）。该版本可能早于签名引入（v0.7.0 起提供签名包），或镜像未同步签名包。请检查版本与镜像；若确需安装无签名旧版，请显式设置 DOUGONG_SKIP_SIGSTORE=1 重试（sha256 仍会校验）。" \
          "Error: failed to download signature bundle ($BUNDLE). This release may predate signing (bundles are provided from v0.7.0), or the mirror lacks the bundle. Check the version and mirror; to install an unsigned older release intentionally, set DOUGONG_SKIP_SIGSTORE=1 explicitly (sha256 is still checked)."
      exit 1
    fi
    SIGSTORE_IDENTITY="https://github.com/$REPO/.github/workflows/release.yml@refs/tags/$VER"
    COSIGN_BIN=""
    if ! ensure_cosign; then
      say_err "已中止安装（二进制未替换）。" "Install aborted (binary not replaced)."
      exit 1
    fi
    # cosign 成功时只输出干净的 ✔ 结果行；失败时保留原始输出缩进展示。
    if ! VERIFY_OUT="$("$COSIGN_BIN" verify-blob "$TMP/$PACKAGE" \
        --bundle "$TMP/$BUNDLE" \
        --certificate-identity "$SIGSTORE_IDENTITY" \
        --certificate-oidc-issuer "$SIGSTORE_ISSUER" 2>&1)"; then
      while IFS= read -r verify_line; do
        if [ -n "$verify_line" ]; then printf '       %s\n' "$verify_line"; fi
      done <<< "$VERIFY_OUT"
      say_err "错误：Sigstore 签名校验失败，已中止安装（二进制未替换）。请确认版本号与下载源正确，并检查能否访问 Sigstore 信任根（首次校验需联网）；cosign 版本过旧时请升级后重试。" \
          "Error: Sigstore signature verification failed — install aborted (binary not replaced). Check the version and download source, and verify network access to the Sigstore trust root (needed on first verification); upgrade cosign if it is too old."
      exit 1
    fi
    say_ok "Sigstore 签名校验通过。" "Sigstore signature verified."
  fi
  tar -xzf "$TMP/$PACKAGE" -C "$TMP"
  [ -f "$TMP/dougong-linux-amd64" ] || { say_err "错误：包内无 dougong-linux-amd64" "Error: dougong-linux-amd64 missing from the archive"; exit 1; }
  mv "$TMP/dougong-linux-amd64" "$TMP/dougong"
fi

# ── 3) 安装二进制（先写 .new 再原子替换，失败不留半成品）──────────────────────
# Atomic binary replace via a .new staging file — no half-written state.
say_stage "2/3" "安装二进制" "Install binary"
install -m 0755 "$TMP/dougong" "$BIN.new"
mv -f "$BIN.new" "$BIN"
say_ok_val "二进制已安装：" "Binary installed: " "$BIN"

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
  say_ok_val "已写入 systemd unit：" "systemd unit written: " "$UNIT"
fi

# ── 6) 启动 / 重启 ──────────────────────────────────────────────────────────
say_stage "3/3" "启动与访问" "Start & access"
systemctl daemon-reload
systemctl enable dougong >/dev/null
systemctl restart dougong
sleep 1
# 访问地址话术经 CLI 读取面板配置（绑定域名仅列域名；已初始化不再说"完成初始化向导"）。
# CLI 失败（旧版二进制等）回退到解析启动日志的旧行为。
if VISIT="$(dougong visit-urls -config /var/lib/dougong/dougong.json 2>/dev/null)"; then
  say_finish_card "$VISIT"
else
  VISIT="$(pick "浏览器访问以下地址完成初始化向导（默认随机高位端口）：" "Open one of the addresses below to run the first-time wizard (random high port by default):")"
  LISTEN="$(journalctl -u dougong -n 20 --no-pager 2>/dev/null | grep -oE 'addr=[0-9.]+:[0-9]+.*tls=(true|false)' | tail -1)"
  ADDR="$(echo "$LISTEN" | grep -oE 'addr=[0-9.]+:[0-9]+' | cut -d= -f2)"
  SCHEME="http"
  echo "$LISTEN" | grep -q 'tls=true' && SCHEME="https"
  if [ -n "$ADDR" ]; then
    HOST_PART="${ADDR%%:*}"; PORT="${ADDR##*:}"
    if [ "$HOST_PART" = "0.0.0.0" ]; then
      for ip in $(hostname -I 2>/dev/null); do VISIT="$VISIT"$'\n'"${SCHEME}://${ip}:${PORT}/"; done
    else
      VISIT="$VISIT"$'\n'"${SCHEME}://${ADDR}/"
    fi
    say_finish_card "$VISIT"
  else
    say_finish_card "$VISIT"
    journalctl -u dougong -n 10 --no-pager
  fi
fi
say_footer "升级=重复执行本脚本；服务管理=systemctl status/restart dougong。" "Re-run this script to upgrade; manage with systemctl status/restart dougong."
