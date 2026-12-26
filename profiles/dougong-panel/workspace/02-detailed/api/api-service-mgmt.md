# 斗拱面板 systemd 服务管理（service-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.3 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-26（**v1.3 server-security 跨模块契约登记（B.4，Gate 1 WARN 自动修复轮）**：SysdGateway 新增 `ReloadUnit(ctx, name)`（graceful reload；不支持时调用方回退 RestartUnit）；JournalGateway.Read 新增 server-security 作为 fail2ban 日志回退消费方；零 HTTP 接口 / 零 DDL / 零错误码 / 零枚举变更；6.1 +v1.3 行；详见文末增量 v1.3）；2026-12-21（**Gate 1 订正注记，不升版本（B3 W-05）**：4.1.5 SysdGateway 契约块后补消费方注记——site-mgmt 的 Apache/Caddy 生效沿用既有 RestartUnit 重启 apache2 / httpd / caddy 服务，方法集不变、无 ReloadUnit（graceful reload 列二期）；6.1 +订正行）；2026-11-30（v1.2 用户裁决 1：服务日志对只读角色的可见范围——GET /services/unit/logs 仍对 admin、readonly 开放，但 readonly 请求面板托管应用单元（名称以 `dougong-app-` 开头）时拒绝 AUTH_008，不暴露单元是否存在；list/detail 响应 +canViewLogs；判定规则与前缀常量见 D-12。v1.1 v0.7 迭代增量：C3 服务日志——新增 GET /services/unit/logs（尾部读取 + 游标续读）与错误码 SVC_009；新增系统日志读取网关契约 JournalGateway；零 DDL） |
| 输入 | prd-service-mgmt.md v1.2（完备性检查通过：G 5/5、T 适用 4/4、N 4/4；FR-10 服务日志查看含用户裁决 1 的可见范围、待对齐-5 已裁决）、**用户裁决 1（2026-11-30，服务日志对只读角色的可见范围）**、api-app-mgmt.md v1.6（D-06 单元命名 `dougong-app-{name}.service` / APP_UNIT_PREFIX、D-11 ⚠️A8 应用日志 admin 专属）、domain-model.md v1.3（service-mgmt 域：1 实体 systemd_service，无聚合根）、d0-clarification-service-mgmt.md、d0-clarification-v0.7-iteration-2026-11-30.md（C3）、D1 三文档（BA/AA/FL v1.2） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话（R-02）；鉴权=RBAC 两角色边界矩阵（ADR-018）；包络字段沿全项目既有契约 `message`（栈规约 §1 `msg` 的项目级统一偏差）；路径沿项目三段式 `/domain/resource/action`（G1-08，栈规约 §3 REST 形态的项目级裁剪）；**零持久化**（kb 拍板：无表、无 DDL、无 SQL；systemd 交互经 dbus，R-08） |

## 1. 模块设计概述

### 1.1 业务背景及目标

systemd 服务管理是斗拱面板「发现即接管」哲学（R-15）的最直接承载：system 级管理器上已装的 unit 不重装、不注册，经 dbus 实时投影自动纳入面板服务列表（零持久化、无服务台账）；管理员对其执行启动/停止/重启与开机自启切换，全部操作等待执行终态并如实反馈（D-01），且逐笔留痕审计（R-03）。只读用户同等查看服务全集（ADR-018「全可看」）；**v1.1 起两种角色均可只读查看单个服务的最近若干行运行日志并实时跟随（C3）**——日志来自本机系统日志，面板只读不改写；**v1.2（用户裁决 1）：面板托管应用的单元（名称以 `dougong-app-` 开头）的日志仅管理员可看，只读角色请求被拒且不暴露该单元是否存在（D-12）**。服务对象：单机自托管的管理员（admin）与只读用户（readonly）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | system 级 unit 清单投影（全类型）、服务列表/过滤搜索/unit 属性只读查询、**服务日志只读查询（v1.1：最近 N 行尾部读取 + 游标续读；v1.2：面板托管应用单元仅管理员可读，D-12）**、.service 的 start/stop/restart/enable/disable 五个动作接口（等待终态） |
| 本模块不做（接口边界） | ① 进程 TOP 列表——归 monitoring；② 日志清理 / 导出下载 / 按时间范围检索——不做（v1.1 起只读查看已纳入本模块，原「journalctl 服务日志——二期」翻转）；③ unit 文件编辑——不做；④ user 级管理器 unit——非目标（仅 system 级）；⑤ 服务页面外壳与导航——归 panel-core；⑥ 认证/鉴权/审计本体——复用 account-auth 中间件与 AuditService.Record（本模块仅声明依赖） |
| 与存储的关系 | **零持久化**：无表、无 DDL、无 SQL（kb 拍板；domain-model.md 存储映射说明「service-mgmt→无表」）；systemd_service 为 dbus 实时投影 |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | 启停/重启为**同步等待终态**：接口保持至 systemd 侧 Job 完成（成功/失败）或 90s 上限；超时返回 SVC_006（任务仍在执行，终态经列表刷新确认），审计记 failure + detail.timeout=true；**不做 202+轮询异步形态**、不做「提交即成功」假反馈（PRD D1 落定口径） | 单机运维操作通常秒级完成；90s 对齐 systemd 默认 TimeoutStartSec/TimeoutStopSec 上限情形；同步形态使一次请求即得终态，免轮询通道。**关闭 prd-service-mgmt.md 待对齐-1** |
| D-02 | 服务列表**全量返回不分页**：按 unit 名称字典序升序；状态过滤（多值）与名称搜索在服务端执行（R-14） | 单机 unit 数量级为数十至数百，量级有界（PRD N1）；全量返回使前端过滤/搜索零额外往返。**关闭 prd-service-mgmt.md 待对齐-2 分页部分** |
| D-03 | 投影刷新=**按需拉取**：列表/属性每次请求即时读取 dbus（I-01 无缓存层）；操作响应内含操作后状态快照（免二次查询）；无服务端推送/长轮询（monitoring D-01 同口径，轻量哲学） | dbus 读取为轻量本机调用，按需拉取即最新实况；页面自动刷新节奏归 D4 呈现。**关闭 prd-service-mgmt.md 待对齐-2 刷新部分** |
| D-04 | subState=**字符串透传**（systemd 实际值，如 running/exited/waiting），不建模枚举；展示归类归 D4 | sub 状态跨 unit 类型不统一（service/timer/mount 各异），为 systemd 开放集合，枚举化会失真或频繁扩充。**关闭 prd-service-mgmt.md 待对齐-3** |
| D-05 | 自启状态=**透传 systemd 实际值**（enabledState 字符串，两态 enabled/disabled 为 kb 拍板主轴）；响应附服务端权威计算的 `canToggleAutostart`（=enabledState∈两态 ∧ canOperate，⚠️A14）；非两态值（static/indirect/masked 等）只读展示、切换接口对之返回 SVC_005 | 列表呈现不因两态模型失真；切换入口判定由服务端权威给出（R-14 精神：前端不自行推断）。**关闭 prd-service-mgmt.md 待对齐-4** |
| D-06 | **操作与审计非同事务**：业务动作在 systemd 侧（非 SQLite 事务域），动作完成后经 AuditService.Record 独立写入；写入失败重试一次，仍失败则记面板运行日志兜底、不影响操作结果返回 | account-auth I-05「同事务」的前提是变更落 SQLite；本模块动作不可回滚，强一致不可达成——如实降级并显式声明（与 account-auth 语义差异点） |
| D-07 | 零持久化声明：全部数据为 dbus 投影（进程内临时对象），无任何表/DDL/SQL；面板重启无本地服务状态 | kb 拍板不落库；无台账即无幽灵条目（PRD FR-02） |
| D-08 | 混合模式（MIXED）声明：systemd_service 实际为自管投影（数据源=本机 systemd，无外部同步源，R-09），不设 manage_mode 字段；写侧为动作转发（start/stop/restart/enable/disable）非数据 CRUD | 分册 Step 2 默认混合模式；本模块无托管侧、无数据写入侧 |
| D-09 | 操作目标寻址=**unit 全名**（如 `nginx.service`，含类型后缀）；服务端校验名称形态（官方后缀集）→ 存在性 → 类型边界 →（自启切换）两态主轴，逐级返回 SVC_001/003/004/005 | 名称含后缀即自校验类型，避免歧义；R-14 全部服务端校验 |
| D-10 | **服务日志读取口径**（v1.1，C3）：`GET /services/unit/logs` 经系统日志工具读取，命令为**参数数组**（`journalctl --no-pager -o json -u {unit}` + 尾部参数 `-n {lines}`，或续读参数 `--after-cursor={cursor}`〔**续读不带 `-n`**——代码对齐订正（2026-12-01）：实测 journalctl 对 `--after-cursor` 组合 `-n` 时取「游标后最前 N 条」而非最新 N 条、加 `--reverse` 则完全忽略游标，字面命令无法满足 D-11「只返回最新 lines 行 + truncated」〔首次超窗后续读会以 nextCursor 跳过被丢弃的旧条目，造成永久漏行〕；故续读一次取游标后全部新增条目〔时间升序〕，由 LogReader 截尾取最新 lines 行并置 truncated；窗口体量受前端约 2s 轮询节奏与 LOG_QUERY_TIMEOUT 封顶〕），不经 shell、不拼接用户输入（R-08 延伸至日志工具调用）；unit 名只作为 `-u` 的参数值出现且先过 SVC_001 形态校验（形态正则不允许 `*`/空白/shell 元字符），游标先过格式校验（LOG_CURSOR_PATTERN）；输出取 `-o json` 逐行解析——时间戳取条目实时时间（微秒 → RFC3339 UTC）、正文取消息字段、游标取条目游标字段；面板不解析正文语义、不过滤、不改写；单行正文超 LOG_LINE_MAX_BYTES 按字节截断并回退到 UTF-8 边界；命令超时 LOG_QUERY_TIMEOUT，超时即终止子进程 | 取 `-o json` 而非默认文本：免解析带本地化/时区前缀的文本行，字段稳定；journal 没有读取条目的 dbus 标准 API，日志工具是系统自带的唯一读取通道（仓内先例：app-mgmt D-11 `journalctl -u`、cronx 日志源）；适配层单列为 **adapter/journalx**（sysd 包保持「dbus 唯一 systemd 交互出口」的既有声明，不混入外部命令）；日志工具二进制路径复用既有配置键 `cron.journalctl_bin`（默认 journalctl，main 装配注入），无新增配置键 |
| D-11 | **尾部读取 + 游标续读，实时跟随=轮询**：无 afterCursor → 取最近 lines 行；有 afterCursor → 取该游标之后的新增条目、最多 lines 行（超出只返回最新 lines 行并置 truncated=true）；响应 `nextCursor`=本次最后一条的游标（无条目时原样回传入参游标；无入参游标且无条目时 null），客户端下次续读带回（nextCursor 为 null 时续取省略 afterCursor，见 4.1.4 实现约定 ③）；游标由系统日志定义、面板只透传不解析；**实时跟随由前端约 2s 一次带 nextCursor 的轮询实现**，不建 WebSocket / 长连接 / 常驻跟随子进程 | 轮询无每连接进程、无常驻 goroutine（轻量取向与 monitoring D-01 一致）；跟随推送需常驻子进程与连接生命周期管理，收益不成比例；游标续读为系统日志原生能力，保证不重不漏；每次调用短生命（≤10s）；不刷新包索引式的副作用——读取是纯只读命令。**v1.2（用户裁决 1）跟随同样受限**：跟随是轮询续读，每一次续读都是独立的 GET 请求，各自经过完整中间件链与同一个单元级角色守卫（D-12）；不存在可「先以管理员身份建立、再降级沿用」的常驻跟随流（无 WebSocket / 长连接 / 服务端跟随会话）；游标不是授权凭证——管理员期间取得的 nextCursor 若被只读角色用于 `dougong-app-*` 单元，同样在守卫处被拒（守卫先于游标使用）；会话角色按每次请求重新读取（account-auth AuthRequired 逐请求校验会话并载入账号当前角色）——管理员会话中途被改为只读时，下一次续取即按只读判定被拒，已加载内容不构成续读通道 |
| D-12 | **日志可见范围 = 接口角色组 + 单元级守卫（v1.2，用户裁决 1；v1.1 的「待裁决登记」已裁决，prd 待对齐-5 关闭）**：①接口角色组不变——GET /services/unit/logs 仍对 admin+readonly 开放（D0 v0.7 C3「两种角色都可看」），非应用单元的日志两角色同等可看；②**单元级守卫**：面板托管应用的单元（单元全名以 APP_UNIT_PREFIX=`dougong-app-` 开头，对应 app-mgmt D-06 单元命名 `dougong-app-{名称}.service`）的运行日志仅管理员可读——判定规则 `会话角色 == readonly ∧ strings.HasPrefix(name, APP_UNIT_PREFIX)` → 拒绝；按单元全名做区分大小写的前缀匹配、不限类型后缀；admin 恒放行；③拒绝码复用 **AUTH_008**（account-auth 角色边界码，与全局只读越界同码），包络 `message`=「权限不足」、`data={reason:"app_log_admin_only"}`（机器可读原因，前端正常界面不消费）；**不新增错误码**；④**守卫先于存在性校验**：校验顺序 名称形态（SVC_001）→ 单元级守卫（AUTH_008）→ 存在性（SVC_003）→ lines/afterCursor（AUTH_012）→ 读取——只读角色请求任何 `dougong-app-*` 单元一律得到同一个 AUTH_008，响应与该单元是否存在、是否在运行无关；⑤守卫在服务层（LogReadGuard，LogReader 编排的首道业务校验）执行，不以前端是否渲染入口为前提；⑥list/detail 响应给出服务端计算的 `canViewLogs`（admin 恒 true；readonly = 未命中前缀），前端据此决定是否渲染「日志」页签（D-05 同一权威口径：服务端判定、前端不自行推断、不内置前缀） | 消除对 app-mgmt ⚠️A8「应用日志 admin 专属」的绕行：面板托管应用的运行日志无论经应用管理还是服务管理入口都只对管理员可见，两模块口径一致；不新造码——专用码会形成「因是应用单元而不可看」的独立语义类，可与「不存在」区分，等于多给出一道信息，故沿 AUTH_008（先例：account-auth GET /auth/user/check 以 AUTH_008 防用户名枚举）；守卫前置于存在性校验同理；前缀常量在本模块自持、生产代码不 import app-mgmt（本模块为消费终模块，不因一条前缀规则引入跨模块编译依赖），与 app-mgmt `UnitPrefix` 的一致性由跨包测试锁定（先例：site-mgmt D-23 以测试锁定 ToolLandingConfName）；Node 应用由 PM2 管理、无 `dougong-app-*.service` 单元，其日志不经本接口可读，守卫规则对其无需特例 |

### 1.4 领域对象总览

| 领域对象 | 分类 | 承载 | 服务接口 |
|---------|------|------|---------|
| systemd_service（systemd 服务投影，unit 名称标识） | 实体 | dbus 实时投影集合（进程内，读取时整集合刷新，D-07 无表）；其日志为系统日志的一次性只读读取结果（不入对象、零台账，v1.1） | /services/unit/{list,detail,logs,start,stop,restart,enable,disable} |

无聚合根（D2 判定：A1-A4 全不通过——状态事实源在 systemd 侧、终模块无跨域引用、面板无生命周期入口、无域内子对象）；无子流程（启停为「提交→等待终态→反馈」单动作过程，domain-model.md 第四部分声明）；无关联领域对象（不持有任何面板域聚合根 ID）；无领域事件与 MQ（单机单体，R-09；审计为进程内 OHS 出站调用，D-06）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；readonly 同等查看、操作 admin 专属（ADR-018，RoleRequired + AUTH_008 边界拒绝）；动作接口 CSRF（R-02，CsrfGuard）；审计写入 AuditService.Record（R-03，D-06 降级语义）；v1.2：日志接口的单元级守卫复用其角色边界码 AUTH_008（不新增码），角色取自其会话身份 |
| panel-core | 消费其 HTTP 骨架 | `/services` 路由组挂载；入口面/外壳归 panel-core（R-10） |
| app-mgmt（v1.2，约定同步） | 遵奉者（仅命名前缀约定；无接口调用、生产代码不 import） | 其面板托管应用单元的命名前缀 `dougong-app-`（api-app-mgmt.md 常量 APP_UNIT_PREFIX / D-06）即本模块日志可见范围守卫的判定前缀 APP_UNIT_PREFIX（D-12）；同值由跨包测试锁定；口径同步落档于 api-app-mgmt.md D-11 与 prd-app-mgmt.md 跨模块登记（v1.5） |
| systemd（本机） | 动作与投影源 | dbus 通道（sysd 适配器，R-08 参数化禁 shell）；非外部业务系统对接，无 ACL 必要（R-09 零外呼）；平台前提 ADR-008 仅主流 systemd 发行版 |
| 系统日志（本机 journald，v1.1） | 日志只读数据源 | 系统日志工具参数数组读取（adapter/journalx，D-10）；目标服务存在性仍经 sysd 通道校验；日志本体不入面板库、面板不清理不改写 |
| 前端服务管理页 | 唯一消费方 | 仅经 8 个 HTTP 接口消费（5.1；v1.1 +logs）；无其他业务模块依赖本模块 |

> 跨聚合根设计（第 2 章）：不适用——本模块无聚合根（工具类裁剪矩阵第 2 章「—」），对象级约束以不变量形式列于 4.1.1。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/services/unit/{action}` 三段式（域=services、资源=unit 个体语义、动作段含 3 查询 + 5 动作）；资源单数（与 account-auth 资源单数风格一致） |
| HTTP 方法 | 读=GET（list / detail / logs），写=POST（五动作，面板内部契约，account-auth D-07 同一约定） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4 错误码（与 account-auth D-07 同一契约） |
| 时间格式 | ISO-8601 UTC（公共约定）；generatedAt 为投影生成时刻 |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 动作须带 `X-CSRF-Token` 头（R-02，CsrfGuard）；GET 豁免 |
| 中间件链 | AuthRequired → CsrfGuard（POST）→ RoleRequired（读=admin+readonly，写=admin） |
| 访问频次 | 日志跟随为 2 秒轮询（单页签约 30 次 / 分），请求计入全局访问频次（api-panel-core.md D-P24，默认 600 次 / 分）；余量充足，不单设模块级限流；同一时刻仅当前打开的日志页签在轮询（切换服务 / 关闭抽屉即停，不叠加） |
| 用户类型标注 | 读接口：admin+readonly（ADR-018 全可看；v1.1 含服务日志；**v1.2：其中日志接口对面板托管应用单元（`dougong-app-*`）仅 admin 可读，readonly 请求在服务层被拒 AUTH_008，D-12**）；写接口：admin（readonly 无界面入口 + 越界 AUTH_008 全局边界拒绝） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/CsrfGuard/RoleRequired 注册顺序见 3.1；不得自建会话解析与角色判定 |
| account-auth AuditService.Record | OHS | 操作审计经其写入（R-03）；失败重试一次后日志兜底（D-06），不得自建审计表 |
| 本机 systemd（dbus，sysd 适配器） | 数据源与动作通道 | 全部交互参数化接口调用（R-08，禁 shell 拼接）；通道不可用返回 SVC_008（不返回过期数据，I-01）；ADR-008 平台前提 |
| 本机系统日志（journalctl，adapter/journalx，v1.1） | 日志只读数据源 | 参数数组调用（D-10，禁 shell 拼接）；unit 名与游标经校验后才进入参数值位；二进制路径取配置键 `cron.journalctl_bin`；工具缺失/无权限/超时/游标失效归一 SVC_009（不返回过期内容） |
| 单元级日志可见守卫（LogReadGuard，v1.2） | 领域规则（服务层） | 只读角色 ∧ 单元全名以 APP_UNIT_PREFIX 开头 → AUTH_008（data.reason=app_log_admin_only）；先于存在性校验与系统日志读取（D-12/I-09）；角色取自会话身份（中间件已认证），不自建会话解析；同时为 list/detail 计算 canViewLogs；前缀常量与 app-mgmt UnitPrefix 同值由跨包测试锁定 |
| panel-core | 框架 | 路由组挂载 `/services`；不得越界承载业务逻辑 |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；本模块无访客可达面（全部位于登录会话后）。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /services/unit/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /services/unit/detail | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /services/unit/logs | ✓ | ✓（ADR-018 全可看；**但 `dougong-app-*` 单元 → AUTH_008**——服务层单元级守卫，v1.2 D-12，先于存在性校验） | —（GET） |
| POST /services/unit/start | ✓ | ✗（无界面入口 + AUTH_008 边界拒绝，ADR-018） | ✓ |
| POST /services/unit/stop | ✓ | ✗（同上） | ✓ |
| POST /services/unit/restart | ✓ | ✗（同上） | ✓ |
| POST /services/unit/enable | ✓ | ✗（同上） | ✓ |
| POST /services/unit/disable | ✓ | ✗（同上） | ✓ |

数据权限规则：无行级隔离——服务全集两角色可见集完全一致（列表与属性同数据，**含面板托管应用的单元本身：其存在与运行状态对两角色同样可见**）；角色差异体现在两处：①动作接口（admin 专属）；②**日志内容的单元级可见范围（v1.2，用户裁决 1）**——面板托管应用的单元（名称以 `dougong-app-` 开头）的运行日志仅 admin 可读，readonly 请求返回 AUTH_008（D-12）。readonly 动作越界由全局中间件 RoleRequired 拦截返回 AUTH_008；路由角色组由中间件统一判定，接口层不自建权限分支——**唯一例外**是日志接口的单元级守卫：它依赖请求参数中的单元名，中间件不解析业务参数，故由服务层 LogReadGuard 承担（路由角色组仍为 admin+readonly）。

### 3.4 公共规范

**错误码**（SVC_ 前缀为本模块 9 个：v1.0 新增 SVC_001~008，v1.1 新增 SVC_009；鉴权/CSRF/越界/参数校验复用 account-auth 码族——v1.2 的单元级守卫同样复用 AUTH_008，不新增码）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| SVC_001 | INVALID_UNIT_NAME | 参数错误 | unit 名称形态非法（须为 名称.类型后缀 官方格式）——形态正则不允许 `*`/空白/shell 元字符（D-09/R-14） |
| SVC_002 | INVALID_STATE_FILTER | 参数错误 | state 过滤值非法（active\|inactive\|failed 多值）——取值不在 service_active_state 枚举内 |
| SVC_003 | UNIT_NOT_FOUND | 拒绝 | 目标 unit 不存在（已卸载或名称错误，I-03 实况校验） |
| SVC_004 | UNIT_TYPE_NOT_ACTIONABLE | 拒绝 | 仅 .service 类型 unit 支持此操作（D1 落定边界；I-04） |
| SVC_005 | AUTOSTART_NOT_TOGGLEABLE | 拒绝 | 自启状态不可切换（非 enabled/disabled 两态）——自启状态不可切换（enabledState 非两态主轴，如 static；⚠️A14/I-04） |
| SVC_006 | OPERATION_TIMEOUT | 超时 | 操作超时（任务仍在执行，请稍后刷新列表确认结果）——等待终态超 90s 上限（D-01）；Job 仍在执行，终态经列表刷新确认 |
| SVC_007 | OPERATION_FAILED | 操作失败 | 操作执行失败——systemd 侧 Job 执行失败；data 携带失败原因与实际终态 |
| SVC_008 | SYSTEMD_UNAVAILABLE | 通道不可用 | systemd 不可用（列表/属性/动作共前置依赖；不返回过期数据，I-01） |
| SVC_009 | LOG_UNAVAILABLE | 通道不可用 | 服务日志读取失败（v1.1，D-10；日志工具缺失/无读取权限/查询超时/游标失效/子进程异常退出）；data.reason（五类固定文案，见 4.1.4 实现约定 ①）；不返回过期内容、不拿上次结果冒充 |
| AUTH_001/002 | （复用） | 401 | 未登录/会话过期——中间件归 account-auth |
| AUTH_003 | （复用） | 403 | CSRF 校验失败（POST 动作） |
| AUTH_008 | （复用）FORBIDDEN | 拒绝 | readonly 越界动作，附边界原因（ADR-018）；**v1.2：另用于日志接口的单元级守卫拒绝**——readonly 请求 `dougong-app-*` 单元日志（用户裁决 1，D-12），message 恒为「权限不足」、`data={reason:"app_log_admin_only"}`；先于存在性校验返回，与单元是否存在无关；不新增错误码。**两条路径的包络差异（Gate 1 登记）**：全局中间件（RoleRequired）路径不带 data，前端据 code 显示统一文案「权限不足：只读角色禁止变更操作」；`data.reason` 仅出现在服务层守卫路径，仅供排障与日志，前端不消费** |
| AUTH_012 | （复用）VALIDATION | 参数错误 | 请求参数字段级校验失败（v1.1：logs 的 lines 不在档位内、afterCursor 格式非法——data.fields[].field 指明字段；account-auth 码族） |

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义；三个服务枚举 D2 定稿，本次为引用无新增）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| service_active_state | active \| inactive \| failed | 运行维度状态（过滤参数 + 响应字段 activeState） |
| service_enabled_state | enabled \| disabled | 自启维度状态主轴（实际透传可含非两态值，D-05） |
| unit_type | service \| socket \| timer \| mount \| path \| target \| automount \| slice \| swap \| scope \| device | unit 类型（响应字段 + SVC_004 边界判定取值域） |
| panel_role | admin \| readonly | 权限模型角色（引用，account-auth 定稿） |
| audit_action / audit_result | change \| security / success \| failure | 操作审计类别与结果（引用，account-auth 定稿） |

**业务常量**（操作审计细粒度动作码，非枚举池条目）：`service_started / service_stopped / service_restarted / service_enabled / service_disabled`（action 列存此码，category=audit_action.change，object_type=`systemd_service`，object_id=unit 全名）。

**业务常量**（操作参数，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| 操作终态等待上限 | 90s | D-01；对齐 systemd 默认 TimeoutStartSec/TimeoutStopSec 上限情形 |
| 自启切换调用形态 | 轻量同步（无 Job 等待） | enable/disable 即时返回，结果反馈口径与 D-01 一致（如实反馈） |
| unit 名称形态 | `^[A-Za-z0-9@._-]+\.(service\|socket\|timer\|mount\|path\|target\|automount\|slice\|swap\|scope\|device)$` | D-09/SVC_001 校验依据（后缀集=unit_type 官方全集；单元格内的 `\|` 为表格转义，实际正则为 alternation 竖线，与代码常量 unitNamePattern 逐字一致） |
| LOG_TAIL_OPTIONS（v1.1） | 200, 500, 1000 | 服务日志行数档位（D-10；默认 200；非档位值 → AUTH_012 field=lines，沿 app-mgmt D-11 档位先例） |
| LOG_QUERY_TIMEOUT（v1.1） | 10s | 单次日志查询命令超时（D-10；超时终止子进程 → SVC_009） |
| LOG_LINE_MAX_BYTES（v1.1） | 4096 | 单行正文字节上限（D-10；超出按字节截断并回退到 UTF-8 边界，截断处以「…」结尾） |
| LOG_CURSOR_PATTERN（v1.1） | `^[A-Za-z0-9+/=;]{1,512}$` | 续读游标格式校验（D-10；游标为系统日志定义的 `s=…;i=…;m=…;t=…;e=` 形态串，面板只校验字符集与长度、不解析；不合 → AUTH_012 field=afterCursor） |
| APP_UNIT_PREFIX（v1.2） | `dougong-app-` | 面板托管应用单元的名称前缀——日志可见范围守卫的判定依据（D-12）：readonly ∧ 单元全名以此前缀开头 → AUTH_008；canViewLogs 同源计算；与 app-mgmt 单元命名常量（api-app-mgmt.md 常量 APP_UNIT_PREFIX / 代码 appmgmt.UnitPrefix）同值——本模块自持一份（代码常量 AppUnitPrefix，包 service/servicemgmt），生产代码不 import app-mgmt，同值由跨包测试锁定；区分大小写的前缀匹配 |
| 日志工具二进制（v1.1） | 配置键 `cron.journalctl_bin`（默认 journalctl） | 复用既有配置键（cron 日志通道同源），main 装配注入 adapter/journalx；无新增配置键 |

**配置项**：无新增——等待上限/操作形态/日志档位与超时为编译期常量（D-01/D-10 定值）；日志工具二进制路径复用 `cron.journalctl_bin`。

## 4. 领域对象与服务详细设计

> 本模块无聚合根（工具类），本章按领域对象组织；各节保持与先例一致的子节结构（领域模型→状态模型→子流程→接口设计→事件与集成）。

### 4.1 systemd_service（systemd 服务投影，实体 + 发现/动作链路）

#### 4.1.1 领域模型

**表结构组合**：无表（D-07 零持久化）。systemd_service 驻留进程内，为每次 dbus 读取时重建的投影集合（读取即刷新，无驻留缓存层）；操作动作直达 systemd（动作契约），不经投影对象中转持久化。

**投影条目字段清单**（列表/属性/动作响应的共同数据源）：

| 字段 | 类型 | 说明 |
|------|------|------|
| name | string | unit 全名（如 `nginx.service`），投影标识与动作寻址（D-09） |
| unitType | enum(unit_type) | unit 类型（由 name 后缀归一，官方 11 类全集） |
| activeState | enum(service_active_state) | 运行维度状态（active/inactive/failed） |
| subState | string | 运行细分透传（running/exited/waiting…，跨类型不统一，D-04） |
| enabledState | string | 自启状态透传（enabled/disabled 为主轴，可含 static 等，⚠️A14/D-05） |
| description | string \| null | unit 描述（detail 返回；list 不返回，载荷考虑） |
| loadState | string \| null | 加载状态透传（loaded/not-found/errored…，detail 返回） |
| canOperate | bool | 服务端计算：unitType==service（操作入口判定，D-05 同权威口径） |
| canToggleAutostart | bool | 服务端计算：canOperate ∧ enabledState∈{enabled,disabled}（⚠️A14） |
| canViewLogs | bool | 服务端计算（v1.2，用户裁决 1）：当前会话角色可否查看该单元的日志——admin 恒 true；readonly = name 不以 APP_UNIT_PREFIX 开头（D-12，LogReadGuard 计算）；list 与 detail 均返回；随会话角色而异（同一单元两角色取值可不同），前端据此渲染「日志」页签、不自行推断 |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 投影真实性：list/detail 响应恒为当次 dbus 读取快照；无缓存层、无陈旧数据回退；通道不可用返回 SVC_008 而非过期数据 | 读取侧保证（每次请求即时读取，D-03） |
| I-02 | 零持久化：systemd_service 不落库，面板重启无本地服务状态；操作历史不在本模块留存（审计归 account-auth） | 结构保证（无表） |
| I-03 | 集合实况一致：列表内容=当次读取时系统已装 unit 全集（新装自动出现、卸载自动消失，PRD FR-02）；动作目标的实况存在性前置校验（SVC_003） | 读取+动作侧校验 |
| I-04 | 动作边界：动作接口仅接受 unitType=service（SVC_004）；自启切换仅接受 enabledState∈两态主轴（SVC_005）；逐级校验顺序见 D-09 | UnitActionGuard 统一校验 |
| I-05 | 终态反馈：start/stop/restart 在 Job 终态（成功/失败）或 90s 超时前不返回；任何情况下不返回「提交即成功」语义 | 动作编排保证（D-01） |
| I-06 | 操作可审计：每个动作接口调用恰好产生一条审计记录（success/failure/超时=failure+detail.timeout，R-03）；审计写入失败按 D-06 降级并日志兜底 | UnitActionService 编排 |
| I-07 | 自启透真：enabledState 恒为 systemd 实际值；canToggleAutostart 恒按 I-04 口径由服务端计算，前端不自行推断 | D-05 权威计算 |
| I-08 | 日志只读（v1.1）：服务日志接口只读取系统日志，不产生、不修改、不清理任何日志条目；不写审计（查看类）；读取结果不缓存（每次请求即时读取，失败不回退旧结果） | 结构保证（无写路径）+ 读取侧即时执行 |
| I-09 | 应用日志不绕行（v1.2）：面板托管应用单元（name 以 APP_UNIT_PREFIX 开头）的日志仅 admin 可读；readonly 的日志请求在该前缀下一律 AUTH_008，且判定先于存在性校验与系统日志读取——任何路径（首次读取、游标续读、跟随轮询）都不返回日志条目；拒绝响应不因单元是否存在而异 | LogReadGuard 服务层守卫（先于 SVC_003 与 JournalGateway 调用） |

**领域服务**：ServiceProjector（清单/属性投影组装 + 状态过滤/名称搜索）、UnitActionService（动作编排：校验→提交→等待终态→审计）、SysdGateway（dbus 通道包装，R-08；唯一 systemd 交互出口）、**LogReadGuard（v1.2：单元级日志可见守卫——会话角色 × 单元名前缀判定，LogReader 编排的首道业务校验，并为 list/detail 计算 canViewLogs）**、**LogReader（v1.1：服务日志读取编排——名称形态 → 单元级守卫〔v1.2〕→ 存在性 → lines/游标格式校验 → 调用 JournalGateway，参数归一与结果组装）**。

#### 4.1.2 状态模型

面板侧无自有状态机写入（I-02 零持久化）；双维度状态机为 **systemd 侧事实源的投影呈现**（kb 拍板，两维度独立）：

| 维度 | 状态（枚举） | 流转（systemd 侧） | 面板触发 |
|------|-------------|-------------------|---------|
| 运行 | service_active_state：active ⇄ inactive / failed | 启动/停止/重启 Job 终态决定 | POST /services/unit/{start,stop,restart}（FR-06/07） |
| 自启 | service_enabled_state：enabled ⇄ disabled（两态主轴） | enable/disable 配置动作 | POST /services/unit/{enable,disable}（FR-09） |

辨析：① activating/deactivating 等 systemd 瞬时执行态不进入面板状态模型——以「操作在途」（接口未返回/前端进行中态）表达，终态仍落三态（I-05）；② subState 为运行细分展示属性而非独立状态机（D-04）；③ 自启切换不产生运行状态流转（两维度正交，kb 拍板）；④ 投影状态变更=下次读取刷新（D-03），面板不写状态。无审批/驳回环节（PRD 第六部分末注）；无状态历史表（操作追溯经 account-auth audit_log）。

#### 4.1.3 子流程设计

无（启停/重启为单动作过程，无独立生命周期状态；自启切换为单配置动作；服务发现纳管为后台投影链路——domain-model.md 第四部分已声明）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /services/unit/list | GET | admin+readonly | 服务全集列表（状态过滤 + 名称搜索） |
| /services/unit/detail | GET | admin+readonly | 单 unit 基本属性快照 |
| /services/unit/logs | GET | admin+readonly（readonly 对 `dougong-app-*` 单元 → AUTH_008，D-12） | 服务日志（最近 N 行尾部读取 / 游标续读；v1.1 D-10/D-11；v1.2 单元级守卫） |
| /services/unit/start | POST | admin | 启动（等待终态，D-01） |
| /services/unit/stop | POST | admin | 停止（等待终态） |
| /services/unit/restart | POST | admin | 重启（等待终态；failed 服务首要恢复动作） |
| /services/unit/enable | POST | admin | 开机自启启用（轻量同步） |
| /services/unit/disable | POST | admin | 开机自启禁用（轻量同步） |

**接口详情**（请求/响应/校验）：

- **GET /services/unit/list**：query `{state?, search?}`。校验（R-14）：state 非空时为逗号分隔的 service_active_state 多值（如 `active,failed`），任一值非法 → SVC_002；search 为名称子串（不区分大小写）。处理：即时读取全量清单（I-01/I-03）→ 服务端过滤/搜索（D-02）→ 名称字典序升序。响应 data=`{items:[{name, unitType, activeState, subState, enabledState, canOperate, canToggleAutostart, canViewLogs}], total, generatedAt}`——total=过滤后条数；generatedAt=投影生成时刻（数据新旧可辨识，monitoring D-08 同口径）；列表不含 description（单点 detail 承载，载荷考虑）；`canViewLogs`（v1.2，additive）由服务端按当前会话角色计算（D-12）。
- **GET /services/unit/detail**：query `{name}`。校验：名称形态（SVC_001）→ 存在性（SVC_003）。响应 data=`{name, unitType, activeState, subState, enabledState, canOperate, canToggleAutostart, canViewLogs, description, loadState}`（`canViewLogs` v1.2 新增，additive，口径同 list）。
- **GET /services/unit/logs**（v1.1，C3；v1.2 单元级守卫）：query `{name, lines?, afterCursor?}`。校验（R-14；顺序即 D-12）：名称形态（SVC_001）→ **单元级守卫（v1.2）：readonly ∧ name 以 APP_UNIT_PREFIX 开头 → AUTH_008，`message`=「权限不足」，`data={reason:"app_log_admin_only"}`——先于存在性校验，单元不存在时同样返回此响应而非 SVC_003** → 存在性（SVC_003，经 sysd 通道；服务不存在即无日志可看）→ lines 省略取 200，非空须 ∈ LOG_TAIL_OPTIONS（否则 AUTH_012 field=lines）→ afterCursor 省略或为空=尾部读取，非空须匹配 LOG_CURSOR_PATTERN（否则 AUTH_012 field=afterCursor）。处理（D-10/D-11）：无游标 → 取最近 lines 行；有游标 → 取该游标之后的新增条目、最多 lines 行；单行正文按 LOG_LINE_MAX_BYTES 截断；命令超时 LOG_QUERY_TIMEOUT。响应 data=`{name, lines, entries:[{ts, message, cursor}], nextCursor: string|null, truncated: boolean, generatedAt}`——entries 按时间升序；`nextCursor`=最后一条的游标（无条目时有入参游标则原样回传、否则 null）；`truncated`=续读时新增条目超过 lines（只返回了最新部分）。失败：SVC_009 data.reason（五类固定文案，见下「实现约定」①）。审计：—（查看类，I-08；v1.2 守卫拒绝同样不写审计——与全局只读越界拒绝同口径）。日志内容为纯文本，前端按文本渲染不得当作 HTML 解析。
  - **服务日志实现约定（Gate 1 登记，供代码阶段照做；D-10/D-11 的细化，不改请求 / 响应形状）**：
    - ① **SVC_009 `data.reason` 五类固定文案**（用户可见、不含内部术语；与 4.1.5 哨兵错误一一对应）：日志工具缺失（ErrBinNotFound）→「系统缺少读取日志的工具，无法查看服务日志」；无读取权限（ErrDenied）→「没有权限读取这个服务的日志」；查询超时（ErrTimeout）→「读取日志超时，请稍后重试」；游标失效（ErrCursorInvalid）→「日志读取位置已失效，请重新加载」（既有）；子进程异常退出（其他非 0 退出）→「读取日志时出现意外错误」。诊断细节（stderr 首行、退出码、耗时）只进服务端结构化日志，不进响应。
    - ② **非 UTF-8 消息降级**：`journalctl -o json` 对非 UTF-8 的 MESSAGE 输出数字数组（逐字节）；适配层按字节还原，无效 UTF-8 序列的每个字节替换为 U+FFFD（�），**不丢弃整行**；LOG_LINE_MAX_BYTES 截断作用于还原后的字节串；MESSAGE 之外的字段同为数字数组时同法处理；游标字段异常（非字符串）时该条目 cursor 置空且不作为 nextCursor 来源。
    - ③ **nextCursor 为 null 时的续取**：客户端仅在上次响应 nextCursor 非 null 时携带 `afterCursor`；为 null（尾部读取无条目）时下一次续取省略 afterCursor（退化为尾部读取，重新建立游标基线）。服务端语义不变（afterCursor 省略 = 尾部读取）。
    - ④ **单次响应上限**：约 `lines × (LOG_LINE_MAX_BYTES + 约 200 B 时间戳 / 游标 JSON 开销)`——1000 行档位约 4 MiB、500 行约 2 MiB、200 行约 0.8 MiB（JSON 转义可使体积再增大，极端情况下不超过其二倍）；前端按此上限设计渲染（追加后最旧行丢弃，PageSpec 6.1）。
    - ⑤ **日志行渲染 key**：前端以 `entries[].cursor` 作为行 key（不用时间戳或数组下标——同一时间戳可有多条、续取追加后下标漂移）；游标不展示（FR-10 ①）。
- **POST /services/unit/start**：req `{name}`。校验顺序（D-09/I-04）：名称形态（SVC_001）→ 存在性（SVC_003）→ unitType=service（SVC_004）→ 提交 systemd 并等待终态（≤90s）。成功 data=`{name, activeState, subState, enabledState}`（操作后投影快照，免二次查询）；Job 失败 → SVC_007，data=`{name, reason, activeState}`（失败原因 + 实际终态）；超时 → SVC_006，data=`{name, note}`（note=「任务仍在执行，请稍后刷新列表确认终态」）。审计：service_started（change；result 按 成功=success / Job 失败与超时=failure，超时 detail.timeout=true，D-01/D-06）。
- **POST /services/unit/stop**：同 start 结构（等待终态）；审计：service_stopped。
- **POST /services/unit/restart**：同 start 结构（active/inactive/failed 均可发起，failed 为首要恢复对象）；审计：service_restarted。
- **POST /services/unit/enable**：req `{name}`。校验：形态（SVC_001）→ 存在性（SVC_003）→ unitType=service（SVC_004）→ canToggleAutostart（SVC_005）。轻量同步调用（无 Job 等待），成功 data=`{name, enabledState:"enabled"}`（刷新值）；systemd 拒绝（如配置只读）→ SVC_007。审计：service_enabled（change；结果如实）。
- **POST /services/unit/disable**：同 enable 结构，成功 data=`{name, enabledState:"disabled"}`；审计：service_disabled。

**跨接口复用规则**：unit 名称形态校验/存在性校验/类型边界/两态主轴校验统一走 UnitActionGuard（I-04，SVC_001/003/004/005 映射）；读接口的存在性校验复用同一 Guard（SVC_003；v1.1 logs 同）；操作审计统一走 `AuditService.Record`（D-06）；等待终态统一由 SysdGateway 的 Job 等待包装承载（I-05）；日志读取统一经 LogReader → JournalGateway（v1.1）；日志可见范围判定（含 canViewLogs 计算）统一走 LogReadGuard（v1.2，I-09）。

**幂等语义**：start/stop/restart/enable/disable 重复提交在 systemd 侧安全无副作用（如对 active 服务 start 为 no-op 成功，systemd Job 语义）；面板侧防重复提交为前端在途态（PRD N2/P3 过程数据），非服务端一致性手段——服务端不设逐 unit 操作锁（并发重复动作安全）。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件（单机单体，R-09）。「仓储契约」为零持久化替代——**dbus 网关契约（进程内适配层，非 SQL；R-08 唯一 systemd 交互出口）**：

```
SysdGateway {
  ListUnits() ([]UnitSnapshot, error)              // system 级全量清单投影（I-01/I-03）
  GetUnit(name) (UnitDetail, error)                // 单 unit 属性（含 description/loadState）
  StartUnit(name) (JobResult, error)               // 提交 + 等待 Job 终态（≤90s，I-05）
  StopUnit(name) (JobResult, error)
  RestartUnit(name) (JobResult, error)
  ReloadUnit(ctx context.Context, name string) (JobResult, error) // v1.3（B.4）：尝试 graceful reload（dbus Manager.ReloadUnit / TryRestartUnit 语义，等待 Job 终态 ≤90s）；单元不支持 reload 时返回明确错误，调用方回退 RestartUnit
  EnableUnit(name) error                           // 轻量同步（无 Job 等待）
  DisableUnit(name) error
}
JobResult { Succeeded bool; Reason string; ActiveState string; SubState string }
约束：全部经 dbus 参数化调用（R-08 禁 shell 拼接）；通道错误归一为 SVC_008 语义；等待包装含超时中断（返回超时语义而非挂起）
```

> 消费方注记（2026-12-21，v0.8.1 B3 Gate 1 订正 W-05，不升版本）：site-mgmt 的 Apache/Caddy 适配器配置校验通过后沿用既有 `SysdGateway.RestartUnit` 重启 `apache2` / `httpd` / `caddy` 服务（连接短暂中断；graceful reload 列二期——SysdGateway 无 ReloadUnit）；本契约方法集不变、无新增方法。
> 消费方注记（2026-12-26，v1.3 B.4 server-security 跨模块契约登记）：server-security 复用 `SysdGateway`（GetUnit / StartUnit / StopUnit / RestartUnit / EnableUnit / DisableUnit）并新增消费 `ReloadUnit(ctx, name)`——`POST /security/ssh/update` 优先 `ReloadUnit`，不支持/失败回退 `RestartUnit`，再做 `GetUnit` 状态确认；`JournalGateway.Read` 新增 server-security 作为 fail2ban 日志回退（unit=`fail2ban.service`）；系统服务清单治理不变（server-security-api.md §3.6 B.4）。

**系统日志网关契约（v1.1，进程内适配层 adapter/journalx，非 SQL；接口定义在消费方 service/servicemgmt，main 装配注入）**：

```
JournalGateway {
  Read(ctx, unit string, afterCursor string, limit int) (entries []JournalEntry, err error)
    // afterCursor 为空 → journalctl --no-pager -o json -u {unit} -n {limit}（尾部读取）
    // afterCursor 非空 → journalctl --no-pager -o json -u {unit} --after-cursor={cursor}（游标续读，limit 不进命令：
    //   实测 --after-cursor 组合 -n 取「游标后最前 N 条」、--reverse 完全忽略游标，字面命令无法满足
    //   D-11「只返回最新 lines 行 + truncated」；续读取全量新增窗口〔时间升序〕，由 LogReader 截尾取最新 limit 条）
    // 命令为字面量参数数组（R-08），ctx 超时终止子进程；unit/cursor 由调用方（LogReader）校验后传入
    // MESSAGE 为数字数组（非 UTF-8）时按字节还原、无效序列替换 U+FFFD，不丢行（4.1.4 实现约定 ②）
}
JournalEntry { TS time.Time; Message string; Cursor string }
哨兵错误（调用方映射 SVC_009，data.reason 细分）：ErrBinNotFound（工具缺失）/ ErrDenied（无读取权限）/
  ErrCursorInvalid（游标失效）/ ErrTimeout（超时）/ 其他非 0 退出（子进程异常，携带 stderr 首行摘要）
约束：二进制路径取配置键 cron.journalctl_bin（装配期注入）；适配层不缓存、不解析正文、无写路径（I-08）
```

关联域调用（出站）：`AuditService.Record`（account-auth OHS，操作审计 R-03；D-06 降级语义）；无其他出站；被调用契约（v1.3）：对 server-security 提供 `SysdGateway`（含新增 `ReloadUnit`）与 `JournalGateway.Read` 复用（B.4，server-security-api.md §3.6）；无其他业务模块调用。

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /services/unit/list | 前端服务管理页（唯一消费方） | 全量投影 + 服务端过滤/搜索（D-02/D-03） |
| GET /services/unit/detail | 前端服务管理页 | 单 unit 属性快照（含 description/loadState） |
| GET /services/unit/logs | 前端服务管理页（两角色；readonly 不含 `dougong-app-*` 单元） | 服务日志尾部读取 / 游标续读（v1.1，D-10/D-11）；单元级可见守卫 AUTH_008（v1.2，D-12，先于存在性校验）；实时跟随=前端约 2s 轮询续读（每请求独立鉴权）；SVC_003/009 |
| POST /services/unit/start / stop / restart | 前端服务管理页（admin） | 同步等待终态 ≤90s（D-01）；响应含操作后快照 |
| POST /services/unit/enable / disable | 前端服务管理页（admin） | 轻量同步；两态主轴边界（SVC_005，⚠️A14） |
| 中间件 AuthRequired / CsrfGuard / RoleRequired | （复用） | account-auth 提供，顺序见 3.1 |
| AuditService.Record | （出站调用） | 操作审计写入（R-03，D-06） |

本模块无对外 OHS 服务契约——服务消费终模块（1.5：无其他业务模块依赖）。

### 5.2 SQL 清单

**无**——本模块零持久化（D-07）：systemd_service 为 dbus 实时投影，无任何 SQLite 表读写（domain-model.md 存储映射说明「service-mgmt→无表」）；操作审计落库由 account-auth 的 AuditRepository 承载（非本模块 SQL）。

### 5.3 DDL

**无**——零持久化（同 5.2；本模块不新增任何表，面板库 schema 无变更）。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|------|---------|---------|
| v1.3 | 2026-12-26 | rule_added（共享适配层扩展 + 提供方登记） | server-security 跨模块契约登记（B.4，Gate 1 WARN 自动修复轮，server-security-api.md v1.0 §3.6 B.4）：SysdGateway 新增 `ReloadUnit(ctx, name) (JobResult, error)`（graceful reload，单元不支持时返回明确错误供调用方回退 `RestartUnit`）；JournalGateway.Read 新增 server-security 为 fail2ban 日志回退消费方（unit=`fail2ban.service`）；既有方法集与 HTTP 接口 / DDL / 错误码 / 枚举零变更；详见增量 v1.3 | 4.1.5 / 5.1 / 6.1 |
| v1.2 | 2026-11-30 | rule_changed + field_added×2 | 用户裁决 1（服务日志对只读角色的可见范围；关闭 prd-service-mgmt.md 待对齐-5）：①rule_changed：D-12 由「可见范围待裁决登记」改为已裁决规则——GET /services/unit/logs 角色组不变（admin+readonly），新增服务层单元级守卫 LogReadGuard：readonly 请求名称以 `dougong-app-` 开头的单元 → AUTH_008（message「权限不足」，data.reason=app_log_admin_only；复用 account-auth 角色边界码，不新增错误码），判定先于存在性校验（校验顺序 名称形态 → 单元级守卫 → 存在性 → lines/afterCursor → 读取）；新增不变量 I-09 应用日志不绕行；D-11 补「跟随同样受限」（轮询逐请求鉴权、游标非授权凭证、无常驻跟随流）；3.3 数据权限规则补单元级例外；3.4 AUTH_008 说明扩充；②field_added：list items[] 与 detail 响应 +canViewLogs（服务端按会话角色计算，前端据此渲染「日志」页签），additive；③新增业务常量 APP_UNIT_PREFIX=`dougong-app-`（与 app-mgmt 同值，跨包测试锁定；生产代码不 import app-mgmt）；1.5 +app-mgmt 约定同步行；接口数不变 8、无新错误码、无新枚举、零 DDL、零迁移；跨模块口径同步：api-app-mgmt.md D-11 / prd-app-mgmt.md 跨模块登记（均 v1.5）；**2026-11-30 一致性订正**：文档头「接口规约」原写「无激活技术栈（ACTIVE_STACKS 为空）」，改为 go-vue3 现状口径（沿 api-terminal / api-docker-mgmt 已订正写法）；**Gate 1 订正（不升版本）**：①文档头「输入」指针 api-app-mgmt.md v1.5 → v1.6；②3.1 路径格式「2 查询 + 5 动作」改为 3 查询、HTTP 方法「读=GET（list/detail）」改为 list / detail / logs（v1.1 加 logs 后未回写）；③3.1 +「访问频次」行——日志跟随 2 秒轮询（单页签约 30 次 / 分），请求计入全局访问频次（api-panel-core.md D-P24，默认 600 次 / 分）；④3.4 AUTH_008 补两条路径的包络差异（全局中间件路径不带 data；data.reason 仅出现在服务层守卫路径，前端不消费）；⑤4.1.4 服务日志接口 +「实现约定」五条（SVC_009 data.reason 五类固定文案、journalctl -o json 非 UTF-8 消息降级为 U+FFFD 不丢行、nextCursor 为 null 时续取省略 afterCursor、1000 行档位单次响应上限约 4 MiB、日志行渲染 key 用 cursor），SVC_009 行与 D-11 游标说明同步引用；**代码对齐订正（不升版本，2026-12-01）**：D-10 与 4.1.5 JournalGateway 的游标续读命令字面改为 `--after-cursor={cursor}`（不带 `-n`）——实测 journalctl 对 `--after-cursor` 组合 `-n` 取「游标后最前 N 条」（加 `--reverse` 则完全忽略游标），照字面实现无法满足 D-11「只返回最新 lines 行 + truncated」（首次超窗后续读会以 nextCursor 跳过被丢弃的旧条目，造成永久漏行）；实现为续读全量新增窗口（时间升序）、由 LogReader 截尾取最新 lines 行并置 truncated，窗口体量受约 2s 轮询节奏与 LOG_QUERY_TIMEOUT 封顶（backend/tasks.md R6 报告 A-SV01）；请求/响应形状、校验链与接口契约零变化；错误码表 SVC_002/005/006/007/008/009 等行说明列文案逐字对齐 errcode 现行消息（c9312a3 口径） | 1.1、1.2、1.3（D-11/D-12）、1.5、3.1、3.2、3.3、3.4（AUTH_008/APP_UNIT_PREFIX）、4.1.1（canViewLogs/I-09/LogReadGuard）、4.1.4、4.1.5（JournalGateway 命令注释，订正）、5.1、文档头 |
| v1.2（Gate 1 订正注记，不升版本；B3 W-05 消费方注记） | 2026-12-21 | rule_added（消费方注记） | Gate 1 订正落实（05-reports/gate1-v081-B3-2026-12-20.md，用户裁定 2026-12-21）：**W-05**——4.1.5 SysdGateway 契约块后补消费方注记：site-mgmt 的 Apache/Caddy 适配器配置校验通过后沿用既有 `RestartUnit` 重启 apache2 / httpd / caddy 服务（连接短暂中断；graceful reload 列二期——SysdGateway 无 ReloadUnit）；方法集不变、无新增方法；接口 / 错误码 / 枚举零变更 | 4.1.5 |
| v1.1 | 2026-11-30 | interface_added + rule_added×3 | v0.7 迭代增量（d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C3 服务日志；prd-service-mgmt.md v1.1 FR-10）：①interface_added：GET /services/unit/logs（admin+readonly；query {name, lines?, afterCursor?}；尾部读取 + 游标续读；响应 {name, lines, entries[{ts,message,cursor}], nextCursor, truncated, generatedAt}）——接口数 7→8（GET 2→3），additive；②新增错误码 SVC_009 LOG_UNAVAILABLE（data.reason）；参数校验复用 AUTH_012 字段级错误；③rule_added：D-10 服务日志读取口径（journalctl -o json 参数数组、单列 adapter/journalx、单行字节上限、超时、复用配置键 cron.journalctl_bin）、D-11 尾部读取 + 游标续读与轮询跟随（不建 WS/长连接）、D-12 可见范围待裁决登记（与 app-mgmt ⚠️A8 的绕行差异）；④新增系统日志网关契约 JournalGateway（Read + JournalEntry + 哨兵错误）与领域服务 LogReader；不变量 I-08 日志只读；业务常量 +4（LOG_TAIL_OPTIONS / LOG_QUERY_TIMEOUT / LOG_LINE_MAX_BYTES / LOG_CURSOR_PATTERN）；关闭 prd-service-mgmt.md 待对齐-6（续读间隔 2s〔前端〕/单行上限 4096/游标校验规则/日志工具配置来源）；待对齐-5 保持待裁决；枚举零新增、零 DDL、零迁移 | 1.2、1.3（D-10~D-12）、1.4、1.5、3.2、3.3、3.4（SVC_009/AUTH_012/常量/配置）、4.1.1（I-08/LogReader）、4.1.4、4.1.5、5.1 |
| v1.0 | 2026-11-12 | initial | 首次生成：7 个 HTTP 接口（GET /services/unit/{list,detail} + POST /services/unit/{start,stop,restart,enable,disable}，读=admin+readonly / 写=admin+CSRF）+ 1 个 dbus 网关契约 SysdGateway（零持久化：无表/无 DDL/无 SQL）+ 8 错误码（SVC_001~008）+ 复用 account-auth 码族（AUTH_001/002/003/008）+ 6 枚举引用（三个服务枚举 D2 已定稿，无新增）+ 5 个审计动作常量 + 9 项设计决策（D-01 同步等待终态 90s、D-02 全量不分页、D-03 按需拉取、D-04 subState 透传、D-05 自启透真+权威可切换判定、D-06 操作与审计非同事务降级）；关闭 prd-service-mgmt.md 待对齐-1/-2/-3/-4；无旧版对比 | — |

### 6.2 变更类型词汇表

| 变更类型 | 含义 | 需要目标节号 |
|---------|------|------------|
| `initial` | 首次生成 | 否 |
| `structural` | 章节增删/重组 | 否 |
| `table_added` / `table_changed` | 新增/变更数据表 | 是 |
| `field_added` / `field_changed` / `field_removed` | 字段增删改 | 是 |
| `enum_added` / `enum_value_added` / `enum_value_changed` | 枚举增删改 | 是 |
| `interface_added` / `interface_changed` / `interface_removed` | 接口增删改 | 是 |
| `state_added` / `state_changed` / `flow_added` / `flow_changed` | 状态/流转增删改 | 是 |
| `rule_added` / `rule_changed` | 规则增删改 | 是 |
| `event_added` / `event_changed` | 领域事件增删改 | 是 |

### 6.3 版本号规则

语义化版本：vMAJOR.MINOR——结构/接口增删改升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。

## 增量 v1.3（2026-12-26）：server-security 跨模块契约登记（B.4：SysdGateway + `ReloadUnit`、JournalGateway 复用）

> 依据 server-security-api.md v1.0（§3.6 B.4）与 D1 AA 附录B.2；2026-12-26 Gate 1 WARN 自动修复轮同步登记。本节为权威增量；**零 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举**。

### A. SysdGateway 扩展（4.1.5）

- 新增方法 `ReloadUnit(ctx, name) (JobResult, error)`：尝试 graceful reload（systemd Manager.ReloadUnit / TryRestartUnit 语义）；等待 Job 终态（≤90s，沿既有等待包装）；单元不支持 reload 或 dbus 返回不支持时返回明确错误，调用方回退 `RestartUnit`；成功/失败语义与既有 Start/Stop/Restart 一致（JobResult）；其他模块 graceful reload 可复用。
- 既有方法复用不变：`GetUnit` / `StartUnit` / `StopUnit` / `RestartUnit` / `EnableUnit` / `DisableUnit`；`JobResult { Succeeded bool; Reason string; ActiveState string; SubState string }` 不变。

### B. JournalGateway 复用

- `JournalGateway.Read(ctx, unit, afterCursor, limit)` 既有契约不变，新增 server-security 为消费方：fail2ban 日志优先读 `/var/log/fail2ban.log`，不可读时以 unit=`fail2ban.service` 回退调用。

### C. 调用点与说明

- server-security：`GET /security/ssh/status`（GetUnit `sshd.service`/`ssh.service`）；`POST /security/ssh/update`（`ReloadUnit` 优先 → 不支持/失败回退 `RestartUnit` → `GetUnit` 状态确认）；`GET /security/fail2ban/status`（GetUnit `fail2ban.service`）；`POST /security/fail2ban/{start|stop|restart|enable|disable}`（SysdGateway）；`POST /security/jail/update`（RestartUnit）；`GET /security/fail2ban/logs`（JournalGateway 回退，unit=`fail2ban.service`）。
- 失败语义：`ReloadUnit` 不支持 → 自动回退 `RestartUnit`；服务操作失败如实映射（server-security `SEC_008` / `SEC_022` / 状态 null）；系统服务清单治理仍归 service-mgmt；`internal/adapter/sysd` 实现 `ReloadUnit(ctx context.Context, name string) (JobResult, error)`（ctx 为第一参数）。
- 跨模块登记同步：api-account-auth.md v2.14（B.1）、api-panel-core.md v3.10（B.2）、api-firewall.md v1.4（B.3）、api-service-mgmt.md v1.3（本节）、api-env-mgmt.md v1.15（B.5）。
