# Gate 2 验证报告 — 代码→交付门控（migration · 宝塔面板迁移，第 3 轮复验）

| 属性 | 值 |
|------|-----|
| 模块 | migration（宝塔面板 → 斗拱面板同机迁移，新模块；迁移 049 + 后端 migration 3 包 + 6 个提供方 OHS 适配器 + CLI + 前端 13 函数/页面/i18n 分组 + env-mgmt 来源维度呈现） |
| 扫描路径 | `D:\Project\dougong-panel\backend`、`D:\Project\dougong-panel\frontend`（交付面 = 未跟踪新增 migration/OHS 文件 + 本轮涉改共享文件：`cmd/dougong/{main,cli,migrate_wire}.go`、`service/migration/service.go`、`service/{firewall/migration_ohs.go,firewall/migration_ohs_test.go}`、`service/{audit/audit.go,auth/permissions.go,auth/roles_test.go}`、`service/{appmgmt,cronback,dbmgmt,envmgmt,firewall,sitemgmt}/*`、`frontend/src/{types/auth.ts,types/env.ts,types/enums.ts,types/migration.ts,views/env-mgmt/{index,detail,envMeta}.vue/ts,i18n/locales/en-US/{index,migration,docker-env}.ts,i18n/__tests__/migration.test.ts,api/auth.ts,i18n/README.md,router/index.ts,layouts/MainLayout.vue}`、`vite.config.ts`、`.gitignore`） |
| 扫描时间 | 2026-12-25（第 3 轮复验，第 2 轮修复后） |
| 契约基线 | `api-migration.md` v1.0（13 接口 / MIG_001~026 / 13 审计码 / 8 项 migration 枚举 / 迁移 049 DDL / SQL#1~#9；第 3 轮同步：B.2-2 补登 `CandidateVersion`/`UninstallStandardEnv`、头部与 6.1 追加第 2 轮同步行）；PageSpec admin·readonly `migration.md` v1.0（头部/changelog 已记录第 2 轮同步）；提供方契约登记（api-env-mgmt v1.14〔B.2-2 三方法 + EnvItem.source〕/ api-site-mgmt v3.7 / api-database-mgmt v2.11 / api-cron-backup v2.6 / api-firewall v1.3 / api-app-mgmt v1.10 / api-account-auth v2.13 / api-panel-core v3.9） |
| 激活链 | engine-rules `ER-04`、`ER-05`、`GR-01`~`GR-06` ⊕ go-vue3 `backend-rules.md`（§1~§8 `G-01`~`G-08`）⊕ go-vue3 `frontend-rules.md`（§1~§6 `F-01`~`F-07`）；业务规则：无 |
| 执行者 | 交付检查员（工作流子代理；只读检查，仅写本报告与 `INDEX.md` 对应行） |
| 判定 | **WARN**（CRITICAL 0 / 契约断裂 0；第 1 轮 C-01 与 W-01~W-09、第 2 轮 W-01~W-04 与 I-01 全部闭环；余 WARN 1 项：Linux/宝塔实机与真实浏览器联调待目标环境验证；INFO 3 项） |
| 报告 | `profiles/dougong-panel/workspace/05-reports/gate2-2026-12-25-migration.md` |

> 方法：按 validation skill Gate 2 检查项分节重跑；规则编号沿用各激活规则文件原编号（engine `GR-xx`/`ER-xx`；backend `G-01~G-08` + §1.1~§7 原文条款；frontend `F-01~F-07` + §1~§5 原文条款）。全仓 grep 扫描、migration/提供方 OHS 与第 2 轮修复面逐文件核对、定向测试与前端 typecheck/vitest 均在本轮实跑；未执行项在 §8 如实声明。第 1 轮闭环见 §7.1，第 2 轮闭环见 §7.2。

---

## 1. 编译与执行门控（本轮实跑/脚本声明）

| 门控 | 命令 | 结果 |
|------|------|------|
| Go 编译 + 静态检查（脚本声明） | `go build ./... && go vet ./...`（go-vue3，脚本运行） | **exitCode=0**（ask 给出；本轮未复跑全量构建） |
| Go 定向 vet（本轮） | `go vet ./backend/internal/service/migration/... ./backend/internal/service/firewall/... ./backend/cmd/dougong/...` | exit 0 |
| gofmt（本轮） | `gofmt -l backend/internal/service/migration backend/internal/service/firewall/migration_ohs.go backend/internal/service/firewall/migration_ohs_test.go backend/cmd/dougong/migrate_wire.go backend/cmd/dougong/migrate_wire_test.go` | 0 文件（exit 0） |
| migration 后端测试（本轮） | `go test -count=1 ./backend/internal/store/migration/... ./backend/internal/service/migration/... ./backend/internal/api/migration/...` | exit 0（store 0.165s / service 2.275s / api 0.371s，全 `ok`；未加 `-race`） |
| firewall 测试（本轮） | `go test -count=1 ./backend/internal/service/firewall/...` | exit 0（ok 0.083s；含新用例 `migration_ohs_test.go:136` `TestBtFirewallRuleImporterRemoveWrapsGatewayError`） |
| CLI + main 装配测试（本轮） | `go test -count=1 -run 'TestMigrate' ./backend/cmd/dougong` | exit 0（ok 2.141s；6 个 `TestMigrat*` 函数，含 `migrate_wire_test.go:285` `TestMigrationCLIFactsProcessed`） |
| 提供方 service 测试（本轮） | `go test -count=1 ./backend/internal/service/{appmgmt,cronback,dbmgmt,envmgmt,firewall,sitemgmt}/...` | appmgmt ok 1.491s（quickdeploy 2.178s）/ cronback ok 3.625s / dbmgmt ok 5.479s / firewall ok 0.083s / sitemgmt ok 7.487s；**envmgmt 包 2 个既有 Windows PATH 分隔符失败**（`TestPackageWorkerCommands`、`TestPackageListBunAndPnpmDegraded`，PATH 为 `;`；非本轮改动面，首轮 INDEX backend note 已记录）。envmgmt OHS 用例单独实跑：`go test -count=1 -run TestExternalEnvRegistrySourceDimension ./backend/internal/service/envmgmt` → **PASS**（ok 0.114s） |
| 提供方 API + auth 测试（本轮） | `go test -count=1 ./backend/internal/api/{envmgmt,sitemgmt,appmgmt,firewall,cronback,dbmgmt}/... ./backend/internal/service/auth/... ./backend/internal/api/auth/...` | exit 0（envmgmt 9.675s / sitemgmt 10.087s / appmgmt 6.569s + quickdeploy 6.399s / firewall 12.792s / cronback 13.655s / dbmgmt 13.682s / service/auth 3.449s / api/auth 9.519s 全 `ok`） |
| 前端类型检查（本轮） | `cd frontend && npx vue-tsc --noEmit` | exit 0（无输出） |
| 前端测试（本轮） | `npx vitest run src/views/env-mgmt/__tests__ src/types/__tests__/migration.test.ts src/api/__tests__/migration.test.ts src/stores/__tests__/migration.test.ts src/views/migration/__tests__/migration.test.ts src/i18n/__tests__/migration.test.ts src/i18n/__tests__/i18n.test.ts src/views/account-auth/__tests__/roleB4.test.ts` | exit 0：**14 文件 / 316 用例全过**（env-mgmt 7 文件 159〔含新 `envSource.test.ts` 2〕+ migration 4 文件 114 + i18n 2 文件 13 + roleB4 30） |
| 前端构建 + 内嵌产物 | 12-25 23:08/23:09 构建并同步 `frontend/dist` → `backend/web/dist` | 未由本轮复跑（只读核对）：265 个 assets 文件名全等、md5 全等（0 差异）、`index.html` 逐字节一致；新标签「外部（宝塔装）」已在 `EnvLogo-fz03V6cS.js`/`index-D04qsFsz.js` 双侧存在；迁移 chunk `migration-CugntWmC.js` 双侧一致 |
| 全仓测试套件 | `make test`（Linux 语义/WSL 全量） | **未执行**（按 ask 不跑全量套件） |

---

## 2. 后端规则扫描（激活链组装：engine GR/ER ⊕ backend-rules）

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| GR-01 | 激活层规则扫描必须执行 | PASS | 本轮重跑 backend/frontend 全量 grep（下 G-01~G-08、F-01~F-07）+ migration/6 个 OHS/第 2 轮修复面读码 + ER-04 文案人读 + ER-05 敏感扫描；第 1/2 轮问题闭环复核见 §7.1/§7.2 |
| GR-02 | 代码变更必须编译通过 | PASS | 脚本 `go build ./... && go vet ./...` exitCode=0（ask）；本轮定向 vet exit 0；`go test -count=1` 编译并实跑 migration 3 包 + firewall + cmd + 提供方 service/API + auth |
| GR-03 | 新增/修改接口必须补 E2E 测试（完整链路） | PASS | `module_test.go:472` `TestMigrationHTTPApplyAndRollbackChain`（HTTP 全链路：preview/list → task/apply → task/detail → task/list → task/rollback → 原任务 followUp 派生；`recordingEnvRegistry` :369 断言登记/撤销）+ `:215` 权限矩阵/CSRF/绑定/同步拒绝码；service 32 + store 4 + api 2 + cli/wire 5 + 提供方 OHS 7 测试函数，本轮实跑全过 |
| GR-04 | 测试代码必须编译通过 | PASS | `go vet`（含 `_test.go` 类型检查）exit 0；`go test -count=1` 全包编译并实跑通过（envmgmt 2 既有 Windows 失败见 §1） |
| GR-05 | 前后端契约逐一对齐 | PASS | 13 接口 ↔ 13 前端函数 ↔ 13 PageSpec Action 逐字；DTO 逐字段；8 枚举同值；26 错误码 + 13 审计码 + 40 权限键双侧；第 2 轮偏差全部闭环：env-mgmt `EnvItem.source` 前端类型/页面已同步（`types/env.ts:27,46`、`views/env-mgmt/envMeta.ts:16-20`、`index.vue:231-238`、`detail.vue:662-667`）、B.2-2 文档签名补 3 方法（`api-migration.md:906`、`api-env-mgmt.md:1120-1121`）→ §5 |
| GR-06 | 对齐检查执行并记录 | PASS | 本节与 §5 记录全部对齐检查结果与证据 |
| ER-04 | 人话文案（禁 emoji/感叹号/空洞夸赞/系统腔） | PASS | 后端 G-08 0 命中；前端 F-07 0 命中；新增 OHS/env 来源文案（`外部（宝塔装）`/`标准版`/`环境来源`，`envMeta.ts:16-20`、`docker-env.ts:522-524`）直白且 en-US 有译文；新增 OHS 中文消息与 `sanitizeErr` 中文兜底（`service.go:189-202`）逐条人读给出结果/原因/下一步 |
| ER-05 | 敏感信息零明文、零入库 | PASS（注 I-01） | migration + 6 OHS + 本轮涉改文件敏感扫描 0 真实值（仅测试占位 `dougong-migration-test-only`/`hunter2`/`bt-secret`、`sanitize.go:14-17` 键名表、凭据字段 `json:"-"`）；新文件 IP 扫描 0 真实地址；`backend/cookies.txt` 已删除且 `.gitignore:28`（git 历史副本见 I-01） |
| G-01 | 无 shell 拼接 | PASS | migration + OHS + 第 2 轮改动 `grep -rnE "exec\.Command"` 0 命中；全仓 `exec.Command(Weak)?Context?\(.+"(-c\|/c)"` 仅 `internal/adapter/cronx/runner.go:145`（既有 A-C2 豁免）与 `cmd/noshellcheck/testdata/**` 夹具；`-c` 另命中既有测试 `phpfpm/pools_test.go:20` |
| G-02 | 无 SQL 拼接 | PASS | migration + OHS `Sprintf(.+(SELECT\|INSERT\|UPDATE\|DELETE))` 0 命中；全仓仅既有 `internal/adapter/dbpostgres/gateway.go:344` |
| G-03 | 无硬编码凭据 | PASS | migration + OHS `(password\|secret\|token\|apikey)\s*=\s*"[^"]{8,}"` 0 命中；全仓仅既有 `internal/service/firewall/zone.go:27` 哨兵 `%%DROP%%` |
| G-04 | SQL 只在 store 层 | PASS | migration service/api 与 6 个 OHS `grep -rnE "(SELECT\|INSERT\|UPDATE\|DELETE) "` 0 命中；全部 SQL 在 `internal/store/migration/{repo.go,panelmeta.go}`；OHS 持久化走提供方既有 store 或 0600 侧车 JSON |
| G-05 | 无 panic 滥用 | PASS | migration + OHS `panic(` 0 命中；全仓仅既有 `internal/api/server.go:78`（embed 启动期不可变式） |
| G-06 | goroutine 有退出路径 | PASS | 第 2 轮无新增 goroutine（6 OHS 与 CLI 装配全同步；grep 仅既有 `worker.go:71` `go run()`）；`worker.go:71` 退出路径保持：TaskTimeout 1800s ctx + `defer cancel()`（`:88-90`）+ 顶层 recover（`:59-64,182-197`）+ 启动恢复（`service.go:997-1039` `RecoverInFlight`）；同 envmgmt/dbtools 既有任务 worker 先例 |
| G-07 | 编译+vet+test 全绿 | PASS | 见 §1：脚本 build+vet exit 0；本轮定向 vet/gofmt exit 0；migration 43 + OHS 7 测试函数实跑通过；提供方 service/API 包 + auth 包实跑通过（envmgmt 2 既有 Windows 失败已列明）；前端 vue-tsc 0 + 316 用例通过；全仓套件未跑（§8） |
| G-08 | 用户可见错误消息无 AI 味 | PASS | `grep -rnE "msg\]\|message\]\|Msg\][^,]*[！!]\|🎉\|✨\|太棒"` 0 命中；`errcode/migration.go` 26 码中英成对；`provider_error_test.go:14` 断言未装配错误可读中文且不含 `not wired`；`sanitizeErr` 兜底 |

### 2.1 附加编码/安全规约（backend-rules §1.1~§7 原文条款）

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| §1.1-a | 禁止 handler/service `panic`；错误一律 error 返回 | PASS | migration + OHS 0 panic（G-05 同证据） |
| §1.1-b | 错误包装 `%w`；禁止裸 `if err != nil { return err }` 无上下文透传 | PASS | 第 3 轮修复：`firewall/migration_ohs.go:255-261` 拆分 `derr != nil` 分支并 `%w`（标志位失败保留原文案）；`firewall/migration_ohs_test.go:136` 断言 `errors.Is(err, injected)`；`fsops.go:258-263`（第 2 轮）+ 测试在位；python 逐调用扫描确认全部带底层错误的 `fmt.Errorf` 均 `%w`；OHS 中 `return err` 均来自已包装/新建错误；`migrate_wire.go` 透传 `envpack` 已带上下文错误 |
| §1.1-c | **禁止 `_ = err`**（🔴 CRITICAL） | PASS | 本轮全仓 `grep -rn "_ = err" --include="*.go" \| grep -v _test` 仅既有基线 `monitoring/notify.go:579`、`panel/updateenv.go:371`（非本轮改动；这两个文件 diff 仅 import 路径等既有工作区改动）；migration/OHS/cmd 0 命中；第 1 轮 C-01（`helpers.go:21`）已改 `bindError(c, err)` + `slog.WarnContext`（`helpers.go:23-31`）→ §7.1 |
| §1.1-d | 非测试代码无 `fmt.Println/Printf` | PASS | migration/OHS 0；全仓仅既有 `cmd/dougong/main.go:132`（version 输出） |
| §1.1-e | 导出符号 doc comment；接口在消费方、`-er` 命名；ctx 首参 | PASS | 第 2 轮新增 `Service.SetBTRoot(root string)` 带注释（`service.go:177-181`）；OHS 导出方法均带注释与 `ctx` 首参；`CronTabGateway.WriteRaw` 增于消费方 `cronback/ports.go:21-25`；各 OHS 编译期断言在位（`dbmgmt/migration_ohs.go:465-468`、`envmgmt/migration_ohs.go:333-344` 等） |
| §1.2 | 共享状态（channel/mutex，禁止 map 并发读写） | PASS | `envmgmt.Service.extMu`、`dbmgmt.Service.extRegMu`、`NginxAdoptionRegistry.mu` 全 `sync.Mutex` 锁内读写；`Service.pins sync.Map` 不变；无并发 map |
| §2-a | 文件路径防逃逸 | PASS | 用户输入不构成文件系统路径；侧车文件固定名于 `{dataDir}`、`MkdirAll 0700`+`WriteFile 0600`+临时文件 rename（`envmgmt:130-146`、`sitemgmt:107-120`、`dbmgmt:120-132`）；`appmgmt/migration_ohs.go:81-85` 拒绝绝对路径与 `../` 入口文件；sitemgmt 仅读注册目录 `.conf`（`:236-266`） |
| §2-b | handler 输入服务端校验 | PASS | `dto.go:11-44` + service 语义校验；`module_test.go:215` 覆盖绑定/枚举/分页/越界/拒绝码；`helpers.go:23-31` 绑定失败只回 `MIG_001 + reason/fields` |
| §2-c | 默认监听地址不写死 `0.0.0.0` | PASS / N.A. | migration 不监听端口 |
| §3 | 分层依赖；SQL 只在 store | PASS | migration → 提供方 service 单向（提供方不 import migration）；OHS 位于提供方 service 层；migration SQL 仅在 `store/migration` |
| §4-a | 统一包络；业务错误码集中 `errcode` | PASS | `helpers.go:34-40` `respond`；26 码集中 `errcode/migration.go` |
| §4-b | 路由分组中间件顺序；公开端点单列 | PASS | `module.go:30-49`：`InitGuard` → 读 `AuthRequired + RequirePerm(migration.view)`（7 GET）；写 `AuthRequired → CsrfGuard → RequirePerm(migration.manage)`（6 POST） |
| §4-c | 时间 UTC RFC3339；金额不用 float | PASS / N.A. | `nowUTC()` + `Format(time.RFC3339)`；无金额字段 |
| §5 | 配置 fail-fast；slog 结构化；不输出敏感字段 | PASS | migration 无新增配置键；OHS 日志全 `slog.WarnContext/slog.Warn` 键值对（`migrate_wire.go:67-157`、`dbmgmt:139,149`、`envmgmt:215,290`、`sitemgmt:215,240`）；凭据 `json:"-"` 且不打日志；`log.Print*` 0 |
| §6 | 面向用户错误消息说清原因与出路、不直出内部术语 | PASS | `errcode/migration.go` + `sanitizeErr`（`service.go:189-202`）+ `switchEnvListErr`（`switch.go:23-29`）中文兜底；OHS reason 均含下一步；`provider_error_test.go:14` 断言 |
| §7 | 前端产物内嵌（`web/dist` 变更后先构建前端） | PASS | 第 2 轮前端修改后已重建并再同步：`frontend/dist` 与 `backend/web/dist` 265 资产全等（md5 0 差异）、`index.html` 一致、新标签 `外部（宝塔装）` 在双侧 chunk 中实存；主 chunk `index-CEyMmgSI.js` 引用 `migration-CugntWmC.js` |

---

## 3. 前端规则扫描（frontend-rules）

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| F-01 | 无 Options API | PASS | `grep -rLn "script setup" --include="*.vue" src/` 0 命中；migration 13 个 `.vue` 与 env-mgmt 改动均 `<script setup lang="ts">` |
| F-02 | 无裸 `any` | PASS | 全 `src/`（`.ts`/`.vue`，含测试）`grep -rnE "(:\s*any\|as any)"` 0 命中 |
| F-03 | 请求只走 api 层 | PASS | `grep -rnE "(axios\|fetch)\(" --include="*.vue" src/views src/components` 0 命中；migration 仅经 `@/api/migration` → `request`（`api/migration.ts:13`） |
| F-04 | 无混入其他组件库 | PASS | 全 `src/` 仅既有 `views/deploy/__tests__/deploy.test.ts:936` 测试正则；migration/env-mgmt 0 |
| F-05 | 无原生 `alert/confirm` | PASS | `grep -rnE "(^\|\W)(alert\|confirm)\(" --include="*.vue" --include="*.ts" src/` 0 命中；migration 弹层全 `n-modal` + `useMessage` |
| F-06 | typecheck + build 全绿 | PASS | `npx vue-tsc --noEmit` 本轮 exit 0；23:08/23:09 构建产物实存且与 `backend/web/dist` 全等（§1）；build 未由本轮复跑（§8） |
| F-07 | 用户可见文案无 AI 味 | PASS | migration 12 行 + env-mgmt 改动行 grep 命中逐一人工读（`PreviewPane.vue:152`、`StartApplyModal.vue:84,91`、`SwitchApplyModal.vue:60`、`SwitchRollbackModal.vue:62,71`、`TaskRollbackModal.vue:64,78`、`CleanupApplyModal.vue:81,101`、`CleanupRestoreModal.vue:129`、`ItemDetailDrawer.vue:69`、env-mgmt 既有 message 行）均「结果/原因/下一步」直白说法；无 emoji/感叹号堆叠/夸赞/系统腔 |

### 3.1 附加前端规约（frontend-rules §1~§5 原文条款 + i18n 约定）

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| §1.1-a | template 禁复杂表达式 | PASS | migration 模板仅简单三元/逻辑；env-mgmt 新 chip `:class="item.source === 'standard' ? 'run' : 'warn'"`（`index.vue:234`）单层比较；列渲染抽纯函数 |
| §1.2 | UI 组件统一 Naive UI；图标 `@vicons/*` | PASS | 全部 `n-*`；菜单图标 `swap: SwapHorizontalOutline`（`MainLayout.vue:44,149-151`）；env-mgmt 新 chip 沿用既有 `.chip` 样式（无新组件库） |
| §2 | 目录结构 / 禁跨模块 import views / 路由懒加载 | PASS | migration/env-mgmt 目录约定保持；migration 不 import 其他模块 views；路由 `() => import('@/views/migration/index.vue')`（`router/index.ts:327`）；vite proxy `'/migration'` + bypass 仅代理 `/migration/…`（`vite.config.ts:111-120`） |
| §3-a | api 函数按模块导出、类型化、错误拦截 | PASS | `api/migration.ts` 13 函数；错误由 `http.ts` 拦截 + 页面按 MIG 码分流 |
| §3-b | 分页/列表响应字段与后端契约一致 | PASS | `{items,total,page,pageSize}` 项目口径（api-migration §3.1、`dto.go:280-287`、`types/migration.ts:203-210`）；未私自改名 |
| §3-c | WebSocket 封装 composable | N.A. | 本模块无 WS |
| §4.1 | 布局/暗色主题变量（禁硬编码 hex） | PASS | `views/migration`、`views/env-mgmt/{index,detail,envMeta}` 非测试 `grep -E "#[0-9a-fA-F]{3,6}\b\|rgba?\("` 0 命中（env-mgmt 新 chip 用既有 `run/warn` 类）；等宽字体 `var(--dg-font-mono)` |
| §4.2 | 列表：状态/枚举列 `n-tag` 语义色 + 映射表；操作列/分页 | PASS | migration 列全部经 `dictItem`/映射助手（`migrationColumns.ts:14-61`）；env-mgmt 列表 chip 颜色由语义类决定；无硬编码状态文案；分页 remote 受控 |
| §4.3 | 弹层 `:mask-closable="false"`；强确认客户端门控 | PASS | 6 个确认弹层全部 `:mask-closable="false"`；清理强确认输入一致前按钮禁用 + 服务端 MIG_017 双保险（`CleanupApplyModal.vue:56-61,70-77`）；无数据录入表单 |
| §4.4 | 反馈统一 `useMessage/useDialog`；loading/空态/错误态 | PASS | 全文 `useMessage`；`n-empty`/NAlert+重试在位（`PreviewPane.vue:242,397-403`、`TasksPane.vue:218-235`、`SwitchPane.vue:229-235`、`CleanupPane.vue:309`） |
| §4.5 | 轮询定时器卸载清理 | PASS | `stores/migration.ts:232-360` 单句柄 `pollTimer` + `stopPoll`；`index.vue:116-119` `onUnmounted` 调 `closeTask + stopPoll`；`views/migration` 无 `setInterval/setTimeout` |
| §4.6 | 用户可见文案自然性（含 placeholder/空态/按钮） | PASS | 同 F-07；新增 `外部（宝塔装）`/`标准版` 与 `api-env-mgmt.md` 术语一致；抽读弹层/空态文案自然直白 |
| §5 | typecheck 必过；dev proxy 不硬编码后端地址 | PASS | `vue-tsc` exit 0；`vite.config.ts` 统一 `backendAddr`（`:104-120`） |
| 附-i18n | 项目 v0.8.0 双语约定 | PASS | migration 分组 321 词条（0 重复/0 占位符不一致），262/262 `t()` 键与 types/enums 中文全有英文；本轮 env-mgmt 新增 `外部（宝塔装）`/`标准版`/`环境来源` 已入 `locales/en-US/docker-env.ts:522-524`；`i18n.test.ts` 9 用例（冲突检测/英文不含中文）+ `i18n/migration.test.ts` 4 用例 + `envSource.test.ts:12-35`（en-US 不回落中文）均通过 |

---

## 4. 测试覆盖率

覆盖率未测（项目未声明门槛）。

---

## 5. 前后端接口对齐（GR-05 执行展开）

### 5.1 13 接口三方对照（api §3.3 ↔ 后端路由 ↔ 前端函数 ↔ PageSpec Action）

| # | 接口 | 方法 | 后端 `api/migration/module.go` | 前端 `api/migration.ts` | 权限键 | 结果 |
|---|------|------|--------------------------------|--------------------------|--------|------|
| 1 | /migration/preview/list | GET | :34 | migrationPreviewList :35 | migration.view | 一致 |
| 2 | /migration/preview/detail | GET | :35 | migrationPreviewDetail :48 | migration.view | 一致 |
| 3 | /migration/task/apply | POST | :44 | migrationTaskApply :55 | migration.manage+CSRF | 一致 |
| 4 | /migration/task/list | GET | :36 | migrationTaskList :67 | migration.view | 一致 |
| 5 | /migration/task/detail | GET | :37 | migrationTaskDetail :79 | migration.view | 一致 |
| 6 | /migration/task/rollback | POST | :45 | migrationTaskRollback :84 | migration.manage+CSRF | 一致 |
| 7 | /migration/switch/list | GET | :38 | migrationSwitchList :92 | migration.view | 一致 |
| 8 | /migration/switch/preview | GET | :39 | migrationSwitchPreview :97 | migration.view | 一致 |
| 9 | /migration/switch/apply | POST | :46 | migrationSwitchApply :104 | migration.manage+CSRF | 一致 |
| 10 | /migration/switch/rollback | POST | :47 | migrationSwitchRollback :112 | migration.manage+CSRF | 一致 |
| 11 | /migration/cleanup/preview | GET | :40 | migrationCleanupPreview :126 | migration.view | 一致 |
| 12 | /migration/cleanup/apply | POST | :48 | migrationCleanupApply :131 | migration.manage+CSRF | 一致 |
| 13 | /migration/cleanup/restore | POST | :49 | migrationCleanupRestore :141 | migration.manage+CSRF | 一致 |

- PageSpec admin `migration.md:30-42` 13 Action 与上表逐字一致；readonly `migration.md:32-38,44-49` 7 读 + 6 负空间；前端写入口 `canManage = authStore.can('migration.manage')` 门控（`PreviewPane.vue:363,418`、`TasksPane.vue:219,254`、`SwitchPane.vue:230,342,370`、`CleanupPane.vue:314,367`、`TaskDetailDrawer.vue:355,401`）。
- CLI `dougong migrate-bt` 8 子命令（`cli_migrate.go`；`main.go:140` 白名单 + `cli.go:177-178` 分发；`-yes`/`-confirm` 预检；退出码 0/1/2；`source=cli`；`-json` 与 HTTP data 同形 DTO）；CLI 进程内装配真实提供方 OHS + `Facts`（`migrate_wire.go:490-561`，`migrate_wire_test.go:285` 验证 processed 与 Web 一致）。

### 5.2 对齐检查表

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| AL-001 | 后端接口路径 vs API 文档 | PASS | 13/13 路由路径/方法逐字（§5.1）；三段式；`module_test.go:215` 覆盖全部 13 路由可达性与 AUTH_008/003/001 |
| AL-002 | 前端 Action 调用路径 vs 后端接口路径 | PASS | 13/13（§5.1）；无未覆盖/虚构接口；函数名 = PageSpec Action = api §3.5 逐字 |
| AL-003 | 接口字段 vs 前端字段 | PASS | 后端 `dto.go:48-400` ↔ api §3.5 ↔ 前端 `types/migration.ts:52-327` 逐字段同名同形；第 2 轮偏差全部闭环：`MIGRATION_FAILED_STAGE_TEXT` 含回滚 4 码（`:504-522`）、`MIGRATION_FINDING_KIND_TEXT` 含 `read_failed/node_project_ref`（`:541-549`）；跨模块 env-mgmt `EnvItem.source`：后端 `envmgmt/dto.go:76-78`、`service.go:409-430` ↔ api-env-mgmt v1.14 §A:1116 ↔ 前端 `types/env.ts:27,46`（`EnvSource` + `source?: EnvSource\|null`）、`views/env-mgmt/envMeta.ts:16-20`、`index.vue:231-238`、`detail.vue:662-667`、`docker-env.ts:522-524`（第 2 轮 W-01 闭环） |
| AL-004 | 枚举值前后端一致 | PASS | 8 项 migration 枚举：后端 `store/migration/models.go:22-90`（`consts.go:57-152` 别名）↔ 前端 `types/enums.ts:1230-1308` ↔ `04-business-enum.md` 逐值一致；复用枚举 env_type 十值/db_engine 五值/db_conn_mode 两值/firewall_backend 三值/container_status 三值/cron_source 两值/audit_*/panel_role 均同值；`EnvSource`（external_bt/standard）与 api-env-mgmt v1.14 §A 一致 |
| AL-005 | 错误码前端可识别 | PASS | 26 码 `errcode/migration.go:12-79` ↔ `types/migration.ts:349-376`（26 键，`MIGRATION_ERROR_CODES` 派生）；AUTH_001/002/003/008、RATE_LIMITED 由 `http.ts:112` 全局分流；`data` 收窄助手覆盖全部载荷；权限回退表 40 键含 `migration.view/manage`（`auth.ts:563-570`，`roleB4.test.ts:201` 断言 40） |
| AL-附1 | 审计动作码 13 码 | PASS | 后端 `service/audit/audit.go:60-72,83-84` ↔ api §3.4 ↔ 前端 `types/enums.ts:994-1007`（259 基线，`enums.test.ts:28,93-106`）；started `service.go` `createTask`、finished `worker.go:162-174`、pruned `worker_apply.go:166-178`；detail 与 §3.4 一致 |
| AL-附2 | 权限目录 40 键 / readonly 16 | PASS | `permissions.go:159-160,195-201`（readonly=全部 view 键 16 含 migration.view）↔ `api-account-auth.md` §C #39/#40 ↔ `roles_test.go:66,79,92,331,346,365-376`；菜单 `main.go:728-730` ↔ B.2-9；前端回退表 40 键（`auth.ts:563-570`）；本轮 auth 两包测试实跑通过 |
| AL-附3 | 跨模块 OHS 契约登记（B.2-1~B.2-7） | PASS | 6 个 OHS 实现 + 编译期断言：`envmgmt/migration_ohs.go:333-344`（B.2-1/B.2-2 三方法实现于 `:247-330`）、`sitemgmt/migration_ohs.go`（B.2-3 含 `scanner.go:63-75` 只读并入扫描）、`dbmgmt/migration_ohs.go:465-468`（B.2-4 凭据保险库密文/零回显）、`cronback/migration_ohs.go:257-260`（B.2-5）、`firewall/migration_ohs.go:266-269`（B.2-6 面板端口保护/不可映射 manual）、`appmgmt/migration_ohs.go:225-228`（B.2-7）；文档：`api-migration.md:906` 与 `api-env-mgmt.md:7,863,1120-1121` 已补登 `CandidateVersion`/`UninstallStandardEnv`（第 2 轮 W-04 闭环）；main 注入（`main.go:713-726`）+ CLI 注入（`migrate_wire.go:490-561`）；装配级用例 `migrate_wire_test.go:79,285` 通过 |

---

## 6. 安全与脱敏专项（读码取证）

| 面 | 取证 |
|----|------|
| 只读扫描纪律（I-11/I-13） | 宝塔面板 SQLite `mode=ro&_pragma=query_only(1)`（`store/migration/panelmeta.go:194-200`）；`queryRows` 静态表名白名单（`:217-231`）；扫描路径仅只读；sitemgmt 纳管来源扫描仅读 `.conf`（`sitemgmt/migration_ohs.go:236-266`），未加载按 include 链如实 `loaded=false`；`cleanup/preview` 探针文件创建后即删（`cleanup.go:274-282`） |
| 凭据/私钥零回显（I-06/I-14） | `InstanceCredentials`/`ExternalInstanceCredentials` `json:"-"`（`ports.go:146-149`、`dbmgmt/migration_ohs.go:39-43`）；B.2-4 凭据仅内存态 → Ping 校验 → `vault.Encrypt` 密文落库（`:313-354`），侧车台账仅 `identityKey/created`（`:68-71`）；`DBInstanceDetail` 无密码；`CertDetail` 仅 `keyPathPresent`；输出尾部脱敏 `sanitize.go:21-89` |
| 执行期强制与权限 | 6 POST `AuthRequired → CsrfGuard → RequirePerm(migration.manage)`，7 GET `AuthRequired → RequirePerm(migration.view)`（`module.go:30-49`）；`module_test.go:215` 覆盖 AUTH_001/AUTH_008/AUTH_003/MIG_001；绑定失败原始错误只入 slog（`helpers.go:23-31`）；清理确认短语服务端权威（`cleanup.go:377-381`，不回显短语） |
| 清理/恢复/回滚/切换安全 | 移动而非删除 + 跨 fs 复制校验失败清理目标保留源（`fsops.go:239-267`，`verr` 分支 `%w`）；受保护路径常量 + 站点根动态保护（`consts.go:156-162`、`cleanup.go:57-89,297-304,550-554`）；目录文件树摘要按 §4.4.1 规范化（`fsops.go:60-116`）；恢复前重算摘要 MIG_020 / 冲突 MIG_021（`cleanup.go:539-559`）；apply 快照先于提供方调用（`worker_apply.go:74-85`）；switch `backup` 先于 `stop_bt`、失败逆序自动回滚（`worker_switch.go:224-311`）；`SkipPostInstallBootstrap:true`（`worker_switch.go:157`）；不删宝塔文件/数据；隔离目录/快照不自动删除 |
| 新增 OHS/env 来源面 | 侧车文件 0600 原子写不含凭据（`envmgmt:130-146`、`sitemgmt:107-120`、`dbmgmt:120-132`）；cron 写经 `cronx.WriteRaw` 参数数组 `crontab -` stdin（`adapter/cronx/gateway.go:59-71`）；firewall 经 `firewallx` gateway 参数数组 + 面板端口保护（`firewall/migration_ohs.go:154-158`）；app-mgmt 接管不启动/不重装/不删目录（`appmgmt/migration_ohs.go:115-222`），入口文件拒绝绝对/`../`（`:81-85`）；env-mgmt 外部登记仅接受十值 envType 与两值 source（`:69-87`）；env-mgmt `EnvItem.source` 为只读呈现字段（`service.go:409-430`）；CLI 新增 `sitesvc.New` 仅构造（`migrate_wire.go:510-513`），无外呼/无写 |
| 零外呼（R-09） | migration + 6 OHS + `migrate_wire.go` `grep -rnE "os/exec\|net/http\|net\.Dial\|http\.(Get\|Post)"` 0 命中；外部依赖全经注入接口（`ports.go` / `Options`） |
| 注入面可测试（D-03） | 全部外部依赖经 `Options` 注入；测试零真实 runner 依赖（`testutil_test.go` 替身 + 7 个 OHS 测试 + `migrate_wire_test.go` 替身 sysd/runners）；`service.go:177-181` `SetBTRoot` 供 CLI 测试注入宝塔根目录（装配/测试期覆盖）；`recordingEnvRegistry`（`module_test.go:369`）验证真实调用链 |

---

## 7. 违规与建议清单

### 7.1 第 1 轮问题闭环复核（延续，本轮实读/实跑确认）

| 第 1 轮编号 | 原问题 | 本轮状态 | 证据 |
|-------------|--------|---------|------|
| C-01（CRITICAL） | `api/migration/helpers.go:21` `_ = err` | **已闭环** | `helpers.go:23-31` `bindError(c, err)` + `slog.WarnContext`；`module.go:92-142` 传 `c`；本轮全仓 `_ = err` 仅既有基线 2 处 |
| W-01 | migration 前端 i18n 缺译文 | **已闭环** | `locales/en-US/migration.ts` 321 词条（0 重复/0 占位符不一致）；262/262 `t()` 键有英文；守卫 4 + i18n 9 用例通过 |
| W-02 | 权限名回退表缺 2 键 | **已闭环** | `auth.ts:563-570` 补 2 键=40；`roleB4.test.ts:201` 断言 40；30 用例通过 |
| W-03 | failedStage 回滚步骤码未入契约/映射 | **已闭环** | `api-migration.md:253,411` + PageSpec admin `:81` + `types/migration.ts:504-522`；`switch_test.go:436` |
| W-04 | finding kind 缺 read_failed/node_project_ref | **已闭环** | `types/migration.ts:541-549`；PageSpec `:81`；i18n 守卫断言 |
| W-05 | 提供方 OHS 未装配 + 内部英文错误 | **已闭环** | 6 OHS 落码 + main/CLI 注入；`sanitizeErr`（`service.go:189-202`）+ `switchEnvListErr`（`switch.go:23-29`）；`provider_error_test.go:14`、`migrate_wire_test.go:79` 通过 |
| W-06 | `backend/web/dist` 未同步 | **已闭环** | 23:08/23:09 重建并同步；265 资产 md5 全等、`index.html` 一致；新标签双侧存在（§1） |
| W-07 | HTTP 全链路 E2E 不足 | **已闭环** | `module_test.go:472` `TestMigrationHTTPApplyAndRollbackChain` 本轮通过 |
| W-08 | 基线 `backend/cookies.txt` 明文会话令牌 | **已闭环（文件面）** | 删除 + `.gitignore:28`；历史副本见 I-01 |
| W-09 | `fsops.go` 丢弃 `verr` 未 `%w` | **已闭环** | `fsops.go:258-263` + `fsops_test.go:31,56` 通过 |

### 7.2 第 2 轮问题闭环复核（本轮实读/实跑）

| 第 2 轮编号 | 原问题 | 本轮状态 | 证据 |
|-------------|--------|---------|------|
| W-01 | env-mgmt `EnvItem.source` 前端类型/页面未同步 | **已闭环** | `types/env.ts:27,46`（`EnvSource` + `source?: EnvSource\|null`）；`views/env-mgmt/envMeta.ts:16-20` `envSourceLabel`（`外部（宝塔装）`/`标准版`）；`index.vue:231-238`（chip `run/warn` 语义类）与 `detail.vue:662-667` 呈现；`locales/en-US/docker-env.ts:522-524` 三词条；`envSource.test.ts:12-35` 2 用例通过（含 en-US 不回落中文）；env-mgmt 7 测试文件 159 用例通过 |
| W-02 | CLI 装配未注入 `Facts`（processed/冲突口径） | **已闭环** | `migrate_wire.go:510-513` 构造 `siteSvc`，`:559-561` `Facts: &migrateFactsAdapter{sites, envs, dbs, crons, apps}`；`migrate_wire_test.go:285` `TestMigrationCLIFactsProcessed` 断言 CLI preview 已登记环境 `Processed=true`，本轮通过（cmd 定向 ok 2.141s） |
| W-03 | `firewall/migration_ohs.go` DeleteRule 丢 `derr` 未 `%w` | **已闭环** | `firewall/migration_ohs.go:255-261` 拆分 `derr != nil` 分支 `fmt.Errorf("...: %w", p, derr)`，标志位失败保留原文案；`migration_ohs_test.go:136` `TestBtFirewallRuleImporterRemoveWrapsGatewayError` 断言 `errors.Is(err, injected)`；firewall 包测试 ok 0.083s |
| W-04 | B.2-2 文档签名缺 `CandidateVersion`/`UninstallStandardEnv` | **已闭环** | `api-migration.md:906` B.2-2 行三方法签名 + 调用点/语义；`api-env-mgmt.md:1120-1121` §B 三方法契约与语义；两份文档头部与 6.1/增量行同步（`api-migration.md:7,1002`、`api-env-mgmt.md:7,863`） |
| I-01（第 2 轮 INFO） | 文档头部/6.1 变更记录未追加修复轮行 | **已闭环** | `api-migration.md:7,1002`；admin PageSpec `migration.md:7,495`；`api-env-mgmt.md:7,863` 均已补记第 2 轮同步行 |

### 7.3 WARN（非阻断，待用户确认/目标环境验证）

| 编号 | 规则/检查项 | 问题与证据 | 建议 |
|------|-------------|-----------|------|
| W-01 | 环境绑定验证（GT-环境：GR-07 构建已过、本项为平台实机与真实联调） | 规则扫描与注入替身测试全过，但以下两项**本轮未执行**：①**Linux/宝塔实机冒烟**——真实 `/www/server` 扫描、apt/dnf 安装、systemd 启停、root crontab 写入（`cronx.WriteRaw`）、ufw/firewalld 增删、nginx 配置根解析、清理/恢复移动与切换六步实机链路；②**真实浏览器联调**——登录会话 + CSRF + 2s 轮询 + 真实 HTTP 前后端联通（HTTP 全栈仅以 httptest 覆盖，`module_test.go:472`；无 Playwright/浏览器执行）。Windows 开发机无法运行 Linux+systemd 语义 | 交付前在 Linux/宝塔目标环境执行冒烟清单（apply→list/detail→rollback、switch apply/rollback、cleanup/restore）与浏览器走查，结果回填本报告；用户确认后记 pass |

### 7.4 INFO

| 编号 | 说明 |
|------|------|
| I-01 | `backend/cookies.txt` 已删除并 `.gitignore:28` 登记；git 历史（首见 `5ee5c4e` 初始发布）仍含该历史 blob（127.0.0.1 `dg_session`，过期 2026-11-14）；如需严格按 ER-05「必要时清理历史」可另行评估 |
| I-02 | 基线/环境（非本轮改动面）：`internal/service/monitoring/notify.go:579`、`internal/service/panel/updateenv.go:371` 既有 `_ = err`；全仓 G-01 `cronx/runner.go:145` A-C2 豁免 + `phpfpm/pools_test.go:20` 夹具、G-02 `dbpostgres/gateway.go:344`、G-03 `firewall/zone.go:27`、G-05 `api/server.go:78` 均为既有基线；`service/envmgmt` 2 个既有 Windows PATH 分隔符测试失败（`TestPackageWorkerCommands`、`TestPackageListBunAndPnpmDegraded`；OHS 用例单独实跑 PASS）；工作区存在本轮外大量未提交改动（根 `go.mod`/import 路径整理等） |
| I-03 | 细节小瑕：`frontend/src/types/env.ts:25` 旧注释「通道状态（D-03 探测结论；family=null 呈现「探测不可用」）」在新增 `EnvSource` 类型上方（`EnvChannel` 的说明注释与声明被新类型隔开）；纯注释归属，建议后续顺手归位 |

---

## 8. 未执行 / 范围声明

- **全仓 `go test ./...` / `make test` 未执行**：按 ask「构建命令已由脚本运行…不要自己再跑全量套件」，仅实跑 migration 4 包、firewall、CLI 定向、5 个提供方 service 包（envmgmt 既有 2 失败除外，OHS 用例单独 PASS）、6 个提供方 api 包、auth 两包、vue-tsc 与 14 个前端测试文件。
- **`vite build` 未由本轮复跑**：避免改写产物；23:08/23:09 产物实存且 `frontend/dist` 与 `backend/web/dist` 265 资产 md5 全等（本轮只读核对），typecheck 本轮实跑 exit 0。
- **Linux/宝塔实机冒烟未跑**（W-01）；**真实浏览器联调未跑**（W-01）。
- **govulncheck 未跑**（CI 周期项）；**覆盖率未测**（项目未声明门槛，§4）。
- 本报告只读检查；仅写入本报告与 `INDEX.md` 对应行，未修改任何代码/设计文档。

---

## 9. 总结

**判定**：**WARN**（CRITICAL 0 / 契约断裂 0；第 1 轮 C-01 与 W-01~W-09、第 2 轮 W-01~W-04 与 I-01 全部闭环；余 WARN 1 项：Linux/宝塔实机冒烟与真实浏览器联调待目标环境验证，待用户确认）

- 通过：57 项 / 检查项 57 项（GR 6 + ER 2 + G 8 + backend 附加 14 + F 7 + frontend 附加 12 + AL 5 + AL 附 3）
- CRITICAL 违规：**0 项**
- WARN：1 项（W-01 环境绑定验证待办）
- INFO：3 项（I-01~I-03）
- 契约断裂：0（13 接口/13 前端函数/13 PageSpec Action 三方逐字；DTO 逐字段；8 枚举同值；26 错误码 + 13 审计码 + 40 权限键双侧齐备；第 1/2 轮偏差全部闭环）

> Gate 2 判定语义：WARN → 列出建议项，用户确认后继续（确认记录写入报告）。
