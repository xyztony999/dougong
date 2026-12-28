# Gate 2 验证报告 — 代码→交付门控（panel-core · 侧栏菜单显示偏好增量 · 第 2 轮修复后复验）

**模块**：panel-core（面板基座 · v0.8.2 侧栏菜单显示偏好增量：`/panel/menu-prefs/get` · `/panel/menu-prefs/update` 两接口 + 侧栏隐藏过滤 + 设置页 Card 10 菜单显示）
**扫描路径**：`D:\Project\dougong-panel\backend`、`D:\Project\dougong-panel\frontend`、`D:\Project\dougong-panel\e2e`（交付面：后端 `backend/internal/service/panel/{menuprefs.go,menuprefs_test.go,menu.go}`、`backend/internal/api/panel/{menuprefs_handler.go,v082_test.go,routes.go}`；前端 `frontend/src/layouts/{menuVisibility.ts,__tests__/menuVisibility.test.ts,MainLayout.vue}`、`frontend/src/views/panel-core/settings/{index.vue,components/MenuVisibilityCard.vue,__tests__/menuVisibilityCard.test.ts}`、`frontend/src/stores/{panel.ts,auth.ts,__tests__/panelMenuPrefs.test.ts}`、`frontend/src/__tests__/panelMenuPrefsApi.test.ts`、`frontend/src/api/panel.ts`、`frontend/src/types/panel.ts`、`frontend/src/i18n/locales/en-US/core.ts`、`frontend/src/assets/fonts/*`；e2e `e2e/tests/{menu-visibility.spec.ts,read-ops.spec.ts}`、`e2e/README.md`）
**扫描时间**：2026-12-29（第 2 轮修复后复验，批次日期 2026-12-28）
**契约基线**：`02-detailed/api/api-panel-core.md` v3.11（§3.3 权限矩阵 23 行、§3.4 常量 :264-266、§4.1.4 接口清单 23 行 :383-407 与详情 :427-428、§5.2 SQL #9/#10 :512-513、增量 v3.11 :639-715）+ `02-detailed/api/panel-core-frontend-contract.md` v1.0（§9 验收清单）+ PageSpec `interaction/admin/panel-core/panel-core.md` v1.15 / `interaction/readonly/panel-core/panel-core.md` v1.13
**激活链**：engine-rules `ER-01`~`ER-04`（+ `ER-05` 敏感信息铁律）与 `GR-01`~`GR-06` ⊕ go-vue3 栈规则（`.claude/rules/backend-rules.md` G-01~G-08、`.claude/rules/frontend-rules.md` F-01~F-07；由 `.claude/.profile-mounts.json` 的 `layer: go-vue3` 挂载）⊕ 业务规则（`profiles/dougong-panel/rules` 不存在）
**执行者**：交付检查员（只查不改；仅写本报告与 `INDEX.md` 对应行）
**判定**：**FAIL**（CRITICAL 阻断 1 项：**C-01 仍未修复**——`menuVisibilityCard.test.ts:81,97` 源码断言仍与 `MenuVisibilityCard.vue` 当前模板不匹配，定向 vitest 仍 2 failed / 79 passed；第 2 轮修复未改动该组件与测试文件；W-01 保持闭环；W-02 支持面已闭环（e2e 用例/读检查在库，仓库 `.last-run.json` 记 passed 但本轮未复跑浏览器）；INFO 5 项；契约对齐 0 差）

> 说明：ask 的 Profile 绑定段写「栈规则：（栈未声明规则文件）」，但仓内 `.claude/.profile-mounts.json` 实际挂载了 go-vue3 的 `backend-rules.md` / `frontend-rules.md`（`.claude/rules/` 实存），且 ask 要求等价检查按栈规约的判定方法与只读 grep 命令执行；本报告按激活链实际生效的规则文件逐条扫描并给出证据，同时把 engine 机制项单列。复验对交付面与第 2 轮改动态重新执行只读 grep / 定向测试 / 机械核对；未执行项在 §8 如实声明。

---

## 0. 已执行命令与结果摘要（本轮复验实跑）

| # | 命令（本轮实跑） | 结果 |
|---|------------------|------|
| E1 | 脚本声明：`go build ./... && go vet ./...`（ask 给出，go-vue3） | **exitCode=0**（本轮未复跑全量构建） |
| E2 | `gofmt -l backend/internal/service/panel/menuprefs.go backend/internal/service/panel/menuprefs_test.go backend/internal/service/panel/menu.go backend/internal/api/panel/menuprefs_handler.go backend/internal/api/panel/v082_test.go backend/internal/api/panel/routes.go` | 无输出，exit 0 |
| E3 | `cd backend && go test -count=1 -run 'TestMenuPrefs' ./internal/service/panel/ ./internal/api/panel/` | `ok internal/service/panel 0.042s` / `ok internal/api/panel 0.468s`（10 个测试函数：service 8 + api 2，全 PASS） |
| E4 | `cd frontend && npx vue-tsc --noEmit` | exit 0（无输出） |
| E5 | `cd frontend && npx vitest run src/layouts/__tests__/menuVisibility.test.ts src/views/panel-core/settings/__tests__/menuVisibilityCard.test.ts src/stores/__tests__/panelMenuPrefs.test.ts src/__tests__/panelMenuPrefsApi.test.ts src/stores/__tests__/panel.test.ts src/stores/__tests__/panelUpdate.test.ts src/views/panel-core/__tests__/onlineUpdate.test.ts src/__tests__/fonts.test.ts` | **FAIL（C-01 仍在）**：`Test Files 1 failed \| 7 passed (8)`、`Tests 2 failed \| 79 passed (81)`；失败仍是 `menuVisibilityCard.test.ts:81`（期望 `:value="true" disabled`）与 `:97`（期望 `<n-card :title="t('菜单显示')">`）；单跑该文件 `Test Files 1 failed (1)`、`Tests 2 failed \| 12 passed (14)` |
| E6 | Python 机械核对：`api-panel-core.md` §4.1.4 ↔ `routes.go` ↔ `api/panel.ts` ↔ PageSpec admin/readonly Action | API **23** = routes **23** = 前端 `request` **23**，双向集合差 `set()`；admin Action 23/23 全等；readonly 11 条为子集（差 12 = 负空间） |
| E7 | 字段 / 常量 / 错误码 / 枚举核对（`menuprefs.go`、`menuprefs_handler.go`、`types/panel.ts`、`api-panel-core.md`） | `MenuPrefsView` json `hidden`/`explicit`；handler 绑定 `hidden`/`clearAll`；`panel.hiddenMenus` / `panel-settings` / `4096` 三侧一致；零新错误码 / 零新枚举 / 零 DDL（本轮代码未改动） |
| E8 | 全仓（backend / frontend/src）grep：`backend-rules` G-01~G-08、`frontend-rules` F-01~F-07、ER-04、ER-05 敏感模式 | 见 §2 / §3 / §6；G/F 规则 grep 交付面 0 CRITICAL 违例；存量基线命中同前轮；新增 e2e 文件 ER-04/05 扫描 0 命中 |
| E9 | 产物只读核对：`diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` + 资产扫描 + index.html 引用 | **exit 0（0 行差异）**；两侧均 **272** 资产；`index.html` 同引用 `assets/index-Bgc5yGSv.js` / `assets/index-j4ISyU9o.css`；两侧均含 `menu-prefs`（`index-Bgc5yGSv.js`）与 `menu-visibility-card`（`settings-LZLwkMTN.js`）；时间 2026-12-29 00:30:55/00:30:56 → **W-01 保持闭环** |
| E10 | `git status --short` 敏感文件模式检查 + 交付面私钥/凭据模式扫描 | 无 `.env*` / `.wrangler` / `*.pem` / `*.key` / `id_rsa` / `cookies` 等；`PRIVATE KEY` 0；交付面硬编码凭据模式 0 命中 |
| E11 | 新文件占位符/草稿扫描（`TODO/FIXME/TBD/XXX/待补/待填/占位`） | 新增 10 个代码/测试文件 + 新增 e2e 文件 0 命中 |
| E12 | `cd e2e && npx playwright test --list` + `e2e/test-results/.last-run.json` 只读检查 | `--list` exit 0：**26 tests in 5 files**（含 `menu-visibility.spec.ts:57` 与 `read-ops.spec.ts` 的 `GET /panel/menu-prefs/get`）；`e2e/test-results/.last-run.json`（mtime 2026-12-29 00:31:26）内容 `{"status":"passed","failedTests":[]}`——来自他方运行记录，**本轮未执行浏览器用例**，不作为本轮通过依据 |
| E13 | 文件改动核对（本轮修复面） | 第 2 轮改动仅：`frontend/dist`（00:30:55）→ `backend/web/dist`（00:30:56）重建同步、`backend/dougong.exe`（00:30:58）重建、`e2e/test-results/.last-run.json`（00:31:26）；`MenuVisibilityCard.vue`（00:21:49）与 `menuVisibilityCard.test.ts`（2026-12-28 23:40:34）**未改动** → C-01 未修复 |

**本轮未执行项（详见 §8）**：后端全量套件（`make test` / `go test ./... -race`）、前端全量 vitest、`vite build`、Playwright `make e2e` 浏览器执行（本轮仅 `--list`）、e2e 独立 TypeScript 类型检查（e2e 无 typescript devDependency）、Linux 实机冒烟、覆盖率统计（项目未声明门槛）。

---

## 1. 编译与执行门控（脚本声明 + 本轮实跑）

| 门控 | 命令 | 结果 |
|------|------|------|
| Go 编译 + 静态检查（脚本声明） | `go build ./... && go vet ./...`（go-vue3，脚本运行） | **exitCode=0**（ask 给出；本轮未复跑） |
| gofmt（本轮） | `gofmt -l`（6 个变更/新增 Go 文件） | 无输出，exit 0 |
| 后端定向测试（本轮） | `cd backend && go test -count=1 -run 'TestMenuPrefs' ./internal/service/panel/ ./internal/api/panel/` | 2 包 `ok`（0.042s / 0.468s）；`go vet ./...` 已含 `_test.go` 类型检查 |
| 前端类型检查（本轮） | `cd frontend && npx vue-tsc --noEmit` | exit 0（无输出） |
| 前端定向测试（本轮） | 见 E5（8 文件 81 用例） | **FAIL（C-01 仍在）**：1 文件 / 2 用例失败（`menuVisibilityCard.test.ts:81,97`），其余 7 文件 79 用例通过 |
| 前端构建产物 | `frontend/dist` 2026-12-29 00:30:55 重建（内容与 00:23 版一致：index 仍 `index-Bgc5yGSv.js`）；`backend/web/dist` 00:30:56 同步 | **已同步**：`diff -rq` exit 0、272=272、双端含 `menu-prefs` / `menu-visibility-card`、同引用 `index-Bgc5yGSv.js`（W-01 保持闭环）；`vite build` 未由本轮复跑（避免改写产物） |
| 浏览器 e2e 装载 | `cd e2e && npx playwright test --list` | exit 0：26 tests in 5 files（含新增 `menu-visibility.spec.ts`）；仓库 `.last-run.json` 记 passed（他方运行），**本轮未执行浏览器**（§8） |
| 全仓测试套件 | `make test` / 全量 vitest | **未执行**（按 ask 不重跑全量套件） |

---

## 2. 后端规则扫描（激活链组装）

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| ER-01 | 叠加原则（引擎静态文本禁 profile 专名） | N/A | 约束对象为 `.claude/` 与 `engine/` 静态文本；本增量未改引擎静态文本（交付面仅业务代码/文档/e2e） |
| ER-02 | 槽位纪律 | N/A | 同上；本报告与 profile 文档使用槽位/项目路径，不涉及引擎静态文本改动 |
| ER-03 | 绑定第 0 步 | PASS | 已读 `profiles/dougong-panel/profile.yaml`、`profiles/dougong-panel/CLAUDE.md`、`.claude/settings.json`（ACTIVE_PROFILE=dougong-panel / ACTIVE_STACKS=go-vue3）与 `.claude/.profile-mounts.json`（go-vue3 两层规则挂载） |
| ER-04 | 人话文案（禁 emoji/感叹号堆叠/空洞夸赞/系统腔） | PASS（注 I-04） | 新文案逐条人读：后端 `menuprefs.go:85,88,134,215`、`menuprefs_handler.go:67,72,80,132,134,137,140` 全为中英成对（`errcode.Field(field, zh, en)`，`errcode.go:119`；按请求语言选字 `errcode.go:124-135`）；前端 `MenuVisibilityCard.vue:85,88,106,109,118,127,131,139,144,149,166,195` 全部入 `i18n/locales/en-US/core.ts`（9 条新增英文，11 个 `t()` 键 0 缺失）；新增 `e2e/tests/menu-visibility.spec.ts` 中文文案/断言提示无 emoji/`！`/太棒/恭喜（扫描 0）；I-04 为 1 条可改得更具体的建议 |
| ER-05 | 敏感信息零明文、零入库 | PASS | 交付面（新增 10 个代码/测试文件 + e2e 新文件 + 变更文件 + 变更文档）无真实服务器地址/端口/账号密码/token/密钥/私钥/Cloudflare wrangler 配置：`BEGIN … PRIVATE KEY` 0；`(password\|secret\|token\|api_key)= "..."` 在交付面 0 命中；`git status` 无 `.env*`/`.wrangler`/`*.pem`/`*.key`/`cookies` 新增；新测试仅复用既有占位 `testCred = "dougong-test-only"`（`module_test.go:30`）；e2e 用例复用既有 `credentials`（环境变量覆盖，`e2e/tests/helpers.ts:10-12`）；变更文档 IP 扫描仅命中章节编号（如 `2.3.1.3`）与保留地址口径 |
| GR-01 | 代码提交前必须执行激活层规则扫描 | PASS（注 C-01 为测试门禁项） | 本轮重跑 engine（ER-03~05、GR-01~06）+ go-vue3 `backend-rules.md` G-01~G-08 + `frontend-rules.md` F-01~F-07 全量 grep 与读码（§2.1 / §3.1），交付面 G/F 规则 CRITICAL 0；契约 §3.3/§3.4/§4.1.4/§5.2 逐项核对见 §5；前端卡片单测失败记 C-01（frontend-rules §5 单测门禁 / 契约 §9） |
| GR-02 | 代码变更必须编译通过 | PASS | 脚本 `go build ./... && go vet ./...` exitCode=0（ask）；`gofmt -l` 0；定向后端测试 2 包 ok；`vue-tsc --noEmit` exit 0（§1） |
| GR-03 | 新增/修改接口必须补 E2E 测试（完整链路） | PASS（注 W-02 执行面） | 后端 HTTP 全链路：`v082_test.go:63` `TestMenuPrefsHTTP` + `:237` `TestMenuPrefsAccountIsolationAndRolesHTTP`；service 8 函数（`menuprefs_test.go:73,121,132,162,232,250,316,330`）；e2e：`e2e/tests/menu-visibility.spec.ts:57`（Card 开关隐藏 → 侧栏消失 → 显示全部恢复 + afterEach 复位）、`e2e/tests/read-ops.spec.ts:25-31` 纳入 `GET /panel/menu-prefs/get`、`e2e/README.md:9-10,92` 同步；`playwright test --list` 装载通过（26 tests/5 files，E12）；仓库 `.last-run.json` 记 passed（他方运行，本轮未复跑）→ 残 W-02 |
| GR-04 | 测试代码必须编译通过 | PASS | 脚本 `go vet ./...`（含 `_test.go` 类型检查）exit 0；本轮定向 `go test -run 'TestMenuPrefs'` 两包编译并实跑通过；`vue-tsc --noEmit` exit 0（含 `menuVisibilityCard.test.ts`）；定向 vitest 已编译并执行（断言失败属 C-01，非编译错误） |
| GR-05 | 前后端契约必须逐一对齐 | PASS | 23 接口契约三方核对 0 差（§5.1）；menu-prefs 字段/常量/路径/方法/权限/CSRF/错误码逐项一致（§5.2）；`/panel/menu/list` 契约零变化；`e2e` 读检查与契约响应形态一致（`hidden` 数组 + `explicit` 布尔） |
| GR-06 | 前后端对齐检查必须在标记前端任务完成前执行并记录结果 | PASS | 本节与 §5 记录全部对齐结果与证据（含 PageSpec admin 23 / readonly 11 与 API 23 的机械集合 diff） |

### 2.1 backend-rules（go-vue3）扫描清单 G-01~G-08（全仓 + 交付面，本轮实跑）

| # | 检查 | 结果 | 证据（本轮实跑命令与输出） |
|---|------|------|------|
| G-01 | 无 shell 拼接 | PASS（交付面 0） | 交付面 `exec.Command`/`panic(` 0 命中；全仓 `grep -rnE 'exec\.Command(Weak)?Context?\(.+\"(-c\|/c)\"' --include="*.go" backend`（排除 `cmd/noshellcheck/testdata` 与 `_test.go`）仅 1 命中存量 `backend/internal/adapter/cronx/runner.go:145`（argv 数组参数数组调用，前序报告已登记 T07/豁免）；`exec.Command(`（无 Context）非测试/非 testdata 0 命中 |
| G-02 | 无 SQL 拼接 | PASS（交付面 0） | `grep -rnE "Sprintf\(.+(SELECT\|INSERT\|UPDATE\|DELETE)" --include="*.go" backend` 仅 1 命中存量 `backend/internal/adapter/dbpostgres/gateway.go:344`（前序基线已登记）；交付面 `menuprefs.go` / `menuprefs_handler.go` 0 命中；偏好读写复用既有 `store/monitoring/pref.go:24-25,38-41` 全参数绑定 `?` |
| G-03 | 无硬编码凭据 | PASS（交付面 0） | `grep -rnEi "(password\|secret\|token\|apikey)\s*=\s*\"[^\"]{8,}\"" --include="*.go" backend \| grep -v _test` 仅 2 命中存量非凭据：`service/firewall/zone.go:27` 哨兵 `%%DROP%%`、`service/serversecurity/consts.go:115` 枚举值 `prohibit-password`；交付面 0 |
| G-04 | SQL 只在 store 层 | PASS（交付面 0） | 交付 4 个 Go 文件（`menuprefs.go`、`menuprefs_handler.go`、`menuprefs_test.go`、`v082_test.go`）`SELECT/INSERT/UPDATE/DELETE` 0 命中；`store/monitoring/pref.go` 既有 SQL 参数化；全仓非 `internal/store/` 命中（66 行）均为存量适配器/服务/注释，无新增 |
| G-05 | 无 panic 滥用 | PASS（交付面 0） | `grep -rn "panic(" --include="*.go" backend \| grep -v _test` 仅 `backend/internal/api/server.go:78` 启动期 embed 不变式（存量）；交付面 0 |
| G-06 | goroutine 有退出路径 | PASS（交付面 0） | 交付面 `grep -rn "go func"` 0 命中；新增并发仅 `MenuRegistry.RegisteredKeys` 复用 `r.mu.RLock/RUnlock`（`menu.go:170-178`，切片拷贝后解锁）；全仓 `go func` 分布为存量 `cmd/dougong/main.go` 18 处 + `adapter/dockerx/{exec,logs}.go` / `api/dockermgmt/handler_ws.go` / `service/appmgmt/{health.go,quickdeploy/tasks.go}` 各 1 处（前序基线） |
| G-07 | 编译+vet+test 全绿 | PASS（后端；全量 test 未跑，按 ask） | 脚本 `go build ./... && go vet ./...` exitCode=0；本轮 `gofmt -l` 0；定向 `go test -run 'TestMenuPrefs'` 两包 ok；全量 `go test ./...` 未执行（§8）；前端单测 2 例失败不属于本行（记 C-01 / §3.1） |
| G-08 | 用户可见错误消息无 AI 味（无 emoji/`！`，说清原因与出路） | PASS（注 I-04） | `grep -rnE "msg\]\|message\]\|Msg\][^,]*[！!]\|🎉\|✨\|太棒" --include="*.go" backend \| grep -v _test` **0 命中**；逐条读新增字段文案（`menuprefs.go:85,88,134,215`；`menuprefs_handler.go:67,72,80,132,134,137,140`）：说清原因/结果，中英成对，无系统腔；I-04 为「超出大小上限」可补具体上限与下一步的可选优化 |

**backend-rules §1.1~§7 附加条款（交付面核对）**

| 条款 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| §1.1-a/b | 禁止 handler/service `panic`；错误 `%w` 包装 | PASS | 交付面 `panic(` 0；service 返回 `*errcode.Error`（`errcode.ErrInternal`/`invalid(...)`/`errcode.ErrUnauthenticated`），无裸 `return err`、无新增 `fmt.Errorf` 丢失上下文；handler 薄壳 `response.Fail/OK`（`menuprefs_handler.go:22-56`） |
| §1.1-c | 禁止 `_ = err`（🔴 CRITICAL） | PASS（交付面 0） | 全仓 non-test `grep -rnE "_ = err\b\|_ = [a-zA-Z]*[Ee]rr\b" --include="*.go" backend` 仅存量 `service/panel/updateenv.go:371`；交付面 0 |
| §1.1-d | 非测试代码无 `fmt.Println/Printf` | PASS（交付面 0） | 全仓仅存量 `cmd/dougong/main.go:135`（version 输出）；交付面 0 |
| §1.1-e | 导出符号 doc comment；ctx 首参 | PASS | 新增导出符号全部带 doc comment 且以名称开头：`MenuPrefsKey`/`MenuPrefsProtectedKey`/`MenuPrefsValueMaxBytes`（`menuprefs.go:19-26`）、`MenuPrefsView`（:29-31）、`UpdateMenuPrefsRequest`（:37-39）、`MenuPrefs`（:45-49）、`UpdateMenuPrefs`（:74-79）、`RegisteredKeys`（`menu.go:167-169`）、`MenuPrefsGet`/`MenuPrefsUpdate`（`menuprefs_handler.go:20-21,36-38`）；`MenuPrefs(ctx, id)` / `UpdateMenuPrefs(ctx, id, req)` ctx 首参 |
| §1.2 | 共享状态 mutex；无并发 map 读写 | PASS | `MenuRegistry.RegisteredKeys` 拷贝切片后返回新 map；`cleanHiddenMenus`/`mergeSortedUnique`/`visibleMenuKeys` 均为调用内局部 map，无共享写入 |
| §2 | 安全硬约束（shell/SQL/凭据/路径/输入校验） | PASS | 交付面无文件路径操作、无外呼；handler 对请求体做服务端形态校验（`bindMenuPrefsUpdate`，:63-149），service 做语义校验（可见集/注册表/保护项/4096 上限/合并，:93-135） |
| §3 | 分层单向；SQL 只在 store；`pkg/` 无业务 | PASS | `api/panel → service/panel → PrefStore`（接口在消费方 `appearance.go:28-31`，实现 `store/monitoring.PrefRepo`）；交付面 0 SQL、0 跨层直连；无 `pkg/` 改动 |
| §4 | 统一包络 `{code,message,data}`；路由分组中间件顺序固定；无公开端点 | PASS | `response.OK/Fail` 包络；`routes.go:41` `sess := rg.Group("", middleware.AuthRequired(m.auth))`；`:50` GET `/menu-prefs/get`（不挂 RequirePerm）；`:57-60` `own := sess.Group("", middleware.CsrfGuard())` + POST `/menu-prefs/update`（不挂 RequirePerm）；链序 `InitGuard(:37) → AuthRequired(:41) → CsrfGuard(:57)` 与 §3.1 一致；`/panel/menu/list` 路由与实现零改动 |
| §4-b/§5 | 时间 UTC RFC3339；slog 结构化；无敏感日志 | PASS / N.A. | 新增代码无时间字段、无 `log.Print*`/`slog` 输出、无敏感数据落日志；`user_pref.updated_at` 由既有 `PrefRepo.PutPref` 写 UTC RFC3339（`pref.go:41`）；无金额字段 |
| §6 | 错误消息说清原因与出路、不直出内部术语 | PASS（注 I-04） | 见 ER-04 / G-08；新增字段文案逐条中英成对；`AUTH_012` 字段名与可读原因同时返回（契约 §B 允许 fields 面） |
| §7 | 前端产物内嵌（`web/dist` 变更后先构建前端） | **PASS（W-01 保持闭环）** | `diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` **exit 0（0 行差异）**；272=272 资产；`frontend/dist` 00:30:55 重建 → `backend/web/dist` 00:30:56 同步；双端 `index.html` 同引用 `index-Bgc5yGSv.js` / `index-j4ISyU9o.css`，双端均含 `menu-prefs`（`index-Bgc5yGSv.js`）与 `menu-visibility-card`（`settings-LZLwkMTN.js`）；`backend/dougong.exe` 00:30:58 重建 |

---

## 3. 前端规则扫描

| 规则分组 | 通过/总数 | 状态 |
|------|----------|------|
| go-vue3 frontend-rules F-01~F-07（`.claude/rules/frontend-rules.md` §6） | 7/7 | PASS（F-06：`vue-tsc --noEmit` exit 0；`vite build` 未由本轮复跑，dist 已在源码变更后重建同步，见 W-01 闭环） |
| frontend-rules §5 单测门禁 / 契约 §9 验收（`vitest run` 定向集合） | 7/8 文件、79/81 用例 | **FAIL（C-01 仍在，第 2 轮修复未触及）** |
| frontend-rules §1~§5 附加条款（Naive UI / api 层 / 文案 / i18n / 可访问性） | 全部适用项通过（C-01 属测试断言面，非实现缺陷） | PASS（注 C-01） |

### 3.1 前端 Gate 2 扫描清单 F-01~F-07（本轮实跑）

| # | 检查 | 结果 | 证据（本轮实跑命令与输出） |
|---|------|------|------|
| F-01 | 无 Options API（`<script setup>`） | PASS | `grep -rLn "script setup" --include="*.vue" src/`（cwd `frontend`）0 命中；新组件 `MenuVisibilityCard.vue:1` `<script setup lang="ts">` |
| F-02 | 无裸 `any` | PASS | `grep -rnE "(:\s*any\|as any)" --include="*.ts" --include="*.vue" src/` 仅 2 命中且均为测试内的负向断言字符串（`views/panel-core/settings/__tests__/menuVisibilityCard.test.ts:100`、`views/security/__tests__/security.test.ts:394`），真实代码 0 |
| F-03 | 请求只走 api 层（views/components 无 fetch/axios） | PASS | `grep -rnE "(axios\|fetch)\(" --include="*.vue" src/views src/components` 0 命中；`MenuVisibilityCard.vue` 经 `usePanelStore()`（`stores/panel.ts:126-154`）→ `api/panel.ts:124-131` → `request` |
| F-04 | 无混入其他组件库 | PASS | `grep -rnE "from '(antd\|element\|ant-design-vue)'" src/` 仅 1 命中为测试负向断言 `views/deploy/__tests__/deploy.test.ts:936`；真实 import 0；新组件仅 Naive UI（`n-card`/`n-button`/`n-switch`/`n-spin`/`n-alert`/`n-empty`/`n-tooltip`，`MenuVisibilityCard.vue:118-207`） |
| F-05 | 无原生 alert/confirm | PASS | `grep -rnE "(^\|\W)(alert\|confirm)\(" --include="*.vue" src/` 0 命中；新组件用 `useMessage()`（`MenuVisibilityCard.vue:19,85,88,106,109`） |
| F-06 | typecheck + build 全绿 | PASS | `npx vue-tsc --noEmit` 本轮 exit 0；`frontend/dist` 00:30:55 重建并同步 `backend/web/dist`（diff 0）；`vite build` 未由本轮复跑（避免改写产物） |
| F-07 | 用户可见文案无 AI 味（emoji/感叹号堆叠/夸赞/系统腔） | PASS | 新组件 4 处消息调用逐条人读（:85「已保存」/ :88、:109「菜单显示没有保存到账号，请稍后重试」/ :106「已显示全部菜单」）；模板文案 :118「菜单显示」、:127「显示全部」、:131「隐藏只影响侧栏显示，不影响权限和直接访问。」、:139「正在加载菜单显示设置…」、:144「菜单显示设置没有加载出来。请检查网络后再试」、:149「没有可显示的菜单」、:166/:195「面板设置始终显示，不能隐藏」——直白、结果与下一步清晰；新增 `e2e/tests/menu-visibility.spec.ts` 断言提示文案无 emoji/`！`/太棒/恭喜（扫描 0） |

### 3.2 frontend-rules §1~§5 附加条款（交付面核对）

| 条款 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| §1.1/§1.2 | `<script setup>` / 类型约束 / 按钮文本与 aria | PASS | `MenuVisibilityCard.vue:1`；`aria-label="t(item.title)"`（:161,172,190,201）；`menuVisibility.ts` 纯函数输入只读、不修改入参（:23-36, 63-78；单测 `menuVisibility.test.ts:85-100` 冻结输入验证） |
| §2 | 目录结构：api 层唯一出口；store 跨页面共享；views 局部组件 | PASS | 新增 `api/panel.ts:124-131`、`types/panel.ts:318-335`、`stores/panel.ts:69-73,126-161`、`layouts/menuVisibility.ts`、`views/panel-core/settings/components/MenuVisibilityCard.vue` |
| §3 | API 层：入参/返回 TS 类型；错误统一拦截器 | PASS | `menuPrefsGet(): Promise<MenuPrefsData>`、`menuPrefsUpdate(req: MenuPrefsUpdateReq): Promise<MenuPrefsData>`（`api/panel.ts:124-131`）；类型 `types/panel.ts:322-335`；错误经 `request` 包络抛出，store 失败回落/抛出（`stores/panel.ts:126-139,143-149`） |
| §4.1 | 主题变量、不硬编码六位 hex | PASS | `MenuVisibilityCard.vue` 仅用 `var(--dg-text-2)`、`var(--dg-line)`，`grep -nE "#[0-9a-fA-F]{6}"` 0 命中；`n-card` 容器（:118） |
| §4.3/§4.4 | 表单校验/反馈：useMessage/useDialog；loading/空态/错误可重试 | PASS | 卡片无表单提交（每次切换即保存）；`n-spin` 加载态（:133-140）、`n-alert` 失败 + `n-button` 重试（:142-147，`retryLoad` :64-66）、`n-empty` 空态（:149）；保存失败回滚（`optimisticHidden` :30,33,82,87）并在途禁用（`saving` :25,77,79,90,100,124） |
| §4.5 | 定时器清理（面板专项） | PASS / N.A. | 新增组件/纯函数无 `setInterval`/`setTimeout`（grep 0） |
| §4.6 / i18n | 中英文案成对、无回退中文 | PASS | `MenuVisibilityCard.vue` 全部 11 个 `t()` 中文键在 `i18n/locales/en-US/core.ts` 均有英文条目且不含中文（`en-US/core.ts:297,418,451,457,555-557,649,662` + 既有 `已保存`/`重试`）；`menuVisibilityCard.test.ts:109-117` 守卫 |
| §5 | typecheck 不绿不得报告完成；禁止硬编码后端地址 | PASS | `vue-tsc --noEmit` exit 0；请求相对路径（`api/panel.ts:125,130`） |
| §5 单测门禁 / 契约 §9 | 新增卡片单测 / 既有守卫继续通过 | **FAIL（C-01 仍在）** | `npx vitest run` 定向 8 文件 **79/81 通过、2 失败**（与第 2 轮报告完全一致）：`menuVisibilityCard.test.ts:81` 断言 `:value="true" disabled` 连续子串不存在（`MenuVisibilityCard.vue:155-163` / :184-192 已将 `:value="true"` 与 `disabled` 分行），`:97` 断言 `<n-card :title="t('菜单显示')">` 不存在（`MenuVisibilityCard.vue:118` 为 `<n-card :title="t('菜单显示')" data-testid="menu-visibility-card">`）。第 2 轮修复未改动组件（mtime 00:21:49）与测试（mtime 23:40:34），只重建了 `frontend/dist`/`backend/web/dist`/`backend/dougong.exe` 并留下 e2e 运行记录（E13） |
| 契约 §6/§7 交互 | `filterMenuByHidden` 规则、顶栏未过滤、登出重置、面板设置固定 | PASS | `menuVisibility.ts:19-37`；`MainLayout.vue:193-195` 侧栏 `toMenuOptions(filterMenuByHidden(...))`；`MainLayout.vue:202-219` `headerTitle` 用未过滤 `panelStore.menuItems`、`:308-309` `menuPaths`/高亮未过滤；`:262-265` 并行 `loadMenu` + `loadMenuPrefs`；`:344` 登出 `authStore.reset()` → `stores/auth.ts:47-53` 调 `resetMenuPrefs()`（会话失效 `main.ts:21` 同路径）；Card 固定项 `MenuVisibilityCard.vue:155-166,184-195` 禁用 `n-switch :value="true"` + tooltip 文案，`toggleVisibleHidden` 排除保护 Key（`menuVisibility.ts:71-73`）；`settings/index.vue:11,100` 挂「常规」分组 `language-card` 之后 |

### 3.3 新增 e2e 用例只读核对（支持面）

- `e2e/tests/menu-visibility.spec.ts`（106 行，新增）：`HIDDEN_MENU_KEY='env'` / `HIDDEN_MENU_TITLE='环境管理'`（`main.go:608` 已登记 `Key: "env"`、`Title: "环境管理"`）；`resetMenuPrefs` 从 `/auth/session/current` 取 `csrfToken`（`auth/handler.go:62` 返回）并带 `X-CSRF-Token` + 同源 `Origin`（`middleware/csrf.go:28-49` 语义）；用例关闭 Card 开关 → 等 `POST /panel/menu-prefs/update` 返回 `code=0`、`hidden=["env"]` → 侧栏项消失 → 点「显示全部」→ `hidden=[]`、侧栏恢复；`afterEach` 兜底复位。选择器依赖的 `data-testid="menu-visibility-card"` / `menu-visibility-switch-${key}` 已在 `MenuVisibilityCard.vue:118,162,173,191,202` 落位；Naive UI 源码核对：`NSwitch` 根元素 `role="switch"` + `aria-checked` 且无 `inheritAttrs:false`（`node_modules/naive-ui/es/switch/src/Switch.mjs:266-267`），`NCard` / `NSwitch` 无 `inheritAttrs:false`；`NMenu` 菜单项 `role: "menuitem"`（`MenuOption.mjs:86`）。
- `e2e/tests/read-ops.spec.ts:25-31`：新增 `GET /panel/menu-prefs/get` 读检查（断言 `hidden` 数组 + `explicit` 布尔）；`e2e/README.md:9-10,92` 同步读检查数 16 与用例说明。
- 本轮仅 `npx playwright test --list`（exit 0，26 tests/5 files）装载验证；仓库 `e2e/test-results/.last-run.json` 记 `status: passed`（mtime 2026-12-29 00:31:26，他方运行），本轮未复跑浏览器用例（§8）。

---

## 4. 测试覆盖率

**覆盖率未测（项目未声明门槛）**。本轮检索 `README.md` / `docs/RELEASING.md` / `docs/*.md` 未发现覆盖率门槛声明（`grep -rniE "coverage|覆盖率"` 无门槛条目），按 validation SKILL §3 不报数、不自行定硬指标。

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

- `api-panel-core.md` §4.1.4 解析 **23** 条 HTTP 接口，`routes.go` 注册 **23** 条（8 GET + 15 POST：3 own-CSRF + 12 admin-CSRF；`routes.go:42-80` 逐条），双向集合差 `set()`；§3.3 权限矩阵 **23** 行，GET/POST 方法逐条一致。
- `frontend/src/api/panel.ts` 解析 **23** 个 `request(...)` 调用，路径+方法与 API 集合差均为 `set()`；本增量 2 个：`menuPrefsGet → GET /panel/menu-prefs/get`（:124-126）、`menuPrefsUpdate → POST /panel/menu-prefs/update`（:129-131）。
- PageSpec `admin/panel-core/panel-core.md` Action 表 **23** 条与 API 23/23 全等（含 `menuPrefsGet` / `menuPrefsUpdate` :43-44）；`readonly/panel-core/panel-core.md` **11** 条为 API 子集（含两 menuPrefs Action :36-37），负空间 12 = 23−11。
- 权限/CSRF：契约 §3.3 :165-166 两接口 admin ✓ / readonly ✓（含自定义角色、登录会话即可），GET CSRF `—`、POST CSRF `✓`；实现 `routes.go:50`（sess 组无 `RequirePerm`）、`routes.go:57-60`（`own` 组仅 `CsrfGuard()` 无 `RequirePerm`）——一致；`v082_test.go:237` 覆盖自定义角色/readonly（不可隐藏无权 Key）与未登录 AUTH_001、缺 CSRF AUTH_003。
- 唯一 `menu/list` 契约零变化：路由 `routes.go:44` 与实现 `menu.go:201-209` 未改，`v082_test.go:92-118` 快照零变化。

### 5.2 字段 / 常量 / 逻辑对齐（menu-prefs，本轮代码未改、复验仍一致）

| 项 | 契约 | 后端 | 前端 |
|----|------|------|------|
| GET 响应 data | `{hidden:string[], explicit:boolean}`（§2 :33 / §4.1.4 :427） | `MenuPrefsView{Hidden []string \`json:"hidden"\`; Explicit bool \`json:"explicit"\`}`（`menuprefs.go:32-35`）；空数组非 null（`menuprefs.go:54` + 单测 :77-85） | `MenuPrefsData { hidden: string[]; explicit: boolean }`（`types/panel.ts:322-327`）；e2e 读检查同形态（`read-ops.spec.ts:25-31`） |
| POST 请求 | `{hidden:string[], clearAll?:boolean}`（:34 / :428） | handler 以 `json.RawMessage` 绑定 `hidden`/`clearAll`（`menuprefs_handler.go:74-77`），转 `UpdateMenuPrefsRequest{Hidden, ClearAll}`（`menuprefs.go:40-43`） | `MenuPrefsUpdateReq { hidden?: string[]; clearAll?: boolean }`（`types/panel.ts:330-335`）；`clearHiddenMenus` 发送 `{hidden:[], clearAll:true}`（`stores/panel.ts:152-154`）；e2e 复位同 body（`menu-visibility.spec.ts:36`） |
| 常量 | `MENU_PREFS_KEY=panel.hiddenMenus`、`MENU_PREFS_PROTECTED_KEY=panel-settings`、`MENU_PREFS_VALUE_MAX_BYTES=4096`（api :264-266） | `menuprefs.go:20,23,26` 同值 | `MENU_PREFS_PROTECTED_KEY = 'panel-settings'`（`types/panel.ts:319`） |
| 读取语义 | 无记录/损坏/非 JSON 字符串数组 → `hidden=[]`,`explicit=false`；合法数组清洗（丢未登记与 `panel-settings`，保留已登记但暂不可见）→ `explicit=true`；读库失败 INTERNAL | `parseHiddenMenus`（:152-174）严格只接受 JSON 字符串数组；`cleanHiddenMenus`（:178-195）按 `RegisteredKeys` 清洗 + 去掉保护项 + 去重字典序；`GetPref` 错误 → `ErrInternal`（:58-61） | `loadMenuPrefs` 成功取 `data.hidden`、失败 `hiddenMenus=[]` + `menuPrefsError=true`（`stores/panel.ts:126-139`） |
| 保存校验 | ①②字段形态（handler）→③可见/注册/保护（TreeFor 拍平）→④>4096 →⑤合并保留暂不可见项/clearAll 清空；写失败 INTERNAL 原值保持；不写审计 | ①②`menuprefs_handler.go:63-149`；③`menuprefs.go:93-107`（`invalidMenuKey` :214-216）；④:129-135；⑤:113-128（`mergeSortedUnique` :198-211）；`PutPref` 失败 `ErrInternal`（:136-138）；无审计调用 | `saveMenuPrefs` 用响应 `hidden` 覆盖本地（`stores/panel.ts:143-149`）；Card 乐观更新/失败回滚/在途禁用（`MenuVisibilityCard.vue:76-114`） |
| SQL / 仓储 | §5.2 #9 SELECT / #10 UPSERT（:512-513）；复用 `PrefStore`（§4.1.5 :467） | `store/monitoring/pref.go:24-25`（参数化 SELECT）、`:38-41`（参数化 UPSERT ON CONFLICT）；service 调用 `s.prefs.GetPref/PutPref`（`menuprefs.go:58,109,136`），零新仓储方法/SQL | — |
| 过滤规则 | 节点隐藏丢弃（分组整组）；分组可见子项全隐藏丢分组；保序；不改入参；未知 Key 忽略（前端契约 §6） | — | `menuVisibility.ts:19-37`；单测 `menuVisibility.test.ts:42-120`（16 用例通过）；e2e `menu-visibility.spec.ts` 覆盖侧栏即时消失/恢复 |

### 5.3 错误码对齐（AL-005）

- 本增量**零新增错误码**（契约 §B :654-662）：复用 `AUTH_001`/`AUTH_002`/`AUTH_003`/`AUTH_012`/`INTERNAL`。
- 后端：未登录兜底 `errcodeUnauthenticated()` = `AUTH_001`（`menuprefs_handler.go:25,42`；`routes.go:97`）；字段校验 `errcode.ErrValidation` = `AUTH_012` + `errcode.Field`（`menuprefs_handler.go:66-143`、`menuprefs.go:85,88,134,215`），中英双语文案按请求语言选字（`errcode.go:119,124-135`）；读/写失败 `errcode.ErrInternal`（`menuprefs.go:60,91,111,131,137`）。
- 前端：`http.ts:88-90` `AUTH_001/002` → 清会话跳登录；`:79/:104` `AUTH_003` → 拦截器提示；`:124-132` `AUTH_012` → `fieldErrorsToText`（`types/auth.ts:258`）逐字段可读提示；`INTERNAL` 不进全局 toast 集合，由 `MenuVisibilityCard.vue:86-88,107-109` catch 后回滚并提示「菜单显示没有保存到账号，请稍后重试」。`v082_test.go` 断言 AUTH_001/AUTH_003/AUTH_012 field=hidden/clearAll/body。

### 5.4 枚举对齐（AL-004）

- 本增量**零新增、零扩值**（契约 §C :666）：`hidden` 元素为菜单注册表运行期 Key（非枚举）；`types/panel.ts` 新增两 interface 无枚举字段；`frontend/src/types/enums.ts`、`backend/internal/errcode/panel.go` 未在 `git status` 变更中；既有枚举引用无变化。

---

## 6. 安全与文案专项取证（摘要）

- **ER-04 人话文案**：新增后端字段错误 11 条（`menuprefs.go:85,88,134,215`；`menuprefs_handler.go:67,72,80,132,134,137,140`）逐条中英成对、直白；新增前端可见文案 9 键 + 复用 2 键（`en-US/core.ts:297,418,451,457,555-557,649,662` + 既有 `已保存`/`重试`），无 emoji/`！`/系统腔；新增 e2e 文件断言提示无 emoji/`！`/太棒/恭喜；测试 `menuprefs_test.go:329-343` 锁定字段文案、`menuVisibilityCard.test.ts:96-117` 锁定无 `！`/emoji 与英文对照（其中 :97 的标题断言因模板新增 data-testid 失败 → C-01）。I-04 仅 1 条可选措辞优化。
- **ER-05 敏感信息**：`git status --short` 变更/未跟踪文件中无 `.env*`/`.wrangler`/`*.pem`/`*.key`/`id_rsa`/`cookies`；`PRIVATE KEY` 0；交付面凭据模式 0（仅测试占位 `testCred="dougong-test-only"`，`module_test.go:30`，既有；e2e 账号占位 `e2e-local-only`，`e2e/tests/helpers.ts:10-12`，既有）；变更文档（16 个 `profiles/**/*.md`）无真实凭据/公网 IP（仅章节号与保留地址）；新代码无外呼、无文件路径操作、无日志输出敏感值。
- **越权/隔离**：`UpdateMenuPrefs`/`MenuPrefs` 的账号来源固定为 `id.UserID`（`menuprefs.go:58,109,136`），请求体无 userID 参数；`v082_test.go:237-357` 验证 admin/readonly/自定义角色隔离与无权 Key 拒绝；`/panel/menu/list` 仍按服务端有效权限过滤（隐藏≠禁用，`v082_test.go:304-309`）。
- **不写审计**：新增代码无 `AuditService.Record` 调用；`v082_test.go:203-231` 断言保存/显示全部前后 `audit-log/list.total` 不变。

---

## 7. 违规与建议清单

### 7.1 CRITICAL（阻断交付，必须修复后重跑 Gate 2）

| 编号 | 位置 / 检查项 | 问题与证据 | 修复建议 |
|------|---------------|------------|----------|
| **C-01（仍在）** | `frontend/src/views/panel-core/settings/__tests__/menuVisibilityCard.test.ts:81,97`（frontend-rules §5 单测门禁 / `panel-core-frontend-contract.md` §9 验收） | 本轮复跑 `cd frontend && npx vitest run` 定向 8 文件：`Test Files 1 failed \| 7 passed (8)`、`Tests 2 failed \| 79 passed (81)`（单跑该文件 `2 failed \| 12 passed (14)`）：① `:81`「面板设置固定开启不可隐藏」断言 `tpl` 含 `:value="true" disabled`，但 `MenuVisibilityCard.vue:155-163`（子项 :184-192 同类）因 `:aria-label` 与 `:data-testid` 已把 `:value="true"` 与 `disabled` 分行，连续子串不存在；② `:97`「卡片文案与约束」断言 `tpl` 含 `<n-card :title="t('菜单显示')">`，但 `MenuVisibilityCard.vue:118` 为 `<n-card :title="t('菜单显示')" data-testid="menu-visibility-card">`。**第 2 轮修复未改动这两个文件**：`MenuVisibilityCard.vue` mtime 仍为 2026-12-29 00:21:49、`menuVisibilityCard.test.ts` mtime 仍为 2026-12-28 23:40:34（E13）；第 2 轮仅重建产物/二进制（`frontend/dist` 00:30:55、`backend/web/dist` 00:30:56、`backend/dougong.exe` 00:30:58）并留下 `e2e/test-results/.last-run.json`（00:31:26 passed）。交付代码自带的守门测试仍为红态，违反契约 §9「新增卡片单测/既有守卫继续通过」与 frontend-rules §5 单测门禁 | 按第 1 轮报告同法修复 `menuVisibilityCard.test.ts` 两处源码断言以匹配当前模板（例如分别断言 `<n-card`、`:title="t('菜单显示')"`、`data-testid="menu-visibility-card"`；保护项开关分别断言 `:value="true"` 与 `disabled`，或改为正则 `:value="true"\s+disabled` 并补 `data-testid` 断言），然后重跑 `cd frontend && npx vitest run` 定向集合至 81/81 全过（修复只改测试文件，无需重建 dist）；把实际输出写入重验记录 |

### 7.2 历史问题闭环核验

| 原编号 | 修复内容 | 复验结果与当前证据 |
|--------|---------|-------------------|
| W-01（第 1 轮 WARN） | `backend/web/dist` 未同步 | **保持闭环**：`frontend/dist` 2026-12-29 00:30:55 重建、`backend/web/dist` 00:30:56 同步；`diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` **exit 0（0 行差异）**；两侧均 272 资产；`index.html` 同引用 `index-Bgc5yGSv.js` / `index-j4ISyU9o.css`；双端均含 `menu-prefs`（`index-Bgc5yGSv.js`）与 `menu-visibility-card`（`settings-LZLwkMTN.js`）；`backend/dougong.exe` 00:30:58 重建 |
| W-02（第 1 轮 WARN） | 浏览器级 e2e 未纳入/未执行 | **支持面闭环；执行记录存在但本轮未复跑**：新增 `e2e/tests/menu-visibility.spec.ts`（106 行：隐藏 env 菜单→侧栏消失→显示全部恢复，afterEach 复位）；`read-ops.spec.ts:25-31` 纳入 `GET /panel/menu-prefs/get`；`e2e/README.md:9-10,92` 同步；`cd e2e && npx playwright test --list` exit 0 → **26 tests in 5 files**（含 `menu-visibility.spec.ts:57`）；`e2e/test-results/.last-run.json`（mtime 00:31:26）记 `{"status":"passed","failedTests":[]}`（他方运行记录，本轮未实际执行浏览器用例，不据此宣告通过；残余 WARN 记 W-02） |
| C-01（第 2 轮 CRITICAL） | `menuVisibilityCard.test.ts:81,97` 源码断言失败 | **未闭环**：见 §7.1；组件与测试文件均未改动，本轮复跑仍 2 failed / 79 passed |

### 7.3 WARN（非阻断，待目标环境/复跑验证）

| 编号 | 位置 / 检查项 | 问题与证据 | 建议 |
|------|---------------|------------|------|
| W-02（残） | 浏览器级 e2e 执行（GR-03 / 集成验证） | 用例与读检查已入库、`--list` 装载通过（E12）；`e2e/test-results/.last-run.json` 记 passed（00:31:26，他方运行），但本轮检查员未复跑浏览器用例（`make e2e` / `npx playwright test` 未由本轮执行），无法独立确认运行结果与 C-01 修复后的最终产物一致性 | C-01 修复后（若只改测试文件 prod 不变）重跑 `make e2e` 或 `cd e2e && npx playwright test` 并记录结果；若运行失败需修 e2e 选择器/断言 |

### 7.4 INFO（历史遗留，本轮复核仍未处理；不影响判定）

| 编号 | 位置 | 说明 |
|------|------|------|
| I-01 | `backend/internal/api/panel/routes.go:33`；`handler.go:1` | 路由头注释写「POST 13 项 admin+CSRF」，实测 admin POST 为 **12** 项（settings 3 + cert 5 + update 4；8 GET + 3 own + 12 admin = 23）；`handler.go:1` 包注释仍写「10 接口 / api-panel-core.md v2.0」（存量）；建议订正数字（纯注释，不影响行为） |
| I-02 | `backend/internal/api/panel/menuprefs_handler.go:64,70-73` vs `menuprefs.go:133-135` | 请求体经 `io.LimitReader(..., 64<<10)` 截断：>64KiB 的极端请求会落到 `field=body`「请求体不是合法的 JSON」，而非契约 ④ 的 `field=hidden`「超出大小上限」；正常 >4096 字节的 `hidden`（≤64KiB）由 service 正确拒绝（`menuprefs_test.go:232-248` 覆盖） |
| I-03 | `MenuVisibilityCard.vue:50-62`；`MainLayout.vue:263-265`；`stores/panel.ts:126-139` | 首屏直接进入设置页时，卡片 `onMounted`（子组件先于父组件）与 `MainLayout.onMounted` 都可能调用 `loadMenuPrefs()`（前者见 `!menuPrefsLoaded`，:61），产生一次重复 GET 与极小旧响应覆盖窗口；建议后续改为布局统一加载或 store 内单飞/版本号防旧响应 |
| I-04 | `backend/internal/service/panel/menuprefs.go:134` | 文案「隐藏菜单列表超出大小上限」可更具体：「隐藏的菜单项过多（超过 4KB），请减少后重试」（ER-04 已通过，仅可选润色） |
| I-05 | `frontend/tasks.md` | 仍未检索到本次 v0.8.2 侧栏菜单显示偏好增量的前端任务记录（`grep -c "menu-prefs\|菜单显示" frontend/tasks.md` = 0；`backend/tasks.md` 有 2026-12-28 增量节）；非门控规则，供流程核对补记 |

---

## 8. 未执行 / 范围声明

- **未执行**：`go test ./...` / `make test`（后端全量，项目需 WSL 交叉编译环境；按 ask 要求不重跑全量套件）；`vitest run` 全量（同左）；`vite build`（避免改写产物；只读核对 `frontend/dist` 00:30:55 重建并与 `backend/web/dist` diff 0）；Playwright `make e2e` / 浏览器实际执行（本轮仅 `npx playwright test --list` 装载验证，26 tests/5 files；`.last-run.json` 为他方运行记录）；e2e 独立 TypeScript 类型检查（`e2e/package.json` devDependencies 无 `typescript`，`npx tsc` 会拉取非预期包 tsc@2.0.3 而无法执行类型检查，未计入通过项）；Linux 实机/真实浏览器联调、三主题×暗亮/键盘/移动端人工验收；覆盖率统计（项目未声明门槛）。
- **已执行**：脚本声明的 `go build ./... && go vet ./...`（exitCode=0，ask 给出）；`gofmt -l`（6 文件，0 输出）；后端定向测试（service/panel + api/panel 中 `TestMenuPrefs*` 10 函数全过）；`vue-tsc --noEmit`（exit 0）；前端定向 vitest（8 文件：1 文件 2 用例失败，7 文件 79 用例通过 → E5/C-01）；`cd e2e && npx playwright test --list`（exit 0，26 tests/5 files）；契约/路由/前端函数/PageSpec 机械集合核对（0 差）；G/F 规则全仓 grep；ER-04/ER-05 扫描与读码（含新增 e2e 文件）；dist 产物只读对比（diff 0 / 272=272）；文件改动时间核对（E13）。
- **范围边界**：本轮判定对象为 panel-core v0.8.2 侧栏菜单显示偏好增量代码及其第 2 轮改动态（`frontend/dist`/`backend/web/dist`/`backend/dougong.exe` 重建、`e2e/test-results/.last-run.json`、`frontend/src/generated/help/*` 与 `auto-imports.d.ts`/`components.d.ts` 由构建刷新）；未改动模块的存量基线命中（cronx/runner.go:145、dbpostgres/gateway.go:344、firewall/zone.go:27、serversecurity/consts.go:115、updateenv.go:371、server.go:78、main.go goroutine 等）仅登记，不计入本次交付违规。

---

## 9. 总结

**判定**：**FAIL**

- 通过：**29 / 30** 适用检查项（ER-03~ER-05 + GR-01~GR-06 + backend G-01~G-08 + frontend F-01~F-07 + AL-001~AL-005 全部通过；ER-01 / ER-02 不适用已注明）
- CRITICAL 违规：**1**（**C-01 未闭环**：前端卡片源码断言单测 `menuVisibilityCard.test.ts:81,97` 2 例失败——`MenuVisibilityCard.vue:118,155-163,184-192` 与旧断言不匹配；第 2 轮未改动组件/测试文件（mtime 00:21:49 / 23:40:34），只重建产物/二进制并留下 e2e 运行记录；违反 frontend-rules §5 单测门禁与前端契约 §9 验收清单）
- 契约断裂：**0**（23 接口 ↔ 23 路由 ↔ 23 前端函数 ↔ PageSpec admin 23 / readonly 11 全对齐；字段/常量/权限/CSRF/错误码逐项一致；零新错误码/枚举/DDL/权限键/审计）
- WARN：**1**（W-02 残余：e2e 用例已入库并装载通过，`.last-run.json` 记 passed 但本轮未复跑浏览器用例）
- 已闭环/保持：W-01（`backend/web/dist` 已同步，diff 0，272=272，双端含新 chunk；第 2 轮重建后仍一致）
- INFO：**5**（I-01~I-05）

**结论**：W-01 保持闭环、W-02 支持面已完成且仓库留有他方 e2e 通过记录；后端与契约对齐保持零差，编译/类型检查/后端定向测试全绿，ER-04/ER-05 合规。但第 2 轮修复没有触及 C-01 的两个文件（组件与测试 mtime 均未变），`menuVisibilityCard.test.ts:81,97` 仍断言旧模板，前端定向 vitest 仍 **2 失败 / 79 通过**，交付代码自带的守门测试仍为红态，故判定维持 **FAIL**。按 §7.1 更新两处断言（只需改测试文件）并重跑 `cd frontend && npx vitest run` 至 81/81 全过后重跑 Gate 2；届时若 W-02 浏览器 e2e 已复跑通过，可在重验报告中收口。
