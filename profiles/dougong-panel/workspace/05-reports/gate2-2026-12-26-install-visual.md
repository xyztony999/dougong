# Gate 2 实现验收报告：install.sh 终端输出视觉改版（v0.8.2 增量，2026-12-26）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-26 |
| 模块 | panel-core（`install.sh`，当前 470 行） |
| 检查角色 | 交付门控检查员（只读；未修改 `install.sh` 与设计文档，仅写本报告） |
| 输入 | D0：`profiles/dougong-panel/workspace/00-architecture/d0-clarification-install-visual-2026-12-26.md`；设计报告：`profiles/dougong-panel/workspace/05-reports/design-install-visual-2026-12-26.md`；Gate 1：`profiles/dougong-panel/workspace/05-reports/gate1-2026-12-26-install-visual.md`；实现：`install.sh` |
| 门控结论 | **WARN（不阻断交付；无 FAIL 级阻断问题；建议项见第 3 节）** |

> 说明：按任务要求，所有检查均在本轮独立重新执行；仅阅读实现者自述不足以作为证据。真 PTY 自动着色、真实 Linux root/systemd 全流程等本机无法运行的项目已在第 4 节明确声明为“未运行”。

---

## 0. 已执行命令与结果摘要

工作目录：`D:/Project/dougong-panel`（Windows Git Bash；`GNU bash, version 5.3.20(1)-release (x86_64-pc-cygwin)`）。

| # | 执行的命令 | 退出码 | 结果摘要 |
|---|-----------|--------|----------|
| E1 | `git diff -- install.sh` | 0 | `1 file changed, 180 insertions(+), 39 deletions(-)`；逐行审阅，见 G2-01/G2-03 |
| E2 | `git diff --check -- install.sh` | 0 | 无空白错误；仅 Git 的 LF→CRLF 提示（工作文件实测无 CR、结尾 `0a`） |
| E3 | `bash -n install.sh` | 0 | 语法通过（无输出） |
| E4 | `node --test scripts/help/__tests__/download-guide.test.mjs` | 0 | `# tests 6 / # pass 6 / # fail 0` |
| E5 | `make help-check` | 0 | `helpgen: ok (389 error codes, 20 families)`；`help: verify ok (29 docs, 389 error codes, 46 releases)`；`# tests 43 / # pass 43 / # fail 0` |
| E6 | `grep -n 'DOUGONG_SKIP_SIGSTORE=1' install.sh` | 0 | 命中 16 行（含 :14 注释、:241 注释、:257/:267/:289/:377 错误文案、:258/:268/:290/:378 英文、:269-272 两条逃生命令、:319-320 警告） |
| E7 | `grep -n 'https://token.actions.githubusercontent.com' install.sh` / `grep -n 'SIGSTORE_IDENTITY=' install.sh` | 0 | issuer 在 `install.sh:63`，identity 模板在 `install.sh:381`（均未改动） |
| E8 | `grep -nE '\b[0-9a-fA-F]{64}\b' install.sh` | 1（无命中） | 无 64 位 hex 字面量 |
| E9 | 禁止命令/模式扫描（`tput/figlet/lolcat/python/awk/sed/wc/seq/stty/locale/echo -e/eval` 及确认命令式 `sed`） | 1（无命中） | 无新增外部命令；原 `echo "$VISIT" \| sed ...` 已改为内建 `say_visit` |
| E10 | 非 TTY 实跑 `bash install.sh`（7 组环境：普通/英文/`DOUGONG_COLOR=always` 256/`NO_COLOR=1`+always/`TERM=dumb`/`LC_ALL=C`/`DOUGONG_ASCII=1`） | 均为 1（非 root 预检失败，预期） | 仅横幅 + 预检错误；ESC 与符号行为见 G2-05 |
| E11 | 临时副本 + PATH stub 的全流程模拟（10 个用例，仅写系统临时目录，不改仓库/真实 `/usr/local`、`/etc`） | 见 G2-03 | 覆盖远程指定版本跳过验签、英文验签通过、sha256 失败、验签失败、cosign 架构不支持、无效版本、网络失败、回退地址/空日志、彩色完整流程 |
| E12 | 样式函数独立 harness（抽取 `install.sh:67-199`，补 `msg`）测试 `%`/`\n`/`\t` 注入、`say_visit` 多行/空输入、宽度测量 | 0 | 见 G2-06、G2-08 |
| E13 | 符号码位/VS16/分隔线长度扫描 | 0 | 8 个符号各出现 1 次（`▸` 在 style 定义 1 次 + 用法引用；源码实际定义 1 处），VS16 计数 0；两条 `S_RULE` 均 56 字符 |
| E14 | 原实现字符串字面量保留核对（Node 解析 `HEAD:install.sh` 的 184 个双引号字面量，去掉 `>> ` 前缀后在新文件查找） | 0 | 仅 13 个预期拆分/改写项，逐项人工核对通过，见 G2-04 |

**未运行项（详见第 4 节）**：真 PTY 自动着色路径（本机无 `script`，`winpty` 报 `stdin is not a tty`）、真实 Linux root/systemd 全流程、真实网络下载与 cosign 自动下载安装成功路径、真实终端 16/256 色观感与 emoji 字形核对、`curl | sudo bash` 交互实测、提交/发版。

---

## 1. 检查项汇总

| 编号 | 检查项 | 结果 | 摘要 |
|------|--------|------|------|
| G2-01 | bash 语法与 diff 质量 | **PASS** | `bash -n` 0；`git diff --check` 0；39 条删除行全部是展示层输出调用；无空白/行尾问题 |
| G2-02 | help 脚本测试通过（download-guide 对 install.sh 的约束） | **PASS** | `download-guide.test.mjs` 6/6；`make help-check` 43/43；issuer/identity/`DOUGONG_SKIP_SIGSTORE=1`/无 64 位 hex 均满足 |
| G2-03 | 安装/升级/校验/验签/自愈/文件操作逻辑与退出码保持不变 | **PASS** | diff 无逻辑行改动；`exit 1` 12/12、`return 1` 4/4；10 组 stub 全流程模拟通过（含失败退出码与二进制未替换） |
| G2-04 | 中英文案与关键 URL/身份/颁发方/`DOUGONG_SKIP_SIGSTORE` 保留 | **PASS** | 184 个字面量核对；13 个例外全部为设计允许的前缀/值拆分或 URL echo 改写；无色语言提示逐字节一致；zh/en 全流程文案正确 |
| G2-05 | 颜色与符号探测正确、降级可信、无 emoji | **PASS（附残差说明）** | 非 TTY/`NO_COLOR`/`TERM=dumb`/非 UTF-8 均无 ANSI；256/16 色令牌实测正确；无背景/真彩色/VS16；`✔⚠✘` 为 D0 列出的文本呈现码位（Gate 1 W-02 残差，真终端未核对） |
| G2-06 | 无外部命令依赖、可审计、printf 格式串安全 | **PASS** | 新增样式块仅 Bash 内建；原 `sed` 已移除；格式串全为源码字面量，动态值经 `%s`；`%`/`\` 注入实测按字面输出 |
| G2-07 | 范围纪律（只改 install.sh；无真实服务器配置信息；无 Go/Vue/版本号改动） | **WARN** | 代码仅改 `install.sh`、无 Go/Vue/版本改动、无真实服务器信息；但工作区另有无关 `M profiles/dougong-panel/doc-center.json`（生成元数据）；且新增两个展示层环境变量超 D0 :34 字面非目标（Gate 1 W-01 未获明确确认） |
| G2-08 | 设计与实现一致、无明显观感/排版缺陷 | **WARN** | 视觉层级/配色/符号/成功警告错误区分符合设计；但颜色探测裁剪与设计报告 §2.1/§2.2/§7.2 不一致（实现遵循 D0 :23 更保守，文档未同步）；英文收尾恰好 80 列；设计报告既有长句宽度数字过期（Gate 1 W-07/W-08） |

---

## 2. 逐项核对与证据

### G2-01 bash 语法与 diff 质量 — PASS

**证据**
- `bash -n install.sh` 退出码 0（GNU bash 5.3.20）。
- `git diff --check -- install.sh` 退出码 0；仅 Git 提示 `warning: in the working copy of 'install.sh', LF will be replaced by CRLF the next time Git touches it`，不是 diff 错误。实测文件无 `\r`，结尾字节 `0a`。
- `git diff --stat -- install.sh`：`install.sh | 219 ++++++++++++++++++++++++++++++++++++++++++++++++++-----------`，`180 insertions(+), 39 deletions(-)`。
- **删除行逐条审计**（`git diff -- install.sh | grep -E '^-[^-]'`，共 39 行）：全部属于以下展示层改动，无一行是控制流/下载/校验/文件操作逻辑：
  1. 语言提示 `printf`（原 :73 → 新 :211，仅加两处 `%s` 颜色令牌）；
  2. `msg ...` 调用替换为 `say_*`（错误/警告/提示/步骤/成功/完成/收尾文案）；
  3. 原 `echo "$VISIT" | sed 's/^/     /'` → `say_visit "$VISIT"`（新 :451）；
  4. 原两条 `echo "     ${SCHEME}://..."` → `say_url`（新 :461、:463）。
- 新增行由以下组成：头部 4 行开关注释（:25-27 及分隔 `#`）、样式块（:67-199，与设计 §5.2 同为 133 行）、3 个 `say_stage`（:307、:405、:442）、以及上述展示调用替换；无其他逻辑行新增。
- 原脚本与新脚本的 `exit 1` 计数均为 12、`return 1` 计数均为 4；`set -euo pipefail`（:28）与 shebang（:1）保留。

**建议**：无。

---

### G2-02 help 脚本测试通过（尤其 download-guide 对 install.sh 的约束） — PASS

**证据**
- `node --test scripts/help/__tests__/download-guide.test.mjs` 退出码 0：`# tests 6 / # pass 6 / # fail 0`。
- `make help-check` 退出码 0：
  - `go run ./backend/cmd/helpgen check` → `helpgen: ok (389 error codes, 20 families)`
  - `node scripts/help/cli.mjs verify` → `help: verify ok (29 docs, 389 error codes, 46 releases)`
  - `node --test scripts/help/__tests__/` → `# tests 43 / # pass 43 / # fail 0`
- 读取校验器确认其约束：
  - `scripts/help/lib/validate.mjs:1017` 读取 `install.sh`；
  - `:1090-1103` 校验 issuer 等于常量、identity 以模板前缀开头（服务文档侧），`validate.mjs:1104-1110` 校验 `skipEnv` 等于 `DOUGONG_SKIP_SIGSTORE=1` 且出现在 `SECURITY.md` 或 `install.sh`；
  - `:1144-1155` 对 `README.md`/`SECURITY.md`/`install.sh` 扫 `/\b[0-9a-fA-F]{64}\b/`；
  - `scripts/help/__tests__/download-guide.test.mjs:82-98` 测试 64 位 hex 命中失败，`:130-137` 同时替换 `SECURITY.md` 与 `install.sh` 的 `SKIP_ENV` 测试失败。
- 对实现的独立字面量核对（E6/E7/E8）：
  - `DOUGONG_SKIP_SIGSTORE=1` 完整字面量保留（16 行命中，含 `install.sh:14,241,257-258,267-272,289-290,319-320,377-378`）；
  - `SIGSTORE_ISSUER="https://token.actions.githubusercontent.com"` 在 `install.sh:63` 未动；
  - `SIGSTORE_IDENTITY="https://github.com/$REPO/.github/workflows/release.yml@refs/tags/$VER"` 在 `install.sh:381` 未动；
  - 64 位 hex 扫描无命中。

**建议**：无。

---

### G2-03 安装/升级/校验/验签/自愈/文件操作逻辑与退出码保持不变 — PASS

**证据：逐段 diff 核对（无逻辑行改动）**
- 未改动且保持原样的关键段落：网络源/镜像拼接（:30-57）、`SIGSTORE_ISSUER`/`PACKAGE`/`BUNDLE`（:63-65）、语言选择探测与 `/dev/tty` 读取（:210-219，仅 :211 提示 printf 加颜色令牌）、`msg()`（:226-228）、root/systemd 预检条件与退出（:231-235）、`ensure_cosign` 全部流程（:246-303，仅输出函数名替换）、`mktemp`/`trap`（:306）、版本查询/正则/下载 URL（:341-360、:353 正则）、`sha256sum -c` 子壳与失败退出（:367-371）、签名包下载与 `verify-blob` 参数（:374-397）、`tar -xzf` 与包内文件检查（:398-400）、`install -m 0755`/`mv -f`（:406-407）、`mkdir -p`/`chmod 0700`（:412-413）、unit heredoc 与首次写入条件（:421-439）、`systemctl`/`sleep`/`dougong visit-urls` 与 `journalctl`/`hostname` 回退链（:442-468）。
- `exit 1` 12 处、`return 1` 4 处，新旧计数一致；失败分支的退出码与“二进制未替换”语义未变。
- 原 `sed`（用于 `VISIT` 缩进）被 Bash 内建循环替代，属外部依赖减少；无任何新增外部命令（详见 G2-06）。

**证据：独立运行模拟（临时副本 + PATH stub；测试路径改到临时目录，绝不触碰真实 `/usr/local/bin`、`/var/lib/dougong`、`/etc/systemd/system`）**

| 用例 | 场景 | 退出码 | 二进制/unit | 关键输出与结论 |
|------|------|--------|-------------|----------------|
| t1 | 远程固定 `DOUGONG_VERSION=v0.8.2` + `DOUGONG_SKIP_SIGSTORE=1` + zh | 0 | 已安装/已写 | 出现 `[!] 警告：已按 DOUGONG_SKIP_SIGSTORE=1 跳过...`，阶段 1/2/3 与完成、URL、收尾提示齐全 |
| t2 | 远程固定版本 + 默认验签 + en | 0 | 已安装/已写 | 英文阶段/步骤/成功文案正确，`Sigstore signature verified.`，URL 与英文收尾正确 |
| t3 | sha256 失败 | 1 | 未安装/未写 | 输出 `[x] 错误：sha256 校验失败，已中止安装（二进制未替换）。...`，无阶段 2 |
| t4 | cosign `verify-blob` 返回失败 | 1 | 未安装/未写 | 输出原 Sigstore 失败长句，无阶段 2 |
| t5 | 缺 cosign 且 `uname -m` 不支持架构（`sparc64`） | 1 | 未安装/未写 | 输出原“未找到 cosign...架构”错误 + `[x] 已中止安装（二进制未替换）。`，证明 `ensure_cosign` fail-closed 语义未变 |
| t6 | 无效版本 `DOUGONG_VERSION=bad` | 1 | 未安装/未写 | 输出 `[x] 错误：版本号格式无效：bad（应为形如 v0.8.0 的 Release tag）。` |
| t7 | API 查询 curl 失败 | 1 | 未安装/未写 | `[x] 无法访问 GitHub（国内服务器常见 RST）。三种解法：` 及 3 组说明/命令原样输出（含 `https://ghproxy.com`、`DOUGONG_VERSION=v0.1.2`、`bash install.sh ./dougong-linux-amd64`） |
| t8 | 本地二进制 + `visit-urls` 失败回退解析 `0.0.0.0` + `hostname -I` 两个地址 | 0 | 已安装/已写 | 原回退长句 + 两个 `>> http://203.0.113.10:39210/`、`.11` URL 行 + 收尾提示 |
| t9 | 本地二进制 + `visit-urls` 失败且日志空 | 1 | 已安装/已写 | 本次模拟发现：`install.sh:455` 的 `ADDR="$(... | grep ...)"` 在 `set -o pipefail` 下无匹配会返回 1 并退出；已用 `git show HEAD:install.sh` 同环境复跑原始脚本，**原版（原 :314 同一行）同样 rc=1**，为既有行为，非本次改动引入 |
| t10 | 本地二进制 + `DOUGONG_COLOR=always` 256 色 zh | 0 | 已安装/已写 | 完整彩色输出；SGR 令牌正确、URL 原文完整、无背景色 |

- **边界与未运行说明**：真实 `ensure_cosign` 下载/校验/安装成功路径会写真实 `/usr/local/bin/cosign`，为保护宿主未在本次运行；其代码段 diff 只把 `msg` 替换为 `say_*`（:257-301），流程与退出码未变。真实 Linux root/systemd 全流程、真实网络下载未运行（见第 4 节）。

**建议**：无阻断项。t9 为既有边界行为，不在本次视觉改版范围；如后续另立修复任务，建议单独处理 `set -o pipefail` 下的空日志回退路径（**本次不要求、不阻断**）。

---

### G2-04 中英文案与关键 URL/身份/颁发方/`DOUGONG_SKIP_SIGSTORE` 保留 — PASS

**证据**
- 字符串保留核对（E14）：从 `HEAD:install.sh` 非注释行提取 184 个双引号字面量，去掉设计规定的 `>> ` 前缀后在新文件查找；184 个中仅 13 个未整串命中，逐项核对均为预期拆分或改写：
  1. `install.sh:309` 拆分：`say_step_val "使用本地二进制：" "Using local binary: " "$1"`（覆盖原 L170 两条）；
  2. `install.sh:343`/`:349` 拆分：`say_step_val "使用指定版本：" ... "$VER"`、`"最新版本：" ... "$VER"`（覆盖原 L204/L210 四条）；
  3. `install.sh:408`/`:438` 拆分：`say_ok_val "二进制已安装：" ... "$BIN"`、`"已写入 systemd unit：" ... "$UNIT"`（覆盖原 L268/L298 四条）；
  4. `install.sh:461`/`:463`：`say_url "${SCHEME}://${ip}:${PORT}/"` / `"${SCHEME}://${ADDR}/"`（覆盖原 L320/L322 两条，变量拼接不变）；
  5. 原 L207 的 `grep -oE '"tag_name": *"[^"]+"'` 正则因解析器把引号内片段切分产生 1 个伪缺失；该行 diff 未改动（新 :347）。
- 语言提示无色逐字节一致：旧字面量 `选择语言 / Select language: 1) 中文  2) English [1]: ` 与 `printf '%s选择语言 / Select language:%s 1) 中文  2) English [1]: ' "" ""` 比较输出 `prompt equal: YES`（新 :211）；交互读取仍为 `IFS= read -r sel 2>/dev/null < /dev/tty || sel=1`（:213），`/dev/tty` 探测未改。
- 关键 URL/命令/身份/颁发方：
  - `install.sh:63` issuer 原样；`:381` identity 模板原样；`:14`/`:269-272` installCommand 与两条逃生命令原样；
  - `https://github.com/sigstore/cosign`、`https://ghproxy.com`、`DOUGONG_VERSION=v0.1.2`、`bash install.sh ./dougong-linux-amd64` 在 t5/t7 运行输出中逐字出现；
  - `DOUGONG_SKIP_SIGSTORE=1` 警告与错误文本在 t1/t5/t7 输出中保留。
- 双语全流程输出：t1（zh）与 t2（en）阶段标题、步骤、成功/失败、单位路径与收尾提示均按所选语言输出；`visit-urls` 中文话术按设计 C4 原样展示；横幅固定中英双语（设计 §4.2 约定）。
- 调色/符号仅改变展示前缀与对齐：`say_visit` 将 `visit-urls` 的 URL/说明行重排到列 5（设计 §4.6），文本本身与原始 URL 未改写；彩色输出中 URL 前后仅包 SGR，URL 中间无 ESC（t10 输出 `...\e[1mhttp://203.0.113.10:39210/\e[0m`）。

**建议**：无。

---

### G2-05 颜色与符号探测正确、非 TTY/`NO_COLOR`/`TERM=dumb`/非 UTF-8 降级可信、无 emoji — PASS（附残差说明）

**证据：非 TTY 实际运行（E10）**

| 用例 | 环境（非 TTY） | ESC 数 | 实测输出符号/颜色 |
|------|----------------|--------|-------------------|
| A | 普通，zh UTF-8，`TERM=xterm-256color` | 0 | `*` 横幅、56 个 `-` 细线、`[x] 错误...`（纯 ASCII，无 ANSI） |
| B | 普通，en UTF-8 | 0 | 同 A，英文错误 `[x] Error: run as root...` |
| C | `DOUGONG_COLOR=always`，256 色，zh UTF-8 | 8 | 256 色 SGR + Unicode `✦ ◆ ▸ ✔ ⚠ ✘ ◇ ─`，预检错误 `✘`，无背景/真彩色 |
| D | `NO_COLOR=1 DOUGONG_COLOR=always`，UTF-8 | 0 | 无 ANSI；仍为 Unicode 符号（纯文本） |
| E | `TERM=dumb DOUGONG_COLOR=always`，UTF-8 | 0 | 无 ANSI，ASCII 符号与 `--` 渐变细线（实际 56 个 `-`） |
| F | `LC_ALL=C DOUGONG_COLOR=always` | 0 | 无 ANSI，ASCII（与 D0 :23“非 UTF-8 自动退化为无 ANSI 纯文本”一致；与设计报告“彩色 ASCII”不同，见 G2-08） |
| G | `DOUGONG_ASCII=1 DOUGONG_COLOR=always`，`TERM=xterm` | 8 | 16 色 SGR + ASCII 符号（`*`/`[x]`/`>>`/`[ok]`） |

- 256 色令牌实测集合（样式函数全调用）：`\033[1;38;5;166m`（brand）、`\033[38;5;35m`（ok）、`\033[1;38;5;35m`（done）、`\033[38;5;180m`（warn）、`\033[1;38;5;160m`（err）、`\033[38;5;245m`（muted）、`\033[1m`（bold）、`\033[0m`；16 色集合：`1;31 / 32 / 1;32 / 33 / 90 / 1 / 0`。
- 静态扫描无 `38;2` 真彩色、无 `48;5`/`40-47`/`100-107` 背景、无 `4m/3m/5m/6m`、无清行/`\r`/OSC 8（命令 E9 外另扫描 `grep -nE '38;2|48;5|\\033\[[4-6]m|\\033\[2K|\\r|]8;;' install.sh` → `none`）。
- 探测条件静态核对（`install.sh:74-102`）：
  - 颜色 `STYLE_COLOR`：要求 `_loc_utf8=1`、`TERM` 非 `dumb`、`NO_COLOR` 为空；`auto` 下再要求 `[ -t 1 ]` 且 `TERM` 非空；`always` 在满足前三项时即使非 TTY 也启用（脚本 :68-70 注释已写明“NO_COLOR 非空、TERM=dumb 与非 UTF-8 始终禁用颜色”）；`never` 关闭；
  - 256 色 `STYLE_256`：仅 `STYLE_COLOR=1` 时按 `TERM *256color*` 或 `COLORTERM=truecolor|24bit` 启用（:94-97）；
  - Unicode 符号 `STYLE_UNICODE`：要求 `_loc_utf8=1`、`TERM` 非空且非 `dumb`、`DOUGONG_ASCII != 1`，并在 `[ -t 1 ]` 或 `always` 时启用（:98-102）。
  - `[ -t 1 ]` 均在 `if` 条件内，`set -e` 安全；实跑 E10 与 E12 均为预期退出码。
- 符号与 emoji：定义在 `install.sh:126`：`✦ U+2726`、`◆ U+25C6`、`▸ U+25B8`、`✔ U+2714`、`⚠ U+26A0`、`✘ U+2718`、`◇ U+25C7`；ASCII 退化 `* == >> [ok] [!] [x] -`（:129）；`S_RULE` Unicode 56 个 `─`、ASCII 56 个 `-`（实测两条长度均为 56）；源码无 VS16（`\uFE0F` 计数 0），无其他 emoji 区块字符。`✔ ⚠ ✘` 属 Unicode `Emoji_Presentation=No` 但 `Emoji=Yes` 码位，D0 :23 已明确列出 `✔ ⚠` 作为允许的克制符号；Gate 1 W-02 的“个别终端可能回退彩色 emoji 字形”残差保留，建议真终端复验（非阻断）。
- **限制声明**：本机无 `script` 命令（`command -v script` 无输出），`winpty bash -c 'if [ -t 1 ]; then echo TTY; else echo NOTTY; fi'` 报 `stdin is not a tty`，因此 `[ -t 1 ]` 为真的自动着色路径未直接运行；已通过代码条件核对 + `DOUGONG_COLOR=always`（满足相同 UTF-8/TERM/NO_COLOR 条件时产生相同 `STYLE_COLOR/STYLE_UNICODE/STYLE_256`）等价验证。

**建议**：保留 Gate 1 W-02 建议：在目标终端复核 `✔ ⚠ ✘` 字形；若出现彩色 emoji，可设 `DOUGONG_ASCII=1` 或后续换非 Emoji 码位（非阻断）。

---

### G2-06 无外部命令依赖、可审计、printf 格式串安全 — PASS

**证据**
- 新增样式块（`install.sh:67-199`）仅使用 Bash 语法/内建：`printf`、`case`、`if [ ... ]`、参数展开、`local`、`while IFS= read -r`、here-string `<<<`、命令替换调用同脚本 `msg()`（Bash 函数，非外部命令）。
- 禁止命令扫描（E9）：`tput/figlet/lolcat/python/awk/sed/wc/seq/stty/locale/echo -e/eval` 无命中；`grep -n 'sed' install.sh` 仅命中英文单词 `reused`（:296）与注释中的 `closed`（:315），无 `sed` 命令。原 :310 的 `echo "$VISIT" | sed 's/^/     /'` 改为 `say_visit`（:187-197、:451），外部依赖只减不增。
- `printf` 格式安全：
  - 所有新增 `printf` 的格式串均为源码字面量（如 `'  %s%s%s %s\n'`），所有动态文本/值经 `%s` 参数传递；`pick` 使用 `printf '%s' "$(msg ...)"`；`say_url`/`say_visit` 将 URL/行文本作为 `%s` 参数；无 `printf "$var"` 用法（扫描 `printf` 动态格式串无命中）。
  - 注入实测（E12）：`say_step "100% %s \n \t 测试" ...` 输出原样 `>> 100% %s \n \t 测试`；`say_url "http://example.com/a%sb\nc"` 输出原样 URL；未见格式解析或换行注入。
- 可审计：无 `eval`、无 base64/编码载荷、无混淆；ANSI 令牌仅静态 `$'\033[...'` 常量（:107-122）；`S_RULE` 静态源码字面量 56 字符，无运行时宽度计算/外部命令；`set -euo pipefail` 下 harness 空输入、多行输入、含空格/格式字符输入均 `rc=0`。

**建议**：无。

---

### G2-07 范围纪律（只改 install.sh；无真实服务器配置信息；无 Go/Vue/版本号改动） — WARN

**符合项（证据）**
- 代码改动仅 `install.sh`：`git status --porcelain` 为 `M install.sh`、`M profiles/dougong-panel/doc-center.json`、以及未跟踪的 D0/设计/Gate 1 报告（本报告写入后多一行 `?? ...gate2...`）。无 `backend/`、`frontend/`、`docs/`、`site/`、版本号/CHANGELOG/Release 改动。
- 无真实服务器配置信息扫描：`install.sh` 仅出现既有逻辑地址 `0.0.0.0`（:460）与公开 GitHub 域名/URL；设计/Gate 1 报告仅出现文档示例 `203.0.113.10`、`example.com` 与公开 URL；无账号口令/密钥/IP 主机地址。
- 未提交、未发版（等待用户指示），与 D0 :56 一致。
- 设计报告允许的文件范围含 `install.sh` 与 `05-reports/` 文档（D0 :22），报告文件齐全。

**问题/建议（非阻断）**
- **W2-05（工作区范围卫生）**：`profiles/dougong-panel/doc-center.json` 有 2 行生成元数据改动：`_generated.version` 3→4、`generatedAt` `2026-12-25T20:21:25.785Z`→`2026-12-26T08:04:14.697Z`（`git diff -- profiles/dougong-panel/doc-center.json`）。该改动不属于本次视觉改版产物（Gate 1 G1-07 已注意到），建议后续提交时仅暂存 `install.sh` 与相关文档，避免混入生成器元数据。
- **W2-02（环境变量范围，承 Gate 1 W-01）**：D0 :34 非目标写“不改变安装/升级行为、参数、环境变量、退出码”；实现新增了两个仅展示层开关 `DOUGONG_COLOR`（默认 auto）与 `DOUGONG_ASCII=1`（`install.sh:25-27` 注释、`:83-102` 探测）。默认未设置时行为与旧版一致（E10 用例 A/B 验证无 ANSI/ASCII 符号），不参与功能/退出码，且脚本头部注释已如实说明；但严格按 D0 字面仍属新增环境变量。建议用户在验收时明确确认保留这两个纯展示开关，或按设计报告 C3 回退方案删除（删除后核心设计不变）。此项不阻断：无功能/行为/默认输出回归。

**结论**：WARN（无 FAIL；代码范围与信息合规，仅存工作区元数据与新增展示开关两项需用户确认/隔离）。

---

### G2-08 设计与实现一致、无明显观感/排版缺陷（80 列、层级、成功/警告/错误区分） — WARN

**一致项（证据）**
- 将设计报告 §5.2 代码块（设计 :481-613）与实现 `install.sh:67-199` 逐行 diff（均为 133 行）：除颜色探测条件块（前 35 行内）外，令牌表、符号表、`pick`、`say_banner`/`say_stage`/`say_step`/`say_step_val`/`say_ok`/`say_ok_val`/`say_done`/`say_warn`/`say_err`/`say_note`/`say_url`/`say_visit` 及 `say_banner` 调用**逐字一致**。
- 调用点与设计 §5.3 映射一致：3 个阶段标题（:307、:405、:442）、全部错误/警告/提示/成功/完成替换、两条逃生命令与 `net_fail_hint` 三条说明保留原 `msg`（:269-272、:324-340）、原始工具输出（`sha256sum -c` :367、`cosign verify-blob` :388、`journalctl` :454/:466）未进样式函数。
- 视觉层级与状态区分实测（t1/t2/t8/t10 与 harness）：
  - 横幅 `✦ 斗拱 Dougong` + 双语副标题 + 56 列细线；
  - 阶段 `◆ n/3 标题` 前导空行、步骤 `  ▸`、成功 `  ✔`/`[ok]`（青绿）、完成 `✔ 完成。`/`✔ Done.`（青绿粗体）、警告 `  ⚠`/`[!]`（琥珀符号）、错误 `  ✘`/`[x]`（红符号）、提示 `  ◇`/`-`（中性灰）；
  - 错误/警告仅符号着色、正文默认前景色；无整行背景色；URL 行 `  ▸` + 粗体 URL，URL 原文连续无 ANSI 插入；
  - ASCII 退化下 `>>` 与原步骤前缀一致、`[ok]/[!]/[x]/--` 区分清晰。
- 宽度实测（按 CJK=2、其余=1）：横幅 14 / 57 / 56 列（E10 实际输出）；新增阶段标题/步骤/状态/URL 行均 ≤80；英文收尾提示 `  ◇ Re-run this script to upgrade; manage with systemctl status/restart dougong.` = **80 列**；既有无前缀长句（保留不改，按 D0 :35 与设计 C1）：中文 SKIP 警告 82 列、中文本地提示 85 列、英文本地提示 114 列、英文回退完成句 101 列、英文 SKIP 警告 110 列；无右边框/居中，长句仅自然折行，无错位风险。

**不一致/建议项（非阻断）**
- **W2-01（颜色探测规则与设计报告不一致，需同步文档/记录裁决）**：
  - 设计报告 §2.1（:130-139）、§2.2（:157 表格“真终端非 UTF-8 → 彩色 ASCII”）、§7.2（:746）及设计代码块 :482-516：`auto` 颜色只要求 TTY + 非空 `NO_COLOR` 不成立 + TERM 非 dumb/空；`always` 被视为显式覆盖，即使 `NO_COLOR` 非空或管道也输出 ANSI；
  - 实现（`install.sh:83-102`）：`STYLE_COLOR` 额外要求 `_loc_utf8=1`（非 UTF-8 一律无 ANSI），并且 `NO_COLOR` 非空 / `TERM=dumb` / 非 UTF-8 对 `always` 也同样禁用颜色；`always` 只绕过 `[ -t 1 ]`（并保留 Unicode 符号条件）；
  - 实测：`LC_ALL=C DOUGONG_COLOR=always` → 无 ANSI ASCII（与设计 :157/:746 的“彩色 ASCII”不同；与 D0 :23“非 UTF-8 自动退化为无 ANSI 纯文本”一致）；`NO_COLOR=1 DOUGONG_COLOR=always` → 无 ANSI（与设计 :134/:169“always 覆盖 NO_COLOR”不同；实现更保守且符合 no-color.org）。
  - 脚本头部注释（:26、:68-70）已准确写明实现行为；**建议**：更新设计报告 §2.1/§2.2/§7.2 与实现一致，或在 D0/设计报告中记录 Gate 1 W-03/W-04 的最终裁决（实现选择了更保守、与 D0 :23 一致且 `NO_COLOR` 优先的方案），避免后续验收按旧设计误判。非阻断。
- **W2-03（英文收尾恰好 80 列零余量，承 Gate 1 W-08）**：`install.sh:469` 英文输出实测 80 列；若 `◇` 在个别 CJK 终端按 East Asian Ambiguous 双宽渲染则为 81 列，在 80 列终端会折行。设计 :195 已提示该歧义。**建议**：接受并在验收注明，或缩短该句留 1~2 列边距（非阻断，D0 要求不改现有文案内容）。
- **W2-04（设计报告既有长句宽度数字过期，承 Gate 1 W-07）**：设计 :50/:291/:316/:724 的 84/113/85 等数值与实际（82/110/85 等）不符；实现未改文案，故无内容缺陷，仅建议同步报告数字，避免后续误判。
- **未验证项**：真终端 16/256 色观感、明暗主题下色相、`✔ ⚠ ✘` 字形是否被终端当 emoji 渲染未在本机验证（无 PTY）；当前非 TTY 与强制色输出文本结构无可见缺陷。

**结论**：WARN（设计/实现一致性与文档同步、80 列边距为建议项，无阻断观感/排版缺陷）。

---

## 3. 建议项汇总与处置优先级

| 编号 | 关联检查项 | 级别 | 建议 |
|------|-----------|------|------|
| W2-01 | G2-08 | 中（文档同步） | 将设计报告 §2.1/§2.2/§7.2 的颜色探测/`always` 规则与实现（`install.sh:83-102`，UTF-8 门槛 + `NO_COLOR`/`TERM=dumb` 优先）同步，或记录 Gate 1 W-03/W-04 的最终裁决 |
| W2-02 | G2-07 | 中（需用户确认） | 确认保留展示层 `DOUGONG_COLOR`/`DOUGONG_ASCII`（默认行为不变、不参与功能）或按设计 C3 删除；D0 :34“不改变环境变量”需有明确裁决记录 |
| W2-03 | G2-08 | 低 | 英文收尾提示实测 80 列，考虑留边距或验收注明 `◇` 歧义宽度风险 |
| W2-04 | G2-08 | 低 | 更正设计报告既有长文案宽度数字（82/85/110/114/101 等实测值），结论不变 |
| W2-05 | G2-07 | 低 | 提交时隔离无关的 `profiles/dougong-panel/doc-center.json` 生成元数据改动；仅暂存 `install.sh` 与相关报告/文档 |
| W2-06 | G2-05 | 低 | 在目标真终端复核 16/256 色观感与 `✔ ⚠ ✘` 文本呈现（Gate 1 W-02）；必要时使用 `DOUGONG_ASCII=1` |

**门控判定：WARN**。无 FAIL 级阻断问题；核心功能、退出码、关键文案/字面量、帮助门禁与外部依赖约束均通过独立核对；上述建议项可在交付前补充文档同步/用户确认，不阻断本次视觉改版落地。

---

## 4. 未运行项与限制声明

1. **真 PTY 自动着色路径**：本机为 Windows Git Bash，`command -v script` 无输出；`winpty bash -c 'if [ -t 1 ]; then echo TTY; else echo NOTTY; fi'` 输出 `stdin is not a tty`。因此 `[ -t 1 ]` 为真的自动颜色/Unicode 分支未直接执行；已通过 `DOUGONG_COLOR=always` 在相同 UTF-8/非 dumb/无 `NO_COLOR` 条件下验证等价输出（256/16 色、Unicode、ASCII 组合）。
2. **真实 Linux root/systemd 全流程**：未在 Linux root/systemd 环境执行 `install.sh` 实际安装/升级；使用临时副本 + PATH stub 模拟覆盖成功/失败/回退路径，且测试路径均改写为临时目录，未改动主机系统路径。
3. **真实网络与 cosign 自愈成功路径**：未真实访问 GitHub、未实际下载 cosign 或写入 `/usr/local/bin/cosign`；`ensure_cosign` 代码仅做 diff 逐段核对与“架构不支持”失败路径模拟（t5），真实下载/校验/安装成功路径留待 Linux 环境复验。
4. **真实终端 16/256 色观感与字体字形**：未在真实终端人工目视；输出结构/宽度以 CJK=2 脚本测量与非 TTY 实测为准。
5. **`curl | sudo bash` 交互实测**：非交互/非 root 环境未执行。
6. **提交/发版**：未执行 `git commit`、push 或 Release；本报告仅落盘到既定路径。
