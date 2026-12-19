# 斗拱面板 账户与安全基座（account-auth）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v2.8 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-19（v2.8 rule_added：3.4 审计动作码中文释义字典 177→180——app-mgmt 一键部署应用目录三码 quick_deploy_app_created=部署应用 / quick_deploy_app_operated=操作已部署应用 / quick_deploy_app_removed=移除已部署应用；零接口/DDL/错误码/枚举变更；详见增量 v2.8）；2026-12-19（v2.7 rule_added：3.4 新增「错误消息语言」——响应包络 message、fields[].message 与错误载荷中的用户说明字段按请求语言输出 zh-CN / en-US，错误码与结构不变；请求语言解析：已登录按当前账号偏好 user_pref panel.lang，未登录按面板全局 panel_config.lang，回落 zh-CN；不翻日志/审计 detail/外部命令原始输出）；2026-12-09（v2.6 环境包管理增量登记：3.4 审计动作码中文释义字典 173→**177**——env-mgmt 包与扩展管理四码（env_package_install_started=开始安装包 / env_package_upgrade_started=开始升级包 / env_package_uninstall_started=开始卸载包 / env_package_task_finished=结束包操作任务，动作码权威声明见 api-env-mgmt.md v1.9 3.4）；零接口/零 DDL/零错误码/零枚举变更；v2.5 面板证书生命周期三码 170→173、v2.4 见更新记录） |
| 输入 | prd-account-auth.md v1.3（完备性检查通过：G 5/5、T 适用 5/5、N 4/4；FR-01~26，v1.3 +B5 三项小修 +FR-26 访问频次认证侧）、domain-model.md v1.0、d0-clarification-account-auth.md、d0-clarification-v0.7-iteration-2026-11-30.md（B5/E1）、api-panel-core.md v3.0/v3.2（D-P24/D-P25 限流与来源地址解析〔v3.2：可信代理键名与默认值〕；D-P23 会话时长设置） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话 + CSRF token（R-02/ADR-019）；鉴权=RBAC 两角色边界矩阵（ADR-018） |

## 1. 模块设计概述

### 1.1 业务背景及目标

账户与安全基座是斗拱面板 M1 里程碑的横切安全底座：解决「自托管运维者如何安全取得并持续管控面板访问权」的问题——初始化双入口取得控制权（ADR-017）、密码+TOTP 登录（R-01 锁定防暴力破解）、HttpOnly Cookie 会话 + CSRF 防劫持（R-02）、admin/readonly 两角色差异化授权（ADR-018）、全变更审计与 90 天保留治理（R-03/ADR-020）。**v2.0（v0.7 迭代 B5/E1 认证侧）**：账户页三项小修——新增用户时用户名即时查重（只读查询接口）、在线会话清单下发浏览器标识供悬浮查看、用户清单下发动态码绑定时间供个人安全设置页展示；认证入口纳入面板访问频次管控的更严阈值作用面（超限在登录业务之前被拒，页面呈现等待时间，不计入账户锁定）；会话来源地址与登录审计的来源地址同采 panel-core 来源地址解析口径（可信代理方可信转发头）。服务对象：面板管理员（admin）、只读观察者（readonly）、未认证访客。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 初始化引导（Web 向导 + CLI）、登录（密码+TOTP）、登录锁定、会话签发/续期/吊销/CSRF、RBAC 边界、审计记录/查询/导出/90 天清理；**v2.0：用户名可用性查询（只读，admin 专属）、会话清单/用户清单的展示字段补全（userAgent / totpConfirmedAt）** |
| 本模块不做（接口边界） | ① 各业务模块审计埋点实现——只暴露进程内 `AuditService.Record` 服务契约；② 面板 HTTPS/监听/安全入口——归 panel-core；③ Web 终端 WS 端点与连接限流——归 terminal（本模块仅提供 `SessionAuthService` 供其握手调用）；④ 角色 CRUD——role 固定枚举；**⑤ API 访问频次管控中间件与来源地址解析——归 panel-core（v2.0，api-panel-core.md v3.2 D-P24/D-P25；本模块认证接口为其更严阈值的作用面，超限响应 RATE_LIMITED 由其统一输出，本模块不定义限流码）；⑥ 会话时长的设置页写入口——归 panel-core（POST /panel/config/update-session 写配置文件，重启生效，D-P23；策略载体与业务规则仍归本域 D-10）** |
| 与存储的关系 | SQLite 单文件（ADR-011，modernc.org/sqlite 纯 Go），表 DDL 见 5.3 |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | 认证令牌：Cookie 存 256-bit 随机 token，库中仅存其 SHA-256 哈希 | 库文件泄露不等于会话劫持；HttpOnly + SameSite=Strict + Secure(HTTPS 时) |
| D-02 | TOTP 登录采用两步式：密码通过且启用 TOTP → 返回一次性 `login_ticket`（内存态，5 分钟有效）→ `/auth/session/totp-verify` 换会话 | 动态码阶段与密码阶段失败计数解耦，避免密码正确前的暴力猜码；单实例内存 map 足够（无集群） |
| D-03 | session 过期为**计算态**：不落 status 列，`active = revoked_at IS NULL AND now < expires_at AND now < idle_expires_at` | 惰性判定免后台扫描；滑动续期只更新 `last_active_at`/`idle_expires_at` |
| D-04 | 登录锁定状态内嵌 panel_user 表（fail_count/locked_until 两列），不建独立表 | 1:1 生命周期完全随用户；D2 存储映射已声明 |
| D-05 | 审计写入为进程内服务调用（单体单进程），不引入 MQ/事件总线 | R-09 零外呼 + 单机部署；审计与业务操作同事务语义（PRD N2：不允许"改了但没记录"） |
| D-06 | actor_name 冗余存审计表 | 用户删除后审计仍可读（数据溯源冗余策略） |
| D-07 | HTTP 层统一 200 + 业务 code；文件导出为 200 + CSV 流（Content-Disposition: attachment） | 面板内部契约，前端统一拦截器按 code 分流；栈 profile 为 go-vue3（2026-11-30 订正：原写「无激活栈 profile」），项目级契约为统一 200 + 业务 code |
| D-08 | 混合模式（MIXED）声明：全部对象实际为自管（无外部数据源，R-09），不设 manage_mode 字段，权限管控按角色区分 | 分册 Step 2 默认混合模式；本模块无托管侧 |
| D-09 | 禁止删除当前登录账户自身 | 防误操作自锁；唯一管理员保护另由不变量 I-03 保证 |
| D-10 | 会话有效期配置由本域自持，**载体=面板配置文件**（internal/config：session.absolute_timeout/idle_timeout 两键，重启生效 MVP），非表载体、不依赖 panel_config 管理页 | D2 边界决策；Gate 1 W2 修正（2026-11-12 用户拍板）：为两个可配值建表不合 ADR-009 单二进制轻量哲学；与 panel-core 对齐后可迁移统一配置管理；**v2.0 修订**：设置页写入口落在 panel-core（POST /panel/config/update-session 写配置文件 session.* 两键，重启生效，运行值与待生效值并呈——api-panel-core.md v3.2 D-P23）；策略载体与业务规则（过期判定、滑动续期）仍归本域（会话服务启动时读取），「与 panel-core 对齐后可迁移」以「入口迁移、载体不变」闭环 |
| D-11 | **用户名可用性查询（v2.0，B5①）**：新接口 `GET /auth/user/check?username=`——admin 专属（RoleRequired admin）、GET 无 CSRF、**不落审计**（输入框失焦触发的只读探测，防写放大）：格式不合法 → AUTH_012 fields.username（R-14，与 create 同一校验函数）；格式合法 → data=`{available:boolean}`（I-06 同口径：大小写不敏感查重，复用 GetByUsername 通道——与 create 的唯一性判定同一数据源；已占用 → false）。**不向 readonly / 未认证开放**（新增用户为管理员专属操作，只读角色无界面入口；只读角色本可经 user/list 看到全部用户名，「用户名枚举探测面」的理由对其不成立——2026-12-01 Gate 1 订正 I-08，结论不变）。本接口仅为交互提示，**提交时服务端唯一性校验仍为权威**（AUTH_011 不变）——探测与提交之间存在竞态窗口，create 侧校验不移除 | v0.7 D0 B5①：PageSpec account-auth 4.1 早已写「失焦查重提示 AUTH_011」但无对应只读接口（此前只能提交后才知占用）；零 DDL 零迁移 |
| D-12 | **会话清单与用户清单展示字段补全（v2.0，B5②③）**：session/list 条目 +`userAgent: string\|null`（panel_session.user_agent 既有列——登录签发时记录的请求头原值；旧会话无值为 null）；user/list 条目 +`totpConfirmedAt: string\|null`（RFC3339；panel_user_totp.confirmed_at 既有列——首次动态码验证通过时间；未启用或无行为 null）。两字段均 additive，**零 DDL 零迁移**；user_agent 原值下发（浏览器/操作系统/设备标识），token 哈希与 csrf_token 仍不下发（脱敏规则不变） | v0.7 D0 B5②③：列早已存在仅接口未下发（PageSpec 4.2「UA 悬浮」/5.3「绑定时间」此前无数据源）；个人安全设置页的自身 TOTP 状态沿既有口径经 user/list 匹配自身 id（tasks.md 偏差 3），绑定时间同路取得 |
| D-13 | **认证入口访问频次——认证侧契约（v2.0，E1）**：限流中间件归 panel-core（api-panel-core.md v3.2 D-P24），本模块不实现、不定义限流码。认证侧：①**作用面**——`AUTH_RATE_LIMIT_PATHS` 六接口（POST session/login、session/totp-verify、session/passkey-verify、webauthn/login-begin、webauthn/login-finish、session/recovery-login）受更严阈值（每来源地址每分钟 20 次，panel-core 配置文件项 ratelimit.auth_per_minute），且**同时消耗 global 与 auth 两个桶、任一耗尽即拒**（提供方 api-panel-core.md D-P24 同口径，v2.3 消费侧补记 I-12）；**本模块新增认证入口时须同步 panel-core 的 AUTH_RATE_LIMIT_PATHS 常量并在 5.1 登记（跨模块登记义务）**；②**拒绝位置**——全局中间件在 InitGuard 与全部 handler 之前输出 HTTP 429 + 包络 `RATE_LIMITED`（data.retryAfterSeconds、scope="auth"），**请求不到达登录业务**：不计 fail_count（R-01 锁定计数不受影响）、不写 login_failed 审计、不消耗恢复码、不签发/不消耗 login_ticket、不触发新设备识别——无任何副作用；③**与账户锁定的区别**——限流按来源地址、分钟级、自动恢复；锁定按账户、15 分钟；两者独立可叠加（被限流的来源换地址仍受锁定约束，被锁账户换地址仍受限流约束）；④登录相关但不在更严桶的接口（init/check、session/current、user/password-change、user/totp-disable 等会话后接口）仅受全部接口较宽阈值约束 | v0.7 D0 E1：登录、passkey、恢复码等认证接口设更严阈值；登录的慢哈希比对与 passkey 断言验证单次成本高，且口令/动态码/恢复码猜测不以「全部接口」频次为限；按来源地址计数与账户锁定形成「来源 + 账户」双维防暴破 |
| D-14 | **来源地址口径同采 panel-core（v2.0，E1）**：会话 source_ip、登录审计 detail.sourceIp 与新设备识别记录中的来源地址均取 gin `Context.ClientIP()`（既有取法不变，auth/handler.go:403），其可信代理由 panel-core 统一装配（配置文件顶层键 `trusted_proxies`——v2.2 随 api-panel-core.md v3.2 更新键名，默认 ["127.0.0.1", "::1"] 信任本机回环地址；`engine.SetTrustedProxies(列表)`，仅认 X-Forwarded-For、自右向左取首个非可信地址——api-panel-core.md D-P25）；本模块不自行解析转发头。效果：面板经反向代理/CDN 访问且已登记可信代理时，在线会话页「来源」显示真实来访地址；未登记时显示连接对端地址（此前引擎默认信任全部代理，来源地址可被来访方伪造——随 panel-core v3.0 一并收口） | v0.7 D0 E1：不能盲信可伪造的 X-Forwarded-For；来源地址用于会话异常识别（在线会话页）与登录审计，须与限流分桶同源（同一解析口径，避免「审计显示 A、限流按 B 计数」） |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| panel_user（主数据类） | TOTP 凭证（1:1 实体）、登录锁定状态（内嵌字段组） | — | 无（本域为被依赖方） |
| session（主数据类） | 会话有效期策略（域级配置） | — | 无 |
| audit_log（台账报表类） | 变更内容快照（值对象）、审计保留策略（值对象） | 审计过期清理任务（每日） | 无 |
| 初始化状态（单行资源） | — | — | 无 |

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| 全部业务域（site-mgmt/file-manager/…） | 被依赖 | OHS：`AuditService.Record`（审计四要素，R-03）；遵奉者：HTTP 域走 Cookie+CSRF 协议（R-02） |
| terminal（Web 终端） | 被依赖 | OHS：`SessionAuthService.VerifyWs`（R-18）；连接限流归 terminal |
| **db-tools（数据库工具集成，v1.2 登记）** | **被依赖** | **OHS：`SessionAuthService.VerifyWs`（gating 只读会话校验，同 I-11 判定只读不续期）——工具路径 auth_request 内部端点由 db-tools 自持（api-db-tools.md D-11 /dbtool/gate/verify），本模块不新增 HTTP 接口；readonly/无会话经 gating 拒绝（⚠️A10 工具访问 admin 专属）** |
| panel-core | 消费其 HTTP 骨架；**v2.0 被依赖** | 路由挂载/入口面归 panel-core（R-10）；会话有效期配置自持（D-10；v2.0：设置页写入口在 panel-core，载体不变）；**v2.0**：认证入口受其访问频次更严桶保护（D-13）；会话来源地址与登录审计 sourceIp 同采其来源地址解析口径（D-14） |

## 2. 跨聚合根设计

### 2.1 聚合根关系图

```
初始化状态 (init_state, 单行)
    │ 1:0..1 初始化创建
    ▼
panel_user 1 ──────── * session        （用户删除/重置 → 级联吊销会话）
    │ 1:1                    │ 1:0..*
    ├─ TOTP 凭证             └─ 产生 * audit_log（会话类安全事件）
    └─ 登录锁定状态（内嵌）
panel_user 1 ─── * audit_log（作为 actor）  （冗余 actor_name，D-06）
audit_log * ─── 引用任意业务对象（object_type/object_id 弱引用，不做 FK）
```

### 2.2 跨聚合根不变量

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 系统初始化前禁止一切业务接口与会话签发（ADR-017） | InitGuard 拦截，重定向/返回 AUTH_009 |
| I-02 | 初始化状态全局唯一且单向（单行 id=1，uninitialized→initialized 不可逆） | 双入口并发经单行 INSERT 仲裁，后到者 AUTH_009 |
| I-03 | 任意时刻至少存在 1 个 admin（删除用户前置校验） | AUTH_010 拒绝 |
| I-04 | session.user_id 必须指向存在且 status=active 的 panel_user；用户删除/锁定期间新登录被拒 | 删除时级联吊销全部会话；锁定时登录拒绝（AUTH_004） |
| I-05 | 每条审计记录必须原子落库于其描述的业务变更同一事务 | 变更失败整体回滚（D-05） |
| I-06 | 用户名全局唯一（大小写不敏感比较） | AUTH_011 拒绝 |

### 2.3 跨聚合根编排

| 编排 | 触发 | 步骤 |
|------|------|------|
| 登录编排 | `/auth/session/login` | 校验 init_state → 校验 panel_user（存在/active/未锁定）→ 校验密码 → [启用 TOTP: 签发 login_ticket] → 签发 session → 审计 |
| 级联吊销编排 | 用户删除/密码重置/自助改密 | 变更 panel_user → 按规则批量 revoke session（写 end_reason）→ 审计 |
| 初始化编排 | 向导/CLI | init_state 单行仲裁 → 创建首个 admin panel_user → 标记 initialized → 审计（同一事务） |
| 审计清理编排 | 每日调度 | 按保留策略删 audit_log 过期批 → 写清理审计（独立事务） |

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/auth/{resource}/{action}` 三段式；资源单数（user/session/audit-log/init） |
| HTTP 方法 | 读=GET，写=POST（面板内部契约，D-07） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4 错误码；分页 data=`{items, total}`（公共约定）；**v2.0 例外：访问频次超限为 HTTP 429 + 包络 `RATE_LIMITED` + `Retry-After` 头（panel-core 全局中间件输出，D-13；前端拦截器按包络 code 解析不受影响）** |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证 | HttpOnly Cookie `dg_session`（值=256-bit token；库存 SHA-256 哈希，D-01）；SameSite=Strict；Secure（HTTPS 时）；Max-Age=绝对过期配置 |
| CSRF | 变更类（POST）须带 `X-CSRF-Token` 头 = 会话绑定 csrf_token；服务端同做 Origin/Referer 同源校验（R-02）；GET 与无会话接口豁免 |
| 中间件链 | **全局前置（panel-core，api-panel-core.md v3.2 3.1）：EntryPathGuard → HostGuard → RateLimit（v2.0）→** InitGuard（I-01）→ AuthRequired → CsrfGuard（POST）→ RoleRequired（按接口） |
| 用户类型标注 | 每接口标注：公开 / admin / admin+readonly（全可看，ADR-018） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| panel-core HTTP 骨架/gin | 框架 | 路由组挂载 `/auth`；中间件注册顺序固定（3.1） |
| SQLite (modernc.org/sqlite) | 存储 | 单连接写串行；审计写入与业务变更同事务（I-05） |
| terminal / db-tools（gating，v1.2） | 下游消费方 | 仅经 `SessionAuthService.VerifyWs`，不得直查 session 表 |
| 密码哈希 | 算法 | 抗暴力慢哈希（bcrypt 类，cost ≥10）；常量时间比较 |
| TOTP | 算法 | RFC 6238，30 秒窗口 ±1，6 位数字码 |
| panel-core 访问频次管控与来源地址解析（v2.0） | 框架契约（被依赖） | 认证六接口在更严阈值桶（D-13）；超限在 InitGuard 之前被拒、不到达登录业务；来源地址经 `c.ClientIP()` 与限流分桶同源（D-14）；本模块新增认证入口时须同步 panel-core 常量 AUTH_RATE_LIMIT_PATHS |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；访客=未认证操作者。

**接口权限矩阵**：

| 接口 | 公开 | admin | readonly | CSRF |
|------|------|-------|----------|------|
| GET /auth/init/check | ✓（InitGuard 例外） | — | — | — |
| POST /auth/init/wizard | ✓（仅未初始化） | — | — | 豁免（无会话） |
| POST /auth/session/login | ✓（仅已初始化） | — | — | 豁免（无会话） |
| POST /auth/session/totp-verify | ✓（凭 login_ticket） | — | — | 豁免 |
| GET /auth/session/current | 会话 | ✓ | ✓ | — |
| POST /auth/session/logout | 会话 | ✓ | ✓ | ✓ |
| POST /auth/user/password-change | 会话 | ✓ | ✓ | ✓ |
| POST /auth/user/totp-setup / totp-enable / totp-disable | 会话 | ✓ | ✓ | ✓ |
| GET /auth/user/list | 会话 | ✓ | ✓（全可看，脱敏） | — |
| GET /auth/user/check | 会话 | ✓ | ✗（AUTH_008——新增用户为管理员专属、只读无界面入口，D-11） | —（v2.0 新增；只读探测不落审计） |
| POST /auth/user/create / delete / reset-password | 会话 | ✓ | ✗（AUTH_008） | ✓ |
| GET /auth/session/list | 会话 | ✓ | ✓（全可看） | — |
| POST /auth/session/revoke | 会话 | ✓ | ✗（AUTH_008） | ✓ |
| GET /auth/audit-log/list | 会话 | ✓ | ✓（ADR-018 含审计） | — |
| GET /auth/audit-log/export | 会话 | ✓ | ✗（AUTH_008，解释性决策） | —（GET 只读） |
| POST /auth/webauthn/register-begin / register-finish / delete | 会话 | ✓ | ✓ | ✓ |
| POST /auth/recovery-codes/generate | 会话 | ✓ | ✓ | ✓ |
| GET /auth/webauthn/list | 会话 | ✓ | ✓ | — |
| GET /auth/recovery-codes/count | 会话 | ✓ | ✓ | — |
| POST /auth/webauthn/login-begin / login-finish | ✓（仅已初始化） | — | — | 豁免（无会话） |
| POST /auth/session/passkey-verify | ✓（凭 login_ticket） | — | — | 豁免 |
| POST /auth/session/recovery-login | ✓（仅已初始化） | — | — | 豁免（无会话） |

数据权限规则：无行级隔离——readonly 的"全可看"含全部数据行；变更能力即角色边界本身（ADR-018）。敏感字段脱敏：用户列表不下发 password_hash / TOTP secret；会话清单不下发 token 哈希与 csrf_token。

> **v2.1 补列说明**：矩阵末 7 行为 §4.6 登录安全增量的 10 个接口（会话侧 6 个：两角色自助、仅作用于本人凭据；公开侧 4 个：登录入口，均位于认证入口访问频次更严桶 AUTH_RATE_LIMIT_PATHS）——此前矩阵漏列，权限与 §4.6 正文一致，无新接口。

### 3.4 公共规范

**错误码**：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| AUTH_001 | UNAUTHENTICATED | 未登录 | 未登录或会话无效 |
| AUTH_002 | SESSION_EXPIRED | 会话过期 | 会话已过期，请重新登录——绝对或空闲到期，前端转登录 |
| AUTH_003 | CSRF_FAILED | 请求被拒绝 | 请求被拒绝：CSRF 校验失败——token 缺失/不匹配或非同源 |
| AUTH_004 | ACCOUNT_LOCKED | 登录被拒 | 账户已锁定，请稍后重试——data.remainingSeconds |
| AUTH_005 | BAD_CREDENTIALS | 登录失败 | 用户名或密码错误（不区分提示，防枚举） |
| AUTH_006 | TOTP_INVALID | 二次验证失败 | 动态码错误，计一次失败 |
| AUTH_007 | TOTP_REQUIRED | 需要二次验证 | data.loginTicket（5 分钟一次性） |
| AUTH_008 | FORBIDDEN | 权限不足 | readonly 越界/非 admin，附边界原因（ADR-018） |
| AUTH_009 | ALREADY_INITIALIZED | 拒绝 | 初始化状态不允许该操作——重复初始化（I-02） |
| AUTH_010 | LAST_ADMIN | 拒绝 | 不能删除最后一个管理员——唯一管理员保护（I-03） |
| AUTH_011 | USERNAME_TAKEN | 参数冲突 | 用户名已存在（I-06） |
| AUTH_012 | VALIDATION_FAILED | 参数错误 | data.fields[] 逐字段错误（R-14） |
| AUTH_013 | TICKET_INVALID | 二次验证失败 | 二次验证凭证无效或已过期——ticket 无效/过期 |
| AUTH_014 | SELF_DELETE | 拒绝 | 不能删除当前登录账户（D-09） |
| AUTH_015 | WEBAUTHN_INVALID | 二次验证失败 | passkey 校验失败，请重试（注册/断言）——v1.3 新增（§4.6），v2.0 补入本表 |
| AUTH_016 | RECOVERY_INVALID | 登录失败 | 恢复码无效或已使用（计一次失败）——v1.3 新增，v2.0 补入本表 |
| AUTH_017 | CREDENTIAL_NOT_FOUND | 登录失败 | passkey 不存在——v1.3 新增，v2.0 补入本表 |
| AUTH_018 | WEBAUTHN_UNAVAILABLE | 登录被拒 | 当前访问地址不支持 passkey，请改用 HTTPS 域名访问——v1.3 新增，v2.0 补入本表 |
| RATE_LIMITED | （跨模块公共码，引用 panel-core） | **HTTP 429** + `Retry-After` | 访问频次超限——panel-core 全局中间件统一输出（api-panel-core.md v3.2 3.4），本模块不定义限流码；认证六接口在更严桶（data.scope="auth"），其余接口在较宽桶（scope="global"）；**不计入 R-01 锁定、不写 login_failed 审计**（请求不到达登录业务，D-13）；前端：scope=auth 由登录页页面级倒计时处理，scope=global 由拦截器全局提示（v2.0） |

**错误消息语言（v2.7，输入 d0-clarification-v080-r2-2026-12-19.md §1）**：响应包络的 `message`、校验失败载荷的 `data.fields[].message`，以及错误载荷里面向用户的说明字段（如 `data.reason`、`data.hint`），按请求语言输出简体中文（zh-CN）或英文（en-US）；`code`（符号串）、`data` 的机器字段与成功响应保持不变。**请求语言解析**（全模块共用，服务端网关处一次判定并挂在请求上下文）：已登录请求 → 当前账号的界面语言偏好（user_pref 键 `panel.lang`，合法取值 zh-CN / en-US；见 api-panel-core.md v3.7 D-P27）→ 无偏好或取值非法时取面板全局 `panel_config.lang` → 仍非法时 zh-CN；未登录请求（登录、初始化向导、公开认证接口）→ 面板全局 `panel_config.lang` → zh-CN。**不翻译**：服务端日志、审计 detail 与动作码释义（字典仍为中文）、外部命令原始输出（`nginx -t`、`mysqldump`、`pg_dump` 等的 stdout/stderr 原样透传）。**实现口径（供后端实现，非契约）**：errcode 的固定 message 按错误码持中英两份（或等价的消息表），字段校验/服务层原因句经双语消息构造，响应封装层按请求语言选字；新增或修改用户可见错误文案时必须同时提供中英两份。

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义，本次定稿）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| panel_role | admin \| readonly | 用户角色 |
| panel_user_status | active \| locked | 用户状态（R-01） |
| session_status | active \| expired \| revoked | 会话展示态（派生，D-03） |
| session_end_reason | self_logout \| forced_logout \| cascade | 吊销原因（revoked_at 非空时必填） |
| audit_action | change \| security | 审计类别 |
| audit_result | success \| failure | 审计结果 |
| audit_source | web \| cli \| system | 审计来源 |
| init_status | uninitialized \| initialized | 初始化状态 |

**业务常量**（审计细粒度动作码，非枚举池条目）：`login_success / login_failed / account_locked / account_unlocked / logout / force_logout / user_created / user_deleted / password_reset / password_changed / totp_enabled / totp_disabled / init_completed / audit_exported / audit_purged / webauthn_registered / webauthn_deleted / username_changed（panel-core CLI 救援，source=cli） / second_factor_disabled（panel-core CLI disable-2fa 紧急关闭两步验证：清除动态码/passkey/恢复码，security，source=cli，v2.5 增量） / recovery_codes_generated（生成恢复码，security；v2.1 补记——service/auth/recovery.go 落码已有、此前文档漏列）`（action 列存此码，category 存 audit_action 枚举）。

**审计动作码中文释义（跨模块汇总字典，v2.1 新增、v2.4 收齐全量、v2.5 随 panel-core 面板证书生命周期增量续登三码、v2.6 随 env-mgmt 环境包管理增量续登四码、v2.8 随 app-mgmt 一键部署应用目录增量续登三码；审计日志页「动作」列 tooltip 与筛选项标签的唯一数据源）**：action 列下发各模块动作码原值，前端按本表映射为自然语言释义；**表外码原样显示动作码、不虚构释义**（已收齐——180 码：14 份 API 文档声明的全部动作码 + 1 个仅代码声明码〔backup_run_interrupted，归 cron-backup，其 API 侧声明由批4 补登〕+ v2.5 panel-core 面板证书生命周期三码 + v2.6 env-mgmt 包与扩展管理四码；后续新增动作码时同步本表；登记口径=码、释义、所属模块三列，所属模块为纯模块名）。

| 所属模块 | 动作码 | 中文释义 |
|---------|--------|---------|
| account-auth | account_locked | 锁定账户 |
| account-auth | account_unlocked | 解除账户锁定 |
| account-auth | audit_exported | 导出审计日志 |
| account-auth | audit_purged | 清理审计日志 |
| account-auth | force_logout | 强制下线 |
| account-auth | init_completed | 完成初始化 |
| account-auth | login_failed | 登录失败 |
| account-auth | login_success | 登录成功 |
| account-auth | logout | 退出登录 |
| account-auth | password_changed | 修改密码 |
| account-auth | password_reset | 重置密码 |
| account-auth | recovery_codes_generated | 生成恢复码 |
| account-auth | second_factor_disabled | 关闭两步验证 |
| account-auth | totp_disabled | 关闭动态码验证 |
| account-auth | totp_enabled | 开启动态码验证 |
| account-auth | user_created | 创建用户 |
| account-auth | user_deleted | 删除用户 |
| account-auth | username_changed | 修改用户名 |
| account-auth | webauthn_deleted | 删除 passkey |
| account-auth | webauthn_registered | 注册 passkey |
| panel-core | panel_cert_deployed | 安装证书到面板 |
| panel-core | panel_cert_detached | 解除面板证书 |
| panel-core | panel_cert_renewal_retried | 重试证书续期 |
| panel-core | panel_cert_renewed | 续期面板证书 |
| panel-core | panel_cert_requested | 申请面板证书 |
| panel-core | panel_cert_updated | 更新面板证书 |
| panel-core | panel_config_changed | 修改面板配置 |
| panel-core | panel_entry_path_regenerated | 重新生成安全入口路径 |
| panel-core | panel_https_forced_off | 强制关闭面板 HTTPS |
| panel-core | panel_session_timeout_changed | 修改会话时长 |
| db-tools | dbt_credential_refreshed | 同步数据库连接信息 |
| db-tools | dbt_credential_rotated | 更换工具访问密码 |
| db-tools | dbt_install_started | 开始安装数据库工具 |
| db-tools | dbt_task_finished | 结束数据库工具任务 |
| db-tools | dbt_tool_accessed | 打开数据库工具 |
| db-tools | dbt_uninstall_started | 开始卸载数据库工具 |
| db-tools | dbt_upgrade_started | 开始升级数据库工具 |
| site-mgmt | cert_deleted | 删除站点证书 |
| site-mgmt | cert_deployed | 部署证书到站点 |
| site-mgmt | cert_manual_renewed | 手动续期站点证书 |
| site-mgmt | cert_renewal_retried | 重试续期站点证书 |
| site-mgmt | cert_renewed | 自动续期站点证书 |
| site-mgmt | cert_replaced | 替换导入的证书 |
| site-mgmt | cert_requested | 申请站点证书 |
| site-mgmt | cert_undeployed | 撤销站点证书部署 |
| site-mgmt | dns_credential_created | 新增 DNS 凭证 |
| site-mgmt | dns_credential_deleted | 删除 DNS 凭证 |
| site-mgmt | nginx_reloaded | 重载 nginx 配置 |
| site-mgmt | proxy_updated | 修改反向代理设置 |
| site-mgmt | site_created | 新建站点 |
| site-mgmt | site_deleted | 删除站点 |
| site-mgmt | site_disabled | 停用站点 |
| site-mgmt | site_enabled | 启用站点 |
| site-mgmt | site_managed | 重新管理站点 |
| site-mgmt | site_security_headers_updated | 修改安全响应头 |
| site-mgmt | site_source_saved | 保存站点配置文件 |
| site-mgmt | site_unmanaged | 移出站点管理 |
| site-mgmt | site_updated | 修改站点 |
| cron-backup | backup_artifact_downloaded | 下载备份文件 |
| cron-backup | backup_job_created | 新建备份任务 |
| cron-backup | backup_job_deleted | 删除备份任务 |
| cron-backup | backup_job_disabled | 停用备份任务 |
| cron-backup | backup_job_enabled | 启用备份任务 |
| cron-backup | backup_job_updated | 修改备份任务 |
| cron-backup | backup_rotated | 清理过期备份 |
| cron-backup | backup_run_interrupted | 标记备份任务中断 |
| cron-backup | backup_run_triggered | 手动执行备份 |
| cron-backup | cron_job_created | 新建计划任务 |
| cron-backup | cron_job_deleted | 删除计划任务 |
| cron-backup | cron_job_triggered | 立即执行计划任务 |
| cron-backup | cron_job_updated | 修改计划任务 |
| database-mgmt | database_created | 新建数据库 |
| database-mgmt | database_dropped | 删除数据库 |
| database-mgmt | database_exported | 导出数据库 |
| database-mgmt | database_imported | 导入数据库 |
| database-mgmt | dbuser_created | 新建数据库用户 |
| database-mgmt | dbuser_deleted | 删除数据库用户 |
| database-mgmt | dbuser_granted | 授予用户权限 |
| database-mgmt | dbuser_revoked | 收回用户权限 |
| database-mgmt | instance_bootstrapped | 创建数据库管理账号 |
| database-mgmt | instance_credentials_set | 设置数据库账号密码 |
| database-mgmt | instance_merged | 合并重复的实例记录 |
| database-mgmt | instance_removed | 解除数据库实例管理 |
| database-mgmt | instance_rescanned | 重新扫描数据库实例 |
| database-mgmt | instance_root_password_changed | 修改 root 密码 |
| database-mgmt | mongo_collection_created | 新建 Mongo 集合 |
| database-mgmt | mongo_collection_dropped | 删除 Mongo 集合 |
| database-mgmt | mongo_database_dropped | 删除 Mongo 数据库 |
| database-mgmt | mongo_document_deleted | 删除 Mongo 文档 |
| database-mgmt | mongo_document_inserted | 新增 Mongo 文档 |
| database-mgmt | mongo_document_updated | 修改 Mongo 文档 |
| database-mgmt | mongo_user_created | 新建 Mongo 用户 |
| database-mgmt | mongo_user_deleted | 删除 Mongo 用户 |
| database-mgmt | mongo_user_granted | 授予 Mongo 用户权限 |
| database-mgmt | mongo_user_revoked | 收回 Mongo 用户权限 |
| database-mgmt | redis_password_set | 设置 Redis 密码 |
| database-mgmt | row_deleted | 删除数据行 |
| database-mgmt | row_updated | 修改数据行 |
| database-mgmt | table_dropped | 删除数据表 |
| file-manager | file_archived | 压缩打包文件 |
| file-manager | file_chmod | 修改文件权限 |
| file-manager | file_chown | 修改文件所有者 |
| file-manager | file_content_saved | 保存文件内容 |
| file-manager | file_created | 新建文件 |
| file-manager | file_deleted | 删除文件 |
| file-manager | file_downloaded | 下载文件 |
| file-manager | file_moved | 移动文件 |
| file-manager | file_renamed | 重命名文件 |
| file-manager | file_unarchived | 解压文件 |
| file-manager | file_uploaded | 上传文件 |
| file-manager | path_scope_updated | 修改路径边界设置 |
| file-manager | trash_purged | 清空回收站 |
| file-manager | trash_restored | 还原回收站文件 |
| terminal | terminal_session_closed | 关闭终端会话 |
| terminal | terminal_session_opened | 打开终端会话 |
| service-mgmt | service_disabled | 关闭服务自启 |
| service-mgmt | service_enabled | 开启服务自启 |
| service-mgmt | service_restarted | 重启服务 |
| service-mgmt | service_started | 启动服务 |
| service-mgmt | service_stopped | 停止服务 |
| env-mgmt | env_bootstrap | 完成环境安装后配置 |
| env-mgmt | env_config_updated | 保存环境配置 |
| env-mgmt | env_install_started | 开始安装环境 |
| env-mgmt | env_package_install_started | 开始安装包 |
| env-mgmt | env_package_task_finished | 结束包操作任务 |
| env-mgmt | env_package_uninstall_started | 开始卸载包 |
| env-mgmt | env_package_upgrade_started | 开始升级包 |
| env-mgmt | env_repo_configured | 配置软件仓库 |
| env-mgmt | env_service_disabled | 关闭环境服务自启 |
| env-mgmt | env_service_enabled | 开启环境服务自启 |
| env-mgmt | env_service_restarted | 重启环境服务 |
| env-mgmt | env_service_started | 启动环境服务 |
| env-mgmt | env_service_stopped | 停止环境服务 |
| env-mgmt | env_task_finished | 结束环境任务 |
| env-mgmt | env_uninstall_started | 开始卸载环境 |
| env-mgmt | env_upgrade_started | 开始升级环境 |
| app-mgmt | app_health_updated | 修改健康检查设置 |
| app-mgmt | app_params_updated | 修改启动参数 |
| app-mgmt | app_service_disabled | 关闭应用自启 |
| app-mgmt | app_service_enabled | 开启应用自启 |
| app-mgmt | app_service_restarted | 重启应用服务 |
| app-mgmt | app_service_started | 启动应用服务 |
| app-mgmt | app_service_stopped | 停止应用服务 |
| app-mgmt / docker-mgmt | app_site_linked | 创建应用站点 |
| app-mgmt | app_task_finished | 结束应用任务 |
| app-mgmt | app_task_started | 发起应用任务 |
| app-mgmt | quick_deploy_app_created | 部署应用 |
| app-mgmt | quick_deploy_app_operated | 操作已部署应用 |
| app-mgmt | quick_deploy_app_removed | 移除已部署应用 |
| docker-mgmt | app_created | 新建面板应用 |
| docker-mgmt | app_deleted | 删除面板应用 |
| docker-mgmt | app_service_op | 操作面板应用服务 |
| docker-mgmt | compose_down | 停止 Compose 项目 |
| docker-mgmt | compose_project_created | 新建 Compose 项目 |
| docker-mgmt | compose_project_deleted | 删除 Compose 项目 |
| docker-mgmt | compose_restarted | 重启 Compose 项目 |
| docker-mgmt | compose_up | 启动 Compose 项目 |
| docker-mgmt | container_created | 新建容器 |
| docker-mgmt | container_deleted | 删除容器 |
| docker-mgmt | container_paused | 暂停容器 |
| docker-mgmt | container_restarted | 重启容器 |
| docker-mgmt | container_started | 启动容器 |
| docker-mgmt | container_stopped | 停止容器 |
| docker-mgmt | container_terminal_closed | 关闭容器终端 |
| docker-mgmt | container_terminal_opened | 打开容器终端 |
| docker-mgmt | container_unpaused | 取消暂停容器 |
| docker-mgmt | image_deleted | 删除镜像 |
| docker-mgmt | image_pulled | 拉取镜像 |
| docker-mgmt | network_created | 新建容器网络 |
| docker-mgmt | network_deleted | 删除容器网络 |
| docker-mgmt | volume_created | 新建数据卷 |
| docker-mgmt | volume_deleted | 删除数据卷 |
| firewall | firewall_address_rule_created | 添加名单条目 |
| firewall | firewall_address_rule_deleted | 删除名单条目 |
| firewall | firewall_rule_created | 添加端口规则 |
| firewall | firewall_rule_deleted | 删除端口规则 |
| firewall | firewall_service_rule_created | 添加服务规则 |
| firewall | firewall_service_rule_deleted | 删除服务规则 |
| firewall | firewall_zone_default_changed | 切换默认区域 |
| firewall | firewall_zone_interface_changed | 调整网卡所属区域 |

**配置项**（会话有效期策略，D-10 自持；载体=配置文件非表，Gate 1 W2 修正）：

| 配置 | 默认 | 可配置 | 说明 |
|------|------|--------|------|
| session.absolute_timeout | 12h | ✓（ADR-019） | 配置文件键（internal/config），重启生效（MVP）；自签发起算；**v2.0：设置页写入口在 panel-core——POST /panel/config/update-session（api-panel-core.md v3.2 D-P23），本域无修改接口**；**v2.3（W-08）：对已签发会话按「当前配置」上限约束——生效到期 = min(签发时算定值, 签发时间 + 当前时长)；调小后重启面板时已超出新时长的会话即失效，调大不延长已签发会话** |
| session.idle_timeout | 2h | ✓（ADR-019） | 配置文件键（internal/config），重启生效（MVP）；活跃滑动顺延；**v2.0：同上，经 panel-core 设置页修改**；空闲时限每次请求按当前配置重算（v2.3 W-08 明确） |
| audit.retention_days | 90 | ✗（ADR-020 固定） | 编译期常量（非配置键、不入库），每日清理任务读取 |
| password.min_length | 8 | ✗（A10 从宽固定） | 编译期常量（非配置键、不入库），服务端校验 |

## 4. 聚合根详细设计

### 4.1 panel_user（主数据类）

#### 4.1.1 领域模型

**表结构组合**：panel_user（主表，内嵌登录锁定字段组）+ panel_user_totp（1:1 子表，D-04/存储映射）。

**字段清单**：

panel_user：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识 |
| username | TEXT | UNIQUE NOT NULL | 登录名；唯一性大小写不敏感（I-06） |
| password_hash | TEXT | NOT NULL | 慢哈希（bcrypt 类 cost≥10） |
| role | TEXT | NOT NULL CHECK(in admin,readonly) | panel_role |
| status | TEXT | NOT NULL DEFAULT 'active' CHECK(in active,locked) | panel_user_status |
| fail_count | INTEGER | NOT NULL DEFAULT 0 | 连续失败计数（R-01，内嵌锁定状态） |
| locked_until | DATETIME | NULL | 锁定截止；NULL=未锁定 |
| created_at / updated_at | DATETIME | NOT NULL | ISO-8601 UTC |

panel_user_totp：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| user_id | INTEGER | PK, FK→panel_user(id) ON DELETE CASCADE | 1:1 |
| secret | TEXT | NOT NULL | Base32 密钥；enabled=0 时为待确认态（可覆盖重生成） |
| enabled | INTEGER | NOT NULL DEFAULT 0 | 0/1（公共布尔约定） |
| confirmed_at | DATETIME | NULL | 首次验证通过时间（v2.0：经 user/list 的 totpConfirmedAt 下发，D-12） |

**不变量**（聚合内）：

| 编号 | 不变量 |
|------|--------|
| I-07 | role ∈ panel_role；status ∈ panel_user_status |
| I-08 | locked=active ⇔ now < locked_until；锁定解除时 fail_count 归零 |
| I-09 | 密码明文永不存储/记录/下发；TOTP secret 不经任何接口回传（setup 仅返回一次） |
| I-10 | 密码长度 ≥8（A10）；用户名非空、≤32 字符、`[a-zA-Z0-9_.-]` |

**领域服务**：PasswordHasher（哈希/常量时间比较）、TotpVerifier（RFC 6238 窗口 ±1）、LockoutPolicy（5 次/15 分钟判定）。

#### 4.1.2 状态模型

panel_user：`active ⇄ locked`（R-01）——locked 由 `locked_until` 表达；锁定→active 期满自动（读时惰性判定+落库归零）。无审批/驳回环节；无独立状态历史表（锁定事件经 audit_log 追溯）。

#### 4.1.3 子流程设计

无（TOTP 绑定为两接口协作的即时流程，非独立聚合）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /auth/user/list | GET | admin+readonly | 用户列表（脱敏） |
| /auth/user/check | GET | admin | 用户名可用性查询（v2.0 新增，D-11；只读探测，不落审计） |
| /auth/user/create | POST | admin | 创建并指派角色 |
| /auth/user/delete | POST | admin | 删除（I-03/D-09 守卫） |
| /auth/user/reset-password | POST | admin | 重置并吊销该用户全部会话 |
| /auth/user/password-change | POST | admin+readonly | 自助改密 |
| /auth/user/totp-setup | POST | admin+readonly | 生成待确认密钥+otpauth URI（一次性返回） |
| /auth/user/totp-enable | POST | admin+readonly | 验证动态码激活 |
| /auth/user/totp-disable | POST | admin+readonly | 密码确认后解绑 |
| /auth/webauthn/register-begin | POST | admin+readonly | 开始注册 passkey（本人凭据；v1.3 §4.6，v2.1 补列） |
| /auth/webauthn/register-finish | POST | admin+readonly | 完成注册并保存凭据 + 审计 webauthn_registered |
| /auth/webauthn/list | GET | admin+readonly | 本人 passkey 凭据列表（不含公钥） |
| /auth/webauthn/delete | POST | admin+readonly | 删除本人凭据 + 审计 webauthn_deleted |
| /auth/recovery-codes/generate | POST | admin+readonly | 生成恢复码（明文一次性返回）+ 审计 recovery_codes_generated |
| /auth/recovery-codes/count | GET | admin+readonly | 剩余未用恢复码数量（v2.2 订正：原两段式 /auth/recovery-codes） |

**接口详情**（请求/响应/校验）：

- **POST /auth/user/create**：req `{username, password, role}`；校验：I-10 全部字段（R-14）、role∈panel_role、I-06 唯一性；响应 data=`{id, username, role, createdAt}`；审计：user_created（change）。
- **POST /auth/user/delete**：req `{userId}`；校验：目标存在、≠当前登录者（AUTH_014）、若目标为 admin 且系统仅剩 1 个 admin → AUTH_010（I-03）；成功级联吊销其全部 session（end_reason=cascade）；审计：user_deleted（change）。
- **POST /auth/user/reset-password**：req `{userId, newPassword}`；校验：长度 ≥8（A10）；成功 → 吊销该用户全部会话（cascade）；审计：password_reset（security）。
- **POST /auth/user/password-change**：req `{oldPassword, newPassword}`；校验：旧密码常量时间比对、新密码 ≥8；成功 → 吊销本人**其他**会话（cascade，保留当前）；审计：password_changed（security）。
- **POST /auth/user/totp-setup**：无 req；生成新 secret（覆盖未激活旧值）→ data=`{otpauthUri, secret}`（仅此一次下发，I-09）；审计无（未生效）。
- **POST /auth/user/totp-enable**：req `{code}`；校验 TotpVerifier；成功 enabled=1、confirmed_at=now；审计：totp_enabled（security）。
- **POST /auth/user/totp-disable**：req `{password}`；校验密码比对；成功删除行；审计：totp_disabled（security）。
- **GET /auth/user/list**：无分页（用户量极小）；data=`items[{id, username, role, status, totpEnabled, totpConfirmedAt, lockedUntil, createdAt}]`（**v2.0：+totpConfirmedAt: string|null**——首次动态码验证通过时间 RFC3339，未启用或无行为 null，D-12；个人安全设置页「绑定时间」与用户管理页同一数据源）。
- **GET /auth/user/check**（v2.0 新增，D-11）：query `{username: string}`（必填）。校验：username 格式（I-10：非空、≤32 字符、`[a-zA-Z0-9_.-]`——与 create 共用 validateUsername；不合法 → AUTH_012 fields.username）。处理：GetByUsername（大小写不敏感，I-06 同通道）存在 → data=`{available:false}`，不存在 → data=`{available:true}`；只读探测无副作用。权限：admin 专属（readonly → AUTH_008；未认证 → AUTH_001）。审计：无（失焦触发的只读探测不落审计；提交时的唯一性校验 AUTH_011 仍为权威）。

**跨接口复用规则**：会话级联吊销统一走 `SessionReconciler.RevokeByUser(userId, reason)`（删除=全部、重置=全部、改密=除当前外）；审计写入统一走 `AuditService.Record`（4.4 audit_log 服务规格）。

#### 4.1.5 领域事件与集成

无 MQ（D-05）。仓储契约：`UserRepository { GetByID, GetByUsername, List, Create, Update, Delete }`；`TotpRepository { GetByUser, Upsert, Delete }`。关联域调用：无出站。

### 4.2 session（主数据类）

#### 4.2.1 领域模型

**表结构**：panel_session 单表（token 存哈希，D-01）。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| token_hash | TEXT | PK | SHA-256(session token)；Cookie 值为原 token |
| user_id | INTEGER | NOT NULL FK→panel_user(id) ON DELETE CASCADE | 归属 |
| csrf_token | TEXT | NOT NULL | 会话绑定 CSRF 令牌 |
| created_at | DATETIME | NOT NULL | — |
| last_active_at | DATETIME | NOT NULL | 滑动续期锚点 |
| expires_at | DATETIME | NOT NULL | 绝对过期 = created_at + absolute_timeout（签发时算定落库；**v2.3 W-08：校验时生效到期 = min(本列值, created_at + 当前配置 absolute_timeout)——调小即收紧存量会话、调大不延长已签发会话**） |
| idle_expires_at | DATETIME | NOT NULL | = last_active_at + idle_timeout（活跃时刷新） |
| revoked_at | DATETIME | NULL | 非空=已吊销 |
| end_reason | TEXT | NULL CHECK(in self_logout,forced_logout,cascade) | revoked_at 非空时必填 |
| source_ip / user_agent | TEXT | NULL | 来源（会话清单展示） |

**不变量**：I-11 会话有效 ⇔ revoked_at IS NULL ∧ now < expires_at ∧ now < idle_expires_at（计算态，D-03；**v2.3 W-08：expires_at 以「当前配置」为上限——生效到期时间 = min(签发时算定的 expires_at, created_at + 当前配置 absolute_timeout)；调小时长后，重启面板时已超出新时长的会话即失效；调大时长不延长已签发的会话（expires_at 落库值不回写）；idle_expires_at 每次请求按当前配置重算，滑动语义不变**）；I-12 csrf_token 与会话一一绑定、不重复使用于其他会话；I-13 登出/吊销立即生效（下次请求即 401 语义 AUTH_001/002）。

**领域服务**：TokenIssuer（256-bit 随机 + SHA-256）、SessionValidator（I-11 判定 + 滑动续期写）、LoginTicketStore（内存 map，5 分钟 TTL 一次性，D-02）。

#### 4.2.2 状态模型

`active（计算态）→ expired（expires_at 或 idle_expires_at 到）→ revoked（revoked_at 落库）`；expired/revoked 均终态；过期不落库变更（惰性判定），吊销落库并记 end_reason。历史追溯：登录/登出/吊销经 audit_log。

#### 4.2.3 子流程设计

无。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /auth/session/login | POST | 公开（已初始化） | 密码登录（两步式入口） |
| /auth/session/totp-verify | POST | 公开（凭 ticket） | TOTP 二阶段换会话 |
| /auth/session/current | GET | 会话 | 当前登录态 |
| /auth/session/list | GET | admin+readonly | 在线会话清单 |
| /auth/session/revoke | POST | admin | 强制下线 |
| /auth/session/logout | POST | 会话 | 登出 |
| /auth/webauthn/login-begin | POST | 公开（已初始化） | passkey 无密码登录·开始（v1.3 §4.6，v2.1 补列） |
| /auth/webauthn/login-finish | POST | 公开（凭 begin 一次性 token） | passkey 无密码登录·完成并签发会话 |
| /auth/session/passkey-verify | POST | 公开（凭 login_ticket） | 密码后的 passkey 第二因素校验换会话 |
| /auth/session/recovery-login | POST | 公开（已初始化） | 恢复码登录（消耗一码签发会话） |

**接口详情**：

- **POST /auth/session/login**：req `{username, password, code?}`——code 字段废弃（两步式 D-02，不接受同请求动态码）；校验顺序：I-01 已初始化 → I-04 用户存在且 active → I-08 未锁定（锁定返回 AUTH_004+remainingSeconds，不计失败）→ 密码比对（错误：fail_count+1，达 5 次落 locked_until=now+15min 并审计 account_locked，返回 AUTH_005）→ 启用 TOTP：签发 ticket 返回 AUTH_007 `{loginTicket}`；未启用：直接签发会话。成功响应：Set-Cookie dg_session + data=`{csrfToken, user:{id,username,role}}`；审计：login_success / login_failed（security，source=web）。
- **POST /auth/session/totp-verify**：req `{loginTicket, code}`；校验：ticket 存在未用过未过期（AUTH_013）→ 动态码验证（错误：AUTH_006，计一次失败入 R-01 计数）→ 吊销 ticket → 签发会话（响应同 login 成功）；审计：login_success（含 totp 标记）。
- **GET /auth/session/current**：data=`{authenticated:true, user:{id,username,role}, csrfToken}`；未登录返回 AUTH_001（非错误流，前端首屏探测）。
- **GET /auth/session/list**：data=`items[{id(会话标识=token_hash 前 8 位摘要), username, createdAt, lastActiveAt, sourceIp, userAgent, current:boolean}]`，按 lastActiveAt 倒序；仅列 I-11 有效会话。**v2.0：+userAgent: string|null**（panel_session.user_agent 既有列——登录签发时记录的请求头原值；登录前旧会话无值为 null，前端 null 时不渲染悬浮，D-12）；token 哈希与 csrf_token 仍不下发。
- **POST /auth/session/revoke**：req `{sessionId}`；校验目标会话有效；吊销落库 end_reason=forced_logout；不能吊销当前会话自身（登出走 logout）；审计：force_logout（change）。
- **POST /auth/session/logout**：无 req；吊销当前会话 end_reason=self_logout + 清 Cookie（Max-Age=0）；审计：logout（security）。

**会话续期**：无显式接口——SessionValidator 中间件对每次认证请求写 last_active_at/idle_expires_at（滑动，ADR-019；空闲时限每次请求按当前配置重算——v2.3 W-08 明确；绝对时限对已签发会话的上限约束见 I-11）。

#### 4.2.5 领域事件与集成

仓储契约：`SessionRepository { Create, GetByTokenHash, Touch(续期), Revoke, ListActive, DeleteByUser, DeleteExpired }`。对外集成：`SessionAuthService.VerifyWs(rawToken) → (userId, role, err)`（terminal WS 握手复用，R-18；**db-tools gating 复用，v1.2 登记**；验证同一 I-11 逻辑，只读不续期）。

### 4.3 audit_log（台账报表类）

#### 4.3.1 领域模型

**表结构**：audit_log 单表（只追加，无 UPDATE/DELETE 语义——删除仅限清理任务）。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | — |
| actor_id | INTEGER | NULL | panel_user.id；CLI/系统动作为 NULL |
| actor_name | TEXT | NOT NULL | 冗余快照（D-06，删除用户后可读） |
| category | TEXT | NOT NULL CHECK(in change,security) | audit_action |
| action | TEXT | NOT NULL | 细粒度动作码（3.4 常量表） |
| object_type | TEXT | NOT NULL | 对象类型（user/session/audit_log/init/各业务对象） |
| object_id | TEXT | NULL | 弱引用，不做 FK |
| detail | TEXT | NULL | JSON 变更快照（变更内容四要素之一，R-03） |
| result | TEXT | NOT NULL CHECK(in success,failure) | audit_result |
| source | TEXT | NOT NULL CHECK(in web,cli,system) | audit_source |
| created_at | DATETIME | NOT NULL | 索引列 |

索引：idx_audit_created(created_at DESC)、idx_audit_actor(actor_id)、idx_audit_action(action)。

**不变量**：I-14 只追加——应用层不提供 UPDATE/DELETE（除清理任务按保留策略物理删除）；I-15 四要素必填（操作者/时间/对象/结果，R-03）；I-16 写入与业务变更同事务（I-05）。

**值对象**：变更内容快照（detail JSON：`{field, before, after}[]` 或描述性载荷）；审计保留策略（90 天/每日，配置常量）。

#### 4.3.2 状态模型

无状态流转（append-only；台账报表类）。

#### 4.3.3 子流程设计——审计过期清理任务

| 项 | 契约 |
|----|------|
| 触发 | 每日后台调度（进程内 cron） |
| 输入 | 当前时间 + audit.retention_days（90） |
| 处理 | DELETE FROM audit_log WHERE created_at < now-90d（分批 LIMIT 循环，防长事务） |
| 输出 | 写入 audit_log 一条 audit_purged 记录（{deletedCount, cutoff}，source=system） |
| 失败处理 | 批次失败保留已删批次、记录失败审计（result=failure），次日重试 |

#### 4.3.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /auth/audit-log/list | GET | admin+readonly | 条件分页查询 |
| /auth/audit-log/export | GET | admin | CSV 导出（当前筛选全集） |

**接口详情**：

- **GET /auth/audit-log/list**：query `{from?, to?, actorName?, category?(audit_action), action?, objectType?, objectId?, page, pageSize}`（公共分页约定；objectId 等值匹配，Gate 1 W3 修正 2026-11-12）；data=`{items:[{id, actorName, category, action, objectType, objectId, detail, result, source, createdAt}], total}`；按 created_at 倒序。
- **GET /auth/audit-log/export**：同上筛选参数；响应 CSV 流（UTF-8 BOM + Content-Disposition），列 = id,createdAt,actorName,category,action,objectType,objectId,result,source,detail；行数上限 100,000（防失控，超限拒绝 AUTH_012 提示缩小范围）；写审计 audit_exported（security）。

**写入侧（无 HTTP 接口）——OHS 服务方法规格**：

```
AuditService.Record(ctx, AuditEntry) error
AuditEntry { ActorID *int64, ActorName string, Category audit_action,
             Action string, ObjectType string, ObjectID string,
             Detail any(→JSON), Result audit_result, Source audit_source }
约束：与调用方业务变更同事务（I-05/I-16）；失败即整体失败（PRD N2）
```

#### 4.3.5 领域事件与集成

仓储契约：`AuditRepository { Append, Search(cond, page), DeleteBefore(cutoff) batch }`。关联域调用：无出站；被调用契约 = AuditService.Record（全模块，1.5）。

### 4.4 初始化状态（单行资源）

#### 4.4.1 领域模型

**表结构**：init_state 单行（id=1 CHECK）。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK CHECK(id=1) | 单行保证（I-02） |
| initialized | INTEGER | NOT NULL DEFAULT 0 | 0/1 |
| method | TEXT | NULL CHECK(in web,cli) | 初始化方式 |
| initialized_at | DATETIME | NULL | — |

**不变量**：I-02 单行单向（0→1 不可逆）；初始化事务 = INSERT OR IGNORE id=1 抢占（affected=0 → 后到者拒绝 AUTH_009）+ 创建 admin + 审计 init_completed，同一事务。

#### 4.4.2 状态模型

`uninitialized → initialized`（单向，无回退；重置=删除数据库文件重建，属安装层语义，非本模块接口）。

#### 4.4.3 子流程设计

无。

#### 4.4.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /auth/init/check | GET | 公开 | 前端路由判断依据 |
| /auth/init/wizard | POST | 公开（仅未初始化） | 创建首个 admin |

**接口详情**：

- **GET /auth/init/check**：data=`{initialized:boolean, allowWizard:boolean, lang:"zh-CN"|"en-US"}`；未初始化时全站中间件（InitGuard）依据此态拦截。**v2.7（additive）**：`lang` = 面板全局默认界面语言 `panel_config.lang`（未登录页面——登录页与初始化向导——按此渲染界面文案；已登录后以账号偏好 `user_pref.panel.lang` 为准，见 api-panel-core.md v3.7 D-P27；未设置/非法时回落 zh-CN；错误文案语言解析同 api-account-auth.md §3.4「错误消息语言」）。
- **POST /auth/init/wizard**：req `{username, password, totpSecret?, totpCode?}`（TOTP 可选一步完成：前端先本地或经 setup 类流程取得 secret——简化：向导含可选 TOTP 时，req 直接带 `totpSecret+code`，服务端验证后一并落库）；校验：I-10/A10、I-02 仲裁；成功：Set-Cookie（直接登录）+ data=`{csrfToken, user}`（等同登录成功响应）；已初始化返回 AUTH_009；审计：init_completed（security，source=web）。

**CLI 入口（非 HTTP）——服务方法规格**：

```
AuthService.InitViaCLI(ctx, username, password, totpOpt) error
约束：与向导共用同一 init_state 事务仲裁（I-02）；输出人类可读结果到 stdout；
审计 source=cli；已初始化时打印拒绝信息并退出码非 0（AUTH_009 语义）
```

#### 4.4.5 领域事件与集成

仓储契约：`InitStateRepository { Get, TryClaim(tx) bool }`。

## 5. 模块清单汇总

### 5.1 对外服务清单（进程内 OHS/内部服务）

| 服务方法 | 消费方 | 契约要点 |
|---------|--------|---------|
| AuditService.Record(entry) | 全部业务模块 | R-03 四要素；同事务；见 4.3.4 |
| SessionAuthService.VerifyWs(rawToken) | terminal 等 WS 域；**db-tools gating（v1.2 登记）** | 返回 (userId, role)；只读验证（R-18）；**db-tools 工具路径 auth_request 内部端点复用同判定（只读不续期，避免逐请求滑动续期写放大，api-db-tools.md D-11）；本模块不新增 HTTP 接口** |
| AuthService.InitViaCLI(...) | CLI 子命令（cmd/dougong） | 与向导同仲裁；见 4.4.4 |
| 中间件 InitGuard / AuthRequired / CsrfGuard / RoleRequired | api 路由层 | 顺序见 3.1（v2.0：全局前置 EntryPathGuard → HostGuard → RateLimit 归 panel-core，本域链在其后） |
| 认证入口集合（panel-core AUTH_RATE_LIMIT_PATHS 的作用面，v2.0） | panel-core 访问频次管控（被依赖） | 六认证接口在更严阈值桶（4.7/D-13）；超限在其全局中间件被拒、不到达本域 handler；本域新增认证入口时须同步该常量并更新 4.7 作用面 |

### 5.2 SQL 清单

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO init_state(id,initialized,...) VALUES(1,0,...) OR IGNORE | 启动自检（I-02） |
| 2 | UPDATE init_state SET initialized=1,... WHERE id=1 AND initialized=0 | 初始化仲裁抢占 |
| 3 | INSERT INTO panel_user(...) / SELECT by username / by id / LIST | 用户 CRUD（I-06 唯一索引）；v2.0：SELECT by username 兼作用户名可用性探测（GET /auth/user/check，D-11）；user/list 读取增列 confirmed_at（既有列投影） |
| 4 | UPDATE panel_user SET fail_count=?, locked_until=? WHERE id=? | 锁定计数（R-01） |
| 5 | INSERT/UPSERT/DELETE panel_user_totp | TOTP 绑定生命周期 |
| 6 | INSERT INTO panel_session(...) / GET by token_hash / UPDATE last_active_at,idle_expires_at | 会话签发/验证/续期 |
| 7 | UPDATE panel_session SET revoked_at=?, end_reason=? WHERE token_hash=? | 登出/强制下线 |
| 8 | UPDATE/DELETE panel_session WHERE user_id=? | 级联吊销（I-04） |
| 9 | SELECT panel_session WHERE 有效条件 ORDER BY last_active_at DESC | 在线清单（I-11） |
| 10 | INSERT INTO audit_log(...) / SELECT 带条件分页 / DELETE created_at < ? LIMIT n | 审计追加/查询/清理 |

### 5.3 DDL

```sql
CREATE TABLE IF NOT EXISTS panel_user (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  username      TEXT    NOT NULL UNIQUE COLLATE NOCASE,
  password_hash TEXT    NOT NULL,
  role          TEXT    NOT NULL CHECK (role IN ('admin','readonly')),
  status        TEXT    NOT NULL DEFAULT 'active' CHECK (status IN ('active','locked')),
  fail_count    INTEGER NOT NULL DEFAULT 0,
  locked_until  DATETIME,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS panel_user_totp (
  user_id      INTEGER PRIMARY KEY REFERENCES panel_user(id) ON DELETE CASCADE,
  secret       TEXT    NOT NULL,
  enabled      INTEGER NOT NULL DEFAULT 0,
  confirmed_at DATETIME
);

CREATE TABLE IF NOT EXISTS panel_session (
  token_hash      TEXT    PRIMARY KEY,
  user_id         INTEGER NOT NULL REFERENCES panel_user(id) ON DELETE CASCADE,
  csrf_token      TEXT    NOT NULL,
  created_at      DATETIME NOT NULL,
  last_active_at  DATETIME NOT NULL,
  expires_at      DATETIME NOT NULL,
  idle_expires_at DATETIME NOT NULL,
  revoked_at      DATETIME,
  end_reason      TEXT CHECK (end_reason IN ('self_logout','forced_logout','cascade')),
  source_ip       TEXT,
  user_agent      TEXT
);
CREATE INDEX IF NOT EXISTS idx_session_user ON panel_session(user_id);
CREATE INDEX IF NOT EXISTS idx_session_active ON panel_session(idle_expires_at);

CREATE TABLE IF NOT EXISTS audit_log (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  actor_id    INTEGER,
  actor_name  TEXT    NOT NULL,
  category    TEXT    NOT NULL CHECK (category IN ('change','security')),
  action      TEXT    NOT NULL,
  object_type TEXT    NOT NULL,
  object_id   TEXT,
  detail      TEXT,
  result      TEXT    NOT NULL CHECK (result IN ('success','failure')),
  source      TEXT    NOT NULL CHECK (source IN ('web','cli','system')),
  created_at  DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_log(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_actor ON audit_log(actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_action ON audit_log(action);

CREATE TABLE IF NOT EXISTS init_state (
  id             INTEGER PRIMARY KEY CHECK (id = 1),
  initialized    INTEGER NOT NULL DEFAULT 0,
  method         TEXT CHECK (method IN ('web','cli')),
  initialized_at DATETIME
);
```

### 4.6 登录安全增量（v1.3，2026-11-27，passkey/恢复码/新设备识别）

> 来源 d0-clarification-account-auth-login-security-2026-11-27.md。用户拍板：passkey 双形态（无密码 + 第二因素）+ 恢复码 + 登录保护强化。WebAuthn 库 go-webauthn/webauthn（纯 Go）。不改动会话 Cookie/CSRF/RBAC 架构。

**数据表（迁移 019/020）**：`panel_user_webauthn`（1:N 凭据：credential_id BLOB UNIQUE/public_key BLOB/attestation_type/aaguid/sign_count/flags/transports/name/created_at/last_used_at；flags=认证器 flags 原始字节，迁移 020 补列，旧行默认 0）；`panel_user_recovery_codes`（code_hash UNIQUE(user,hash)/used_at NULL=未用/created_at）；`panel_user_devices`（device_hash UNIQUE(user,hash)/user_agent/first_seen/last_seen）。私钥永不落库；恢复码哈希存储、只展示一次。

**接口**（前缀 /auth；包络同 3.4；会话守卫沿用 3.1；**v2.1：以下 10 接口已同步补列至 3.3 权限矩阵与 4.1.4/4.2.4 接口清单**）：

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /auth/webauthn/register-begin | POST | 会话 | 返回 creation options + 一次性 session token（5min） |
| /auth/webauthn/register-finish | POST | 会话 | {token, credential, name} → 存凭据 + 审计 webauthn_registered |
| /auth/webauthn/list | GET | 会话 | 本人凭据列表（id/name/aaguid/created/last_used，不含公钥） |
| /auth/webauthn/delete | POST | 会话 | {id} 删除本人凭据 + 审计 |
| /auth/webauthn/login-begin | POST | 公开 | {username} → assertion options + token；用户不存在统一 AUTH_001（不枚举） |
| /auth/webauthn/login-finish | POST | 公开 | {token, credential} → 无密码登录签发会话 + 审计 + 新设备识别 |
| /auth/session/passkey-verify | POST | 公开凭 ticket | 密码后第二因素 passkey 断言 → 会话（D-02 两步同构） |
| /auth/recovery-codes/generate | POST | 会话 | 作废旧未用码，生成 10 个一次性码明文返回一次 + 审计 |
| /auth/recovery-codes/count | GET | 会话 | 剩余未用码数量（**v2.2 订正**：原 `GET /auth/recovery-codes` 为两段式、不符三段式 G1-08/M2；改三段式，旧路径不留） |
| /auth/session/recovery-login | POST | 公开 | {username, code} → 消耗一码签发会话 + 审计；失败计数 R-01 |

**路径订正与调用点登记（v2.2，供代码阶段）**：`GET /auth/recovery-codes` → **`GET /auth/recovery-codes/count`**（资源段与同族 `POST /auth/recovery-codes/generate` 保持一致，动作段 `count` 对应「剩余未用码数量」语义；用户裁决 v0.7 订正）。**前后端同版本发布、旧路径不留**（不保留兼容路由，旧路径 404 属预期）。调用点：①后端路由注册 `backend/internal/api/auth/routes.go:57`（现为 `sess.GET("/recovery-codes", m.h.RecoveryCount)`，改为 `/recovery-codes/count`）；②处理器注释 `backend/internal/api/auth/webauthn_handler.go:144`（`RecoveryCount GET /auth/recovery-codes`，同步改注释）；③前端接口封装 `frontend/src/api/auth.ts:214-215`（`recoveryCount()` 内 `request<RecoveryCountData>('/auth/recovery-codes')`，改为 `'/auth/recovery-codes/count'`，函数名与返回类型 `RecoveryCountData` 不变）；④前端调用方 `frontend/src/views/account-auth/profile/components/RecoveryCard.vue:8`（import）与 `:20`（`const data = await recoveryCount()`，无需改动）。请求/响应形状不变（无参；data 为剩余数量）。

**登录流变更**：密码登录成功后——启用 TOTP→现有 TOTP 两步；否则有≥1 passkey→签发 login_ticket 返回 `requiresPasskey:true`（AUTH_007 同构）→passkey-verify；皆无→直接会话。登录页另提供「使用 passkey 登录」（无密码）入口。

**新设备识别**：设备 cookie `dg_device`（HttpOnly/SameSite=Strict/Path=/）+ UA 哈希=device_hash；登录成功 upsert，首次→审计 detail.new_device=true 并响应 newDevice 标记。失败锁定沿用 R-01。

**WebAuthn 校验规则**：RP ID=访问 Host 去端口（IP 不支持 passkey，需域名+HTTPS）；允许 Origin 放宽为同主机多形态（https/http × 带端口/不带端口——CDN/反向代理可能归一化或剥离 Origin 端口，v0.6.4）；begin/finish 的 session data 存服务端进程内（一次性 token，5min TTL，跨请求共享）。注册即持久化认证器 flags 原始字节（`CredentialFlags.MsgpByte`，含 BackupEligible），断言成功后随 sign_count/last_used 回写；迁移 020 前的旧行 flags=0 视为「未知」，若因 BE 不一致被拒则按本次断言自愈重试一次并回写（v0.6.5，用户无须重新注册）；已存 flags 而 BE 不一致仍拒（换认证器/克隆属真异常）。

**错误码**：新增 AUTH_015（WebAuthn 校验失败）、AUTH_016（恢复码无效/已用）、AUTH_017（凭据不存在）等（编号接力，前端文案映射同步；v2.0 已将 AUTH_015~018 补入 3.4 错误码表）。

### 4.7 账户页小修与访问频次（认证侧）（v2.0，2026-11-30，v0.7 迭代 B5/E1）

> 来源 d0-clarification-v0.7-iteration-2026-11-30.md B5（账户页小修三项）与 E1（API 限流中间件——认证侧）。零迁移零 DDL 零新错误码（RATE_LIMITED 为 panel-core 定义的跨模块公共码）。

**接口与字段变更（全量清单）**：

| 变更 | 接口 | 内容 |
|------|------|------|
| interface_added | GET /auth/user/check | 用户名可用性查询（admin 专属只读探测，D-11）：query username；data=`{available:boolean}`；格式不合法 → AUTH_012 fields.username；不落审计 |
| field_added | GET /auth/session/list | items[] +`userAgent: string\|null`（D-12；来源列悬浮展示的数据源） |
| field_added | GET /auth/user/list | items[] +`totpConfirmedAt: string\|null`（D-12；个人安全设置页「绑定时间」与用户管理页同一数据源） |

**认证入口访问频次——认证侧契约（E1，D-13）**：

| 项 | 契约 |
|----|------|
| 更严阈值作用面 | AUTH_RATE_LIMIT_PATHS 六接口：POST /auth/session/login、/auth/session/totp-verify、/auth/session/passkey-verify、/auth/webauthn/login-begin、/auth/webauthn/login-finish、/auth/session/recovery-login（常量定义在 panel-core，api-panel-core.md 3.4；阈值 ratelimit.auth_per_minute 默认每来源地址每分钟 20 次） |
| 较宽阈值作用面 | 本模块其余接口（init/check、session/current、user/*、audit-log/*、webauthn 注册与管理、recovery-codes 等）仅受全部接口阈值约束（ratelimit.global_per_minute 默认 600） |
| 超限响应 | HTTP 429 + `Retry-After: <秒>` + 包络 `{code:"RATE_LIMITED", message:"请求过于频繁，请稍后再试", data:{retryAfterSeconds, scope:"auth"\|"global"}}`——由 panel-core 中间件在 InitGuard 之前输出 |
| 无副作用保证 | 超限请求不到达登录业务：不计 fail_count（R-01 不受影响）、不写 login_failed 审计、不消耗恢复码、不签发/不消耗 login_ticket、不触发新设备识别；passkey 断言与恢复码的一次性语义不受影响 |
| 与账户锁定的关系 | 限流=按来源地址、分钟级、自动恢复；锁定=按账户、15 分钟；二者独立可叠加；前端文案须可区分（限流：「尝试次数过多，请在 N 秒后重试」；锁定：「账户已锁定，剩余 mm:ss」AUTH_004） |
| 来源地址 | 与限流分桶同源（gin ClientIP()，可信代理=panel-core 配置，D-14）；会话 source_ip 与登录审计 sourceIp 显示口径一致 |
| 登记义务 | 本模块新增认证入口（未认证可达且参与凭证校验的接口）时须同步 panel-core 常量 AUTH_RATE_LIMIT_PATHS 并在 5.1 更新作用面 |

**页面呈现契约（供 PageSpec account-auth v1.7/v1.5 承载）**：登录页收到 RATE_LIMITED 且 scope=auth → 页面级警示「尝试次数过多，请在 {retryAfterSeconds} 秒后重试」+ 全部登录提交入口禁用 + 倒计时（到 0 自动恢复，不自动重试）；scope=global → 统一拦截器全局提示（不另作页面级处理）。用户管理页新增用户弹窗：用户名输入框失焦 → userCheck（仅当值非空且较上次查询已变化）→ available=false 时输入框下内联提示「用户名已被使用」并禁用「确定」；请求失败（网络/限流）不阻断输入，仅不显示查重结论，提交时仍以服务端 AUTH_011 为准。

**会话时长设置页文案契约（v2.3，Gate 1 W-08）**：会话时长的设置页写入口在 panel-core（POST /panel/config/update-session，PageSpec panel-core Card 7 承载），其说明文案须写明「**修改后重启生效；调小会让已超出新时长的登录失效，调大不影响已登录的会话**」——业务规则权威在本域（I-11 与 3.4 配置项）；文案的 UI 落点（PageSpec panel-core Card 7）与 api-panel-core.md D-P23 的同一句随 panel-core 的 Gate 1 轮同步，本域先行登记契约。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-11-12 | initial | 首次生成：18 个 HTTP 接口（/auth/{init,session,user,audit-log}/*）+ 4 个进程内 OHS 服务契约（AuditService.Record / SessionAuthService.VerifyWs / AuthService.InitViaCLI / 中间件链）+ 5 表 DDL + 8 枚举定稿 + 15 错误码（AUTH_001~014 + OK）；无旧版对比 | — **代码对齐订正（不升版本，2026-12-01）**：错误码表「说明」列的用户可见文案逐字对齐 backend/internal/errcode 现行消息（提交 c9312a3 文案净化 + v0.7 新增码；语义注记、data 字段与行为约定全部保留）；契约与行为零变化|
| v1.1 | 2026-11-12 | rule_changed | Gate 1 W2 修正：D-10 会话有效期配置载体由"策略表单行配置"改为面板配置文件（internal/config，重启生效 MVP），5 表 DDL 不变；两个固定值（审计保留 90 天/密码最小 8 位）明确为编译期常量 | 1.3 / 3.4 |
| v1.1 | 2026-11-12 | interface_changed | Gate 1 W3 修正：/auth/audit-log/list 与 /auth/audit-log/export 的 query 补 objectId?（等值匹配），对齐 PRD T4"对象标识"筛选维度；接口数不变 18 | 4 |
| v1.2 | 2026-11-19 | rule_added（OHS 消费登记） | db-tools 集成联动登记（api-db-tools.md v1.0 D-11 消费方，同轮提供方登记沿 v2.2 先例）：SessionAuthService.VerifyWs OHS 消费方 +db-tools gating（工具路径 auth_request 内部端点 /dbtool/gate/verify 由 db-tools 自持，复用同 I-11 只读判定不续期——避免工具静态资源逐请求滑动续期写放大）；**本模块零新增 HTTP 接口/零 DDL 变更/零错误码变更**（gating 端点归 db-tools，会话校验能力既有）；1.5/3.2/4.2.5/5.1 消费登记同步；表头版本订正（v1.1 W2/W3 行早在 6.1 而表头滞后 v1.0，本轮升 v1.2 一并闭环） | 1.5 / 3.2 / 4.2.5 / 5.1 |
| v1.3 | 2026-11-27 | interface_added / table_added / rule_added / field_added | 登录安全增量（d0-clarification-account-auth-login-security-2026-11-27，用户拍板 passkey 双形态+恢复码+登录保护）：**新增 §4.6**——10 接口（webauthn register-begin/finish/list/delete、login-begin/finish、passkey-verify、recovery-codes generate/get、recovery-login）；3 新表（panel_user_webauthn/recovery_codes/devices，迁移 019）；登录流变更（密码后无 TOTP 有 passkey→requiresPasskey 二因素；无密码 passkey 登录；恢复码登录）；新设备识别（dg_device cookie+UA 哈希，newDevice 标记+审计）；错误码 +AUTH_015~018；WebAuthn 库 go-webauthn（纯 Go），session token 服务端内存 5min；私钥/恢复码哈希不落明文（I-P06 同口径） | 4.6 / 3.4 / 5.x |
| v1.4 | 2026-11-27 | field_added / rule_changed | passkey 实机可用性修正（用户服务器 Cloudflare 橙云实测 AUTH_015）：`panel_user_webauthn` +flags 列（迁移 020，认证器 flags 原始字节）——v1.3 注册未持久化 flags，登录时库内 BackupEligible 恒为 false，而可同步 passkey 断言 BE=true，go-webauthn 判「Backup Eligible flag inconsistency」拒登；断言成功后 flags 随 sign_count 回写，旧行 flags=0 遇 BE 不一致自愈重试一次（免重新注册），已存 flags 的不一致仍拒；同时把 v0.6.4 已上线的 RPOrigins 同主机多形态放宽补登记入 §4.6 校验规则 | 4.6 |
| v2.0 | 2026-11-30 | interface_added / field_added / rule_added | v0.7 迭代增量 D3（d0-clarification-v0.7-iteration-2026-11-30.md B5〔账户页小修三项〕/E1〔API 限流——认证侧〕，输入 prd-account-auth.md v1.3、api-panel-core.md v3.0）：**新增接口 1 个——GET /auth/user/check**（用户名可用性查询：admin 专属只读探测、不落审计、格式不合法 AUTH_012、与 create 同一大小写不敏感查重通道，提交时 AUTH_011 仍为权威——D-11，关闭 PageSpec「失焦查重」无数据源缺口）；**field_added（additive，零 DDL 零迁移）**：session/list items +userAgent: string\|null（panel_session.user_agent 既有列下发，在线会话「来源」悬浮展示数据源）、user/list items +totpConfirmedAt: string\|null（panel_user_totp.confirmed_at 既有列下发，个人安全设置页「绑定时间」数据源）——D-12；**规则新增 D-13**（认证入口访问频次认证侧契约：AUTH_RATE_LIMIT_PATHS 六接口在更严桶，超限 HTTP 429 + RATE_LIMITED 在 InitGuard 前被拒、不到达登录业务——不计 R-01 锁定、不写 login_failed、不消耗恢复码与 ticket；限流与账户锁定独立可叠加；新增认证入口须同步 panel-core 常量）与 **D-14**（来源地址口径同采 panel-core：c.ClientIP() + 可信代理由 panel-core 装配，会话 source_ip/登录审计 sourceIp 与限流分桶同源）；**D-10 修订**（会话时长设置页写入口在 panel-core update-session，载体与业务规则仍归本域）；+§4.7（变更清单/认证侧契约/页面呈现契约）；1.1/1.2/1.5/3.1/3.2/3.3〔+user/check 行〕/3.4〔+RATE_LIMITED 引用行；AUTH_015~018 补入表〕/3.4 配置项/4.1.1/4.1.4/4.2.4/5.1〔+认证入口作用面行〕/5.2 同步；**跨模块公共码 RATE_LIMITED 由 panel-core 定义、本域引用**；HTTP 接口 28→29（v1.0 基线 18 + §4.6 登录安全 10 + 本版 1；其中未认证可达 8、会话后 21）；M1~M5 增量重跑通过 | 1.1/1.2/1.3（D-10 修订、D-11~D-14）/1.5/3.1/3.2/3.3/3.4/4.1.1/4.1.4/4.2.4/4.7/5.1/5.2 |
| v2.1 | 2026-11-30 | rule_added / rule_changed | 订正与登记轮（主会话安排；其他批次登记 14 个审计动作码 + 自查发现补正）：**rule_changed：3.3 权限矩阵 +7 行、4.1.4 接口清单 +6 行、4.2.4 接口清单 +4 行**——补列 §4.6 登录安全增量 10 接口（webauthn register-begin/register-finish/list/delete、login-begin/login-finish、session/passkey-verify、recovery-codes/generate、recovery-codes、session/recovery-login；此前矩阵与清单漏列，权限与 §4.6 正文一致：会话侧两角色自助 + CSRF、公开侧免会话免 CSRF；**无新接口**，HTTP 接口仍 29）；**rule_added：3.4 +「审计动作码中文释义」跨模块汇总字典 48 码**（account-auth 20 / panel-core 7 / db-tools 7 / site-mgmt 4〔批1〕/ cron-backup 2〔批4〕/ docker-mgmt 2 + firewall 6〔批5〕；表外码原样显示不虚构）；3.4 业务常量 +recovery_codes_generated（落码已有、文档漏列补记）；4.6 接口表头加补列指引；**零接口/零 DDL/零错误码/零枚举变更**；M1~M5 增量重跑通过（2026-11-30 订正：字典后续补 app-mgmt / env-mgmt 各 1 码，现为 50 码） | 3.3/3.4/4.1.4/4.2.4/4.6/6.1 |
| v2.2 | 2026-11-30 | interface_changed / rule_changed | 用户裁决落实轮（M2 口径订正）：**interface_changed：GET /auth/recovery-codes → GET /auth/recovery-codes/count**（两段式改三段式，符合 G1-08；资源段与 `POST /auth/recovery-codes/generate` 同族、动作段 count 对应剩余数量语义；请求/响应形状不变；**前后端同版本发布，旧路径不留**——3.3 矩阵/4.1.4 清单/§4.6 表同步；§4.6 +「路径订正与调用点登记」段：后端 routes.go:57 路由注册、webauthn_handler.go:144 注释、前端 api/auth.ts:214-215 封装、RecoveryCard.vue:8/:20 调用方）；HTTP 接口数不变 29（路径变更非增删）；**rule_changed：D-14 可信代理键名**随 api-panel-core.md v3.2 更新——配置文件顶层 `trusted_proxies`（原 ratelimit.trusted_proxies），默认信任本机回环地址；本模块零实现变更（仍经 gin ClientIP() 同采）；零 DDL/零新错误码/零枚举变更；M1~M5 增量重跑通过（M2 例外清零）；**2026-11-30 订正（不升版）**：①文档头「接口规约」与 D-07 由「无激活技术栈 / 无激活栈 profile」改为 go-vue3 现状口径（沿 api-docker-mgmt.md / api-terminal.md 写法）；②3.4 审计动作码中文释义字典 +2 码——app-mgmt 的 app_health_updated（修改健康检查设置：健康检查配置保存或关闭）/ env-mgmt 的 env_config_updated（保存环境配置：配置文件或常用设置保存），字典 48→50 | 3.3/3.4/4.1.4/4.6/1.3（D-07、D-14）/6.1 |
| v2.3 | 2026-12-01 | rule_added | Gate 1 订正轮（05-reports/gate1-v07-account-auth-2026-11-30.md，主会话裁定）：**W-08（rule_added，按 6.3「规则微调升 MINOR」升 v2.3）会话时长对已签发会话的生效语义**——绝对时长按「当前配置」上限约束：生效到期时间 = min(签发时算定的 expires_at, created_at + 当前配置 absolute_timeout)；调小时长后重启面板时已超出新时长的会话即失效，调大时长不延长已签发会话（expires_at 落库值不回写）；空闲时限每次请求按当前配置重算（滑动语义不变）；落点：4.2.1 字段表 expires_at 行 + I-11、4.2.4 会话续期说明、3.4 配置项两行、§4.7 +设置页文案契约（「修改后重启生效；调小会让已超出新时长的登录失效，调大不影响已登录的会话」——文案 UI 落点在 PageSpec panel-core Card 7，与 api-panel-core D-P23 同一句随 panel-core Gate 1 轮同步）。**Gate 1 订正（不升版本）**：W-04 正文 6 处 api-panel-core.md v3.0→v3.2（1.2⑤/D-10 注/D-13/3.1 中间件链/3.4 RATE_LIMITED 行/3.4 配置项行；头部输入行 v3.0/v3.2 并列不动，domain-model 指针归主会话统一处理）；I-08 D-11 与 3.3 矩阵对 readonly 不开放的理由改为「新增用户为管理员专属操作，只读角色无界面入口」（删去对 readonly 不成立的「用户名枚举探测面」）；I-12 D-13① 补「认证入口同时消耗 global 与 auth 两桶，任一耗尽即拒」；W-01 字典全量合并待复核者产出字典表后另行升版 | 4.2.1/4.2.4/3.4/4.7/1.2/1.3（D-10/D-11/D-13）/3.1/3.3/6.1 |
| v2.4 | 2026-12-01 | rule_added | Gate 1 W-01 落实（主会话裁定：字典全量覆盖；输入=Gate 1 复核者产出的全量字典表〔14 份 API 文档声明扫描 + 后端代码旁证，git HEAD 9ce95e3〕）：**3.4「审计动作码中文释义」50 码 → 170 码全量收齐**——新增 119 个文档已声明码 + 1 个仅代码声明码 backup_run_interrupted（归 cron-backup，其 API 侧声明由批4 补登，本轮未动 cron-backup 文档）；monitoring 无审计动作码无行；app_site_linked 为 app-mgmt/docker-mgmt 双模块同码、单行登记（所属模块列「app-mgmt / docker-mgmt」）；**应用 7 条既有释义改写**（account_locked 锁定账户 / account_unlocked 解除账户锁定 / dbt_task_finished 结束数据库工具任务 / dbt_credential_rotated 更换工具访问密码 / dbt_credential_refreshed / site_unmanaged 移出站点管理 / site_managed 重新管理站点——动词开头、去内部术语）；**主会话 4 条裁定落定**：①file_deleted=「删除文件」（取用户界面动作，不取「移入回收站」结果表述）；②env_bootstrap=「完成环境安装后配置」与 instance_bootstrapped=「创建数据库管理账号」两条均保留、不合并（分属环境侧与数据库侧的两次审计事实）；③dns_credential_created/deleted=「新增 DNS 凭证」「删除 DNS 凭证」——沿用界面弹窗用词「凭证」（禁用词映射仅约束「凭据」，字典稿误作「DNS 服务商密钥」予以改回）；④app_service_op=「操作面板应用服务」（启动/停止/重启三合一，op 参数区分，不拆码）；**dbt_credential_refreshed 释义定「同步数据库连接信息」**（对齐 db-tools W-05 用户文案口径，不采字典稿「同步数据库账号密码」）；所属模块列统一为纯模块名（I-13 过程性批注清理）；引导语「其他模块存量码由所属批次续登」改「已收齐（170 码…）」；配套 admin PageSpec 4.3「动作」筛选改 NSelect filterable+tag（字典作建议项、表外码可自由输入——W-01 建议②采纳；PageSpec 侧不升版记订正）；零接口/零 DDL/零错误码/零枚举变更；M1~M5 增量重跑通过 | 3.4/6.1 |
| v2.5 | 2026-12-01 | rule_added | 面板证书生命周期增量登记（输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md、api-panel-core.md v3.4 3.4 动作码声明）：**3.4 审计动作码中文释义字典 170→173**——+panel_cert_deployed（安装证书到面板）/ +panel_cert_detached（解除面板证书；web/cli 双源共用码）/ +panel_https_forced_off（强制关闭面板 HTTPS，服务器命令救援），释义说人话、所属模块=panel-core、按既有字典序插入；本模块零接口/零 DDL/零错误码/零枚举变更（动作码权威声明与审计 detail 结构在 api-panel-core.md v3.4 3.4，本表为界面呈现映射）；**Gate 1 订正（不升版本，2026-12-01，05-reports/gate1-v070-panel-cert-2026-12-01.md）**：W-01 6.3 版本号规则改写为 env-mgmt/app-mgmt 同口径（additive 接口/字段新增升 MINOR、删除或改语义升 MAJOR、已发布版本不追溯重编）；W-06 交接句归 api 侧同轮落 PageSpec account-auth（前端常量 AUDIT_ACTION_TEXT/auditActionLabel 随本表增至 173） | 3.4/6.1/6.3 |
| v2.6 | 2026-12-09 | rule_added | 环境包管理增量登记（输入 d0-clarification-v071-env-packages-2026-12-09.md、api-env-mgmt.md v1.9 3.4 动作码声明；Gate 1 主会话复核补登）：**3.4 审计动作码中文释义字典 173→177**——+env_package_install_started（安装包）/ +env_package_upgrade_started（升级包）/ +env_package_uninstall_started（卸载包）/ +env_package_task_finished（包操作任务结束），释义说人话、所属模块=env-mgmt、按既有字典序插入；本模块零接口/零 DDL/零错误码/零枚举变更（动作码权威声明与审计 detail 结构在 api-env-mgmt.md v1.9 3.4，本表为界面呈现映射；批量卸载一次发起一次终态，任务是审计对象）；交接：前端常量 AUDIT_ACTION_TEXT（PageSpec 术语 auditActionLabel）随本表增至 177，PageSpec account-auth admin/readonly 同步 | 3.4/6.1 |
| v2.7 | 2026-12-19 | rule_added | v0.8.0 重发增量——错误消息语言（输入 d0-clarification-v080-r2-2026-12-19.md §1，用户拍板：语言按账号偏好、后端全部错误文案双语）：**3.4 新增「错误消息语言」规则**——响应包络 message、data.fields[].message 与错误载荷里面向用户的说明字段（data.reason / data.hint 等）按请求语言输出 zh-CN / en-US；code 符号串、机器字段与成功响应不变；请求语言解析=已登录按当前账号偏好（user_pref panel.lang，api-panel-core.md v3.7 D-P27）→ 回落面板全局 panel_config.lang → 再回落 zh-CN，未登录按面板全局语言；不翻译：服务端日志、审计 detail/动作码释义、外部命令原始输出；新增/修改用户可见错误文案须同时提供中英两份。零新接口/零 DDL/零错误码/零枚举变更；**additive 字段**——GET /auth/init/check data +lang（面板全局默认界面语言，未登录页渲染用）；M1~M5 增量重跑通过 | 3.4/4.4/6.1 |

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

语义化版本：vMAJOR.MINOR——**修订（Gate 1 W-01，2026-12-01，与 env-mgmt/app-mgmt 同口径）**：接口新增（additive，不破坏既有调用）升 MINOR；删除接口或改变既有语义（不兼容）升 MAJOR；字段/枚举/规则微调升 MINOR；已发布版本不追溯重编；本文档随模块迭代在 6.1 追加行。本轮 v2.4→v2.5 为字典条目新增（规则层），按修订后规则升 MINOR。

## 增量 v2.8（2026-12-19）：审计动作码字典 177→180（一键部署应用目录）

> 依据 api-app-mgmt.md v1.7 增量 v1.7 与 d0-clarification-oneclick-2026-12-19.md。本节是权威增量；**零接口 / 零 DDL / 零错误码 / 零枚举变更**；3.4 审计动作码中文释义字典 177→180，新增 3 行：

| 所属模块 | 动作码 | 中文释义 |
|---------|--------|---------|
| app-mgmt | quick_deploy_app_created | 部署应用 |
| app-mgmt | quick_deploy_app_operated | 操作已部署应用 |
| app-mgmt | quick_deploy_app_removed | 移除已部署应用 |
