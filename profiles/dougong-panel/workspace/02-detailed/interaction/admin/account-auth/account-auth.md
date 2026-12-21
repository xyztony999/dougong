# PageSpec · account-auth · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.10 |
| 状态 | 稳定（v1.10 增量 ⚠️A12 原为设计默认、待用户复核〔v0.8.1 B4〕——**用户 2026-12-21 已确认**〔ADR-044，原条目文字保留〕） |
| 最后更新 | 2026-12-21（**Gate 1 订正，不升版本**：W-08 第 8 节检查 1 改 34/34、审计字典计数改 237 码（4.3 / 第 3 节 / 第 8 节第 14 项）、4.1 主表角色列改 roleName 与新增用户角色选择器改 roleList（与 4.1a 一致）、4.4 内置 admin 权限数改「全部 38 项」；W-10 权限目录 38 键 / 7 保留权限（含 site.cert_export、terminal.use）口径同步；设计默认确认——用户 2026-12-21 已确认（ADR-044，原条目文字保留）；9 节变更记录 +Gate 1 订正行）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-02 审计字典计数 237→246 码（第 3 节 / 4.3 / 第 8 节第 14 项）；前端 AUDIT_ACTION_TEXT 已同步；9 节变更记录 +Gate 1 订正行）；2026-12-21（v1.10 v0.8.1 B4 角色与权限管理增量轮（数据源升 api v2.12 / prd v1.4 FR-27~30 / ⚠️A12 设计默认待用户复核）：①**Action 29→34**（+roleList / permissionList / roleCreate / roleUpdate / roleDelete，S7 34/34）；②新增 4.4 角色管理页（role-list，路由 /roles，admin 专属，菜单仅 admin 下发）+ 5.5 角色新建/编辑弹窗（权限目录按模块分组勾选、管理含查看联动、保留权限置灰）+ 角色删除确认；③用户管理：角色列改显 roleName（自定义角色名称）、新增用户弹窗角色下拉来自角色列表（内置 + 自定义）；④错误处理 +AUTH_019~023 / AUTH_012 角色字段 / AUTH_008 附缺失权限键；⑤第 8 节 +第 15~17 项）；2026-11-30（v1.9 用户裁决落实：Action recoveryCount 路径订正为三段式 GET /auth/recovery-codes/count〔原 /auth/recovery-codes 两段式，前后端同版本发布、旧路径不留；Action 名称与调用方 RecoveryCard 不变〕；数据源 api v2.2；Action 计数不变 29） |
| 用户类型 | admin（另含全用户公共页：初始化向导/登录，readonly 文档引用本文定义） |
| 唯一数据源 | 02-detailed/api/api-account-auth.md v2.12 |
| 组件体系 | Vue 3 + Naive UI（knowledge/architecture-choices 栈版本表；栈 profile 为 go-vue3〔**2026-11-30 订正**：原写「无激活栈 profile」，与 profile 已激活 go-vue3 的现状不符〕，该栈规范未定义 Scm* 组件体系，组件选型为 Naive UI） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约 + ADR-017/018/019 + FL v1.0 推导，标注于各节 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | account-auth（域前缀 /auth） | api 文档 3.1 |
| 业务类型 | master_data（panel_user/session：无 MQ、生命周期状态；audit_log：只读台账） | 分册 2.1 判据；api 4.x |
| 页面类型 | 全部 config（无 Tab 切换/左树右表/拖拽画布场景） | 分册 2.2 |
| UI 框架 | Naive UI（NDataTable/NForm/NModal/NPopconfirm/NTag） | 栈版本表 |
| 状态管理 | Pinia：authStore（currentUser/csrfToken）、枚举常量 store | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_002→跳登录、AUTH_003→提示刷新、AUTH_004→倒计时提示、AUTH_008→边界原因提示（ADR-018；**v1.10：data.missingPermission 时提示「权限不足：缺少 {权限中文名}」**）、AUTH_009/010/014→业务提示；**v1.10：AUTH_019→「角色不存在，请刷新后重试」、AUTH_020→「内置角色不可修改或删除」、AUTH_021→「该角色仍被 {userCount} 个用户使用，请先删除或调整这些用户」、AUTH_022→角色名称字段错误「角色名称已被使用」、AUTH_023→「自定义角色已达上限（50）」；AUTH_012 fields 按字段提示（角色名称 / 说明 / 权限集合 / roleId / user.role）**；**v1.7：跨模块公共码 RATE_LIMITED（HTTP 429，包络照常解析）——scope=auth 时拦截器不提示，交登录页页面级倒计时处理（5.2）；scope=global 时拦截器全局提示「请求过于频繁，请 {retryAfterSeconds} 秒后再试」，不自动重试（api-panel-core.md v3.2 D-P24 / api-account-auth.md 4.7）** | api 3.4/1.2/4.7 |

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| initCheck | GET | /auth/init/check | init-wizard/路由守卫 | 公开 | — |
| initWizard | POST | /auth/init/wizard | init-wizard | 公开（仅未初始化） | 豁免 |
| login | POST | /auth/session/login | login | 公开 | 豁免 |
| totpVerify | POST | /auth/session/totp-verify | login（二步） | 公开（凭 ticket） | 豁免 |
| sessionCurrent | GET | /auth/session/current | 全局守卫 | 会话 | — |
| logout | POST | /auth/session/logout | 全局框架 | 会话 | ✓ |
| userList | GET | /auth/user/list | user-list / profile-self（自身 TOTP 状态与绑定时间经匹配自身 id 取得） | admin+readonly | — |
| userCheck | GET | /auth/user/check | user-list（新增用户弹窗——用户名输入框失焦查重，v1.7 新增） | admin | — |
| userCreate | POST | /auth/user/create | user-list | admin | ✓ |
| userDelete | POST | /auth/user/delete | user-list | admin | ✓ |
| userResetPwd | POST | /auth/user/reset-password | user-list | admin | ✓ |
| pwdChange | POST | /auth/user/password-change | profile-self | 会话 | ✓ |
| totpSetup | POST | /auth/user/totp-setup | profile-self | 会话 | ✓ |
| totpEnable | POST | /auth/user/totp-enable | profile-self | 会话 | ✓ |
| totpDisable | POST | /auth/user/totp-disable | profile-self | 会话 | ✓ |
| sessionList | GET | /auth/session/list | session-list | admin+readonly | — |
| sessionRevoke | POST | /auth/session/revoke | session-list | admin | ✓ |
| auditList | GET | /auth/audit-log/list | audit-log-list | admin+readonly | — |
| auditExport | GET | /auth/audit-log/export | audit-log-list | admin | — |
| webauthnRegisterBegin | POST | /auth/webauthn/register-begin | profile-self | 本人会话 | ✓ |
| webauthnRegisterFinish | POST | /auth/webauthn/register-finish | profile-self | 本人会话 | ✓ |
| webauthnList | GET | /auth/webauthn/list | profile-self | 本人会话 | — |
| webauthnDelete | POST | /auth/webauthn/delete | profile-self | 本人会话 | ✓ |
| webauthnLoginBegin | POST | /auth/webauthn/login-begin | login | 公开 | — |
| webauthnLoginFinish | POST | /auth/webauthn/login-finish | login | 公开 | — |
| passkeyVerify | POST | /auth/session/passkey-verify | login（二步） | 公开（凭 ticket） | — |
| recoveryGenerate | POST | /auth/recovery-codes/generate | profile-self | 本人会话 | ✓ |
| recoveryCount | GET | /auth/recovery-codes/count | profile-self | 本人会话 | — |
| recoveryLogin | POST | /auth/session/recovery-login | login | 公开 | — |
| roleList | GET | /auth/role/list | role-list（角色管理页，v1.10） | admin | — |
| permissionList | GET | /auth/permission/list | role-list（角色表单权限目录，v1.10） | admin | — |
| roleCreate | POST | /auth/role/create | role-list·新建角色弹窗（v1.10） | admin | ✓ |
| roleUpdate | POST | /auth/role/update | role-list·编辑角色弹窗（v1.10） | admin | ✓ |
| roleDelete | POST | /auth/role/delete | role-list·删除角色确认（v1.10） | admin | ✓ |

> S7 一致性：34 Action 与 api-account-auth.md v2.12 34 接口一一对应（v1.4 +10 登录安全：passkey 注册/管理/登录/二因素 + 恢复码生成/计数/登录；v1.7 +userCheck ↔ GET /auth/user/check；**v1.10 +5：roleList / permissionList / roleCreate / roleUpdate / roleDelete ↔ /auth/role/* 与 /auth/permission/list**；无未覆盖接口、无虚构接口）。

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| panel_role | admin / readonly | 内置角色展示（**v1.10：用户列表角色列改显 roleName（内置角色走 panel_role 字典中文名；自定义角色直接显示角色名）；新增用户弹窗角色下拉选项来自 roleList（内置 + 自定义，label=roleName、value=role code）——panel_role 字典仍用于内置角色）** |
| panel_user_status | active / locked | 用户状态列（colorTag） |
| session_status | active / expired / revoked | 会话状态（派生展示，预留） |
| session_end_reason | self_logout / forced_logout / cascade | 预留（在线清单仅列有效会话，不展示） |
| audit_action | change / security | 审计类别列+筛选（colorTag） |
| audit_result | success / failure | 审计结果列+筛选（colorTag） |
| audit_source | web / cli / system | 审计来源列+筛选 |
| auditActionLabel（v1.8，标签映射——非枚举池条目） | 码→中文释义，唯一数据源 api-account-auth.md v2.6 3.4「审计动作码中文释义」（全量 246 码，B5 Gate 1 订正 W-02：v2.8 180 / v2.9 199 / v2.10 212 / v2.11 221 / v2.12 237→246，B5 +9） | 审计日志「动作」列 tooltip 与筛选项标签；表外码原样显示动作码、不出 tooltip |
| init_status | uninitialized / initialized | 路由守卫判定（不展示） |

**数据源规范偏差声明**：不实现 `POST /{domain}/dict/batch`（分册 3.6）——面板单机、8 枚举全部固定值，字典由前端 TS 常量提供（代码生成时从 04-business-enum.md 定稿值生成 `enums.ts`，单一事实源）。此偏差为设计决策；**Gate 1（v0.7 account-auth 部分，报告 05-reports/gate1-v07-account-auth-2026-11-30.md）已复核**：接口/字段/枚举/错误码/路径机械核对全部对齐，本偏差无 FAIL/WARN 发现，维持原判（2026-12-01 订正 I-04，原「待 Gate 1 复核」自 v1.0 悬挂至此闭环）。

**状态颜色方案**（分册 3.1 语义映射）：

| Key::值 | 颜色 |
|---------|------|
| panel_user_status::active | green |
| panel_user_status::locked | red |
| session_status::active | green |
| session_status::expired | gray |
| session_status::revoked | red |
| audit_action::change | blue |
| audit_action::security | orange |
| audit_result::success | green |
| audit_result::failure | red |
| 布尔 totpEnabled/enabled | true=green / false=gray |

## 第 4 节 列表页

### 4.1 用户管理（user-list）— 路由 /users

**权限**：admin+readonly 可见（ADR-018 全可看）；变更按钮 admin 专属。

**查询条件**：无（API 无筛选参数——用户量极小全量返回，api 4.1.4；诚实对应接口，不虚构查询区）。

**表格列**（NDataTable，列顺序按分册 3.1）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| 用户名 | username | text | 180 | — |
| 角色 | role | 文本（roleName，v1.10；与 4.1a 一致） | 140 | 显示 `roleName`（内置角色「管理员 / 只读用户」走 panel_role 字典中文名；自定义角色显示其角色名，name 为空回退 role code）；长名省略 + NTooltip 全名 |
| 状态 | status | dict panel_user_status | 100 | colorTag |
| TOTP | totpEnabled | 布尔 tag | 80 | true=已启用(green)/false=未启用(gray) |
| 锁定至 | lockedUntil | text | 180 | ISO 时间；null 显示 — |
| 创建时间 | createdAt | text | 180 | — |
| 操作 | — | action | 160 fixed:right | operList |

**工具栏**：`新增用户`（admin only，NButton primary）——无批量删除（API 为单删接口，无批量端点）。

**operList**（按钮可见性 = 当前用户 role===admin，readonly 角色整列隐藏）：

| 按钮 | Action | 交互 |
|------|--------|------|
| 重置密码 | userResetPwd | NModal 表单弹窗：新密码（≥8 校验 A10）→ 确认 → 成功提示"该用户全部会话已下线" |
| 删除 | userDelete | NPopconfirm 强确认（文案含目标用户名）→ AUTH_010 提示"系统需保留至少一个管理员"/AUTH_014 提示"不能删除当前登录账户" |

**新增用户弹窗**（NModal 表单，字段 3 个 <5 → Dialog 形态）：

| 字段 | 组件 | 校验 | 默认 |
|------|------|------|------|
| 用户名 | NInput | 必填；`[a-zA-Z0-9_.-]{1,32}`（api I-10）；**v1.7：失焦即时查重（userCheck），交互见下** | — |
| 初始密码 | NInput type=password | 必填；≥8 位（A10） | — |
| 角色 | NSelect（roleList，v1.10；与 4.1a 一致） | 必填；选项来自 roleList（内置 admin/readonly + 自定义角色，label=roleName、value=role code）；提交传 role code；AUTH_012 fields.role → 字段错误「角色不存在，请刷新后重试」 | readonly |

**用户名查重交互（v1.7 新增，B5①；触发 → 请求 → 反馈完整链路，接口 GET /auth/user/check，api D-11）**：

| 环节 | 行为 |
|------|------|
| 触发 | 用户名输入框**失焦**（blur）时，且同时满足：值非空、前端格式预检通过（不通过只显示格式错误，不发请求）、与上一次查询过的值不同。输入过程中不查询（不做逐字请求） |
| 请求 | `userCheck({username})`（GET，无 CSRF；请求进行中输入框后缀显示小转圈） |
| 反馈·可用 | 响应 `available=true` → 输入框后缀显示对勾图标（绿色），不出文字提示；「确定」按钮可点 |
| 反馈·已占用 | 响应 `available=false` → 输入框下方内联红色提示「用户名已被使用」，「确定」按钮禁用（仅确认类按钮，禁用期间点击无动作）；用户修改用户名后提示清除、重新失焦再查 |
| 反馈·请求失败 | 网络失败或被限流（RATE_LIMITED，scope=global）→ **不显示任何查重结论**（既不说可用也不说已占用），输入不阻断；提交时仍以服务端结果为准 |
| 竞态处理 | 响应返回时若输入框的值已变化，丢弃该次响应（只认与当前值一致的结论） |
| 提交期间 | 点击「确定」触发的输入框失焦**不发起查重**——提交期间跳过失焦查重，避免与 userCreate 并发的一次多余只读请求（2026-12-01 Gate 1 订正 I-07；服务端 AUTH_011 兜底不变） |
| 提交兜底 | 查重通过后提交仍可能因两人同时创建同名而被拒：服务端 AUTH_011 → 同样的内联提示「用户名已存在」，表单保留其余输入供改名重试（「确定」为提交按钮，仅在校验通过且未被禁用时发起一次请求） |

> 口径说明：查重只是提示，服务端提交时的唯一性校验始终是最终判定；查重请求不落审计（只读探测）。

### 4.1a 用户管理 v1.10 增补（角色展示与指派）

- 用户列表「角色」列：显示 `roleName`（内置角色「管理员 / 只读用户」；自定义角色显示其名称；若 name 为空回退 role code）；列宽 140（长名省略 + NTooltip 全名）。
- 新增用户弹窗「角色」：NSelect 选项 = roleList 返回项（内置 admin/readonly 标注「内置」，自定义角色直接列名）；默认 readonly；打开弹窗时若 roleList 未加载则加载（失败不阻断——降级为内置两角色并可重试）；提交传 role code；AUTH_012 fields.role → 字段错误「角色不存在，请刷新后重试」。

### 4.2 在线会话（session-list）— 路由 /sessions

**权限**：admin+readonly 可见；强制下线 admin 专属。

**查询条件**：无（API 全量返回有效会话，按最后活跃倒序）。

**表格列**：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| 用户名 | username | text | 140 | — |
| 会话标识 | id | text | 140 | token 摘要前 8 位（api 4.2.4；2026-12-01 Gate 1 订正 W-07：字段名对齐 api 的 `id`，原误记 sessionId） |
| 建立时间 | createdAt | text | 180 | — |
| 最后活跃 | lastActiveAt | text | 180 | — |
| 来源 | sourceIp | text | 140 | **v1.7（B5②）**：悬浮展示该会话的浏览器与设备信息——NTooltip 内容=会话清单下发的 userAgent 原文（浏览器/操作系统/设备标识，api D-12）；userAgent 为 null（登录早期版本时未记录）时不渲染悬浮、仅显示地址 |
| 标记 | current | tag | 100 | true=「当前会话」(blue)（2026-12-01 Gate 1 订正 W-07：字段名对齐 api 的 `current`，原误记 isCurrent） |
| 操作 | — | action | 120 fixed:right | admin only |

**operList**：`强制下线`（sessionRevoke）——NPopconfirm 确认（文案"该用户将立即被退出登录"）；current=true 的行禁用该按钮（登出走框架登出；字段名同 4.2 表格，2026-12-01 Gate 1 订正 W-07 一并同步）；AUTH_002 会话已失效 → 刷新列表。

### 4.3 审计日志（audit-log-list）— 路由 /audit-logs

**权限**：admin+readonly 可见（ADR-018 含审计）；导出 admin 专属。

**查询条件**（对应 api 4.3.4 query 精确匹配参数，回车/按钮触发）：

| 条件 | 字段 | 组件 | 查询方式 |
|------|------|------|---------|
| 时间范围 | from,to | NDatePicker type=daterange | between（ISO UTC 转换） |
| 操作者 | actorName | NInput | eq |
| 类别 | category | NSelect（audit_action） | eq |
| 动作 | action | NSelect **filterable + tag**（建议项=api-account-auth.md v2.6 3.4「审计动作码中文释义」全量 246 码（B5 Gate 1 订正 W-02）：label 取释义、value 取码；**支持自由输入表外码筛选**——2026-12-01 Gate 1 W-01 建议②采纳：字典作建议项，未知/新码不再因不在选项内而不可筛） | eq |
| 对象类型 | objectType | NInput | eq |
| 对象标识 | objectId | NInput | eq（可与对象类型独立/组合使用；Gate 1 W3 修正对齐 API query） |

**表格列**：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| 时间 | createdAt | text | 180 fixed:left | 本地时区展示（公共约定） |
| 操作者 | actorName | text | 120 | — |
| 类别 | category | dict audit_action | 100 | colorTag |
| 动作 | action | text | 140 | 动作码原值；tooltip=中文释义（唯一数据源 api-account-auth.md v2.6 3.4「审计动作码中文释义」，v1.8 起覆盖 panel-core/db-tools 与其他模块已登记码；表外码不出 tooltip、不虚构） |
| 对象 | objectType/objectId | text 合并 | 180 | `type:id`，null 显示 type |
| 结果 | result | dict audit_result | 90 | colorTag |
| 来源 | source | dict audit_source | 90 | — |
| 详情 | detail | action | 80 | 「查看」→ NModal 只读 JSON 树（null 显示禁用） |

**分页**：NDataTable remote 分页（page 从 1 起 + pageSize，`{items,total}` 公共约定）；排序固定 createdAt desc（API 无排序参数）。

**审计动作码释义（v1.8）**：释义表唯一数据源为 api-account-auth.md v2.6 3.4「审计动作码中文释义」（跨模块汇总字典，前端落为 auditActionLabel 映射，码→释义）。本版随其后补入其他批次登记的 16 个码——容器终端 2（container_terminal_opened 打开容器终端 / container_terminal_closed 关闭容器终端）、防火墙 6（firewall_service_rule_created 添加服务规则 / firewall_service_rule_deleted 删除服务规则 / firewall_address_rule_created 添加名单条目 / firewall_address_rule_deleted 删除名单条目 / firewall_zone_default_changed 切换默认区域 / firewall_zone_interface_changed 调整网卡所属区域）、备份任务 2（backup_job_enabled 启用备份任务 / backup_job_disabled 停用备份任务）、站点 4（site_deleted 删除站点 / site_unmanaged 站点移出管理 / site_managed 站点重新纳入管理 / site_security_headers_updated 修改安全响应头）、应用与环境 2（app_health_updated 修改健康检查设置 / env_config_updated 保存环境配置，2026-11-30 订正补入）；并核对 panel-core 的 panel_session_timeout_changed（修改会话时长）与 db-tools 的 dbt_credential_refreshed（同步数据库工具连接凭据）已在表内；另补记落码已有而文档漏列的 recovery_codes_generated（生成恢复码）。筛选项与列 tooltip 同源；后端新增码而映射未跟上时，列内原样显示动作码（不出 tooltip），不虚构释义。导出 CSV 的 action 列仍为动作码原值（与筛选参数一致，不改导出格式）。2026-12-01（Gate 1 W-01 裁定落实）：释义表已收齐全量 170 码（14 份 API 文档声明的全部动作码 + 1 个仅代码声明码 backup_run_interrupted，归 cron-backup、其 API 侧声明由批4 补登）；「动作」筛选改为 filterable + tag——字典作建议项，表外码可自由输入筛选（未知码仍原样显示、不虚构释义）。**2026-12-01 Gate 1 订正（不升版本，W-06）**：随 api v2.5 字典 170→**173** 码，新增 panel-core 面板证书生命周期三码——panel_cert_deployed（安装证书到面板）/ panel_cert_detached（解除面板证书）/ panel_https_forced_off（强制关闭面板 HTTPS）；**交接：前端常量 `AUDIT_ACTION_TEXT`（本页术语 auditActionLabel）需随 api v2.5 同步增至 173 条**，未跟上时新码按降级路径原样显示动作码（不出 tooltip、筛选可自由输入），Gate 2 同值钉死测试按 173 为基线。**2026-12-09 Gate 1 订正（不升版本，W-13，v0.7.1 环境包管理）**：随 api v2.6 字典 173→**177** 码，新增 env-mgmt 包与扩展管理四码——env_package_install_started（开始安装包）/ env_package_upgrade_started（开始升级包）/ env_package_uninstall_started（开始卸载包）/ env_package_task_finished（结束包操作任务）；交接：前端常量 `AUDIT_ACTION_TEXT` 需随 api v2.6 同步增至 177 条，未跟上时新码按降级路径原样显示动作码（不出 tooltip、筛选可自由输入），Gate 2 同值钉死测试按 177 为基线。**Gate 1 订正（2026-12-21，W-08）**：随 api v2.8→v2.12 字典 177→**237** 码（v2.8 180 一键部署三码 / v2.9 199 B1 19 码 / v2.10 212 B2 13 码 / v2.11 221 B3 9 码 / v2.12 237 B4 16 码：account-auth 3 / env-mgmt 1 / firewall 12）；交接：前端常量 `AUDIT_ACTION_TEXT` 需同步增至 237 条，未跟上时新码按降级路径原样显示动作码，Gate 2 同值钉死测试按 237 为基线。**B5 Gate 1 订正（2026-12-21，W-02）**：随 api-account-auth.md §3.4 字典 237→**246** 码（+9：file-manager trash_cleanup_updated / docker-mgmt image_built / env-mgmt env_major_upgrade_started、env_purge_uninstall_started / k8s-mgmt k8s_config_save、k8s_config_clear、k8s_scale、k8s_restart、k8s_pod_delete）；前端常量 `AUDIT_ACTION_TEXT` 已随 B5 代码订正批同步 9 码（246 基线）。

**工具栏**：`导出 CSV`（admin only）——按当前筛选条件拼 query 触发 auditExport 下载；行数超限（AUTH_012）提示缩小时间范围；导出成功 toast"导出动作已记入审计"。

### 4.4 角色管理（role-list）— 路由 /roles（v1.10，⚠️A12 原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-044〕）

**权限**：仅内置 admin（保留权限 `account.role.manage`；菜单仅 admin 下发；路由守卫 permission=account.role.manage；只读与自定义角色不可达）。**页面类型**：config（无 Tab/左树右表/拖拽）。

**查询条件**：无（角色量级 ≤52 条全量返回，不分页；不虚构查询区）。

**表格列**（NDataTable）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| 角色名称 | name | text | 180 | 内置角色追加 NTag blue「内置」；自定义角色无 Tag |
| 角色标识 | code | text（等宽） | 140 | `admin` / `readonly` / `custom-<id>` |
| 说明 | description | text（省略+Tooltip） | 200 | 空 → 「—」 |
| 权限数 | permissions | text | 90 | `{n} 项` + NTooltip 列出权限中文名（按目录序）；内置 admin 显示「全部 38 项」 |
| 使用人数 | userCount | text | 90 | 数字（内置角色为内置该角色用户数） |
| 更新时间 | updatedAt | text | 170 | 本地时区；内置角色 null → 「—」 |
| 操作 | — | action | 130 fixed:right | 内置角色行不渲染任何按钮；自定义角色行「编辑」「删除」（文字按钮） |

**工具栏**：`新建角色`（primary；自定义角色数 ≥50 时禁用 + Tooltip「自定义角色已达上限（50）」；无批量删除）。

**operList**：

| 按钮 | 交互 |
|------|------|
| 编辑 | 打开 5.5 角色弹窗（回填名称/说明/权限勾选集） |
| 删除 | NPopconfirm「确认删除角色「{name}」？删除后不可恢复。」（userCount>0 时禁用按钮并 Tooltip「仍被 {userCount} 个用户使用，请先处理这些用户」；若服务端返回 AUTH_021 则 warning 展示 `userCount`）→ 成功 toast「角色已删除」+ 重拉 roleList；内置角色无此按钮（服务端 AUTH_020 兜底） |

**权限目录呈现（5.5 弹窗内）**：按 `groups` 分组折叠/卡片；每项：NCheckbox + 权限中文名 + NTag 类别（查看 / 管理 / 敏感）+「仅管理员」Tag（reserved 项，Checkbox disabled + Tooltip「该权限仅内置管理员可用」）+ 灰字说明；勾选 manage 权限时自动勾选并锁定同模块 view（联动提示）；取消 view 而 manage 仍勾选时自动取消 manage（或 manage 含 view 保持——实现：view 自动勾上）；顶部灰字「管理类权限自动包含同模块的查看权限；权限保存后对该角色的在线用户下一次操作立即生效。」

**空态/加载**：roleList 失败 NAlert error + 重试；加载骨架。

### 4.4a 角色新建/编辑弹窗（5.5 表单）— NModal

| 字段 | 组件 | 校验（前端预校验 + 服务端 R-14 兜底） |
|------|------|------|
| 角色名称 name | NInput（必填） | 去空白后 2~32 字符；必填；重复 → 服务端 AUTH_022 内联「角色名称已被使用」 |
| 说明 description | NInput type=textarea（可空） | ≤128 字符 |
| 权限集合 permissions | 权限目录勾选组（见 4.4） | 至少勾选 1 项（未选时「保存」禁用 + 提示「请至少选择一个权限」）；保留权限不可选 |
| 按钮 | — | 「取消」/「保存」（primary，loading；create 或 update） |

**提交行为**：create → roleCreate（`{name, description?, permissions}`）；update → roleUpdate（`{roleId, name, description, permissions}`）；成功 toast「角色已创建」/「角色已保存」→ 关闭弹窗 + 重拉 roleList；AUTH_022 / AUTH_012 字段级内联提示（弹窗保持打开）；AUTH_023 → 弹窗内 NAlert warning「自定义角色已达上限（50）」；AUTH_020 → 内联错误（正常 UI 不可达——内置角色无编辑入口）。

## 第 5 节 表单页

### 5.1 初始化向导（init-wizard）— 路由 /init-wizard（全用户公共页，readonly 复用）

**进入条件**：路由守卫调 initCheck：initialized=false 才可进入；其余路由全部重定向至此（api I-01/InitGuard）。已初始化访问 → 重定向 /login。

**表单**（NForm 独立页面，居中卡片）：

| 字段 | 组件 | 校验 | 说明 |
|------|------|------|------|
| 用户名 | NInput | 必填；`[a-zA-Z0-9_.-]{1,32}` | 首个管理员 |
| 密码 | NInput type=password | 必填；≥8 位（A10）；强度弱提示（不阻断，从宽） | — |
| 确认密码 | NInput type=password | 与密码一致（前端比对） | — |
| 启用 TOTP（可选） | NSwitch | — | 默认关；开启展开绑定区 |
| └ 二维码 | otpauthUri → NQRCode | — | ⚠️设计决策：secret 由前端生成（`TotpGenerator.generateSecret()`）并随 initWizard 提交 `totpSecret+totpCode`（字段名与 api 4.4.4 req 对齐，Gate 1 W4 修正）；api 4.4.4 已注明"前端先取得 secret"——备选方案为新增服务端 setup 接口（D3 待修订建议，不阻塞） |
| └ 动态码 | NInput | 6 位数字 | 提交时服务端验证，AUTH_006 提示重输 |

**按钮**：`创建管理员`（提交 initWizard）——成功：Set-Cookie 已生效，toast 欢迎 → 跳转框架首页；AUTH_009（并发后到）→ 提示"面板已初始化"→ 跳 /login。

### 5.2 登录页（login）— 路由 /login（全用户公共页）

**进入条件**：initialized=true（否则重定向 /init-wizard）；已登录访问 → 重定向框架首页。

**结构（v1.6：登录方式两段 + 恢复码降级为恢复手段）**：用户名输入框常驻页首——全部登录形态共用，切换保留已填内容；方式区为分段切换（NTabs type=segment：密码 / passkey——**恢复码不与登录方式并列**，v1.5 的恢复码段移除）；浏览器不支持 passkey 时不渲染分段条，直接呈现密码表单；方式区底部一条安静的恢复入口「登录遇到问题？用恢复码登录」——点击进入独立恢复态：分段条隐藏、用户名保留、恢复码表单 +「返回密码登录」；底部固定说明「本面板不提供注册与找回密码；重置请使用命令行或联系其他管理员。」

**各方式表单与提交**：

| 段 | 字段/动作 | 校验 | 提交 |
|------|------|------|------|
| 密码 | 密码 NInput type=password +「登录」主按钮 | 必填；回车提交 | login → AUTH_007 二步（见下） |
| passkey | 「使用 passkey 登录」主按钮（指纹图标）+ 说明行「验证本机的指纹、面部或安全密钥」 | 未填用户名 → 提示「请先输入用户名」并聚焦用户名框 | webauthnLoginBegin → navigator.credentials.get → webauthnLoginFinish → 会话（无密码） |
| 恢复态（经恢复入口进入，非登录方式） | 恢复码 NInput（占位示例 1A2B-3C4D-5E6F-7G8H）+「登录」主按钮+「返回密码登录」 | 必填（* 标记）；未填提示并聚焦 | recoveryLogin → 会话（一次性消耗） |

**二因素步骤（AUTH_007 后独占内容区，隐藏分段条）**：TOTP 账户——动态码输入框 +「验证动态码」；requiresPasskey 账户（无 TOTP 有 passkey）——「用 passkey 验证」按钮（指纹图标）+ 说明行。两态均提供「返回重新登录」（丢弃内存中的 loginTicket 回到方式选择）；用户名保留并置灰。二步式 ticket 仅内存不落 localStorage（R-02，D-02）。

**错误与锁定**：AUTH_005 通用「用户名或密码错误」（防枚举，api D-06 语境）；AUTH_004 锁定倒计时「账户已锁定，剩余 mm:ss」（remainingSeconds）+ 禁用提交至期满；AUTH_006 动态码错误（计一次失败）；AUTH_013 ticket 失效 → 提示重新登录；AUTH_015 passkey 验证失败（可重试或改用密码）；AUTH_016 恢复码无效或已使用；AUTH_017 账户未注册 passkey（提示改用密码）；AUTH_018 当前地址不支持 passkey（IP 直连，提示绑定域名启用 HTTPS）；**访问频次超限（v1.7，E1；api-account-auth.md 4.7）**：响应 RATE_LIMITED 且 scope=auth → 页面级 NAlert warning「尝试次数过多，请在 {retryAfterSeconds} 秒后重试」+ 倒计时（每秒递减），等待期间**全部登录提交入口禁用**（密码登录、passkey 登录、恢复码登录、动态码验证、passkey 第二因素验证同受此限——它们共用同一个更严阈值），到 0 自动恢复、**不自动重试**（由用户再次操作）；超限请求未到达登录业务，不计入账户锁定、不消耗恢复码——文案须与 AUTH_004「账户已锁定，剩余 mm:ss」可区分；scope=global 时由拦截器全局提示，不另作页面级处理。

**回车提交**：按当前所处方式/步骤分派——密码段=login、passkey 段=passkey 无密码登录、恢复码段=recoveryLogin、TOTP 步=totpVerify、passkey 二因素步=passkeyVerify；访问频次等待期内（v1.7）回车不提交。无注册/找回（单机面板，重置经 CLI 或其他管理员）。

### 5.3 个人安全设置（profile-self）— 路由 /profile（admin+readonly 共用，readonly 复用）

**Card 1 修改密码**（3 字段 → Dialog 形态直接内嵌表单）：

| 字段 | 组件 | 校验 |
|------|------|------|
| 旧密码 | NInput type=password | 必填 |
| 新密码 | NInput type=password | ≥8 位（A10） |
| 确认新密码 | NInput type=password | 与新密码一致 |

提交 pwdChange → 成功 toast"密码已修改，其他会话已下线"（api FR-12：保留当前会话）。

**Card 2 TOTP 两步验证**：

| 状态 | 展示 | 操作 |
|------|------|------|
| 未启用 | NTag「未启用」(gray) | 「开始绑定」→ totpSetup → 弹窗显示 NQRCode(otpauthUri) + secret 文本（仅此一次，api I-09）+ 6 位动态码输入 → totpEnable；AUTH_006 重输；成功 NTag→「已启用」(green) |
| 已启用 | NTag「已启用」(green) + 绑定时间（**v1.7 明确数据源，B5③**：userList 匹配自身 id 的 totpConfirmedAt——首次动态码验证通过的时间，api D-12；RFC3339 → 本地时区展示；null〔早期绑定未记录〕时不显示） | 「解绑」→ NModal 输入登录密码确认 → totpDisable（api FR-13 密码确认）；成功 NTag→「未启用」 |

**按钮组合**：master_data 惯例 保存/取消（各 Card 独立提交，无跨 Card 草稿态）。

### 5.4 登录安全增量（v1.4，passkey/恢复码；v1.5 登录页交互已并入 5.2）

**登录页（5.2 扩展，v1.5 起以 5.2 分段切换承载，此处保留能力口径）**：
- 「使用 passkey 登录」文字按钮（需先填用户名；浏览器支持 passkey 时显示）：webauthnLoginBegin → navigator.credentials.get → webauthnLoginFinish → 会话（无密码）。
- 密码登录后若返回 `requiresPasskey`（AUTH_007 带标记，无 TOTP 但有 passkey）：显示「用 passkey 验证」按钮 → webauthnLoginBegin → get → passkeyVerify(ticket) → 会话（二因素，与 TOTP 两步同构）。
- 「用恢复码登录」切换：显示恢复码输入框 + 提交 → recoveryLogin → 会话（一次性消耗）。
- 不支持 passkey 的环境（非安全上下文/无域名）隐藏 passkey 按钮；后端对 IP 访问返回 AUTH_018 提示改用 HTTPS 域名。

**个人安全设置（5.3 扩展，Card 3/4）**：
- Card 3 Passkey：列表（名称/添加时间）+「添加 passkey」（register-begin → credentials.create → register-finish）+ 每行删除（NPopconfirm）；不支持时提示。
- Card 4 恢复码：剩余数量 tag +「生成/重新生成」（NPopconfirm 警告旧码作废）→ 弹窗一次性展示 10 个明文码 + 复制；关闭后不可再查看（I-P06 同口径）。

## 第 6 节 详情页

本模块无独立详情路由页（列表行内弹窗承载：新增/重置密码/审计详情 JSON/TOTP 绑定弹窗）。无审批记录 Card、无子表 Card。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /init-wizard | init-wizard | `{guestOnly:true, initRequired:true}` |
| /login | login | `{guestOnly:true, initializedRequired:true}` |
| / | 框架布局（NLayout：侧边菜单+顶栏） | `{requiresAuth:true}`；子路由挂载点；首页重定向由面板全局路由决定（非本模块范围） |
| /users | user-list | `{requiresAuth:true, title:'用户管理'}`（readonly 可见只读视图） |
| /sessions | session-list | `{requiresAuth:true, title:'在线会话'}` |
| /audit-logs | audit-log-list | `{requiresAuth:true, title:'审计日志'}` |
| /profile | profile-self | `{requiresAuth:true, title:'个人安全设置'}` |
| /roles | role-list（v1.10） | `{requiresAuth:true, title:'角色管理', permission:'account.role.manage'}`（非 admin → 403 边界页） |

**守卫顺序**（对应 api 3.1 中间件链前端镜像）：路由级 initCheck（首次进入缓存，AUTH_009 语境刷新）→ sessionCurrent 探测（AUTH_001 → /login；AUTH_002 → /login + 提示过期）→ roles 校验（ unauthorized → 403 页提示边界原因 ADR-018）。

**顶栏**（v1.3）：标题=当前页面标题（路由 meta.title 优先、菜单 title 兜底——替换此前硬编码业务域显示名「账户与安全基座」，内部设计术语不泄漏用户 UI，D-P18 框架级职责承载于 PageSpec panel-core v1.2 第 7 节）；右侧当前用户名 + 角色 NTag + `登出`（logout → 成功后清 authStore → 跳 /login；接口 AUTH_002 容错同样跳转）。

**侧边菜单（admin 视角，v1.3 分组化）**：「用户与安全」分组（组内：用户管理 /users、在线会话 /sessions、审计日志 /audit-logs、个人安全设置 /profile；两角色可达——页面内操作差异按 ADR-018 页面级负空间，export 等写入口 admin 专属）——登记经 panel-core ModuleMenuRegistry（api-panel-core.md v2.2 D-P18；v0.1.2 反馈第 6 项：实现侧此前未登记致 /users 不可达，本增量实现回归本节既有设计）；**v1.10：同组新增「角色管理」/roles（MenuRegistry Permission=account.role.manage，仅内置 admin 可见；只读与自定义角色不下发）**。

## 第 8 节 全局一致性
**列表页加载失败态规范（v1.3，v0.1.2 反馈第 5 项「正文空白」修复）**：user-list/session-list/audit-log-list 统一——loadError=true 时渲染 NAlert error「加载失败：{原因}」+「重试」按钮（重新发起本页主查询），**不呈现裸空表格**（此前 user-list loadError 分支无 UI 反馈致正文空白；空态 NEmpty 仅在加载成功且无数据时呈现）。


| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-account-auth.md 接口一一对应（S7） | ✅ 34/34 接口全映射，无虚构（v1.4 +10 登录安全；v1.7 +userCheck；v1.10 +5：roleList / permissionList / roleCreate / roleUpdate / roleDelete） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 8/8 |
| 3 | 所有 POST Action 均携带 X-CSRF-Token（拦截器统一注入 authStore.csrfToken） | ✅ |
| 4 | token/secret/ticket 不落 localStorage（R-02） | ✅ csrfToken/ticket 内存态；totp secret 仅展示不持久化 |
| 5 | ADR-018 边界：readonly 角色的按钮隐藏由前端 role 判断 + 后端 AUTH_008 双保险 | ✅ |
| 6 | 锁定/过期/越界错误文案与 api 3.4 错误码一一对应 | ✅ |
| 7 | 字典数据源偏差（无 dict/batch，前端常量）已声明 | ✅ 第 3 节 |
| 8 | 无 📎 Scm* 组件（go-vue3 栈未定义 Scm* 组件体系，选型为 Naive UI 等价映射；2026-12-01 Gate 1 订正 W-05） | ✅ |
| 9 | init-wizard TOTP secret 前端生成决策已标注 + D3 待修订建议 | ✅ 第 5.1 节 |
| 10 | 时间展示本地时区、提交 ISO UTC（公共约定） | ✅ |
| 11 | 用户名查重完整链路（v1.7）：触发（失焦且值变化且格式通过）→ 请求（userCheck）→ 反馈（可用对勾/已占用内联提示并禁用确定/请求失败不显示结论/竞态丢弃）；提交时 AUTH_011 兜底；userCheck 为 admin 专属、不落审计 | ✅ 4.1 |
| 12 | 会话来源悬浮与 TOTP 绑定时间的数据源明确（v1.7）：userAgent / totpConfirmedAt 均为后端 additive 字段、null 时不渲染对应展示（不虚构） | ✅ 4.2 / 5.3 |
| 13 | 登录页访问频次超限呈现（v1.7）：scope=auth 页面级倒计时 + 全部登录入口禁用 + 不自动重试；与账户锁定文案可区分；scope=global 走拦截器全局提示；回车在等待期不提交 | ✅ 5.2 |
| 15 | v1.10：Action ↔ api 34 接口一一对应（S7 34/34：+roleList / permissionList / roleCreate / roleUpdate / roleDelete）；角色管理页仅 admin 可见（菜单权限 + 路由 permission + 接口 AUTH_008 三层）；内置角色行无编辑/删除按钮（服务端 AUTH_020 兜底）；保留权限 Checkbox disabled；权限目录勾选自动补齐蕴含（管理含查看）；权限变更下次请求生效提示明确 | ✅ 第 2 / 4.4 / 5.5 节 |
| 16 | v1.10：用户管理角色展示与指派——角色列显示 roleName（回退 code），新增用户弹窗角色下拉来自 roleList（内置 + 自定义），AUTH_012 fields.role 字段提示；唯一管理员提示仍按内置 admin 计数（AUTH_010 文案不变） | ✅ 4.1a |
| 17 | v1.10：用户可见文案自然语言（无内部术语）——「内置」「仅管理员」「权限集合」「仍被 N 个用户使用」；权限名称取目录 zh 字段而非权限码；AUTH_019~023 文案按第 1 节映射 | ✅ 第 1 / 4.4 / 5.5 节 |
| 14 | 审计动作码释义一致性（v1.8）：释义唯一数据源为 api 3.4「审计动作码中文释义」；筛选项与列 tooltip 同源（auditActionLabel）；表外码原样显示动作码、不虚构释义；导出仍为动作码原值；2026-12-01：释义表收齐全量 170 码，筛选改 filterable+tag（表外码可自由输入，仍不虚构释义）；2026-12-01 Gate 1 订正（不升版本，W-06）：随 api v2.5 增至 **173** 码（+panel-core 面板证书生命周期三码），前端常量 AUDIT_ACTION_TEXT（auditActionLabel）需同步增至 173（Gate 2 同值钉死测试基线）；2026-12-09 Gate 1 订正（不升版本，W-13）：随 api v2.6 增至 **177** 码（+env-mgmt 包与扩展管理四码），前端常量需同步增至 177；**Gate 1 订正（2026-12-21，W-08）：随 api v2.8→v2.12 增至 237 码（180→199→212→221→237，B4 +16 码），前端常量需同步增至 237**；**B5 Gate 1 订正（2026-12-21，W-02）：随 api §3.4 字典 237→246 码（+9），前端常量已同步 246** | ✅ 4.3 / 第 3 节 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.10（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | content_changed | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21，W-02）**：审计动作码释义唯一数据源 api-account-auth.md §3.4 字典 237→246 码（+9：file-manager 1 / docker-mgmt 1 / env-mgmt 2 / k8s-mgmt 5），第 3 节 auditActionLabel 行、4.3 动作筛选行与释义段、第 8 节第 14 项计数同步；前端常量 AUDIT_ACTION_TEXT 已随 B5 代码订正批同步 246；头部最后更新同步；Action / 字段 / 负空间零变更 | 第 3 节 / 4.3 / 第 8 节 / 9 节 / 头部 |
| v1.10（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B4-2026-12-20.md，用户裁定 2026-12-21）：**W-08**——第 8 节检查 1 改 34/34（+v1.10 +5）、审计字典计数改 237 码（第 3 节 auditActionLabel / 4.3 动作筛选与释义段 / 第 8 节第 14 项同步，交接前端 `AUDIT_ACTION_TEXT` 增至 237 条）、4.1 主表角色列改 roleName 文本与新增用户角色选择器改 roleList（与 4.1a 一致）、4.4 内置 admin 权限数改「全部 38 项」；**W-10**——权限目录 38 键 / 7 保留权限（含 site.cert_export 与 terminal.use）口径同步；**设计默认确认**——状态行 / 最后更新 / 增量节注 / 变更记录同步为「用户 2026-12-21 已确认」（ADR-044）；Action / 字段零变更 |
| v1.10 | 2026-12-21 | action_added + content_changed | v0.8.1 B4 角色与权限管理增量轮（数据源升 api v2.12 / prd v1.4 FR-27~30 / ⚠️A12 原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-044，原条目文字保留〕）：①**Action 29→34**（+roleList / permissionList / roleCreate / roleUpdate / roleDelete；S7 34/34）；②新增 4.4 角色管理页（/roles，admin 专属；表格列/工具栏/operList/权限目录联动规则）+ 4.4a 角色新建·编辑弹窗（5.5 形态）；③4.1a 用户管理 v1.10 增补（角色列 roleName、角色下拉来自 roleList）；④第 1 节错误处理 +AUTH_019~023 / AUTH_012 角色字段 / AUTH_008 缺失权限；第 3 节 panel_role 用例修订；第 7 节 +/roles 路由与菜单；第 8 节 +第 15~17 项；⑤数据源指针同步 v2.12（字典 237 码） |
| v1.0 | 2026-11-12 | initial | 首次生成：7 页面（3 公共/认证页 + 4 功能页）、18 Action、8 字典 Key、3 列表页/4 表单/0 详情路由 |
| v1.1 | 2026-11-12 | field_added | audit-log-list 筛选区补"对象标识"（objectId eq），对齐 API query 修订（Gate 1 W3 修正）；W4 动态码提交字段统一为 totpSecret+totpCode（目标节：4.3） |
| v1.2 | 2026-11-16 | copy_revision | 首启 UI 缺陷修复增量：全局 dark 背景同步/响应式跟随/暗色对比度（App.vue 装配，独立页 5.1/5.2 受益）；5.1/5.2 说明文案净化（去「不阻断/单向/ADR-017/经 CLI」术语表述，功能语义不变）——UI 文案未在本 PageSpec 逐字锁定，Action/契约/校验零变更（目标节：5.1/5.2） |
| v1.3 | 2026-11-16 | copy_revision / structural | 增量 D4（v0.1.2 用户反馈第 5/6 项）：侧栏菜单分组化登记（「用户与安全」分组四子项两角色，经 panel-core ModuleMenuRegistry 补全——实现回归本节既有设计，修复 /users 不可达）；顶栏标题=当前页面标题（替换硬编码「账户与安全基座」业务域显示名）；路由 meta +title 四项；列表页加载失败态规范（loadError NAlert+重试，修复正文空白缺陷）；Action/字典/接口契约零变化 |
| v1.4 | 2026-11-27 | interface_added / structural | 登录安全增量 D4（数据源 api-account-auth.md v1.3 §4.6，d0-clarification-account-auth-login-security-2026-11-27）：**+10 Action**（passkey 注册 begin/finish、列表、删除、无密码登录 begin/finish、二因素 passkeyVerify、恢复码生成/计数/登录）；5.2 登录页 +passkey 无密码/二因素/恢复码三入口；5.3 个人安全 +Card 3 Passkey 管理 +Card 4 恢复码（一次性展示）；S7 18→28 一一对应；字典/路由零变化 |
| v1.5 | 2026-11-28 | structural | 登录页交互改版（用户拍板「顶部分段切换」）：用户名常驻 + NTabs segment 三段（密码/passkey/恢复码，passkey 不支持时整段隐藏）各配完整表单，同屏单方式；passkey 升级为带指纹图标的主按钮（未填用户名聚焦提示）；恢复码段不再残留密码框；AUTH_007 二因素步骤独占内容区（隐藏分段条）+「返回重新登录」；错误文案页面级补 AUTH_015/016/017/018；回车按方式/步骤分派；Action/字典/路由零变化（S7 28↔28 不变）；readonly v1.3 承载公共页引用 |
| v1.6 | 2026-11-28 | structural | 恢复码降级为恢复手段（用户反馈「恢复码不应该作为一种登录方式，应该是作为恢复手段的」）：方式区改两段（密码/passkey）；恢复码移出分段条——方式区底部安静文字链「登录遇到问题？用恢复码登录」进入独立恢复态（分段条隐藏/用户名保留/恢复码表单+「返回密码登录」）；浏览器不支持 passkey 时整段隐藏直接呈现密码表单（消除单段分段条形态）；回车分派与二因素步骤不变；Action/契约零变化（S7 28↔28）；readonly v1.4 承接（目标节：5.2 / 5.4） |
| v1.7 | 2026-11-30 | interface_added / field_added / rule_added | v0.7 迭代增量 D4（数据源 api-account-auth.md v2.0 §4.7 D-11/D-12/D-13，输入 prd v1.3、FL v1.2，d0-clarification-v0.7-iteration-2026-11-30.md B5/E1）：**+1 Action（userCheck ↔ GET /auth/user/check，S7 28→29）**；**4.1 新增用户弹窗**用户名行改「失焦即时查重」并新增「用户名查重交互」表（触发→请求→反馈完整链路：失焦且值变化且格式通过才查、可用对勾、已占用内联提示并禁用确定、请求失败不显示结论、竞态丢弃、提交 AUTH_011 兜底——B5①）；**4.2 在线会话来源列**明确悬浮内容=userAgent 原文（后端新增下发，null 不渲染——B5②）；**5.3 Card 2** 绑定时间数据源明确为 userList 匹配自身 id 的 totpConfirmedAt（后端新增下发，null 不显示——B5③）；**5.2 登录页** +访问频次超限呈现（RATE_LIMITED scope=auth：页面级「尝试次数过多，请在 N 秒后重试」倒计时、全部登录入口禁用、不自动重试、与账户锁定文案可区分、不计入锁定；scope=global 走拦截器；回车等待期不提交——E1）；第 1 节错误处理 +RATE_LIMITED 分流；第 2 节 userList 页面列补 profile-self；第 8 节自查第 1 项计数订正为 29/29、+11~13 项；readonly v1.5 同步（+userCheck 负空间、会话悬浮、登录页限流提示） |
| v1.8 | 2026-11-30 | rule_added / copy_revision | 登记轮（数据源 api-account-auth.md v2.3 3.4「审计动作码中文释义」，主会话安排其他批次审计动作码登记）：**4.3 审计日志**动作释义数据源明确为跨模块汇总字典并补入 14 个其他模块码（容器终端 2 / 防火墙 6 / 备份任务 2 / 站点 4），核对 panel_session_timeout_changed 与 dbt_credential_refreshed 在表内，补记 recovery_codes_generated；筛选「动作」下拉选项改为字典全部已登记码（订正原「15 动作码常量」陈旧计数）；列 tooltip 同源、表外码不出 tooltip；第 3 节 +auditActionLabel 标签映射行（非枚举池条目，S8 不适用）；第 8 节 +第 14 项自查；**Action/字典枚举/路由/负空间零变化（S7 29↔29）**；readonly v1.6 同步数据源指针 |
| v1.9 | 2026-11-30 | interface_changed | 用户裁决落实（数据源 api-account-auth.md v2.3 §4.6）：**Action recoveryCount 路径订正** GET /auth/recovery-codes → **GET /auth/recovery-codes/count**（原两段式不符三段式 G1-08/M2；请求/响应形状不变，Action 名称与前端调用方 `RecoveryCard.vue` 不变，仅 `api/auth.ts` 的 `recoveryCount()` 内路径改写；前后端同版本发布，旧路径不留）；第 2 节路径同步；Action/字典/路由/负空间零变化（S7 29↔29）；释义表等数据源指针随 api v2.2；readonly v1.7 同步；2026-11-30 订正（不升版）：①头部「组件体系」由「无激活栈 profile」改为 go-vue3 现状口径；②4.3 释义表随 api v2.2 字典补入 app-mgmt / env-mgmt 各 1 码（修改健康检查设置 / 保存环境配置），其他模块码 14→16；**2026-12-01 Gate 1 订正（不升版本）**：W-04 第 1 节 RATE_LIMITED 行 api-panel-core 指针 v3.0→v3.2；W-05 第 8 节第 8 项理由改「go-vue3 栈未定义 Scm* 组件体系，选型为 Naive UI」；W-07 4.2 会话清单字段名订正为 `id`/`current`（对齐 api 4.2.4 与前端类型）；I-04 第 9 节 FX 说明「10 项自查」改 14 项、第 3 节字典偏差声明由「待 Gate 1 复核」改为已复核结论；I-07 4.1 用户名查重交互 +「提交期间」行（提交期间跳过失焦查重）；数据源指针随 api v2.3（W-08 会话时长生效语义为 api 侧规则，本页无会话时长设置 UI——设置页文案落点在 PageSpec panel-core Card 7，随其 Gate 1 轮同步）；2026-12-01 Gate 1 W-01 落实（不升版本）：4.3「动作」筛选改 NSelect filterable+tag（字典 170 码作建议项、表外码可自由输入——建议②采纳）；释义表随 api v2.4 收齐全量 170 码；第 8 节第 14 项同步；数据源指针随 api v2.4；2026-12-01 Gate 1 订正（不升版本，W-06）：数据源指针与释义计数随 api v2.5（字典 170→173 码，+panel-core 面板证书生命周期三码 panel_cert_deployed/panel_cert_detached/panel_https_forced_off），4.3 补前端常量 AUDIT_ACTION_TEXT（auditActionLabel）随 v2.5 增至 173 的交接句，第 8 节第 14 项同步；2026-12-09 Gate 1 订正（不升版本，W-13）：数据源指针与释义计数随 api v2.6（字典 173→177 码，+env-mgmt 包与扩展管理四码），4.3 补前端常量随 v2.6 增至 177 的交接句，第 8 节第 14 项同步 |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 0.5.2 payload 发布（find 验证无 checklist.md），本节按分册 9 节结构逐节落实，并以第 8 节 14 项全局一致性自查替代可机械执行部分（2026-12-01 Gate 1 订正 I-04：原记 10 项，第 8 节现为 14 项）；全量 141 项留待 Gate 1 validation 执行。

## 增量 v1.10（2026-12-21）：v0.8.1 B4 角色与权限管理（admin 视角，⚠️A12 原设计默认待用户复核——用户 2026-12-21 已确认）

> 依据 prd-account-auth.md v1.4（FR-27~30）、api-account-auth.md v2.12 与 FL v1.4。本节是权威增量；第 1 / 2 / 3 / 4.1a / 4.4 / 4.4a / 7 / 8 / 9 节已同步（标 v1.10）。⚠️A12 **原为设计默认、待用户复核**——**用户 2026-12-21 已确认**（ADR-044，原条目文字保留）。

### 页面与入口

| 页面 / 入口 | 路由 / 形态 | 说明 |
|-------------|------------|------|
| 角色管理 | /roles（新页面，admin 专属；菜单「用户与安全 › 角色管理」仅 admin 下发） | 角色列表（内置 admin/readonly 标「内置」+ 自定义角色）+ 工具栏「新建角色」+ 行内「编辑」「删除」；权限目录在新建/编辑弹窗内按模块分组勾选 |
| 角色新建 / 编辑弹窗 | NModal（5.5 / 4.4a） | 角色名称（2~32 字必填）+ 说明（≤128 可选）+ 权限目录勾选（至少 1 项、保留权限置灰不可选、勾选管理自动含同模块查看） |
| 删除角色确认 | NPopconfirm（行内「删除」） | 内置角色行无按钮；被引用角色按钮禁用 + Tooltip 人数，服务端 AUTH_021 兜底 |
| 用户管理角色列与角色下拉 | 4.1 / 4.1a | 角色列显示 roleName；新增用户角色下拉来自 roleList（内置 + 自定义） |

### Action 计数与权限

- Action 29→34（+5：roleList / permissionList / roleCreate / roleUpdate / roleDelete）；S7 34/34；全部新写 Action 带 CSRF（roleCreate / roleUpdate / roleDelete）。
- 权限：角色管理全部 5 个 Action 为 admin 专属（保留权限 account.role.manage；readonly 与自定义角色不可达——菜单不下发 + 路由守卫 + 接口 AUTH_008 三保险）；用户列表/会话/审计日志既有权限不变（readonly 仍可看；v1.10 起按权限键判定，内置角色结果一致）。
- 错误：AUTH_019~023 与 AUTH_012 角色字段、AUTH_008 missingPermission 文案见第 1 节；内置角色不可改删的 UI 兜底（无入口）与服务端 AUTH_020 双保险。

### 跨模块提示（前端）

- authStore 增 `can(permission)`（admin 通配 / permissions.includes）；登录与会话响应的 `user.permissions` 驱动各模块写入口按钮显隐（本模块角色管理页以 `account.role.manage` 判定；用户列表新增/删除/重置以 `account.user.manage`，审计导出以 `account.audit.export`——内置 admin/readonly 界面与现状完全一致）。
- 权限变更（角色编辑）后，该角色在线用户下一次请求即按新权限判定（无需重新登录）；界面在下次刷新/进入页面时反映。
