#!/usr/bin/env bash
# 后端测试 · Linux 语义执行（Windows 开发机专用入口）
#
# 背景：部分测试/被测代码会绑定通配地址（0.0.0.0）探测端口占用
# （appmgmt 端口冲突检查、toolx 落点探针）。Windows 原生 go test 时，
# 测试进程每次在通配地址上监听都会被防火墙询问；而 go test 每次编译到
# 新的临时路径（防火墙按 exe 完整路径记规则），于是同一套测试反复弹窗。
# Linux CI 没有这一层。本脚本 = Windows 交叉编译测试二进制 → WSL 执行，
# 与 CI 同语义，且不再触发 Windows 防火墙。
#
# 用法：
#   bash scripts/test-linux.sh                               # 全部包
#   bash scripts/test-linux.sh ./internal/service/appmgmt    # 指定包
#   make test-linux                                          # 等价入口
#   make test-linux PKG=./internal/adapter/toolx
#
# 说明：执行结果为每个包单独运行，不走 go test 结果缓存（编译仍走构建缓存）；
# 需要快速单包验证时传包路径即可。
set -uo pipefail
# wsl.exe 默认输出 UTF-16（字符夹空字节），WSL_UTF8=1 统一为 UTF-8
export WSL_UTF8=1

ROOT=$(cd "$(dirname "$0")/.." && pwd)
BACKEND="$ROOT/backend"
WORK=${DG_TEST_TMP:-$(mktemp -d)}
mkdir -p "$WORK"

if [ $# -gt 0 ]; then
  LIST_ARGS=("$@")
else
  LIST_ARGS=(./...)
fi

# WSL 可用性探测（无 WSL 时给出明确出路，不静默回退到原生 Windows）
if ! MSYS_NO_PATHCONV=1 wsl.exe -e true >/dev/null 2>&1; then
  echo "错误：WSL 不可用。可改用原生 go test（会触发防火墙弹窗），或先安装 WSL。" >&2
  exit 1
fi
# Git Bash 的 /tmp 等是 MSYS 路径：先 cygpath -w 转 Windows 路径，再交 wslpath。
# 同一份目录要记住两种形态：WIN_WORK 给 Windows 侧 Go 当 -o 输出路径
# （Windows Go 不认 /tmp 这类 MSYS 虚拟路径），WORK_WSL 给 WSL 侧执行。
WIN_WORK=$(cygpath -w "$WORK")
BACKEND_WIN=$(cygpath -w "$BACKEND")
WORK_WSL=$(wsl.exe -e wslpath -a "$WIN_WORK" 2>/dev/null | tr -d '\r')
BACKEND_WSL=$(wsl.exe -e wslpath -a "$BACKEND_WIN" 2>/dev/null | tr -d '\r')
if [ -z "$WORK_WSL" ] || [ -z "$BACKEND_WSL" ]; then
  echo "错误：wslpath 路径转换失败（WORK_WSL='$WORK_WSL' BACKEND_WSL='$BACKEND_WSL'）" >&2
  exit 1
fi

# 只挑有测试文件的包（go list -f 对无测试包输出空行）
TEST_PKGS=$(cd "$BACKEND" && go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{else}}!skip{{end}}' "${LIST_ARGS[@]}" | grep -v '^!skip$')
if [ -z "$TEST_PKGS" ]; then
  echo "没有找到包含测试文件的包（参数：${LIST_ARGS[*]}）"
  exit 0
fi

FAILS=0
RAN=0

for pkg in $TEST_PKGS; do
  rel=${pkg#github.com/dougong/dougong/backend/}
  name=${rel//\//_}
  mkdir -p "$WORK/$name"

  # 1) 交叉编译（纯 Go 依赖，CGO_ENABLED=0；产物为 linux/amd64 静态二进制）
  if ! (cd "$BACKEND" && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c -o "$WIN_WORK\\$name\\$name.test" "$pkg" 2>"$WORK/$name/build.log"); then
    echo "FAIL	$pkg	[build]"
    tail -20 "$WORK/$name/build.log" >&2
    FAILS=$((FAILS + 1))
    continue
  fi

  # 2) WSL 执行：cwd=包目录（testdata 等相对路径可用）
  if [ -z "$rel" ]; then
    pkg_dir_wsl="$BACKEND_WSL"
  else
    pkg_dir_wsl="$BACKEND_WSL/$rel"
  fi
  t0=$(date +%s)
  out=$(MSYS_NO_PATHCONV=1 wsl.exe -e bash -lc "cd '$pkg_dir_wsl' && '$WORK_WSL/$name/$name.test' -test.timeout=300s" 2>&1)
  rc=$?
  t1=$(date +%s)
  RAN=$((RAN + 1))

  if [ $rc -eq 0 ]; then
    echo "ok  	$pkg	$((t1 - t0))s"
  else
    echo "FAIL	$pkg	$((t1 - t0))s"
    echo "$out" | tail -40
    FAILS=$((FAILS + 1))
  fi
done

echo "----"
if [ "$FAILS" -gt 0 ]; then
  echo "结果：$FAILS 个包失败（共运行 $RAN 个）"
  exit 1
fi
echo "结果：全部通过（$RAN 个包）"