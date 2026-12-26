# Gate 2 验证报告 — 代码→交付门控（server-security · 服务器安全，第 3 轮复验）

| 属性 | 值 |
|------|-----|
| 模块 | server-security（服务器安全，新模块：迁移 050 + 后端 store/service/api/errcode + B.3/B.4/B.5 适配 + 前端 41 函数 / 7 页签 / 13 组件 / 类型 / Store / 轮询） |
| 扫描路径 | `D:\Project\dougong-panel\backend`、`D:\Project\dougong-panel\frontend`、`D:\Project\dougong-panel\e2e`（交付面 = 新增 `backend/internal/{api,service,store}/serversecurity/**`、`backend/internal/errcode/serversecurity.go`、`backend/internal/store/migrations/050_security_task.sql`、`backend/cmd/dougong/security_wire.go`、`backend/internal/adapter/{sysd,envpack}/*`、`backend/internal/service/{firewall/allowance.go,envmgmt/system_package.go,auth/permissions.go,audit/audit.go}`、`backend/cmd/dougong/main.go`；前端 `frontend/src/{api,types,stores}/security.ts`、`frontend/src/composables/useSecurityTaskPolling.ts`、`frontend/src/views/security/**`、`frontend/src/i18n/locales/en-US/security.ts` 及共享接线 `router/index.ts`、`vite.config.ts`、`types/enums.ts`、`types/auth.ts`、`layouts/MainLayout.vue`、`i18n/locales/en-US/{index,core}.ts`；e2e `e2e/tests/{helpers.ts,read-ops.spec.ts}`；第 3 轮修复面 = `frontend/src/api/auth.ts:248`、`backend/internal/service/auth/dto.go:232` 两条注释 + 重建同步 `frontend/dist` → `backend/web/dist`） |
| 扫描时间 | 2026-12-26（第 3 轮复验，第 2 轮修复后） |
| 契约基线 | `server-security-api.md` v1.0（41 接口 = 15 GET + 26 POST / 44 错误码 SEC_001~044 / 23 审计码 / 11 对象类型 / 迁移 050 / 7 枚举 / 业务常量；第 3 轮前已清理 api:620 通用顺序注记与 §3.6 B.3/B.4/B.5 残余措辞）+ `server-security-frontend-contract.md` v1.0 + PageSpec admin·readonly `server-security.md` v1.0；跨模块 B.1~B.5 提供方登记（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 `ReloadUnit(ctx, name)` / api-env-mgmt v1.15）；`application-arch-server-security.md:478` 表头已改「同步状态 / 登记落点」；PRD `AUTH_012` 0 处 |
| 激活链 | engine-rules `ER-04`、`ER-05`、`GR-01`~`GR-06` ⊕ go-vue3 `backend-rules.md`（§1~§8 `G-01`~`G-08`）⊕ go-vue3 `frontend-rules.md`（§1~§6 `F-01`~`F-07`）；业务规则：无 |
| 执行者 | 交付检查员（工作流子代理；只读检查，仅写本报告与 `INDEX.md` 对应行） |
| 判定 | **WARN**（CRITICAL 0；本模块 41 接口契约对齐 0 断裂；第 1 轮 W-01/W-02/W-03 闭环、W-04 范围收窄〔e2e 支持面已闭环〕；第 2 轮 I-04 注释与 I-08/I-09 文档残余已闭环并重建同步产物；余 WARN 1 项：W-04 实机/浏览器验证——Playwright e2e 未执行 + Linux systemd 实机冒烟/真实浏览器联调未跑，待目标环境；INFO 7 项） |
| 报告 | `profiles/dougong-panel/workspace/05-reports/gate2-2026-12-25-server-security.md` |

> 方法：按 validation skill Gate 2 检查项分节重跑；规则编号沿用各激活规则文件原编号（engine `GR-xx`/`ER-xx`；backend `G-01~G-08` + §1.1~§7 原文条款；frontend `F-01~F-07` + §1~§5 原文条款）。全仓 grep 扫描、第 1/2 轮闭环复核、定向测试、前端 typecheck/vitest、e2e 用例装载检查、构建产物只读核对均在本轮实跑；未执行项在 §8 如实声明。第 1 轮闭环见 §7.1，第 2 轮闭环见 §7.2。

---

## 1. 编译与执行门控（脚本声明 + 本轮实跑）

| 门控 | 命令 | 结果 |
|------|------|------|
| Go 编译 + 静态检查（脚本声明） | `go build ./... && go vet ./...`（go-vue3，脚本运行） | **exitCode=0**（ask 给出；本轮未复跑全量构建） |
| Go 定向 vet（本轮） | `go vet ./backend/internal/store/serversecurity/... ./backend/internal/service/serversecurity/... ./backend/internal/api/serversecurity/... ./backend/internal/service/auth/...` | exit 0（`vet ok`） |
| gofmt（本轮） | `gofmt -l`（store/service/api serversecurity + `security_wire.go` + `service/auth/dto.go`） | 0 文件（exit 0） |
| server-security 三包测试（本轮） | `go test -count=1 ./backend/internal/store/serversecurity/... ./backend/internal/service/serversecurity/... ./backend/internal/api/serversecurity/...` | exit 0：`ok store 0.218s` / `ok service 0.375s` / `ok api 0.388s`（57 顶层 / 73 含子测试全 PASS） |
| 适配器 + 权限/审计测试（本轮） | `go test -count=1 ./backend/internal/service/auth/... ./backend/internal/api/auth/... ./backend/internal/service/firewall/... ./backend/internal/adapter/sysd/...`；`go test -count=1 -run 'TestParseAptUpgradableDetailed\|TestListUpgradableAptAndDnf' ./backend/internal/adapter/envpack/...`；`go test -count=1 -run TestSystemPackageGatewayOHS ./backend/internal/service/envmgmt/...` | 全 `ok`（auth 3.490s / api/auth 1.649s / firewall 0.096s / sysd 0.039s；envpack ok 0.047s；envmgmt ok 0.060s） |
| 前端类型检查（本轮） | `cd frontend && npx vue-tsc --noEmit` | exit 0（无输出） |
| 前端定向测试（本轮） | `cd frontend && npx vitest run src/views/security/__tests__ src/api/__tests__/security.test.ts src/types/__tests__/security.test.ts src/types/__tests__/enums.test.ts src/views/account-auth/__tests__/roleB4.test.ts src/i18n/__tests__/i18n.test.ts` | exit 0：**8 文件 / 137 用例全过**（security 5 文件 85 + enums 13 + roleB4 30 + i18n 9） |
| e2e 用例装载（本轮，只读） | `cd e2e && npx playwright test --list` | exit 0：**24 tests in 4 files**，含 `read-ops.spec.ts:36` `/security/task/list`；未执行浏览器用例（§8） |
| 前端构建 + 内嵌产物 | 05:29:46 `frontend/dist` → 05:29:52 `backend/web/dist`（第 2 轮修复后重建同步，无内容哈希变化） | 本轮只读核对：`diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` **exit 0（0 行差异）**；两侧均 **271 assets**；`security-31iZJxKq.js`（151978B）/`security-CTQ8REni.css` 双侧实存；`index.html` 同引用 `assets/index-CCOrgxHp.js`；`backend/web/dist/.gitkeep` 在位；build 未由本轮复跑（避免改写产物） |
| 全仓测试套件 | `make test` / 全量 vitest | **未执行**（按 ask 不跑全量套件） |

---

## 2. 后端规则扫描（激活链组装：engine GR/ER ⊕ backend-rules）

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| GR-01 | 激活层规则扫描必须执行 | PASS | 本轮重跑 backend/frontend 全仓 grep（G-01~G-08、F-01~F-07）+ 第 1/2 轮闭环复核（§7.1/§7.2）+ ER-04 文案人读 + ER-05 敏感扫描；契约 §3.4/§3.5/§4/§5 逐项核对见 §5 |
| GR-02 | 代码变更必须编译通过 | PASS | 脚本 `go build ./... && go vet ./...` exitCode=0（ask）；本轮定向 vet/gofmt exit 0；定向测试编译并实跑通过（§1） |
| GR-03 | 新增/修改接口必须补 E2E 测试（完整链路） | PASS（注 W-04 实机面） | HTTP 层：`api/serversecurity/module_test.go:260` `TestRoutesAuthAndPermissions` + `:330` `TestAll41RoutesRegisteredAndPlatformGuard`（15 读 + 26 写全部注册与 SEC_002 守卫）；service 全链路：用户/组 CRUD+成员（`accounts_test.go`）、公钥增删与权限（`sshkey_test.go:71,121,203`）、SSH 写回/回滚（`ssh_test.go:155-363`）、fail2ban/jail/ban/安装任务（`fail2ban_test.go`）、巡检 12 项与修复（`check_test.go`）、安全更新与 worker/恢复（`update_task_test.go:42-405`）、迁移 050 与仓储（`repo_test.go:46,115,208,300`）；本轮 57 顶层 / 73 含子测试全 PASS。e2e 支持面已纳入 `/security`（`e2e/tests/helpers.ts:16,43,58`、`read-ops.spec.ts:36`；`--list` 24 tests 装载通过）；**浏览器 e2e 未执行 + Linux 实机未跑 → W-04（非阻断，平台绑定）** |
| GR-04 | 测试代码必须编译通过 | PASS | `go vet`（含 `_test.go`）exit 0；`go test -count=1` 三包 + auth/firewall/sysd/envpack/envmgmt 定向均编译并实跑通过；前端 `vue-tsc --noEmit` exit 0 + 8 文件 137 用例通过 |
| GR-05 | 前后端契约逐一对齐 | PASS | 本模块 41 接口 0 断裂（§5.1，15 GET + 26 POST）；74 命名 DTO（58 响应 + 16 请求）字段集合 0 差；前端 `types/security.ts` 与 contract §4 的 84 interface 逐字段/可空/继承全等；7 枚举同值；44 错误码 / 23 审计码 / 42 权限键后端-契约-提供方-前端四侧一致；第 1 轮 W-01 已闭环（§7.1） |
| GR-06 | 对齐检查执行并记录 | PASS | 本节与 §5 记录全部对齐检查结果与证据 |
| ER-04 | 人话文案（禁 emoji/感叹号/空洞夸赞/系统腔） | PASS | 后端 G-08 grep 0 命中；`errcode/serversecurity.go:10-96` 44 码中英成对；交付面 270 条中文串逐条人读结果/原因/下一步直白；`task.go:331`「包管理器返回失败，请查看输出或重试」/`:494`「任务执行中断，请重试；如仍失败请查看面板日志」；前端 i18n `security.ts` 488 行 + `core.ts:819-841` 23 条审计英文 + `views/security` 29 处 `t()` 文案人读无 emoji/感叹号/AI 腔（`！`/emoji/「太棒/恭喜/成功完成/操作成功/内部错误」扫描 0 命中） |
| ER-05 | 敏感信息零明文、零入库 | PASS（注 I-06） | 交付面（含第 2/3 轮改动文件）扫描 0 真实凭据：IP 仅文档保留段 `203.0.113.10/11`、`198.51.100.7`、`10.0.0.1` 与格式负例；密码/凭据类命中仅测试占位 `dougong-test-only`（`module_test.go:24`）、`NewPass1234`（`accounts_test.go:339-362`）、枚举值 `prohibit-password`（`consts.go:115`，G-03 误报）；无 `http(s)://` 外部地址、无 `BEGIN … PRIVATE KEY`、无 SSH 私钥夹具；第 3 轮改动仅两处注释（`frontend/src/api/auth.ts:248`、`backend/internal/service/auth/dto.go:232`）与产物重建；`git status` 无 `.env*`/`.wrangler`/`*.pem`/`*.key` 新增；`backend/cookies.txt` 为既有删除（`.gitignore:36`，历史副本见 I-06）；密码仅 stdin + `sanitizeWithSecret`（`accounts.go:934-938`）、审计/日志无密码/公钥原文 |

### 2.1 后端 Gate 2 扫描清单（backend-rules §8 G-01~G-08）

| # | 检查 | 结果 | 证据（本轮实跑命令与输出） |
|---|------|------|------|
| G-01 | 无 shell 拼接 | PASS | 交付面 `grep -rn "exec\.Command"` 仅 `deps.go:207,213` `exec.CommandContext(ctx, name, args...)`（参数数组）；`"-c"` 仅 `visudo` 校验 flag（`sudoers.go:408,414,488,496`，非 shell）；全仓 `exec.Command(Weak)?Context?\(.+"(-c\|/c)"` 排除 `noshellcheck` 与 `_test.go` 仅 1 命中既有 `internal/adapter/cronx/runner.go:145`（A-C2 豁免）；`exec.Command(`（无 Context）非测试非 testdata 0 命中 |
| G-02 | 无 SQL 拼接 | PASS | 交付面 `grep -rnE "fmt\.Sprintf\(.*(SELECT\|INSERT\|UPDATE\|DELETE)"` 0 命中；全仓 1 命中既有 `internal/adapter/dbpostgres/gateway.go:344`；`service/serversecurity` 的 `fmt.Sprintf` 均为消息/模式串；store SQL 全参数绑定（`repo.go:35-38,54-55,69-78,99-101,114-116,133-138,154-156,178-181,198-201`），拼接仅常量 `taskCols`（`:17-18`） |
| G-03 | 无硬编码凭据 | PASS | `grep -rnEi "(password\|secret\|token\|apikey)\s*=\s*\"[^\"]{8,}\"" --include="*.go" backend \| grep -v _test` → 2 命中：既有 `service/firewall/zone.go:27` 哨兵 `%%DROP%%`；`service/serversecurity/consts.go:115` `PermitRootProhibitPassword = "prohibit-password"`（枚举值非凭据）→ 交付面 0 真实凭据 |
| G-04 | SQL 只在 store 层 | PASS | `grep -rnE "(SELECT\|INSERT\|UPDATE\|DELETE) "` 于 `api/serversecurity`、`service/serversecurity`、`security_wire.go` 0 命中（测试文件断言查询除外）；全部 SQL 在 `internal/store/serversecurity/repo.go`（9 条语句覆盖契约 SQL#1~#8）；迁移 `050_security_task.sql:4-20` 纯建表 + 3 索引 |
| G-05 | 无 panic 滥用 | PASS | 交付面 `panic(` 0 命中；全仓 1 命中既有 `internal/api/server.go:78`（embed 启动期不变式） |
| G-06 | goroutine 有退出路径 | PASS | 交付面仅 `task.go:222` `go run()`（`dispatchTask:208-223`）：`runTask:226-228` `context.WithTimeout(context.Background(), s.installTimeout)` + `defer cancel()`（`consts.go:58` 600s），`recover()` 隔离 :210-215 + `recoverPanickedTask:478-504`（15s ctx + 终态化 failed），启动恢复 `RecoverInFlight:509` 于 `main.go:634` 调用；`service/api/store` 其余 `go func` 0 命中；写互斥 `lockScope` 用 `sync.Mutex.TryLock`（`service.go:164-176`），`locksMu` 保护 `locks` |
| G-07 | 编译 + vet + test 全绿 | PASS | 见 §1：脚本 build+vet exit 0；本轮定向 vet/gofmt exit 0；server-security 三包 + auth/firewall/sysd/envpack/envmgmt 定向全 PASS；前端 `vue-tsc` exit 0 + 8 文件 137 用例全过；全仓套件未跑（§8） |
| G-08 | 用户可见错误消息无 AI 味 | PASS | `grep -rnE "msg\]\|message\]\|Msg\][^,]*[！!]\|🎉\|✨\|太棒" --include="*.go" backend \| grep -v _test` 0 命中；`errcode/serversecurity.go` 44 码中英成对；270 条中文串逐条人读；`task.go:331,494` 含结果与下一步，`update_task_test.go:350,373` 断言通过 |

### 2.2 附加编码/安全规约（backend-rules §1.1~§7 原文条款）

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| §1.1-a | 禁止 handler/service `panic`；错误以 error 返回 | PASS | 交付面 `panic(` 0 命中；service 方法返回 `(data, error)`；errcode 统一 `response.Fail` |
| §1.1-b | 错误包装 `%w`；禁止裸 `if err != nil { return err }` 无上下文透传 | PASS（注 I-03） | 交付面 `fmt.Errorf(` 均带上下文（未带 `%w` 的为新建校验/不可达错误：`ssh.go:155-236`、`fail2ban.go:126-205`、`repo.go:297,299`、`service.go:320,330`、`task.go:149`、`envpack/system.go:34`）；裸 `return err` 6 处均为已带上下文错误或由调用方包装（I-03） |
| §1.1-c | **禁止 `_ = err`**（🔴 CRITICAL） | PASS（注 I-02） | 全仓 `grep -rn "_ = err\|_ = [a-zA-Z]*[Ee]rr\b" --include="*.go" \| grep -v _test \| grep -v testdata` 仅既有基线 `monitoring/notify.go:579`、`panel/updateenv.go:371`；交付面 0 命中；best-effort 弃错已逐处注释化（`accounts.go:417-418,1079-1083`、`check.go:160-161`、`fail2ban.go:683-684,696-697`、`sshkey.go:705-706`、`sudoers.go:414-415,495-496,533-534`、`ssh.go:863-871,1149,1160`、`task.go:120-121,173-174`）→ I-02 |
| §1.1-d | 非测试代码无 `fmt.Println/Printf` 调试输出 | PASS | 交付面 0 命中；全仓仅既有 `cmd/dougong/main.go:135`（version 输出） |
| §1.1-e | 导出符号 doc comment；接口定义在消费方、`-er` 命名；ctx 首参 | PASS | 导出 func/type 缺注释仅 `outputRing.Len/String`（`task.go:604-605`，未导出类型方法）；消费方接口定义在 `deps.go`；导出方法带 ctx 者 0 处非首参；OHS 提供方实现（`firewall/allowance.go`、`sysd.ReloadUnit`、`envmgmt/system_package.go` + `envpack/system.go`） |
| §1.2 | 共享状态 channel/mutex，WaitGroup 配对 | PASS | 无 `sync.WaitGroup`；`lockScope/lockScopes`（`service.go:162-207`）`locksMu` + `TryLock` 固定顺序加锁；`outputRing` 单 goroutine 访问 |
| §2-a | 文件路径防逃逸（EvalSymlinks + 前缀白名单） | PASS | 公钥：`validateHome`（`sshkey.go:70-93`）、`pathUnderHome` `EvalSymlinks` + 前缀（`:96-117`）、`Lstat` 拒符号链接/非常规/1MiB（`:120-220`）；SSH：仅 `SshMainConfig` + `/etc/ssh/` 前缀（`ssh.go:719-720,753,772`）、固定 drop-in `00-dougong.conf`（`consts.go:24-27`）；sudoers：`sudoFileNamePattern` 禁 `/`/`..`（`sudoers.go:441,452`）+ `Lstat` 拒符号链接 + 首行标记（`:455-469`）；fail2ban jail/日志固定白名单路径（`consts.go:42-44`）；shell/命令/用户名/组名/包名白名单正则（`accounts.go:588,1038`、`sudoers.go:278,297`、`update.go:136-152`） |
| §2-b | handler 输入服务端校验 | PASS | `handler.go:26-38` `bindJSON`（非法 JSON→SEC_001 `data.fields[field=body]`）；26 写 + 8 带 query 读接口字段校验全在 service（`accounts.go:288-375`、`fail2ban.go:247-394`、`ssh.go:551-682`、`sudoers.go:255-297`、`check.go:625`、`task.go:30-72`、`update.go:136-195`）；`module_test.go:314` 覆盖 |
| §2-c | 默认监听地址不写死 `0.0.0.0` | PASS / N.A. | 不改监听地址；`panelPort` 由 `main.go:632` 注入 |
| §3 | 分层依赖单向；SQL 只在 store；`pkg/` 无业务 | PASS | `api → service → store/adapter`；`serversecurity` 不反向 import 提供方（接口在消费方、main 装配）；SQL 仅在 `store/serversecurity`（G-04）；无 `pkg/` 改动 |
| §4-a | 统一包络；业务错误码集中在 `errcode` | PASS | `ok/fail` → `response.OK/Fail`（`handler.go:50-52`）；44 码集中 `errcode/serversecurity.go`；包络 `{code,message,data}`（api D-02 偏差已登记） |
| §4-b | 路由分组中间件顺序固定；公开端点单独分组 | PASS | `module.go:32-83`：`InitGuard` → 读组 `AuthRequired + RequirePerm(security.view)`（15 GET）→ 写组 `AuthRequired + CsrfGuard + RequirePerm(security.manage)`（26 POST）；无公开端点；`TestRoutesAuthAndPermissions` 覆盖 AUTH_001/003/008 |
| §4-c | 时间 UTC RFC3339；金额不用 float | PASS / N.A. | `now()`/`formatTimePtr` RFC3339 UTC（`service.go:133-148`、`repo.go:282`）；无金额字段 |
| §5 | 配置 fail-fast；slog 结构化；日志不输出敏感字段 | PASS | 无新增配置键（常量 `consts.go:18-81`）；日志全 `slog.*Context/*` 键值对（`service.go:242,248,458`、`task.go:212,231,239,246,503`），`log.Print*` 0；密码仅 stdin + `sanitizeWithSecret`（`accounts.go:937`）；审计 detail 无口令/公钥原文 |
| §6 | 错误消息说清原因与出路、不直出内部术语 | PASS | 见 ER-04 / G-08；`errcode/serversecurity.go` 44 码逐条；`task.go:331,494` 已闭环 |
| §7 | 前端产物内嵌（`web/dist` 变更后先构建前端） | PASS | 05:29:46 重建 `frontend/dist`、05:29:52 同步 `backend/web/dist`；本轮 `diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` exit 0（0 差异）；271=271 assets；双侧 `security-31iZJxKq.js` / `security-CTQ8REni.css` / `favicon.svg` / `index.html` 一致；主包 `index-CCOrgxHp.js` 双侧同引用；`backend/web/dist/.gitkeep` 在位 |
| §7-前端产物 | 零外部网络（R-09 例外）；注入面可测 | PASS | 除 `update/refresh` 经 env-mgmt 通道显式联网外全本机读取；外部依赖全经 `Options` 注入（`service.go:53-73`、`deps.go`），测试 `memFS` + 伪命令/伪 OHS（`testutil_test.go`） |

---

## 3. 前端规则扫描（frontend-rules）

| 规则分组 | 通过/总数 | 状态 |
|------|----------|------|
| §1~§6 Gate 2 扫描清单 F-01~F-07 | 7/7 | PASS |
| §1~§5 附加条款（含 i18n 约定） | 13/13 | PASS |

| # | 检查 | 结果 | 证据 |
|---|------|------|------|
| F-01 | 无 Options API | PASS | `grep -rLn "script setup" --include="*.vue" src/` 0 命中；`views/security` 21 个 `.vue` 全部 `<script setup lang="ts">` |
| F-02 | 无裸 `any` | PASS | `grep -rnE "(:\s*any\|as any)" --include="*.ts" --include="*.vue" src/` 仅测试断言字面量（`views/security/__tests__/security.test.ts:394`）；非测试 0 命中 |
| F-03 | 请求只走 api 层 | PASS | `grep -rnE "(axios\|fetch)\(" --include="*.vue" src/views src/components` 0 命中；全部经 `api/security.ts` 41 函数 → `http.ts` `request` |
| F-04 | 无混入其他组件库 | PASS | 全 `src/` 仅既有 `views/deploy/__tests__/deploy.test.ts:936` 测试正则 |
| F-05 | 无原生 `alert/confirm` | PASS | 非测试 0 命中；全 `src/` 仅既有 `utils/__tests__/helpSearch.test.ts:444,450` XSS 字面量 |
| F-06 | typecheck + build 全绿 | PASS | 本轮 `npx vue-tsc --noEmit` **exit 0**；`frontend/dist` ↔ `backend/web/dist` 271 资产 `diff -rq` exit 0（含 security chunk、同引用 `index-CCOrgxHp.js`）；build 未由本轮复跑（避免改写产物） |
| F-07 | 用户可见文案无 AI 味 | PASS | `views/security` 29 处 `message.success/error` 全为 `t('...')` 键；`i18n/locales/en-US/security.ts:7-488` + `core.ts:819-841` 23 条英文人读无空译文/中文残留；`！`/emoji/AI 腔扫描 0 命中；`enums.test.ts` 13 + `roleB4.test.ts` 30 + `i18n.test.ts` 9 用例本轮全过 |

### 3.1 附加前端规约（frontend-rules §1~§5 原文条款 + 项目 i18n 约定）

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| §1.1-a | template 禁复杂表达式 | PASS | security 模板简单绑定/方法调用；状态映射抽到 `securityMeta.ts` 纯函数（22 用例） |
| §1.2 | UI 组件统一 Naive UI；图标 `@vicons/*` | PASS | 全 `n-*`；菜单图标 `shield` 复用 `MainLayout.vue:94` |
| §1.2-b | API 响应/表单集中 TS 类型，与包络对齐 | PASS | `types/security.ts:1-943`；`api/security.ts` 41 函数全泛型 `request<T>` |
| §2 | 目录结构 / 禁跨模块 import views / 路由懒加载 | PASS | `views/security/**`；`grep -rn "from '@/views/" src/views/security` 0 命中；`router/index.ts:335-340` 懒加载 + `meta.permission: 'security.view'`；vite proxy `/security` + bypass（`vite.config.ts:120-132`） |
| §3-a | api 层模块化、类型化、统一拦截 | PASS | 41 函数（读 15 GET / 写 26 POST）全 `request`；`securityTaskDetail(taskId, {silent})` 仅透传静默 |
| §3-b | 分页/列表响应字段与契约一致 | PASS | 后端 `TaskListData/SecurityUserListData`（`dto.go:156-163,445-452`）↔ TS 同形；无私自改名 |
| §3-c | WebSocket 封装 composable | N.A. | 无 WS |
| §4.1 | 布局 / 暗色主题变量（禁硬编码 hex） | PASS | `grep -rnE "#[0-9a-fA-F]{6}"` 非测试 0 命中 |
| §4.2 | 列表：状态/枚举列 `n-tag` 语义色 + 映射表；列类型化 | PASS | `BanTable.vue:58,87`、`GroupPanel.vue:92`、`CheckItemTable.vue:36`、`SshKeyPanel.vue:85` 等 `DataTableColumns<T>`；状态列 `dictItem(...)`；TasksTab 13 列 / UsersTab 8 列；受控 `n-pagination` |
| §4.3 | 表单校验 `n-form` rules；弹层 `:mask-closable="false"` | PASS | `n-form` + rules + `formRef.validate()`；8 处 `n-modal`/确认弹层 `:mask-closable="false"`；`securityMeta.test.ts` 22 用例通过 |
| §4.4 | 反馈统一 `useMessage/useDialog`；loading/空态/错误态 | PASS | `useSecurityAction.ts:50-55`；`n-spin`/`n-empty`/`n-alert`+重试齐备 |
| §4.5 | 轮询定时器组件卸载清理 | PASS | `useSecurityTaskPolling.ts:53-58,77-97`；`index.vue:138-141` `onUnmounted` 清理；`UsersTab.vue:66,386`、`GroupPanel.vue:42,346` 防抖清理；`securityPolling.test.ts` 4 用例通过 |
| §4.6 | 用户可见文案自然性 | PASS | 同 F-07 |
| §5 | typecheck 必过；dev proxy 不硬编码后端地址 | PASS | `vue-tsc` exit 0；`vite.config.ts` 统一 `backendAddr` |
| 附-i18n | 项目双语约定（en-US 分组 + 菜单标题 + 冲突守卫） | PASS | `locales/en-US/security.ts:7-488`；`index.ts:16,30` 注册；`core.ts:639` 菜单标题 + `:819-841` 23 条审计英文（脚本核对 23/23 在册、无中文残留、非空）；`i18n.test.ts` 9 用例通过；`enums.test.ts` 282 码 + `roleB4.test.ts` 42 键通过 |
| 附-脱敏 | 去 AI 味与安全纪律（无 `v-html` / 密码不落存储 / 不展示公钥原文） | PASS | `v-html` 非测试 0 命中；`UserResetPasswordModal.vue:93` 卸载清空；`SshKeyPanel` 仅类型/指纹/注释/行号；示例地址仅 `203.0.113.10`/`example.com` |

---

## 4. 测试覆盖率

覆盖率未测（项目未声明门槛）。

---

## 5. 前后端接口对齐（GR-05 执行展开）

### 5.1 41 接口三方对照（api §5.1 ↔ 后端 `module.go:32-83` ↔ 前端 `api/security.ts` ↔ PageSpec admin §2:103-143）

脚本核对：`backend==api: True | api==fe: True`；GET 15 / POST 26；api §5.1 权限列 0 违例（GET 全 `security.view`、POST 全 `security.manage`）；`pagespec - fe funcs: []`、`fe funcs - pagespec: []`；api §3.5 函数清单 41 名称与实现集合相等（实现按读/写分组排列、带序号注释，与 §3.5 序号顺序不同，名称集合 0 差异）。

| # | 方法 路径 | 后端 | 前端函数 `api/security.ts` | PageSpec Action（§2） | 对齐 |
|---|-----------|------|------------------------------|------------------------|------|
| 1 | GET /security/task/list | `module.go:38` | `securityTaskList` | `securityTaskList` | ✓ |
| 2 | GET /security/task/detail | `module.go:39` | `securityTaskDetail` | `securityTaskDetail` | ✓ |
| 3 | GET /security/ssh/status | `module.go:40` | `securitySshStatus` | `securitySshStatus` | ✓ |
| 4 | GET /security/ssh/config | `module.go:41` | `securitySshConfig` | `securitySshConfig` | ✓ |
| 5 | POST /security/ssh/update | `module.go:57` | `securitySshUpdate` | `securitySshUpdate` | ✓ |
| 6 | GET /security/ssh-key/list | `module.go:42` | `securitySshKeyList` | `securitySshKeyList` | ✓ |
| 7 | POST /security/ssh-key/add | `module.go:58` | `securitySshKeyAdd` | `securitySshKeyAdd` | ✓ |
| 8 | POST /security/ssh-key/delete | `module.go:59` | `securitySshKeyDelete` | `securitySshKeyDelete` | ✓ |
| 9 | POST /security/ssh-key/fix-permissions | `module.go:60` | `securitySshKeyFixPermissions` | `securitySshKeyFixPermissions` | ✓ |
| 10 | GET /security/fail2ban/status | `module.go:43` | `securityFail2banStatus` | `securityFail2banStatus` | ✓ |
| 11 | GET /security/fail2ban/logs | `module.go:44` | `securityFail2banLogs` | `securityFail2banLogs` | ✓ |
| 12 | POST /security/fail2ban/install | `module.go:61` | `securityFail2banInstall` | `securityFail2banInstall` | ✓ |
| 13 | POST /security/fail2ban/start | `module.go:62` | `securityFail2banStart` | `securityFail2banStart` | ✓ |
| 14 | POST /security/fail2ban/stop | `module.go:63` | `securityFail2banStop` | `securityFail2banStop` | ✓ |
| 15 | POST /security/fail2ban/restart | `module.go:64` | `securityFail2banRestart` | `securityFail2banRestart` | ✓ |
| 16 | POST /security/fail2ban/enable | `module.go:65` | `securityFail2banEnable` | `securityFail2banEnable` | ✓ |
| 17 | POST /security/fail2ban/disable | `module.go:66` | `securityFail2banDisable` | `securityFail2banDisable` | ✓ |
| 18 | GET /security/jail/get | `module.go:45` | `securityJailGet` | `securityJailGet` | ✓ |
| 19 | POST /security/jail/update | `module.go:67` | `securityJailUpdate` | `securityJailUpdate` | ✓ |
| 20 | GET /security/ban/list | `module.go:46` | `securityBanList` | `securityBanList` | ✓ |
| 21 | POST /security/ban/unban | `module.go:68` | `securityBanUnban` | `securityBanUnban` | ✓ |
| 22 | GET /security/user/list | `module.go:47` | `securityUserList` | `securityUserList` | ✓ |
| 23 | GET /security/user/detail | `module.go:48` | `securityUserDetail` | `securityUserDetail` | ✓ |
| 24 | POST /security/user/create | `module.go:69` | `securityUserCreate` | `securityUserCreate` | ✓ |
| 25 | POST /security/user/delete | `module.go:70` | `securityUserDelete` | `securityUserDelete` | ✓ |
| 26 | POST /security/user/lock | `module.go:71` | `securityUserLock` | `securityUserLock` | ✓ |
| 27 | POST /security/user/unlock | `module.go:72` | `securityUserUnlock` | `securityUserUnlock` | ✓ |
| 28 | POST /security/user/reset-password | `module.go:73` | `securityUserResetPassword` | `securityUserResetPassword` | ✓ |
| 29 | GET /security/group/list | `module.go:49` | `securityGroupList` | `securityGroupList` | ✓ |
| 30 | POST /security/group/create | `module.go:74` | `securityGroupCreate` | `securityGroupCreate` | ✓ |
| 31 | POST /security/group/delete | `module.go:75` | `securityGroupDelete` | `securityGroupDelete` | ✓ |
| 32 | POST /security/group/add-member | `module.go:76` | `securityGroupAddMember` | `securityGroupAddMember` | ✓ |
| 33 | POST /security/group/remove-member | `module.go:77` | `securityGroupRemoveMember` | `securityGroupRemoveMember` | ✓ |
| 34 | GET /security/sudo/list | `module.go:50` | `securitySudoList` | `securitySudoList` | ✓ |
| 35 | POST /security/sudo/save | `module.go:78` | `securitySudoSave` | `securitySudoSave` | ✓ |
| 36 | POST /security/sudo/delete | `module.go:79` | `securitySudoDelete` | `securitySudoDelete` | ✓ |
| 37 | GET /security/check/scan | `module.go:51` | `securityCheckScan` | `securityCheckScan` | ✓ |
| 38 | POST /security/check/fix | `module.go:80` | `securityCheckFix` | `securityCheckFix` | ✓ |
| 39 | GET /security/update/list | `module.go:52` | `securityUpdateList` | `securityUpdateList` | ✓ |
| 40 | POST /security/update/refresh | `module.go:81` | `securityUpdateRefresh` | `securityUpdateRefresh` | ✓ |
| 41 | POST /security/update/install | `module.go:82` | `securityUpdateInstall` | `securityUpdateInstall` | ✓ |

**Query / 路径参数**：`task/list`(action,status,page,pageSize)（`handler.go:58` ↔ `types/security.ts:83-88`）、`task/detail`(taskId)（`:68`）、`ssh-key/list`(user)（`:98`）、`fail2ban/logs`(lines)（`:118`）、`user/list`(keyword,filter,page,pageSize)（`:148`）、`user/detail`(user)（`:158`）、`group/list`(keyword)（`:168`）——PageSpec §8 第 4 行逐项一致；其余读接口无 query。

### 5.2 对齐检查表

| 编号 | 检查项 | 结果 | 证据 |
|------|--------|------|------|
| AL-001 | 后端接口路径 vs API 文档 | PASS | 41/41 路径/方法逐字（§5.1）；三段式 `/security/{resource}/{action}`；`module_test.go:330` 覆盖 41 条注册与守卫；`module.go:86` 编译期断言；`main.go:804` 模块注册 + `:641-644` 菜单 ↔ api-panel-core v3.10 |
| AL-002 | 前端 Action 调用路径 vs 后端接口路径 | PASS | 41/41（§5.1）；`api/__tests__/security.test.ts:63-99`；`views/security/__tests__/security.test.ts:217-229` 15 读 26 写全覆盖、无直接 fetch；readonly 负空间（`:308-351`）；e2e `helpers.ts`/`read-ops.spec.ts:36` 已纳入 `/security` |
| AL-003 | 接口字段 vs 前端字段 | PASS | 前端 84 契约 interface ↔ `types/security.ts` 0 差；后端 74 命名 DTO（58 响应 + 16 请求）JSON tag 字段集合 ↔ 契约 0 差；Go 指针可空 ↔ TS `\| null`（`SudoFileItem.Grants` nil ↔ `SudoGrant[] \| null`，`sudoers.go:154,244`）；`SshKeyFixRequest.user?`=空串=全部可管理用户（`sshkey.go:650,655`）；`UserSession`/`SSHKeys` 读失败 null（`accounts.go:443-461,495-505`） |
| AL-004 | 枚举值前后端一致 | PASS | 7 枚举：`04-business-enum.md:106-112` ↔ 后端 `consts.go:98-122,164-195` ↔ 前端 `enums.ts:1382-1450`（`SSH_PERMIT_ROOT_LOGIN`:1383 / `SSH_KEY_TYPE`:1399 / `SECURITY_*`:1411-1450）↔ 契约 §3:64-152 逐值一致；复用 `package_manager_family`/`panel_role`/`audit_*` 同值；`types/__tests__/security.test.ts:39-125` 通过；DDL CHECK 同值（`050_security_task.sql:6-7`） |
| AL-005 | 错误码前端可识别 | PASS | `errcode/serversecurity.go:10-96` SEC_001~044（44 码连续唯一）↔ `types/security.ts:705-750` 44 键（集合对称差 0）↔ API §3.4:184-232；`useSecurityAction.ts` 按 §7 分流；`securityErrorView` 收窄 `data.{risks,needNoKeysAck,needRemoveHomeConfirm,fields,invalid,items,reason,detail,target,ip,taskId,fingerprint,scope,action,user,group,command}` ↔ §3.4 data 约定（`errors_helpers.go:5-91`）；`types/__tests__/security.test.ts:182-247` 覆盖 |
| AL-附1 | 审计动作码 23 码（B.1） | PASS | 后端 `audit/audit.go:69-91` 23 码 + 11 对象类型（`:107-118`）↔ `consts.go:124-161` ↔ API §3.4:255-283 ↔ api-account-auth v2.14 字典 282；前端 `types/enums.ts:723-1033` `AUDIT_ACTION_TEXT` 282 键（23 码全在册，标签逐字对齐字典 §3.4 主表，`:1009-1032`）；`core.ts:819-841` 23 条英文译文（脚本 23/23 非空、无中文残留）；`enums.test.ts:29-35,113-118,140-168` 断言 282 + 前缀分组 + 23 码锚点，本轮 13 用例通过 |
| AL-附2 | 权限目录 42 键 / readonly 17（B.1） | PASS | 后端 `permissions.go:64-65,167-168`（42 键 / readonly 17 / 分组 17）↔ api-account-auth v2.14 §C:1161,1208-1209 ↔ `roles_test.go:42,66,79,83,91-92` 与 `api/auth/role_test.go:27,48,72-83`（本轮两包实跑通过）；前端 `types/auth.ts:476-579` `PERMISSION_NAME_FALLBACK` 42 键（`security.view`:571 / `security.manage`:575 双语名一致）；注释 `frontend/src/api/auth.ts:248` 与 `backend/internal/service/auth/dto.go:232` 第 3 轮已改为 42 键/v2.14；`roleB4.test.ts:201-205,432-455` 断言 42 + 两键锚点，本轮 30 用例通过 |
| AL-附3 | 跨模块 OHS 契约登记（B.3/B.4/B.5） | PASS | B.3：`firewall/allowance.go:52-139` ↔ api-firewall v1.4 增量:932（已注明提供方实际类型名 `AllowancePortCheck`/`AllowancePortResult`，消费方记作 `PortCheck`/`PortAllowResult`）；`security_wire.go:13-52` 适配器 + `main.go:625` 注入；`firewall/allowance_test.go` 本轮通过。B.4：`sysd/gateway.go:173-177` `ReloadUnit` ↔ api-service-mgmt v1.3:259 `ReloadUnit(ctx context.Context, name string)`；调用 `ssh.go:1223-1235`；`deps.go:38`。B.5：`envmgmt/system_package.go:63-151` ↔ api-env-mgmt v1.15:1124-1134；`envpack/system.go:26-120`；`main.go:611-612,625` 注入；本轮 envpack 2 + envmgmt 1 用例通过；`application-arch-server-security.md:478` 表头已改「同步状态 / 登记落点」 |
| AL-附4 | 迁移 050 与 SQL 契约 | PASS | `050_security_task.sql:4-20` ↔ API §5.3:1275-1297 逐列/CHECK/索引（含部分唯一表达式索引 `idx_security_task_inflight`）；`migrations/` 最大号 050；`repo.go` 9 条 SQL 对应 §5.2 SQL#1~#8，全 `?` 参数绑定；`repo_test.go:46` `TestMigrate050Schema` 覆盖全新安装/互斥/CHECK/JSON 往返/重放幂等 |
| AL-附5 | 前端契约 §2/§6（路由/页签/负空间/轮询） | PASS | 路由 `/security` + 7 页签（`router/index.ts:335-340`、`views/security/index.vue:26-74`）；`display-directive="show"`；在途横幅 + 查看任务；两步强确认；2s 轮询 + 3 次失败暂停 + 终态即停；readonly 负空间（`canManage` 门控 7 页签 + 6 组件）；无 dict/batch（项目偏差声明） |
| AL-附6 | e2e 支持面（第 2 轮修复） | PASS（未执行浏览器用例，见 W-04） | `e2e/tests/helpers.ts:16` `REQUIRED_MENU_KEYS` +`security`、`:43` `ROUTE_TITLES['/security']='服务器安全'`、`:58` `API_PREFIX` +`security`；`e2e/tests/read-ops.spec.ts:36` 读检查 `GET /security/task/list`；`npx playwright test --list` 输出 24 tests in 4 files，含 `/security/task/list` |

---

## 6. 安全与敏感信息专项（ER-05 读码取证）

| 面 | 取证 |
|----|------|
| 命令安全（R-08/G-01） | `OSRunner` 仅 `exec.CommandContext(ctx, name, args...)`（`deps.go:203-223`；调用点 `:207,213`）；26 写接口外部命令全参数数组且用户名/组名/shell/命令/文件名校验拒绝前导 `-` 注入（`accounts.go:588,1038`、`sudoers.go:278,297,441`）；`chpasswd` 密码仅 stdin（`accounts.go:933-935`）；`runCmd` 统一超时（`service.go:318-335`，10s 默认，`consts.go:60`） |
| 写前备份与回滚 | 备份 `0700/0600` 保留 20 份（`service.go:410-461`，`consts.go:22`）；写回管线：备份 → 原子写 → `sshd -t`/`fail2ban-client -t`/`visudo -c` 校验 → 失败恢复原内容并复验 → reload/restart → `sshd -T` 生效复核（`ssh.go:1136-1210`、`fail2ban.go:670-700`、`sudoers.go:396-420,480-500`）；回滚失败 SEC_010 提示人工检查（`errors_helpers.go:41-47`） |
| 防锁死 | 密码与公钥同时关闭硬拒 SEC_011（`ssh.go:1024-1026`，不受确认绕过）；面板端口/占用冲突 SEC_012（`:1028-1037`）；关闭密码登录无可用公钥 `needNoKeysAck`（`ssh.go:1293-1295`）；风险列表含当前会话/防火墙/SELinux 端口提示（`:1264-1347`） |
| 敏感数据零泄露 | 公钥列表/详情仅类型/SHA256 指纹/注释/行号（`sshkey.go:250-303`、`dto.go:263-269`）；口令哈希不返回仅派生布尔（`accounts.go:244-267`）；重置密码不落日志/审计/库、错误摘要 `sanitizeWithSecret`（`:933-943`）；审计 detail 无口令/公钥原文；配置原文/输出 `sanitizeText` 清理截断（`service.go:345-372`） |
| 文件路径与权限 | 见 §2.2 §2-a；公钥权限修正仅 `.ssh`/`authorized_keys` 且在用户家目录下（`sshkey.go:740-800`）；sudoers 仅面板管理文件（首行标记 + 双 `visudo -c`，`sudoers.go:455-500`）；system 账号保护 root/UID<1000/65534（`accounts.go:66-73`） |
| 敏感信息扫描（交付面，含第 2/3 轮改动） | 新增 `.go`/`.ts`/`.vue`/`.md` 文件 IP 正则扫描：仅 `203.0.113.10/11`、`198.51.100.7`、`10.0.0.1` 与格式负例；`https?://` 0 命中；`BEGIN … PRIVATE KEY` 0 命中；凭据式赋值仅测试占位 `dougong-test-only`、`NewPass1234` 与枚举 `prohibit-password`；第 3 轮改动两处注释无敏感内容；`git status` 敏感文件扫描仅 `D backend/cookies.txt`（既有删除，`.gitignore:36`，历史见 I-06） |
| 权限与审计落地 | 15 GET `security.view` / 26 POST `security.manage` + CSRF（`module.go:36-82`）；审计 23 码全落点（`consts.go:125-148` 全被引用）；事务边界：任务创建+`security_task_created` 同事务（`task.go:150-195`）、终态+`security_task_finished` 同事务（`:440-476`）、启动恢复+finished 同事务（`:509-540`）；只读/幂等/失败不记审计 |

---

## 7. 违规与建议清单

### 7.1 第 1 轮问题闭环复核（本轮实读/实跑确认，保持关闭）

| 第 1 轮编号 | 问题 | 本轮状态 | 证据 |
|-------------|------|---------|------|
| W-01（WARN） | 跨模块前端字典未随 B.1 同步：`AUDIT_ACTION_TEXT` 259 码缺 23 码；`PERMISSION_NAME_FALLBACK` 40 键缺 `security.view/manage`；测试计数 259/40 | **已闭环** | `frontend/src/types/enums.ts:723-1033` `AUDIT_ACTION_TEXT` 282 键（`server-security` 23 码在 `:1009-1032`，标签逐字对齐 api-account-auth v2.14 §3.4）；`i18n/locales/en-US/core.ts:819-841` 23 条英文；`types/auth.ts:476-579` `PERMISSION_NAME_FALLBACK` 42 键（`security.view`:571 / `security.manage`:575）；`enums.test.ts` 282 + `roleB4.test.ts` 42 断言；本轮实跑 13 + 30 用例全过、`vue-tsc` exit 0 |
| W-02（WARN） | `backend/web/dist` 未同步（frontend/dist 271 含 security chunk vs backend 268 无） | **已闭环** | 05:29:46/05:29:52 产物；本轮 `diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` **exit 0（0 行差异）**；两侧 271 assets；`security-31iZJxKq.js`（151978B）/`security-CTQ8REni.css` 双侧实存；`index.html` 同引用 `assets/index-CCOrgxHp.js`；`.gitkeep` 在位 |
| W-03（WARN） | ER-04 文案小瑕：`task.go:492`「内部错误」、`:329`「包管理器返回失败」 | **已闭环** | `task.go:494` →「任务执行中断，请重试；如仍失败请查看面板日志」；`:331` →「包管理器返回失败，请查看输出或重试」；`update_task_test.go:331,350,373` 断言本轮通过；`内部错误` 交付面 0 命中 |
| W-04（WARN） | e2e 支持面未纳入 `/security` + 浏览器 e2e 未跑 + Linux 实机未跑 | **支持面已闭环；实机/浏览器面保留** | `e2e/tests/helpers.ts:16,43,58`、`read-ops.spec.ts:36` 已在位；本轮 `cd e2e && npx playwright test --list` exit 0（24 tests in 4 files，含 `/security/task/list`）；**浏览器 e2e 未执行**（`e2e/test-results/.last-run.json` 仍 21:49 旧记录、`backend/dougong.exe` 21:14 旧二进制）、**Linux 实机未跑** → §7.3 W-04 |

### 7.2 第 2 轮问题闭环复核（本轮实读/实跑确认）

| 第 2 轮编号 | 问题 | 本轮状态 | 证据 |
|-------------|------|---------|------|
| I-04（INFO） | 两处注释计数过期：`frontend/src/api/auth.ts:248`「权限目录（40 键…）」、`backend/internal/service/auth/dto.go:232`「40 键；v2.13」 | **已闭环** | `frontend/src/api/auth.ts:248` →「权限目录（42 键，…）」；`backend/internal/service/auth/dto.go:232` →「`PermissionListData GET /auth/permission/list` 响应（42 键；v2.14）」；本轮 `grep -rn "40 键\|38 键\|readonly = 15\|15 个查看键"` 于 auth service / frontend types·stores·api 非测试 0 命中 |
| I-08（INFO） | 跨模块文档记法小项（B.3 类型名、B.4 ctx） | **已闭环** | `api-firewall.md:672,932` 注明提供方实际类型名 `AllowancePortCheck`/`AllowancePortResult`（消费方记作 `PortCheck`/`PortAllowResult`）；`api-service-mgmt.md:259,268` `ReloadUnit(ctx context.Context, name string)`；`server-security-api.md:385-387`（B.3/B.4/B.5 残余措辞已清，B.4 注「ctx 为第一参数」）；`application-arch-server-security.md:478` 表头改「同步状态 / 登记落点」 |
| I-09（INFO） | Gate 1 残余建议（PRD `AUTH_012` 26 处、api:620/650 校验顺序、api:385/386 与 AA:478 残余措辞） | **已闭环** | `grep -o AUTH_012 prd-server-security.md \| wc -l` = **0**；`grep -c 同步轮确认 server-security-api.md` = **0**；`grep -c 待同步落点 application-arch-server-security.md` = **0**；`server-security-api.md:620` 通用顺序补「对象前置检查与读取当前值的先后按各接口明细执行（如 `ssh/update` 先做 sshd 已安装检查 SEC_013 再取写互斥（SEC_003）…）」与 `:650` 明细一致；B.5 `IsSecurity`/`Source`/`Origin` 口径补「已由提供方 api-env-mgmt.md v1.15 定稿」 |

### 7.3 WARN（非阻断，待用户确认 / 目标环境验证）

| 编号 | 规则/检查项 | 问题与证据 | 建议 |
|------|-------------|-----------|------|
| W-04 | GR-03 e2e / 平台绑定验证 | e2e 支持面与用例装载已就绪（`e2e/tests/helpers.ts:16,43,58`、`read-ops.spec.ts:36`；本轮 `--list` 24 tests / 4 files 通过），但本轮**未执行**浏览器 e2e（`e2e/test-results/.last-run.json` 仍 21:49 旧记录「passed」、`backend/dougong.exe` 21:14 旧二进制未含 05:29 新 dist；需重建二进制后 `cd e2e && npx playwright test` 或 `make e2e`），也未在 Linux+systemd 目标环境执行实机冒烟（真实 sshd/`sshd -t/-T`、`visudo`、`fail2ban-client`、`apt/dnf` 安全更新、`useradd/userdel/usermod/chpasswd`、`groupadd/groupdel/gpasswd`、`firewalld/ufw` 放行查询）与真实浏览器 `/security` 七页签联调；Windows 开发机上除 `task/list`、`task/detail` 外接口均按契约返回 SEC_002，单测以 `memFS` + 伪命令/伪 OHS 覆盖。沿 migration W-01 / help W-01 口径 | 交付前在 Linux 目标环境按 `server-security-api.md` 各写接口冒烟清单实机验证（SSH 改端口/防锁死/校验回滚/reload→restart、公钥增删与权限修正、fail2ban 安装与 sshd jail、用户/组/sudo 增删改与重置密码、巡检 12 项与一键修复、安全更新 list/refresh/install 任务与重启提示）并重建二进制后运行 `cd e2e && npx playwright test` 走真实浏览器 `/security` 七页签；结果回填本报告后转 PASS |

### 7.4 INFO

| 编号 | 说明 |
|------|------|
| I-01 | 全仓既有基线命中（非 server-security 改动面，沿既往 Gate 2 口径）：G-01 `internal/adapter/cronx/runner.go:145`（A-C2 豁免）+ `cmd/noshellcheck/testdata/**`；G-02 `internal/adapter/dbpostgres/gateway.go:344`；G-03 `internal/service/firewall/zone.go:27`（+ 本模块 `consts.go:115` 枚举值误报）；G-04 非 store 命中 28 文件（注释/引擎 adapter SQL）；G-05 `internal/api/server.go:78`；G-06 `cmd/dougong/main.go` 后台任务编排；`_ = err` 既有 `internal/service/monitoring/notify.go:579`、`internal/service/panel/updateenv.go:371`；`fmt.Printf` 既有 `cmd/dougong/main.go:135` |
| I-02 | 交付面 best-effort 弃错（已逐处注释化，非 `_ = err` 字面形态，沿 service-mgmt I5 口径不计违例）：`accounts.go:417-418,1079-1083`、`check.go:160-161`、`fail2ban.go:683-684,696-697`、`sshkey.go:705-706`、`sudoers.go:414-415,495-496,533-534`、`ssh.go:863-871,1149,1160`、`task.go:120-121,173-174` |
| I-03 | 裸 `return err` 核对（§1.1-b）：`service.go:470`（调用方包 SEC_010）；`ssh.go:186,192,198,303`（已带 value 的校验错误）；`store/serversecurity/models.go:136`（调用方 `%w`）；`envmgmt/system_package.go:82`（透传 `envpack.RefreshIndex` 已带上下文错误）——均非无上下文原始错误透传 |
| I-05 | `frontend/src/components.d.ts` 第 2 轮新增 `NFormItemGi`/`NRadioButton` 自动导入声明（构建期生成，跟踪文件）；`frontend/src/generated/help/*.json` 随构建重建但内容无 diff；`frontend/dist` / `backend/web/dist` / `site/dist` 均 gitignored（`.gitignore:9-16`） |
| I-06 | 既有基线（沿用 migration I-01）：`backend/cookies.txt` 已在工作区删除并 `.gitignore:36` 登记；`git ls-files` 仍跟踪（未提交删除），git 历史（首见 `5ee5c4e` 初始发布）仍含该历史 blob（127.0.0.1 `dg_session`，过期 2026-11-14）；非本轮改动面，如需严格按 ER-05「必要时清理历史」可另行评估 |
| I-07 | 既有平台基线（未由本轮复跑全量套件）：`service/envmgmt` 两个既有 Windows PATH 分隔符用例（`TestPackageWorkerCommands`、`TestPackageListBunAndPnpmDegraded`）为存量平台问题；本轮仅定向实跑 `TestSystemPackageGatewayOHS` PASS；`envmgmt/package_task.go` 为既有工作区改动（mtime 21:47，非本模块修复面） |
| I-08 | 消费方文档 B.3 仍按 `PortCheck`/`PortAllowResult` 记法（提供方 `api-firewall.md:932` 已注明实际类型名与映射关系，字段同形）；`server-security-api.md:385` B.3 行未改写为提供方类型名，属记法小项（可按需统一，不阻断） |

---

## 8. 未执行 / 范围声明

- **全仓 `go test ./...` / `make test` / 全量 `vitest` 未执行**：按 ask「构建命令已由脚本运行，结果随 ask 给出；不要自己再跑全量套件」，仅实跑 server-security 三包、auth 两包、firewall、sysd、envpack/envmgmt 定向用例、前端 8 个测试文件（security 5 + enums + roleB4 + i18n）；`envmgmt` 全包既有 Windows 用例未跑（I-07）。
- **`vite build` 未由本轮复跑**：避免改写产物；只读核对 05:29 产物 `frontend/dist` 与 `backend/web/dist` 271 资产 0 差异、`index.html` 同引用 `index-CCOrgxHp.js`；`npx vue-tsc --noEmit` 本轮实跑 exit 0。
- **Playwright 浏览器 e2e 未执行**：仅 `npx playwright test --list` 验证用例装载（24 tests / 4 files）；`backend/dougong.exe` 为 21:14 旧二进制（不含 05:29 新 dist），未执行 `make e2e`（W-04）。
- **Linux+systemd 实机冒烟未跑**：Windows 开发机无法执行 sshd/visudo/fail2ban/apt/useradd/chpasswd/firewalld 语义；单测以 `memFS` + 伪命令/伪 OHS 覆盖（W-04）。
- **`govulncheck` 未跑**（CI 周期项）；**覆盖率未测**（项目未声明门槛，§4）。
- 本报告只做检查；仅写入本报告与 `INDEX.md` 对应行，未修改任何代码 / 设计文档 / 构建产物。

---

## 9. 总结

**判定：WARN**（CRITICAL 0；本模块 41 接口契约对齐 0 断裂；第 1 轮 W-01/W-02/W-03 闭环、W-04 支持面闭环；第 2 轮 I-04/I-08/I-09 闭环；余 WARN 1 项 W-04：实机/浏览器验证；INFO 7 项）

- 通过：规则扫描 **23/23**（GR-01~06 6 项 + ER-04/05 2 项 + G-01~08 8 项 + F-01~07 7 项）；对齐检查 AL-001~005 **5/5** + AL-附1~6 **6/6**；GR 机制 6/6。
- CRITICAL 违规：**0**（G-01~G-08、F-01~F-07 零违规；脚本 `go build ./... && go vet ./...` exitCode=0，本轮定向测试/typecheck/构建产物核对全绿）。
- 第 1 轮闭环：W-01 前端 `AUDIT_ACTION_TEXT` 282 码 + `PERMISSION_NAME_FALLBACK` 42 键 + en-US 23 条译文 + 测试 282/42；W-02 `frontend/dist` ↔ `backend/web/dist` 271 资产 `diff -rq` exit 0；W-03 `task.go:331,494` 文案改写 + 断言通过；W-04 e2e 支持面/读检查纳入 `/security`、`--list` 24 tests 装载通过。
- 第 2 轮闭环：I-04 两处 40→42 注释已改（`frontend/src/api/auth.ts:248`、`backend/internal/service/auth/dto.go:232`，过期计数注释扫描 0 命中）；I-08/I-09 文档残余已清（PRD AUTH_012 0 / api 同步轮确认 0 / AA 待同步落点 0；api:620 通用顺序与 :650 明细一致；B.3 类型名注记、B.4 ctx 签名、B.5 口径定稿）；产物重建同步（05:29，271=271，diff 0）。
- WARN：**1**（W-04：Playwright 浏览器 e2e 未执行 + Linux systemd 实机冒烟/真实浏览器联调未跑，待目标环境验证）。
- INFO：**7**（I-01, I-02, I-03, I-05, I-06, I-07, I-08）。
- 本模块核心结论：41 接口三方逐字一致（15 GET + 26 POST）；DTO 字段/可空 0 差；7 枚举同值；44 错误码 + 23 审计码 + 42 权限键四侧一致；迁移 050 与 SQL 参数绑定合规；安全硬约束（禁 shell 拼接、路径防逃逸、写前备份回滚、防锁死、密码 stdin 脱敏、公钥不返原文）读码核实；敏感信息零明文；交付产物内嵌同步。
- 建议：在 Linux 目标环境执行实机冒烟与浏览器 e2e 并回填本报告（W-04），完成后可转 PASS。
