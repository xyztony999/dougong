# 斗拱面板 账户与安全基座（account-auth）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v2.14 |
| 状态 | 稳定（v2.12 增量 ⚠️A12 原为设计默认、待用户复核〔v0.8.1 B4〕——**用户 2026-12-21 已确认**〔ADR-044，原条目文字保留〕） |
| 最后更新 | 2026-12-26（**v2.14 server-security 跨模块契约登记（B.1，Gate 1 WARN 自动修复轮）**：权限目录 +security.view / security.manage（40→42 键：view 16→17、manage 15→16、sensitive 9 不变；内置 readonly 16→17 查看键）+ 审计动作码字典 259→282（server-security 23 码）；零新 HTTP 接口 / 零 DDL / 零错误码 / 零枚举；6.1 +v2.14 行；§C / §D / §3.4 主表同步；详见文末增量 v2.14）；2026-12-25（**v2.13 migration 跨模块契约登记（B.2-8，Gate 1 W-05 用户拍板 2026-12-25）**：权限目录 +migration.view / migration.manage（38→40 键；view 15→16、manage 14→15；readonly 15→16 查看键）+ 审计动作码字典 246→259（migration 13 码）；零新 HTTP 接口 / 零 DDL / 零错误码 / 零枚举变更；6.1 +v2.13 行；详见文末增量 v2.13）；2026-12-21（**Gate 1 订正，不升版本**：W-10 权限边界——证书导出（含私钥）新增保留权限键 `site.cert_export`（sensitive + reserved，权限目录 37→38 键、保留权限 6→7，仅内置 admin 持有、自定义角色不可获授），容器终端与主机终端统一按保留权限 `terminal.use`（仅 admin，行为不变），D-16 / D-19 / §C / §D（site-mgmt、docker-mgmt 行）与 docker.manage 权限描述同步；W-12 6.1 变更记录删空行并补 v2.8 / v2.9 两行；W-13 4.2.4 登录/当前会话响应 user 形状更新为 {id, username, role, roleName, permissions}（admin 40 键全集 / readonly 16 查看键 / 自定义角色权限集合），init/wizard 同口径；I-02 SQL#11 与 role/create 统一为「事务内先取序列生成 code 再 INSERT」；I-07 §D 跨模块落地义务写明 B4 代码阶段清单含 15 个模块（含 k8s-mgmt，按同一映射规则）；设计默认确认——用户 2026-12-21 已确认（ADR-044，原条目文字保留）；6.1 +Gate 1 订正行）；2026-12-21（v2.12 v0.8.1 B4 角色与权限管理增量轮（prd-account-auth.md v1.4 FR-27~30 / ⚠️A12；d0-clarification-v081-2026-12-20.md §1.1 第 11 项）：①interface_added×5——GET /auth/role/list、GET /auth/permission/list、POST /auth/role/create、POST /auth/role/update、POST /auth/role/delete（全部 admin；后三 CSRF）；接口 29→34；②interface_changed（additive）——登录/会话类响应 user +roleName +permissions（admin 38 键全集 / readonly 15 查看键 / 自定义角色权限集合）；user/list +roleName +roleId；user/create 角色参数支持自定义角色 code；③table_added——role（迁移 048 纯建表）+ panel_user +custom_role_id（迁移 048 ADD COLUMN 可空外键，无表重建）；④错误码 +AUTH_019~023（ROLE_NOT_FOUND / ROLE_BUILTIN_IMMUTABLE / ROLE_IN_USE / ROLE_NAME_TAKEN / ROLE_LIMIT_REACHED；本模块 18→23），AUTH_012 登记角色字段级校验；⑤审计 +3 动作码（role_created / role_updated / role_deleted）+ 跨模块字典 221→237（+16：env-mgmt 1 / firewall 12 / account-auth 3）；⑥rule_added D-15~D-20（角色模型与内置保护 / 权限目录 38 键与保留权限（含保留权限 site.cert_export） / 角色 CRUD 规则 / 权限逐请求解析与失败关闭 / 权限键守卫与跨模块机械挂接 / 用户角色指派）；⑦枚举 panel_role 备注修订（自定义角色 code 非枚举值）；详见文末「增量 v2.12」）；2026-12-21（**Gate 1 订正，不升版本**：W-06 增量 v2.11 场景说明 file_version_restored 的 object_type=file→file_entry（与 api-file-manager.md 3.4 业务常量一致，字典行与计数不变）；6.1 更新记录 +Gate 1 订正行）；2026-12-21（v2.11 rule_added：**3.4 审计动作码中文释义字典 212→221**——v0.8.1 B3 两模块 9 码（动作码原文逐条抄录自 api-file-manager.md v1.3 / api-site-mgmt.md v3.6 审计列——唯一来源）：file-manager 5 码（file_version_restored=恢复文件历史版本 / file_version_setting_updated=修改文件版本设置 / quota_created=新建磁盘配额 / quota_deleted=删除磁盘配额 / quota_updated=修改磁盘配额）、site-mgmt 4 码（cert_exported=导出站点证书〔security〕/ site_config_migrated=迁移站点配置到已加载目录 / site_ocsp_updated=修改 OCSP 装订设置 / site_tls_updated=修改站点 TLS 设置）；**前端 AUDIT_ACTION_TEXT 映射同步归 B3 前端代码阶段**（本文档只登记字典不改前端）；零接口/DDL/错误码/枚举变更；详见增量 v2.11）；2026-12-21（v2.10 rule_added：**3.4 审计动作码中文释义字典 199→212**——v0.8.1 B2 三模块 13 码（动作码原文逐条抄录自 api-env-mgmt.md v1.11 / api-site-mgmt.md v3.5 / api-app-mgmt.md v1.8 审计列——唯一来源）：env-mgmt 2 码（env_php_version_install_started=开始安装 PHP 版本 / env_php_version_uninstall_started=开始卸载 PHP 版本）、site-mgmt 4 码（php_pool_created=新建 PHP-FPM pool / php_pool_updated=修改 PHP-FPM pool / php_pool_deleted=删除 PHP-FPM pool / site_php_switched=切换站点 PHP 版本）、app-mgmt 7 码（deploy_template_created / deploy_template_updated / deploy_template_deleted=新建·修改·删除自定义部署模板、quick_deploy_app_updated=修改已部署应用配置、quick_deploy_app_upgraded=升级已部署应用、quick_deploy_app_backed_up=备份已部署应用、quick_deploy_app_backup_deleted=删除应用备份）；**前端 AUDIT_ACTION_TEXT 映射同步归 B2 前端代码阶段**（沿用 B1 交接口径，本文档只登记字典不改前端）；零接口/DDL/错误码/枚举变更；详见增量 v2.10）；2026-12-21（v2.9 rule_added：**3.4 审计动作码中文释义字典 180→199**——v0.8.1 B1 三模块 19 码（Gate 1 订正 W-03，用户裁定 2026-12-21 归 B1 文档登记本轮完成）：cron-backup 5 码（backup_restore_started / backup_restore_finished / backup_restore_rolled_back / backup_snapshot_removed / backup_snapshots_expired）、monitoring 10 码（v1.5 六码 process_priority_changed / monitoring_retention_changed / notify_channel_create / update / delete / test + 补登四码 process_signal / alert_rule_create / update / delete）、panel-core 4 码（panel_update_downloaded / installed / rolled_back / auto_rolled_back）；动作码原文逐条抄录自三份 API 文档审计列（唯一来源）——**计数按实际抄录数为准**：门控报告 W-03 核对值 201（monitoring 记「8+补登 4」）与其括号清单及 api-monitoring.md v1.5 审计列实数（10 码）不符，按用户指示以实抄 19 码定 199；**前端 AUDIT_ACTION_TEXT 映射同步归 B1 前端代码阶段**；零接口/DDL/错误码/枚举变更；详见增量 v2.9）；2026-12-19（v2.8 rule_added：3.4 审计动作码中文释义字典 177→180——app-mgmt 一键部署应用目录三码 quick_deploy_app_created=部署应用 / quick_deploy_app_operated=操作已部署应用 / quick_deploy_app_removed=移除已部署应用；零接口/DDL/错误码/枚举变更；详见增量 v2.8）；2026-12-19（v2.7 rule_added：3.4 新增「错误消息语言」——响应包络 message、fields[].message 与错误载荷中的用户说明字段按请求语言输出 zh-CN / en-US，错误码与结构不变；请求语言解析：已登录按当前账号偏好 user_pref panel.lang，未登录按面板全局 panel_config.lang，回落 zh-CN；不翻日志/审计 detail/外部命令原始输出）；2026-12-09（v2.6 环境包管理增量登记：3.4 审计动作码中文释义字典 173→**177**——env-mgmt 包与扩展管理四码（env_package_install_started=开始安装包 / env_package_upgrade_started=开始升级包 / env_package_uninstall_started=开始卸载包 / env_package_task_finished=结束包操作任务，动作码权威声明见 api-env-mgmt.md v1.9 3.4）；零接口/零 DDL/零错误码/零枚举变更；v2.5 面板证书生命周期三码 170→173、v2.4 见更新记录）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-02 3.4 审计动作码字典补登 9 行（计数 237→246）与说明行同步；前端 AUDIT_ACTION_TEXT 已同步；增量 v2.12 节补登 + 更新记录 +Gate 1 订正行） |
| 输入 | **prd-account-auth.md v1.4（v2.12 增量输入：FR-27~30 / ⚠️A12 / 待对齐-2 关闭 / 待复核清单 6 项；完备性 G 5/5、T 适用 5/5、N 4/4）、d0-clarification-v081-2026-12-20.md §1.1 第 11 项 / §3 设计默认、domain-model.md v1.36（role 聚合根，迁移 048）、D1 三文档（BA/AA v1.3 / FL v1.4，⚠️A12）、ADR-044（设计默认，用户 2026-12-21 已确认）**；prd-account-auth.md v1.3（完备性检查通过：G 5/5、T 适用 5/5、N 4/4；FR-01~26，v1.3 +B5 三项小修 +FR-26 访问频次认证侧）、domain-model.md v1.0、d0-clarification-account-auth.md、d0-clarification-v0.7-iteration-2026-11-30.md（B5/E1）、api-panel-core.md v3.0/v3.2（D-P24/D-P25 限流与来源地址解析〔v3.2：可信代理键名与默认值〕；D-P23 会话时长设置） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话 + CSRF token（R-02/ADR-019）；鉴权=RBAC 两角色边界矩阵（ADR-018） |

## 1. 模块设计概述

### 1.1 业务背景及目标

账户与安全基座是斗拱面板 M1 里程碑的横切安全底座：解决「自托管运维者如何安全取得并持续管控面板访问权」的问题——初始化双入口取得控制权（ADR-017）、密码+TOTP 登录（R-01 锁定防暴力破解）、HttpOnly Cookie 会话 + CSRF 防劫持（R-02）、admin/readonly 两角色差异化授权（ADR-018）、全变更审计与 90 天保留治理（R-03/ADR-020）。**v2.0（v0.7 迭代 B5/E1 认证侧）**：账户页三项小修——新增用户时用户名即时查重（只读查询接口）、在线会话清单下发浏览器标识供悬浮查看、用户清单下发动态码绑定时间供个人安全设置页展示；认证入口纳入面板访问频次管控的更严阈值作用面（超限在登录业务之前被拒，页面呈现等待时间，不计入账户锁定）；会话来源地址与登录审计的来源地址同采 panel-core 来源地址解析口径（可信代理方可信转发头）。服务对象：面板管理员（admin）、只读观察者（readonly）、未认证访客。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 初始化引导（Web 向导 + CLI）、登录（密码+TOTP）、登录锁定、会话签发/续期/吊销/CSRF、RBAC 边界、审计记录/查询/导出/90 天清理；**v2.0：用户名可用性查询（只读，admin 专属）、会话清单/用户清单的展示字段补全（userAgent / totpConfirmedAt）**；**v2.12：角色与权限管理（角色列表与权限目录查看 / 自定义角色创建·编辑·删除 / 40 键权限目录（含 7 个保留权限；v2.13 +migration.view / migration.manage）/ 细粒度权限判定与有效权限集下发；内置 admin/readonly 不可改删；仅自定义角色；仅 admin）** |
| 本模块不做（接口边界） | ① 各业务模块审计埋点实现——只暴露进程内 `AuditService.Record` 服务契约；② 面板 HTTPS/监听/安全入口——归 panel-core；③ Web 终端 WS 端点与连接限流——归 terminal（本模块仅提供 `SessionAuthService` 供其握手调用）；**④ 角色 CRUD——v2.12 翻转为已纳入（仅自定义角色；内置 admin/readonly 不可编辑删除；不做用户角色变更接口、角色继承/优先级/拒绝规则、保留权限授予自定义角色、外部身份源）；⑤ API 访问频次管控中间件与来源地址解析——归 panel-core（v2.0，api-panel-core.md v3.2 D-P24/D-P25；本模块认证接口为其更严阈值的作用面，超限响应 RATE_LIMITED 由其统一输出，本模块不定义限流码）；⑥ 会话时长的设置页写入口——归 panel-core（POST /panel/config/update-session 写配置文件，重启生效，D-P23；策略载体与业务规则仍归本域 D-10）；⑦ 各业务模块的权限挂接实现（接口守卫按权限键、菜单权限字段、前端按钮显隐）——归各模块与 panel-core（本模块提供权限目录与判定机制，跨模块挂接清单见增量 v2.12 §D）** |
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
| D-15 | **角色模型与内置保护（v2.12，⚠️A12）**：角色 = 两个内置角色（编译期常量 admin / readonly，不占 role 表行）+ 自定义角色（role 表，id 自增、code 自动生成 `custom-<id>` 不可改、name 唯一大小写不敏感 2~32 字、description ≤128 字、permissions JSON、created_at / updated_at / created_by）；**内置角色不可编辑、不可删除**（AUTH_020 ROLE_BUILTIN_IMMUTABLE）；admin 始终全权（权限判定按通配，权限目录扩展自动包含）；readonly 固定持有 15 个查看类权限（行为与变更前完全一致）；自定义角色上限 50（AUTH_023）；panel_user +custom_role_id（INTEGER NULL，ADD COLUMN 可空外键→role.id，无表重建）；custom_role_id IS NULL → 内置角色由 panel_user.role（admin/readonly）决定；非 NULL → 自定义角色（role 列保留 readonly 占位——旧版本回退时安全降级为只读），API 角色标识为角色 code | 内置角色不可变保证 admin 永不失去全权、readonly 边界不漂移；custom_role_id 避免重建 panel_user（SQLite CHECK 不可 ALTER 且 panel_user 被多张子表外键级联引用——避免迁移期 FK 级联风险），旧版本回退安全降级；code 自动生成避免用户输入冲突与注入面 |
| D-16 | **权限目录（v2.12，⚠️A12）**：编译期常量 42 键（服务端权威下发 GET /auth/permission/list；v2.14：40→42，+security.view / security.manage；v2.13：38→40，+migration.view / migration.manage），按模块分组、每项含 code / zh / en / description / category（view 查看 / manage 管理 / sensitive 敏感）/ reserved（保留给管理员）/ implies（隐含权限，当前仅各模块 manage 蕴含同模块 view）；16 个 view 键 + 15 个 manage 键 + 9 个 sensitive 键（其中 7 个保留 + 2 个可授予 file.download / backup.restore）= 40（v2.13：+migration.view / migration.manage）；**7 个保留权限仅内置 admin**（account.user.manage / account.role.manage / account.audit.export / panel.update / site.cert_export / terminal.use / dbtools.access），不可授予自定义角色（保存校验拒绝）；保存时服务端自动补齐蕴含关系并按目录顺序规范化去重；至少 1 个权限；未知权限键拒绝；目录随面板版本演进，读取角色时忽略已移除的旧权限键（向前兼容）。**逐模块清单见增量 v2.12 §C** | 模块级查看 / 管理 + 敏感操作已覆盖细粒度诉求且挂接成本可控；保留权限防止「用户/角色管理自提权」「终端绕过一切」等越权；白名单并集 + 蕴含补齐使权限求值简单可预测 |
| D-17 | **角色 CRUD 规则（v2.12，⚠️A12）**：仅 admin（`account.role.manage` 保留权限）；创建 / 编辑 / 删除均写审计（role_created / role_updated〔detail 含 permissionsAdded / permissionsRemoved 与 name 变更前后〕/ role_deleted〔detail 含 roleCode / name / userCount=0〕），与业务变更同事务（I-05）；**角色删除前置校验使用人数 >0 → 拒绝**（AUTH_021 ROLE_IN_USE，不强制改绑）；名称重复 ROLE_NAME_TAKEN（AUTH_022）；角色不存在 ROLE_NOT_FOUND（AUTH_019）；权限字段非法（空 / 未知 / 保留）→ AUTH_012 fields.permissions；创建与编辑响应返回规范化后的角色（含补齐后的权限集合与 userCount）；角色增删改后在线用户**不强制下线**——下一次请求按新权限判定（D-18） | 显式审计与用户引用保护避免悬空角色；权限变更即时生效且无会话碎片；错误码复用既有 AUTH_ 前缀（编号接力） |
| D-18 | **权限逐请求解析与失败关闭（v2.12，⚠️A12）**：会话校验（VerifyToken）成功后按用户解析有效权限集——内置 admin → 通配（Has 恒真）；内置 readonly → 常量 17 查看键（v2.14：+security.view；v2.13：+migration.view）；自定义角色（custom_role_id 非空）→ 读取 role 表权限集合（保存时已规范化）；**角色记录缺失（异常数据）→ 失败关闭：有效权限集为空**（除自助凭证接口外一律 AUTH_008，记运行日志，不降级为只读或 admin）；有效权限集挂入 Identity（`Permissions []string` / `Has(perm)`）；Implement `Identity.Role` 为有效角色 code（内置 admin/readonly 或 custom-<id>）；`Identity.RoleName` 用于展示；菜单与登录响应使用同一解析结果；自助凭证接口（logout / password-change / totp-* / webauthn register/list/delete / recovery-codes generate/count / session/current 及公开登录入口）不要求模块权限 | 逐请求解析使权限变更下一次请求即生效、无需缓存失效；失败关闭避免角色误删造成越权；Identity 扩展保持既有鉴权链位置不变 |
| D-19 | **权限键守卫与跨模块机械挂接（v2.12，⚠️A12）**：中间件新增 `RequirePerm(perm string)`（依据 Identity.Has，失败返回 AUTH_008 并在 data.missingPermission 附缺失权限键）；既有 `RequireRole(admin, readonly)` 读守卫 → `RequirePerm(<module>.view)`、`RequireRole(admin)` 写守卫 → `RequirePerm(<module>.manage)`（原 admin 专属只读 / 下载 / 导出类 → 对应敏感权限或保留权限，逐模块映射清单见增量 v2.12 §D——**其中证书导出（含私钥）→ 保留权限 `site.cert_export`（仅内置 admin，不随 site.manage 授予自定义角色）、容器内终端与主机终端统一按保留权限 `terminal.use`：用户 2026-12-21 裁定 W-10**）；panel-core 菜单注册项 MenuItem 增 `Permission string`、MenuRegistry.Tree 按有效权限过滤（内置 admin / readonly 菜单与现状逐项一致）；前端 authStore 增 `can(permission)`（admin 通配），各业务页面原有 `role==='admin'` 写入口判定机械替换为 `can('<module>.manage')`（只读用户与内置 admin 的界面差异零变化）；WS 鉴权按保留权限（terminal.use / dbtools.access，仅 admin，行为不变；**v2.12 Gate 1 订正：主机终端与容器内终端统一按 `terminal.use` 判定**）；`RequireRole` 常量保留用于兼容但业务路由不再以角色枚举写死 | 单点规则（模块读写 ↔ 查看 / 管理）使 15 个模块的挂接可机械验证；内置角色判定结果完全不变（零回归）；保守保留权限维持既有 admin 专属安全边界 |
| D-20 | **用户角色指派与用户接口扩展（v2.12，⚠️A12）**：user/create 的 role 参数接受内置角色 code（admin / readonly）或自定义角色 code（custom-<id>）；须存在于角色表否则 AUTH_012 fields.role；user/list 条目 +roleName（内置「管理员 / 只读用户」本地化名、自定义角色名）+roleId（内置 null，自定义 role.id）；唯一管理员保护按内置 admin 计数（I-03 不变）；**不做用户角色变更接口**（改角色=删除重建，待复核）；现有用户管理无编辑接口故不新增；登录 / session/current / totp-verify / init-wizard / passkey / recovery-login 响应的 user 对象 +roleName +permissions（additive；前端据此渲染菜单外按钮与路由守卫） | 角色指派复用既有创建入口（最小接口面）；按内置 admin 计数保证系统始终保留至少一个全权内置管理员；响应 additive 不破坏既有客户端 |
| D-14 | **来源地址口径同采 panel-core（v2.0，E1）**：会话 source_ip、登录审计 detail.sourceIp 与新设备识别记录中的来源地址均取 gin `Context.ClientIP()`（既有取法不变，auth/handler.go:403），其可信代理由 panel-core 统一装配（配置文件顶层键 `trusted_proxies`——v2.2 随 api-panel-core.md v3.2 更新键名，默认 ["127.0.0.1", "::1"] 信任本机回环地址；`engine.SetTrustedProxies(列表)`，仅认 X-Forwarded-For、自右向左取首个非可信地址——api-panel-core.md D-P25）；本模块不自行解析转发头。效果：面板经反向代理/CDN 访问且已登记可信代理时，在线会话页「来源」显示真实来访地址；未登记时显示连接对端地址（此前引擎默认信任全部代理，来源地址可被来访方伪造——随 panel-core v3.0 一并收口） | v0.7 D0 E1：不能盲信可伪造的 X-Forwarded-For；来源地址用于会话异常识别（在线会话页）与登录审计，须与限流分桶同源（同一解析口径，避免「审计显示 A、限流按 B 计数」） |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| panel_user（主数据类） | TOTP 凭证（1:1 实体）、登录锁定状态（内嵌字段组）、**自定义角色引用（custom_role_id，v2.12）** | — | 无（本域为被依赖方） |
| session（主数据类） | 会话有效期策略（域级配置） | — | 无 |
| audit_log（台账报表类） | 变更内容快照（值对象）、审计保留策略（值对象） | 审计过期清理任务（每日） | 无 |
| 初始化状态（单行资源） | — | — | 无 |
| **role（自定义角色，v2.12 新增，配置型聚合）** | 权限集合（值对象，JSON 数组，42 键权限目录子集） | — | 无（被 panel_user.custom_role_id 引用） |

> **v2.12 说明**：role 聚合（配置型，无状态机；内置 admin/readonly 为编译期常量不占表行）；权限目录 40 键（v2.13：38→40，+migration.view / migration.manage；v2.12 Gate 1 订正 37→38 保留历史）为编译期常量（服务端权威下发，非枚举池条目）；有效权限集为逐请求读时解析（非领域对象）；错误码 AUTH_019~023；审计 +3 动作码。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| 全部业务域（site-mgmt/file-manager/…） | 被依赖 | OHS：`AuditService.Record`（审计四要素，R-03）；遵奉者：HTTP 域走 Cookie+CSRF 协议（R-02） |
| terminal（Web 终端） | 被依赖 | OHS：`SessionAuthService.VerifyWs`（R-18）；连接限流归 terminal |
| **db-tools（数据库工具集成，v1.2 登记）** | **被依赖** | **OHS：`SessionAuthService.VerifyWs`（gating 只读会话校验，同 I-11 判定只读不续期）——工具路径 auth_request 内部端点由 db-tools 自持（api-db-tools.md D-11 /dbtool/gate/verify），本模块不新增 HTTP 接口；readonly/无会话经 gating 拒绝（⚠️A10 工具访问 admin 专属）** |
| panel-core | 消费其 HTTP 骨架；**v2.0 被依赖** | 路由挂载/入口面归 panel-core（R-10）；会话有效期配置自持（D-10；v2.0：设置页写入口在 panel-core，载体不变）；**v2.0**：认证入口受其访问频次更严桶保护（D-13）；会话来源地址与登录审计 sourceIp 同采其来源地址解析口径（D-14）；**v2.12：权限判定被全模块消费**——全部业务模块接口守卫按权限键（模块查看 / 管理 / 敏感 / 保留）判定、panel-core 菜单注册项增权限字段并按有效权限过滤、前端按 `permissions` 控制按钮显隐（跨模块挂接清单见增量 v2.12 §D；内置 admin/readonly 行为不变） |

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
| I-17（v2.12） | 自定义角色名称全局唯一（大小写不敏感比较，2~32 字）且与内置角色名不重名 | AUTH_022 ROLE_NAME_TAKEN / AUTH_012 字段级校验 |
| I-18（v2.12） | 内置角色（admin / readonly）不可编辑、不可删除；admin 始终拥有全部权限；readonly 固定持有全部查看类权限（15 键） | 服务层前置拒绝（AUTH_020 ROLE_BUILTIN_IMMUTABLE）；判定通配 / 常量集 |
| I-19（v2.12） | 自定义角色权限集合非空、全部 ∈ 权限目录、不含保留权限，保存时自动补齐蕴含（模块 manage 蕴含模块 view）并按目录顺序规范化；自定义角色 ≤50 | 服务层校验（AUTH_012 fields.permissions / AUTH_023 ROLE_LIMIT_REACHED） |
| I-20（v2.12） | 角色被用户引用时不可删除（使用人数 >0 → 拒绝，不强制改绑）；角色记录缺失时按无权限失败关闭 | AUTH_021 ROLE_IN_USE；有效权限集解析为空（fail-closed） |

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
| GET /auth/role/list（v2.12） | 会话 | ✓ | ✗（AUTH_008——保留权限 account.role.manage） | —（GET） |
| GET /auth/permission/list（v2.12） | 会话 | ✓ | ✗（同上） | —（GET） |
| POST /auth/role/create（v2.12） | 会话 | ✓ | ✗（AUTH_008） | ✓ |
| POST /auth/role/update（v2.12） | 会话 | ✓ | ✗（同上） | ✓ |
| POST /auth/role/delete（v2.12） | 会话 | ✓ | ✗（同上） | ✓ |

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
| AUTH_012 | VALIDATION_FAILED | 参数错误 | data.fields[] 逐字段错误（R-14）；v2.12 登记：role/create 与 role/update 的 name（2~32 字/必填）、description（≤128）、permissions（非空/未知权限键/保留权限不可授予——field=permissions，message 说明原因）、roleId（必填/非法）；user/create 的 role（不存在于角色表）；data.fields[].field 指明字段 |
| AUTH_013 | TICKET_INVALID | 二次验证失败 | 二次验证凭证无效或已过期——ticket 无效/过期 |
| AUTH_014 | SELF_DELETE | 拒绝 | 不能删除当前登录账户（D-09） |
| AUTH_015 | WEBAUTHN_INVALID | 二次验证失败 | passkey 校验失败，请重试（注册/断言）——v1.3 新增（§4.6），v2.0 补入本表 |
| AUTH_016 | RECOVERY_INVALID | 登录失败 | 恢复码无效或已使用（计一次失败）——v1.3 新增，v2.0 补入本表 |
| AUTH_017 | CREDENTIAL_NOT_FOUND | 登录失败 | passkey 不存在——v1.3 新增，v2.0 补入本表 |
| AUTH_018 | WEBAUTHN_UNAVAILABLE | 登录被拒 | 当前访问地址不支持 passkey，请改用 HTTPS 域名访问——v1.3 新增，v2.0 补入本表 |
| AUTH_019 | ROLE_NOT_FOUND | 拒绝 | 角色不存在（v2.12，D-17）：data.roleId / roleCode；列表刷新后重试 |
| AUTH_020 | ROLE_BUILTIN_IMMUTABLE | 拒绝 | 内置角色（管理员 / 只读用户）不可修改或删除（v2.12，D-15）；data.roleCode |
| AUTH_021 | ROLE_IN_USE | 拒绝 | 角色仍被用户使用，不可删除（v2.12，D-17）：data.roleCode、data.userCount；须先删除或调整这些用户 |
| AUTH_022 | ROLE_NAME_TAKEN | 参数冲突 | 角色名称已存在（v2.12，I-17；大小写不敏感）；data.name |
| AUTH_023 | ROLE_LIMIT_REACHED | 参数冲突 | 自定义角色数量已达上限 50（v2.12，D-15/I-19） |
| RATE_LIMITED | （跨模块公共码，引用 panel-core） | **HTTP 429** + `Retry-After` | 访问频次超限——panel-core 全局中间件统一输出（api-panel-core.md v3.2 3.4），本模块不定义限流码；认证六接口在更严桶（data.scope="auth"），其余接口在较宽桶（scope="global"）；**不计入 R-01 锁定、不写 login_failed 审计**（请求不到达登录业务，D-13）；前端：scope=auth 由登录页页面级倒计时处理，scope=global 由拦截器全局提示（v2.0） |

**错误消息语言（v2.7，输入 d0-clarification-v080-r2-2026-12-19.md §1）**：响应包络的 `message`、校验失败载荷的 `data.fields[].message`，以及错误载荷里面向用户的说明字段（如 `data.reason`、`data.hint`），按请求语言输出简体中文（zh-CN）或英文（en-US）；`code`（符号串）、`data` 的机器字段与成功响应保持不变。**请求语言解析**（全模块共用，服务端网关处一次判定并挂在请求上下文）：已登录请求 → 当前账号的界面语言偏好（user_pref 键 `panel.lang`，合法取值 zh-CN / en-US；见 api-panel-core.md v3.7 D-P27）→ 无偏好或取值非法时取面板全局 `panel_config.lang` → 仍非法时 zh-CN；未登录请求（登录、初始化向导、公开认证接口）→ 面板全局 `panel_config.lang` → zh-CN。**不翻译**：服务端日志、审计 detail 与动作码释义（字典仍为中文）、外部命令原始输出（`nginx -t`、`mysqldump`、`pg_dump` 等的 stdout/stderr 原样透传）。**实现口径（供后端实现，非契约）**：errcode 的固定 message 按错误码持中英两份（或等价的消息表），字段校验/服务层原因句经双语消息构造，响应封装层按请求语言选字；新增或修改用户可见错误文案时必须同时提供中英两份。

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义，本次定稿）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| panel_role | admin \| readonly | 用户角色（内置角色；**v2.12 备注**：自定义角色 code `custom-<id>` 为 role 表运行期标识、不属枚举取值；用户清单/会话响应的 role 字段对内建角色为 admin/readonly、对自定义角色为其 code，同时下发 roleName 供展示） |
| panel_user_status | active \| locked | 用户状态（R-01） |
| session_status | active \| expired \| revoked | 会话展示态（派生，D-03） |
| session_end_reason | self_logout \| forced_logout \| cascade | 吊销原因（revoked_at 非空时必填） |
| audit_action | change \| security | 审计类别 |
| audit_result | success \| failure | 审计结果 |
| audit_source | web \| cli \| system | 审计来源 |
| init_status | uninitialized \| initialized | 初始化状态 |

**业务常量**（审计细粒度动作码，非枚举池条目）：`login_success / login_failed / account_locked / account_unlocked / logout / force_logout / user_created / user_deleted / password_reset / password_changed / totp_enabled / totp_disabled / init_completed / audit_exported / audit_purged / webauthn_registered / webauthn_deleted / username_changed（panel-core CLI 救援，source=cli） / second_factor_disabled（panel-core CLI disable-2fa 紧急关闭两步验证：清除动态码/passkey/恢复码，security，source=cli，v2.5 增量） / recovery_codes_generated（生成恢复码，security；v2.1 补记——service/auth/recovery.go 落码已有、此前文档漏列）`（action 列存此码，category 存 audit_action 枚举）。**v2.12 新增 3 码**：`role_created`（创建自定义角色，object_type=role，detail={roleCode, name, permissions}）/ `role_updated`（修改自定义角色，detail={roleCode, name, permissionsAdded, permissionsRemoved}）/ `role_deleted`（删除自定义角色，detail={roleCode, name, userCount}）；category 均为 change；内置角色被拒操作不记审计。

**审计动作码中文释义（跨模块汇总字典，v2.1 新增、v2.4 收齐全量、v2.5 随 panel-core 面板证书生命周期增量续登三码、v2.6 随 env-mgmt 环境包管理增量续登四码、v2.8 随 app-mgmt 一键部署应用目录增量续登三码、v2.9 随 v0.8.1 B1 三模块增量续登十九码、v2.10 随 v0.8.1 B2 三模块增量续登十三码（env-mgmt 2 / site-mgmt 4 / app-mgmt 7）、v2.11 随 v0.8.1 B3 两模块增量续登九码（file-manager 5 / site-mgmt 4）、v2.12 随 v0.8.1 B4 三模块增量续登十六码（account-auth 3 / env-mgmt 1 / firewall 12）；审计日志页「动作」列 tooltip 与筛选项标签的唯一数据源）**：action 列下发各模块动作码原值，前端按本表映射为自然语言释义；**表外码原样显示动作码、不虚构释义**（已收齐——282 码（v2.14 起）：14 份 API 文档声明的全部动作码 + 1 个仅代码声明码〔backup_run_interrupted，归 cron-backup，其 API 侧声明由批4 补登〕+ v2.5 panel-core 面板证书生命周期三码 + v2.6 env-mgmt 包与扩展管理四码 + v2.8 app-mgmt 一键部署三码 + **v2.9 v0.8.1 B1 十九码〔cron-backup 5 / monitoring 10 / panel-core 4，动作码原文逐条抄录自 api-cron-backup.md v2.4 / api-monitoring.md v1.5 / api-panel-core.md v3.8 审计列，计数以实抄为准——Gate 1 订正 W-03〕** + **v2.10 v0.8.1 B2 十三码〔env-mgmt 2 / site-mgmt 4 / app-mgmt 7，逐条抄录自 api-env-mgmt.md v1.11 / api-site-mgmt.md v3.5 / api-app-mgmt.md v1.8 审计列〕** + **v2.11 v0.8.1 B3 九码〔file-manager 5 / site-mgmt 4，逐条抄录自 api-file-manager.md v1.3 / api-site-mgmt.md v3.6 审计列〕** + **v2.12（B5 文档同步 Gate 1 订正，不升版本）续登九码（237→246）：file-manager 1（trash_cleanup_updated）+ docker-mgmt 1（image_built）+ env-mgmt 2（env_major_upgrade_started / env_purge_uninstall_started）+ k8s-mgmt 5（k8s_config_save / k8s_config_clear / k8s_scale / k8s_restart / k8s_pod_delete），逐条抄录自 api-file-manager.md v1.4 / api-docker-mgmt.md v1.4 / api-env-mgmt.md v1.13 / api-k8s-mgmt.md v1.0 审计列**；**v2.13 随 migration 模块首次登记续登十三码（246→259：migration_apply_started / migration_apply_finished / migration_rollback_started / migration_rollback_finished / migration_switch_started / migration_switch_finished / migration_switch_rollback_started / migration_switch_rollback_finished / migration_cleanup_started / migration_cleanup_finished / migration_cleanup_restore_started / migration_cleanup_restore_finished / migration_snapshots_pruned，逐条抄录自 api-migration.md v1.0 §3.4 审计动作码表）**；**v2.14 随 server-security 模块首次登记续登二十三码（259→282：sshd_config_updated / ssh_key_added / ssh_key_deleted / ssh_key_permission_fixed / fail2ban_jail_updated / fail2ban_service_changed / fail2ban_ban_removed / system_user_created / system_user_deleted / system_user_locked / system_user_unlocked / system_user_password_reset / system_group_created / system_group_deleted / system_group_member_added / system_group_member_removed / sudo_grant_created / sudo_grant_updated / sudo_grant_deleted / security_check_fixed / security_update_index_refreshed / security_task_created / security_task_finished，逐条抄录自 server-security-api.md v1.0 §3.4 审计动作码表）**；后续新增动作码时同步本表；登记口径=码、释义、所属模块三列，所属模块为纯模块名）。**前端同步交接（Gate 1 订正 W-03）**：前端常量 AUDIT_ACTION_TEXT（PageSpec 术语 auditActionLabel，frontend/src/types/enums.ts）随本表增至 221 的映射同步**归 B3 前端代码阶段**（本文档只登记字典，不改前端）；**B5 Gate 1 订正（W-02）**：上述九码的 AUDIT_ACTION_TEXT 映射已随 B5 代码订正批同步（237→246）。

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
| account-auth | role_created | 新建自定义角色 |
| account-auth | role_deleted | 删除自定义角色 |
| account-auth | role_updated | 修改自定义角色 |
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
| panel-core | panel_update_auto_rolled_back | 自动回滚面板更新 |
| panel-core | panel_update_downloaded | 下载面板更新包 |
| panel-core | panel_update_installed | 安装面板更新 |
| panel-core | panel_update_rolled_back | 回退面板版本 |
| db-tools | dbt_credential_refreshed | 同步数据库连接信息 |
| db-tools | dbt_credential_rotated | 更换工具访问密码 |
| db-tools | dbt_install_started | 开始安装数据库工具 |
| db-tools | dbt_task_finished | 结束数据库工具任务 |
| db-tools | dbt_tool_accessed | 打开数据库工具 |
| db-tools | dbt_uninstall_started | 开始卸载数据库工具 |
| db-tools | dbt_upgrade_started | 开始升级数据库工具 |
| site-mgmt | cert_deleted | 删除站点证书 |
| site-mgmt | cert_deployed | 部署证书到站点 |
| site-mgmt | cert_exported | 导出站点证书 |
| site-mgmt | cert_manual_renewed | 手动续期站点证书 |
| site-mgmt | cert_renewal_retried | 重试续期站点证书 |
| site-mgmt | cert_renewed | 自动续期站点证书 |
| site-mgmt | cert_replaced | 替换导入的证书 |
| site-mgmt | cert_requested | 申请站点证书 |
| site-mgmt | cert_undeployed | 撤销站点证书部署 |
| site-mgmt | dns_credential_created | 新增 DNS 凭证 |
| site-mgmt | dns_credential_deleted | 删除 DNS 凭证 |
| site-mgmt | nginx_reloaded | 重载 nginx 配置 |
| site-mgmt | php_pool_created | 新建 PHP-FPM pool |
| site-mgmt | php_pool_deleted | 删除 PHP-FPM pool |
| site-mgmt | php_pool_updated | 修改 PHP-FPM pool |
| site-mgmt | proxy_updated | 修改反向代理设置 |
| site-mgmt | site_config_migrated | 迁移站点配置到已加载目录 |
| site-mgmt | site_created | 新建站点 |
| site-mgmt | site_deleted | 删除站点 |
| site-mgmt | site_disabled | 停用站点 |
| site-mgmt | site_enabled | 启用站点 |
| site-mgmt | site_managed | 重新管理站点 |
| site-mgmt | site_ocsp_updated | 修改 OCSP 装订设置 |
| site-mgmt | site_php_switched | 切换站点 PHP 版本 |
| site-mgmt | site_security_headers_updated | 修改安全响应头 |
| site-mgmt | site_source_saved | 保存站点配置文件 |
| site-mgmt | site_tls_updated | 修改站点 TLS 设置 |
| site-mgmt | site_unmanaged | 移出站点管理 |
| site-mgmt | site_updated | 修改站点 |
| cron-backup | backup_artifact_downloaded | 下载备份文件 |
| cron-backup | backup_job_created | 新建备份任务 |
| cron-backup | backup_job_deleted | 删除备份任务 |
| cron-backup | backup_job_disabled | 停用备份任务 |
| cron-backup | backup_job_enabled | 启用备份任务 |
| cron-backup | backup_job_updated | 修改备份任务 |
| cron-backup | backup_restore_finished | 结束备份还原 |
| cron-backup | backup_restore_rolled_back | 回退到还原前 |
| cron-backup | backup_restore_started | 发起备份还原 |
| cron-backup | backup_rotated | 清理过期备份 |
| cron-backup | backup_run_interrupted | 标记备份任务中断 |
| cron-backup | backup_run_triggered | 手动执行备份 |
| cron-backup | backup_snapshot_removed | 删除恢复前快照 |
| cron-backup | backup_snapshots_expired | 清理到期的恢复前快照 |
| cron-backup | cron_job_created | 新建计划任务 |
| cron-backup | cron_job_deleted | 删除计划任务 |
| cron-backup | cron_job_triggered | 立即执行计划任务 |
| cron-backup | cron_job_updated | 修改计划任务 |
| monitoring | alert_rule_create | 新建告警规则 |
| monitoring | alert_rule_delete | 删除告警规则 |
| monitoring | alert_rule_update | 修改告警规则 |
| monitoring | monitoring_retention_changed | 修改监控历史保留天数 |
| monitoring | notify_channel_create | 新建通知渠道 |
| monitoring | notify_channel_delete | 删除通知渠道 |
| monitoring | notify_channel_test | 测试通知渠道 |
| monitoring | notify_channel_update | 修改通知渠道 |
| monitoring | process_priority_changed | 调整进程优先级 |
| monitoring | process_signal | 结束进程 |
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
| file-manager | file_version_restored | 恢复文件历史版本 |
| file-manager | file_version_setting_updated | 修改文件版本设置 |
| file-manager | path_scope_updated | 修改路径边界设置 |
| file-manager | quota_created | 新建磁盘配额 |
| file-manager | quota_deleted | 删除磁盘配额 |
| file-manager | quota_updated | 修改磁盘配额 |
| file-manager | trash_cleanup_updated | 修改回收站清理设置 |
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
| env-mgmt | env_major_upgrade_started | 开始环境大版本升级 |
| env-mgmt | env_package_exported | 导出包清单 |
| env-mgmt | env_package_install_started | 开始安装包 |
| env-mgmt | env_package_task_finished | 结束包操作任务 |
| env-mgmt | env_package_uninstall_started | 开始卸载包 |
| env-mgmt | env_package_upgrade_started | 开始升级包 |
| env-mgmt | env_php_version_install_started | 开始安装 PHP 版本 |
| env-mgmt | env_php_version_uninstall_started | 开始卸载 PHP 版本 |
| env-mgmt | env_purge_uninstall_started | 开始卸载并删除环境数据 |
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
| app-mgmt | deploy_template_created | 新建自定义部署模板 |
| app-mgmt | deploy_template_deleted | 删除自定义部署模板 |
| app-mgmt | deploy_template_updated | 修改自定义部署模板 |
| app-mgmt | quick_deploy_app_backed_up | 备份已部署应用 |
| app-mgmt | quick_deploy_app_backup_deleted | 删除应用备份 |
| app-mgmt | quick_deploy_app_created | 部署应用 |
| app-mgmt | quick_deploy_app_operated | 操作已部署应用 |
| app-mgmt | quick_deploy_app_removed | 移除已部署应用 |
| app-mgmt | quick_deploy_app_updated | 修改已部署应用配置 |
| app-mgmt | quick_deploy_app_upgraded | 升级已部署应用 |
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
| docker-mgmt | image_built | 构建镜像 |
| docker-mgmt | image_deleted | 删除镜像 |
| docker-mgmt | image_pulled | 拉取镜像 |
| docker-mgmt | network_created | 新建容器网络 |
| docker-mgmt | network_deleted | 删除容器网络 |
| docker-mgmt | volume_created | 新建数据卷 |
| docker-mgmt | volume_deleted | 删除数据卷 |
| firewall | firewall_address_rule_created | 添加名单条目 |
| firewall | firewall_address_rule_deleted | 删除名单条目 |
| firewall | firewall_app_rule_created | 添加应用配置规则 |
| firewall | firewall_app_rule_deleted | 删除应用配置规则 |
| firewall | firewall_forward_rule_created | 添加端口转发规则 |
| firewall | firewall_forward_rule_deleted | 删除端口转发规则 |
| firewall | firewall_geo_rule_created | 添加地区封禁 |
| firewall | firewall_geo_rule_deleted | 删除地区封禁 |
| firewall | firewall_icmp_rule_created | 添加 ICMP 阻断 |
| firewall | firewall_icmp_rule_deleted | 删除 ICMP 阻断 |
| firewall | firewall_masquerade_disabled | 关闭地址伪装 |
| firewall | firewall_masquerade_enabled | 开启地址伪装 |
| firewall | firewall_outbound_rule_created | 添加出站规则 |
| firewall | firewall_outbound_rule_deleted | 删除出站规则 |
| firewall | firewall_rule_created | 添加端口规则 |
| firewall | firewall_rule_deleted | 删除端口规则 |
| firewall | firewall_service_rule_created | 添加服务规则 |
| firewall | firewall_service_rule_deleted | 删除服务规则 |
| firewall | firewall_zone_default_changed | 切换默认区域 |
| firewall | firewall_zone_interface_changed | 调整网卡所属区域 |
| k8s-mgmt | k8s_config_clear | 清除 Kubernetes 配置 |
| k8s-mgmt | k8s_config_save | 保存 Kubernetes 配置 |
| k8s-mgmt | k8s_pod_delete | 删除 Pod |
| k8s-mgmt | k8s_restart | 重启工作负载 |
| k8s-mgmt | k8s_scale | 调整副本数 |
| migration | migration_apply_started | 开始迁移 |
| migration | migration_apply_finished | 迁移任务结束 |
| migration | migration_rollback_started | 开始迁移回滚 |
| migration | migration_rollback_finished | 迁移回滚结束 |
| migration | migration_switch_started | 开始标准版切换 |
| migration | migration_switch_finished | 标准版切换结束 |
| migration | migration_switch_rollback_started | 开始标准版切换回滚 |
| migration | migration_switch_rollback_finished | 标准版切换回滚结束 |
| migration | migration_cleanup_started | 开始清理宝塔残留 |
| migration | migration_cleanup_finished | 清理宝塔残留结束 |
| migration | migration_cleanup_restore_started | 开始恢复宝塔残留 |
| migration | migration_cleanup_restore_finished | 恢复宝塔残留结束 |
| migration | migration_snapshots_pruned | 清理旧迁移快照 |
| server-security | sshd_config_updated | 保存 SSH 配置 |
| server-security | ssh_key_added | 添加 SSH 公钥 |
| server-security | ssh_key_deleted | 删除 SSH 公钥 |
| server-security | ssh_key_permission_fixed | 修正 SSH 公钥权限 |
| server-security | fail2ban_jail_updated | 保存 fail2ban sshd jail 参数 |
| server-security | fail2ban_service_changed | fail2ban 服务操作 |
| server-security | fail2ban_ban_removed | 解封 fail2ban 封禁 IP |
| server-security | system_user_created | 创建系统用户 |
| server-security | system_user_deleted | 删除系统用户 |
| server-security | system_user_locked | 锁定系统用户 |
| server-security | system_user_unlocked | 解锁系统用户 |
| server-security | system_user_password_reset | 重置系统用户密码 |
| server-security | system_group_created | 创建系统用户组 |
| server-security | system_group_deleted | 删除系统用户组 |
| server-security | system_group_member_added | 添加系统用户组成员 |
| server-security | system_group_member_removed | 移除系统用户组成员 |
| server-security | sudo_grant_created | 新建 sudo 授权 |
| server-security | sudo_grant_updated | 更新 sudo 授权 |
| server-security | sudo_grant_deleted | 删除 sudo 授权 |
| server-security | security_check_fixed | 一键修复安全巡检项 |
| server-security | security_update_index_refreshed | 刷新软件源索引 |
| server-security | security_task_created | 创建安全变更任务 |
| server-security | security_task_finished | 安全变更任务结束 |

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
| role | TEXT | NOT NULL CHECK(in admin,readonly) | panel_role；**v2.12 语义**：custom_role_id IS NULL 时为内置角色（admin/readonly 决定有效角色）；custom_role_id 非 NULL 时保留 `readonly` 占位（自定义角色用户——回退旧版本安全降级为只读；有效角色取 role 表 code custom-<id>） |
| status | TEXT | NOT NULL DEFAULT 'active' CHECK(in active,locked) | panel_user_status |
| fail_count | INTEGER | NOT NULL DEFAULT 0 | 连续失败计数（R-01，内嵌锁定状态） |
| locked_until | DATETIME | NULL | 锁定截止；NULL=未锁定 |
| created_at / updated_at | DATETIME | NOT NULL | ISO-8601 UTC |
| custom_role_id | INTEGER | NULL REFERENCES role(id) | **v2.12（迁移 048 ADD COLUMN 可空外键，无表重建）**：NULL=内置角色；非 NULL=自定义角色。唯一管理员保护按内置 admin（role='admin' 且 custom_role_id IS NULL）计数；角色删除前按本列计数使用人数 |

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

- **POST /auth/user/create**：req `{username, password, role}`；校验：I-10 全部字段（R-14）、**v2.12：role 为内置角色 code（admin/readonly）或自定义角色 code（custom-<id>），须存在于角色表否则 AUTH_012 fields.role**、I-06 唯一性；响应 data=`{id, username, role, roleName, createdAt}`（role=角色 code；roleName=内置角色本地化名或自定义角色名——v2.12 additive）；审计：user_created（change，detail 含 role code）。
- **POST /auth/user/delete**：req `{userId}`；校验：目标存在、≠当前登录者（AUTH_014）、若目标为 admin 且系统仅剩 1 个 admin → AUTH_010（I-03）；成功级联吊销其全部 session（end_reason=cascade）；审计：user_deleted（change）。
- **POST /auth/user/reset-password**：req `{userId, newPassword}`；校验：长度 ≥8（A10）；成功 → 吊销该用户全部会话（cascade）；审计：password_reset（security）。
- **POST /auth/user/password-change**：req `{oldPassword, newPassword}`；校验：旧密码常量时间比对、新密码 ≥8；成功 → 吊销本人**其他**会话（cascade，保留当前）；审计：password_changed（security）。
- **POST /auth/user/totp-setup**：无 req；生成新 secret（覆盖未激活旧值）→ data=`{otpauthUri, secret}`（仅此一次下发，I-09）；审计无（未生效）。
- **POST /auth/user/totp-enable**：req `{code}`；校验 TotpVerifier；成功 enabled=1、confirmed_at=now；审计：totp_enabled（security）。
- **POST /auth/user/totp-disable**：req `{password}`；校验密码比对；成功删除行；审计：totp_disabled（security）。
- **GET /auth/user/list**：无分页（用户量极小）；data=`items[{id, username, role, status, totpEnabled, totpConfirmedAt, lockedUntil, createdAt, roleName, roleId}]`（**v2.0：+totpConfirmedAt: string|null**——首次动态码验证通过时间 RFC3339，未启用或无行为 null，D-12；个人安全设置页「绑定时间」与用户管理页同一数据源；**v2.12：+roleName: string（展示名：管理员 / 只读用户 或自定义角色名）、+roleId: number|null（自定义角色 role.id；内置角色 null）**）。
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

- **POST /auth/session/login**：req `{username, password, code?}`——code 字段废弃（两步式 D-02，不接受同请求动态码）；校验顺序：I-01 已初始化 → I-04 用户存在且 active → I-08 未锁定（锁定返回 AUTH_004+remainingSeconds，不计失败）→ 密码比对（错误：fail_count+1，达 5 次落 locked_until=now+15min 并审计 account_locked，返回 AUTH_005）→ 启用 TOTP：签发 ticket 返回 AUTH_007 `{loginTicket}`；未启用：直接签发会话。成功响应：Set-Cookie dg_session + data=`{csrfToken, user:{id, username, role, roleName, permissions}}`（**v2.12（Gate 1 订正 W-13）：user 对象 +roleName +permissions——`role` 为有效角色 code（admin / readonly / custom-<id>）；`roleName` 为展示名；`permissions` 为规范化后的有效权限键数组：内置 admin = 全部 38 键、内置 readonly = 15 个查看键、自定义角色 = 补齐蕴含后的角色权限集合**）；审计：login_success / login_failed（security，source=web）。
- **POST /auth/session/totp-verify**：req `{loginTicket, code}`；校验：ticket 存在未用过未过期（AUTH_013）→ 动态码验证（错误：AUTH_006，计一次失败入 R-01 计数）→ 吊销 ticket → 签发会话（响应同 login 成功）；审计：login_success（含 totp 标记）。
- **GET /auth/session/current**：data=`{authenticated:true, user:{id, username, role, roleName, permissions}, csrfToken}`（**v2.12（Gate 1 订正 W-13）：user 形状与登录成功响应同源——admin 38 键全集 / readonly 15 查看键 / 自定义角色权限集合**）；未登录返回 AUTH_001（非错误流，前端首屏探测）。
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
- **POST /auth/init/wizard**：req `{username, password, totpSecret?, totpCode?}`（TOTP 可选一步完成：前端先本地或经 setup 类流程取得 secret——简化：向导含可选 TOTP 时，req 直接带 `totpSecret+code`，服务端验证后一并落库）；校验：I-10/A10、I-02 仲裁；成功：Set-Cookie（直接登录）+ data=`{csrfToken, user}`（等同登录成功响应；**v2.12：user 形状同登录成功响应 `{id, username, role, roleName, permissions}`**）；已初始化返回 AUTH_009；审计：init_completed（security，source=web）。

**CLI 入口（非 HTTP）——服务方法规格**：

```
AuthService.InitViaCLI(ctx, username, password, totpOpt) error
约束：与向导共用同一 init_state 事务仲裁（I-02）；输出人类可读结果到 stdout；
审计 source=cli；已初始化时打印拒绝信息并退出码非 0（AUTH_009 语义）
```

#### 4.4.5 领域事件与集成

仓储契约：`InitStateRepository { Get, TryClaim(tx) bool }`。

### 4.5 role（自定义角色，配置型聚合，v2.12 新增）

#### 4.5.1 领域模型

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（API roleId；内置角色无 id=null） |
| code | TEXT | NOT NULL UNIQUE | 角色标识：自定义角色自动生成 `custom-<id>`，创建后不可改；内置角色 code 为编译期常量 admin / readonly（不占表行） |
| name | TEXT | NOT NULL UNIQUE COLLATE NOCASE | 角色名称（2~32 字符，大小写不敏感唯一，不得与内置角色名重名） |
| description | TEXT | NOT NULL DEFAULT '' | 说明（≤128 字符） |
| permissions | TEXT | NOT NULL DEFAULT '[]' | 权限集合 JSON 数组（42 键权限目录子集，保存时补齐蕴含并按目录序规范化） |
| created_by | TEXT | NOT NULL | 创建者用户名（冗余快照） |
| created_at / updated_at | DATETIME | NOT NULL | 创建 / 最近更新时间（角色名 / 说明 / 权限变更均推进） |

- 不变量：I-17 名称唯一；I-18 内置不可改删；I-19 权限集合合法（非空 / ∈ 目录 / 无保留 / 补齐蕴含）且角色 ≤50；I-20 被引用不可删、记录缺失失败关闭。
- 领域服务：RoleValidator（名称 / 说明 / 权限目录校验与蕴含补齐）、PermissionCatalog（编译期 42 键目录与有效权限集解析）、RoleUsageCounter（使用人数统计）。

#### 4.5.2 状态模型

无状态机（配置型聚合）：角色存在 / 删除（物理删除，前置无用户引用）；编辑为字段更新。辨析见 prd-account-auth.md 第六部分。

#### 4.5.3 子流程设计

无。

#### 4.5.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /auth/role/list | GET | admin | 角色列表（内置 + 自定义 + 使用人数） |
| /auth/permission/list | GET | admin | 权限目录（42 键，按模块分组） |
| /auth/role/create | POST | admin+CSRF | 创建自定义角色 |
| /auth/role/update | POST | admin+CSRF | 编辑自定义角色（名称 / 说明 / 权限） |
| /auth/role/delete | POST | admin+CSRF | 删除自定义角色（内置不可删、有用户引用拒绝） |

接口详情见增量 v2.12 §B；权限模型与跨模块挂接见增量 v2.12 §C / §D。

#### 4.5.5 领域事件与集成

无 MQ。仓储契约：`RoleRepository { List, GetByID, GetByCode, Create(tx), Update(tx), Delete(tx), CountUsers(tx, roleID) }`；关联域调用：无出站（权限判定结果被全模块消费见 §D）。

## 5. 模块清单汇总

### 5.1 对外服务清单（进程内 OHS/内部服务）

| 服务方法 | 消费方 | 契约要点 |
|---------|--------|---------|
| AuditService.Record(entry) | 全部业务模块 | R-03 四要素；同事务；见 4.3.4 |
| 权限判定与有效权限集（v2.12 新增，进程内中间件/读契约） | 全部业务模块 + panel-core 菜单注册表 | 逐请求解析有效权限集（admin 通配 / readonly 17 查看键 / 自定义角色权限集合；角色缺失失败关闭）；`RequirePerm(perm)` 守卫按权限键判定（AUTH_008 附缺失权限键）；菜单按查看权限过滤；`Identity{UserID, Username, Role, RoleName, Permissions}`；跨模块挂接清单见增量 v2.12 §D |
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
| 11 | INSERT INTO role(code, name, description, permissions, created_at, updated_at, created_by) VALUES(...) | 自定义角色创建（v2.12；**事务内先取序列生成 code=custom-<id> 再 INSERT（单一口径，code NOT NULL UNIQUE）**；同事务写 role_created 审计） |
| 12 | SELECT * FROM role ORDER BY id / SELECT * FROM role WHERE code=? / WHERE id=? | 角色列表 / 解析 / 编辑删除寻址（v2.12；内置角色不查表） |
| 13 | UPDATE role SET name=?, description=?, permissions=?, updated_at=? WHERE id=? | 自定义角色编辑（v2.12；同事务写 role_updated 审计） |
| 14 | SELECT COUNT(*) FROM panel_user WHERE custom_role_id=? / SELECT COUNT(*) FROM panel_user WHERE role='admin' AND custom_role_id IS NULL | 角色使用人数校验（I-20）/ 唯一管理员保护计数（v2.12 口径明示） |
| 15 | DELETE FROM role WHERE id=? | 自定义角色删除（v2.12；前置使用人数=0，同事务写 role_deleted 审计） |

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

-- v2.12（迁移 048_account_auth_roles.sql）：自定义角色表 + panel_user 自定义角色引用列（ADD COLUMN 型，无表重建；role 表纯建表无种子行）
CREATE TABLE IF NOT EXISTS role (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  code        TEXT    NOT NULL UNIQUE,
  name        TEXT    NOT NULL UNIQUE COLLATE NOCASE,
  description TEXT    NOT NULL DEFAULT '',
  permissions TEXT    NOT NULL DEFAULT '[]',
  created_by  TEXT    NOT NULL,
  created_at  DATETIME NOT NULL,
  updated_at  DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_role_code ON role(code);
ALTER TABLE panel_user ADD COLUMN custom_role_id INTEGER REFERENCES role(id);
CREATE INDEX IF NOT EXISTS idx_panel_user_custom_role ON panel_user(custom_role_id);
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
| v2.8 | 2026-12-19 | rule_added | 3.4 审计动作码中文释义字典 177→180（+3）：app-mgmt 一键部署应用目录三码（quick_deploy_app_created=部署应用 / quick_deploy_app_operated=操作已部署应用 / quick_deploy_app_removed=移除已部署应用）；零接口 / 零 DDL / 零错误码 / 零枚举变更；详见增量 v2.8 | 3.4/6.1 |
| v2.9 | 2026-12-21 | rule_added | **3.4 审计动作码中文释义字典 180→199（+19，实抄）**——v0.8.1 B1 三模块 19 码（Gate 1 订正 W-03，用户裁定 2026-12-21 归 B1 文档登记本轮完成）：cron-backup 5 码（backup_restore_started / backup_restore_finished / backup_restore_rolled_back / backup_snapshot_removed / backup_snapshots_expired）、monitoring 10 码（v1.5 六码 process_priority_changed / monitoring_retention_changed / notify_channel_create / update / delete / test + 补登四码 process_signal / alert_rule_create / update / delete）、panel-core 4 码（panel_update_downloaded / installed / rolled_back / auto_rolled_back）；动作码原文逐条抄录自三份 API 文档审计列（唯一来源）；monitoring 计数按实抄 19 码定 199；零接口 / 零 DDL / 零错误码 / 零枚举变更；详见增量 v2.9 | 3.4/6.1 |
| v2.10 | 2026-12-21 | rule_added | v0.8.1 B2 三模块审计动作码登记（输入 api-env-mgmt.md v1.11、api-site-mgmt.md v3.5、api-app-mgmt.md v1.8 审计列——唯一来源逐条抄录）：**3.4 审计动作码中文释义字典 199→212（+13）**——env-mgmt 2 码（env_php_version_install_started / env_php_version_uninstall_started）、site-mgmt 4 码（php_pool_created / php_pool_updated / php_pool_deleted / site_php_switched）、app-mgmt 7 码（deploy_template_created / updated / deleted、quick_deploy_app_updated / upgraded / backed_up / backup_deleted）；释义说人话、所属模块=纯模块名、按既有模块分组内字典序插入；零接口 / 零 DDL / 零错误码 / 零枚举变更；前端 AUDIT_ACTION_TEXT 同步归 B2 前端代码阶段（沿用 B1 交接） | 3.4/6.1 |
| v2.11 | 2026-12-21 | rule_added | v0.8.1 B3 两模块审计动作码登记（输入 api-file-manager.md v1.3、api-site-mgmt.md v3.6 审计列——唯一来源逐条抄录）：**3.4 审计动作码中文释义字典 212→221（+9）**——file-manager 5 码（file_version_restored / file_version_setting_updated / quota_created / quota_deleted / quota_updated）、site-mgmt 4 码（cert_exported〔category=security，object_type=certificate〕/ site_config_migrated / site_ocsp_updated / site_tls_updated）；释义说人话、所属模块=纯模块名、按既有模块分组内字典序插入；零接口 / 零 DDL / 零错误码 / 零枚举变更；前端 AUDIT_ACTION_TEXT 同步归 B3 前端代码阶段（沿用 B1/B2 交接） | 3.4/6.1 |
| v2.11（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed（文档口径订正） | Gate 1 订正落实（05-reports/gate1-v081-B3-2026-12-20.md，用户裁定 2026-12-21）：**W-06**——增量 v2.11 场景说明 file_version_restored 的 object_type=file 订正为 object_type=file_entry（与 api-file-manager.md 3.4 业务常量一致）；字典行与计数不变（仍 221） | 增量 v2.11 |
| v2.12 | 2026-12-21 | interface_added×5 + interface_changed（additive）+ table_added / field_added + rule_added×6 | v0.8.1 B4 角色与权限管理增量轮（prd-account-auth.md v1.4 FR-27~30 / ⚠️A12；d0-clarification-v081-2026-12-20.md §1.1 第 11 项；**原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-044，原条目文字保留〕**）：①interface_added×5——GET /auth/role/list、GET /auth/permission/list、POST /auth/role/create、POST /auth/role/update、POST /auth/role/delete（全部 admin；写 +CSRF）；接口 29→34；②interface_changed（additive）——登录/会话类 user 对象 +roleName +permissions；user/list +roleName +roleId；user/create 角色参数支持自定义角色 code；③table_added——role（迁移 048 纯建表；code UNIQUE、name UNIQUE COLLATE NOCASE、permissions JSON、created_by/at/updated_at）；④field_added——panel_user +custom_role_id（INTEGER NULL REFERENCES role(id)，迁移 048 ADD COLUMN，无表重建）；⑤错误码 +AUTH_019~023（ROLE_NOT_FOUND / ROLE_BUILTIN_IMMUTABLE / ROLE_IN_USE / ROLE_NAME_TAKEN / ROLE_LIMIT_REACHED；本模块 18→23）；AUTH_012 登记角色字段级校验；⑥审计 +3 动作码（role_created / role_updated / role_deleted）+ 跨模块字典 221→237（+16：account-auth 3 / env-mgmt 1 / firewall 12）；⑦rule_added D-15~D-20（角色模型与内置保护 / 权限目录 38 键与保留权限（含保留权限 site.cert_export） / 角色 CRUD 规则 / 权限逐请求解析与失败关闭 / 权限键守卫与跨模块机械挂接 / 用户角色指派）；⑧枚举 panel_role 备注修订（自定义角色 code 非枚举值）；§2.2 +I-17~I-20；§4.5 role 聚合；§5.1 +权限判定 OHS；§5.2 +SQL#11~15；§5.3 +DDL；§3.3 矩阵 +5 行；关闭 prd 待对齐-2（权限目录与挂接清单） | 1.2~1.5 / 2.2 / 3.1~3.4 / 4.1.1 / 4.1.4 / 4.5（新）/ 5.1~5.3 / 6.1 / 增量 v2.12 |
| v2.12（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_changed（审计动作码字典补登） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21，W-02）**：3.4 审计动作码中文释义主表补登 9 行（计数 237→246）——file-manager `trash_cleanup_updated`（修改回收站清理设置）/ docker-mgmt `image_built`（构建镜像）/ env-mgmt `env_major_upgrade_started`（开始环境大版本升级）、`env_purge_uninstall_started`（开始卸载并删除环境数据）/ k8s-mgmt `k8s_config_save`（保存 Kubernetes 配置）、`k8s_config_clear`（清除 Kubernetes 配置）、`k8s_scale`（调整副本数）、`k8s_restart`（重启工作负载）、`k8s_pod_delete`（删除 Pod）；说明行计数与来源同步；前端 `frontend/src/types/enums.ts` AUDIT_ACTION_TEXT 已同步（B5 代码订正批）；零接口 / 零错误码 / 零 DDL / 零枚举变更 | 3.4 / 增量 v2.12 / 头部 |
| v2.12（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed（权限边界/目录计数/文档口径订正）+ 设计默认确认 | Gate 1 订正落实（05-reports/gate1-v081-B4-2026-12-20.md，用户裁定 2026-12-21）：**W-10（用户裁定：两项都保持仅管理员）**——证书导出（含私钥）新增保留权限键 `site.cert_export`（category=sensitive、reserved=true、implies=site.view；权限目录 37→38 键、保留权限 6→7），仅内置 admin 持有、自定义角色不可获授（§D site-mgmt 行由 site.manage 改 site.cert_export）；容器内终端与主机终端统一按保留权限 `terminal.use` 判定（§D docker-mgmt 行由 docker.manage 改 terminal.use，WS 鉴权同口径；docker.manage 权限描述去「含容器内终端」）；D-16 / D-19 / §C 目录表与计数 / §D 全表同步；**W-12**——6.1 变更记录删除空行并补 v2.8 / v2.9 两行；**W-13**——4.2.4 登录 / 当前会话响应 user 形状更新为 `{id, username, role, roleName, permissions}`（admin 38 键全集 / readonly 15 查看键 / 自定义角色权限集合），init/wizard 同口径；**I-02**——SQL#11 与 role/create 统一为「事务内先取序列生成 code 再 INSERT」；**I-07**——§D 跨模块落地义务写明 B4 代码阶段清单含 15 个模块（含 k8s-mgmt，按同一映射规则）；**设计默认确认**——状态行 / 最后更新 / 增量节注 / 变更记录同步为「用户 2026-12-21 已确认」（ADR-044）；接口 / 错误码 / 迁移语义零变更 | 1.2 / 1.3（D-16/D-19）/ 1.4 / 4.2.4 / 4.5 / 6.1 / 增量 v2.12 |
| v2.13 | 2026-12-25 | rule_added（权限目录与审计字典登记） | migration 跨模块契约登记（B.2-8，Gate 1 W-05 用户拍板，api-migration.md v1.0 §3.3 / §3.4 / §4.5）：权限目录 38→40 键（+`migration.view`〔view，非保留〕 / `migration.manage`〔manage，蕴含 migration.view，非保留〕；view 15→16、manage 14→15；readonly 15→16 查看键）；审计动作码字典 246→259（+migration 13 码）；§C 表 / 计数 / §D 挂接清单 / §E 与 3.4 主表同步；零 HTTP / DDL / 错误码 / 枚举变更；详见增量 v2.13 | §C / §D / §E / 3.4 / 6.1 |
| v2.14 | 2026-12-26 | rule_added（权限目录与审计字典登记） | server-security 跨模块契约登记（B.1，Gate 1 WARN 自动修复轮，server-security-api.md v1.0 §3.3 / §3.4 / §3.6）：权限目录 40→42 键（+`security.view`〔view，非保留〕/ `security.manage`〔manage，蕴含 security.view，非保留〕；view 16→17、manage 15→16、sensitive 9 不变；内置 readonly 16→17 查看键）；审计动作码字典 259→282（+server-security 23 码）；零新 HTTP 接口 / 零 DDL / 零错误码 / 零枚举；6.1 +v2.14 行；§C / §D / §3.4 主表同步；详见增量 v2.14 | 3.4 / 4.1（§C/§D/§E）/ 6.1 |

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

## 增量 v2.9（2026-12-21）：审计动作码字典 180→199（v0.8.1 B1 三模块，Gate 1 订正 W-03）

> 依据 05-reports/gate1-v081-B1-2026-12-20.md W-03 与用户裁定（2026-12-21：文档登记在本轮订正完成；**前端 AUDIT_ACTION_TEXT 映射同步归 B1 前端代码阶段**）。动作码原文与审计 detail 结构以三份 API 文档审计列为**唯一来源**逐条抄录：api-cron-backup.md v2.4（3.4 业务常量「v2.4 审计动作码 +5」）、api-monitoring.md v1.5（3.4 审计动作码行：v1.5 六码 + 补登四码）、api-panel-core.md v3.8（3.4 业务常量「v3.8 新增动作码」四码）。本节是权威增量；**零接口 / 零 DDL / 零错误码 / 零枚举变更**；3.4 审计动作码中文释义字典 180→199（**实抄 19 行**——门控报告 W-03 的核对值 201 系把 monitoring 记作「8+补登 4」，与其括号清单及 api-monitoring.md 审计列实数 10 码不符；按用户指示「以实际抄录数为准」定 199），新增行按既有字典序插入所属模块分组：

| 所属模块 | 动作码 | 中文释义 |
|---------|--------|---------|
| cron-backup | backup_restore_started | 发起备份还原 |
| cron-backup | backup_restore_finished | 结束备份还原 |
| cron-backup | backup_restore_rolled_back | 回退到还原前 |
| cron-backup | backup_snapshot_removed | 删除恢复前快照 |
| cron-backup | backup_snapshots_expired | 清理到期的恢复前快照 |
| monitoring | process_priority_changed | 调整进程优先级 |
| monitoring | monitoring_retention_changed | 修改监控历史保留天数 |
| monitoring | notify_channel_create | 新建通知渠道 |
| monitoring | notify_channel_update | 修改通知渠道 |
| monitoring | notify_channel_delete | 删除通知渠道 |
| monitoring | notify_channel_test | 测试通知渠道 |
| monitoring | process_signal | 结束进程 |
| monitoring | alert_rule_create | 新建告警规则 |
| monitoring | alert_rule_update | 修改告警规则 |
| monitoring | alert_rule_delete | 删除告警规则 |
| panel-core | panel_update_downloaded | 下载面板更新包 |
| panel-core | panel_update_installed | 安装面板更新 |
| panel-core | panel_update_rolled_back | 回退面板版本 |
| panel-core | panel_update_auto_rolled_back | 自动回滚面板更新 |

- **场景说明（抄录来源摘要，释义以三份 API 文档审计列为准）**：cron-backup 五码对应还原发起 / 终态回写（启动恢复中断亦用 backup_restore_finished，result=failure）/ 回退发起 / 手动删除恢复前快照 / 快照到期清理（source=system），object_type=restore_run；monitoring v1.5 六码对应进程优先级调整（detail 含前后 nice 值）/ 保留天数修改 / 通知渠道增删改与测试（detail 不含 config 与机密），补登四码为 v0.8.0 已落码的进程结束（成功与拒绝均记）与告警规则增删改；panel-core 四码对应下载并校验通过 / 换入成功 / 手动回滚 / 守护自动回滚（source=system），object_type=panel_update。
- **monitoring 为本字典首个 monitoring 模块分组**（v2.4 全量收齐时「monitoring 无审计动作码无行」的口径随 v0.8.1 B1 失效）；三方计数对齐：字典 199 = 前端 AUDIT_ACTION_TEXT 目标条数（B1 前端代码阶段落实）。

## 增量 v2.10（2026-12-21）：审计动作码字典 199→212（v0.8.1 B2 三模块）

> 依据 api-env-mgmt.md v1.11（3.4 业务常量「v1.11 新增 2 个 PHP 版本审计动作码」）、api-site-mgmt.md v3.5（3.4 业务常量 v3.5 新增 4 码）、api-app-mgmt.md v1.8（3.4 业务常量「v1.8 新增 7 码」）审计列——动作码原文与 detail 结构以三份 API 文档为**唯一来源**逐条抄录。本节是权威增量；**零接口 / 零 DDL / 零错误码 / 零枚举变更**；3.4 审计动作码中文释义字典 199→212（**实抄 13 行**，按既有模块分组内字典序插入主表）：

| 所属模块 | 动作码 | 中文释义 |
|---------|--------|---------|
| env-mgmt | env_php_version_install_started | 开始安装 PHP 版本 |
| env-mgmt | env_php_version_uninstall_started | 开始卸载 PHP 版本 |
| site-mgmt | php_pool_created | 新建 PHP-FPM pool |
| site-mgmt | php_pool_updated | 修改 PHP-FPM pool |
| site-mgmt | php_pool_deleted | 删除 PHP-FPM pool |
| site-mgmt | site_php_switched | 切换站点 PHP 版本 |
| app-mgmt | deploy_template_created | 新建自定义部署模板 |
| app-mgmt | deploy_template_updated | 修改自定义部署模板 |
| app-mgmt | deploy_template_deleted | 删除自定义部署模板 |
| app-mgmt | quick_deploy_app_updated | 修改已部署应用配置 |
| app-mgmt | quick_deploy_app_upgraded | 升级已部署应用 |
| app-mgmt | quick_deploy_app_backed_up | 备份已部署应用 |
| app-mgmt | quick_deploy_app_backup_deleted | 删除应用备份 |

- **场景说明（抄录来源摘要，释义以三份 API 文档审计列为准）**：env-mgmt 两码对应 PHP 版本安装 / 升级（同一动作码，detail={envType:"php_fpm", phpVersion, taskId, action}）与卸载的发起（object_type=env_install_task）——sury 源代配复用既有 env_repo_configured（detail 增 repo=sury）、终态沿 env_task_finished（detail 增 targetVersion）；site-mgmt 四码对应 pool 新建 / 修改 / 删除（detail={phpVersion, pool, …}，不含配置文件全文）与站点 PHP 版本切换（detail={siteId, from, to}），object_type=php_fpm_pool / site；app-mgmt 七码对应自定义模板增删改（detail={slug, name}，不含 compose 全文）与已部署应用配置修改 / 升级 / 备份 / 删除备份（object_type=deploy_template / quick_deploy_app，detail 不含密码）。
- **交接**：前端常量 AUDIT_ACTION_TEXT（PageSpec 术语 auditActionLabel）随本表增至 212 的映射同步**归 B2 前端代码阶段**（本文档只登记字典，不改前端）；计数对齐：字典 212 = 199（v2.9）+ 13（本节）。

## 增量 v2.11（2026-12-21）：审计动作码字典 212→221（v0.8.1 B3 两模块）

> 依据 api-file-manager.md v1.3（3.4 业务常量「v1.3 新增 5 个审计动作码」）、api-site-mgmt.md v3.6（3.4 业务常量 v3.6 新增 4 码）审计列——动作码原文与 detail 结构以两份 API 文档为**唯一来源**逐条抄录。本节是权威增量；**零接口 / 零 DDL / 零错误码 / 零枚举变更**；3.4 审计动作码中文释义字典 212→221（**实抄 9 行**，按既有模块分组内字典序插入主表）：

| 所属模块 | 动作码 | 中文释义 |
|---------|--------|---------|
| file-manager | file_version_restored | 恢复文件历史版本 |
| file-manager | file_version_setting_updated | 修改文件版本设置 |
| file-manager | quota_created | 新建磁盘配额 |
| file-manager | quota_deleted | 删除磁盘配额 |
| file-manager | quota_updated | 修改磁盘配额 |
| site-mgmt | cert_exported | 导出站点证书 |
| site-mgmt | site_config_migrated | 迁移站点配置到已加载目录 |
| site-mgmt | site_ocsp_updated | 修改 OCSP 装订设置 |
| site-mgmt | site_tls_updated | 修改站点 TLS 设置 |

- **场景说明（抄录来源摘要，释义以两份 API 文档审计列为准）**：file-manager 五码对应版本恢复（file_version_restored，category=change，object_type=file_entry）、版本设置保存（file_version_setting_updated）、目录配额新建 / 修改 / 删除（quota_created / quota_updated / quota_deleted；object_type=dir_quota；手动刷新配额统计不审计）；site-mgmt 四码对应证书导出（cert_exported，**category=security**，object_type=certificate，object_id=certId，detail={primaryDomain, source, format:"zip", includesKey:true}——写响应头前记录）、TLS 设置修改（site_tls_updated，object_type=site）、OCSP 装订修改（site_ocsp_updated）、未加载配置块迁移（site_config_migrated，detail={oldSiteId, newSiteId, fromFile, toFile, reloaded}）。
- **交接**：前端常量 AUDIT_ACTION_TEXT（PageSpec 术语 auditActionLabel）随本表增至 221 的映射同步**归 B3 前端代码阶段**（本文档只登记字典，不改前端）；计数对齐：字典 221 = 212（v2.10）+ 9（本节）。

## 增量 v2.12（2026-12-21）：v0.8.1 B4 角色与权限管理（⚠️A12 原设计默认、待用户复核——用户 2026-12-21 已确认）

> 依据 prd-account-auth.md v1.4（FR-27~30 / ⚠️A12）与 d0-clarification-v081-2026-12-20.md §1.1 第 11 项 / §3 设计默认。本节是权威增量；第 1 / 2 / 3 / 4 / 5 / 6 章相关行已同步（标 v2.12）。**⚠️A12 原为设计默认、待用户复核**（prd-account-auth.md 第九部分待复核清单 6 项）——**用户 2026-12-21 已确认**（ADR-044，原条目文字保留）。

### A. 新增接口与权限矩阵（+5 接口；模块接口 29 → 34）

| 接口 | 方法 | 公开 | admin | readonly | CSRF | 说明 |
|------|------|------|-------|----------|------|------|
| /auth/role/list | GET | — | ✓ | ✗（AUTH_008，保留权限 account.role.manage） | — | 角色列表（内置 + 自定义，含 userCount 与权限全集） |
| /auth/permission/list | GET | — | ✓ | ✗（同上） | — | 权限目录（38 键，按模块分组，含类别 / 保留 / 蕴含） |
| /auth/role/create | POST | — | ✓ | ✗ | ✓ | 创建自定义角色（name / description? / permissions） |
| /auth/role/update | POST | — | ✓ | ✗ | ✓ | 编辑自定义角色（roleId、可选 name / description / permissions） |
| /auth/role/delete | POST | — | ✓ | ✗ | ✓ | 删除自定义角色（roleId） |

既有接口 additive 变更（形状兼容、既有调用零改动）：

| 接口 | additive 字段 | 语义 |
|------|---------------|------|
| POST /auth/session/login · totp-verify · session/passkey-verify · webauthn/login-finish · session/recovery-login · init/wizard · GET /auth/session/current | user 对象 +`roleName: string` +`permissions: string[]` | `role` 仍为有效角色 code（admin / readonly / custom-<id>）；roleName 为展示名；permissions 为规范化后的有效权限键数组（内置 admin = 全部 38 键；readonly = 15 个查看键；自定义角色 = 补齐蕴含后的权限集合）；refresh / session/current 同源 |
| GET /auth/user/list | items[] +`roleName: string` +`roleId: number\|null` | 角色展示名与自定义角色 id（内置角色 roleId=null） |
| POST /auth/user/create | role 参数取值扩展 | 接受内置角色 code（admin / readonly）或自定义角色 code（custom-<id>）；不存在 → AUTH_012 fields.role；响应 +roleName |

接口总数 29→34；全部路径 `/auth/{resource}/{action}` 三段式。

### B. 接口详情

- **GET /auth/role/list**（admin；保留权限 `account.role.manage`；查看类不写审计；无参）：返回全部角色（内置在前、自定义按 id 升序）：data=`{items:[{id: number|null, code: string, name: string, description: string, builtin: boolean, permissions: string[], userCount: number, createdAt: string|null, updatedAt: string|null}], total, generatedAt}`。内置 admin：`id:null, code:"admin", builtin:true, permissions:[全部 38 键], userCount:<内置 admin 用户数>`；内置 readonly：`code:"readonly", builtin:true, permissions:[15 查看键], userCount:<内置 readonly 用户数>`；自定义角色：`id` 数值、`code:"custom-<id>"`、`permissions` 为规范化补齐后的集合、`userCount` 为 `SELECT COUNT(*) FROM panel_user WHERE custom_role_id=?`。名称对内置角色按请求语言输出本地化名（管理员 / 只读用户）。审计：—（查看类）。
- **GET /auth/permission/list**（admin；留权限同左；查看类）：无参。返回编译期权限目录：data=`{groups:[{key, name: {zh, en}}, ...], items:[{code, group, name: {zh, en}, description: {zh, en}, category: "view"|"manage"|"sensitive", reserved: boolean, implies: string[]}], total: 38, generatedAt}`——按 `groups` 顺序与组内目录序排列；名称/说明双语（按请求语言取对应字段，返回两份对象或服务端按请求语言选定其一——实现口径：`name`/`description` 为 `{zh, en}` 对象，前端按当前界面语言渲染，同 api-panel-core 语言机制；**若实现选单语言字符串，以按请求语言输出为准，契约字段形态在实现时与前端同步**）。审计：—（查看类）。
- **POST /auth/role/create**（admin+CSRF）：req `{name, description?, permissions:[…]}`。校验（R-14）：name 去空白后 2~32 字符（否则 AUTH_012 fields.name）；description ≤128 字符（fields.description）；permissions 数组非空（fields.permissions「至少选择一个权限」）→ 逐项 ∈ 权限目录（未知键 fields.permissions）→ 不含 reserved 权限（fields.permissions「该权限仅管理员可用」）→ 自动补齐 implies（如 site.manage → +site.view）→ 按目录顺序去重规范化；名称唯一性（大小写不敏感，含内置角色名）→ AUTH_022 ROLE_NAME_TAKEN；自定义角色数 ≥50 → AUTH_023 ROLE_LIMIT_REACHED。执行（同事务）：INSERT role（code 生成 `custom-<id>`——**事务内先取序列生成 code 再 INSERT（单一口径，与 SQL#11 一致）**）→ 写审计 role_created（change，object_type=role，object_id=code，detail={roleCode, name, permissions}）。响应 data=`{role: {id, code, name, description, builtin:false, permissions, userCount:0}}`。审计：role_created。
- **POST /auth/role/update**（admin+CSRF）：req `{roleId, name?, description?, permissions?}`（至少一项；roleId 必填）。校验：roleId 存在（AUTH_019 ROLE_NOT_FOUND）→ 目标为内置角色（code ∈ {admin, readonly}）→ AUTH_020 ROLE_BUILTIN_IMMUTABLE；name 变化时校验格式与唯一性（AUTH_022）；permissions 给出时按 create 同规则校验与规范化；无任何变化 → 不写审计直接返回当前角色（幂等）。执行（同事务）：UPDATE role（仅更新给出的字段 + updated_at）→ 写审计 role_updated（change，detail={roleCode, name, permissionsAdded:[…], permissionsRemoved:[…]}——按补齐后的新旧集合差集计算；仅名称/说明变化时两个数组为空）；审计与更新同事务（I-05）。权限变化对在线用户下一次请求即生效（D-18，不强制下线）。响应 data=`{role: {...}}`。
- **POST /auth/role/delete**（admin+CSRF）：req `{roleId}`。校验：存在（AUTH_019）→ 内置角色（AUTH_020）→ 使用人数 >0 → AUTH_021 data={roleCode, userCount}；通过后（同事务）DELETE role + 写审计 role_deleted（change，detail={roleCode, name, userCount:0}）。响应 data=`{deleted: true, roleCode}`。
- **会话/登录响应扩展**：`UserBrief` 扩为 `{id, username, role, roleName, permissions}`；`session/current` 的 `user` 同；`permissions` 由 Identity 有效权限集输出（admin=38 键全量；readonly=15 查看键；自定义角色=角色权限集合）。前端据此渲染菜单外按钮与路由守卫（D-19）。
- **user/create 扩展**：role 解析：内置 code（admin/readonly）→ custom_role_id=NULL 写入；自定义 code（`custom-<id>`）→ 查 role 表得 id，写入 custom_role_id=id 且 role 列='readonly'（占位）；不存在 → AUTH_012 fields.role；响应含 roleName。唯一管理员保护仍统计 `role='admin' AND custom_role_id IS NULL`。

### C. 权限目录（42 键，编译期常量，服务端权威下发；v2.14：40→42，+security.view / security.manage；v2.13：38→40，+migration.view / migration.manage；v2.12 订正 37→38 保留历史）

| # | 权限键 | 分组 | 中文名 | 类别 | 保留给管理员 | 蕴含 |
|---|--------|------|--------|------|-------------|------|
| 1 | panel.view | 面板基座 | 查看面板信息与系统状态 | view | — | — |
| 2 | panel.settings | 面板基座 | 修改面板设置 | manage | — | panel.view |
| 3 | panel.cert | 面板基座 | 管理面板证书 | manage | — | panel.view |
| 4 | panel.update | 面板基座 | 面板在线更新 | sensitive | ✓ | panel.view |
| 5 | account.user.view | 账户与安全 | 查看用户与在线会话 | view | — | — |
| 6 | account.user.manage | 账户与安全 | 管理用户（创建/删除/重置密码/强制下线/用户名查重） | sensitive | ✓ | account.user.view |
| 7 | account.role.manage | 账户与安全 | 管理角色与权限 | sensitive | ✓ | — |
| 8 | account.audit.view | 账户与安全 | 查看审计日志 | view | — | — |
| 9 | account.audit.export | 账户与安全 | 导出审计日志 | sensitive | ✓ | account.audit.view |
| 10 | monitoring.view | 系统监控 | 查看监控与告警 | view | — | — |
| 11 | monitoring.manage | 系统监控 | 管理告警规则/通知渠道/进程操作/保留天数 | manage | — | monitoring.view |
| 12 | service.view | 服务管理 | 查看 systemd 服务 | view | — | — |
| 13 | service.manage | 服务管理 | 管理 systemd 服务（启停/重启/自启） | manage | — | service.view |
| 14 | file.view | 文件管理 | 浏览文件与回收站 | view | — | — |
| 15 | file.manage | 文件管理 | 文件变更（上传/编辑/移动/删除/权限/压缩解压/回收站/版本恢复/配额配置与刷新） | manage | — | file.view |
| 16 | file.download | 文件管理 | 下载文件与打包下载 | sensitive | — | file.view |
| 17 | site.view | 网站管理 | 查看站点、证书与配置 | view | — | — |
| 18 | site.manage | 网站管理 | 管理站点、证书、配置、安全头/TLS/OCSP、配置迁移 | manage | — | site.view |
| 19 | site.cert_export | 网站管理 | 导出站点证书（含私钥 ZIP） | sensitive | ✓ | site.view |
| 20 | database.view | 数据库管理 | 查看数据库实例、库表与用户 | view | — | — |
| 21 | database.manage | 数据库管理 | 管理数据库实例、库、用户、数据与导入导出 | manage | — | database.view |
| 22 | terminal.use | Web 终端 | 使用 Web 终端（主机与容器终端） | sensitive | ✓ | — |
| 23 | firewall.view | 防火墙 | 查看防火墙后端、规则、对照与状态 | view | — | — |
| 24 | firewall.manage | 防火墙 | 管理全部防火墙规则与设置（含高风险动作） | manage | — | firewall.view |
| 25 | docker.view | 容器管理 | 查看容器、镜像、卷、网络、Compose 与面板应用 | view | — | — |
| 26 | docker.manage | 容器管理 | 管理容器、镜像、卷、网络、Compose 与面板应用 | manage | — | docker.view |
| 27 | backup.view | 计划任务与备份 | 查看计划任务、备份任务与还原记录 | view | — | — |
| 28 | backup.manage | 计划任务与备份 | 管理计划任务与备份任务、手动执行、下载备份产物 | manage | — | backup.view |
| 29 | backup.restore | 计划任务与备份 | 备份还原、回退与恢复前快照管理 | sensitive | — | backup.view |
| 30 | env.view | 环境管理 | 查看环境目录、实况、任务与包清单 | view | — | — |
| 31 | env.manage | 环境管理 | 管理环境安装/升级/卸载/服务/配置/包与扩展（含包清单导出） | manage | — | env.view |
| 32 | app.view | 应用管理 | 查看应用、部署模板与任务 | view | — | — |
| 33 | app.manage | 应用管理 | 管理应用、自定义模板、已部署应用与备份 | manage | — | app.view |
| 34 | dbtools.view | 数据库工具 | 查看数据库工具清单与就绪度 | view | — | — |
| 35 | dbtools.manage | 数据库工具 | 管理工具安装/升级/卸载与凭据轮换 | manage | — | dbtools.view |
| 36 | dbtools.access | 数据库工具 | 打开/访问数据库工具 | sensitive | ✓ | dbtools.view |
| 37 | k8s.view | K8s 管理 | 查看集群、工作负载与资源 | view | — | — |
| 38 | k8s.manage | K8s 管理 | 管理 K8s 资源 | manage | — | k8s.view |
| 39 | migration.view | 迁移 | 查看迁移预览、任务、标准版切换计划与残留清理预览 | view | — | — |
| 40 | migration.manage | 迁移 | 管理迁移：开始迁移 / 回滚 / 标准版切换 / 切换回滚 / 清理与恢复 | manage | — | migration.view |
| 41 | security.view | 服务器安全 | 查看 SSH 配置、登录防护、系统用户与授权、安全巡检与安全更新 | view | — | — |
| 42 | security.manage | 服务器安全 | 管理服务器安全：SSH 配置、公钥、fail2ban、系统用户与授权、巡检修复、安全更新 | manage | — | security.view |

- 计数核对：view 17 键（#1/5/8/10/12/14/17/20/23/25/27/30/32/34/37/39/41）；manage 16 键（#2/3/11/13/15/18/21/24/26/28/31/33/35/38/40/42）；sensitive 9 键（其中 7 个保留：#4/6/7/9/19/22/36；2 个可授予：#16/29）；合计 42（v2.14：+security.view / security.manage；v2.13：+migration.view / migration.manage，均非保留）。
- **内置角色权限**：admin = 全部 42 键（判定时通配，权限目录扩展自动包含）；readonly = 上述 17 个 view 键（v2.14 起含 security.view；v2.13 起含 migration.view；与变更前 ADR-018 行为逐项一致）。
- **保留权限（7）**：panel.update / account.user.manage / account.role.manage / account.audit.export / **site.cert_export（v2.12 Gate 1 订正 W-10：证书导出含私钥，用户 2026-12-21 裁定归保留能力，不随 site.manage 授予）** / terminal.use / dbtools.access——仅内置 admin 持有，自定义角色不可选（保存拒绝）。
- **名称双语**：目录项中文名 / 英文名与说明均随目录下发（zh/en）；角色名称与说明为用户数据不做翻译。

### D. 跨模块挂接清单（接口守卫 / 菜单 / 前端，v2.12 机械替换口径）

> 原则：每个业务模块的「读接口组 → `<module>.view`」「写接口组 → `<module>.manage`」；原 admin 专属只读/下载/导出/终端类映射到敏感或保留权限（见下表）。既有 `RequireRole(admin, readonly)` / `RequireRole(admin)` 调用点机械替换为 `middleware.RequirePerm(...)`；`RequireRole` 保留为兼容工具但业务路由不再以角色枚举写死。**内置 admin / readonly 判定结果与现状逐项一致**（只读持全部 17 view；admin 全通配）。

| 模块（路由前缀） | 读接口 guard | 写接口 guard | 特殊接口映射（admin 专属 / 下载类等） | 菜单项权限（panel-core MenuRegistry） |
|------------------|--------------|--------------|----------------------------------------|---------------------------------------|
| panel-core（/panel） | panel.view | panel.settings（config/update 等） | 证书生命周期 → panel.cert；在线更新 status/check/download/install/rollback → panel.update（保留）；appearance / language / user-pref / menu/list / session 类 → 仅需登录（自助）；menu/list 返回按有效权限过滤 | 面板设置/系统信息 → panel.view（各菜单项对应下列模块权限） |
| account-auth（/auth） | account.user.view（user/list、session/list）；account.audit.view（audit-log/list） | account.user.manage（保留：user/check、user/create·delete·reset-password、session/revoke） | audit-log/export → account.audit.export（保留）；role/* + permission/list → account.role.manage（保留）；自助凭证接口仅需登录 | 用户管理/在线会话 → account.user.view；审计日志 → account.audit.view；角色管理 → account.role.manage（仅 admin 菜单可见） |
| monitoring（/monitoring） | monitoring.view | monitoring.manage | — | 系统监控 → monitoring.view |
| service-mgmt（/service） | service.view | service.manage | — | 服务管理 → service.view |
| file-manager（/files） | file.view | file.manage | 下载文件/打包下载/版本内容下载 → file.download（可授予自定义角色，readonly 无） | 文件管理 → file.view |
| site-mgmt（/sites） | site.view | site.manage | cert/export → **site.cert_export（保留，仅内置 admin；导出含私钥，不随 site.manage 授予自定义角色——用户 2026-12-21 裁定 W-10）** | 网站管理 → site.view |
| database-mgmt（/database） | database.view | database.manage | 导出/导入/工作台执行 → database.manage | 数据库管理 → database.view |
| terminal（/terminal） | — | terminal.use（保留） | WS 握手同样要求 terminal.use（仅 admin，行为不变；容器内终端同样按 terminal.use 判定） | Web 终端 → terminal.use（仅 admin 菜单下发） |
| firewall（/firewall） | firewall.view | firewall.manage | 高风险动作 FW_016 仍由本模块强制 | 防火墙 → firewall.view |
| docker-mgmt（/docker） | docker.view | docker.manage | 容器内终端（/docker/container/terminal*）→ **terminal.use（保留，与主机终端统一；仅内置 admin，行为不变——用户 2026-12-21 裁定 W-10）** | 容器管理 → docker.view |
| cron-backup（/cron） | backup.view | backup.manage | 还原预检/执行/回退/快照删除 → backup.restore；备份产物下载 → backup.manage（随管理权） | 计划任务/备份 → backup.view |
| env-mgmt（/env） | env.view | env.manage | package/export → env.manage（如 api-env-mgmt v1.12 约定） | 环境管理 → env.view |
| app-mgmt（/app） | app.view | app.manage | 备份下载 → app.manage（随管理权） | 应用管理 → app.view |
| db-tools（/dbtool） | dbtools.view | dbtools.manage | 工具访问与 gating（/dbtool/gate/verify 等）→ dbtools.access（保留，仅 admin，行为不变） | 数据库工具 → dbtools.view |
| k8s-mgmt（/k8s） | k8s.view | k8s.manage | — | K8s 管理 → k8s.view |
| migration（/migration） | migration.view | migration.manage | —（6 个写接口均 migration.manage + CSRF；只读 7 GET；api-migration.md §3.3） | 迁移 → migration.view |
| server-security（/security） | security.view | security.manage | —（26 个写接口均 security.manage + CSRF；只读 15 GET；server-security-api.md §3.3） | 服务器安全 → security.view |

- **菜单注册**：panel-core `MenuItem` 增 `Permission string`（新增字段；旧 `Visibility` 保留兼容、新登记项声明 Permission）；`MenuRegistry.Tree(identity)` 按有效权限过滤（无 Permission 的旧项回退按 Visibility 判定，内置 readonly 持有全部 view 故与现状一致）。菜单对自定义角色只下发其拥有查看权限的模块。
- **前端**：`authStore` 增 `can(permission: string): boolean`（`currentUser.role === 'admin' || currentUser.permissions.includes('*')` 通配或 `permissions.includes(permission)`；服务端 admin 下发 42 键全集，故简单 includes 即可）+ `isAdmin` 保留仅用于 admin 专属提示；各模块页面把 `role==='admin'` 的写按钮 / 操作列判定替换为 `can('<module>.manage')`（或专属权限如 `file.download` / `backup.restore`）；路由 meta `roles:['admin']` 替换为 `permission: '<perm>'`（守卫按 can 判定，403 页保留）；只读用户与内置 admin 的界面与现状逐项一致（回归基线：PageSpec readonly 负空间不变）。
- **WS 鉴权**：`VerifyWs` 返回 `(userId, role, error)` 仍可用（内置终端与容器内终端统一按保留权限 `terminal.use` 仅 admin，行为不变）；db-tools gating 增加权限判定 `dbtools.access`（保留，仅 admin，语义不变）。`SessionAuthService` 可增 `VerifyWsPerm` 或由调用方依据 role/permissions 判定；契约保持向后兼容。
- **跨模块落地义务**：**B4 代码阶段清单含 15 个模块**（panel-core / account-auth / monitoring / service-mgmt / file-manager / site-mgmt / database-mgmt / terminal / firewall / docker-mgmt / cron-backup / env-mgmt / app-mgmt / db-tools / k8s-mgmt——**含无工作区设计文档的 k8s-mgmt，按同一映射规则处理**，用户 2026-12-21 裁定）的 routes.go 的 RequireRole → RequirePerm 替换、菜单登记补 Permission、前端 isAdmin 判定替换，随 B4 代码阶段同批落码（各模块 API 文档的权限矩阵文字由 B5 文档同步或同批机械更新；内置角色行为零变化）。

### E. 错误码 / 审计 / 字典

- 错误码 +5（本模块 18→23）：AUTH_019 ROLE_NOT_FOUND / AUTH_020 ROLE_BUILTIN_IMMUTABLE / AUTH_021 ROLE_IN_USE / AUTH_022 ROLE_NAME_TAKEN / AUTH_023 ROLE_LIMIT_REACHED（3.4 表已补）；AUTH_012 登记角色字段级校验（name / description / permissions / roleId / user.role）。
- 审计 +3 动作码：role_created / role_updated / role_deleted（3.4 业务常量已补；object_type=role）；与业务变更同事务；内置角色被拒、无变化编辑不记。
- 跨模块字典 221→237（+16）：account-auth 3（role_created / role_updated / role_deleted）、env-mgmt 1（env_package_exported）、firewall 12（forward_rule 2 / masquerade 2 / icmp_rule 2 / outbound_rule 2 / geo_rule 2 / app_rule 2）——已插入 3.4 主表并更新计数与引导语；前端 AUDIT_ACTION_TEXT 同步归 B4 前端代码阶段。
- **v2.13（B.2-8 migration 跨模块契约登记，Gate 1 W-05）**：跨模块字典 246→259（+13）：migration 13 码（migration_apply_started / migration_apply_finished / migration_rollback_started / migration_rollback_finished / migration_switch_started / migration_switch_finished / migration_switch_rollback_started / migration_switch_rollback_finished / migration_cleanup_started / migration_cleanup_finished / migration_cleanup_restore_started / migration_cleanup_restore_finished / migration_snapshots_pruned）——已插入 3.4 主表并更新计数与引导语；object_type/detail 见 api-migration.md §3.4；前端 AUDIT_ACTION_TEXT 同步归对应前端代码阶段。
- **v2.14（B.1 server-security 跨模块契约登记，Gate 1 WARN 自动修复轮）**：跨模块字典 259→282（+23）：server-security 23 码（sshd_config_updated / ssh_key_added / ssh_key_deleted / ssh_key_permission_fixed / fail2ban_jail_updated / fail2ban_service_changed / fail2ban_ban_removed / system_user_created / system_user_deleted / system_user_locked / system_user_unlocked / system_user_password_reset / system_group_created / system_group_deleted / system_group_member_added / system_group_member_removed / sudo_grant_created / sudo_grant_updated / sudo_grant_deleted / security_check_fixed / security_update_index_refreshed / security_task_created / security_task_finished）——已插入 3.4 主表并更新计数与引导语；object_type/detail 见 server-security-api.md §3.4；前端 AUDIT_ACTION_TEXT 同步归对应前端代码阶段。

### F. DDL（迁移 048_account_auth_roles.sql）

```sql
-- 048 · account-auth 角色与权限管理（api-account-auth.md v2.12 §F）：纯建 role 表 + panel_user ADD COLUMN。
CREATE TABLE IF NOT EXISTS role (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  code        TEXT    NOT NULL UNIQUE,
  name        TEXT    NOT NULL UNIQUE COLLATE NOCASE,
  description TEXT    NOT NULL DEFAULT '',
  permissions TEXT    NOT NULL DEFAULT '[]',
  created_by  TEXT    NOT NULL,
  created_at  DATETIME NOT NULL,
  updated_at  DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_role_code ON role(code);
ALTER TABLE panel_user ADD COLUMN custom_role_id INTEGER REFERENCES role(id);
CREATE INDEX IF NOT EXISTS idx_panel_user_custom_role ON panel_user(custom_role_id);
```

- **无表重建**：panel_user 保留既有 `role` CHECK（admin/readonly）——custom_role_id 非空时 role 列写 readonly 占位；旧版本二进制回退时自定义角色用户按只读处理（安全降级）；role 表纯建表、无种子行（内置角色为编译期常量）；SQLite 允许 ADD COLUMN 带 REFERENCES 且默认 NULL（外键开启时合法）。
- 升级测试要求：①既有面板库升级后 role 表存在、panel_user 新列存在且全 NULL、既有用户角色与登录不受影响；②建自定义角色→建用户（custom_role_id 写入、role 列 readonly）→权限变更→删除被引用角色被拒（AUTH_021）→删用户后角色可删；③回退模拟（忽略 custom_role_id 的旧查询）自定义角色用户表现为 readonly；④重放幂等。
- 迁移号接力：046~048 为 v0.8.1 B4 预分配段（046/047 归 env-mgmt，048 归 account-auth），后续自 049 起。

### G. 设计决策（D-15~D-20 已并入 1.3；本表为摘要）

| 编号 | 决策 | 理由 |
|------|------|------|
| D-15 | 内置角色编译期常量不可改删；自定义角色 role 表（code custom-<id>、name 唯一、上限 50）；panel_user +custom_role_id 可空外键（role 列保留占位支持回退降级） | 不可变内置角色保 admin 全权与 readonly 边界；避免 panel_user 表重建的外键级联风险 |
| D-16 | 权限目录 40 键（16 view / 15 manage / 9 sensitive 中 7 保留含 site.cert_export + 2 可授予；v2.13 +migration.view / migration.manage）；自动补齐蕴含；保留权限仅 admin | 模块级挂接成本可控；保留权限防越权 |
| D-17 | 角色 CRUD 仅 admin；名称唯一 / 使用人数保护 / 审计（含权限增减）/ 不强制下线 | 显式审计与引用保护；权限即时生效 |
| D-18 | 逐请求解析有效权限集；角色缺失失败关闭；Identity 携带 permissions | 变更即生效；fail-closed |
| D-19 | RequirePerm 守卫 + 菜单权限字段 + 前端 can(permission)；内置角色行为不变；跨模块机械映射（§D） | 统一规则可测试、零内置角色回归 |
| D-20 | user/create 支持自定义角色 code；user/list +roleName/+roleId；登录/会话响应 +roleName/+permissions；不做用户角色变更接口 | 复用创建入口；additive 兼容 |

### H. 机械自检 M1~M5

- M1：章节结构完整（1.x / 2.x / 3.x / 4.x / 5.x / 6.x 全在；新增 4.5 role 聚合节）。
- M2：接口路径三段式 34/34（/auth/role/{list,create,update,delete}、/auth/permission/list 均为三段式）。
- M3：枚举引用有定义——panel_role 保留 admin/readonly 两值（备注修订，自定义角色 code 非枚举值）；引用 audit_action / audit_result 不变；权限目录为编译期常量不入池。
- M4：无占位符残留；版本号 / 错误码 / 字段名以本文为准。
- M5：变更记录 6.1 含 v2.12 行、6.2 / 6.3 在位；版本头 v2.12。

## 增量 v2.12（B5 文档同步 Gate 1 订正，不升版本，2026-12-21）：审计动作码字典 237→246（九码补登）

> 依据 05-reports/gate1-v081-B5-2026-12-20.md W-02 与用户裁定（2026-12-21）：B5 七模块文档同步补登的 9 个 v0.8.0 已发布审计动作码未入本字典，本批补登主表并同步前端 AUDIT_ACTION_TEXT。本节为权威增量；3.4 主表与说明行已同步。

- **新增九码（237→246）**：file-manager `trash_cleanup_updated`（修改回收站清理设置）；docker-mgmt `image_built`（构建镜像）；env-mgmt `env_major_upgrade_started`（开始环境大版本升级）/ `env_purge_uninstall_started`（开始卸载并删除环境数据）；k8s-mgmt `k8s_config_save`（保存 Kubernetes 配置）/ `k8s_config_clear`（清除 Kubernetes 配置）/ `k8s_scale`（调整副本数）/ `k8s_restart`（重启工作负载）/ `k8s_pod_delete`（删除 Pod）。
- **释义口径**：动词开头、去内部术语，沿字典既有风格；category 均为 change（各码 object_type/detail 以所属模块 API 文档审计列为准）。
- **来源核对**：9 码全部来自 v0.8.0 已发布代码与 B5 补登文档（api-file-manager.md v1.4 3.4、api-docker-mgmt.md v1.4 3.4、api-env-mgmt.md v1.13 3.4 / D-41、api-k8s-mgmt.md v1.0 3.4）。
- **前端同步**：`frontend/src/types/enums.ts` AUDIT_ACTION_TEXT 已同步 9 码（B5 代码订正批）；PageSpec 术语 auditActionLabel 随 `AUDIT_ACTION_TEXT` 生效。
- **零变更**：接口 / 错误码 / DDL / 枚举 / 权限目录均不变；文档版本头不升版本（B5 Gate 1 订正口径）。

## 增量 v2.13（2026-12-25）：migration 跨模块契约登记（B.2-8：权限目录 38→40 键 + 审计动作码 13 码）

> 依据 api-migration.md v1.0（D-15 / D-16 / §3.4 / §4.5 B.2-8）与 D1 AA 附录B.2；2026-12-25 用户拍板（Gate 1 W-05）同步登记。本节为权威增量；**零新 HTTP 接口 / 零 DDL / 零错误码 / 零枚举**。

### A. 权限目录 38→40 键（§C）

- 新增 2 键（非保留）：
  - #39 `migration.view`：分组「迁移」，中文名「查看迁移预览、任务、标准版切换计划与残留清理预览」，类别 view，非保留，蕴含 —；
  - #40 `migration.manage`：分组「迁移」，中文名「管理迁移：开始迁移 / 回滚 / 标准版切换 / 切换回滚 / 清理与恢复」，类别 manage，非保留，蕴含 migration.view。
- 计数：view 15→16（+migration.view）；manage 14→15（+migration.manage）；sensitive 9 不变；合计 40；保留权限 7 不变。
- 内置角色：admin = 40 键全集（通配）；readonly = 16 个 view 键（+migration.view；ADR-018 迁移预览/任务/切换预检/清理预览全可看）；自定义角色可授予两键（非保留）。§C 表、计数与 §D 挂接清单已同步。
- 迁移接口守卫（api-migration.md §3.3）：7 个 GET → `migration.view`（admin+readonly）；6 个 POST → `migration.manage`（admin）+ CSRF（AUTH_008 兜底）。

### B. 审计动作码字典 246→259（§3.4 主表）

- migration 13 码入字典（category=change）：migration_apply_started / migration_apply_finished / migration_rollback_started / migration_rollback_finished / migration_switch_started / migration_switch_finished / migration_switch_rollback_started / migration_switch_rollback_finished / migration_cleanup_started / migration_cleanup_finished / migration_cleanup_restore_started / migration_cleanup_restore_finished / migration_snapshots_pruned；中文释义已入 3.4 主表；object_type/detail 见 api-migration.md §3.4。

### C. 说明

- 本增量之前各增量（v2.12 等）内「38 键 / 15 查看键」为对应时点文字（历史保留）；自 v2.13 起以本节 40 键 / 16 查看键为准。
- 跨模块挂接清单 §D 新增 migration 行（读 `migration.view` / 写 `migration.manage` / 菜单权限 `migration.view`）。

## 增量 v2.14（2026-12-26）：server-security 跨模块契约登记（B.1：权限目录 40→42 键 + 审计动作码 23 码）

> 依据 server-security-api.md v1.0（D-17 / D-18 / §3.4 / §3.6 B.1）与 D1 AA 附录B.2；2026-12-26 Gate 1 WARN 自动修复轮同步登记。本节为权威增量；**零新 HTTP 接口 / 零 DDL / 零错误码 / 零枚举**。

### A. 权限目录 40→42 键（§C）

- 新增 2 键（非保留）：
  - #41 `security.view`：分组「服务器安全」，中文名「查看 SSH 配置、登录防护、系统用户与授权、安全巡检与安全更新」，类别 view，非保留，蕴含 —；
  - #42 `security.manage`：分组「服务器安全」，中文名「管理服务器安全：SSH 配置、公钥、fail2ban、系统用户与授权、巡检修复、安全更新」，类别 manage，非保留，蕴含 security.view。
- 计数：view 16→17（+security.view）；manage 15→16（+security.manage）；sensitive 9 不变；合计 42；保留权限 7 不变。
- 内置角色：admin = 42 键全集（通配）；readonly = 17 个 view 键（+security.view；ADR-018 服务器安全全部只读视图可看）；自定义角色可授予两键（非保留）。§C 表、计数与 §D 挂接清单已同步。
- server-security 接口守卫（server-security-api.md §3.3）：15 个 GET → `security.view`（admin+readonly）；26 个 POST → `security.manage`（admin）+ CSRF（AUTH_008 兜底）。

### B. 审计动作码字典 259→282（§3.4 主表）

- server-security 23 码入字典（category=change）：sshd_config_updated / ssh_key_added / ssh_key_deleted / ssh_key_permission_fixed / fail2ban_jail_updated / fail2ban_service_changed / fail2ban_ban_removed / system_user_created / system_user_deleted / system_user_locked / system_user_unlocked / system_user_password_reset / system_group_created / system_group_deleted / system_group_member_added / system_group_member_removed / sudo_grant_created / sudo_grant_updated / sudo_grant_deleted / security_check_fixed / security_update_index_refreshed / security_task_created / security_task_finished；中文释义已入 3.4 主表；object_type/detail 见 server-security-api.md §3.4。

### C. 说明

- 本增量之前各增量内「40 键 / 16 查看键」为对应时点文字（历史保留）；自 v2.14 起以本节 42 键 / 17 查看键为准。
- 跨模块挂接清单 §D 新增 server-security 行（读 `security.view` / 写 `security.manage` / 菜单权限 `security.view`）。
