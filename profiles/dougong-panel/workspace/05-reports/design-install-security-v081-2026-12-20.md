# v0.8.1 B6 设计 / 修复计划：install.sh Sigstore 验签、SECURITY.md、3 位 hex fallback 清理

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-21 编制（文件名按工作指示固定为 `2026-12-20`） |
| 批次 | B6 安装与安全收尾（`d0-clarification-v081-2026-12-20.md` §1.3 / §2 / §3） |
| 模式 | `/design /fix` 的设计部分——只出设计与修复计划，**本轮不改代码、不改仓库文档** |
| 输入 | D0 澄清报告；`install.sh`；`.github/workflows/release.yml` + `.github/actions/sigstore-sign/action.yml`；`prd-panel-core.md` v1.13（FR-23 / D-P30 身份口径）；`visual-theme-reskin-2026-12-19.md` v2.2；`frontend/src/theme.ts`；`frontend/src/__tests__/themeControlRoom.test.ts` |
| 状态 | 待复核（关键默认口径见 §7） |

---

## 1. 结论与关键决策

| # | 决策 | 内容 |
|---|------|------|
| D-B6-1 | 验签对象与身份口径 | `install.sh` 网络安装/升级路径校验 **安装包自身**：`dougong-linux-amd64.tar.gz` + `dougong-linux-amd64.tar.gz.sigstore.json`。身份 `https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/<VER>`，颁发方 `https://token.actions.githubusercontent.com`——与 `release.yml:15-16`、`panel-core` 在线更新常量（`updatetypes.go:91-97`）及 `prd-panel-core.md:187`「身份口径须与安装脚本验签（B6）一致」逐字一致。 |
| D-B6-2 | 校验顺序 | 进入网络分支即先处理 cosign/跳过策略（缺 cosign 时无需先下载）→ 解析并校验 `VER` → 下载安装包与 `sha256sums.txt` → **sha256 始终校验** →（未跳过时）下载 `.sigstore.json` → `cosign verify-blob` → 解包 → 安装。任一步失败都在替换二进制之前退出，`$TMP` 由既有 `trap` 清理。 |
| D-B6-3 | 缺 cosign / 跳过语义 | 默认 fail-closed：未找到 `cosign` 时输出中英双语指引（安装 cosign 或显式 `DOUGONG_SKIP_SIGSTORE=1`）并 `exit 1`。仅当 `DOUGONG_SKIP_SIGSTORE` **严格等于 `1`** 时跳过 Sigstore，且先打印醒目警告；sha256 校验仍在跳过路径执行。验签失败一律 `exit 1`，**不自动降级、不自动跳过、不自动安装 cosign**。 |
| D-B6-4 | 兼容性 | 本地二进制模式（`bash install.sh ./dougong-linux-amd64`，`integration-env.sh:174` 在用）保持零网络、零 cosign 依赖，仅增加一行「本模式不做 sha256 / Sigstore 校验」提示。`DOUGONG_MIRROR` 同时作用于签名包下载（沿用 `GH_BASE`）；`DOUGONG_VERSION` 固定 tag 即身份中的 `refs/tags/<VER>`；无签名包的旧版本（v0.6.11 及更早）需显式跳过。 |
| D-B6-5 | SECURITY.md | 仓库根新建 `SECURITY.md`（GitHub 识别路径），中文，包含：漏洞报告渠道与范围、支持版本、发布签名与校验说明（含 `install.sh` 行为、手工 `cosign` 命令、首次签名版本边界、本地模式/镜像边界）。SECURITY.md 为签名口径权威源；README「校验发布包」改为摘要 + 链接，消除重复命令漂移。 |
| D-B6-6 | 版本边界订正 | 首个带 Sigstore 签名的 Release 是 **v0.7.0**（`CHANGELOG.md:393`；`git show v0.7.0:.github/workflows/release.yml` 含签名步骤，`v0.6.11` 不含）。README:113 的「v0.6.10 及更早」漏了 v0.6.11，改为「v0.6.11 及更早（v0.7.0 之前）」。 |
| D-B6-7 | 3 位 hex fallback | 实查工作区共 **4 处**（不是 D0 写的 2 处，原因见 §5.2），全部改为 `var(--dg-text-3)`；把 `themeControlRoom.test.ts:434` 的硬编码色正则扩展到 3 位 hex，并新增「`var(--dg-*)` 引用必须已定义」守卫，防止 `--dg-text-secondary` 这类未定义令牌再漏网。 |
| D-B6-8 | 验证口径 | 设计阶段只做只读取证（已执行，见 §2）。修复轮按 §3.6 / §4.4 / §5.5 执行命令并记录结果；`/fix` 轻量验证不跑全量 Gate 2（口径见 `fix` skill Step 5 与 engine-rules GR-01）。 |

---

## 2. 现状与取证（本轮实读 / 实跑）

### 2.1 发布签名链路

| 事实 | 证据 |
|------|------|
| `release.yml` 构建 amd64/arm64 两个 tar.gz 与 `sha256sums.txt`，三件都签，产物共 6 个 | `.github/workflows/release.yml:55-57`、`:59-70`、`:85-92` |
| 签名身份/颁发方以 workflow 顶部 env 为准 | `release.yml:13-16`：`SIGSTORE_IDENTITY=https://github.com/${{ github.repository }}/.github/workflows/release.yml@${{ github.ref }}`，`SIGSTORE_ISSUER=https://token.actions.githubusercontent.com`；tag 触发时 `github.ref=refs/tags/<tag>` |
| 签名工具与当场校验命令 | `.github/actions/sigstore-sign/action.yml:21-24` 固定 cosign `v3.1.6`；`:44` `cosign sign-blob --yes --bundle "$f.sigstore.json" "$f"`；`:48-50` `cosign verify-blob "$f" --bundle "$f.sigstore.json" --certificate-identity ... --certificate-oidc-issuer ...` |
| 首个带签名的版本是 v0.7.0 | `CHANGELOG.md:393`「本版发布包首次附带 Sigstore 签名」；`git show v0.6.11:.github/workflows/release.yml` 无签名步骤，`git show v0.7.0:.github/workflows/release.yml` 第 62-92 行有签名与上传；`git tag --list` 顺序为 `v0.6.10, v0.6.11, v0.7.0, ...` |
| README 当前口径过期/有误差 | `README.md:90`「安装脚本只做 sha256 校验，签名需要手动校验」；`README.md:113`「v0.6.10 及更早没有签名包」（漏 v0.6.11）；`README.md:121` 安全设计条目仍把校验方法指向上文 |
| 当前 `install.sh` 只做 sha256 | `install.sh:112-124` 解析版本并下载 tar.gz + `sha256sums.txt`；`:125-131` 仅 `sha256sum -c sha256sums.txt --ignore-missing`；`:132-135` 解包；`:89-91` 本地模式直接 `cp`；`:81-85` 仅检查 root 与 systemctl |
| 仓库根没有 SECURITY.md | `ls SECURITY.md` → `No such file or directory` |
| 面板内在线更新已用同一身份口径 | `backend/internal/service/panel/updatetypes.go:91-97`（issuer / identity 模板 / 资产名 / `.sigstore.json` 后缀）；`updatedownload.go:170-185` 先算包 sha256，再以 `identity = fmt.Sprintf(sigstoreIdentityFmt, repo, tag)` 校验安装包自身签名包；`prd-panel-core.md:187` 要求与 B6 install.sh 验签口径一致 |

### 2.2 前端 3 位 hex fallback 与主题守卫

| 事实 | 证据 |
|------|------|
| 工作区实查 4 处 `#666` | `RowInsertModal.vue:88`、`AlertRulesModal.vue:239`、`NotifyChannelDrawer.vue:931`、`NotifyLogDrawer.vue:283`（`grep -rnE "#[0-9a-fA-F]{3}([^0-9a-fA-F]|$)" frontend/src`） |
| HEAD 上只有 2 处 | `git grep -n "#666" HEAD -- frontend/src` 仅 `RowInsertModal.vue:88` 与 `AlertRulesModal.vue:239`；`NotifyChannelDrawer.vue`、`NotifyLogDrawer.vue` 是 B1 工作区新增未跟踪文件（`git status` 显示 `??`） |
| `--dg-text-secondary` 未定义 | `theme.ts:249-268` 的 `toCssVars` 只有 `--dg-surface-{0..3}`、`--dg-line`、`--dg-text-{1,2,3}`、`--dg-run/warn/stop/idle`、`--dg-primary{,-hover,-pressed}`、`--dg-accent-nav`（加 `theme.ts` 导出的 `--dg-font-mono`）。脚本全量扫描 `frontend/src` 中 `var(--dg-*)`：唯一未定义引用即 `--dg-text-secondary`（`RowInsertModal.vue:88`）→ 该处实际一直显示 `#666`（暗色下对比度也有问题） |
| `--n-text-color-3` 与令牌同源 | `theme.ts:415-417` `textColor1/2/3 = t.text1/text2/text3`，所以 `var(--n-text-color-3, #666)` 与 `var(--dg-text-3)` 语义一致，去掉 fallback 不改变三主题/明暗的颜色意图 |
| 主题规格要求 | `visual-theme-reskin-2026-12-19.md:33`：视图层一律 `var(--dg-*)`，禁止写死 hex/rgba 语义色；`:118` 要求硬编码色清扫归零 |
| 现有守卫漏掉 3 位 hex | `themeControlRoom.test.ts:434` `const HARDCODED = /#[0-9a-fA-F]{6}|rgba?\(/` 只匹配 6 位 hex；`:12-13` 注释与 `:436` describe 标题同样只写 6 位；`sourceFiles` 扫描 `views/components/layouts`（`:418-429`、`:437-452`），豁免仅 `EnvLogo.vue`（`:431-432`） |

### 2.3 本轮只读检查实跑记录

| 检查 | 命令 | 结果 |
|------|------|------|
| 引擎健康检查 | `node "C:/Users/zhang/.zcode/cli/plugins/cache/ai-project-engine-market/ai-project-engine/1.1.4/payload/engine/cli/bin/engine-cli.js" check` | **11 pass / 0 warn / 0 fail → PASS**（C-10 INDEX schema 16 个 module 条目有效） |
| 3 位 hex 全量扫描 | Python 遍历 `frontend/src`（`.vue/.ts/.css/.scss`）`#[0-9a-fA-F]{3}(?![0-9a-fA-F])` | 4 处，全部为 `#666` fallback（见 §5.1） |
| 未定义 `--dg-*` 令牌扫描 | Python 比对 `theme.ts` 定义集与 `frontend/src` 中 `var(--dg-*)` 使用 | 定义 17 个（含 `--dg-font-mono`）；未定义使用仅 `--dg-text-secondary`（`RowInsertModal.vue`） |
| 历史 tag 签名核对 | `git show v0.6.11:.github/workflows/release.yml \| grep -n "sigstore\|Sign"` / `git show v0.7.0:...` | v0.6.11 无命中；v0.7.0 命中签名步骤（62/63）与上传（85/90-92） |

> 以上检查均为只读；本轮未修改 `install.sh`、前端源码、`SECURITY.md` 或 README。

---

## 3. install.sh Sigstore 校验设计

### 3.1 目标与不变量

1. **默认验签**：网络安装/升级路径默认同时校验 sha256 与 Sigstore；缺 cosign 不静默放行。
2. **sha256 始终校验**：无论是否设置 `DOUGONG_SKIP_SIGSTORE=1`，`sha256sum -c sha256sums.txt --ignore-missing` 都执行且在安装前失败即中止。
3. **显式逃生口**：仅 `DOUGONG_SKIP_SIGSTORE=1`（严格字面 `1`）跳过 Sigstore；跳过必须打印醒目警告，且只影响 Sigstore，不影响 sha256。
4. **失败不落地**：所有校验在 `install -m 0755 ... "$BIN.new"`（`:139`）之前完成；失败退出码为 `1`，已有二进制、数据目录、systemd unit 与服务不被触碰；`$TMP` 由 `:88` 的 `trap 'rm -rf "$TMP"' EXIT` 清理。
5. **身份固定**：不匹配通配，身份为精确字符串 `https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/$VER`，颁发方为精确字符串 `https://token.actions.githubusercontent.com`；不引入 `--certificate-identity-regexp`。
6. **可审计**：不加压缩/混淆逻辑，双语注释与 `msg` 双语文案；不 `eval`、不拼接 shell 字符串。
7. **不自动装工具**：不自动下载/安装 cosign（避免安装脚本引入第二个未签名的网络二进制）；只给出安装指引。

### 3.2 常量、变量与消息

在 `install.sh:49`（`CURL_OPTS`）附近新增（常量名固定、可 grep 核对）：

```bash
# ── Sigstore 发布签名 / Release signature ───────────────────────────────────
# 身份与颁发方以 .github/workflows/release.yml 顶部 env 为准（与面板在线更新
# internal/service/panel/updatetypes.go 的 sigstoreGitHubIssuer / sigstoreIdentityFmt
# 逐字一致）；改了这里要同步改两处与 SECURITY.md。
SIGSTORE_ISSUER="https://token.actions.githubusercontent.com"
PACKAGE="dougong-linux-amd64.tar.gz"
BUNDLE="$PACKAGE.sigstore.json"
```

`VER` 解析后计算：

```bash
SIGSTORE_IDENTITY="https://github.com/$REPO/.github/workflows/release.yml@refs/tags/$VER"
```

脚本头注释 `:7-13` 的用法区补一行（中英）：

```
#   DOUGONG_SKIP_SIGSTORE=1 bash install.sh  # 显式跳过 Sigstore 签名校验（仍校验 sha256；无 cosign 时的逃生口）
```

文案模板（`msg "中文" "English"`，实现时逐字落盘）：

| 场景 | 中文 / English |
|------|----------------|
| 跳过告警（进入网络分支即打印） | `警告：已按 DOUGONG_SKIP_SIGSTORE=1 跳过 Sigstore 签名校验（仍会校验 sha256）。` / `Warning: DOUGONG_SKIP_SIGSTORE=1 set — skipping Sigstore signature verification (sha256 is still checked).` |
| 缺 cosign | `错误：未找到 cosign，无法校验发布包的 Sigstore 签名。请安装 cosign（https://github.com/sigstore/cosign）后重试；如环境确无法安装，可显式设置 DOUGONG_SKIP_SIGSTORE=1 跳过签名校验（sha256 仍会校验）。` / `Error: cosign not found — cannot verify the release Sigstore signature. Install cosign (https://github.com/sigstore/cosign) and retry; if that is not possible here, set DOUGONG_SKIP_SIGSTORE=1 explicitly to skip signature verification (sha256 is still checked).` |
| 版本格式非法 | `错误：版本号格式无效：$VER（应为形如 v0.8.0 的 Release tag）。` / `Error: invalid version "$VER" (expected a release tag such as v0.8.0).` |
| 签名包下载失败 | `错误：下载签名包失败（$BUNDLE）。该版本可能早于签名引入（v0.7.0 起提供签名包），或镜像未同步签名包。请检查版本与镜像；若确需安装无签名旧版，请显式设置 DOUGONG_SKIP_SIGSTORE=1 重试（sha256 仍会校验）。` / `Error: failed to download signature bundle ($BUNDLE). This release may predate signing (bundles are provided from v0.7.0), or the mirror lacks the bundle. Check the version and mirror; to install an unsigned older release intentionally, set DOUGONG_SKIP_SIGSTORE=1 explicitly (sha256 is still checked).` |
| 验签开始 | `>> Sigstore 签名校验：` / `>> Sigstore signature verification:` |
| 验签通过 | `>> Sigstore 签名校验通过。` / `>> Sigstore signature verified.` |
| 验签失败 | `错误：Sigstore 签名校验失败，已中止安装（二进制未替换）。请确认版本号与下载源正确，并检查能否访问 Sigstore 信任根（首次校验需联网）；cosign 版本过旧时请升级后重试。` / `Error: Sigstore signature verification failed — install aborted (binary not replaced). Check the version and download source, and verify network access to the Sigstore trust root (needed on first verification); upgrade cosign if it is too old.` |
| 本地模式提示（`install.sh:90` 之后） | `提示：本地二进制模式不做 sha256 / Sigstore 校验（文件由你提供，请自行确认来源）。` / `Note: local binary mode performs no sha256 / Sigstore verification (you supplied the file; trust it yourself).` |

说明：cosign 在签名链路里固定 `v3.1.6`（`action.yml:24`）。脚本不做严格的 cosign 版本解析（避免解析 `cosign version` 文本的脆弱性）；若旧版 cosign 不识别参数或校验失败，由失败分支统一提示升级，并保持 fail-closed。

### 3.3 校验顺序（网络模式，精确步骤）

以当前 `install.sh` 行为基线（`:81-135`），网络分支改为：

1. **前置检查**（不变）：`:81` root、`:82-85` systemctl。
2. **模式分流**（不变）：`:89-91` 有参数走本地模式；否则走网络分支。
3. **本地模式**：`:90` 现有提示后新增一行「不做 sha256 / Sigstore 校验」提示；不要求 cosign、不下载任何东西。其余流程不变。
4. **网络分支 · 跳过/工具检查**（在 `:92` 之后、任何网络调用之前）：
   ```bash
   if [ "${DOUGONG_SKIP_SIGSTORE:-}" = "1" ]; then
     msg "警告：..." "Warning: ..."
   elif ! command -v cosign >/dev/null 2>&1; then
     msg "错误：..." "Error: ..."
     exit 1
   fi
   ```
   - `DOUGONG_SKIP_SIGSTORE` 为 `1` 之外的任何值（`0`、空、`true`、`yes`……）都按「未跳过」处理，仍要求 cosign 并验签。
   - 缺 cosign 且未跳过：**在任何下载之前**退出，不浪费带宽；提示里给出 `DOUGONG_SKIP_SIGSTORE=1` 的用法（`curl ... | sudo DOUGONG_SKIP_SIGSTORE=1 bash` 或 `DOUGONG_SKIP_SIGSTORE=1 sudo -E bash install.sh`）。
5. **解析版本**（现有 `:112-121`）：`DOUGONG_VERSION` 或 GitHub API `tag_name`。
6. **版本格式校验**（新增，紧随版本解析之后）：
   ```bash
   if ! printf '%s' "$VER" | grep -Eq '^v[0-9][0-9A-Za-z._+-]*$'; then
     msg "错误：版本号格式无效：$VER（应为形如 v0.8.0 的 Release tag）。" \
         "Error: invalid version \"$VER\" (expected a release tag such as v0.8.0)."
     exit 1
   fi
   ```
   允许 `v0.8.0-rc.1` 之类，拒绝空格、斜杠、空串及非 `v` 开头，防止异常值进入 URL 与签名身份。
7. **下载**（现有 `:122-124`，不变）：`dougong-linux-amd64.tar.gz` 与 `sha256sums.txt`；失败走现有 `net_fail_hint` 并 `exit 1`。
8. **sha256 校验**（现有 `:125-131`，始终执行）：`(cd "$TMP" && sha256sum -c sha256sums.txt --ignore-missing)`；建议包一层 `|| { msg "错误：sha256 校验失败，已中止安装（二进制未替换）。请确认下载源/镜像完整。" "Error: sha256 verification failed — install aborted (binary not replaced). Check the download source/mirror."; exit 1; }`，保持失败信息双语可读。**`DOUGONG_SKIP_SIGSTORE=1` 不影响本步。**
9. **Sigstore 校验**（仅未跳过时）：
   ```bash
   if [ "${DOUGONG_SKIP_SIGSTORE:-}" != "1" ]; then
     msg ">> 下载签名包：$BUNDLE …" ">> Downloading signature bundle: $BUNDLE..."
     if ! curl -fsSL $CURL_OPTS -o "$TMP/$BUNDLE" "$GH_BASE/$REPO/releases/download/$VER/$BUNDLE"; then
       msg "错误：下载签名包失败..." "Error: failed to download signature bundle..."
       exit 1
     fi
     SIGSTORE_IDENTITY="https://github.com/$REPO/.github/workflows/release.yml@refs/tags/$VER"
     msg ">> Sigstore 签名校验：" ">> Sigstore signature verification:"
     if ! cosign verify-blob "$TMP/$PACKAGE" \
         --bundle "$TMP/$BUNDLE" \
         --certificate-identity "$SIGSTORE_IDENTITY" \
         --certificate-oidc-issuer "$SIGSTORE_ISSUER"; then
       msg "错误：Sigstore 签名校验失败..." "Error: Sigstore signature verification failed..."
       exit 1
     fi
     msg ">> Sigstore 签名校验通过。" ">> Sigstore signature verified."
   fi
   ```
   - `cosign verify-blob` 的参数数组逐项加引号；身份/颁发方用精确值；`--bundle` 指向本地临时文件，不联网取 bundle。
   - 保留 cosign 原始输出（透明可审计），失败时不吞输出。
   - 顺序选择在 sha256 之后：本机哈希比对最快，能先发现传输损坏；同时与面板在线更新「sha256 → Sigstore」顺序一致（`updatedownload.go:149-185`）。
10. **解包与落位**（现有 `:132-141` 起不变）：解包、检查包内文件、`install -m 0755` 写 `.new`、`mv -f` 原子替换。
11. **跳过路径的收尾**：未下载签名包，直接进入第 10 步；开头已打印跳过警告，sha256 已执行。

### 3.4 失败分支矩阵

| # | 触发条件 | 检测点 | 输出 / 行为 | 退出码 | 系统副作用 |
|---|----------|--------|-------------|--------|------------|
| F1 | 非 root / 无 systemd | `:81-85`（不变） | 现有双语错误 | 1 | 无 |
| F2 | 本地二进制模式 | `:89-91` | 现有提示 + 新增「不做校验」提示，继续 | 0（成功时） | 仅正常安装 |
| F3 | 缺 cosign 且 `DOUGONG_SKIP_SIGSTORE` ≠ `1` | 网络分支开头（下载前） | 缺 cosign 双语错误 + 安装链接 + 显式跳过用法 | 1 | 无下载、无安装 |
| F4 | `DOUGONG_SKIP_SIGSTORE=1`（cosign 有无均可） | 网络分支开头 | 跳过警告；不下载签名包、不调用 cosign；sha256 仍执行；通过后安装 | 0（成功时） | 安装（与原行为一致） |
| F5 | `DOUGONG_VERSION` 格式非法 / API 返回异常 tag | 版本解析后 | 版本格式无效错误 | 1 | 无下载 |
| F6 | 安装包 / `sha256sums.txt` 下载失败 | `:123-124` | 现有 `net_fail_hint` | 1 | 无 |
| F7 | sha256 不一致或清单无匹配行 | `:131` | `sha256sum` 输出 + 双语 sha256 失败提示 | 1（子壳/显式 exit） | 无；跳过 Sigstore，不安装 |
| F8 | 签名包下载失败（旧版本 404、镜像缺文件、网络） | 下载 bundle 处 | 签名包下载失败双语错误（含 v0.7.0 边界与显式跳过指引） | 1 | 无安装；仅临时文件，由 trap 清理 |
| F9 | `cosign verify-blob` 非 0（签名被篡改、bundle 与包不匹配、身份/tag 不符、cosign 过旧、无法获取信任根） | `if ! cosign ...` | cosign 原始输出 + 验签失败双语错误（要求核对版本/来源/信任根/升级 cosign；**不提示自动跳过**） | 1 | 无安装 |
| F10 | 验签通过 | cosign 退出 0 | 通过提示，继续解包安装 | 0（成功时） | 正常安装 |
| F11 | 已有二进制/服务升级场景中任一校验失败 | 同 F3~F9 | 同上；因为校验在 `:139` 之前，旧二进制与运行服务不变 | 1 | 无 |

### 3.5 兼容性清单

| 场景 | 兼容性结论 |
|------|------------|
| `curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh \| sudo bash` | 默认需要本机有 `cosign`；有则自动验签，无则明确报错并给出安装/跳过指引。脚本不新增交互读取，stdin 仍是脚本来路。 |
| `bash install.sh`（已下载脚本） | 同上。 |
| `bash install.sh ./dougong-linux-amd64`（本地/离线） | **不受影响**：不检查 cosign、不联网、不做 sha256/Sigstore（原本也不做）；新增一行明确提示。`.github/scripts/integration-env.sh:174` 的集成测试调用保持可用。 |
| `DOUGONG_MIRROR=https://<镜像前缀>` | 现有三源前缀机制不变；签名包 URL 同样走 `$GH_BASE`，镜像必须一并代理 `.sigstore.json`。镜像方无法伪造签名（证书身份绑定 GitHub OIDC），但可影响「最新版本 API 返回哪个 tag」——需要版本可信时用官方 GitHub 或 `DOUGONG_VERSION=<tag>` 固定版本（写入 SECURITY.md）。 |
| `DOUGONG_VERSION=vX.Y.Z` | 身份中的 ref 就是 `refs/tags/$VER`；带签名版本（v0.7.0 及以后）直接通过；无签名旧版（v0.6.11 及更早）需显式 `DOUGONG_SKIP_SIGSTORE=1`，此时 sha256 仍校验。 |
| `DOUGONG_LANG=en` | 所有新增消息均提供英文文案，经 `msg` 输出。 |
| `sudo` 下传递跳过变量 | 文档给出 `curl ... \| sudo DOUGONG_SKIP_SIGSTORE=1 bash` 与 `DOUGONG_SKIP_SIGSTORE=1 sudo -E bash install.sh` 两种写法；不依赖 sudoers 默认保留任意环境变量。 |
| `DOUGONG_SKIP_SIGSTORE=true/yes/空/0` | 不跳过（仅严格 `1` 生效），仍按默认验签。 |
| 退出码 | 校验类失败统一 `exit 1`；成功 0，与现有脚本一致。 |
| 旧版 `cosign` | 不做版本号硬校验；参数不支持或验签失败走 F9，提示升级，保持 fail-closed。 |
| 首次校验网络 | `cosign` 需要访问 Sigstore 信任根（TUF/透明日志）；`DOUGONG_MIRROR` 不代理该流量。失败走 F9；SECURITY.md 说明网络要求与显式跳过语义。 |

### 3.6 修复轮验证计划（实施后执行并记录结果）

| # | 检查 | 命令 / 做法 | 期望 |
|---|------|-------------|------|
| V1 | Shell 语法 | `bash -n install.sh` | exit 0 |
| V2 | 静态风格 | 若环境有 shellcheck：`shellcheck install.sh`（当前 CI 未安装，作为辅助检查，不阻断） | 无新增严重项；没有则如实记录未跑 |
| V3 | 真实签名校验兼容性 | 在一次性 Linux 容器（或 CI runner）装 cosign `v3.1.6`，下载 v0.8.0（或 v0.7.0）真实 Release 的 `dougong-linux-amd64.tar.gz` + `.sigstore.json`，执行与脚本相同的 `cosign verify-blob` 命令（identity 用 `refs/tags/v0.8.0`） | exit 0；改 1 字节的副本与错误 tag 身份的副本必须失败。若设计机无外网/无 cosign，如实记为未执行并在有网环境补跑 |
| V4 | 桩环境分支矩阵 | 在一次性 root 容器中，用 PATH 桩替换 `curl`（按 URL 从本地 fixture 返回文件并记录 argv）、`cosign`（按用例返回 0/1）、`systemctl`、`journalctl`、`dougong`；fixture 含假 tar.gz、对应 `sha256sums.txt`、假 bundle；隔离写入 `/usr/local/bin`、`/var/lib/dougong`、`/etc/systemd/system`。逐项跑 §3.4 的 F3/F4/F5/F6/F7/F8/F9/F10/F11 | 退出码、双语输出、是否调用 cosign、是否写出 `/usr/local/bin/dougong` 全部符合矩阵 |
| V5 | sha256 不变量 | 在 F4 用例（`DOUGONG_SKIP_SIGSTORE=1`）同时把 `sha256sums.txt` 摘要改错 | 即使跳过 Sigstore 仍在 sha256 处 `exit 1`，二进制未安装 |
| V6 | 镜向前缀 | `DOUGONG_MIRROR=https://mirror.example.com DOUGONG_VERSION=v0.8.0` + 桩 curl 记录 URL | 三个下载 URL（tar.gz、sha256sums.txt、.sigstore.json）均带同一前缀；身份仍为 github.com/...（前缀不进入 identity） |
| V7 | 本地模式回归 | 桩环境无 cosign，执行 `DOUGONG_LANG=en bash install.sh /tmp/fake-binary` | exit 0，不调用 curl/cosign，输出含本地模式不校验提示 |
| V8 | 语言 | `DOUGONG_LANG=zh` / `en` 各跑 F3、F4、F9 | 输出语言正确，无未翻译串 |
| V9 | 管道非交互 | `printf ... \| DOUGONG_LANG=en bash install.sh`（桩环境） | 不读取 stdin 提问，正常按 env 分支执行 |

> 上述 V1~V9 属修复轮验证项；**本设计轮未执行**（未改代码）。V3 依赖外网与 cosign，若修复轮环境不具备，报告须明确写「未验证」而非假设通过。

### 3.7 需要同步的文档点

| 文件 | 改动 |
|------|------|
| `README.md:90` | 「安装脚本只做 sha256 校验，**签名需要手动校验**」改为「安装脚本默认同时校验 sha256 与 Sigstore 签名（需本机有 `cosign`）；缺失时可显式 `DOUGONG_SKIP_SIGSTORE=1` 跳过签名，sha256 始终校验」。手工命令区精简为指向 `SECURITY.md` 的摘要（或保留一条最小示例 + 链接） |
| `README.md:113` | 「v0.6.10 及更早」→「v0.6.11 及更早（v0.7.0 之前）」 |
| `README.md:123-129` | 文档列表新增 `SECURITY.md`（漏洞报告渠道、支持版本、发布签名校验） |
| `CONTRIBUTING.md:172` | 用户校验指向 `SECURITY.md`「发布签名校验」；同步提醒：改 `release.yml` 顶部身份/颁发方时需同步 `SECURITY.md`、`README.md`、`install.sh`、`backend/internal/service/panel/updatetypes.go` |
| `.github/workflows/release.yml:13`、`:59`、`:85` 与 `.github/actions/sigstore-sign/action.yml:3`、`:47` 注释 | 把「README『校验发布包』/ README 里的命令」更新为「SECURITY.md『发布签名校验』」，避免指针失效（仅注释，不改 workflow 行为） |
| `docs/RELEASING.md`（可选） | 第五节 checklist 第 7 项可补「Release 附件含 3 个 `.sigstore.json`，且 `install.sh` 网络模式对新 Release 验签通过」；不强制本轮改 |
| `CHANGELOG.md` | 本轮不单独改；v0.8.1 发版时在「安装与升级 / 升级注意」写清：`install.sh` 默认验签、缺 cosign 的提示与 `DOUGONG_SKIP_SIGSTORE=1` 语义（见 §8 待跟进） |

---

## 4. SECURITY.md 设计

### 4.1 文件位置与头部

- 路径：仓库根 `SECURITY.md`（GitHub Security 页面自动识别）。
- 语言：中文正文；命令与专有名词保留英文。
- 头部属性表：

```markdown
# 安全策略 / Security Policy

| 属性 | 值 |
|------|-----|
| 适用项目 | 斗拱 Dougong 面板（github.com/xyztony999/dougong） |
| 最后更新 | 2026-12-21 |
| 适用范围 | 面板二进制、install.sh、发布产物与签名工作流 |
```

### 4.2 章节结构与内容要点

#### 一、漏洞报告（Reporting a Vulnerability）

- **首选渠道（私密）**：GitHub 仓库 Security 页的「Report a vulnerability」（私密漏洞报告 / Security Advisory）：`https://github.com/xyztony999/dougong/security/advisories/new`。**不要**在公开 issue 里贴漏洞细节、利用代码或用户数据。
- **渠道不可用时的兜底**：开一个不含细节的 issue，说明希望走私密渠道并请维护者开启/联系；不要在公开区展开细节。不虚构邮箱等未确认联系方式。
- **报告请包含**：面板版本（`dougong version`）、操作系统与架构、安装/升级方式（`install.sh`、面板内在线更新或本地二进制）、受影响的接口或文件、复现步骤或最小验证（示例主机名用 `example.com`、示例 IP 用 `203.0.113.10`，去掉真实凭据/日志敏感行）、影响评估、如有可附修复建议。
- **处理与披露**：维护者尽力在 7 个自然日内确认收到；修复版本与披露时间按影响和复杂度协调，修复发布前不公开细节；修复后在 CHANGELOG/Release 说明（如报告者希望署名可注明）。暂无漏洞赏金计划。
- **测试边界（授权范围）**：只在你拥有或获得明确授权的实例上测试；不访问他人数据；不进行拒绝服务、社会工程、物理攻击或针对第三方服务的大规模扫描。
- **范围**：
  - 在范围内：面板 Go 二进制与前端、`install.sh`、`.github/workflows/release.yml` 与签名/发布产物、默认配置的安全边界（认证、会话、入口路径、权限、审计、命令执行）。
  - 通常不在范围内：面板所管理的第三方软件自身漏洞（nginx / MySQL / Redis / Docker 等，请报给上游，也欢迎告知以便升级适配）；第三方依赖漏洞（请同时报上游并在本项目登记）；用户自行改坏的配置；已停止支持的旧版本；未授权环境或纯理论无实际影响的报告。

#### 二、支持版本（Supported Versions）

| 版本 | 是否接受安全修复 |
|------|------------------|
| v0.8.x 最新 Release（截至 2026-12-21 为 v0.8.0；v0.8.1 发布后以最新 Release 为准） | 支持：在最新 Release 上修复并发布 |
| v0.7.x 及更早 | 不支持：不单独回补，请先升级到最新版本复测 |

- 说明：项目处于 `0.x` 单机面板阶段，只维护最新发布版本；升级方式见 README「安装与升级」（重跑 `install.sh`，数据目录 `/var/lib/dougong` 不动）。

#### 三、发布签名校验（Verifying Release Signatures）

- **发布产物**：每个 Release 附 `dougong-linux-amd64.tar.gz`、`dougong-linux-arm64.tar.gz`、`sha256sums.txt`，以及三者各自的 `<文件名>.sigstore.json`（Sigstore 签名包：证书 + 签名 + 透明日志证明）。
- **签名方式**：Sigstore 无密钥签名，由 GitHub Actions OIDC 身份完成（`.github/workflows/release.yml`，cosign v3.1.6）；仓库不保存任何私钥。
- **身份与颁发方**（必须写全、精确匹配、不用通配）：
  - `certificate-identity`：`https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/<版本 tag>`（如 `...@refs/tags/v0.8.0`）
  - `certificate-oidc-issuer`：`https://token.actions.githubusercontent.com`
- **版本边界**：v0.7.0 起的 Release 有 `*.sigstore.json`；v0.6.11 及更早没有签名包，只能做 sha256 校验。签名包与 `sha256sums.txt` 由同一发布工作流生成。
- **`install.sh` 的行为**：
  - 网络安装/升级默认校验：**先 sha256（始终执行）→ 再 Sigstore 校验安装包自身签名包**。
  - 缺少 `cosign`：报错中止，给出安装指引；确需在当前环境安装时可显式设置 `DOUGONG_SKIP_SIGSTORE=1` 跳过签名校验（**sha256 仍会校验**），并打印警告。示例：
    ```bash
    curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh \
      | sudo DOUGONG_SKIP_SIGSTORE=1 bash
    ```
  - 签名校验失败（篡改、身份不符、cosign 过旧、信任根不可达）：一律中止安装，不会自动跳过；脚本不会自动下载或安装 `cosign`。
  - 本地二进制模式 `bash install.sh ./dougong-linux-amd64` 不做 sha256 / Sigstore 校验（文件由用户自行提供），请自行确认来源。
  - 镜像（`DOUGONG_MIRROR`）只加速传输：签名仍按 GitHub Release 工作流身份校验；镜像需同步 `.sigstore.json`；镜像也可能影响「最新版本」查询结果，需要确定版本可信时请直连 GitHub 或使用 `DOUGONG_VERSION=<tag>`。
  - 面板内在线更新（Linux + systemd 托管）使用同一身份/颁发方口径，但由编译期依赖的 sigstore-go 与内嵌信任根离线校验，不依赖本机 `cosign`。
- **手工校验**（把 `TAG` 换成实际版本 tag，如 `v0.8.0`）：
  ```bash
  TAG=v0.8.0
  BASE="https://github.com/xyztony999/dougong/releases/download/$TAG"
  mkdir -p dougong-verify && cd dougong-verify
  curl -fsSLO "$BASE/dougong-linux-amd64.tar.gz"
  curl -fsSLO "$BASE/sha256sums.txt"
  curl -fsSLO "$BASE/dougong-linux-amd64.tar.gz.sigstore.json"

  # 1) 校验安装包自己的签名（install.sh 默认路径）：失败即停止
  cosign verify-blob dougong-linux-amd64.tar.gz \
    --bundle dougong-linux-amd64.tar.gz.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/$TAG" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"

  # 2) 用 sha256sums.txt 核对安装包（两组命令都要执行）
  sha256sum -c sha256sums.txt --ignore-missing
  ```
  也可以先校验 `sha256sums.txt` 自身签名再核对安装包（等价链路）：
  ```bash
  curl -fsSLO "$BASE/sha256sums.txt.sigstore.json"
  cosign verify-blob sha256sums.txt \
    --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/$TAG" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  sha256sum -c sha256sums.txt --ignore-missing
  ```
- **环境要求**：`cosign` 安装见 `https://github.com/sigstore/cosign`；首次校验需联网获取 Sigstore 信任根（TUF / 透明日志）；版本旧于 v0.7.0 的 Release 只能做 sha256 校验。

#### 四、其他安全说明（简短）

- 面板的安全设计要点（审计、零遥测、命令参数数组、配置写入回滚等）见 README「安全设计」；依赖/仓库漏洞扫描由 CI 的 `govulncheck` 与 `npm audit` 承担（高危/严重阻断，见 `.github/workflows/ci.yml`）。

### 4.3 与现有文档的口径一致

- 身份/颁发方字符串必须与以下位置逐字一致，修改时同一提交同步：
  1. `.github/workflows/release.yml:15-16`
  2. `backend/internal/service/panel/updatetypes.go:93-94`
  3. `install.sh` 新增常量与 `SIGSTORE_IDENTITY` 拼接
  4. `SECURITY.md` 与本报告引用的手工命令
- 支持版本表的「最新 Release」需在发版时更新日期/版本号（可随 CHANGELOG 发版检查单一并复核）。

### 4.4 SECURITY.md 验证项（修复轮执行）

| # | 检查 | 命令 / 方法 | 期望 |
|---|------|-------------|------|
| S1 | 身份/颁发方一致 | `grep -rn "refs/tags\|token.actions.githubusercontent.com" SECURITY.md README.md install.sh .github/workflows/release.yml backend/internal/service/panel/updatetypes.go` 人工比对 | 四处身份模板与颁发方逐字一致，无通配 `.*` |
| S2 | 版本边界一致 | 与 `CHANGELOG.md:393`、`git tag --list` 顺序核对 | 写「v0.7.0 起有签名；v0.6.11 及更早没有」 |
| S3 | 无敏感信息 | 人工通读 + `grep -nE "([0-9]{1,3}\.){3}[0-9]{1,3}" SECURITY.md` | 无真实服务器 IP/域名/凭据；示例仅 `example.com` / `203.0.113.10`；URL 仅公开 GitHub/Sigstore 地址 |
| S4 | 链接与不可裁剪内容 | 检查 Markdown 链接、命令块闭合；通读确认没有遗留待办或未完成标记 | 0 命中；报告渠道/支持版本/签名说明三节齐全 |
| S5 | README 指针 | 检查 README:90/113/123-129、CONTRIBUTING:172 已更新 | 与 SECURITY.md 不矛盾 |

---

## 5. 3 位 hex fallback（`#666`）清理设计

### 5.1 定位清单（工作区当前，4 处）

| # | 文件:行 | 现状 | 替换为 | 依据 |
|---|---------|------|--------|------|
| H1 | `frontend/src/views/database-mgmt/mysql/components/RowInsertModal.vue:88` | `.hint { color: var(--dg-text-secondary, #666); }` | `color: var(--dg-text-3);` | `--dg-text-secondary` 不在 `theme.ts:249-268` 的令牌键集内，实际永远命中 `#666`；同仓 `.hint` 统一用 `--dg-text-3`（如 `DeployRemoveModal.vue:140`、`DeployResultModal.vue:195`、`AppProjectsPane.vue:796`）；修正后暗色也得到 `text-3` 对比度 |
| H2 | `frontend/src/views/monitoring/components/AlertRulesModal.vue:239` | `.note,.hint,.empty,.sub { color: var(--n-text-color-3, #666); }` | `color: var(--dg-text-3);` | `theme.ts:417` `textColor3 = t.text3`，`--dg-text-3` 与 Naive 语义同源且是视图层标准令牌（规格 :33） |
| H3 | `frontend/src/views/monitoring/components/NotifyLogDrawer.vue:283` | `:deep(.deleted-mark) { color: var(--n-text-color-3, #666); }` | `color: var(--dg-text-3);` | 同上；B1 新增文件，随本轮一起清理 |
| H4 | `frontend/src/views/monitoring/components/NotifyChannelDrawer.vue:931` | `:deep(.muted) { color: var(--n-text-color-3, #666); }` | `color: var(--dg-text-3);` | 同上；B1 新增文件 |

### 5.2 与 D0「两处」的差异说明

- D0（2026-12-20）写「清理两处 3 位 hex fallback（#666）」；`git grep -n "#666" HEAD -- frontend/src` 在已提交基线（`bc86fa5`）上确实只有 2 处：H1、H2。
- 当前工作区 B1 增量新增了未跟踪文件 `NotifyChannelDrawer.vue`、`NotifyLogDrawer.vue`（`git status` 显示 `??`），两文件各带一处同样的 `var(--n-text-color-3, #666)`，使实查总数变为 4 处。
- 取合理默认：**4 处全部清理**（同一模式、同一替换口径，避免新增文件在发版前遗留回归）；实施时以 `git grep` 复扫结果为准，若 B1 期间再新增同类写法一并清理。

### 5.3 守卫加固（防止再漏）

修改 `frontend/src/__tests__/themeControlRoom.test.ts`：

1. **扩展硬编码色正则**（`:434`）：
   ```ts
   const HARDCODED = /#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})\b|rgba?\(/
   ```
   同步更新文件头注释 `:12-13` 与 `:436` 的 describe 文案（把 `#[0-9a-fA-F]{6}` 改为包含 3 位 hex 的说明）。`\b` 保证 6 位 hex 不会被 3 位分支截断误报（如 `#F1EDE5` 的第 4 个字符仍是 hex 字符，不构成词边界）。
2. **新增未定义 `--dg-*` 令牌守卫**（建议同文件新增一个 `it`）：以 `DG_CSS_VARS` 六套的键集并集 + `DG_FONT_VARS` 键集为定义集，扫描 `views/components/layouts` 中 `var\((--dg-[a-z0-9-]+)` 的引用，断言全部存在。当前落实后 0 未定义引用；这条守卫直接抓 `--dg-text-secondary` 这类拼写错误。
3. 既有 EnvLogo 豁免（`:431-432`）不变；全量扫描确认 EnvLogo 无 3 位 hex 命中。

### 5.4 验证计划（修复轮执行）

| # | 检查 | 命令 | 期望 |
|---|------|------|------|
| C1 | 3 位 hex 复扫 | `grep -rnE "#[0-9a-fA-F]{3}([^0-9a-fA-F]|$)" frontend/src --include="*.vue" --include="*.ts" --include="*.css"` | 0 命中（清理前 4 处） |
| C2 | 主题守卫单测 | `cd frontend && npx vitest run src/__tests__/themeControlRoom.test.ts` | 全过（含扩展后的硬编码色断言与新令牌守卫） |
| C3 | 类型检查 + 构建（F-06） | `cd frontend && npm run build`（`vue-tsc --noEmit && vite build`） | exit 0 |
| C4 | 前端全量单测（建议） | `cd frontend && npx vitest run` | 全过（收集用例数写入修复报告） |
| C5 | 内嵌产物同步 | `rm -rf backend/web/dist && cp -r frontend/dist backend/web/dist && touch backend/web/dist/.gitkeep`（与 `Makefile:13-17` 同构；`backend/web/dist` 除 `.gitkeep` 外被 `.gitignore:10` 忽略） | 本地/e2e 使用最新构建产物；不产生应提交的生成文件 |
| C6 | 后端嵌入构建冒烟（建议） | `cd backend && go build ./...` | exit 0（仅验证嵌入目录可用，后端无逻辑改动） |

> 说明：H1~H4 仅改 CSS 颜色令牌，不涉及模板、文案、接口与逻辑，无需 e2e 专用用例；C1~C3 为必须项，C4~C6 为修复轮建议项（若时间不允许，至少跑 C1~C3 并在报告注明 C4~C6 未跑）。

---

## 6. 修复轮实施顺序（给下一阶段执行者）

1. **先改 `install.sh`**（§3.2~§3.3）：按定位加入双语文案、常量、前置 cosign/跳过分支、版本格式校验、sha256 失败提示、bundle 下载与 `cosign verify-blob`；`bash -n install.sh` 与 V4~V9 桩矩阵、V3 真实签名校验（环境允许时）逐一跑并留存输出。
2. **新建 `SECURITY.md`**（§4.2）：按四节结构落盘；同步更新 `README.md:90/113/123-129`、`CONTRIBUTING.md:172`、workflow/action 注释指针（§3.7）；执行 S1~S5。
3. **清理前端 4 处 `#666`**（§5.1）并扩展 `themeControlRoom.test.ts` 守卫（§5.3）；执行 C1~C3（建议 C4~C6）；同步 `backend/web/dist`。
4. **回写报告与索引**：在本报告文末「更新记录」追加修复轮记录（或另写 `fix-install-security-2026-12-21.md` 并在本报告指向）；按 `fix` skill 报告要求写「改了什么 / 验证了什么 / 没验证什么」；更新 `INDEX.md` 对应 note（只改 status/note）。

---

## 7. 待复核（无 ADR 明确结论的设计默认）

| # | 事项 | 采用默认 | 说明 / 备选 |
|---|------|----------|-------------|
| P1 | install.sh 验哪份签名包 | 校验 `dougong-linux-amd64.tar.gz` 自身的 `.sigstore.json` | 与 `panel-core` 在线更新及 `prd-panel-core.md:187` 口径一致；备选是只验 `sha256sums.txt.sigstore.json`（同样能传递认证安装包），默认不重复验两份；如复核要求两份都验，增加一次小文件下载与一次 cosign 调用即可 |
| P2 | `DOUGONG_SKIP_SIGSTORE` 取值与是否也允许 cosign 存在时跳过 | 仅严格 `=1` 生效；cosign 存在时也允许显式跳过（打印警告）；验签失败分支不自动提示跳过 | 与 D0「显式跳过」一致；若希望「只有缺 cosign 才可跳过」，可在前置检查里增加 `command -v cosign` 分支判断，但会削弱运维排障时显式逃生口的可预期性 |
| P3 | SECURITY.md 漏洞报告渠道 | GitHub 私密漏洞报告（`/security/advisories/new`），无邮箱兜底；7 个自然日内尽力确认；无赏金 | 仓库未提供维护者邮箱，不虚构联系方式；如需专用安全邮箱或不同 SLA，由维护者补充 |
| P4 | 支持版本范围 | 仅最新 `v0.8.x` Release 接受安全修复，不做旧版本回补 | 单机 0.x 面板、单 main 分支策略；若维护者承诺 N-1 次版本支持需改表 |
| P5 | 首个签名版本订正 | v0.7.0（v0.6.11 及更早无签名包） | 证据见 §2.1；同步订正 README:113，避免把 v0.6.11 误当有签名或误当 v0.6.10 同一批 |
| P6 | D0「两处 #666」与实况 4 处 | 清理全部 4 处，并在修复报告记录差异 | 后两处是 B1 新增未跟踪文件引入，同模式同替换 |
| P7 | README 与 SECURITY.md 的重复命令 | SECURITY.md 为权威完整版，README 摘要 + 链接 | 避免两处命令漂移；若希望 README 保留完整命令，可保持现状并加「以 SECURITY.md 为准」同步声明 |
| P8 | install.sh 版本格式校验 | 新增 `^v[0-9][0-9A-Za-z._+-]*$` 校验 | 当前所有 Release tag 均符合；失败提前给出清晰错误。若未来 tag 命名变化需同步放宽 |
| P9 | 是否新增 install.sh CI 检查 | 本轮不加 CI；列待跟进 | 现 `integration.yml` 只走本地二进制模式，未覆盖网络+验签路径；是否加 shellcheck/桩测试任务由维护者决定 |

---

## 8. 未验证项与待跟进

- **本设计轮未执行**：未修改 `install.sh` / 前端 / `SECURITY.md` / README；未运行 `bash -n install.sh`、shellcheck、容器桩测试、真实 `cosign verify-blob`、`npm run build`、`vitest run`。这些均属修复轮验证项（§3.6 / §4.4 / §5.4）。
- **本设计轮已执行**：§2.3 的只读扫描与 `engine-cli check`（11 pass / 0 warn / 0 fail）。
- **待跟进**：
  1. 修复轮需在具备网络的 Linux 环境验证真实 Release 的 `cosign verify-blob` 命令（V3）；若无法执行，交付报告必须如实标注「未验证」。
  2. `integration.yml` 仅用 `bash install.sh ./binary` 本地模式（`integration-env.sh:174`），不覆盖网络验签；建议后续由维护者决定是否增加 Linux 桩环境测试或签名演练联动。
  3. v0.8.1 发版前在 `CHANGELOG.md` 写清 `install.sh` 默认验签、`DOUGONG_SKIP_SIGSTORE=1` 语义与旧版本边界；`docs/RELEASING.md` 可将签名包与 `install.sh` 验签加入发版 checklist。
  4. 工作区存在 B1~B5 未提交改动（含本报告引用的 4 处 `#666` 所在两个 B1 新文件）；修复轮提交/发版时注意不要把无关改动混入同一提交（按 CONTRIBUTING 提交规范）。

---

## 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.0 | 2026-12-21 | 首版：B6 设计/修复计划——`install.sh` Sigstore 默认验签与缺 cosign 逃生口、`SECURITY.md` 设计、4 处 `#666` 清理与主题守卫加固；含现状取证、执行顺序、失败分支、兼容性、验证命令与 9 项待复核 |
| v1.1 | 2026-12-21 | B6 修复轮实施：`install.sh` 默认 Sigstore 验签与缺 cosign 逃生口、新建 `SECURITY.md` 并同步 README/CONTRIBUTING/工作流注释指针、清理 4 处 `#666` 并扩展主题守卫；`bash -n` 与受影响前端测试通过；真实 cosign 验签与桩矩阵未执行（见修复返回） |
