# install.sh 终端输出视觉设计报告（v0.8.2 增量，2026-12-26）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-26 |
| 模块 | panel-core（`install.sh`） |
| 阶段 | 设计（frontend-design）；**只写本报告，未修改 `install.sh` 或任何其他文件** |
| 输入 | D0 澄清 `profiles/dougong-panel/workspace/00-architecture/d0-clarification-install-visual-2026-12-26.md`；frontend-design 技能；`install.sh`（仓库根，329 行）；`profiles/dougong-panel/workspace/02-detailed/interaction/visual-theme-reskin-2026-12-19.md`；`scripts/help/__tests__/download-guide.test.mjs`；`scripts/help/lib/validate.mjs`、`constants.mjs` |
| 设计方向 | **墨线斗拱（Inked Bracket）**：克制的木构墨线 + 朱红一点，静态、无背景、无 emoji、无动画 |
| 状态 | 待 Gate 1 核对后实施 |

---

## 0. 现状核对、约束冲突与设计计划

### 0.1 现有 `install.sh` 输出清点（实读，仓库根 `install.sh`）

| 位置（行） | 现有输出 | 分支/备注 |
|---|---|---|
| 68-83 | 交互提示 `选择语言 / Select language: 1) 中文  2) English [1]: `（`printf`，无换行） | 仅 `/dev/tty` 可用时；`DOUGONG_LANG` 已设时跳过；非交互默认 `zh` |
| 88-90 | `msg()`：`printf '%s\n' "${2:-${1:-}}"`（en）或 `"${1:-}"`（zh） | 单行双语分发；英文缺第二参数回退第一参数 |
| 93, 95 | `msg "错误：…" "Error: …"` | 前置检查失败，`exit 1` |
| 119-120, 126-127, 129-135, 141-142, 146-147, 151-152, 157-158, 161-162 | cosign 自愈链：错误 / `>>` 步骤 / `提示：` / `>> 已自动安装 cosign…` / 两行 `     curl …` 命令 | `ensure_cosign`；失败 fail-closed |
| 170-172 | `>> 使用本地二进制：$1`、`提示：本地二进制模式不做 sha256 / Sigstore 校验…` | 本地二进制模式 |
| 180-181 | `警告：已按 DOUGONG_SKIP_SIGSTORE=1 跳过…` | 仅 `DOUGONG_SKIP_SIGSTORE=1` |
| 186-200 | `msg "" ""` 空行 + `无法访问 GitHub…三种解法：` + 3 组编号说明与命令（原文含 5 空格缩进） | `net_fail_hint`，网络失败统一出口 |
| 204-216 | `>> 使用指定版本：$VER` / `>> 查询最新版本（GitHub Releases API）…` / `>> 最新版本：$VER` / 无效版本错误 | 指定版本跳过 API；版本格式校验 `^v[0-9][0-9A-Za-z._+-]*$` |
| 219-232 | `>> 下载 $PACKAGE 与 sha256sums.txt …`、`>> sha256 校验：`、`sha256sum -c` **原始输出**、sha256 失败错误 | 原始工具输出直接到 stdout |
| 236-257 | `>> 下载签名包：$BUNDLE …`、签名包下载失败错误、`>> Sigstore 签名校验：`、cosign **原始输出**、失败错误、`>> Sigstore 签名校验通过。` | `DOUGONG_SKIP_SIGSTORE=1` 时整段跳过 |
| 259-260 | `tar -xzf`；包内缺 `dougong-linux-amd64` 错误 | 无成功输出 |
| 266-268 | `>> 二进制已安装：$BIN` | `.new` 原子替换 |
| 272-273 | 无输出（`mkdir -p` + `chmod 0700 "$DATA_DIR"`） | 数据目录 |
| 281-299 | 仅首次：`>> 已写入 systemd unit：$UNIT`；已存在时静默保留 | unit heredoc |
| 302-305 | 无输出（`daemon-reload`、`enable >/dev/null`、`restart`、`sleep 1`） | 启动/重启 |
| 308-310 | 现代路径：`>> 完成。` + `echo "$VISIT" \| sed 's/^/     /'`（`dougong visit-urls` 原始输出） | 成功时 `VISIT` 捕获 |
| 311-327 | 旧回退路径：`>> 完成。浏览器访问以下地址完成初始化向导（默认随机高位端口）：` + 5 空格缩进的 URL / 或 `journalctl` 原始输出 | `visit-urls` 失败时 |
| 328 | `>> 升级=重复执行本脚本；服务管理=systemctl status/restart dougong。` | 收尾提示 |

**实读发现（与 D0 §1 的差异）**：D0 §1 写“使用 `>>` 前缀、`     ` 缩进与 `── n) 阶段 ──` 分节”。实际 `install.sh` 的 `── n) … ──` 只出现在脚本注释（`install.sh:31,55,63,92,167,264,270,275,301`），**当前输出没有任何阶段分隔行**。因此本设计的 3 个阶段标题是新增的结构文案（见 §4），只新增横幅副标题与 3 个阶段标题，其余现有中英文案逐字保留。

**基线实跑（设计阶段，未改任何文件）**：
- `bash -n install.sh` → `bash -n OK`（`GNU bash, version 5.3.20(1)-release (x86_64-pc-cygwin)`）。
- `make help-check` → `# tests 43 / # pass 43 / # fail 0`（Go helpgen check + `node scripts/help/cli.mjs verify` + `node --test scripts/help/__tests__/` 全通过）。
- 设计稿样式片段用 `bash` stdin heredoc 独立跑过管道/强制开关组合（见 §2、§5 与 §7），**未对 `install.sh` 做任何修改，也未在 Linux root/systemd 环境执行安装**。

### 0.2 约束冲突与推荐裁决

| # | 冲突 | 推荐裁决 |
|---|------|---------|
| C1 | “输出宽度 ≤80 列” vs “现有中英文案内容不改” | 现有单行文案本身就超 80 列（用 CJK 宽 2、其余宽 1 实测：`install.sh:171-172` 中文提示 **84** 列、英文提示 **113** 列；`:312-313` 回退完成句中文 **63** 列、英文 **100** 列；`:119-120` 架构错误中文 **204** 列）。**不改写、不截断、不重排现有文案**；只保证**新增框架元素**（横幅、分隔线、阶段标题、符号缩进）≤80 列（实际最大 80 列，见 §4）。长文案允许终端自然折行；不使用右侧封口边框或右对齐，避免错位。 |
| C2 | “管道/日志/NO_COLOR/TERM=dumb 自动退化为纯文本/ASCII”的粒度 | 采用表格（§2.2）：**非 TTY 一律无 ANSI + ASCII 符号**（日志最干净）；`NO_COLOR=1` 只关 ANSI（TTY+UTF-8 下保留 Unicode 符号，仍是纯文本）；`TERM=dumb`/空 关 ANSI 且强制 ASCII；非 UTF-8 locale 强制 ASCII（颜色仍按 TTY 生效 → 彩色 ASCII）。若 Gate 1 要求 `NO_COLOR` 也强制 ASCII，只需把 Unicode 门槛改为同时要求 `STYLE_COLOR=1`；本报告推荐现有方案。 |
| C3 | “不改环境变量” vs “是否提供安全的调试/强制开关” | 推荐增加**仅影响展示层**的可选开关：`DOUGONG_COLOR=auto\|always\|never`（默认 auto）与 `DOUGONG_ASCII=1`；不设置时行为与旧版一致、不改变任何功能/退出码/交互。若 Gate 1 要求零新增环境变量，可整体删除这两个开关：用 `LC_ALL=C` 预览 ASCII、用真实 PTY 预览彩色，设计其余部分不受影响。 |
| C4 | 英文模式下 `dougong visit-urls` 输出仍是中文 | 实读 `backend/cmd/dougong/cli.go:795-805`：`visit-urls` 固定输出中文话术（“面板已就绪，浏览器访问以下地址：”等），与语言无关。**不在 `install.sh` 里翻译或改造 CLI 输出**（非目标）；原样展示，仅重排缩进/给 URL 加标记。英文示例见 §4.5 并标注。 |
| C5 | 16 色下“朱红（品牌）”与“红（错误）”落到同一 SGR 槽位 | 16 色两者都用 `1;31`（多数终端粗体红=亮红）；靠**符号 + 文案**（`✦/◆/▸` vs `✘` + `错误：/Error:`）区隔；256 色终端用 166（朱红）vs 160（红）区分。错误正文保持默认前景色，只有符号着色，见 §1.3。 |
| C6 | 旧回退路径把“完成。”与“打开地址…”合并为一句（`:312-313`） | 不拆分、不改写句子；该行用 `say_ok`（绿色 `✔` + 默认色正文）而不是重色 `say_done`；只有现代路径短句 `>> 完成。` 使用 `say_done`（绿色粗体整行）。 |

### 0.3 设计计划（frontend-design 两步法：计划 → 对照 brief 自检）

**Token 计划**
- **概念**：墨线斗拱。终端是“施工墨线图”：一条朱红墨线（横幅/阶段/指针），青绿/琥珀/红只作状态印泥；正文一律默认前景色。
- **Color（命名令牌，具体 SGR 见 §1）**：朱红 `BRAND`、青绿 `OK`、琥珀 `WARN`、红 `ERR`、中性灰 `MUTED`、纯粗体 `BOLD`、完成 `DONE`（青绿粗体）；**零背景色**。
- **Type**：仅终端等宽字体；不依赖字体，层级靠缩进、符号、字重（1m）与极少量颜色。中文照常全角，英文句子式大小写，不用全大写眉题。
- **Layout（左对齐，固定栅格）**：

```
列: 1 2 3 4 5 ...
    ✦ 斗拱 Dougong            ← 横幅：品牌符号列 1，文字列 3（仅一次）
      服务器面板安装与升级 / Server panel install & upgrade   ← 次级灰
    ────────────────────────  ← 56 列细线（中性灰）
    <语言选择提示，仅交互终端>

    ◆ 1/3 获取安装包          ← 阶段：符号列 1，编号+标题列 3，前导空行
      ▸ 进行中步骤            ← 正文：符号列 3，文字列 5
      ✔ 成功结果
      ⚠ / ✘ / ◇ 警告 / 错误 / 提示
      <工具原始输出，列 1，不动>
```

所有正文标记在列 3、正文文字对齐列 5；连续行（如 `visit-urls` 话术）统一 4 空格对齐到列 5；工具原始输出（`sha256sum`、`cosign`、`journalctl`）保持列 1 原样，作为“证据层”不重排、不着色、不吞退出码。

- **Principles**：① 结构即信息（3 个真实阶段才编号）；② 状态永远“符号 + 文案 +（可选）颜色”三重冗余，色弱/明暗主题/16 色终端都可辨认；③ 背景与动画一律不用，输出可逐行 diff、可重定向、无闪烁；④ 全篇只留一个小高潮——收尾 `✔ 完成。` 与 URL 区块；⑤ 新增框架宽度静态固定，不做运行时列宽计算、不调外部命令。

**自检（对照 frontend-design 的“通用默认”清单）**：没有奶油底/陶土色网页套路、没有近黑底+荧光绿、没有整行色块卡片、没有渐变/真彩色、没有全大写眉题、没有中圆点拼贴元信息字符串（未使用 `·`）、没有给链接文案追加 `→`、没有 emoji、没有居中 ASCII 艺术字/动效/进度条（`curl | bash` 日志需确定、不产生 `\r` 覆盖）。唯一记忆点是朱红 `✦`/`◆` 与 56 列墨线构成的“木构墨线”母题，其余全部安静。

---

## 1. 设计目标与品牌色板

### 1.1 目标

1. 让安装者在 3 秒内看清：**这是什么**（斗拱品牌横幅）、**进行到哪一步**（`◆ n/3` 阶段）、**刚发生什么**（`▸ ✔ ⚠ ✘ ◇`）、**下一步去哪**（醒目 URL 区块）。
2. 克制彩色：颜色只落在标题、符号、阶段编号、短成功结果与重点值上；长提示、长错误正文保持默认前景色。
3. 零功能变化：所有文案（除新增横幅副标题与 3 个阶段标题、以及 `>> ` 前缀由符号接管）、逻辑、参数、环境变量、退出码、下载/校验/验签行为不变。
4. 可审计：只有 `printf` 与变量展开，不引入 `tput`/`figlet`/`lolcat`/`python`/`awk`/`echo -e` 等任何新依赖。
5. 全降级可读：非 TTY、日志、`NO_COLOR`、`TERM=dumb`、非 UTF-8 均为干净纯文本/ASCII。

### 1.2 品牌色来源与语义

沿用 `visual-theme-reskin-2026-12-19.md` 的语义三族与木构/靛蓝/明亮共享语汇（`--dg-run` 青绿、`--dg-warn` 琥珀、`--dg-stop` 红、`--dg-text-3` 中性灰、`--dg-accent-nav` 朱红/暗漆红 `#A94A36`、`#C4553B`），按 D0 §4.1 取“朱红（`#D9482B` 附近）”为品牌主色。终端只使用 **SGR 16 色**（默认、通用）或 **SGR 256 色**（`TERM`/`COLORTERM` 表明支持时自动启用）；**不使用 24-bit `38;2;r;g;b`**，**不使用任何背景色**（`40-47`/`100-107`/`48;5;n` 一概不写）。

### 1.3 色板令牌表

| 令牌变量 | 语义 | 16 色 SGR（默认） | 256 色 SGR（可选启用） | 品牌参考（仅注释） | 使用位置 |
|---|---|---|---|---|---|
| `C_BRAND` | 朱红 · 品牌/标题 | `\033[1;31m` | `\033[1;38;5;166m`（xterm #d75f00） | `#D9482B` / `#C4553B` / `#A94A36` | 横幅 `✦` 与 `斗拱 Dougong`、语言提示标签、阶段 `◆` 与 `1/3`、步骤 `▸`、URL 标记 `▸` |
| `C_OK` | 青绿 · 成功/通过 | `\033[32m` | `\033[38;5;35m`（xterm #00af5f） | `--dg-run` `#1E8A5E` / `#8FC7A6` | `✔` 与短成功行（cosign 已装、Sigstore 通过、二进制/unit 已写） |
| `C_WARN` | 琥珀 · 警告 | `\033[33m` | `\033[38;5;180m`（xterm #d7af87） | `--dg-warn` `#D8B578` / `#A96B22` | 仅 `⚠` 符号（正文默认色） |
| `C_ERR` | 红 · 错误/中止 | `\033[1;31m` | `\033[1;38;5;160m`（xterm #d70000） | `--dg-stop` `#DC958A` / `#BE4636` | 仅 `✘` 符号（正文默认色） |
| `C_MUTED` | 中性灰 · 次级 | `\033[90m` | `\033[38;5;245m`（xterm #8a8a8a） | `--dg-text-3` `#8A8378` / `#7D8595` | 横幅副标题、56 列细线、`◇` 提示符号 |
| `C_BOLD` | 纯粗体 · 重点值/阶段标题 | `\033[1m` | `\033[1m` | — | 版本号、路径、URL、阶段标题 |
| `C_DONE` | 青绿粗体 · 完成徽标 | `\033[1;32m` | `\033[1;38;5;35m` | 同 `--dg-run` | 仅短句 `✔ 完成。` / `✔ Done.` 整行 |
| `C_RESET` | 重置 | `\033[0m` | `\033[0m` | — | 每个着色片段立即闭合 |

**16 色兼容策略**：默认只用 16 色槽位（31/32/33/90/1/0）；真实色相交给终端调色板，天然适配明暗主题；8 色终端忽略 `90` 时仍显示默认前景，不丢信息。`1;31` 在多数终端呈亮红，故 `C_BRAND` 与 `C_ERR` 在 16 色下同槽——由符号和 `错误：`/`Error:` 文案区分（见 C5）。

**256 色可选策略**：仅在启用颜色且满足下列之一时把令牌换成 256 色序列：`TERM` 含 `256color`（如 `xterm-256color`、`tmux-256color`、`screen-256color`），或 `COLORTERM` 为 `truecolor`/`24bit`（说明终端至少支持 256 色；仍只用 256 序列，不发真彩色）。`TERM=linux`、`xterm`、`screen` 等保持 16 色。

**着色纪律**：
- 绝不整行铺背景；绝不使用 4m 下划线、3m 斜体、5m/6m 闪烁、光标移动/清行（`\033[2K`、`\r`）、OSC 8 超链接。
- 正文/长文案不着色；警告/错误只染符号；成功只染符号与短结果行；`完成。` 是唯一整行重色的小高潮。
- 重点值只加粗（`C_BOLD`），不改色、不拆分 URL 文本；URL 原始字符前后各包一个 SGR，中间不插任何字节，保证点击/复制得到原 URL。
- 16 列与 256 列符号宽均为 1；所有符号不追加变体选择符，不使用 emoji。

---

## 2. 颜色与符号能力探测方案

### 2.1 探测规则（只读环境、无外部命令、无副作用）

所有探测只用 Bash 内建（`[ -t 1 ]`、`case`、参数展开），不调用 `tput`/`locale`/`stty`。

**颜色开关 `STYLE_COLOR`（优先级从高到低）**
1. `DOUGONG_COLOR=never` → 关闭。
2. `DOUGONG_COLOR=always` → 开启（**仅调试/截图/预览**；即使管道也输出 ANSI，属用户显式选择）。
3. `NO_COLOR` 非空 → 关闭（按 no-color.org：存在且非空即禁用；空串视为未设置）。
4. `[ -t 1 ]` 为假（stdout 不是终端，如 `| tee`、`> log`、CI）→ 关闭。
5. `TERM` 为 `dumb` 或为空/未设 → 关闭。
6. 以上皆否 → 开启。

> 注意 `set -e`：`[ -t 1 ]` 必须写在 `if` 条件或 `&&`/`||` 复合条件里，不能作为独立语句（否则非 TTY 时返回 1 会触发退出）。

**符号开关 `STYLE_UNICODE`**
1. `DOUGONG_ASCII=1` → 强制 ASCII。
2. `TERM` 为 `dumb` 或为空 → ASCII。
3. 取 locale：`${LC_ALL:-${LC_CTYPE:-${LANG:-}}}`（POSIX 优先级，空值视为未设），大小写不敏感匹配 `utf-8` / `utf8`（如 `zh_CN.UTF-8`、`en_US.utf8`、`C.UTF-8`）；不含则 → ASCII。
4. 仅当 `[ -t 1 ]` 为真，或 `DOUGONG_COLOR=always`（强制预览完整样式）→ Unicode；否则（非 TTY 管道/日志）→ ASCII。

**256 色开关 `STYLE_256`**：仅 `STYLE_COLOR=1` 时判断；`TERM` 含 `256color` 或 `COLORTERM` 为 `truecolor`/`24bit` → 1，否则 0。

### 2.2 能力矩阵

| 场景 | ANSI 颜色 | 符号 | 输出观感 |
|---|---|---|---|
| 真终端 UTF-8 默认（`TERM=xterm-256color`） | 256 色 | Unicode | 完整设计（推荐主路径） |
| 真终端 UTF-8（`TERM=xterm`/`linux`） | 16 色 | Unicode | 完整设计，色相随终端调色板 |
| 真终端 UTF-8 + `NO_COLOR=1` | 无 | Unicode（纯文本） | 无 ANSI；`✦ ◆ ▸ ✔ ⚠ ✘ ◇ ─` 仍清晰 |
| 真终端非 UTF-8（`LC_ALL=C` / 无 locale） | 16/256 色 | ASCII | 彩色 ASCII：`* == >> [ok] [!] [x] -` |
| `TERM=dumb` | 无 | ASCII | 纯 ASCII 文本 |
| 管道 / 重定向 / CI（stdout 非 TTY） | 无 | ASCII | 干净日志，无 ESC、无乱码符号 |
| 管道 + `DOUGONG_COLOR=always`（UTF-8 locale） | 16/256 色 | Unicode | 仅预览用；显式强制才出现 |
| 任意 + `DOUGONG_ASCII=1` | 按颜色规则 | ASCII | 终端字体缺字/对齐问题时的逃生口 |

**多行交互说明**：`curl … | sudo bash` 的 stdin 是管道，但 stdout 通常仍是终端，因此 `[ -t 1 ]` 正确命中“真终端彩色”；语言提示走 `/dev/tty` 的检测与 `read` 逻辑（`install.sh:72-79`）**完全不动**。banner 在语言选择提示之前输出，所以横幅副标题固定用中英双语一行，不依赖已选语言。

### 2.3 强制/调试开关推荐

- 推荐实现 `DOUGONG_COLOR`（`auto` 默认 / `always` / `never`）与 `DOUGONG_ASCII=1`，写入脚本顶部注释（不写入帮助文档/不改任何官方文档）。
- 它们只被样式探测读取，不参与任何校验、下载、退出码或交互逻辑；不需要 `sudo -E` 也有效（普通变量自动继承到 `bash install.sh`，仅当通过 `sudo` 重新执行时才需 `-E`，预览测试用 `env` 传即可）。
- 安全边界：`always` 不会打开 UTF-8 符号以外的任何能力；不会绕过 `NO_COLOR` 以外的检查（它本身就是显式覆盖）；`never` 永远关闭颜色；未设置时与旧版输出行为一致。
- 若 Gate 1 否决新增环境变量：删除这两个变量及对应 `case` 分支即可（`DOUGONG_COLOR` 按 `auto`、`DOUGONG_ASCII` 视为未设），其余设计不变。

---

## 3. 符号表与状态语义

### 3.1 符号/状态表

| 语义 | 角色 | Unicode | ASCII 退化 | 颜色令牌 | 中文示例 | English example |
|---|---|---|---|---|---|---|
| 品牌标记 | 横幅首行标记 | `✦` U+2726 | `*` | `C_BRAND` | `✦ 斗拱 Dougong` | `✦ 斗拱 Dougong` |
| 阶段 | 3 个真实阶段的标题 | `◆` U+25C6 | `==` | `C_BRAND`（符号+编号）/ `C_BOLD`（标题） | `◆ 1/3 获取安装包` | `◆ 1/3 Fetch package` |
| 步骤（进行中） | 查询/下载/校验等动作行 | `▸` U+25B8 | `>>`（与原 `>> ` 相同） | `C_BRAND`（仅符号） | `  ▸ 查询最新版本（GitHub Releases API）…` | `  ▸ Querying the latest release (GitHub Releases API)...` |
| 成功/通过 | 已完成的短结果 | `✔` U+2714 | `[ok]` | `C_OK`（短行整行；带值行仅符号+值粗体） | `  ✔ Sigstore 签名校验通过。` | `  ✔ Sigstore signature verified.` |
| 完成徽标 | 全篇唯一重色小高潮（仅短句 `完成。`） | `✔` U+2714 | `[ok]` | `C_DONE`（整行青绿粗体） | `  ✔ 完成。` | `  ✔ Done.` |
| 警告 | 注意/跳过签名校验 | `⚠` U+26A0 | `[!]` | `C_WARN`（仅符号；正文默认色） | `  ⚠ 警告：已按 DOUGONG_SKIP_SIGSTORE=1 跳过…` | `  ⚠ Warning: DOUGONG_SKIP_SIGSTORE=1 set — skipping…` |
| 错误 | 失败/中止 | `✘` U+2718 | `[x]` | `C_ERR`（仅符号；正文默认色） | `  ✘ 错误：请以 root 运行（sudo bash install.sh）` | `  ✘ Error: run as root (sudo bash install.sh)` |
| 提示 | 说明/收尾管理提示 | `◇` U+25C7 | `-` | `C_MUTED`（仅符号；正文默认色） | `  ◇ 提示：未能获取 cosign_checksums.txt…` | `  ◇ Note: cosign_checksums.txt unavailable…` |
| 重点值 | 版本号、二进制路径、unit 路径、URL | 无符号 | 无符号 | `C_BOLD`（仅值本身） | `  ▸ 最新版本：`**`v0.8.2`** | `  ▸ Latest version: `**`v0.8.2`** |
| 分隔线 | 横幅下方细线（固定 56 列） | `─` U+2500 × 56 | `-` × 56 | `C_MUTED` | `────────────────────────────────────────────────────────` | 同左 |
| 交互提示 | 语言选择（无符号，保留原文） | 无 | 无 | `C_BRAND`（仅“选择语言 / Select language:”标签） | `选择语言 / Select language: 1) 中文  2) English [1]: ` | 同左（提示本身恒双语） |

### 3.2 语义规则

- **冗余编码**：任何状态都同时具备“符号 + 文案关键词（错误/警告/提示/完成/通过）+ 颜色”；灰度终端、色盲用户、日志检索都成立。ASCII 模式下 `>>` 与原步骤前缀完全一致，便于旧日志 grep 习惯延续。
- **符号选型**：`✦`/`◆`/`▸`/`◇` 属同一几何细线家族（菱形/指针），契合“墨线斗拱”；`✘` 为本报告新增的错误符号（用户示例清单未列错误符号，选 U+2718 与 `✔` 同族）；不使用 emoji、不追加 VS16。`⚠`、`✔` 的 Unicode `Emoji_Presentation=No`，默认文本呈现；若某终端字体缺失或按双宽渲染（`◆ ◇ ▸ ─` 属 East Asian Ambiguous，个别 CJK 终端可能双宽），只会造成缩进轻微偏移，不影响内容，可设 `DOUGONG_ASCII=1` 或 `LC_ALL=C` 规避。
- **对齐**：Unicode 符号均为单列；阶段/正文/横幅的左栅格与右侧无边框设计保证即使是双宽歧义终端也不会出现错位边框或“破框”。

---

## 4. 安装脚本输出结构规范

### 4.1 总体规范

- 左对齐；无居中、无右边框、无整行背景；所有新增框架行宽度 ≤80 显示列（中文按 2 列、其余按 1 列计，本报告示例已用脚本实测）。
- 栅格：阶段标记在列 1、文字列 3；正文标记在列 3、正文列 5；`visit-urls` 连续行统一对齐列 5；工具原始输出保持列 1。
- 空行：每个阶段标题前有 1 个空行（`say_stage` 输出前导 `\n`），避免在横幅后/上一阶段后机械堆叠。
- 颜色见 §1、符号见 §3；下方示例展示 Unicode 形态，ASCII 形态只需按 §3 表替换符号与分隔线（颜色仍按同一函数/令牌）。

### 4.2 顶部品牌横幅（两种语言共用，先于语言选择输出）

Unicode（TTY/UTF-8）：

```
✦ 斗拱 Dougong
  服务器面板安装与升级  /  Server panel install & upgrade
────────────────────────────────────────────────────────
```

SGR 分解：第 1 行整行 `C_BRAND`（`✦` 与 `斗拱 Dougong`）；第 2 行 `C_MUTED`；第 3 行 56 个 `─`，`C_MUTED`。实测行宽：14 / **57** / 56 列。

ASCII（非 TTY / 非 UTF-8 / `TERM=dumb`）：

```
* 斗拱 Dougong
  服务器面板安装与升级  /  Server panel install & upgrade
--------------------------------------------------------
```

说明：横幅固定双语，因为打印时尚未询问语言（`DOUGONG_LANG` 未设且交互时）；若在非 UTF-8 且 `DOUGONG_LANG` 未设时中文按旧行为输出，仅符号/细线变 ASCII，不新增乱码风险（原有中文文案本就不变）。

### 4.3 语言选择

仍为 `install.sh:68-83` 的同一逻辑与提示文本，仅给标签上色；非交互（`DOUGONG_LANG` 已设或 `/dev/tty` 不可用）**不打印该提示**（与现状一致）。

彩色/纯文本输出（同一行，末尾带空格等待输入，不换行）：

```
选择语言 / Select language: 1) 中文  2) English [1]: 
```

- 彩色时：`选择语言 / Select language:` 用 `C_BRAND`，冒号后 ` 1) 中文  2) English [1]: ` 默认色；`printf '%s选择语言 / Select language:%s 1) 中文  2) English [1]: ' "$C_BRAND" "$C_RESET"`。
- 无颜色时拼接结果与原字面量逐字节相同。
- 选择 `1`/回车 → 后续全部中文；选择 `2`/`en`/`English` → 后续全部英文；中英示例见 §4.4–4.7。
- 提示后无额外符号；交互读取仍为 `IFS= read -r sel 2>/dev/null < /dev/tty || sel=1`，不改。

### 4.4 阶段 1/3 · 获取安装包（Fetch package）

**中文 · 远程最新版（TTY UTF-8 示例）**

```
◆ 1/3 获取安装包
  ▸ 查询最新版本（GitHub Releases API）…
  ▸ 最新版本：v0.8.2
  ▸ 下载 dougong-linux-amd64.tar.gz 与 sha256sums.txt …
  ▸ sha256 校验：
dougong-linux-amd64.tar.gz: OK
  ▸ 下载签名包：dougong-linux-amd64.tar.gz.sigstore.json …
  ▸ Sigstore 签名校验：
<cosign verify-blob 原始输出，列 1 原样>
  ✔ Sigstore 签名校验通过。
```

- 逐行说明：阶段标题 `◆` 朱红 + `1/3` 朱红 + 标题粗体；`▸` 朱红、正文默认；`最新版本：` 后 `v0.8.2` 粗体（`say_step_val`）；`sha256sum -c` 与 `cosign` 输出**不重排、不着色**；`Sigstore 签名校验通过。` 用 `say_ok`（`✔` 与整行短句青绿）。
- 指定版本时第 1-2 行替换为：`  ▸ 使用指定版本：`**`v0.8.2`**（`say_step_val "使用指定版本：" "Pinned version: " "$VER"`）。
- 设 `DOUGONG_SKIP_SIGSTORE=1` 时在阶段内先输出：

```
  ⚠ 警告：已按 DOUGONG_SKIP_SIGSTORE=1 跳过 Sigstore 签名校验（仍会校验 sha256）。
```

随后跳过签名包下载/cosign/验签，直接解包；`sha256 校验` 步骤保留。

- 缺 cosign 自动自愈时在“下载签名包”之后、`Sigstore 签名校验：` 之前插入：

```
  ▸ 未找到 cosign，自动从 cosign 官方 Release 下载安装（cosign-linux-amd64）…
  ◇ 提示：未能获取 cosign_checksums.txt，跳过对 cosign 二进制的 sha256 核验。
  ✔ 已自动安装 cosign 到 /usr/local/bin/cosign（后续升级直接复用）。
```

（写 `/usr/local/bin` 失败时 `◇ 提示：无法写入 /usr/local/bin，本次用临时 cosign 完成验签（下次运行会再次自动下载）。`；错误链均为 `✘ 错误：…`，其后的两行命令示例保持原 `msg` 原样输出含 5 空格缩进，见 §5.3 的调用点表。）

**中文 · 本地二进制模式**

```
◆ 1/3 获取安装包
  ▸ 使用本地二进制：./dougong-linux-amd64
  ◇ 提示：本地二进制模式不做 sha256 / Sigstore 校验（文件由你提供，请自行确认来源）。
```

（第二行 `./dougong-linux-amd64` 粗体；提示行为原长句，宽度 84 列 >80，允许终端折行，见 C1。）

**English · remote latest（TTY UTF-8）**

```
◆ 1/3 Fetch package
  ▸ Querying the latest release (GitHub Releases API)...
  ▸ Latest version: v0.8.2
  ▸ Downloading dougong-linux-amd64.tar.gz and sha256sums.txt...
  ▸ sha256 verification:
dougong-linux-amd64.tar.gz: OK
  ▸ Downloading signature bundle: dougong-linux-amd64.tar.gz.sigstore.json...
  ▸ Sigstore signature verification:
<cosign verify-blob raw output>
  ✔ Sigstore signature verified.
```

- Pinned：`  ▸ Pinned version: `**`v0.8.2`**；local：

```
◆ 1/3 Fetch package
  ▸ Using local binary: ./dougong-linux-amd64
  ◇ Note: local binary mode performs no sha256 / Sigstore verification (you supplied the file; trust it yourself).
```

- Skip 警告：`  ⚠ Warning: DOUGONG_SKIP_SIGSTORE=1 set — skipping Sigstore signature verification (sha256 is still checked).`（英文长行 113+ 列，原样保留、允许折行）。

### 4.5 阶段 2/3 · 安装二进制（Install binary）

**中文**

```
◆ 2/3 安装二进制
  ✔ 二进制已安装：/usr/local/bin/dougong
  ✔ 已写入 systemd unit：/etc/systemd/system/dougong.service
```

**English**

```
◆ 2/3 Install binary
  ✔ Binary installed: /usr/local/bin/dougong
  ✔ systemd unit written: /etc/systemd/system/dougong.service
```

- 二进制路径/unit 路径用 `C_BOLD` 加粗；`✔` 青绿、标签默认色（`say_ok_val`）。
- 升级（unit 已存在）时只出现“二进制已安装”一行——unit 行只在首次写入时输出（`install.sh:281-299` 逻辑不变）；数据目录 `mkdir/chmod 0700` 仍静默。
- 阶段标题位于 `install -m 0755 "$TMP/dougong" "$BIN.new"` 之前，unit 行仍在其原位（`/etc/systemd/system` 写入之后）。

### 4.6 阶段 3/3 · 启动与访问（Start & access）

**中文 · 现代路径（`dougong visit-urls` 成功；含绑定域名示例用 `example.com`）**

```
◆ 3/3 启动与访问
  ✔ 完成。
    面板已就绪，浏览器访问以下地址：
  ▸ http://203.0.113.10:39210/
```

绑定域名时 CLI 会在 URL 后附一行提示，重排缩进后：

```
  ✔ 完成。
    面板已就绪，浏览器访问以下地址：
  ▸ https://example.com/
    （已绑定域名，仅此地址可访问，IP 直连已被拦截）
```

末尾继续输出收尾提示：

```
  ◇ 升级=重复执行本脚本；服务管理=systemctl status/restart dougong。
```

**中文 · 旧回退路径（`visit-urls` 不可用）**

```
◆ 3/3 启动与访问
  ✔ 完成。浏览器访问以下地址完成初始化向导（默认随机高位端口）：
  ▸ http://203.0.113.10:39210/
  ◇ 升级=重复执行本脚本；服务管理=systemctl status/restart dougong。
```

（该长句用 `say_ok`：绿色 `✔` + 默认色正文，不改写/不拆分；实测宽 63 列。若连地址也解析不到，回退执行 `journalctl -u dougong -n 10 --no-pager` 的原始输出，保持列 1 原样。）

**English · 现代路径（注意：CLI 话术仍为中文，见 C4）**

```
◆ 3/3 Start & access
  ✔ Done.
    面板已就绪，浏览器访问以下地址：
  ▸ http://203.0.113.10:39210/
  ◇ Re-run this script to upgrade; manage with systemctl status/restart dougong.
```

**English · 旧回退路径**

```
◆ 3/3 Start & access
  ✔ Done. Open one of the addresses below to run the first-time wizard (random high port by default):
  ▸ http://203.0.113.10:39210/
  ◇ Re-run this script to upgrade; manage with systemctl status/restart dougong.
```

（英文回退句保留原长句 100+ 列、自然折行；英文收尾提示整行 80 列，恰好适配 80 列终端。）

**URL 展示规则**
- 原始 URL 文本一字不改、不截断、不拆行；`▸ ` 与加粗 SGR 只加在 URL 两侧；复制/点击得到原 URL。
- `visit-urls` 的每一行先去掉行首空白再统一重排：URL 行 → `  ▸ ` + 加粗 URL；其他非空行 → 4 空格 + 原文（标题、绑定域名提示均对齐到列 5）；空行不输出。
- URL 行的 `▸` 用 `C_BRAND`（不是红色）；URL 本身用 `C_BOLD`（默认前景粗体），避免红/绿状态色误导。
- 旧回退路径动态发现的 URL 用同一个 `say_url`，格式完全一致。

### 4.7 错误 / 警告 / 提示示例（中英）

```
  ✘ 错误：请以 root 运行（sudo bash install.sh）
  ✘ Error: run as root (sudo bash install.sh)
```

```
  ✘ 错误：版本号格式无效：bad（应为形如 v0.8.0 的 Release tag）。
  ✘ Error: invalid version "bad" (expected a release tag such as v0.8.0).
```

```
  ✘ 错误：sha256 校验失败，已中止安装（二进制未替换）。请确认下载源/镜像完整。
  ✘ Error: sha256 verification failed — install aborted (binary not replaced). Check the download source/mirror.
```

```
  ⚠ 警告：已按 DOUGONG_SKIP_SIGSTORE=1 跳过 Sigstore 签名校验（仍会校验 sha256）。
  ⚠ Warning: DOUGONG_SKIP_SIGSTORE=1 set — skipping Sigstore signature verification (sha256 is still checked).
```

```
  ◇ 提示：未能获取 cosign_checksums.txt，跳过对 cosign 二进制的 sha256 核验。
  ◇ Note: cosign_checksums.txt unavailable — skipping the sha256 check of the cosign binary.
```

- 所有错误都保留原 `错误：`/`Error: ` 开头与完整句（含命令、URL、`DOUGONG_SKIP_SIGSTORE=1`、颁发方等）；`✘` 只在行首加 2 空格 + 符号 + 1 空格。失败退出码仍为 `1`；`ensure_cosign` 失败时其后仍输出 `  ✘ 已中止安装（二进制未替换）。` / `  ✘ Install aborted (binary not replaced).`。
- `net_fail_hint` 首行变为 `  ✘ 无法访问 GitHub（国内服务器常见 RST）。三种解法：` / `  ✘ Cannot reach GitHub (mainland servers often get RST). Three ways out:`；其后的空行、3 组编号说明与 3 条命令示例**保持 `msg` 原样**（保留每行原有前导空格与命令字面量），避免改动错误指引中的命令文本。
- 发生错误时不会打印尚未到达的阶段标题（例如预检失败只输出横幅与错误，不出现 `◆ 1/3`；阶段 1 内失败不出现阶段 2/3）。

### 4.8 完整纯文本 / ASCII 退化示例（管道、`NO_COLOR` 在非 UTF-8、`TERM=dumb`）

```
* 斗拱 Dougong
  服务器面板安装与升级  /  Server panel install & upgrade
--------------------------------------------------------

== 1/3 获取安装包
  >> 最新版本：v0.8.2
  >> 下载 dougong-linux-amd64.tar.gz 与 sha256sums.txt …
  >> sha256 校验：
dougong-linux-amd64.tar.gz: OK
  >> 下载签名包：dougong-linux-amd64.tar.gz.sigstore.json …
  >> Sigstore 签名校验：
<cosign raw output>
  [ok] Sigstore 签名校验通过。

== 2/3 安装二进制
  [ok] 二进制已安装：/usr/local/bin/dougong
  [ok] 已写入 systemd unit：/etc/systemd/system/dougong.service

== 3/3 启动与访问
  [ok] 完成。
    面板已就绪，浏览器访问以下地址：
  >> http://203.0.113.10:39210/
  - 升级=重复执行本脚本；服务管理=systemctl status/restart dougong。
```

英文同构：`== 1/3 Fetch package`、`  [ok] Sigstore signature verified.`、`== 2/3 Install binary`、`  [ok] Done.`、`  - Re-run this script to upgrade; manage with systemctl status/restart dougong.`。管道输出无任何 `ESC` 字节。

---

## 5. 实现约定（可直接照做，逐行可审计）

### 5.1 插入位置（不改动任何现有逻辑行）

1. 在 `install.sh:61`（`BUNDLE=...`）之后、`# ── 0) 语言选择`（`:63`）之前，插入**样式探测 + 令牌/符号变量 + 样式函数定义 + `say_banner` 调用**（§5.2 整块）。`LANG_SEL` 块、`msg` 函数保持原位置不动；`pick` 在定义时不调用 `msg`，只在后续运行时调用（Bash 函数运行时解析，此时 `msg` 已定义）。
2. 在 `install.sh:73` 的 `printf '选择语言 / Select language: 1) 中文  2) English [1]: '` 处改为带 `%s` 的同一文案：`printf '%s选择语言 / Select language:%s 1) 中文  2) English [1]: ' "$C_BRAND" "$C_RESET"`（无色时逐字节等价；读取逻辑 `:74-79` 不动）。
3. 在 `:169`（`if [ "${1:-}" != "" ]; then`）之前插入 `say_stage "1/3" "获取安装包" "Fetch package"`。
4. 在 `:266`（`install -m 0755 "$TMP/dougong" "$BIN.new"`）之前插入 `say_stage "2/3" "安装二进制" "Install binary"`。
5. 在 `:302`（`systemctl daemon-reload`）之前插入 `say_stage "3/3" "启动与访问" "Start & access"`。
6. 各输出调用点按 §5.3 表替换函数；其余逻辑行（变量、curl、校验、解包、原子替换、unit heredoc、systemctl、journalctl 等）**一行不改**。

### 5.2 样式代码块（探测、令牌、函数；`set -euo pipefail` 安全）

```bash
# ── 终端输出样式（仅展示层；不改变功能、参数、退出码、校验逻辑）──────────────
# 颜色：auto 时仅 stdout 为 TTY、NO_COLOR 非空不成立、TERM 非 dumb/空 才启用。
# DOUGONG_COLOR=auto|always|never（always 仅预览/调试）；DOUGONG_ASCII=1 强制 ASCII 符号。
STYLE_COLOR=0
STYLE_UNICODE=0
STYLE_256=0
case "${DOUGONG_COLOR:-auto}" in
  never) ;;
  always) STYLE_COLOR=1 ;;
  *)
    if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
      case "${TERM:-dumb}" in
        dumb | "") ;;
        *) STYLE_COLOR=1 ;;
      esac
    fi
    ;;
esac
if [ "$STYLE_COLOR" = 1 ]; then
  case "${TERM:-}" in *256color*) STYLE_256=1 ;; esac
  case "${COLORTERM:-}" in truecolor | 24bit) STYLE_256=1 ;; esac
fi
_loc="${LC_ALL:-${LC_CTYPE:-${LANG:-}}}"
_loc_utf8=0
case "$_loc" in
  *[Uu][Tt][Ff]-8* | *[Uu][Tt][Ff]8*) _loc_utf8=1 ;;
esac
case "${TERM:-dumb}" in
  dumb | "") _term_dumb=1 ;;
  *) _term_dumb=0 ;;
esac
if [ "$_loc_utf8" = 1 ] && [ "$_term_dumb" = 0 ] && [ "${DOUGONG_ASCII:-0}" != 1 ]; then
  if [ -t 1 ] || [ "${DOUGONG_COLOR:-auto}" = always ]; then
    STYLE_UNICODE=1
  fi
fi

# 令牌：16 色默认；256 色在支持时自动启用；零背景色、零光标控制
C_RESET=''; C_BRAND=''; C_OK=''; C_WARN=''; C_ERR=''; C_MUTED=''; C_BOLD=''; C_DONE=''
if [ "$STYLE_COLOR" = 1 ]; then
  C_BOLD=$'\033[1m'
  C_RESET=$'\033[0m'
  if [ "$STYLE_256" = 1 ]; then
    C_BRAND=$'\033[1;38;5;166m'
    C_OK=$'\033[38;5;35m'
    C_WARN=$'\033[38;5;180m'
    C_ERR=$'\033[1;38;5;160m'
    C_MUTED=$'\033[38;5;245m'
    C_DONE=$'\033[1;38;5;35m'
  else
    C_BRAND=$'\033[1;31m'
    C_OK=$'\033[32m'
    C_WARN=$'\033[33m'
    C_ERR=$'\033[1;31m'
    C_MUTED=$'\033[90m'
    C_DONE=$'\033[1;32m'
  fi
fi
if [ "$STYLE_UNICODE" = 1 ]; then
  S_BRAND='✦'; S_STAGE='◆'; S_STEP='▸'; S_OK='✔'; S_WARN='⚠'; S_ERR='✘'; S_NOTE='◇'
  S_RULE='────────────────────────────────────────────────────────'
else
  S_BRAND='*'; S_STAGE='=='; S_STEP='>>'; S_OK='[ok]'; S_WARN='[!]'; S_ERR='[x]'; S_NOTE='-'
  S_RULE='--------------------------------------------------------'
fi

# pick <中文> <English> —— 复用 msg 的语言选择与缺参回退规则，只取文本（去掉换行）
pick() { printf '%s' "$(msg "${1:-}" "${2:-}")"; }

say_banner() {
  printf '%s%s 斗拱 Dougong%s\n' "$C_BRAND" "$S_BRAND" "$C_RESET"
  printf '%s  服务器面板安装与升级  /  Server panel install & upgrade%s\n' "$C_MUTED" "$C_RESET"
  printf '%s%s%s\n' "$C_MUTED" "$S_RULE" "$C_RESET"
}

say_stage() { # <序号 如 1/3> <中文标题> <English title>
  printf '\n%s%s%s %s%s%s %s%s%s\n' \
    "$C_BRAND" "$S_STAGE" "$C_RESET" \
    "$C_BRAND" "${1:-}" "$C_RESET" \
    "$C_BOLD" "$(pick "${2:-}" "${3:-}")" "$C_RESET"
}

say_step() { # <中文> <English>：进行中动作（▸ / >>）
  printf '  %s%s%s %s\n' "$C_BRAND" "$S_STEP" "$C_RESET" "$(pick "${1:-}" "${2:-}")"
}

say_step_val() { # <中文前缀> <English prefix> <重点值>
  printf '  %s%s%s %s%s%s%s\n' "$C_BRAND" "$S_STEP" "$C_RESET" \
    "$(pick "${1:-}" "${2:-}")" "$C_BOLD" "${3:-}" "$C_RESET"
}

say_ok() { # <中文> <English>：短成功结果整行青绿（含符号）
  printf '  %s%s %s%s\n' "$C_OK" "$S_OK" "$(pick "${1:-}" "${2:-}")" "$C_RESET"
}

say_ok_val() { # <中文标签> <English label> <重点值>：符号青绿、标签默认、值粗体
  printf '  %s%s%s %s%s%s%s\n' "$C_OK" "$S_OK" "$C_RESET" \
    "$(pick "${1:-}" "${2:-}")" "$C_BOLD" "${3:-}" "$C_RESET"
}

say_done() { # <中文> <English>：完成徽标（唯一整行重色的小高潮）
  printf '  %s%s %s%s\n' "$C_DONE" "$S_OK" "$(pick "${1:-}" "${2:-}")" "$C_RESET"
}

say_warn() { # <中文> <English>：琥珀符号，正文默认前景色
  printf '  %s%s%s %s\n' "$C_WARN" "$S_WARN" "$C_RESET" "$(pick "${1:-}" "${2:-}")"
}

say_err() { # <中文> <English>：红符号，正文默认前景色
  printf '  %s%s%s %s\n' "$C_ERR" "$S_ERR" "$C_RESET" "$(pick "${1:-}" "${2:-}")"
}

say_note() { # <中文> <English>：弱化提示符号，正文默认
  printf '  %s%s%s %s\n' "$C_MUTED" "$S_NOTE" "$C_RESET" "$(pick "${1:-}" "${2:-}")"
}

say_url() { # <URL>：单行地址醒目展示，URL 文本不拆分
  printf '  %s%s%s %s%s%s\n' "$C_BRAND" "$S_STEP" "$C_RESET" "$C_BOLD" "${1:-}" "$C_RESET"
}

say_visit() { # <visit-urls 原始多行文本>：去行首空白后统一对齐列 5；URL 行加 ▸ 与粗体
  local line body
  while IFS= read -r line; do
    body="${line#"${line%%[![:space:]]*}"}"
    case "$body" in
      http://* | https://*) say_url "$body" ;;
      "") ;;
      *) printf '    %s\n' "$body" ;;
    esac
  done <<< "${1:-}"
}

say_banner
```

**安全与审计要点**
- `set -e`：所有 `[ -t 1 ]`/`case` 测试都在 `if` 条件/`&&` 复合条件中，不会产生意外的非零退出；`while read` 在循环条件中 EOF 返回 1 属正常；所有函数末尾 `printf` 返回 0；`pick` 内的 `$(msg …)` 中 `printf` 返回 0。`say_visit` 用 here-string（Bash 内建），无管道、无子壳退出码问题。
- `set -u`：统一 `${1:-}`、`${2:-}`、`${3:-}`、`${TERM:-}`、`${NO_COLOR:-}` 等写法；`local line body` 仅用于函数局部；新增全局变量（`STYLE_*`、`C_*`、`S_*`、`_loc*`、`_term_dumb`、`pick`/`say_*` 函数名）已核对与现有变量/函数不重名（现有：`REPO/BIN/DATA_DIR/UNIT/MIRROR/GH_BASE/RAW_BASE/API_BASE/CURL_OPTS/SIGSTORE_ISSUER/PACKAGE/BUNDLE/LANG_SEL/sel/COSIGN_BIN/TMP/VER/VISIT/LISTEN/ADDR/SCHEME/HOST_PART/PORT/ip/msg/ensure_cosign/net_fail_hint`）。
- `set -o pipefail`：样式函数不含管道。
- `printf` 安全：格式串全部是源码字面量；所有动态文本与值经 `%s` 传入；不把 `$1`/`$VER`/`$VISIT` 等塞进格式串；不使用 `echo -e`、`$'…'` 仅用于静态 ANSI 常量；文案中出现 `%`、反斜杠、`-` 开头值都安全；不使用 `eval`。
- 文案不变：`msg` 原样保留；`pick` 只是 `msg` 的命令替换包装（去掉末尾换行），语言选择与英文缺参回退完全沿用 `msg`。步骤/成功/完成类调用仅把展示前缀 `>> ` 从字符串移到符号输出；`say_err`/`say_warn`/`say_note` 保留原文中的 `错误：/Error:`、`警告：/Warning:`、`提示：/Note:` 前缀不动。
- 无新外部命令：仅 Bash 内建 `printf`、`case`、`[`、`read`、参数展开、here-string；不调用 `tput`/`stty`/`tr`/`sed`/`awk`/`wc`/`seq` 等。原本仅用于给 `VISIT` 加缩进的 `sed`（`:310`）由 `say_visit` 内建实现替代，外部依赖只减不增。
- 固定宽度：`S_RULE` 为 56 个字符的源码字面量（Unicode 56 个 `─`，ASCII 56 个 `-`，实测 `${#S_RULE}` 均为 56），不做运行时宽度计算。
- 原始工具输出不改：`sha256sum -c`（`:228`）、`cosign verify-blob`（`:249-252`）、`journalctl`（`:325`）不进样式函数、不改管道/重定向，保持原退出码判定与原文输出。

### 5.3 现有输出调用点逐行映射表

规则：**只改函数名/去掉步骤前缀 `>> `；引号内的词句、标点、`$变量`、省略号 `…`、全角符号逐字保留**。

| 原行 | 原调用（zh / en 拼接） | 新调用 | 说明 |
|---|---|---|---|
| 73 | `printf '选择语言 / Select language: 1) 中文  2) English [1]: '` | `printf '%s选择语言 / Select language:%s 1) 中文  2) English [1]: ' "$C_BRAND" "$C_RESET"` | 无色时逐字节一致 |
| 93 | `msg "错误：请以 root 运行（sudo bash install.sh）" "Error: run as root (sudo bash install.sh)"` | `say_err …（同文）` | 文案不动 |
| 95 | `msg "错误：需要 systemd…" "Error: systemd required…"` | `say_err …` | |
| 119-120 | `msg "错误：未找到 cosign…" "Error: cosign not found…"` | `say_err …` | 保留 `$arch_raw`、URL、`DOUGONG_SKIP_SIGSTORE=1` |
| 126-127 | `msg ">> 未找到 cosign，自动…" ">> cosign not found — downloading…"` | `say_step "未找到 cosign…" "cosign not found — downloading…"` | 去掉 `>> ` |
| 129-130 | `msg "错误：cosign 自动下载失败…" …` | `say_err …` | |
| 131-134 | `msg "     curl -fsSL https://raw.githubusercontent.com/…" …` 两行 | **保持 `msg` 原样** | 命令示例字面量与 5 空格缩进不动 |
| 141-142 | `msg "错误：自动下载的 cosign 与官方校验清单…" …` | `say_err …` | |
| 146-147 | `msg "提示：未能获取 cosign_checksums.txt…" …` | `say_note …` | 保留 `提示：`/`Note:` |
| 151-152 | `msg "错误：自动下载的 cosign 无法运行…" …` | `say_err …` | |
| 157-158 | `msg ">> 已自动安装 cosign 到 /usr/local/bin/cosign…" …` | `say_ok "已自动安装 cosign 到 /usr/local/bin/cosign（后续升级直接复用）。" "cosign installed to /usr/local/bin/cosign (reused by later upgrades)."` | 去掉 `>> ` |
| 161-162 | `msg "提示：无法写入 /usr/local/bin，…" …` | `say_note …` | |
| 170 | `msg ">> 使用本地二进制：$1" ">> Using local binary: $1"` | `say_step_val "使用本地二进制：" "Using local binary: " "$1"` | `$1` 粗体 |
| 171-172 | `msg "提示：本地二进制模式不做…" "Note: local binary mode performs no…"` | `say_note …` | 长句原样 |
| 180-181 | `msg "警告：已按 DOUGONG_SKIP_SIGSTORE=1 跳过…" …` | `say_warn …` | 保留警告全文 |
| 186 | `msg "" ""` | **保持 `msg` 原样** | 空行 |
| 187-188 | `msg "无法访问 GitHub（国内服务器常见 RST）。三种解法：" …` | `say_err "无法访问 GitHub（国内服务器常见 RST）。三种解法：" "Cannot reach GitHub (mainland servers often get RST). Three ways out:"` | 行首加 `✘` |
| 189-200 | 3 组编号说明 + 3 条命令示例（7 次 `msg`） | **保持 `msg` 原样** | 含原前导空格/命令字面量 |
| 204 | `msg ">> 使用指定版本：$VER" ">> Pinned version: $VER"` | `say_step_val "使用指定版本：" "Pinned version: " "$VER"` | `$VER` 粗体 |
| 206 | `msg ">> 查询最新版本（GitHub Releases API）…" …` | `say_step "查询最新版本（GitHub Releases API）…" "Querying the latest release (GitHub Releases API)..."` | |
| 210 | `msg ">> 最新版本：$VER" ">> Latest version: $VER"` | `say_step_val "最新版本：" "Latest version: " "$VER"` | |
| 215-216 | `msg "错误：版本号格式无效：$VER…" …` | `say_err …` | 保留 `$VER` |
| 219 | `msg ">> 下载 $PACKAGE 与 sha256sums.txt …" …` | `say_step "下载 $PACKAGE 与 sha256sums.txt …" "Downloading $PACKAGE and sha256sums.txt..."` | 保留 `$PACKAGE` 插值 |
| 222 | `msg ">> sha256 校验：" ">> sha256 verification:"` | `say_step "sha256 校验：" "sha256 verification:"` | 后接原始输出 |
| 229-230 | `msg "错误：sha256 校验失败…" …` | `say_err …` | |
| 236 | `msg ">> 下载签名包：$BUNDLE …" ">> Downloading signature bundle: $BUNDLE..."` | `say_step "下载签名包：$BUNDLE …" "Downloading signature bundle: $BUNDLE..."` | |
| 238-239 | `msg "错误：下载签名包失败（$BUNDLE）。…" …` | `say_err …` | 保留 `$BUNDLE`、版本说明 |
| 245 | `msg "已中止安装（二进制未替换）。" "Install aborted (binary not replaced)."` | `say_err "已中止安装（二进制未替换）。" "Install aborted (binary not replaced)."` | 行首加 `✘` |
| 248 | `msg ">> Sigstore 签名校验：" ">> Sigstore signature verification:"` | `say_step "Sigstore 签名校验：" "Sigstore signature verification:"` | 后接 cosign 原始输出 |
| 253-254 | `msg "错误：Sigstore 签名校验失败…" …` | `say_err …` | |
| 257 | `msg ">> Sigstore 签名校验通过。" ">> Sigstore signature verified."` | `say_ok "Sigstore 签名校验通过。" "Sigstore signature verified."` | |
| 260 | `msg "错误：包内无 dougong-linux-amd64" "Error: dougong-linux-amd64 missing from the archive"` | `say_err …` | |
| 268 | `msg ">> 二进制已安装：$BIN" ">> Binary installed: $BIN"` | `say_ok_val "二进制已安装：" "Binary installed: " "$BIN"` | `$BIN` 粗体 |
| 298 | `msg ">> 已写入 systemd unit：$UNIT" ">> systemd unit written: $UNIT"` | `say_ok_val "已写入 systemd unit：" "systemd unit written: " "$UNIT"` | `$UNIT` 粗体 |
| 309 | `msg ">> 完成。" ">> Done."` | `say_done "完成。" "Done."` | 短句重色完成徽标 |
| 310 | `echo "$VISIT" \| sed 's/^/     /'` | `say_visit "$VISIT"` | 内建循环，重排缩进/标 URL |
| 312-313 | `msg ">> 完成。浏览器访问以下地址完成初始化向导（默认随机高位端口）：" ">> Done. Open one of the addresses below to run the first-time wizard (random high port by default):"` | `say_ok "完成。浏览器访问以下地址完成初始化向导（默认随机高位端口）：" "Done. Open one of the addresses below to run the first-time wizard (random high port by default):"` | 长句不改写；绿色 `✔` + 默认正文 |
| 320, 322 | `echo "     ${SCHEME}://${ip}:${PORT}/"` / `echo "     ${SCHEME}://${ADDR}/"` | `say_url "${SCHEME}://${ip}:${PORT}/"` / `say_url "${SCHEME}://${ADDR}/"` | 保留 `${SCHEME}` 等变量 |
| 325 | `journalctl -u dougong -n 10 --no-pager` | **保持原样** | 原始输出 |
| 328 | `msg ">> 升级=重复执行本脚本；服务管理=systemctl status/restart dougong。" ">> Re-run this script to upgrade; manage with systemctl status/restart dougong."` | `say_note "升级=重复执行本脚本；服务管理=systemctl status/restart dougong。" "Re-run this script to upgrade; manage with systemctl status/restart dougong."` | 去掉 `>> ` |

新增阶段调用（3 处，见 §5.1）：`say_stage "1/3" "获取安装包" "Fetch package"`、`say_stage "2/3" "安装二进制" "Install binary"`、`say_stage "3/3" "启动与访问" "Start & access"`。新增文案仅此 3 条与横幅副标题 `服务器面板安装与升级  /  Server panel install & upgrade`。

---

## 6. 必须保持不变的功能与字面量清单

### 6.1 测试/校验器读取的字面量（硬约束）

| 项 | 现值 / 位置 | 校验依据 | 实现要求 |
|---|---|---|---|
| `DOUGONG_SKIP_SIGSTORE=1` | 出现在 `install.sh` 的注释与消息中（`:14,119,129,133,134,151,180,238` 等） | `validate.mjs:1108`：`installSh.includes('DOUGONG_SKIP_SIGSTORE=1')`；`download-guide.test.mjs:130-137` 把 `install.sh` 中 `SKIP_ENV` 替换为 `OTHER` 验证校验失败 | 该完整字面量必须继续出现在 `install.sh`（消息/注释中均可，确保未被 SGR/换行拆分）；逻辑判断 `[ "${DOUGONG_SKIP_SIGSTORE:-}" = "1" ]`（`:179`）与 `!= "1"`（`:235`）不变 |
| `SIGSTORE_ISSUER` | `SIGSTORE_ISSUER="https://token.actions.githubusercontent.com"`（`:59`） | `constants.mjs:145`；`validate.mjs:1097-1103`（download-guide issuer 须等于该常量） | 逐字节不改；注释中颁发方字符串不改 |
| 签名身份模板 | `SIGSTORE_IDENTITY="https://github.com/$REPO/.github/workflows/release.yml@refs/tags/$VER"`（`:242`）；`REPO="xyztony999/dougong"`（`:26`） | `constants.mjs:143-144` 前缀 `https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/`；`SECURITY.md`/`download-guide.json` 与 release.yml 同步说明 | 不改模板、不改 `$REPO`、不改 `REPO` 值；不把身份串拆进不同 `printf` 参数中间插入 SGR |
| 禁止 64 位 hex 字面量 | `install.sh` 全文当前无匹配 | `validate.mjs:1144-1155` 对 `install.sh` 扫 `/\b[0-9a-fA-F]{64}\b/` | 实现时**不得**在注释/示例/颜色说明里写入任何 64 位 hex（6 位色值如 `#D9482B` 不受影响；更稳妥是脚本内只写 SGR 序列，不写长哈希示例） |
| installCommand 命令 | `curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh \| sudo bash`（`:8` 注释及消息 `:131` 等） | `validate.mjs:1019-1024`（README 与 download-guide 一致性；fixture 同串） | 不改 URL/参数；不改错误指引里的两条逃生命令 |
| 帮助门禁 | Go `helpgen check` + `node scripts/help/cli.mjs verify` + `node --test scripts/help/__tests__/` | `Makefile:62-65` `make help-check` | 改完 `install.sh` 后重跑并须 43/43 通过 |

### 6.2 功能、参数、环境变量、退出码不变

- `set -euo pipefail` 保留在脚本开头；`#!/usr/bin/env bash` 保留。
- 环境变量语义不变：`DOUGONG_LANG`（`zh|en`，交互经 `/dev/tty`，非交互默认 `zh`）、`DOUGONG_MIRROR`（三源前缀拼接）、`DOUGONG_VERSION`（跳过 API 查询）、`DOUGONG_SKIP_SIGSTORE=1`（仅严格等于 `1` 跳过验签，sha256 始终校验）。新增 `DOUGONG_COLOR`/`DOUGONG_ASCII`（如批准）仅样式层，不参与任何行为分支。
- 参数：`$1` 本地二进制模式路径、复制/替换/提示语义不变；无参数时走 GitHub Releases。
- 退出码：成功 0；预检/版本格式/sha256/签名包/验签/cosign 自愈失败/包内文件缺失等仍 `exit 1`；`ensure_cosign` 仍返回 1 由调用方 `exit 1`。
- 下载与校验不变：`GH_BASE`/`RAW_BASE`/`API_BASE` 与镜像拼接（`:40-48`）、`CURL_OPTS`（`:53`）、版本查询命令链（`:207-208`）、版本正则 `^v[0-9][0-9A-Za-z._+-]*$`（`:214`）、`$PACKAGE`/`$BUNDLE`、下载 URL、`sha256sum -c sha256sums.txt --ignore-missing` 与 `(cd "$TMP" && …)` 子壳、`tar -xzf`、`mv` 原子替换、`install -m 0755`。
- cosign 自愈不变：`ensure_cosign` 全部逻辑（检测 `command -v cosign`、`uname -m` 架构映射 amd64/arm64、下载 cosign 官方 Release、`cosign_checksums.txt` 校验、`chmod 0755`、`version` 冒烟、安装 `/usr/local/bin/cosign` 或临时路径）、`verify-blob` 参数（`--bundle`、`--certificate-identity`、`--certificate-oidc-issuer`）不变。
- 数据目录与 unit：`DATA_DIR="/var/lib/dougong"`、`mkdir -p`、`chmod 0700`；首次写 `/etc/systemd/system/dougong.service` heredoc 全文不变（含无沙箱指令注释），已存在不覆盖。
- 启动与访问：`systemctl daemon-reload`、`systemctl enable dougong >/dev/null`、`systemctl restart dougong`、`sleep 1`、`dougong visit-urls -config /var/lib/dougong/dougong.json` 成功/回退判定、`journalctl` 解析 `addr=/tls=` 的 grep/sed 链、`hostname -I` 枚举、`trap 'rm -rf "$TMP"' EXIT`。
- 交互读取：语言选择仍只在 `/dev/tty` 可打开时提示，`IFS= read -r sel 2>/dev/null < /dev/tty || sel=1`，不回退到 stdin（`curl | bash` 管道安全）。

### 6.3 关键提示与错误文本（逐字保留；仅允许行首加符号/前缀替换）

必须逐字保留（含标点、全角字符、`…`、`——`、`/`、引号与 `$变量` 插值）：
- 错误：`:93` root、`:95` systemd、`:119-120` cosign 架构、`:129-130` cosign 下载失败、`:141-142` cosign 校验清单不符、`:151-152` cosign 无法运行、`:215-216` 版本格式、`:229-230` sha256 失败、`:238-239` 签名包下载失败、`:253-254` Sigstore 失败、`:260` 包内缺二进制、`:245` `已中止安装（二进制未替换）。`/`Install aborted (binary not replaced).`。
- 警告：`:180-181` `DOUGONG_SKIP_SIGSTORE=1` 跳过提示。
- 提示：`:146-147`、`:161-162`、`:171-172`。
- 网络失败指引：`:187` 首行 + `:189-200` 三条解法的命令与说明（其中 `DOUGONG_MIRROR=https://ghproxy.com`、`DOUGONG_VERSION=v0.1.2`、`bash install.sh ./dougong-linux-amd64` 等示例串原样）。
- 进度/结果：`:126-127`、`:157-158`、`:204`、`:206`、`:210`、`:219`、`:222`、`:236`、`:248`、`:257`、`:268`、`:298`、`:309`、`:312-313`。
- 收尾：`:328` `升级=重复执行本脚本；服务管理=systemctl status/restart dougong。` / `Re-run this script to upgrade; manage with systemctl status/restart dougong.`。
- 头部注释中的用法/卸载命令（`:1-23`）保持原样；可在其后追加风格开关注释（不得改命令、不得引入 64 位 hex）。

---

## 7. 验收清单

### 7.1 设计阶段已执行（本次）

| 检查 | 命令 | 结果 |
|---|---|---|
| 现有脚本语法基线 | `bash -n install.sh` | `bash -n OK`（GNU bash 5.3.20） |
| 帮助门禁基线 | `make help-check` | `# tests 43 / # pass 43 / # fail 0` |
| 设计片段语法/管道降级/强制开关 | 将 §5.2 片段 + 示例调用经 stdin 传给 `bash`（含 `set -euo pipefail`） | 通过；非 TTY 输出无 ESC（ASCII `* == >> [ok] [!] [x] -`）；`DOUGONG_COLOR=always` 分别得到 256/16 色 ESC 与 Unicode/ASCII 组合；`${#S_RULE}=56`；`say_visit` 输出对齐列 5 |
| 新增框架显示宽度 | Node 内联脚本按 CJK=2、其余=1 测量 | 横幅 14/57/56；阶段 16/19；下载步骤 55；签名包步骤 58；URL 行 30；回访标题 36；收尾提示中文 68、英文 **80**；现有长文案实测 84/113/63/100/204 列（保留不改） |

> 以上是对**设计片段与基线**的验证；`install.sh` 尚未改动，未执行修改后的全流程/真终端渲染。

### 7.2 实现后必须通过的验收（Gate 2 执行）

1. **语法与帮助门禁**
   - [ ] `bash -n install.sh` 通过。
   - [ ] `make help-check` 通过（43/43；含 Go helpgen check、`node scripts/help/cli.mjs verify`、`node --test scripts/help/__tests__/`）。
   - [ ] `grep -n 'DOUGONG_SKIP_SIGSTORE=1' install.sh` 仍命中（消息与注释完整未被拆分）；`grep -n 'https://token.actions.githubusercontent.com' install.sh` 含 `:59` 原行；身份模板行 `SIGSTORE_IDENTITY="https://github.com/$REPO/.github/workflows/release.yml@refs/tags/$VER"` 原样。
   - [ ] `grep -nE '\b[0-9a-fA-F]{64}\b' install.sh` 无输出（无 64 位 hex 字面量）。
2. **diff 仅展示层变化**
   - [ ] `git diff -- install.sh` 逐段核对：无 curl/校验/解包/替换/unit/systemctl/读取方式逻辑改动；仅新增样式块、3 个 `say_stage`、调用点函数替换、提示 printf 标签上色；所有既有消息词汇逐字对照 §5.3/§6.3。
   - [ ] 无新外部命令（检查新增行只含 `printf`/`case`/`[`/`read`/参数展开/内建）。
3. **中文 / 英文路径**
   - [ ] `DOUGONG_LANG=zh` 与 `DOUGONG_LANG=en` 在非交互环境各跑一遍完整输出（可用本地二进制模式或模拟）：所有既有行均有输出，语言正确，无缺行/重复行/乱码。
   - [ ] 交互路径：真终端运行仍出现原提示文本（带色时仅标签着色），`2`/回车等输入映射不变；`curl | bash` 场景 stdin 管道不被 `read`（仍经 `/dev/tty`）。
4. **颜色与降级（真终端/伪终端）**
   - [ ] 真终端 UTF-8 + `TERM=xterm-256color`：256 色 SGR 生效（`166/35/180/160/245`），符号为 `✦ ◆ ▸ ✔ ⚠ ✘ ◇ ─`，无整行背景。
   - [ ] 真终端 UTF-8 + `TERM=xterm`：16 色 SGR 生效（`1;31/32/33/90/1;32`），无 256 序列。
   - [ ] `TERM=dumb`：无 ANSI、全 ASCII 符号与 `--` 细线。
   - [ ] `NO_COLOR=1`：无 ANSI；TTY+UTF-8 下 Unicode 符号保留（若 Gate 1 裁决 NO_COLOR 也强制 ASCII，则相应调整并复验）。
   - [ ] 非 UTF-8（`LC_ALL=C`）：ASCII 符号；TTY 下颜色规则仍生效（彩色 ASCII）。
   - [ ] 非 TTY：`bash install.sh > /tmp/out.txt 2>&1`（或伪终端外管道）后 `grep -P '\x1b' /tmp/out.txt` 无命中；输出为干净可读文本（无 `^[`、无 `M-b` 乱码符号）。注意这是测试产物在 /tmp，不进仓库。
   - [ ] 可选开关：`DOUGONG_COLOR=always` 可预览完整彩色（非 TTY 亦可）；`DOUGONG_COLOR=never` 强制无色；`DOUGONG_ASCII=1` 强制 ASCII；未设置时行为不变；开关不影响退出码与任何功能。
5. **错误与安全路径功能不回归**
   - [ ] 非 root → `✘ 错误：请以 root 运行（sudo bash install.sh）`，退出码 1。
   - [ ] 无 systemd → 原错误文案 + `✘`，退出码 1。
   - [ ] 无效版本（如 `DOUGONG_VERSION=bad`）→ 原错误文案 + `✘`，退出码 1。
   - [ ] `DOUGONG_SKIP_SIGSTORE=1` → `⚠ 警告：…` + 跳过验签、sha256 仍校验、后续安装成功；不设时缺 cosign 仍走自愈、失败仍 fail-closed 并保留两条逃生命令示例。
   - [ ] sha256 失败 / 签名包下载失败 / Sigstore 验签失败 / 包内缺二进制：文案逐字对照 §6.3，退出码 1，二进制未替换。
6. **版面与内容**
   - [ ] 新增框架行显示宽度 ≤80 列（按 CJK=2 复核）；`S_RULE` 长度 56；长文案允许折行且无右侧边框错位。
   - [ ] 最终访问地址：URL 原文完整可点击/复制（含 `http://`/`https://`、端口、entry path、绑定域名提示行）；无 ANSI 插入 URL 中间；旧回退路径同样展示。
   - [ ] 无 emoji；ASCII 模式无任何非 ASCII 符号（中文/既有文案除外）。
7. **合规与范围**
   - [ ] 仓库/报告/示例中无真实服务器主机名、IP、域名、账号口令；示例仅用 `203.0.113.10`、`example.com`、标准脚本路径。
   - [ ] 仅修改 `install.sh` + 设计/门控报告（`profiles/dougong-panel/workspace/…`）；未改 Go/Vue/官网/帮助数据/版本号；未提交、未发版（等待用户明确指示）。
8. **未运行项声明**：真 Linux 服务器上的 root/systemd 安装全流程、真实终端 16/256 色观感、`curl | sudo bash` 交互实测需在实现后的 Gate 2 环境执行；本设计阶段未执行上述项，也未提前宣称通过。

## 9. 实施裁决补记（2026-12-26 主会话，WARN 继续并记录）

> 本节追加于 Gate 2 之后，不改动上文原始设计与检查行号；用于记录 Gate 1/2 WARN 项中与实现口径有关的裁决，后续维护以本节与 `install.sh` 为准。

| 项 | 裁决 | 依据 |
|----|------|------|
| W-03 非 UTF-8 环境颜色 | 实现采用更保守口径：locale 非 UTF-8 时**同时禁用颜色与 Unicode 符号**，输出无 ANSI 的 ASCII 退化文本（不采用上文 §2.2 彩色 ASCII）；符号形态与颜色都受 UTF-8 约束 | 对齐 D0 §2 用户选择「非 UTF-8 自动退化为无 ANSI 纯文本」与 §4 约束；Gate 2 实跑 `LC_ALL=C` 无 ANSI |
| W-04 `NO_COLOR` 与 `DOUGONG_COLOR=always` | `NO_COLOR` 非空、`TERM=dumb`、非 UTF-8 始终优先禁用颜色；`DOUGONG_COLOR=always` 仅用于 UTF-8 且非 dumb、非 NO_COLOR 的调试预览 | 标准 `NO_COLOR` 语义优先；Gate 2 G2-05 实跑确认 |
| W-01 新增仅展示层环境变量 | 保留 `DOUGONG_COLOR=auto\|always\|never` 与 `DOUGONG_ASCII=1` 作为仅展示层可选开关（默认 `auto` 行为不变，不参与功能/退出码/校验）；既有环境变量语义未改；若后续要求严格零新增变量，按设计 §2.3 回退方案删除即可 | Gate 1 W-01 / Gate 2 W-01；默认路径与非 TTY 降级不依赖这两个变量 |
| 宽度与排版（W-07/W-08） | 新增框架行实测均 ≤80 列（横幅 14/57/56、阶段 ≤19、步骤 zh 最大 58 / en 最大 77、收尾 zh 68）；既有长句按 D0「保留原文/不改文案」不缩短；英文收尾 80 列且 `◇` 单宽按终端计算（双宽终端折行属外观小节） | Gate 2 G2-08；主会话渲染核对 |
| 设计引用精度（W-05/W-06/W-09/W-10） | 实现按 `install.sh` 原句逐字搬迁，不依赖设计报告中的截断缩写或旧行号；宽度/ANSI 验收以实跑与 Gate 2 报告为准 | Gate 2 G2-04（184 条字面量逐项核对）与 G2-08 |

**主会话复核（2026-12-26）**：`bash -n install.sh` 通过、`git diff --check -- install.sh` 通过、`node --test scripts/help/__tests__/download-guide.test.mjs` 6/6、`make help-check` 43/43；隔离目录 + PATH stub 实跑本地安装路径 7 组环境均 `rc=0`（`zh-color` 256 色 13 行含 ESC；`en-color16` 16 色 12 行含 ESC；`zh-plain` / `no-color` / `term-dumb` / `non-utf8` 0 ESC；`ascii` 有颜色且为 ASCII 符号），彩色输出已转 HTML 预览核对（`E:\Temp\dg-v083\shots\install-preview.png`）。
