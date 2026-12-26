# server-security Go 后端代码生成任务清单

> 创建时间：2026-12-26
> 设计文档：`D:/Project/dougong-panel/profiles/dougong-panel/workspace/02-detailed/api/server-security-api.md`（D3 v1.0）
> 补充输入：`prd-server-security.md` v1.0、`01-solution/04-business-enum.md`、`d0-clarification-server-security-2026-12-26.md`
> 代码输出：`D:/Project/dougong-panel/backend`
> 服务名：dougong（单二进制，模块前缀 `/security`）

## 数据层

- [x] T01 · 生成 DDL 与迁移
  - 输入：设计文档 §5.3 DDL
  - 输出：`internal/store/migrations/050_security_task.sql`（`security_task` 单表 + 3 索引含全机单在途互斥部分唯一表达式索引）

## 代码生成

- [x] T02 · 生成 store 层
  - 加载 skill：stack-specs（backend-01-architecture / backend-03-patterns）
  - 输入：T01 的 DDL
  - 输出：`internal/store/serversecurity/{models,repo}.go`（TaskRepo + TxStore + Audit 同事务视图；SQL 仅此层，全部参数绑定）

- [x] T03 · 生成错误码与权限/审计/菜单接线
  - 输出：`internal/errcode/serversecurity.go`（SEC_001~044 双语）、`internal/service/auth/permissions.go`（+security.view / security.manage，42 键 / readonly 17 键）、`internal/service/audit/audit.go`（+23 审计动作码与对象类型）、`cmd/dougong/main.go`（菜单 Order 710 / Icon shield / 模块装配 / 启动恢复）
  - 适配层补充：`internal/adapter/sysd` 新增 `ReloadUnit`（B.4）；`internal/service/firewall` 新增只读 `FirewallAllowanceGateway` 实现（B.3）；`internal/adapter/envpack` + `internal/service/envmgmt` 新增 `SystemPackageGateway` 实现（B.5）

- [x] T04 · 生成 service 层
  - 输入：设计文档 §4.1~§4.6 业务规则
  - 输出：`internal/service/serversecurity/*.go`（DTO、常量、可注入依赖、SSH / 公钥 / fail2ban / 系统用户与组 / sudoers / 巡检与修复 / 安全更新 / 异步任务与启动恢复、写互斥、备份保留、审计）

- [x] T05 · 生成 api 层
  - 加载 skill：stack-specs（backend-02-api-conventions）
  - 输入：设计文档 §3.3 权限矩阵 + §4/§5.1 接口清单
  - 输出：`internal/api/serversecurity/{module,handler}.go`（41 接口：15 GET 读组 + 26 POST 写组；中间件链 InitGuard → AuthRequired → CsrfGuard(POST) → RequirePerm）

## 测试与验证

- [x] T06 · 生成单元测试
  - 输出：`internal/store/serversecurity/repo_test.go`、`internal/service/serversecurity/*_test.go`、`internal/api/serversecurity/module_test.go`、适配层/权限计数测试更新

- [x] T07 · Go 编码规则合规检查（**必须**）
  - 加载规则：`go-vue3/rules/backend-rules.md` §8 Gate 2 扫描清单
  - 执行 G-01~G-08 全部扫描 + 人工核对；并执行构建门禁 `go build ./... && go vet ./...`（仓库根）
  - 不通过则回到对应任务修复，通过后标记 `[x]`

## 执行记录（2026-12-26）

- T01：`internal/store/migrations/050_security_task.sql`（security_task 单表 + 3 索引含全机单在途部分唯一表达式索引；随 `store.Migrate` 自动应用）。
- T02：`internal/store/serversecurity/{models,repo}.go`（TaskRepo Create/GetByID/List/InFlight/MarkRunning/Finish/RecoverOne/RecoverInFlightOnStart + TxStore 同事务审计视图；全部 SQL 参数绑定）。
- T03：`internal/errcode/serversecurity.go`（SEC_001~044 双语）；`internal/service/auth/permissions.go`（+security.view / security.manage；权限目录 42 键 / readonly 17 键 / 17 分组，测试同步）；`internal/service/audit/audit.go`（+23 动作码 + 11 对象类型）；`cmd/dougong/main.go` + `security_wire.go`（菜单 security Order 710 Icon shield；模块装配；启动恢复；B.3/B.5 适配器；模块已注册）；`internal/adapter/sysd/gateway.go` 新增 `ReloadUnit`（B.4）；`internal/service/firewall/allowance.go` 只读放行查询（B.3）；`internal/adapter/envpack/system.go` + `internal/service/envmgmt/system_package.go` 系统包通道 OHS（B.5）。
- T04：`internal/service/serversecurity/{consts,deps,dto,errors_helpers,service,ssh,sshkey,fail2ban,accounts,sudoers,check,update,task}.go`（41 接口业务 + 任务 worker/启动恢复 + 写互斥 + 备份保留 20 份 + 审计）。
- T05：`internal/api/serversecurity/{module,handler}.go`（41 路由：15 GET 读组 security.view / 26 POST 写组 security.manage + CSRF）。
- T06：新增测试 `internal/store/serversecurity/repo_test.go`、`internal/service/serversecurity/*_test.go`、`internal/api/serversecurity/module_test.go`、`internal/service/firewall/allowance_test.go`、`internal/adapter/envpack/system_test.go`、`internal/service/envmgmt/system_package_test.go`（server-security 三包 57 个顶层测试 / 73 含子用例全通过；适配层 4 个测试通过）。
- T07：gofmt 无差异；Gate 2 扫描 G-01~G-08 通过（G-01 exec.CommandContext 仅参数数组且 noshellcheck 0 阻断；G-02/G-04/G-05/G-06/G-08 核对通过；G-03 命中 `PermitRootProhibitPassword = "prohibit-password"` 为枚举值非凭据）；`go build ./... && go vet ./...`（仓库根）全绿。
