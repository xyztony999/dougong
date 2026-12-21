# PageSpec · account-auth · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.8 |
| 状态 | 稳定（v1.8 增量 ⚠️A12 原为设计默认、待用户复核〔v0.8.1 B4〕——**用户 2026-12-21 已确认**〔ADR-044，原条目文字保留〕） |
| 最后更新 | 2026-12-21（**Gate 1 订正，不升版本**：W-08 审计字典计数改 237 码（4.3）、第 8 节检查 2 负空间改 11（逐项对应）；W-10 权限目录 38 键 / 7 保留权限口径同步；设计默认确认——用户 2026-12-21 已确认（ADR-044，原条目文字保留）；9 节变更记录 +Gate 1 订正行）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-02 审计字典计数 237→246 码（4.3）；9 节变更记录 +Gate 1 订正行）；2026-12-21（v1.8 v0.8.1 B4 角色与权限管理增量轮（admin v1.10 同步；数据源升 api v2.12 / prd v1.4 / ⚠️A12）：负空间 6→11（+roleList / permissionList / roleCreate / roleUpdate / roleDelete——角色管理仅管理员，保留权限 account.role.manage；菜单不下发、/roles 路由不可达）；用户列表角色列显示角色名称（roleName）；只读用户权限集固定为 15 个查看权限，行为与之前完全一致（含审计查看、不含导出/变更/终端/下载）；Action 计数不变（29）） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-account-auth.md v2.12 |
| 公共页定义 | 复用 admin 文档（../admin/account-auth/account-auth.md 第 5.1/5.2/5.3 节）：初始化向导、登录页、个人安全设置 |
| 边界依据 | ADR-018：全可看（含审计日志）+ 禁一切变更 + 禁 Web 终端 + 禁上传下载 |
| 组件体系 | Vue 3 + Naive UI（同 admin 文档） |

## 第 1 节 模块元信息

| 项 | 值 |
|----|-----|
| 模块编码 | account-auth |
| 业务类型 | master_data（只读视角） |
| 页面类型 | 全部 config |
| 可见页面 | login（公共）、框架（精简菜单）、user-list（只读视图）、session-list（只读视图）、audit-log-list（只读视图）、profile-self（公共复用） |
| 错误处理 | 同 admin 拦截器；AUTH_008 边界提示文案明确"只读角色禁止变更操作"（ADR-018） |

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| login / totpVerify / sessionCurrent / webauthnLoginBegin / webauthnLoginFinish / passkeyVerify / recoveryLogin | — | 同 admin 第 2 节 | 公共页复用 | 登录安全三入口两角色同等（无密码 passkey / 二因素 / 恢复码登录）；**initCheck / initWizard 由公共页引用覆盖（第 5 节引 admin 5.1/5.2），不单列（2026-12-01 Gate 1 订正 I-03）** |
| logout | POST | /auth/session/logout | 顶栏 | ✓CSRF |
| userList | GET | /auth/user/list | user-list | 只读视图 |
| sessionList | GET | /auth/session/list | session-list | 只读视图 |
| auditList | GET | /auth/audit-log/list | audit-log-list | 只读视图（ADR-018 含审计） |
| pwdChange / totpSetup / totpEnable / totpDisable / webauthnRegisterBegin / webauthnRegisterFinish / webauthnList / webauthnDelete / recoveryGenerate / recoveryCount | POST/GET | 同 admin 第 2 节 | profile-self | 自助凭证操作不受变更禁令限制（FL 附录B 行业惯例）；passkey/恢复码管理为本人自助 |

**负空间（readonly 不可见 Action，11 个，ADR-018 矩阵）**：userCreate / userDelete / userResetPwd / sessionRevoke / auditExport / **userCheck（v1.5 新增负空间——用户名可用性查重，admin 专属只读探测：新增用户为管理员专属操作、只读角色无界面入口〔只读角色本可经用户列表看到全部用户名，「枚举探测面」理由对其不成立——2026-12-01 Gate 1 订正 I-08，结论不变〕，api D-11）** / **v1.8 新增 5 个：roleList / permissionList / roleCreate / roleUpdate / roleDelete（角色与权限管理，保留权限 account.role.manage 仅内置管理员；菜单不下发、/roles 路由守卫拦截为 403 边界页、接口 AUTH_008 附缺失权限键）**——前端按 can(permission) 隐藏入口 + 后端 AUTH_008 双保险；越界直达请求返回 403 语义页提示边界原因。

## 第 3 节 字典 Key 清单

与 admin 文档第 3 节完全一致（同一 enums.ts 常量源）：panel_role / panel_user_status / session_status / session_end_reason / audit_action / audit_result / audit_source / init_status；颜色方案同源。

## 第 4 节 列表页

### 4.1 用户管理（user-list，只读视图）— 路由 /users

- 查询条件/表格列：与 admin 版 4.1 完全一致（ADR-018 全可看）；**v1.8：角色列显示角色名称（roleName；自定义角色名或内置角色中文名），与 admin 同源**。
- **差异**：无工具栏（无「新增用户」）；无操作列（operList 为空 → 不渲染 action 列）。

### 4.2 在线会话（session-list，只读视图）— 路由 /sessions

- 查询条件/表格列：与 admin 版 4.2 一致（含 v1.5：来源列悬浮查看浏览器与设备信息——userAgent 后端下发，null 时不渲染悬浮，ADR-018 全可看）。
- **差异**：无操作列（无「强制下线」按钮；current 标记列保留——字段名同 api 4.2.4，2026-12-01 Gate 1 订正 W-07）。

### 4.3 审计日志（audit-log-list，只读视图）— 路由 /audit-logs

- 查询条件/表格列/分页/详情 JSON 弹窗：与 admin 版 4.3 一致（含审计查看，ADR-018；v1.6：动作筛选选项与释义 tooltip 随 admin 4.3「审计动作码中文释义」扩展——表外码原样显示；2026-12-01 Gate 1 W-01：释义表收齐全量 170 码、筛选改 filterable+tag〔表外码可自由输入〕，同 admin 4.3；**2026-12-01 Gate 1 订正，不升版本（W-06）：随 api v2.5 字典增至 173 码**——+panel-core 面板证书生命周期三码（panel_cert_deployed / panel_cert_detached / panel_https_forced_off），只读呈现语义不变）；**2026-12-09 Gate 1 订正，不升版本（W-13，v0.7.1 环境包管理）：随 api v2.6 字典增至 177 码**——+env-mgmt 包与扩展管理四码（env_package_install_started / env_package_upgrade_started / env_package_uninstall_started / env_package_task_finished），只读呈现语义不变；**Gate 1 订正（2026-12-21，W-08）：随 api v2.8→v2.12 字典增至 237 码（180→199→212→221→237，B4 +16 码：account-auth 3 / env-mgmt 1 / firewall 12），只读呈现语义不变；**B5 Gate 1 订正（2026-12-21，W-02）：随 api §3.4 字典 237→246 码（+9），只读呈现语义不变。
- **差异**：无工具栏（无「导出 CSV」——解释性决策：导出视为数据取出，从紧把握，FL 附录B）。

## 第 5 节 表单页

- **登录页 / 初始化向导 / 个人安全设置**：与 admin 版第 5.1/5.2/5.3/5.4 节定义完全一致（公共页，readonly 文档不重复定义；修改密码/TOTP/passkey/恢复码为自助凭证操作，不受变更禁令限制；登录页 passkey 按钮按环境支持度显示，v1.2 随 admin v1.4）。

## 第 6 节 详情页

无独立详情路由（同 admin，行内弹窗承载）。

## 第 7 节 路由定义

| 路由 | meta | 与 admin 差异 |
|------|------|--------------|
| /login、/init-wizard、/profile | 同 admin | 无 |
| /users、/sessions、/audit-logs | `{requiresAuth:true}` | 同路由只读渲染（按权限键 can(permission) 分支；内置 readonly 权限集与之前一致） |
| /roles（v1.8） | 不适用 | 只读不可达（权限 account.role.manage 仅内置 admin；路由守卫 → 403 边界页） |
| 菜单 | 同四项 | 无管理动作入口；**v1.8：角色管理菜单不下发（保留权限）** |

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action 与 admin 文档/API 文档一致，无 readonly 专属虚构接口 | ✅ |
| 2 | 负空间 11 个 Action 与 ADR-018 边界矩阵逐项对应（v1.5 +userCheck 1 项；v1.8 +角色管理 5 Action：roleList / permissionList / roleCreate / roleUpdate / roleDelete——保留权限 account.role.manage 仅内置 admin） | ✅ 第 2 节 |
| 3 | 只读视图与 admin 视图共用列定义（无列差异、仅按钮差异） | ✅ |
| 4 | CSRF/token 纪律同 admin（第 8 节 3/4 项） | ✅ |
| 5 | 自助凭证操作纳入范围且标注依据 | ✅ 第 2 节 |
| 6 | 字典同源 enums.ts | ✅ |
| 7 | 登录安全自助 Action（passkey/恢复码）两角色同等，未误入负空间 | ✅ 第 2 节 |
| 8 | v1.8：负空间 6→11（+角色管理 5 Action）；角色管理页 /roles 与菜单对只读不可达；用户列表角色列 roleName 只读可见；内置只读权限集=15 查看键（无变更/导出/终端/下载）与变更前逐项一致 | ✅ 第 2 / 4 / 7 节 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.8（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | content_changed | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21，W-02）**：4.3 审计字典计数 237→246 码（+9，随 api-account-auth.md §3.4）；只读呈现语义不变；头部最后更新同步；Action / 负空间零变更 | 4.3 / 9 节 / 头部 |
| v1.8（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B4-2026-12-20.md，用户裁定 2026-12-21）：**W-08**——4.3 审计字典计数改 237 码（+v2.8~v2.12 增量）、第 8 节检查 2 负空间改 11（+userCheck 1 + 角色管理 5，逐项对应）；**W-10**——权限目录 38 键 / 7 保留权限（含 site.cert_export 与 terminal.use）口径同步；**设计默认确认**——状态行 / 最后更新 / 增量节注 / 变更记录同步为「用户 2026-12-21 已确认」（ADR-044）；Action / 字段零变更 |
| v1.8 | 2026-12-21 | action_added（负空间）+ content_changed | v0.8.1 B4 角色与权限管理增量轮（admin v1.10 同步；数据源升 api v2.12 / ⚠️A12 原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-044，原条目文字保留〕）：①**负空间 6→11**（+roleList / permissionList / roleCreate / roleUpdate / roleDelete——角色管理仅内置 admin，保留权限 account.role.manage；菜单不下发、/roles 路由拦截、AUTH_008 兜底）；②用户列表角色列显示 roleName；③只读可读内容不变（用户列表/在线会话/审计日志/公共页），内置 readonly 权限集=15 查看键、行为与之前完全一致；④第 8 节 +第 8 项 |
| v1.0 | 2026-11-12 | initial | 首次生成：只读视角 3 列表页（去操作列/导出）+ 公共页引用；负空间 5 Action 标注 |
| v1.1 | 2026-11-16 | copy_revision | 增量 D4 随 admin v1.3：侧栏「用户与安全」分组只读可达（用户管理只读视图/在线会话/审计日志/个人安全设置，两角色同组）；顶栏标题=当前页面标题（D-P18）；列表加载失败态 NAlert+重试同 admin 规范；负空间与 Action 零变化 |
| v1.2 | 2026-11-28 | interface_added | 登录安全增量随 admin v1.4/api v1.3~v1.4：公共页引 admin §5.4（登录页 passkey 无密码/二因素/恢复码三入口；个人安全 Passkey 卡与恢复码卡）；第 2 节 Action 补齐 10 个登录安全动作（登录侧 3 + profile-self 侧 7，均两角色同等自助）；负空间仍 5 个（登录安全不含 admin 专属动作）；字典/路由零变化 |
| v1.3 | 2026-11-28 | structural | 随 admin v1.5 登录页分段切换改版：公共页引用（admin 第 5.1/5.2/5.3/5.4 节）自动承载——三方式分段切换、passkey 指纹主按钮、二因素步骤独占区与「返回重新登录」对 readonly 同样生效（登录方式与二因素属公共认证流，无角色差异）；Action/负空间零变化 |
| v1.4 | 2026-11-28 | structural | 随 admin v1.6 恢复码降级：公共页引用自动承载——恢复码移出分段条，经「登录遇到问题？用恢复码登录」进入独立恢复态（两角色同等自助）；Action/负空间零变化 |
| v1.5 | 2026-11-30 | interface_added / field_added | v0.7 迭代增量 D4 随 admin v1.7（数据源 api-account-auth.md v2.0 §4.7，B5/E1）：**负空间 5→6（+userCheck 用户名可用性查重，admin 专属——防用户名枚举）**；4.2 在线会话来源列悬浮查看浏览器与设备信息同 admin（userAgent 后端下发，null 不渲染）；公共页引用自动承载——登录页访问频次超限提示（scope=auth 页面级「尝试次数过多，请在 N 秒后重试」倒计时、登录入口禁用、不自动重试、与账户锁定文案可区分；两角色同受认证入口更严阈值约束）、个人安全设置 TOTP 绑定时间展示（totpConfirmedAt 后端下发）；第 8 节自查 2 同步；3 只读 Action 与 10 自助 Action 不变（面板会话面 21 接口 = 15 两角色/自助 + 6 负空间）；字典/路由零变化。另：本表 v1.4 行此前排在 v1.3 行之前，本轮订正为时间顺序 |
| v1.6 | 2026-11-30 | rule_added | 随 admin v1.8（数据源 api-account-auth.md v2.1 3.4「审计动作码中文释义」）：4.3 审计日志动作筛选选项与列 tooltip 释义扩展自动承载（+14 个其他模块码；表外码原样显示、不虚构）；Action/负空间/字典枚举/路由零变化（面板会话面 21 接口 = 15 + 6 不变） |
| v1.7 | 2026-11-30 | interface_changed | 随 admin v1.9 / api v2.2：自助 Action recoveryCount 路径订正为 GET /auth/recovery-codes/count（原 GET /auth/recovery-codes 两段式；两角色同等自助，第 2 节引 admin 第 2 节定义自动承载，路径同改）；旧路径不留；Action/负空间/字典枚举/路由零变化（面板会话面 21 接口 = 15 + 6 不变）；2026-12-01 Gate 1 订正（不升版本）：I-03 头部「可见页面」补 user-list（只读视图，正文 4.1 与第 7 节既有）、Action 表补 initCheck/initWizard「由公共页引用覆盖，不单列」注；I-08 负空间 userCheck 理由订正（同 api D-11）；数据源指针随 api v2.3；W-07 4.2 差异行字段名同步为 current（对齐 api 4.2.4）；2026-12-01 Gate 1 W-01 落实（不升版本）：4.3 动作筛选随 admin 改 filterable+tag、释义表收齐全量 170 码（只读呈现语义不变）；数据源指针随 api v2.4；2026-12-01 Gate 1 订正（不升版本，W-06）：数据源指针随 api v2.5、释义计数随字典 170→173 码（+panel-core 面板证书生命周期三码），只读呈现语义不变；2026-12-09 Gate 1 订正（不升版本，W-13）：数据源指针随 api v2.6、释义计数随字典 173→177 码（+env-mgmt 包与扩展管理四码），只读呈现语义不变 |

> FX 清单执行方式同 admin 文档第 9 节注记（清单文件未随 payload 发布，按 9 节结构落实 + 第 8 节自查；全量留待 Gate 1）。

## 增量 v1.8（2026-12-21）：v0.8.1 B4 角色与权限管理（只读视角，⚠️A12 原设计默认待用户复核——用户 2026-12-21 已确认）

> 依据 prd-account-auth.md v1.4、api-account-auth.md v2.12 与 admin PageSpec v1.10。本节是权威增量；第 2 / 4 / 7 / 8 / 9 节已同步（标 v1.8）。

- **负空间（+5，合计 11）**：roleList / permissionList / roleCreate / roleUpdate / roleDelete——角色管理为管理员保留权限（account.role.manage），只读用户无角色管理菜单与页面（/roles 不可达）；接口 AUTH_008 附缺失权限键兜底。
- **只读可见性**：用户列表角色列显示角色名称（roleName，自定义角色名称或内置角色中文名）；用户管理、在线会话、审计日志、个人安全设置的全部既有只读/自助能力不变。
- **行为不变声明**：内置 readonly 角色固定持有 15 个查看权限（含审计查看；无变更、无导出、无终端、无上传下载）；v1.10 权限模型上线后只读用户界面与接口可达范围与之前逐项一致。
- **跨模块**：前端以 can(permission) 取代 role==='admin' 判定写入口，内置 readonly 的 permissions=15 个查看键，故所有模块对只读用户的按钮/操作列负空间与既有 PageSpec 完全一致。
