# Gate 2 验证报告 — 代码→交付门控（panel-core · 新版本登录后弹窗提醒增量 v3.12 · 第 2 轮修复后复验）

**模块**：panel-core（面板基座 · api v3.12 / PageSpec admin v1.16 / readonly v1.14 / 前端调用契约 v1.1：登录后新版本提醒 + `POST /panel/system/update-check` 响应 additive 扩展 `releaseNotes` / `releaseNotesTruncated` / `releaseUrl`）
**扫描路径**：`D:\Project\dougong-panel\backend`、`D:\Project\dougong-panel\frontend`、`D:\Project\dougong-panel\e2e`（附仓根 `D:\Project\dougong-panel` 的 `.gitignore` / `git status` / 敏感面 / dist 产物检查、变更文档扫描）
**扫描时间**：2027-01-02（第 2 轮修复后复验）
**契约基线**：`02-detailed/api/api-panel-core.md` v3.12（§3.4 常量 :273-275、§4.1.4 update-check 详情 :442、增量 v3.12 :732-882）+ `02-detailed/api/panel-core-frontend-contract.md` v1.1（§11 :242-462）+ PageSpec `interaction/admin/panel-core/panel-core.md` v1.16（Action 表 :26-52、Card 8 自动下载 :288-296、§7 :371-372）/ `interaction/readonly/panel-core/panel-core.md` v1.14（Action 11 + 负空间 12 :40、§8 readonly 负空间 :88）
**激活链**：engine-rules `ER-01`~`ER-05` 与 `GR-01`~`GR-06`（`C:\Users\zhang\.zcode\cli\plugins\cache\ai-project-engine-market\ai-project-engine\1.2612.3.2\payload\rules\engine-rules.md`）⊕ go-vue3 栈规则 `backend-rules.md`（G-01~G-08 与 §1~§7）与 `frontend-rules.md`（F-01~F-07 与 §1~§5）（`C:\Users\zhang\.ai-project-engine\stacks\go-vue3\rules\`；仓内 `.claude/.profile-mounts.json` 同层挂载）⊕ 业务规则（`profiles/dougong-panel/rules` 不存在，不适用）
**执行者**：交付检查员（只查不改；仅写本报告与 `workspace/INDEX.md` 对应行）
**判定**：**WARN**（CRITICAL 0 / 契约断裂 0 / 适用检查项 29/29 通过 / WARN 1 残余 W-02 / INFO 4；第 1 轮 C-01 与 W-01、W-02 主项保持闭环）

> 本报告为第 2 轮修复后复验，覆盖同名前序报告。对照第 1 轮修复后状态核验：panel-core 交付面文件（后端/前端源码、`.gitignore`、`frontend/dist`、`backend/web/dist`、`backend/dougong.exe`、`e2e/tests/login-update-prompt.spec.ts`、`e2e/README.md`）mtime 全部未变；仅 `e2e/test-results/.last-run.json` 于 16:35:39 被更新为 `{"status":"passed","failedTests":[]}`（第 2 轮修复轮运行记录，未记录用例数，本轮开始时读取；本轮实跑新增 spec 后该文件被本轮运行覆盖为同样 passed）。并行 help 增量文档（`domain-model.md` v1.43、`prd-help.md`、`doc-center.json`，属 help 官网发布任务）在 16:34~16:35 修改，已做 ER-04/ER-05 只读扫描（无敏感/无 AI 味），不计入 panel-core 判定。

---

## 0. 已执行命令与结果摘要（本轮复验实跑）

| # | 命令（本轮实跑，cwd 见命令） | 结果 |
|---|------------------------------|------|
| E1 | 脚本声明：`go build ./... && go vet ./...`（ask 给出，go-vue3，脚本运行） | **exitCode=0**（本轮未复跑全量构建） |
| E2 | `gofmt -l backend/internal/service/panel/updatecheck.go backend/internal/service/panel/updatecheck_release_test.go backend/internal/service/panel/consts.go backend/internal/service/panel/dto.go backend/internal/service/panel/ports.go backend/internal/api/panel/handler.go backend/internal/api/panel/module_test.go backend/internal/api/panel/v312_test.go` | 无输出，exit 0 |
| E3 | `cd backend && go test -count=1 -run 'TestUpdateCheck\|TestNormalizeRelease\|TestGitHubReleaseSource' ./internal/service/panel/ ./internal/api/panel/` | `ok internal/service/panel 0.685s` / `ok internal/api/panel 0.515s`，exit 0 |
| E4 | `cd frontend && npx vue-tsc --noEmit` | exit 0（无输出） |
| E5 | `cd frontend && npx vitest run src/__tests__/panelLoginUpdateApi.test.ts src/stores/__tests__/panelLoginUpdate.test.ts src/views/panel-core/__tests__/loginUpdatePrompt.test.ts src/views/panel-core/__tests__/onlineUpdate.test.ts src/views/panel-core/settings/__tests__/menuVisibilityCard.test.ts src/stores/__tests__/panel.test.ts src/stores/__tests__/panelMenuPrefs.test.ts src/stores/__tests__/panelUpdate.test.ts` | **8 files / 98 tests 全过**（新增 3 文件 45 用例：panelLoginUpdateApi 10 / panelLoginUpdate 15 / loginUpdatePrompt 20；修改 5 文件 53 用例；Start 16:37:31，Duration 3.11s），exit 0 |
| E6 | Python 机械核对：`api-panel-core.md` §4.1.4 ↔ `routes.go` ↔ `api/panel.ts` ↔ PageSpec admin/readonly Action | API **23** = routes **23** = 前端 `request` **23** = admin Action **23**（四者集合相等）；readonly **11** 为子集（负空间 12 = 23−11）；`/panel/system/update-check` POST 三处均在位 |
| E7 | 字段 / 常量 / 错误码 / 枚举核对 | 响应 8 键两侧同形（`currentVersion`/`latestVersion`/`updateAvailable`/`checkedAt`/`canDownload`/`releaseNotes`/`releaseNotesTruncated`/`releaseUrl`）；常量 8000 / 1048576 / 2048 三侧同值；`git status --short` 无 errcode / enums / migrations 改动（零新错误码、零新枚举、零 DDL/迁移/权限键/审计码/配置键） |
| E8 | 后端规则 grep：G-01~G-08 + §1/§5 附加扫描（`cd backend`，见 §2.1） | 交付面 0 违例；命中均为存量基线（见 §2.1） |
| E9 | 前端规则 grep：F-01~F-07 + §4 附加扫描（`cd frontend`，见 §3.1） | F-01~F-07 全过；F-02/F-04 仅测试负向断言命中；新组件 0 硬编码 hex；新增/修改文件 0 emoji/`！` |
| E10 | ER-04 文案扫描与逐条人读 | 新增文案 0 emoji / 0 `！` / 0 太棒/恭喜/系统腔；后端 `grep -rnE "msg\]\|message\]\|Msg\][^,]*[！!]\|🎉\|✨\|太棒\|恭喜" --include="*.go" backend \| grep -v _test` **0 命中** |
| E11 | ER-05 敏感扫描：`git status --short`、`.gitignore`、`git check-ignore`、`.wrangler` 存在性、`git ls-files`、交付文件凭据、账号 ID 全仓检索、新增文档行扫描 | **PASS**：`.wrangler/` 不存在（`ls -d .wrangler` → No such file）；根 `.gitignore:38` 为 `.wrangler/`，`git check-ignore -v .wrangler/cache/wrangler-account.json` → `.gitignore:38:.wrangler/`（命中）；`git status --short \| grep -iE "\.env\|wrangler\|\.pem$\|\.key$\|id_rsa\|cookies"` 无命中；全仓（排除 .git/node_modules/dist/.mimosa/.zcode）检索原账号 ID **0 命中**；交付代码/测试/新 e2e/文档 0 真实凭据（唯一口令样式命中为 e2e 本地临时只读账号占位 `e2e/tests/login-update-prompt.spec.ts:264`，用例内创建、finally 删除，仅用于临时数据目录）；`git diff` 新增文档行扫描仅章节号 `2.1.10.1`/`2.1.10.2` 与保留段地址，无真实 IP/邮箱/凭据 |
| E12 | 产物只读对比：`diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` + 新文案/引用扫描 + mtime | **exit 0（0 行差异）**；两侧各 **274** 文件（不含 `.gitkeep`）；两侧 `index.html` 同引用 `assets/index-Bkz5vWPV.js`；`发现新版本` 双端均命中 `assets/MainLayout-B0pWgapM.js` / `assets/index-Bkz5vWPV.js`；mtime 保持：`frontend/dist/index.html` 16:25:54、`backend/web/dist/index.html` 16:25:59、`backend/dougong.exe` 16:26:06 |
| E13 | 浏览器 e2e：`cd e2e && npx playwright test --list`；`cd e2e && E2E_BROWSER_CHANNEL=msedge npx playwright test tests/login-update-prompt.spec.ts`；`.last-run.json` 只读核对 | `--list` exit 0 → **29 tests in 6 files**；本轮开始时读取 `e2e/test-results/.last-run.json`：mtime 16:35:39、`{"status":"passed","failedTests":[]}`（第 2 轮修复轮运行记录，未记录用例数）；本轮实跑新增 spec → **3 passed (12.3s)**，exit 0（随后 `.last-run.json` 由本轮运行写为 passed）；全量 29 用例未由本轮复跑（§8） |
| E14 | 覆盖率门槛检索：`grep -rniE "coverage\|覆盖率" README.md docs/RELEASING.md docs/*.md` | 未发现门槛声明 → §4 写「覆盖率未测（项目未声明门槛）」 |
| E15 | 占位符/草稿扫描（`TODO/FIXME/TBD/XXX/待补/待填/占位`）覆盖新增/修改代码、测试与 e2e spec | 0 命中 |
| E16 | Profile 绑定核对：`.claude/settings.json`（`ACTIVE_PROFILE=dougong-panel` / `ACTIVE_STACKS=go-vue3`）、`.claude/.profile-mounts.json`、`profiles/dougong-panel/profile.yaml` | 已读，绑定在位 |
| E17 | 文件改动态核对（第 2 轮） | 对照第 1 轮修复后状态：panel-core 交付面文件 mtime 全部未变（源码 16:00:58~16:06:39；`.gitignore` 16:23:00；dist/exe 16:25:54~16:26:06；e2e spec/README 16:28:17~20）；仅 `e2e/test-results/.last-run.json` 于 16:35:39 更新为 passed；`frontend/tasks.md`（16:07:50）与 `backend/tasks.md`（16:11:03）未变；并行 help 文档改动见页首说明 |

**本轮未执行项（详见 §8）**：`go test ./...` / `make test`（后端全量）、`vitest run` 全量、`vite build`（避免改写产物）、Playwright 全量 29 用例（本轮仅实跑新增 `login-update-prompt.spec.ts` 3 用例）、Linux 实机、三主题×暗亮 / 键盘与屏幕阅读器 / 移动端人工验收、覆盖率统计（项目未声明门槛）。

---

## 1. 编译与执行门控

| 门控 | 命令 | 结果 |
|------|------|------|
| Go 编译 + 静态检查（脚本声明） | `go build ./... && go vet ./...`（go-vue3，脚本运行） | **exitCode=0**（ask 给出；本轮未复跑） |
| gofmt（本轮） | `gofmt -l`（8 个变更/新增 Go 文件，E2） | 无输出，exit 0 |
| 后端定向测试（本轮） | `go test -count=1 -run 'TestUpdateCheck\|TestNormalizeRelease\|TestGitHubReleaseSource' ./internal/service/panel/ ./internal/api/panel/`（E3） | 2 包 `ok`（0.685s / 0.515s）；`go vet ./...` 已含 `_test.go` 类型检查 |
| 前端类型检查（本轮） | `cd frontend && npx vue-tsc --noEmit`（E4） | exit 0（无输出） |
| 前端定向测试（本轮） | 8 个新增/修改测试文件（E5） | **8 files / 98 tests 全过** |
| 前端构建产物（本轮只读核对） | `diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` | **exit 0（0 行差异）**；274=274；同引用 `index-Bkz5vWPV.js`；双端含新弹窗 chunk；mtime 16:25:54 / 16:25:59 / `backend/dougong.exe` 16:26:06（W-01 保持闭环）；`vite build` 未由本轮复跑 |
| 浏览器 e2e（本轮定向实跑） | `cd e2e && E2E_BROWSER_CHANNEL=msedge npx playwright test tests/login-update-prompt.spec.ts`（E13） | **3 passed (12.3s)**，exit 0；`--list` 29 tests in 6 files；全量 29 用例未复跑（§8） |
| 全仓测试套件 | `go test ./...` / 全量 `vitest run` | **未执行**（按 ask 不重跑全量套件，§8） |

---

## 2. 后端规则扫描（激活链组装）

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| ER-01 | 叠加原则（引擎静态文本禁 profile 专名） | N/A | 约束对象为 `.claude/` 与 `engine/` 静态文本；本增量未改引擎静态文本 |
| ER-02 | 槽位纪律 | N/A | 同上 |
| ER-03 | 绑定第 0 步 | PASS | 已读 `.claude/settings.json`（`ACTIVE_PROFILE=dougong-panel`、`ACTIVE_STACKS=go-vue3`）、`.claude/.profile-mounts.json`（go-vue3 两层规则挂载）、`profiles/dougong-panel/profile.yaml`（E16） |
| ER-04 | 人话文案（禁 emoji/感叹号堆叠/空洞夸赞/系统腔） | PASS | 后端本增量无新用户可见错误消息（复用既有 `PANEL_004`「更新检查未开启」/`PANEL_005`「版本源不可达，可稍后手动重试」，`frontend/src/types/panel.ts:61-62`）；G-08 grep 0 命中；前端新增 11 条 i18n 文案逐条人读直白（`en-US/core.ts:333,953-962`）；变更文档 emoji/`！`/太棒/恭喜 0 命中（E10） |
| ER-05 | 敏感信息零明文、零入库 | PASS | ① `.wrangler/` 已删除（`ls -d .wrangler` → No such file）；根 `.gitignore:38` 追加 `.wrangler/`，`git check-ignore -v .wrangler/cache/wrangler-account.json` → `.gitignore:38:.wrangler/`；`git status --short` 无 `.wrangler` 条目；全仓（排除 .git/node_modules/dist/.mimosa/.zcode）检索原账号 ID **0 命中**；`git ls-files` 无 wrangler、从未入库、无需改写历史；② 交付面：`PRIVATE KEY` 命中均为存量测试占位/注释与既有报告文字（如 `service/panel/cert_normalize_test.go:60-64`、`HttpsCard.vue:568` placeholder）；交付代码/测试/新 e2e/文档 0 真实凭据；唯一口令样式命中为 e2e 本地临时只读账号占位 `e2e/tests/login-update-prompt.spec.ts:264`（用例内创建、finally 删除）；交付代码 IP 仅既有回环默认 `127.0.0.1`/`::1`（`types/panel.ts:944,947`）；URL 仅公开 `https://api.github.com` / 公开 GitHub 发布链接 / 测试占位 `example.com`；新变更文档（help 系列 + site-deploy 澄清 + domain-model v1.43/prd-help）IP 仅保留段 `203.0.113.10` 与章节号、凭据 0（E11） |
| GR-01 | 代码提交前必须执行激活层规则扫描 | PASS | 已按激活链执行 engine ER-03~05 + GR-01~06、go-vue3 backend G-01~G-08 / frontend F-01~F-07 全量只读 grep 与读码（§2 / §3）；CRITICAL 0 |
| GR-02 | 代码变更必须编译通过 | PASS | 脚本 `go build ./... && go vet ./...` exitCode=0（E1）；`gofmt -l` 0（E2）；定向测试 2 包 ok（E3）；`vue-tsc --noEmit` exit 0（E4） |
| GR-03 | 新增/修改接口必须补 E2E 测试（完整链路） | PASS | 后端 HTTP 全栈 `backend/internal/api/panel/v312_test.go:80` `TestUpdateCheckReleaseHTTP`（本轮实跑通过）+ service 表驱动 `updatecheck_release_test.go` 8 函数（E3）；浏览器级 `e2e/tests/login-update-prompt.spec.ts:124,214,261` 3 用例（管理员弹窗/稍后/刷新不重弹/再登录开始更新→自动下载一次；canDownload=false；readonly 不弹窗不发请求），**本轮实跑 3 passed (12.3s)**（E13）；`e2e/README.md` 已有说明行；`--list` 29 tests/6 files |
| GR-04 | 测试代码必须编译通过 | PASS | `go vet ./...`（含 `_test.go`）exit 0；定向 `go test` 编译实跑通过（E3）；`vue-tsc --noEmit` 覆盖新增/修改 `.test.ts` exit 0（E4）；定向 vitest 8 文件 98 用例全过（E5）；`--list` 与实跑对 e2e TypeScript 编译通过（E13） |
| GR-05 | 前后端契约必须逐一对齐 | PASS | 23 接口四方 0 差（§5.1）；update-check 响应 8 字段 / 3 常量 / 权限 / CSRF / 错误码 / 零新增枚举逐项一致（§5.2~§5.4） |
| GR-06 | 前后端对齐检查必须在标记前端任务完成前执行并记录结果 | PASS | §5 记录全部对齐结果与机械集合核对证据 |

### 2.1 backend-rules（go-vue3）扫描清单 G-01~G-08（本轮实跑）

| # | 检查 | 结果 | 证据（本轮实跑命令与输出） |
|---|------|------|------------------------------|
| G-01 | 无 shell 拼接 | PASS（交付面 0） | 交付文件 `exec.Command` 0 命中；全仓 `grep -rnE "exec\.Command(Weak)?Context?\(.+\"(-c\|/c)\"" --include="*.go" backend`（排除 `cmd/noshellcheck/testdata`）仅 1 命中存量 `internal/adapter/cronx/runner.go:145`（argv 数组，前序登记豁免）；非 testdata 非测试 `exec.Command` 仅 `cmd/dougong/cli.go:72`（systemctl 参数数组）与 `cmd/noshellcheck/detect.go` 检测器自身 |
| G-02 | 无 SQL 拼接 | PASS（交付面 0） | `grep -rnEi "Sprintf\(.+(SELECT\|INSERT\|UPDATE\|DELETE)" --include="*.go" backend` 仅 1 命中存量 `internal/adapter/dbpostgres/gateway.go:344`；交付文件 0；`update_test.go:256,282,310` 为签名身份/长度串非 SQL |
| G-03 | 无硬编码凭据 | PASS（交付面 0） | 全仓非测试 `grep -rnEi "(password\|secret\|token\|apikey)\s*=\s*\"[^\"]{8,}\""` 仅存量 `service/firewall/zone.go:27` `%%DROP%%` 与 `service/serversecurity/consts.go:115` `prohibit-password`；交付文件 0 |
| G-04 | SQL 只在 store 层 | PASS（交付面 0） | 交付文件 `grep -rnE "(SELECT\|INSERT\|UPDATE\|DELETE) "` 0 命中；`internal/service/panel/*.go`（非测试）0 命中；层外命中均为存量基线 |
| G-05 | 无 panic 滥用 | PASS（交付面 0） | 全仓非测试 `panic(` 仅 `internal/api/server.go:78` 启动期 embed 不变式；交付文件 0 |
| G-06 | goroutine 有退出路径 | PASS（交付面 0；存量未重审） | 交付文件 `go func` 0 命中（`updatecheck.go` 全同步外呼）；全仓命中为存量 `cmd/dougong/main.go` 18 处 + `adapter/dockerx/{exec.go:133,logs.go:165}` + `api/dockermgmt/handler_ws.go:86` + `service/appmgmt/health.go:350` + `service/appmgmt/quickdeploy/tasks.go:194`（前序基线） |
| G-07 | 编译+vet+test 全绿 | PASS（后端；全量 test 未跑，按 ask） | 脚本 `go build ./... && go vet ./...` exitCode=0（E1）；`gofmt -l` 0（E2）；定向 `go test` 2 包 ok（E3）；全量 `go test ./...` 未执行（§8） |
| G-08 | 用户可见错误消息无 AI 味（无 emoji/`！`，说清原因与出路） | PASS | `grep -rnE "msg\]\|message\]\|Msg\][^,]*[！!]\|🎉\|✨\|太棒\|恭喜" --include="*.go" backend \| grep -v _test` **0 命中**；本增量后端无新用户可见文案（沿用既有 errcode 中英成对消息） |

**backend-rules §1.1~§7 附加条款（交付面核对）**

| 条款 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| §1.1-a/b | 禁止 handler/service `panic`；错误 `%w` 包装 | PASS | 交付面 `panic(` 0；新增错误包装全部 `%w`（`updatecheck.go:26,85,88,94,135,138,178,180,185,233,239,247,251,255,264,275`）；handler 薄壳 `response.Fail/OK`（`handler.go:232-240`） |
| §1.1-c | 禁止 `_ = err`（🔴） | PASS（交付面 0） | 全仓非测试仅存量 `service/panel/updateenv.go:371`；交付面 0 |
| §1.1-d | 非测试代码无 `fmt.Println/Printf` | PASS（交付面 0） | 全仓仅存量 `cmd/dougong/main.go:135`（version 输出）；交付面 0 |
| §1.1-e | 导出符号 doc comment；ctx 首参 | PASS | `consts.go:48-57`、`ports.go:74-82`、`dto.go:186-196`；`UpdateCheck(ctx)`（`updatecheck.go:23`）、`LatestVersion(ctx)`/`LatestRelease(ctx)`（:261,:272） |
| §1.1-f | 错误包装保上下文 | PASS | `fetchLatestReleaseInfo`（:81-97）`%w` 包装；`readLimitedBody` 超限明确报错（:137-139） |
| §1.2 | 并发/共享状态 | PASS | 新增代码无 goroutine、无共享可变状态（纯函数） |
| §2 | 安全硬约束（shell/SQL/凭据/路径逃逸/输入校验） | PASS | 交付面无 exec/SQL/凭据/路径操作；`readLimitedBody` `io.LimitReader(maxBytes+1)` 限 1 MiB（`updatecheck.go:132-141`、`consts.go:53`）；`normalizeReleaseURL` 仅 https+host 非空且 ≤2048 字符（:118-128）；update-check 无请求体输入 |
| §3 | 分层单向；SQL 只在 store；`pkg/` 无业务 | PASS | `api/panel/handler.go:232-240` → `service/panel/updatecheck.go:23`；无 store SQL 新增；接口定义在消费方 `ports.go:26-28,86-88` |
| §4 | 统一包络；路由分组中间件顺序；无公开端点 | PASS | `response.OK/Fail`；update-check 仍挂 `update` 组 `CsrfGuard + RequirePerm(panel.update)`（`routes.go:74-75`）；`CheckedAt` RFC3339（`v312_test.go:172` 断言）；无金额字段 |
| §5 | slog 结构化；无敏感字段日志；配置 | PASS | 新增 `slog.InfoContext`/`WarnContext`（`updatecheck.go:34,42,46,57` 等）不输出响应体原文；`log.Print*` 0；无新配置项 |
| §6 | 错误消息说清原因与出路、不直出内部术语 | PASS | 本增量无新用户可见错误消息；既有 `PANEL_004`/`PANEL_005` 前端文案直白（`types/panel.ts:61-62`）；内部细节仅进日志 |
| §7 | 前端产物内嵌（`web/dist` 变更后先构建前端） | **PASS（W-01 保持闭环）** | `diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` **exit 0（0 行差异）**；274=274；两侧 `index.html` 同引用 `assets/index-Bkz5vWPV.js`；双端均含 `发现新版本`（`MainLayout-B0pWgapM.js`/`index-Bkz5vWPV.js`）；mtime 16:25:54 / 16:25:59 / `backend/dougong.exe` 16:26:06（E12） |

---

## 3. 前端规则扫描

| 规则分组 | 通过/总数 | 状态 |
|------|----------|------|
| go-vue3 frontend-rules F-01~F-07（`.claude/rules/frontend-rules.md` §6） | 7/7 | PASS（F-06：`vue-tsc --noEmit` exit 0；`vite build` 未由本轮复跑，dist 已重建并与内嵌同步） |
| frontend-rules §5 单测门禁 | 8/8 文件、98/98 用例 | PASS（E5） |
| frontend-rules §1~§5 附加条款（Naive UI / api 层 / 文案 / i18n / 可访问性） | 全部适用项通过 | PASS |

### 3.1 前端 Gate 2 扫描清单 F-01~F-07（本轮实跑）

| # | 检查 | 结果 | 证据（本轮实跑命令与输出） |
|---|------|------|------|
| F-01 | 无 Options API（`<script setup>`） | PASS | `grep -rLn "script setup" --include="*.vue" src/`（cwd `frontend`）**0 命中**；`NewVersionDialog.vue:1` `<script setup lang="ts">` |
| F-02 | 无裸 `any` | PASS | `grep -rnE "(:\s*any\|as any)" --include="*.ts" --include="*.vue" src/` 仅 2 命中且均为测试负向断言字符串（`menuVisibilityCard.test.ts:105`、`security.test.ts:394`）；新增/修改文件 0 |
| F-03 | 请求只走 api 层（views/components 无 fetch/axios） | PASS | `grep -rnE "(axios\|fetch)\(" --include="*.vue" src/views src/components` **0 命中**；`NewVersionDialog.vue` 只读 `panelStore`；`UpdateCheckCard.vue` 经 `@/api/panel` / store；`api/panel.ts:148-153` 走 `request()` |
| F-04 | 无混入其他组件库 | PASS | `grep -rnE "from '(antd\|element\|element-plus\|ant-design-vue)'" src/` 仅 1 命中为测试负向断言 `deploy.test.ts:936`；新组件仅 Naive UI（`n-modal`/`n-tag`/`n-alert`/`n-button`，`NewVersionDialog.vue:68-129`） |
| F-05 | 无原生 alert/confirm | PASS | `grep -rnE "(^\|\W)(alert\|confirm)\(" --include="*.vue" src/` **0 命中**；`*.ts` 非测试 0 命中 |
| F-06 | typecheck + build 全绿 | PASS | `npx vue-tsc --noEmit` **exit 0**（E4）；`frontend/dist` 16:25:54 重建（早于本轮、晚于全部前端源码），含新弹窗 chunk，与 `backend/web/dist` diff 0（E12）；`vite build` 未由本轮复跑 |
| F-07 | 用户可见文案无 AI 味（emoji/感叹号堆叠/夸赞/系统腔） | PASS | 新增文案逐条人读：`NewVersionDialog.vue`「发现新版本」「当前版本 → 新版本」「更新说明」「内容过长，已截断」「本次发布未提供更新说明」「在 GitHub 查看」「需先在设置页开启在线更新」「前往设置页」「开始更新」「稍后」；`UpdateCheckCard.vue:54`「开启后管理员登录时会自动检查一次，也可手动检查」；`en-US/core.ts:333,953-962` 中英成对无中文；新增/修改文件 `！\|🎉\|✨\|太棒\|恭喜\|操作成功\|成功完成\|发生错误\|未知错误` 扫描 0 命中；既有 F-07 广域 grep 命中（737 行）均为存量 `message.success/error/warning` 调用 |

### 3.2 frontend-rules §1~§5 附加条款（交付面核对）

| 条款 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| §1.1/§1.2 | `<script setup>` / 类型约束 / 模板简单表达式 | PASS | `NewVersionDialog.vue:1`；`types/panel.ts:352-378,571-580` 类型化；`NewVersionDialog.vue:36-45` 全部 `computed`；`UpdateCheckCard.vue:45` `defineProps<{ detail: PanelConfigDetail }>()`（既有） |
| §1.2 | 组件与导入：Naive UI 唯一组件库 | PASS | 新组件仅 Naive UI；`NewVersionDialog.vue` 位于 `src/components/`，按 PageSpec admin v1.16 与前端契约 v1.1 §11.7 定稿命名（非组件库二次封装） |
| §2 | 目录结构：api 层唯一出口；store 跨页面共享；views 局部组件 | PASS | `api/panel.ts:148-153`（零新增 API 函数，仍 23 request）；`stores/panel.ts:88-90,181-226`、`stores/auth.ts:46-49,60`、`MainLayout.vue:70,269,456`、`components/NewVersionDialog.vue`、`views/.../UpdateCheckCard.vue:256-273` |
| §3 | API 层：入参/返回 TS 类型；错误统一拦截器 | PASS | `updateCheckRun(options: { silent?: boolean } = {}): Promise<UpdateCheckResultData>`（`api/panel.ts:148`）；`http.ts:88-101` `silent` 抑制业务错误全局提示、`AUTH_001/002` 仍走既有全局跳登录（契约 §11.10）；命名沿用既有 `updateCheckRun`（§11.4） |
| §4.1 | 主题变量、不硬编码六位 hex | PASS | `NewVersionDialog.vue` 仅 `var(--dg-text-2)` / `var(--dg-line)` / `var(--dg-surface-0)` / `var(--dg-accent-nav)` / `var(--dg-text-1)` / `var(--dg-font-mono)`，`grep -nE "#[0-9a-fA-F]{6}"` 0 命中（测试 `loginUpdatePrompt.test.ts:256` 同断言）；全 views 命中仅存量 `EnvLogo.vue:15-24` 品牌色 |
| §4.3/§4.4 | 表单校验/反馈：useMessage/useDialog；loading/空态/错误可重试 | PASS / N.A. | 新弹窗非表单提交（按钮按 `canDownload` 禁用）；`n-modal` + `n-alert` + `n-tag`；`UpdateCheckCard.vue` 复用既有 `useMessage()` 与错误处理（PANEL_016/017，:207-215） |
| §4.5 | 定时器清理（面板专项） | PASS | 本增量未新增 `setInterval/setTimeout`；`UpdateCheckCard.vue` 既有轮询仍 `onUnmounted` 清理（:225-231,243-246,276-280），新增 `unmounted` 守卫（:263-269） |
| §4.6 / i18n | 中英文案成对、无回退中文 | PASS | `loginUpdatePrompt.test.ts:299-329` 校验 `NewVersionDialog`/`UpdateCheckCard` 全部 `t()` 键在 `EN_US_DICT` 有英文且不含中文（本轮实跑通过）；新增键 `en-US/core.ts:333,953-962` |
| §5 | typecheck 不绿不得报告完成；禁止硬编码后端地址 | PASS | `vue-tsc --noEmit` exit 0；请求相对路径（`api/panel.ts:149`） |
| §5 单测门禁 | 新增/修改测试与既有守卫通过 | PASS | E5：8 文件 98 用例全过（`loginUpdatePrompt.test.ts` 20、`panelLoginUpdate.test.ts` 15、`panelLoginUpdateApi.test.ts` 10、`onlineUpdate.test.ts` 14、`menuVisibilityCard.test.ts` 14、`panelMenuPrefs.test.ts` 9、`panelUpdate.test.ts` 6、`panel.test.ts` 10） |

### 3.3 新增/修改实现与 e2e 只读核对

- **触发落点**：`authStore.applySession` 调 `panelStore.markLoginUpdatePending()`（`stores/auth.ts:46-49`），`reset()` 调 `resetLoginUpdatePrompt()`（:60）；`probeCurrent` 不调用 `applySession`；`MainLayout.vue:268-270` `onMounted` 与 `loadMenu`/`loadMenuPrefs` 并行调用 `runLoginUpdateCheck()`，`<new-version-dialog />` 单实例根级（:456）。
- **store 逻辑**：`runLoginUpdateCheck`（`stores/panel.ts:192-202`）先判 pending → 同步清零 → `isAdmin` 判定 → `fetchUpdateCheckRun({ silent: true })` → `updateAvailable === true` 才置 `loginUpdateNotice` → `catch {}` 静默；`consumeUpdateAutoDownload`（:215-220）读取并清零后返回原值；`resetLoginUpdatePrompt`（:222-226）清三项；全部内存态，测试 `loginUpdatePrompt.test.ts:129-138` 断言不写 `localStorage`/`sessionStorage`/`indexedDB`/`document.cookie`。
- **弹窗**：`NewVersionDialog.vue:29-34` `v-model:show` 桥接 `loginUpdateNotice !== null`，ESC/遮罩/关闭按钮与「稍后」等价（:61-64）；`:96-101` `{{ notes }}` 纯文本 + `white-space: pre-wrap`（:186），无 `v-html`/`innerHTML`/`marked`；`:104-112` 仅 `releaseLinkAvailable` 非 null 时渲染外链（`target="_blank" rel="noopener noreferrer"`）；`:48-53` 「开始更新」关闭弹窗 → `requestUpdateAutoDownload()` → `/settings?tab=update`；`:56-59` 「前往设置页」只跳转；`:114-116` `canDownload=false` 提示；`:72,75-76` `aria-labelledby` + `auto-focus`/`trap-focus`（Naive `BodyWrapper.mjs:274,284` 输出 `aria-modal="true"`）。
- **设置页衔接**：`UpdateCheckCard.vue:265-269` 挂载 → `loadUpdateStatus()` → `unmounted` 守卫 → `maybeAutoDownload()`：消费一次标记 → `updateAutoDownloadAllowed(panelStore.updateStatus, props.detail.onlineUpdate?.enabled)`（`types/panel.ts:571-580`）→ `await onDownload()`（复用 `updateDownload()` + 2s 轮询 + PANEL_016/017 处理）。
- **新增 e2e**：`e2e/tests/login-update-prompt.spec.ts`（312 行，3 用例）——① `:124` 管理员：登录后弹窗（`#new-version-dialog-title`、版本对照、发布说明纯文本且 HTML 不解析/脚本不执行、https 外链 `rel`、`稍后` 关闭、刷新不重弹且 update-check 仅 1 次、登出再登录点「开始更新」→ `/settings?tab=update` 且 `POST /panel/update/download` 恰 1 次）；② `:214` `canDownload=false`：按钮禁用 + 提示 + 「前往设置页」不下载；③ `:261` readonly：不弹窗、不发 update-check（临时账号 finally 清理）。`e2e/README.md` 已新增说明行。**本轮实跑 3 passed (12.3s)**；`--list` 29 tests in 6 files（E13）。
- **开关文案**：`UpdateCheckCard.vue:53-55` 开启确认文案改为「开启后管理员登录时会自动检查一次，也可手动检查」；旧文案仅剩测试负向断言与 `en-US/core.ts:676` 孤立词典项（见 I-03）。

---

## 4. 测试覆盖率

**覆盖率未测（项目未声明门槛）**。本轮检索 `README.md` / `docs/RELEASING.md` / `docs/*.md`（`grep -rniE "coverage|覆盖率"`，E14）未发现门槛声明，按 validation SKILL §3 不报数、不自行定硬指标。

---

## 5. 前后端接口对齐

| 编号 | 检查项 | 结果 |
|------|--------|------|
| AL-001 | 后端接口路径 vs API 文档 | PASS |
| AL-002 | 前端 Action 调用路径 vs 后端接口路径 | PASS |
| AL-003 | 接口入参/返回字段 vs 前端字段 | PASS |
| AL-004 | 枚举值前后端一致 | PASS |
| AL-005 | 错误码前端可识别 | PASS |

### 5.1 23 接口三方对照（api §4.1.4 ↔ §3.3 ↔ routes.go ↔ api/panel.ts ↔ PageSpec）

- `api-panel-core.md` §4.1.4 解析 **23** 条 HTTP 接口，`routes.go` 注册 **23** 条（`sess` 8 GET + `own` 3 POST + `settings` 3 POST + `cert` 5 POST + `update` 4 POST），双向集合差 `set()`（E6）。
- `frontend/src/api/panel.ts` 解析 **23** 个 `request(...)` 调用，路径+方法与 API 集合差均为 `set()`（E6）；本增量**零新增 API 函数**，`updateCheckRun` 仍为 `POST /panel/system/update-check`（`:148-153`），`updateDownload`/`updateStatus`/`configDetail` 零变化。
- PageSpec `admin/panel-core/panel-core.md` Action 表 **23** 条与 API 23/23 全等（:26-52）；`readonly/panel-core/panel-core.md` **11** 条为 API 子集（差 12 = 负空间，含 `updateCheckRun`/`updateDownload`，:40）。
- 权限/CSRF：契约 §3.3 `POST /panel/system/update-check` admin ✓ / readonly ✗（AUTH_008）且 CSRF ✓；实现 `routes.go:74-75` `update` 组 `CsrfGuard + RequirePerm(panel.update)` 不变；`v312_test.go:120-146` 实测未登录 AUTH_001 / 缺 CSRF AUTH_003 / readonly 与自定义角色 AUTH_008 且零外呼。
- 本增量接口数 23 不变（`v312_test.go:90-94` 断言 `len(engine.Routes()) == 23`，本轮实跑通过）。

### 5.2 字段 / 常量 / 逻辑对齐（update-check v3.12）

| 项 | 契约（api v3.12 / 前端契约 v1.1 / PageSpec） | 后端 | 前端 |
|----|------------------------------|------|------|
| 响应 data 8 键 | 旧 5 字段不变 + additive 恒下发 `releaseNotes:string\|null`、`releaseNotesTruncated:boolean`、`releaseUrl:string\|null`（api §A :744-752、§4.1.4 :442；前端契约 §11.2-11.3 :255-318） | `dto.go:178-197` json tag 全同形；`updatecheck.go:61-74` 无新版本三字段 nil/false/nil；`v312_test.go:155-167` 断言恰 8 键、:207-210 断言 null/false/null | `types/panel.ts:352-365` 8 字段（`latestVersion: string \| null`、新三字段可选 `?` 兼容旧后端） |
| `releaseNotes` 语义 | 去首尾空白；空/缺失→null；按 Unicode 码点截断至 8000，超出 `truncated=true`，不追加省略号；`updateAvailable=false`→null；不落库 | `normalizeReleaseNotes`（`updatecheck.go:102-113`，`[]rune` 截断）；`UpdateCheckReleaseNotesMaxChars=8000`（`consts.go:50`）；测试 `updatecheck_release_test.go:78-180` 覆盖空/空白/边界/多字节/截断 | 弹窗 `notes` 纯文本渲染（`NewVersionDialog.vue:38-43,96-101`）；截断提示 `t('内容过长，已截断')` |
| `releaseUrl` 语义 | 去首尾空白；仅 https 绝对 URL（scheme=https 且 host 非空）、≤2048 字符；其余→null；无新版本→null | `normalizeReleaseURL`（`updatecheck.go:118-128`：`url.Parse` + `EqualFold(scheme,"https")` + `Host != ""` + `utf8.RuneCountInString <= 2048`）；`consts.go:56`；测试 :184-223 覆盖 http/javascript/data/相对/协议相对/空/无 host/超长 | `releaseLinkAvailable`（`types/panel.ts:372-378`）再防御；`NewVersionDialog.vue:104-112` 仅非 null 渲染 `<a>`；测试 `panelLoginUpdateApi.test.ts:111-135` |
| 响应体上限 | `UPDATE_CHECK_RESPONSE_MAX_BYTES=1048576`（1 MiB），超限/解码失败→PANEL_005 不重试（api :274,:819,:831） | `readLimitedBody`（`updatecheck.go:132-141`，`io.LimitReader(max+1)`）；`HTTPVersionSource`、`GitHubReleaseSource.fetchLatest` 均使用（:178,:249）；`consts.go:53`；测试 :257-295 | — |
| 同一响应读取 | 版本源 latest 同一响应读 `tag_name`/`body`/`html_url`，不新增外呼（api §4.1.4、§F :853） | `fetchLatestReleaseInfo`（`updatecheck.go:81-97`）优先 `ReleaseSource.LatestRelease`（`ports.go:74-88`；`fetchLatest` :218-258 单次 GET 解析 `releasePayload` :206-214）；仅 `VersionSource` 旧适配器回落 `LatestVersion` 三字段 null/false/null；测试 `updatecheck_release_test.go:46-74` 断言仅 1 次请求、:227-253 旧适配器 | — |
| 触发/门控 | 两渠道共用同一接口；仅 admin；每次登录一次、刷新不重复、退出重登再触发、失败静默不重试；update_check=0→PANEL_004 零外呼；无新版本不弹窗；不写偏好存储（api §A :792-812；前端契约 §11.5-11.6；PageSpec admin §7 :371） | `updatecheck.go:23-75`（门控不变）；`v312_test.go:124-129,234-241` 实测零外呼/不重试/无审计 | `stores/panel.ts:181-226`；`stores/auth.ts:46-49,60`；`MainLayout.vue:268-270`；`NewVersionDialog.vue`；`UpdateCheckCard.vue:256-269`；单测 35 用例 + e2e 3 用例 |
| 常量 | 8000 / 1048576 / 2048（api :273-275） | `consts.go:50,53,56` 同值 | 前端无重复常量 |
| 页面行为 | 弹窗标题/版本对照/可滚动纯文本/截断与空态兜底/https 外链新窗 `rel="noopener noreferrer"`/开始更新/稍后/前往设置页/canDownload 禁用提示；设置页 Card 8 开关确认文案 + 自动下载判定（PageSpec admin :288-296,:371-372；前端契约 §11.7-11.9） | — | `NewVersionDialog.vue:67-129`；`UpdateCheckCard.vue:53-55,256-273`；`types/panel.ts:571-580`；`loginUpdatePrompt.test.ts` + `e2e/tests/login-update-prompt.spec.ts` 逐项覆盖 |

### 5.3 错误码对齐（AL-005）

- 本增量**零新增错误码**（api §B :814-826；`git status` 无 `errcode` 改动）：复用 `PANEL_004`/`PANEL_005`/`PANEL_016`/`PANEL_017`/`AUTH_001`~`003`/`AUTH_008`/`AUTH_012`/`INTERNAL`。
- 后端：`update_check=0` → `ErrUpdateCheckDisabled`（PANEL_004，`updatecheck.go:29`）；版本源不可达/超时/格式不符/超 1 MiB/解码失败 → `ErrUpdateCheckFailed`（PANEL_005，:35,:43,:47,:58）；权限 `RequirePerm(panel.update)` → AUTH_008；CSRF → AUTH_003（`v312_test.go` 实证）。
- 前端：`http.ts:88-101` `silent=true` 业务错误全部静默（登录后自动检查），`AUTH_001/002` 仍按既有拦截器清会话并跳登录；手动检查不传参 → `http.ts:127-129` `PANEL_ERROR_TEXT` 提示 `PANEL_004`「更新检查未开启」/ `PANEL_005`「版本源不可达，可稍后手动重试」（`types/panel.ts:61-62`）；测试 `panelLoginUpdateApi.test.ts:92-108`；`UpdateCheckCard.vue:206-215` 自动下载被拒复用 PANEL_016/017 既有处理。

### 5.4 枚举对齐（AL-004）

- 本增量**零新增、零扩值**（api §C :828-832）：`git status` 无 `frontend/src/types/enums.ts`、`backend/internal/errcode`、迁移文件改动；`panel_update_state` 等既有引用无新取值；发布说明/发布链接为自由文本与 URL 字符串，非枚举值。

---

## 6. 安全与文案专项取证（摘要）

- **ER-04 人话文案**：后端无新用户可见文案（复用既有 PANEL_004/005 中英成对文案）；前端新增 11 条 i18n 键（`en-US/core.ts:333,953-962`）直白、说清结果与下一步；新增/修改文件与新增 e2e spec 扫描 0 emoji/`！`/太棒/恭喜/系统腔；变更文档扫描 0 命中（E10）。
- **ER-05 敏感信息**：
  - **C-01 保持闭环**：`.wrangler/` 不存在（`ls -d .wrangler` → No such file）；根 `.gitignore:38` 为 `.wrangler/`（`git check-ignore -v` 命中 `.gitignore:38:.wrangler/`）；`git status --short` 无 `.wrangler`；全仓（排除 .git/node_modules/dist/.mimosa/.zcode）检索原账号 ID 0 命中（本报告不复述具体值）；从未入库，无需改写历史。
  - 交付面：`PRIVATE KEY` 命中均为存量测试占位/注释与既有报告文字；交付代码/测试/新 e2e/变更文档 0 真实凭据；e2e 新建临时只读账号占位口令 `e2e/tests/login-update-prompt.spec.ts:264`（用例内创建、finally 删除，仅 Playwright 临时数据目录）；交付代码 IP 仅 `types/panel.ts:944,947` 回环默认值；URL 仅公开 `https://api.github.com`、公开 GitHub 发布链接与测试占位 `example.com`；新变更文档（help 系列 + site-deploy 澄清 + domain-model v1.43 / prd-help）IP 仅保留段 `203.0.113.10` 与章节号、凭据 0；`git status --short` 无 `.env*`/`*.pem`/`*.key`/`id_rsa`/`cookies`（E11）。
- **越权/隔离**：`update-check` 仍 admin + CSRF（`routes.go:74-75`）；只读/自定义角色不触发自动检查（`stores/panel.ts:196` + 服务端 AUTH_008 双保险，`v312_test.go:139-146`；e2e readonly 用例本轮实跑通过）。
- **不写审计/不持久化**：update-check 不落审计（`v312_test.go:149,184-187`）；弹窗/标记全部 Pinia 内存态（`stores/panel.ts:88-90`，单测断言零本地存储）。
- **发布说明安全渲染**：`NewVersionDialog.vue:97` `{{ notes }}` 文本插值 + `pre-wrap`，无 `v-html`/`innerHTML`；e2e 实测 HTML 样例不产生 `.notes-text script/b` 元素且 `window.__xss` 未定义（`e2e/tests/login-update-prompt.spec.ts:159-161`）；外链仅 https 且 `rel="noopener noreferrer"`。

---

## 7. 违规与建议清单

### 7.1 CRITICAL（阻断交付）

**无**。

### 7.2 历史问题闭环核验

| 原编号 | 原问题 | 当前证据（本轮复核） | 状态 |
|--------|--------|----------------------|------|
| C-01（CRITICAL，第 1 轮） | 仓库根 `.wrangler/` 未忽略、含 Cloudflare 账号 ID 与账号名/邮箱明文（ER-05） | `.wrangler/` 不存在（`ls -d .wrangler` → No such file）；根 `.gitignore:38` 追加 `.wrangler/`；`git check-ignore -v .wrangler/cache/wrangler-account.json` → **`.gitignore:38:.wrangler/`**；`git status --short` 无 `.wrangler`；全仓检索原账号 ID **0 命中**；`git ls-files` 无 wrangler、无历史记录 | **保持闭环** |
| W-01（WARN，第 1 轮） | `backend/web/dist` 内嵌前端未同步（旧 12-29 构建） | `diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` **exit 0（0 行差异）**；274=274；双端 `index.html` 同引用 `assets/index-Bkz5vWPV.js`；双端均含 `发现新版本`（`MainLayout-B0pWgapM.js`/`index-Bkz5vWPV.js`）；mtime 16:25:54 / 16:25:59 / `backend/dougong.exe` 16:26:06（E12） | **保持闭环** |
| W-02（WARN，第 1 轮） | 浏览器级 e2e 未补/未跑、全链路未联调 | `e2e/tests/login-update-prompt.spec.ts`（3 用例）+ `e2e/README.md` 在库；`--list` 29 tests/6 files；本轮实跑新增 spec **3 passed (12.3s)**；本轮开始时读取 `.last-run.json` 16:35:39 记 passed（修复轮运行记录，未记录用例数） | **主项保持闭环**；残余见 §7.3 |

### 7.3 WARN（非阻断，残余未验证面）

| 编号 | 位置 / 检查项 | 问题与证据 | 建议 |
|------|---------------|------------|------|
| W-02（残） | `frontend/tasks.md:1759`；e2e 全量套件 | ① 人工验收未做：三主题（木构 / 靛蓝 / 明亮）× 暗 / 亮、键盘 / 屏幕阅读器、移动端窄屏实测未执行（`frontend/tasks.md:1759` 仍标注「留待集成与 Gate 2」；第 2 轮修复未改动该文件，mtime 16:07:50 未变；本轮仅自动化 e2e 3 用例 + 单测覆盖）；② Playwright 全量 29 用例本轮未复跑（按 ask 不重跑全量套件；本轮仅实跑新增 `login-update-prompt.spec.ts` 3 用例通过；`.last-run.json` 在修复轮 16:35:39 记 passed，未记录用例数，随后由本轮 3 用例运行覆盖为 passed） | 集成阶段补做三主题×暗亮 / 键盘与屏幕阅读器 / 移动端窄屏人工验收并记录；需要全量回归时执行 `make e2e`（29 用例）记录结果 |

### 7.4 INFO（不影响判定；未处理，延续）

| 编号 | 位置 | 说明 |
|------|------|------|
| I-01 | `backend/internal/api/panel/routes.go:34`；`handler.go:1` | 注释数字过期：`routes.go:31-35` 写「POST 13 项 admin+CSRF」，实测 admin POST 为 **12** 项（settings 3 + cert 5 + update 4）；`handler.go:1` 包注释仍写「10 接口 … api-panel-core.md v2.0」（存量）。纯注释 |
| I-02 | `backend/internal/service/panel/ports.go:23-25` | `VersionSource` 注释仍写「源标识与清单格式未锁定——prd 待对齐-1，main 暂不装配实现，触发即 PANEL_005」，与 `GitHubReleaseSource` 已装配不符（纯注释） |
| I-03 | `frontend/src/i18n/locales/en-US/core.ts:676` | 旧文案键 `'默认关闭；开启后仅在手动点击「检查更新」时发起一次外呼，面板自身不会自动外呼。'` 在 `frontend/src` 中未被引用（孤立词条），建议删除以免误用旧口径 |
| I-04 | `frontend/src/views/panel-core/settings/components/UpdateCheckCard.vue:90` | 注释仍写「检查更新（I-P05 双重门控：开关开启 + admin 显式点击；单次外呼，无自动重试 D-P09）」，未含 v1.16 登录后自动检查（纯注释） |

---

## 8. 未执行 / 范围声明

- **未执行**：`go test ./...` / `make test`（后端全量，项目需 WSL 交叉编译环境；按 ask 不重跑全量套件）；`vitest run` 全量；`vite build`（避免改写产物；只读核对 `frontend/dist` 16:25:54 重建与 `backend/web/dist` diff 0）；Playwright **全量** 29 用例（本轮仅实跑新增 `login-update-prompt.spec.ts` 3 用例，3 passed；全量未复跑）；Linux 实机 / 真实浏览器 / 三主题×暗亮 / 键盘与屏幕阅读器 / 移动端人工验收；覆盖率统计（项目未声明门槛）。
- **已执行**：脚本声明的 `go build ./... && go vet ./...`（exitCode=0，ask 给出）；`gofmt -l`（8 文件，0 输出）；后端定向 `go test`（2 包 ok）；`vue-tsc --noEmit`（exit 0）；前端定向 vitest（8 文件 98 用例全过）；`npx playwright test --list`（29 tests/6 files）；`E2E_BROWSER_CHANNEL=msedge npx playwright test tests/login-update-prompt.spec.ts`（3 passed，12.3s）；契约/路由/前端函数/PageSpec 机械集合核对（0 差）；backend G-01~G-08 + §1/§5 附加 grep；frontend F-01~F-07 + §4 附加 grep；ER-04 文案扫描与逐条人读；ER-05 敏感扫描（`.wrangler/` 不存在 + `.gitignore:38` 命中 + `git status` + 全仓账号 ID 检索 + 交付文件/文档）；dist 产物只读对比（diff 0 / 274=274 / 同引用 / 双端含新 chunk）；文件改动态核对（E17）。
- **范围边界**：判定对象为 panel-core v3.12 新版本登录后弹窗提醒增量代码及其第 1 轮修复面（`.gitignore`、删除 `.wrangler/`、`frontend/dist`→`backend/web/dist` 同步、`backend/dougong.exe` 重建、`e2e/tests/login-update-prompt.spec.ts` + `e2e/README.md`）；第 2 轮修复轮未检出 panel-core 相关文件改动（仅 `.last-run.json` 16:35:39 更新）；本轮 `git status` 同时含 help 官网发布增量文档（`application-arch-help.md` / `business-arch-help.md` / `function-list-help.md` / `prd-help.md` / `domain-model.md` v1.43 / `doc-center.json` / `d0-clarification-site-deploy-2027-01-02.md`，属并行任务），已做 ER-04/ER-05 只读扫描（0 真实凭据/0 AI 味），不计入 panel-core 交付判定；未改动模块的存量基线命中（`cronx/runner.go:145`、`dbpostgres/gateway.go:344`、`firewall/zone.go:27`、`serversecurity/consts.go:115`、`updateenv.go:371`、`server.go:78`、`main.go` goroutine 等）仅登记，不计入本次交付违规。

---

## 9. 总结

**判定**：**WARN**

- 通过：**29 / 29** 适用检查项（ER-03、ER-04、ER-05、GR-01~GR-06、backend G-01~G-08、frontend F-01~F-07、AL-001~AL-005 全部通过；ER-01 / ER-02 不适用已注明）
- CRITICAL 违规：**0**
- 契约断裂：**0**（23 接口 ↔ 23 路由 ↔ 23 前端函数 ↔ PageSpec admin 23 / readonly 11 全对齐；update-check 响应 8 字段 / 3 常量 / 权限 / CSRF / 错误码 / 零新枚举逐项一致；零新错误码/枚举/DDL/迁移/权限键/审计码/配置键）
- WARN：**1** 残余（W-02 残：三主题×暗亮 / 键盘 / 屏幕阅读器 / 移动端人工验收未做；Playwright 全量 29 用例本轮未复跑，仅新增 spec 3/3 实跑通过）
- INFO：**4**（I-01~I-04，延续）
- 保持闭环：C-01（`.wrangler/` 不存在 + `.gitignore:38` 追加 `.wrangler/`，`git check-ignore` 命中，全仓账号 ID 0 命中）、W-01（`frontend/dist` ↔ `backend/web/dist` diff 0，274=274，同引用 `index-Bkz5vWPV.js`，双端含新弹窗 chunk，`backend/dougong.exe` 16:26:06 重建）、W-02 主项（`e2e/tests/login-update-prompt.spec.ts` 3 用例 + README；本轮实跑 3 passed (12.3s)；`--list` 29 tests/6 files）
- 第 2 轮修复轮改动态：未检出 panel-core 交付面文件改动；`e2e/test-results/.last-run.json` 16:35:39 更新为 passed（修复轮运行记录，未记录用例数）
- 已实跑全绿：脚本 `go build ./... && go vet ./...` exitCode=0；`gofmt -l` 0；后端定向 `go test` 2 包 ok（0.685s/0.515s）；`vue-tsc --noEmit` exit 0；前端定向 vitest 8 文件 98 用例全过；新增 e2e 3 用例通过；ER-04 文案合规；ER-05 敏感扫描 0 命中。

**结论**：第 2 轮修复后复验结果与第 1 轮修复后一致，无 CRITICAL、契约对齐 0 差、编译/类型检查/定向测试/新增浏览器 e2e 全绿、ER-04/ER-05 合规；C-01、W-01、W-02 主项保持闭环。残余 W-02（三主题×暗亮 / 键盘 / 屏幕阅读器 / 移动端人工验收未做、全量 e2e 本轮未复跑）与 INFO 4 项不阻断交付，按用户确认后可继续；若需严格收口，可在集成阶段补人工验收与全量 `make e2e` 记录后复核。

---

## 10. 主会话残余补验记录（2027-01-02，用户确认「补齐残余验证后收尾」）

- **全量 Playwright e2e**：`cd e2e && E2E_BROWSER_CHANNEL=msedge pnpm exec playwright test` → **29 passed (43.7s)**（6 个 spec：登录后新版本提醒 3、登录 3、侧栏菜单显示偏好 1、关键读操作 19、侧栏巡检 1、加载转圈 2）；无失败与重试。
- **新版本弹窗三主题 × 亮/暗、键盘与窄屏**：主会话用临时 Playwright 脚本（验收后已删除，未入库）在真实面板上以木构/靛蓝/明亮 × 亮/暗 6 组合打开弹窗并验证：`document.documentElement.style.colorScheme` 与所选明暗一致；`--dg-surface-0` / `--dg-accent-nav` 与主题令牌一致（木构 #F3EFE7/#8C3B2A、#1C1915/#D98E75；靛蓝 #EEF3FA/#1F5FBF、#0B1017/#6DB3F2；明亮 #F5F6F8/#C4553B、#121514/#D08D7B）；弹窗背景随主题变化且可见；打开后焦点进入弹窗、5 次 Tab 后焦点仍在弹窗内（焦点陷阱）、ESC 关闭；390×800 窄屏弹窗边界在视口内且页面无横向溢出（scrollWidth ≤ innerWidth）；7 张截图保存于 `E:/Temp/dg-popup-shots/{wood,indigo,bright}-{light,dark}.png` 与 `wood-dark-narrow.png`（主会话抽查 wood-light / indigo-dark / wood-dark-narrow，视觉正常）。临时脚本 1 passed (14.7s)，无 pageerror。
- **未覆盖**：屏幕阅读器（NVDA / VoiceOver 等）实机朗读未测，以 `role="dialog"` / `aria-labelledby` / 焦点陷阱自动化断言与键盘交互替代；Linux 实机未测；INFO I-01~I-04 保持未处理（注释 / 孤立旧文案键，不阻断）。
- **结论**：残余 W-02 的自动化可测部分已补齐，交付门控按用户决定关闭为完成；本记录不改变 Gate 2 第 2 轮快照 WARN 判定。
