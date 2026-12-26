# Gate 1 设计核对报告：install.sh 终端输出视觉改版（v0.8.2 增量，2026-12-26）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-26 |
| 模块 | panel-core（`install.sh` 终端输出视觉改版） |
| 核对角色 | 设计门控检查员（只读；未修改 `install.sh` 与设计报告，仅写本报告） |
| 输入 | D0：`profiles/dougong-panel/workspace/00-architecture/d0-clarification-install-visual-2026-12-26.md`；设计报告：`profiles/dougong-panel/workspace/05-reports/design-install-visual-2026-12-26.md`；现有脚本：`install.sh`（仓库根，328 行）；帮助测试/校验器：`scripts/help/lib/validate.mjs`、`scripts/help/lib/constants.mjs`、`scripts/help/__tests__/download-guide.test.mjs`、`Makefile` |
| 门控结论 | **WARN（通过，不阻断）**：无阻断缺陷；存在若干建议项（W-01 ~ W-10），见各检查项与第 3 节 |

---

## 0. 已执行核对与基线证据

所有命令均在 `D:/Project/dougong-panel`（Git Bash / GNU bash 5.3.20）执行：

| 执行项 | 命令 | 结果 |
|---|---|---|
| 现有脚本语法基线 | `bash -n install.sh` | `bash -n OK`；`bash --version` 首行 `GNU bash, version 5.3.20(1)-release (x86_64-pc-cygwin)`（与设计报告 :42 一致） |
| 帮助门禁基线 | `make help-check` | 退出码 `0`；`helpgen: ok (389 error codes, 20 families)`；`help: verify ok (29 docs, 389 error codes, 46 releases)`；`# tests 43 / # pass 43 / # fail 0`（与设计报告 :43、:722 一致） |
| 字面量检查 | `grep -n 'DOUGONG_SKIP_SIGSTORE=1' install.sh`、`grep -n 'https://token.actions.githubusercontent.com' install.sh`、`grep -n 'SIGSTORE_IDENTITY=' install.sh` | 分别命中 `install.sh:14,103,119,129,133,134,151,180,238` 等；issuer 在 `install.sh:59`；identity 模板在 `install.sh:242`（与设计报告 :683-685 一致） |
| 64 位 hex 扫描 | `grep -nE '\b[0-9a-fA-F]{64}\b' install.sh` | 无命中（与设计报告 :686 一致） |
| 工作区范围 | `git diff --stat -- install.sh`；`git status --porcelain` | `install.sh` diff 为空；仅见 `M profiles/dougong-panel/doc-center.json` 与两份未跟踪报告 `00-architecture/d0-...md`、`05-reports/design-...md` |
| 设计样式块实跑 | 从设计报告 :481-613 抽取代码块到 `/tmp/style-harness.sh`，补 `set -euo pipefail` 与 `msg()` 后按 8 组环境组合运行 | 全部 `rc=0`；结果见 G1-02；验证了非 TTY 降级、`DOUGONG_COLOR=always/never`、256/16 色、`TERM=dumb`、`LC_ALL=C`、`DOUGONG_ASCII=1`、`NO_COLOR=1` 与 `always` 的覆盖关系，以及 `%`/反斜杠字面量安全 |
| 版面宽度测量 | Node 内联脚本按 CJK=2、其余=1 测量设计示例与 `install.sh` 现有消息 | 结果见 G1-05；新增框架最大 80 列；发现设计报告部分既有文案测量值偏大 3 列（见 W-07） |
| 无色提示等价性 | `orig='选择语言 / Select language: 1) 中文  2) English [1]: '` 与 `printf '%s选择语言 / Select language:%s 1) 中文  2) English [1]: ' '' ''` 比较 | `prompt no-color byte-identical: YES` |
| 禁止模式扫描 | 对抽出的样式块 `grep -nE 'tput|figlet|lolcat|python|awk|sed|wc |seq|stty|locale|echo -e|38;2|48;5|…|eval'` | `no forbidden patterns`（详见 G1-04） |

**未运行项（如实声明）**：
- 真实 PTY 下自动着色路径（`[ -t 1 ]` 为真的 `TERM/NO_COLOR` 组合）本机无法运行：`command -v script` 无输出；`winpty bash -c 'if [ -t 1 ]; then echo TTY; else echo NOTTY; fi'` 报 `stdin is not a tty`。该路径已由代码静态核对 + 强制开关等价路径验证，按设计报告 §7.2 第 8 条留待 Gate 2 真终端复验。
- 真实 Linux root/systemd 安装全流程、`curl | sudo bash` 交互实测、真终端 16/256 色观感未运行（`install.sh` 尚未实现改动，本机为 Windows；设计报告 :762 已同样声明）。
- 改动后的 `bash -n` / `make help-check` / diff 核对属于实现后 Gate 2，本阶段仅验证基线。

---

## 1. 检查项汇总

| 编号 | 检查项 | 结果 | 摘要 |
|---|---|---|---|
| G1-01 | 需求符合度（克制彩色+符号、用户已拍板项、范围） | **WARN** | 方向与用户拍板一致；新增 `DOUGONG_COLOR`/`DOUGONG_ASCII` 超出“环境变量不变”字面约束（W-01）；`✔ ⚠ ✘` 为可 emoji 呈现码位需 Gate 2 复验（W-02） |
| G1-02 | 配色/符号与终端能力降级策略完整可执行 | **WARN** | 16/256 色、符号表、ASCII 退化与探测规则完整，实跑通过；非 UTF-8 下仍启色与 D0 §2 字面有歧义（W-03）；`always` 覆盖 `NO_COLOR` 需明示（W-04） |
| G1-03 | 功能/安全流程与双语提示保真约束明确 | **WARN** | §5.3/§6 覆盖完整、保真约束明确；个别映射单元格用省略号缩写原文且行号有 1 处偏差（W-05、W-06） |
| G1-04 | 不引入外部命令、保持可审计 | **PASS** | 仅 Bash 内建；`say_visit` 以循环替代 `sed`；无 eval/混淆/真彩色/背景色；外部依赖只减不增 |
| G1-05 | 排版与格式串/转义安全（`printf %s`、80 列、中英文示例） | **WARN** | 格式串全 `%s`，实跑 `%`/`\` 安全；新增框架 ≤80 列；既有长文案测量值有偏差（W-07）；英文收尾恰好 80 列零余量（W-08） |
| G1-06 | 与现有帮助脚本测试约束一致 | **PASS** | 字面量、issuer/identity、64 位 hex、installCommand、`make help-check` 均覆盖并实跑通过；仅引用说明可更精确（见 G1-06 说明） |
| G1-07 | 范围纪律（不碰 Go/Vue、不版本号/发版、无真实服务器配置信息） | **PASS** | 工作区无 Go/Vue/版本/发版改动；文档仅用 `example.com`/`203.0.113.10` 与公开 URL；注：`doc-center.json` 有生成器元数据改动，提交时注意隔离 |
| G1-08 | 验收清单可执行 | **WARN** | 清单完整可执行；建议补宽度复核命令、可移植 ESC 检测、Gate 2 运行环境说明与 ASCII 细线措辞修正（W-09、W-10） |

---

## 2. 逐项核对

### G1-01 需求符合度（克制彩色+符号、用户已拍板项、范围）— WARN

**符合项（证据）**
- 用户拍板的输出风格“克制彩色 + 符号”见 D0 :23；设计要求见 D0 :43-48。设计报告 :99-122（品牌色板仅 16/256 色、零背景色、零 24-bit）、:178-196（符号表、ASCII 退化、无 emoji 承诺）、:200-207（左对齐栅格、真实阶段编号）与 D0 一致。
- 用户拍板的执行方式/阶段（D0 :22、:24）与设计报告 :7（只写报告、未改 `install.sh`）、:10（待 Gate 1 后实施）一致；设计计划仅改 `install.sh` 与报告（:469-476、:759-762）。
- 设计方案新增“3 个阶段标题 + 横幅副标题 + 用符号接管 `>> ` 前缀”（:39、:673），均在 D0 §3“范围内：配色、符号/分隔线、层级与对齐”之内；现有文案词句不被改写（:628、:704-710），符合 D0 :35。
- 颜色语义与斗拱主题色一致：设计 :103-112 引用的 `--dg-run/--dg-warn/--dg-stop/--dg-text-3` 取值与 `profiles/dougong-panel/workspace/02-detailed/interaction/visual-theme-reskin-2026-12-19.md:47-51,68-72,89-92` 一致。

**建议项**
- **W-01（新增环境变量超出字面非目标，建议二选一并记录）**：D0 :34 非目标写“不改变安装/升级行为、参数、环境变量、退出码”。设计报告 :52（C2/C3）推荐新增两个仅样式层环境变量 `DOUGONG_COLOR=auto|always|never`、`DOUGONG_ASCII=1`，并在 :483-487、:512 使用。虽然默认 `auto`/未设置时行为与旧版等价（本次实跑 CASE A/G 验证：非 TTY 默认 `COLOR=0 UNICODE=0 C256=0`、无 ESC），且设计报告 :52、:170 已给出“删除这两个开关、其余设计不变”的回退方案，但新增变量本身需用户确认。**建议**：要么在实施前删除这两个开关（核心设计不依赖它们），要么在 D0/设计报告明确记录“现有环境变量语义不变、仅新增可选展示开关”的用户确认。
- **W-02（`✔ ⚠ ✘` 的可 emoji 呈现风险，建议 Gate 2 真终端确认）**：D0 :39 要求“不使用 emoji”。设计报告 :195 已说明 `✔`(U+2714)、`⚠`(U+26A0)、`✘`(U+2718) 为 `Emoji_Presentation=No` 且不追加 VS16，属文本呈现而非 emoji；但三者仍属 Unicode Emoji 列表码位，个别终端/字体可能回退为彩色 emoji 并改变字宽。**建议**：Gate 2 在目标终端核对；若出现 emoji 字形，可改用非 Emoji 码位（如 `✓` U+2713、`×` U+00D7）或依赖已设计的 `DOUGONG_ASCII=1`/`LC_ALL=C` 退化。非阻断。

### G1-02 配色/符号与终端能力降级策略是否完整可执行 — WARN

**符合项（证据）**
- 色板令牌表（设计 :103-122）：仅 SGR 16 色（`31/32/33/90/1;32` 等）与 256 色（`38;5;166/35/180/160/245`），无 `38;2` 真彩色、无背景色（`40-47`/`100-107`/`48;5`）、无 4m/3m/5m/6m、无清行/`\r`/OSC 8；与 D0 :43 一致。
- 探测规则（设计 :130-148）：颜色优先级 `DOUGONG_COLOR` → `NO_COLOR`（非空）→ `[ -t 1 ]` → `TERM` 非 dumb/空；符号按 `LC_ALL/LC_CTYPE/LANG` 是否含 UTF-8/utf8、TERM、TTY 判定；256 色按 `TERM` 含 `256color` 或 `COLORTERM` 真彩标记启用；规则明确且只用内建（:130）。
- 能力矩阵（设计 :152-161）覆盖真终端 256/16 色、`NO_COLOR`、非 UTF-8、`TERM=dumb`、管道/CI、`always` 预览、`DOUGONG_ASCII=1`；符号表（:178-190）为每个符号给出 ASCII 退化（`* == >> [ok] [!] [x] -`，细线 56 个 `-`，见 :544）且声明“符号 + 文案 + 颜色”三重冗余（:194）。
- **实跑验证（`/tmp/style-harness.sh`，`set -euo pipefail`，全部 rc=0）**：
  - 非 TTY 管道默认（UTF-8 zh）：`STATE COLOR=0 UNICODE=0 C256=0 RULE=56`；输出全 ASCII 符号、无 ESC（`ESC count: 0`），见 CASE A。
  - `DOUGONG_COLOR=always` + `TERM=xterm-256color` + UTF-8（en）：`COLOR=1 UNICODE=1 C256=1`，输出含 `\033[1;38;5;166m`/`\033[38;5;35m`/`\033[38;5;180m`/`\033[1;38;5;160m`/`\033[38;5;245m` 与 Unicode 符号（CASE B）。
  - `TERM=xterm`（UTF-8）：`C256=0`，16 色 `1;31/90/...`（CASE C）。
  - `TERM=dumb` + `always`：`UNICODE=0`、ASCII（CASE D）；`LC_ALL=C` + `always`：`UNICODE=0`、ASCII（CASE E）；`DOUGONG_ASCII=1`：`UNICODE=0`、256 色保留（CASE F）；`DOUGONG_COLOR=never`：`COLOR=0`、ASCII（CASE G）。
  - `set -e` 安全：`[ -t 1 ]` 均在 `if` 条件/复合条件内（设计 :491、:513）；实跑覆盖空输入/多行输入/含空格输入 `say_visit`，无意外退出。
- D0 :44 的“仅 TTY + 非 NO_COLOR + TERM 非 dumb 启用颜色；按 locale 决定符号形态”在默认 `auto` 路径完整落实。

**建议项**
- **W-03（非 UTF-8 是否应同时关色，与 D0 表述有歧义，建议明确裁决）**：D0 :23 把“非 UTF-8”与“管道 / 日志 / `NO_COLOR`”并列为“自动退化为无 ANSI 纯文本”；D0 :44 又只把颜色条件定为 TTY/`NO_COLOR`/`TERM`，locale 仅决定符号形态。设计报告 :51、:157 选择“TTY 非 UTF-8 = 彩色 ASCII”。两种读法都说得通，但若按 D0 :23 字面理解，非 UTF-8 不应有 ANSI。**建议**：实施前请用户确认，或按更保守读法在 `STYLE_COLOR` 判定中要求 `_loc_utf8=1`（仅一行条件）；同时注意设计报告 :51 “把 Unicode 门槛改为同时要求 `STYLE_COLOR=1`”会把 `DOUGONG_COLOR=never` 与 ASCII 耦合，若采用该方向，应改为直接按 `NO_COLOR`/locale 判定，而非复用 `STYLE_COLOR`。
- **W-04（`DOUGONG_COLOR=always` 覆盖 `NO_COLOR`/非 TTY 需明确为调试例外）**：设计 :487-490 使 `always` 优先于 `NO_COLOR` 与 TTY 判定；实跑 CASE H（`DOUGONG_COLOR=always NO_COLOR=1`）确认仍输出 ANSI。设计报告 :134、:169 已标注“仅预览/调试/显式覆盖”，默认 `auto` 路径符合 no-color.org；但 Gate 2 验收列表（:745）只写 `NO_COLOR=1`，未写 `NO_COLOR=1 DOUGONG_COLOR=always` 的预期。**建议**：若保留该开关，在脚本头部注释（设计 :483）与验收清单明确“`always` 仅调试，会覆盖 `NO_COLOR`/管道判定”；或者让 `NO_COLOR` 的优先级高于 `always`。若按 W-01 删除开关，则此项自然消失。
- 说明：`TERM` 为空也在 `auto` 下禁用颜色（设计 :492、:508-510），比 D0 要求更保守，可接受。

### G1-03 功能/安全流程与双语提示保真约束是否明确 — WARN

**符合项（证据）**
- 现状核对（设计 :18-37）与 `install.sh` 实读逐行一致；其中 :39 发现“`── n) 阶段 ──` 仅在注释中、现有输出无阶段分隔行”——经核实 `install.sh:31,55,63,92,167,264,270,275,301` 均为注释，无阶段输出，该发现正确。
- 调用点映射（设计 :630-673）覆盖全部输出位置，核对无遗漏：语言提示（:73）、所有 `msg` 调用（:93,:95,:119-162,:170-172,:180-182,:186-200,:204-260,:268,:298,:309,:312,:328）、`echo|sed`（:310）、回退 URL `echo`（:320,:322）、原始工具输出（`sha256sum -c` :228、`cosign verify-blob` :249-252、`journalctl` :325）均声明保持原样。
- 保真约束明确：`set -euo pipefail`/shebang 保留（设计 :692）；环境变量语义（`DOUGONG_LANG/MIRROR/VERSION/SKIP_SIGSTORE`）不变（:693）；参数、退出码不变（:694-695）；下载 URL/镜像、版本正则 `^v[0-9][0-9A-Za-z._+-]*$`、sha256、cosign 自愈、unit heredoc、`/dev/tty` 读取均列入不变清单（:696-700）；中英文错误/警告/提示逐字清单（:704-711）；设计 :621 明确 `say_err/say_warn/say_note` 保留 `错误：/Error:、警告：/Warning:、提示：/Note:` 前缀。
- 双语路径：语言选择逻辑与提示文本不变（设计 :231-244），无色时经实跑验证逐字节等价（见第 0 节）；横幅固定双语，阶段标题经 `pick` 按 `msg` 规则选语言（:547-561）；设计 :163 明确横幅在语言选择前输出；C4（:53）指出 `dougong visit-urls` 固定中文话术，核对 `backend/cmd/dougong/cli.go:791-801` 确为中文输出，设计选择“不在 `install.sh` 翻译”，符合不碰 Go 的非目标，可接受。
- 错误路径不会提前打印未到达阶段标题（:433）；失败退出码/二进制未替换语义不变（:431、:695）。

**建议项**
- **W-05（§5.3 个别新调用用省略号缩写原文，存在误抄风险，建议改为精确原文或显式标注）**：设计 :636 新调用写 `say_step "未找到 cosign…" "cosign not found — downloading…"`，而 `install.sh:126-127` 原文是完整长句（且 `…` 在脚本其他消息中是真实字符，如 `:206,:219,:236`）。规则句 :628 要求“引号内的词句…逐字保留”，但表格可见文本与原文不一致，实施者若直接照抄表格会截断文案。同类占位 `say_warn …`/`say_err …`（如 :646、:658）建议统一注明“文案逐字沿用原行 `:xxx`”。**建议**：把 :636 改为完整原文，或在表头/单元格明确“`…` 仅表示省略，实施时复制 `install.sh` 原行字面量”。
- **W-06（行号与次数的小偏差，建议修正以便审计）**：
  - 设计 :50、:55、:668、:709 引用回退完成句为 `:312-313`；实际 `msg` 仅在 `install.sh:312`（一行同时含中英两参数），`:313` 是 `LISTEN="$(journalctl …)"` 逻辑行，未改动。
  - 设计 :649 写 `189-200` “7 次 `msg`”；实际 `install.sh:189-200` 为 6 次 `msg`（3 组编号说明 + 3 条命令示例；空行 `msg "" ""` 在 :186，已单列）。
  - 这些不影响方案正确性，但实施与 diff 核对时容易误判行范围；建议更正。

### G1-04 不引入外部命令/保持可审计 — PASS

**证据**
- 设计 :478-613 的样式块只使用 Bash 内建/语法：`printf`、`case`、`[ -t 1 ]`、`[ ... ]`、参数展开、`while IFS= read -r`、here-string `<<<`、`local`、函数调用（`pick` 内调用 `msg`）；无 `tput/figlet/lolcat/python/awk/sed/wc/seq/stty/locale/echo -e/eval`（对 `/tmp/style-block.sh` 的 grep 结果 `no forbidden patterns`）。
- `say_visit`（设计 :601-611）以 Bash 内建循环替代 `install.sh:310` 的 `echo "$VISIT" | sed 's/^/     /'`；核对 `install.sh` 实际仅 `:310` 一处 `sed` 调用（`grep -n "sed" install.sh` 仅命中 :310，:158 为单词 `reused` 的误匹配），因此实施后外部命令依赖只减不增，与设计 :622 一致。
- 可审计性：格式串全部为源码字面量，动态文本走参数；无编码载荷/base64、无混淆、无 `eval`；`S_RULE` 为源码 56 字符字面量（Unicode `─`×56，设计 :541；ASCII `-`×56，:544），无运行时宽度计算/外部命令。
- 全局变量/函数名无冲突：对 `install.sh` 执行 `grep -nE '^(_loc|_loc_utf8|_term_dumb|STYLE_|S_|C_|pick|say_)' install.sh` 无命中；设计 :618 也列出既有变量清单核对。
- `set -euo pipefail` 安全：样式块在实跑 8 组环境组合中均 `rc=0`；`pick` 的命令替换中 `msg` 返回 0（`msg` 为 `if … printf`，`install.sh:88-90`）；`say_visit` 空输入也返回 0。

**结论**：PASS，无建议项。

### G1-05 排版与格式串/转义安全（`printf %s`、80 列、中英文示例）— WARN

**符合项（证据）**
- 格式串安全：设计 :550-611 所有 `printf` 格式串均为字面量，动态文案/值全部经 `%s` 参数传入（`printf '  %s%s%s %s\n' …` 等）；`pick` 使用 `printf '%s' "$(msg …)"`；`say_url`/`say_visit` 不把 URL/行文本当格式串。实跑输入 `100% %s \n \t`、URL 含 `%s`/`\n`，输出均为字面量（CASE A/B 原文可见 `%s`、`\n`、`\t` 未被解析），无 `printf` 注入；未用 `echo -e`。
- 语言提示：`printf '%s选择语言 / Select language:%s 1) 中文  2) English [1]: ' "$C_BRAND" "$C_RESET"`（设计 :632）在无色时与原字面量逐字节一致（实跑 `prompt no-color byte-identical: YES`）。
- URL 保真：`say_url`（设计 :597-599）只在 URL 参数前后放 SGR，中间不插字节；`say_visit`（:601-611）对 `http://`/`https://` 行先剥前导空白再按同一格式输出，其他行 4 空格对齐，空行跳过；实跑 `say_visit` 的多行输出与空输入结果符合设计。
- 中英文示例：设计 §4.2-4.8 覆盖横幅、语言选择、阶段 1/2/3、现代/回退路径、错误/警告/提示、ASCII 退化示例，中文与英文示例齐全；ASCII 示例符号与 §3.1 表一致。
- 新增框架宽度（Node 按 CJK=2、其余=1 实测）：横幅 `14 / 57 / 56`；阶段 `16 / 19`（zh/en）；阶段 1 步骤 zh 最大 58（下载签名包），en 最大 77（下载签名包）；阶段 2 `40/44`、`60/61`；URL 行 30/24；绑定域名提示行 51；收尾提示 zh 68、en 80；`S_RULE` 56。设计 :204 的“新增框架行 ≤80”成立。
- 长文案不改写策略（设计 :50 C1）：D0 :35 要求不改现有中英文案内容，设计明确保留 >80 列的既有长句并允许自然折行、不加右边框；与 D0 :45“横幅宽度控制在 80 列内”不冲突（横幅副标题 57 列）。

**建议项**
- **W-07（既有长文案宽度测量值需修正；结论不变）**：设计 :50、:724 写 `install.sh:171-172` 中文 **84** 列、英文 **113** 列；`:312-313` 英文 **100** 列；`:119-120` 中文 **204** 列。实测（CJK=2）实际原文字串宽度为：line 171 zh **81**、line 172 en **110**、line 312 zh **63**（含原 `>> `）、line 312 en **100**、line 119 zh 展开 `x86_64` 后 **204**。设计数值相当于给 171/172 额外加了 3 列 `>> `（这两行原文并没有 `>> ` 前缀）；:291 写本地提示 84 列（新版带 `  ◇ ` 前缀实测 **85**）；:316 写英文 Skip 警告“113+ 列”（新版带 `  ⚠ ` 前缀实测 **110**）。这些长文案仍 >80，保留不改的决策不受影响；建议把数字更正为实测值，避免验收时误判。
- **W-08（英文收尾提示恰好 80 列零余量；建议留 1~2 列安全边距）**：设计 :400、:724 与实测均为英文收尾 `  ◇ Re-run this script to upgrade; manage with systemctl status/restart dougong.` = **80 列**。设计 :195 自己指出 `◇`/`▸`/`─` 属 East Asian Ambiguous，个别 CJK 终端可能按双宽渲染；若 `◇` 为双宽，该行变为 81 列，在 80 列终端会折行。**建议**：给新增框架最大宽度留余量（如把英文收尾缩短为 “Re-run to upgrade; manage: systemctl status/restart dougong.”，或接受并在 :756 验收注明）；另设计 :122“16 列与 256 列符号宽均为 1”与 :195 的双宽提示自相矛盾（疑为“16 色/256 色”笔误），建议改词。

### G1-06 与现有帮助脚本测试约束（下载指南/64 位 hex 检查）一致 — PASS

**证据（实读校验器/测试并与设计 :679-688 对照）**
- `scripts/help/lib/validate.mjs:1017` 读取 `install.sh`；`:1019-1024` 校验 `installCommand` 逐字出现在 `README.md`；`:1090-1103` 校验 issuer 等于 `constants.mjs:145` 的 `https://token.actions.githubusercontent.com`、identity 以 `constants.mjs:143-144` 前缀开头；`:1104-1110` 校验 `skipEnv` 等于 `constants.mjs:146` 的 `DOUGONG_SKIP_SIGSTORE=1` 且出现在 `SECURITY.md` 或 `install.sh`；`:1144-1155` 对 `download-guide.json` 字段、`README.md`、`SECURITY.md`、`install.sh` 扫 `/\b[0-9a-fA-F]{64}\b/`。
- `scripts/help/__tests__/download-guide.test.mjs:82-98` 测试 64 位 hex 命中失败（含 `install.sh`）；`:130-137` 同时把 `SECURITY.md` 与 `install.sh` 中 `SKIP_ENV` 替换为 `OTHER` 以验证 skipEnv 失败。
- `Makefile:62-65` 的 `help-check` 目标即设计 :688 引用的三步；实跑 `make help-check` 退出码 0、43/43 通过、helpgen/verify 均 ok。
- 设计 §6.1 覆盖并保留：`DOUGONG_SKIP_SIGSTORE=1`（:683）、`SIGSTORE_ISSUER` 与 identity 模板/`REPO` 值（:684-685）、禁止 64 位 hex（:686）、installCommand 与逃生命令（:687）、帮助门禁（:688）；`:711` 要求头部注释命令保持原样，仅可在 :23 后追加风格注释。现有 `install.sh` 实扫无 64 位 hex、上述字面量均在（见第 0 节）。
- 设计样式块（:481-613）自身也不含任何 64 位 hex 或 `38;2` 真彩色（grep 扫描通过），追加到脚本后不会触发 hex 检查或改变既有字面量。

**说明（非阻断）**
- 设计 :683 写 `validate.mjs:1108：installSh.includes('DOUGONG_SKIP_SIGSTORE=1')`；实际 :1108 是 `(security 未含 && installSh 未含)` 的 **或** 条件（`:1109` 文案也写“SECURITY.md 或 install.sh”），且 `download-guide.test.mjs:130-137` 是同时替换两个文件。设计提出的“完整字面量必须继续出现在 `install.sh`”比校验器更严格，更安全；建议仅把引用措辞改为“SECURITY.md 或 install.sh”，避免后续维护者误以为只靠 SECURITY.md 也可。
- 未发现 `install.sh` 的其他读取约束（`grep -rn 'install\.sh' scripts/help backend/cmd/helpgen .github/workflows` 仅命中上述校验、测试夹具与集成 workflow 说明；`fixture.mjs:271` 的测试夹具是另行写入的最小 `install.sh`，不受真实脚本样式影响）。

### G1-07 范围纪律（不碰 Go/Vue、不版本号/发版、无真实服务器配置信息）— PASS

**证据**
- 范围与未改动：`git diff --stat -- install.sh` 无输出；`git status --porcelain` 仅 `M profiles/dougong-panel/doc-center.json`、两份新报告 `??`；无 `backend/`、`frontend/`、`docs/`、`site/`、版本号/Release 文件改动。设计报告 :7 自述“只写本报告，未修改 `install.sh` 或任何其他文件”与 `install.sh` 未改一致。
- 无真实服务器配置信息：对 D0 与设计报告扫描 IPv4/域名/64-hex，D0 仅命中 `example.com`；设计仅命中 `no-color.org`、`example.com`、`203.0.113.10`、`raw.githubusercontent.com`、`github.com`、`token.actions.githubusercontent.com`、`ghproxy.com` 等公开/文档示例地址；无账号口令/密钥。`203.0.113.10` 与 `example.com` 也与 `scripts/help/lib/constants.mjs:148-149` 的 `HELP_ALLOWED_EXAMPLE_IP`/`HELP_ALLOWED_EXAMPLE_DOMAIN` 一致。
- 不碰 Go/Vue：设计 :53（C4）仅引用 `backend/cmd/dougong/cli.go:791-801` 作为现状说明，未提出修改 Go；建议项范围为 `install.sh`+报告（:761）。
- 不版本号/发版：设计仅把 `v0.8.2` 等作为示例版本号（:253 等），无版本号/CHANGELOG/Release 改动；设计 :761 要求不提交不发版，当前工作区确无新提交。

**注意（非设计违规）**
- `profiles/dougong-panel/doc-center.json` 有 2 行生成元数据改动（`_generated.version` 3→4、`generatedAt` 更新为 `2026-12-26T08:04:14.697Z`），设计报告未提及；看起来是文档中心生成器行为，不属于本次设计产物。因用户未指示提交，当前无影响；**建议**：后续提交时只暂存 `install.sh`、D0/设计/Gate 报告及 INDEX 相关改动，避免把该生成元数据改动混入。

### G1-08 验收清单可执行 — WARN

**符合项（证据）**
- 设计 §7.2（:728-762）按 8 组给出可执行验收：语法与帮助门禁（`bash -n`、`make help-check`、三条字面量 grep、64 位 hex grep）、diff 仅展示层变化、zh/en 路径、颜色与降级（真终端 256/16 色、`TERM=dumb`、`NO_COLOR=1`、非 UTF-8、非 TTY 无 ESC、可选开关）、错误与安全路径、版面与内容、合规与范围、未运行项声明；覆盖 D0 :52-56 的全部验收口径。
- 设计 §7.1（:717-726）基线声明经复核：`bash -n` 通过；`make help-check` 43/43 通过；样式片段在非 TTY/强制开关组合下通过；宽度测量大部分与本次实测一致（`14/57/56`、`16/19`、`55/58`、URL `30`、收尾 `68/80`）。
- 清单包含失败退出码检查（:750-754）、二进制未替换语义（:754）、`DOUGONG_SKIP_SIGSTORE=1` 逃生口（:753）、无真实服务器信息（:760）、不提交不发版（:761），与 D0 一致。

**建议项**
- **W-09（验收命令可复现性/可移植性，建议补充）**：
  1. 6.1 项（:756）“新增框架行显示宽度 ≤80 列（按 CJK=2 复核）”未附测量命令或脚本；建议把设计 :724 所用的测量逻辑以 Node 单行/脚本形式写入报告或验收命令，便于 Gate 2 复核（也可避免 W-07 那类测量口径偏差）。
  2. 4.7 项（:747）`grep -P '\x1b' /tmp/out.txt` 依赖 GNU grep `-P`，在 BSD/macOS grep 不可用；建议改为可移植写法，如 `LC_ALL=C grep -c $'\033' /tmp/out.txt` 或 `od -An -tx1 /tmp/out.txt | grep -w 1b`。
  3. 3.1 与 5 项（:739、:750-751）要求非交互跑完整输出、验证非 root/无 systemd 错误路径；在本机 Windows Git Bash 无 `systemctl` 且 `id -u` 非 0，无法直接执行。建议在设计/Gate 2 明确运行环境（Linux 容器/WSL，或为 `id`/`systemctl`/`dougong`/`journalctl`/`hostname` 提供 PATH stub），否则清单只能部分执行；设计 :762 已诚实声明 Linux 全流程留待 Gate 2，方向正确，只需补环境说明。
- **W-10（验收措辞与实现不一致，建议修正）**：设计 :744 写 `TERM=dumb` 时“全 ASCII 符号与 `--` 细线”，而实现/符号表（:544、:189）ASCII 细线是 56 个 `-`（`--------------------------------------------------------`），并非 `--`；建议改为“56 个 `-` 组成的细线”，避免实施者误写成两字符 `--`。另外 :745 的“若 Gate 1 裁决 `NO_COLOR` 也强制 ASCII…”建议在实施前按本报告 W-03/W-04 明确结论后删除条件句，使验收项确定化。

---

## 3. 建议项汇总与处置优先级

| 编号 | 检查项 | 级别 | 建议 |
|---|---|---|---|
| W-01 | G1-01 | 高（实施前确认） | `DOUGONG_COLOR`/`DOUGONG_ASCII` 超出 D0“不改变环境变量”字面约束：删除或取得用户明确确认（设计 :52 已给出零成本回退方案） |
| W-02 | G1-01 | 低 | `✔ ⚠ ✘` 为可 emoji 呈现码位：Gate 2 真终端确认；如有 emoji 字形可换 `✓`/`×` 或退化 ASCII |
| W-03 | G1-02 | 高（实施前确认） | 非 UTF-8 下是否仍启颜色：按 D0 :23 字面则 `_loc_utf8=1` 才启用颜色；按 D0 :44 则保持“彩色 ASCII”。请用户/设计明确并记录 |
| W-04 | G1-02 | 中 | `DOUGONG_COLOR=always` 会覆盖 `NO_COLOR`/非 TTY（CASE H 实测）：若保留，在脚本注释与验收中明确为调试例外；或让 `NO_COLOR` 优先 |
| W-05 | G1-03 | 中 | 设计 :636 等表格用 `…` 缩写原文，易与消息中的真实 `…` 混淆：改为完整原文或注明“逐字沿用 `install.sh` 原行” |
| W-06 | G1-03 | 低 | 修正行号/次数：回退完成句实际在 `install.sh:312`（非 312-313）；:189-200 为 6 次 `msg`（非 7 次） |
| W-07 | G1-05 | 低 | 修正既有长文案宽度数字（实测 81/110/63/100/204；本地提示带新前缀 85；英文 Skip 警告带新前缀 110）；结论不变 |
| W-08 | G1-05 | 中 | 英文收尾提示实测恰好 80 列，遇 `◇` 双宽会 81 列折行：建议缩短几字符留边距；修正 :122“16 列与 256 列”笔误 |
| W-09 | G1-08 | 中 | 验收补充宽度复核脚本、可移植 ESC 检测、Gate 2 运行环境（Linux/容器或 PATH stub） |
| W-10 | G1-08 | 低 | 修正 `--` 细线措辞为“56 个 `-`”；按 W-03/W-04 结论去掉 `NO_COLOR` 条件句 |

**门控判定**：WARN。核心设计（克制 16/256 色 + 符号、ASCII 退化、无外部命令、格式串安全、功能与字面量保真、范围纪律）均满足 D0；无 FAIL 级阻断问题。建议在实施前先解决 W-01、W-03 两个需要用户确认的口径问题，其余可在实施/文档修订中一并处理；Gate 2 按设计 §7.2 补跑本报告第 0 节列出的未运行项（真 PTY 16/256 色、英文/中文全路径、Linux root/systemd 全流程、`curl | sudo bash` 交互）。
