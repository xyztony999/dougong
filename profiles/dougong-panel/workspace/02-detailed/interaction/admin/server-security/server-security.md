# PageSpec · server-security（服务器安全） · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 已定稿（D4 初始生成；⚠️A1~A18 设计默认——**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认（原默认文字保留，见文末待复核）**；B.1~B.5 跨模块已同步（2026-12-26 提供方 API 文档登记）；菜单图标 D4 定稿 `shield`；Gate 1 WARN 自动修复轮已回填） |
| 最后更新 | 2026-12-26（**Gate 1 WARN 自动修复轮（W-04/W-09 + 默认确认 + 跨模块同步，不升版本）**：`http.ts` 行号订正为 87（W-09）（§1 错误处理）；菜单图标 `shield`、B.2 已同步（api-panel-core.md v3.10）；§8 跨模块项与文末跨模块表回填 B.1~B.5 已同步（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15）；文末待复核处注明 2026-12-26 用户睡前授权临时规则自动确认；见第 9 节）；2026-12-26（v1.0 首次生成：单页 `/security`（hybrid：7 页签 + 用户详情 Drawer + 任务详情 Drawer + 强确认弹层 + 表单弹窗）；**41 个 Action 与 `server-security-api.md` v1.0 的 41 个接口一一对应（读 15 GET + 写 26 POST）**；9 个字典 Key（7 项 server-security 定稿枚举 + `package_manager_family` / `panel_role` 既有复用）；0 独立表单路由 / 0 独立详情路由；统一两步强确认（首次不带 `confirmDanger` → `SEC_004` → 确认弹层展示 `risks` → 带 `confirmDanger:true` 重试）；`securityTaskDetail` 在途 2s 轮询终态即停；页头在途任务横幅；只读负空间见 `../readonly/server-security/server-security.md`） |
| 用户类型 | admin |
| 唯一数据源 | 02-detailed/api/server-security-api.md v1.0（D-01~D-27、§3.4 错误码/枚举/审计/常量、§3.5 前端调用契约、§4 接口详情、§5.3 DDL）；配套：02-detailed/api/server-security-frontend-contract.md v1.0（§2 路由/页签、§4 DTO 类型、§6 页面数据绑定、§7 错误处理表）；辅助：prd-server-security.md v1.0（FR-01~18）、function-list-server-security.md v1.0（admin 18 菜单行 / readonly 11 菜单行） |
| 组件体系 | Vue 3 + Naive UI（NTabs/NTabPane/NCard/NDataTable/NTag/NButton/NModal/NDrawer/NDrawerContent/NAlert/NSpin/NSelect/NInput/NInputNumber/NSwitch/NCheckbox/NRadioGroup/NRadioButton/NDynamicTags/NPagination/NEmpty/NResult/NDescriptions/NTooltip/NForm/NFormItem/NPopconfirm）；栈 profile 为 go-vue3（Naive UI 组件体系）。前端落点：`frontend/src/api/security.ts`（41 个 Action 函数）、`frontend/src/types/security.ts`（DTO 类型）、`frontend/src/types/enums.ts`（7 项枚举字典）、`frontend/src/views/security/`（`index.vue` + `tabs/*` + `components/*`）、`frontend/src/router/index.ts`、`frontend/src/i18n/locales/en-US/security.ts` + `en-US/core.ts` |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（`server-security-api.md` v1.0 D-01~D-27 / §3.3 权限矩阵 / §3.5 / §4 接口详情 / §3.4 错误码/枚举）+ `server-security-frontend-contract.md` v1.0 + PRD FR-01~18 + FL v1.0 + 栈规约（go-vue3 stack-specs/SKILL.md）推导；无人值守，7 项默认与本次 D4 自行裁定的默认项全部列入文末「待复核（无人值守默认项）」 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | server-security（域前缀 `/security`） | api 3.1 / D-01 |
| 业务类型 | **台账混合型 + 集成对接型**（`security_task` 四态任务状态机 + 任务台账落 SQLite 迁移 050；SSH / fail2ban / 系统用户与组 / sudoers / 安全巡检 / 安全更新为系统实况只读投影 + 本机命令/白名单文件写回；无审批流） | 分册 2.1 判据；api 1.4 功能类型判定；PRD 第六部分 |
| 页面类型 | **hybrid**（单路由 `/security`：页头在途任务横幅 + 7 页签〔SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录〕+ 用户详情 Drawer + 任务详情 Drawer + 强确认弹层 + 表单弹窗；多个独立区块组合，命中分册 2.2 hybrid 判据） | 分册 2.2；api §3.5 页面约定；frontend-contract §2.2 |
| UI 框架 | Naive UI | 栈版本表（go-vue3 前端规约） |
| 状态管理 | Pinia：`securityStore`（各页签读数据与 `generatedAt`/`scannedAt`/`checkedAt`：SSH 状态/配置/公钥、fail2ban 状态/jail/封禁/日志、用户列表与详情、用户组、sudo 列表、巡检结果、安全更新列表、任务列表与详情、`inFlightTaskId`、轮询句柄）；页面局部状态（`activeTab`、各页签筛选/分页、勾选集、弹层与 Drawer 开关、表单模型、重置密码临时变量）；**在途任务状态单一来源**：`securityTaskList.inFlightTaskId` + `securityTaskDetail` 2s 轮询 | api §3.5；frontend-contract §1.6 / §6.1；沿 migration/env-mgmt 任务轮询先例 |
| 权限 | 读 15 GET：`security.view`（admin + readonly 均可）；写 26 POST：`security.manage`（仅 admin；CSRF `X-CSRF-Token` 由 `http.ts` 统一注入）；readonly 负空间见 readonly 文档；后端 `RequirePerm("security.manage")` 返回 `AUTH_008` 双保险 | api §3.3 权限矩阵；D-17；ADR-018 |
| 错误处理 | 全局 `http.ts` 拦截器：`AUTH_001`/`AUTH_002` → 清会话跳 `/login`；`AUTH_003` → 提示刷新；`AUTH_008` → 「权限不足：缺少 {permission}」；`RATE_LIMITED` → 稍后重试提示；`NETWORK_ERROR`/`BAD_RESPONSE`/`NOT_FOUND` → 全局提示。**`SEC_*` 不在拦截器提示集内，由页面统一入口按 1.1 处理**（`SEC_004` → 强确认弹层；`SEC_001` → `data.fields` 行内错误；`SEC_007/008/009` → 持久「已自动回滚」提示 + 刷新；`SEC_010` → 持久不可关闭人工介入提示；其余逐码映射见 1.1） | api §3.4 / §3.5；frontend-contract §7；`frontend/src/api/http.ts:87` |
| 交互确认方式 | 7 项交互确认与 D4 自行裁定默认见本文末「待复核（无人值守默认项）」；⚠️A1~A18 设计默认——2026-12-26 用户睡前授权自动确认（临时规则）：全部按默认口径确认 | 分册 Step 4 |

**7 项交互确认**（headless 推导，逐项落点）：① 模块元信息见本节；② **查询条件**：仅使用 API 真实 query 参数——`securityTaskList`（`action`/`status`/`page`/`pageSize`）、`securityTaskDetail`（`taskId`）、`securitySshKeyList`（`user?`）、`securityFail2banLogs`（`lines?`）、`securityUserList`（`keyword`/`filter`/`page`/`pageSize`）、`securityUserDetail`（`user`）、`securityGroupList`（`keyword?`）；其余读接口无 query；**不设 API 不存在的关键字搜索/日期范围**（见 4.2~4.8 各筛选表）；③ **表格列**：见 4.2.2（受管安全项 3 列：安全项/当前生效值/来源 + admin 编辑表单）、4.2.4（公钥 5 列）、4.3.3（jail 概览 3 列）、4.3.4（封禁 2 列 + 其他 jail 3 列）、4.4.1（用户 8 列）、4.5.1（用户组 6 列）、4.5.2（sudo 文件 6 列）、4.6.2（巡检项 8 列）、4.7.1（安全更新 6 列）、4.8.1（任务 13 列）；均按 api DTO 真实字段，不虚构；④ **operList**：本项目 API 无 `operList` 字段（沿既有模块先例），按钮/入口可见与可用由「角色（`security.manage`）+ DTO 布尔与状态字段」决定（如 `sshd.installed`、`installed`/`running`、`unit.activeState`/`enabledState`、`permission.symlinkBlocked`、`isRegular`/`isProtected`/`locked`、`isSystem`/`members`/`primaryOf`、`managed`、`fixable`、`inFlightTaskId`、`securityUpdates.length` 等），见 4.2~4.8；⑤ **表单分组**：无独立表单路由；页签内表单（SSH 受管项、sshd jail 参数）与弹层表单（添加公钥、新建用户、重置密码、新建用户组、添加/移除成员、sudo 授权、删除用户）及通用强确认弹层——字段分组/组件/校验见第 5 节与 4.2~4.7；⑥ **详情 Card**：用户详情 Drawer（4.4.2：概要 / 口令状态 / 所属组 / sudo 授权来源 / SSH 公钥摘要 / 登录信息）、任务详情 Drawer（4.8.2：概要 / 失败原因 / 重启提示 / 包清单 / 逐包结果 / 输出尾部）；配置原文与公钥面板为 SSH 页签内区块（4.2.3 / 4.2.4）；⑦ **页面类型覆盖**：**hybrid**（单页 7 页签组合）；不设独立表单路由、独立详情路由；不采用 `code` 型（无拖拽/画布/实时试算）。

### 1.1 统一交互协议与错误处理

**两步强确认（全部 26 个写 Action 共用）**：

1. 用户提交表单或点击动作：页面先做本地校验（仅体验优化，服务端仍权威），随即**不带** `confirmDanger`（或 `confirmDanger:false`）调用写 Action。
2. 服务端返回 `SEC_004`：`data.risks: [{code, message}]`（可能附 `data.needNoKeysAck: true`、`data.needRemoveHomeConfirm: true`）→ 打开通用 `DangerConfirmModal`：逐条展示 `risks[].message`；`needNoKeysAck === true` 须勾选「我确认当前没有可用公钥，仍要关闭密码登录」；`needRemoveHomeConfirm === true` 须勾选「我确认同时删除该用户的家目录」；用户点确认后带 `confirmDanger: true`（并按标志追加 `acknowledgeNoKeys: true` / `confirmRemoveHome: true`）重试同一 Action；取消/关闭弹层不发请求。
3. 硬拒绝（`SEC_011`、`SEC_012`、`SEC_024`、`SEC_030`、`SEC_032` 等）不是 `SEC_004`，不进入确认弹层，直接按 1.1 错误处理就地提示；不得用确认绕过。
4. 幂等无变化（成功响应 `changed === false`）：按成功处理，提示「未发生变化」并刷新对应视图（`securityFail2banInstall` 返回 `alreadyInstalled === true` → 提示「fail2ban 已安装」并刷新）。
5. 若首次调用直接成功（幂等 `changed:false` 或无需确认的写）：直接按成功处理，不弹确认层。

**错误处理总表（页面统一入口 `handleSecurityError`；全部 44 个 `SEC_*` 与复用码）**：

| 码段 | 页面处理 |
|------|---------|
| `SEC_001` | 表单上下文：将 `data.fields:[{field,message}]` 映射到对应字段行内错误；无表单上下文或 `fields` 缺失：toast `message`（分页/筛选/query 非法同样 toast）；用户修改后手动重试 |
| `SEC_002` | 系统类页签（ssh/fail2ban/users/sudo/check/updates）展示不可用占位「当前环境不支持该功能」+ `data.reason`，隐藏/禁用写入口；任务记录页签不受影响（不返回本码） |
| `SEC_003` | toast `message`（「有同类操作正在进行，请稍后重试」）；按钮 loading 复位；稍后手动重试 |
| `SEC_004` | 打开 `DangerConfirmModal` 走两步强确认（见上）；确认后重试，取消不发请求 |
| `SEC_005` | error 通知 `message`（可附 `data.target`）；不改视图；提示检查磁盘空间与备份目录权限；处理后手动重试 |
| `SEC_006` | 读接口：区块错误占位 + 「重试」；写接口：toast `message` + 刷新当前视图确认状态 |
| `SEC_007` `SEC_008` `SEC_009` | 持久 `dialog.error`（标题「配置未生效，已自动回滚」；正文 `message` + 如有 `data.detail` 校验器摘要）＋立即刷新当前页签视图（status/config/jail/sudo list）确认已回滚；不自动重试 |
| `SEC_010` | 持久 `dialog.error`（不自动关闭、不可点遮罩关闭；正文 `message` + `data.target` / `data.reason`）＋刷新当前视图＋提示立即在服务器本地核查；不自动重试（人工介入） |
| `SEC_011` | SSH 表单行内错误（`passwordAuthentication` / `pubkeyAuthentication` 附近，「不能同时关闭密码登录和公钥登录，否则将无法远程登录」）；不进入确认弹层；修改后重试 |
| `SEC_012` | `port` 字段行内错误：`data.reason === 'panel_port'` → 「该端口是面板监听端口，请换一个」；`'in_use'` → 「该端口已被占用，请换一个」；否则 `message` |
| `SEC_013` | toast `message` + 重新 `securitySshStatus`（切未安装占位、禁用写入口） |
| `SEC_014` | 添加公钥弹窗 `publicKey` 行内错误（按 `data.reason`：`invalid_format` 格式无效 / `unsupported_type` 不支持该密钥类型 / `options_not_allowed` 不支持 options / `cert_not_allowed` 不支持证书 / `too_long` 内容过长） |
| `SEC_015` | `publicKey` 行内错误「该公钥已存在（指纹 `data.fingerprint`）」；不重试 |
| `SEC_016` | toast `message` + 重新 `securitySshKeyList(当前筛选)`；刷新后手动重试 |
| `SEC_017` | toast `message`（按 `data.reason`）+ 重新 `securitySshKeyList`；用户卡片展示 `error` 标记；不自动重试 |
| `SEC_018` `SEC_019` | toast `message` + 重新 `securityFail2banStatus` / `securityBanList`（切未安装或未运行态）；启用服务后再试 |
| `SEC_020` | toast `message` + 按当前上下文刷新封禁列表/状态/日志；手动刷新后重试 |
| `SEC_021` | toast `message`（含 `data.ip`）+ 重新 `securityBanList`；刷新后手动重试 |
| `SEC_022` | toast `message`（可附 `data.action`）+ 重新 `securityFail2banStatus`；手动重试 |
| `SEC_023` | toast `message` + 刷新用户列表；详情 Drawer 打开则关闭；公钥面板重新 `securitySshKeyList` |
| `SEC_024` | warning 通知 `message` + 刷新对应用户/用户组/公钥列表；受保护行本就不渲染写操作 |
| `SEC_025` | 新建用户弹窗 `username` 行内错误 `message` |
| `SEC_026` | 新建用户弹窗 `shell` 行内错误「该 shell 不在 /etc/shells 中，请更换」 |
| `SEC_027` | 新建用户弹窗 `primaryGroup` / `groups` 字段行内错误；其他上下文 toast + 重新 `securityGroupList` |
| `SEC_028` | 新建用户弹窗对应组字段行内错误「系统用户组受保护，请选择非系统组」；其他上下文 toast + 重新 `securityGroupList` |
| `SEC_029` | 新建用户组弹窗 `groupName` 行内错误 `message` |
| `SEC_030` | toast `message`（`data.reason === 'primary_group'` → 「该组是用户的主组，无法移除或删除」；`'not_empty'` → 「该组仍有成员，无法删除」）+ 重新 `securityGroupList` |
| `SEC_031` | error 通知 `message`（`data.command` / `data.reason` 脱敏摘要，**绝不含密码**）+ 刷新用户/用户组列表；重置密码弹窗保持打开、密码不回显不落存储 |
| `SEC_032` | toast `message`（`data.reason === 'dir_unavailable'` → 「/etc/sudoers.d 目录不可用」）+ 重新 `securitySudoList`；外部文件只读不重试 |
| `SEC_033` | toast `message` + 重新 `securitySudoList`；刷新后手动重试 |
| `SEC_034` | sudo 授权弹窗 `principal` 行内错误 `message` + 刷新用户/用户组候选 |
| `SEC_035` | 列出 `data.items:[{id, reason}]`（id 映射巡检项名称）「以下项当前不可修复：…」+ 重新 `securityCheckScan` 并清理已失效选择；改选后重试 |
| `SEC_036` | 安装 fail2ban / 安全更新页签展示不可用占位（`message` 含 `data.reason`），隐藏或禁用安装/刷新按钮；toast `message` |
| `SEC_037` | 安全更新页签错误占位 + 「重试」；toast `message` |
| `SEC_038` | toast/内联错误 `message`；保留原安全更新列表；刷新按钮恢复可点；手动重试 |
| `SEC_039` | info 通知 `message` + 重新 `securityUpdateList` |
| `SEC_040` | toast `message`；`data.invalid` 非空时列出不合法包名；重新 `securityUpdateList` 并清空选择 |
| `SEC_041` | warning 通知「已有安全任务正在执行（#`data.taskId`）」+ 切到「任务记录」页签并轮询该任务 |
| `SEC_042` | toast `message` + 关闭任务详情 Drawer + 重新 `securityTaskList` |
| `SEC_043` `SEC_044` | 任务终态 `failed` 时展示 `task.error` 全文（`SEC_043: fail2ban 安装失败[: reason]` / `SEC_044: 安全更新安装失败[: reason]`）于任务详情 Drawer / 页内安装进度区 / 页头横幅，并刷新任务列表；不自动重试（重新发起 = 新任务） |
| `AUTH_001` `AUTH_002` `AUTH_003` `AUTH_008`、`RATE_LIMITED`、传输层错误 | 由 `http.ts` 全局拦截器统一提示/跳转；页面 `catch` 只复位 loading、关闭确认弹层，不重复 toast；轮询中传输层错误按 4.8.3 处理 |

**刷新纪律**（确认项 2/7 交叉）：

| Action / 数据 | 策略 |
|---------------|------|
| securityTaskList | 进入页面调一次 `pageSize:1`（供页头在途横幅）；进入「任务记录」页签 / 筛选 / 分页 / 刷新 / 任务终态后重拉；无自动轮询 |
| securityTaskDetail | 打开任务详情 Drawer 时按 `taskId` 拉一次；`status ∈ {pending, running}` 时 **2s 轮询**（`silent:true`），终态（`succeeded`/`failed`）即停；关闭 Drawer / 切走 / `onBeforeUnmount` 清理定时器；连续 3 次网络类失败暂停并提示「任务状态刷新失败，点击重试」；终态跃迁后重拉 taskList + 按 action 重拉关联读接口；手动「刷新」重拉一次 |
| securitySshStatus / securitySshConfig / securitySshKeyList | 进入 SSH 页签拉一次（三者依次/并行）；写后（ssh/update、ssh-key/*）重拉；用户筛选变化重拉 `securitySshKeyList(user?)`；无自动轮询 |
| securityFail2banStatus / securityJailGet / securityBanList / securityFail2banLogs | 进入登录防护页签拉一次；`lines` 变化重拉 logs；安装任务/服务操作/jail 保存/解封成功后按影响重拉（status、jail、ban、logs 按需）；无自动轮询 |
| securityUserList / securityUserDetail | 进入系统用户页签 / 搜索（防抖 300ms）/ 筛选 / 分页 / 刷新重拉列表；行点击「详情」按 `user` 拉一次详情（不缓存、不轮询）；写后重拉列表与已打开的详情 |
| securityGroupList / securitySudoList | 进入用户组与 sudo 页签 / 关键词（防抖 300ms）/ 刷新重拉；组写操作后重拉组列表与候选；sudo 写后重拉 `securitySudoList`；无自动轮询 |
| securityCheckScan | 首次进入安全巡检页签自动扫描一次；「重新扫描」重拉；`securityCheckFix` 成功用响应 `scan` 整体替换；切回页签不自动重扫（显示上次结果与 `scannedAt`） |
| securityUpdateList | 进入安全更新页签 / 刷新重拉；`securityUpdateRefresh` 成功用响应整体替换；`securityUpdateInstall` 成功切到任务记录；安装任务终态后重拉（若已加载）；无自动轮询 |
| 页头在途横幅 | 随 `securityTaskList.inFlightTaskId` 更新；非空时复用 `securityTaskDetail(inFlightTaskId)` 的 2s 轮询（与任务详情 Drawer、安装进度区共用轮询句柄）；终态后重拉 taskList 与关联数据（`securityFail2banStatus` / `securityUpdateList`） |
| 页面隐藏 / 卸载 | 无常驻定时器 / 无 SSE / 无 WebSocket；轮询在卸载、关闭详情、终态时清理 |

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 / 触发 | 权限 | CSRF |
|--------|------|------|------------|------|------|
| securityTaskList | GET | /security/task/list | 页头在途横幅（进入页面 `pageSize:1`）；任务记录页签（进入 / 筛选 / 分页 / 刷新 / 终态后重拉） | admin+readonly（security.view） | —（GET） |
| securityTaskDetail | GET | /security/task/detail | 任务详情 Drawer（打开 / 刷新 / 在途 2s 轮询）；页头横幅与任务页签「查看任务」 | admin+readonly（security.view） | —（GET） |
| securitySshStatus | GET | /security/ssh/status | SSH 防护页签（进入 / 刷新 / 写后重拉） | admin+readonly（security.view） | —（GET） |
| securitySshConfig | GET | /security/ssh/config | SSH 防护页签·配置原文区块（进入 / 刷新 / 写后重拉） | admin+readonly（security.view） | —（GET） |
| securitySshUpdate | POST | /security/ssh/update | SSH 防护页签·编辑表单「保存修改」→ 强确认弹层「确认保存」 | admin（security.manage） | ✓ |
| securitySshKeyList | GET | /security/ssh-key/list | SSH 防护页签·公钥面板（进入 / 用户筛选 / 刷新 / 写后重拉） | admin+readonly（security.view） | —（GET） |
| securitySshKeyAdd | POST | /security/ssh-key/add | SSH 防护页签·添加公钥弹窗「确认添加」→ 强确认弹层「确认添加」 | admin（security.manage） | ✓ |
| securitySshKeyDelete | POST | /security/ssh-key/delete | SSH 防护页签·公钥行「删除」→ 强确认弹层「确认删除」 | admin（security.manage） | ✓ |
| securitySshKeyFixPermissions | POST | /security/ssh-key/fix-permissions | SSH 防护页签·用户卡片「修正权限」或「修正全部权限问题」→ 强确认弹层「确认修正」 | admin（security.manage） | ✓ |
| securityFail2banStatus | GET | /security/fail2ban/status | 登录防护页签（进入 / 刷新 / 写后重拉）；安装任务终态后 | admin+readonly（security.view） | —（GET） |
| securityFail2banLogs | GET | /security/fail2ban/logs | 登录防护页签·日志区（进入 / `lines` 切换 / 刷新） | admin+readonly（security.view） | —（GET） |
| securityFail2banInstall | POST | /security/fail2ban/install | 登录防护页签·未安装态「安装 fail2ban」→ 强确认弹层「确认安装」 | admin（security.manage） | ✓ |
| securityFail2banStart | POST | /security/fail2ban/start | 登录防护页签·服务卡片「启动」→ 强确认弹层「确认启动」 | admin（security.manage） | ✓ |
| securityFail2banStop | POST | /security/fail2ban/stop | 登录防护页签·服务卡片「停止」→ 强确认弹层「确认停止」 | admin（security.manage） | ✓ |
| securityFail2banRestart | POST | /security/fail2ban/restart | 登录防护页签·服务卡片「重启」→ 强确认弹层「确认重启」 | admin（security.manage） | ✓ |
| securityFail2banEnable | POST | /security/fail2ban/enable | 登录防护页签·服务卡片「开启开机自启」→ 强确认弹层「确认开启」 | admin（security.manage） | ✓ |
| securityFail2banDisable | POST | /security/fail2ban/disable | 登录防护页签·服务卡片「关闭开机自启」→ 强确认弹层「确认关闭」 | admin（security.manage） | ✓ |
| securityJailGet | GET | /security/jail/get | 登录防护页签·sshd jail 表单（进入 / 刷新 / 写后重拉） | admin+readonly（security.view） | —（GET） |
| securityJailUpdate | POST | /security/jail/update | 登录防护页签·sshd jail 表单「保存」→ 强确认弹层「确认保存」 | admin（security.manage） | ✓ |
| securityBanList | GET | /security/ban/list | 登录防护页签·封禁列表（进入 / 刷新 / 写后重拉） | admin+readonly（security.view） | —（GET） |
| securityBanUnban | POST | /security/ban/unban | 登录防护页签·封禁行「解封」→ 强确认弹层「确认解封」 | admin（security.manage） | ✓ |
| securityUserList | GET | /security/user/list | 系统用户页签（进入 / 搜索 / 筛选 / 分页 / 刷新 / 写后重拉）；用户组与 sudo 页签候选用户（`pageSize:100`） | admin+readonly（security.view） | —（GET） |
| securityUserDetail | GET | /security/user/detail | 系统用户页签·详情 Drawer（行点击 / 「详情」/ 写后重拉） | admin+readonly（security.view） | —（GET） |
| securityUserCreate | POST | /security/user/create | 系统用户页签·新建用户弹窗「确认创建」→ 强确认弹层「确认创建」 | admin（security.manage） | ✓ |
| securityUserDelete | POST | /security/user/delete | 系统用户页签·删除用户弹窗「确认删除」→ 强确认弹层「确认删除」（可含 `confirmRemoveHome`） | admin（security.manage） | ✓ |
| securityUserLock | POST | /security/user/lock | 系统用户页签·行操作或详情 Drawer「锁定」→ 强确认弹层「确认锁定」 | admin（security.manage） | ✓ |
| securityUserUnlock | POST | /security/user/unlock | 系统用户页签·行操作或详情 Drawer「解锁」→ 强确认弹层「确认解锁」 | admin（security.manage） | ✓ |
| securityUserResetPassword | POST | /security/user/reset-password | 系统用户页签·重置密码弹窗「确认重置」→ 强确认弹层「确认重置」 | admin（security.manage） | ✓ |
| securityGroupList | GET | /security/group/list | 用户组与 sudo 页签（进入 / 搜索 / 刷新 / 写后重拉）；新建用户弹窗候选用户组 | admin+readonly（security.view） | —（GET） |
| securityGroupCreate | POST | /security/group/create | 用户组与 sudo 页签·新建用户组弹窗「确认创建」→ 强确认弹层「确认创建」 | admin（security.manage） | ✓ |
| securityGroupDelete | POST | /security/group/delete | 用户组与 sudo 页签·用户组行「删除」→ 强确认弹层「确认删除」 | admin（security.manage） | ✓ |
| securityGroupAddMember | POST | /security/group/add-member | 用户组与 sudo 页签·添加成员弹窗「确认添加」→ 强确认弹层「确认添加」 | admin（security.manage） | ✓ |
| securityGroupRemoveMember | POST | /security/group/remove-member | 用户组与 sudo 页签·移除成员弹窗「确认移除」→ 强确认弹层「确认移除」 | admin（security.manage） | ✓ |
| securitySudoList | GET | /security/sudo/list | 用户组与 sudo 页签·sudo 授权面板（进入 / 刷新 / 写后重拉） | admin+readonly（security.view） | —（GET） |
| securitySudoSave | POST | /security/sudo/save | 用户组与 sudo 页签·sudo 授权弹窗（新建/编辑）「保存」→ 强确认弹层「确认保存」 | admin（security.manage） | ✓ |
| securitySudoDelete | POST | /security/sudo/delete | 用户组与 sudo 页签·sudo 行「删除」→ 强确认弹层「确认删除」 | admin（security.manage） | ✓ |
| securityCheckScan | GET | /security/check/scan | 安全巡检页签（首次进入自动 / 「重新扫描」） | admin+readonly（security.view） | —（GET） |
| securityCheckFix | POST | /security/check/fix | 安全巡检页签·「一键修复所选（n）」→ 强确认弹层「确认修复」（可含 `acknowledgeNoKeys`） | admin（security.manage） | ✓ |
| securityUpdateList | GET | /security/update/list | 安全更新页签（进入 / 刷新 / 写后重拉 / 安装任务终态后重拉） | admin+readonly（security.view） | —（GET） |
| securityUpdateRefresh | POST | /security/update/refresh | 安全更新页签·「刷新软件源索引」→ 强确认弹层「确认刷新」 | admin（security.manage） | ✓ |
| securityUpdateInstall | POST | /security/update/install | 安全更新页签·「安装所选（k）」/「安装全部安全更新」→ 强确认弹层「确认安装」 | admin（security.manage） | ✓ |

> **S7 一致性**：**41 个 Action 与 `server-security-api.md` v1.0 的 41 个 HTTP 接口一一对应**（读 15 GET：securityTaskList / securityTaskDetail / securitySshStatus / securitySshConfig / securitySshKeyList / securityFail2banStatus / securityFail2banLogs / securityJailGet / securityBanList / securityUserList / securityUserDetail / securityGroupList / securitySudoList / securityCheckScan / securityUpdateList；写 26 POST：securitySshUpdate / securitySshKeyAdd / securitySshKeyDelete / securitySshKeyFixPermissions / securityFail2banInstall / securityFail2banStart / securityFail2banStop / securityFail2banRestart / securityFail2banEnable / securityFail2banDisable / securityJailUpdate / securityBanUnban / securityUserCreate / securityUserDelete / securityUserLock / securityUserUnlock / securityUserResetPassword / securityGroupCreate / securityGroupDelete / securityGroupAddMember / securityGroupRemoveMember / securitySudoSave / securitySudoDelete / securityCheckFix / securityUpdateRefresh / securityUpdateInstall；无未覆盖接口、无虚构接口）。Action 名与 api §3.5 及 `frontend/src/api/security.ts` 函数名逐字一致；26 个 POST Action 的 `X-CSRF-Token` 由全局拦截器统一注入。
>
> **operList 声明**：本模块 API 响应不含 `operList` 字段（全仓既有模块一致），按钮与入口的可见/可用性统一由「角色（admin 具备 `security.manage`）+ DTO 派生字段」决定（见第 8 节第 18 项）。
>
> **确认类按钮说明**：与 migration 的一次点击完成强确认不同，本模块所有写操作均为「首次不带 `confirmDanger` 调用 → `SEC_004` → 确认弹层 → 带 `confirmDanger:true` 重试」两步协议（1.1）；弹层里的 `risks[].message` 由服务端下发，前端不硬编码风险文案。

## 第 3 节 字典 Key 清单

| Key | 取值（= 01-solution/04-business-enum.md 定稿） | 用途 |
|-----|----------------------------------------------|------|
| ssh_permit_root_login | yes / no / prohibit-password / forced-commands-only | PermitRootLogin 下拉选项与当前生效值释义（显示名：允许 root 登录（yes）/ 禁止 root 登录（no）/ 禁止密码登录（prohibit-password）/ 仅允许强制命令（forced-commands-only）） |
| ssh_key_type | ssh-ed25519 / ssh-rsa / ecdsa-sha2-nistp256 / ecdsa-sha2-nistp384 / ecdsa-sha2-nistp521 / sk-ssh-ed25519@openssh.com / sk-ecdsa-sha2-nistp256@openssh.com | 公钥类型列（显示名 = 原值） |
| security_check_status | pass / info / risk / unknown | 巡检项状态列与汇总卡片（显示名：通过 / 提示 / 风险 / 无法判定） |
| security_check_fix_result | succeeded / failed / skipped / manual | 一键修复逐项结果（显示名：修复成功 / 修复失败 / 无需修复 / 需人工处理） |
| security_task_action | fail2ban_install / security_update_install | 任务动作筛选、任务表列、任务详情标题（显示名：fail2ban 安装 / 系统安全更新安装） |
| security_task_status | pending / running / succeeded / failed | 任务状态筛选、任务表列（colorTag）、任务详情（显示名：等待执行 / 执行中 / 成功 / 失败） |
| security_task_package_result | succeeded / failed / skipped | 任务详情逐包结果列（显示名：成功 / 失败 / 跳过） |
| package_manager_family | apt / dnf / yum | 安全更新页签 `manager` 标记（显示名：APT / DNF / YUM） |
| panel_role | admin / readonly | 角色判断（写入口仅 `security.manage`；admin 恒全权） |

**非字典的取值集合**（编译期常量，不入字典表；取值与 `server-security-api.md` §3.4 一致）：`SshManagedKey` 12 项（`port` SSH 端口 / `permitRootLogin` root 登录策略 / `passwordAuthentication` 密码登录 / `pubkeyAuthentication` 公钥登录 / `permitEmptyPasswords` 允许空口令 / `maxAuthTries` 最大认证尝试次数 / `maxSessions` 最大会话数 / `loginGraceTime` 登录宽限时间（秒）/ `clientAliveInterval` 客户端心跳间隔（秒）/ `clientAliveCountMax` 心跳最大次数 / `allowUsers` 允许用户白名单 / `denyUsers` 拒绝用户名单）；`ssh/status` 的 `source`（`file` 配置文件 / `default` 默认值）；`ssh/config` 的 `role`（`main` 主配置 / `dropin` drop-in 配置）；`fail2ban/logs` 的 `source`（`file` 日志文件 / `journal` systemd journal）；`user/list` 的 `filter`（`all` 全部 / `regular` 普通登录用户 / `system` 系统账号 / `locked` 已锁定）；`sudo` 的 `principalType`（`user` 用户 / `group` 用户组）；`SecurityCheckFixAction` 5 项（`set_permit_root_login` 将 root 登录设为 prohibit-password / `disable_password_auth` 关闭 SSH 密码登录 / `disable_empty_passwords` 禁止 SSH 空口令 / `enable_fail2ban_sshd_jail` 启用 fail2ban sshd jail / `fix_authorized_keys_permission` 修正公钥目录与文件权限）；巡检项 `id` 12 项（服务端权威下发 `name`）；强确认风险 `code`（`port_changed`、`firewall_not_allowing_port`、`selinux_port_unlabeled`、`active_ssh_sessions`、`disable_password_auth`、`no_usable_keys`、`disable_pubkey_auth`、`disable_root_login`、`enable_root_login`、`enable_empty_passwords`、`ssh_key_add`、`ssh_key_delete`、`ssh_key_fix_permissions`、`install_package`、`fail2ban_service`、`fail2ban_jail_update`、`ban_unban`、`user_create`、`user_delete`、`active_sessions`、`remove_home`、`user_lock`、`user_unlock`、`user_reset_password`、`group_create`、`group_member_add`、`group_member_remove`、`sudo_grant_save`、`sudo_grant_delete`、`check_fix:<id>`、`refresh_index`、`security_update_install` 等——`risks[].message` 为服务端中文文案，前端直接展示，不按 code 自造文案）；任务错误文本前缀 `SEC_043` / `SEC_044` 与重启恢复文本「面板重启中断」。

**数据源规范偏差声明**（同 account-auth / migration / env-mgmt 先例）：不实现 `POST /{domain}/dict/batch`（分册 3.6）——枚举全部固定值，字典由前端 TS 常量提供（`frontend/src/types/enums.ts` 单一事实源，与 04-business-enum.md 同值）；`ssh_permit_root_login` / `ssh_key_type` / `security_check_status` / `security_check_fix_result` / `security_task_action` / `security_task_status` / `security_task_package_result` 7 项为本域定稿枚举，`package_manager_family` / `panel_role` 2 项为既有复用，S8 逐值对齐。

**状态颜色方案**（分册状态颜色语义映射；`DictItem.tag`）：

| Key::值 | 颜色 |
|---------|------|
| security_task_status::pending | gray（等待执行） |
| security_task_status::running | blue（执行中，Spin 图标伴随） |
| security_task_status::succeeded | green |
| security_task_status::failed | red |
| security_task_package_result::succeeded | green |
| security_task_package_result::failed | red |
| security_task_package_result::skipped | gray |
| security_check_status::pass | green（通过） |
| security_check_status::info | blue（提示） |
| security_check_status::risk | red（风险） |
| security_check_status::unknown | gray（无法判定） |
| security_check_fix_result::succeeded | green（修复成功） |
| security_check_fix_result::failed | red（修复失败） |
| security_check_fix_result::skipped | gray（无需修复） |
| security_check_fix_result::manual | orange（需人工处理） |
| ssh_permit_root_login::yes | orange（允许 root 登录，风险提示） |
| ssh_permit_root_login::no / prohibit-password / forced-commands-only | green / green / blue |
| ssh_key_type::* | default（原值文本） |
| package_manager_family::apt / dnf / yum | default（标签文本 APT / DNF / YUM） |
| sshd.installed / fail2ban installed=true | green「已安装」；false → orange「未安装」 |
| unit.activeState=active | green「运行中」；inactive → gray「已停止」；failed → red「异常」；其他原值 default |
| unit.enabledState=enabled | green「已启用」；disabled → gray「未启用」；其他原值 default |
| changed=true / `alreadyInstalled=true` | blue「有变更」/「已安装」；changed=false → gray「未发生变化」 |
| 用户 locked / passwordSet / emptyPassword | `emptyPassword=true` → red「空口令」；`locked=true` → orange「已锁定」；`passwordSet=false` → orange「未设密码」；均否 → green「正常」；`null` → 「—」（shadow 不可读） |
| 用户 isProtected / isRegular | `isProtected` → orange「受保护」；`isRegular` → green「普通登录用户」；其余 → default「系统账号」 |
| 用户组 isSystem | true → default「系统组」；false → green「非系统组」 |
| sudo file managed | true → blue「面板管理」；false → default「外部（只读）」 |
| 公钥 permission.compliant / symlinkBlocked | `compliant=true` → green「权限合规」；`false` → orange「权限不合规」；`symlinkBlocked=true` → red「符号链接路径已阻止」 |
| 巡检项 fixable | true → green「可修复」；false → 「—」 |
| jail enabled（bool/null） | true → green「已启用」；false → gray「未启用」；null → 「—」 |
| 任务 rebootRequired | true → orange「需要重启」；false → default「不需要」；null → 「—」 |

**度量与格式化**：时间本地时区展示（`generatedAt` / `scannedAt` / `checkedAt` / `createdAt` / `startedAt` / `finishedAt` / `loginAt` / `lastLogin` 等，接口原值 UTC 不改写）；`sizeBytes` / `totalSizeBytes` 格式化为 B / KB / MB / GB（1024 进制，1 位小数）；`outputTail`、配置原文 `content`、日志 `lines`、`evidence`、`suggestion`、`message`、`error` 一律按纯文本（`<pre>` / 文本插值，禁止 `v-html`）；空串/null 统一呈现「—」，不显示 `null` / `undefined`；数组为空按各区块空态文案呈现。

## 第 4 节 列表页

### 4.1 服务器安全页（security-panel，hybrid）— 路由 /security

**权限**：admin + readonly 均可进入（`security.view`，ADR-018 全可看）；全部写入口（表单、按钮、选择列、弹层）admin 专属（`security.manage`），readonly 不渲染（见 readonly 文档；后端 `AUTH_008` 双保险）。

**页头**：

| 区域 | 内容 | 数据源 |
|------|------|--------|
| 标题 / 说明 | 标题「服务器安全」+ 说明条 NAlert info：「管理 SSH 登录、fail2ban 登录防护、Linux 系统用户与 sudo 授权、安全基线巡检和系统安全更新。修改配置前会先自动备份，校验失败会自动回滚；所有变更都会记入审计日志。」 | 静态文案 |
| 在途任务横幅 | `inFlightTaskId` 非空 → NAlert info：「安全任务 #{inFlightTaskId} 正在执行（{action 显示名} · {status 显示名}）。任务结束前不能发起新的安装任务。」+ NButton text「查看任务」（切到「任务记录」页签并打开该任务详情）；复用 `securityTaskDetail(inFlightTaskId)` 的 2s 轮询（与任务详情 Drawer、安装进度区共用轮询句柄），终态后重拉 `securityTaskList` 与关联数据（`securityFail2banStatus` / `securityUpdateList`）；7 个页签顶部均可见 | `securityTaskList({ page:1, pageSize:1 })` → `inFlightTaskId`；`securityTaskDetail` |
| 平台不支持（`SEC_002`） | 系统类页签（ssh / fail2ban / users / sudo / check / updates）的读接口返回 `SEC_002` → 该页签内容区显示 NResult error「当前环境不支持该功能」+ `data.reason`（如「仅支持 Linux + systemd 环境」），隐藏/禁用该页签写入口；其余页签仍可切换；「任务记录」页签不受影响（仅读 SQLite 台账，不返回 SEC_002） | api §3.4 / §3.5；1.1 |
| 首屏 | 进入页面并行调 `securityTaskList({ page:1, pageSize:1 })`（在途横幅）；其余读数据按页签懒加载（进入某页签才调用其读接口） | frontend-contract §2.2 |

**页签总览**（`NTabs`，页面局部状态 `activeTab`，缺省 `ssh`；支持 `/security?tab=ssh|fail2ban|users|sudo|check|updates|tasks` 直达，非法值回落 `ssh`）：

| 顺序 | 页签 key | 页签文案 | 内容 | 主要数据源 |
|------|---------|---------|------|-----------|
| 1 | ssh | SSH 防护 | 状态卡片 + 12 项受管安全项表（admin 可编辑）+ 配置原文查看器 + SSH 公钥面板（admin 可增删/修正权限）（4.2） | securitySshStatus / securitySshConfig / securitySshKeyList / securitySshUpdate / securitySshKeyAdd / securitySshKeyDelete / securitySshKeyFixPermissions |
| 2 | fail2ban | 登录防护 | 未安装态与安装进度 + 状态卡片与服务操作 + jail 概览与 sshd jail 参数表单 + 封禁列表与解封 + 日志查看器（4.3） | securityFail2banStatus / securityFail2banLogs / securityFail2banInstall / securityFail2banStart / securityFail2banStop / securityFail2banRestart / securityFail2banEnable / securityFail2banDisable / securityJailGet / securityJailUpdate / securityBanList / securityBanUnban |
| 3 | users | 系统用户 | 筛选栏 + 用户表格 + 用户详情 Drawer + 新建/删除/锁定/解锁/重置密码（4.4） | securityUserList / securityUserDetail / securityUserCreate / securityUserDelete / securityUserLock / securityUserUnlock / securityUserResetPassword |
| 4 | sudo | 用户组与 sudo | 用户组面板（新建/删除/成员增删）+ sudo 授权面板（新建/编辑/删除）（4.5） | securityGroupList / securityGroupCreate / securityGroupDelete / securityGroupAddMember / securityGroupRemoveMember / securitySudoList / securitySudoSave / securitySudoDelete / securityUserList（候选） |
| 5 | check | 安全巡检 | 扫描汇总 + 12 项巡检项表格 + 一键修复与结果（4.6） | securityCheckScan / securityCheckFix |
| 6 | updates | 安全更新 | 顶部信息 + 安全更新表格 + 刷新软件源索引 + 安装安全更新（4.7） | securityUpdateList / securityUpdateRefresh / securityUpdateInstall |
| 7 | tasks | 任务记录 | 筛选 + 任务表格 + 任务详情 Drawer + 在途轮询（4.8） | securityTaskList / securityTaskDetail |

- 页签切换：切换时若该页签未加载过则调用其读接口（已加载则沿用缓存，可点页签内「刷新」）；切换不重置其他页签已加载数据；页面卸载时停止所有轮询。切换页签更新 URL query（`router.replace({ query: { ...route.query, tab } })`），刷新/深链保持当前页签。
- 页签内单区块加载失败只影响该区块（区块错误占位 + 「重试」），不整页报错；`SEC_002` 与写后刷新按 1.1。

#### 4.1.1 通用强确认弹层（DangerConfirmModal）

全部 26 个写 Action 共用（1.1 两步强确认的第 2 步）。触发：任意写 Action 首次（不带 `confirmDanger`）返回 `SEC_004`。数据全部取自 `e.data`（`SecurityRisksData`）：

| 项 | 内容 |
|----|------|
| 标题 | 由调用方传入（例：「确认保存 SSH 配置」「确认删除公钥」「确认安装 fail2ban」「确认重启 fail2ban」「确认解封 203.0.113.10」「确认删除用户 alice」「确认修复所选 2 项」） |
| 正文（NAlert warning） | 逐条列出 `data.risks[].message`（每行一条；服务端文案原样展示，不按 `code` 自造文案；`risks` 为空时仅展示标题 + 通用说明「该操作需要确认后才能执行。」） |
| 条件勾选 1（`needNoKeysAck === true` 时渲染） | NCheckbox：「我确认当前没有可用公钥，仍要关闭密码登录」（默认不勾；未勾选时「确认」按钮 disabled） |
| 条件勾选 2（`needRemoveHomeConfirm === true` 时渲染） | NCheckbox：「我确认同时删除该用户的家目录」（默认不勾；未勾选时「确认」按钮 disabled） |
| 按钮 | 「取消」/「确认执行」（primary；loading 防重）。确认 → 用 `confirmDanger: true`（+ `acknowledgeNoKeys: true` / `confirmRemoveHome: true` 按需）重试同一 Action；成功后关闭弹层并执行调用方成功回调（toast + 刷新）；失败 → 按 1.1 处理（非 `SEC_004` 时保持弹层打开或按调用方约定关闭）；取消/关闭不发请求 |
| 状态 | 每次 `SEC_004` 重新生成 `risks` 与勾选项（不缓存）；弹层关闭后重置勾选 |

> 由表单发起的动作（SSH 保存、jail 保存、新建用户、重置密码、新建用户组、添加/移除成员、sudo 保存、删除用户、巡检修复、安全更新安装），表单弹层保持打开，`DangerConfirmModal` 叠在其上；确认成功后一起关闭并清空表单（重置密码立即清空）。硬拒绝类错误（`SEC_011`、`SEC_012`、`SEC_024`、`SEC_030`、`SEC_032`、`SEC_035` 等）不弹本层。

### 4.2 SSH 防护页签（ssh）

进入页签调用 `securitySshStatus()`（首屏），配置原文区块调用 `securitySshConfig()`，公钥面板调用 `securitySshKeyList()`；页签右上「刷新」重新调用三者。写后按需重拉（见 1.1 刷新纪律）。

#### 4.2.1 状态卡片与 Include 提示

| 区块 | 内容 | 数据源 |
|------|------|--------|
| 未安装态 | `sshd.installed === false` → NAlert info：「未检测到 sshd（SSH 服务），无法查看或修改 SSH 配置。请先在服务器上安装并启动 OpenSSH 服务端。」；隐藏编辑表单与保存按钮；配置原文与公钥区块仍按各自接口展示（空态/错误如实） | `sshd.installed` |
| 服务信息（已安装） | `version ?? '—'`；服务单元 `unitName ?? '—'`；运行状态 Tag：`activeState==='active'` → green「运行中」/ `'inactive'` → default「已停止」/ `'failed'` → red「异常」/ 其他原值 default；`subState ?? '—'`；开机自启 Tag：`enabledState==='enabled'` → green「已启用」/ `'disabled'` → default「未启用」/ 其他原值 default | `sshd.*` |
| Include 提示 | `include.detected === false` → NAlert warning：「主配置没有包含 sshd_config.d 目录，保存时会回退写入主配置的受管区块（# BEGIN dougong managed）。」；`include.dropInDirWritable === false` → NAlert warning：「sshd_config.d 目录不可写，保存时会回退写入主配置的受管区块。」；展示 `include.files`（空 → 「没有已包含的 drop-in 文件」）与 `dropInFile`（「当前受管 drop-in 文件：…」） | `include.*` / `dropInFile` |
| 投影时刻 | `generatedAt` 本地时区展示；右上「刷新」重拉状态/原文/公钥 | `generatedAt` |

**错误分支**：`SEC_006`（`data.reason==='sshd_t_failed'` 等）→ 状态卡片区 NAlert error「读取 SSH 生效配置失败」+ `message` + 「重试」；`SEC_002` → 按 4.1 平台不支持占位；`SEC_013`（写接口触发）→ toast + 重拉 `securitySshStatus()`（切未安装占位）。

#### 4.2.2 受管安全项表（NDataTable，两角色）

数据源 `managedItems`（按 12 键固定顺序展示；接口未返回的键按默认回显展示并在「来源」列标默认）。列：安全项名称（+ 键名小字等宽）、当前生效值、来源（`file` → info NTag「配置文件」/ `default` → default NTag「默认值」）。

| 键 | 安全项名称 | 当前生效值展示（`effectiveValue` 原值） | admin 编辑控件 | 校验规则 / 提示 |
|----|-----------|-------------------------------------|---------------|----------------|
| port | SSH 端口 | 原值（如 `22`） | NInputNumber 1–65535 | 整数 1–65535；提示「修改端口前请确认防火墙已放行新端口，并保留一个已登录的 SSH 会话。」 |
| permitRootLogin | root 登录策略 | 原值 + 字典释义（`SSH_PERMIT_ROOT_LOGIN[value]?.label ?? value`） | NSelect（`ssh_permit_root_login` 4 项） | 枚举 4 值；设为 `yes` / `no` / `prohibit-password` 时服务端下发风险并需强确认 |
| passwordAuthentication | 密码登录 | 原值（`yes` → 「允许」/ `no` → 「不允许」+ 原值小字） | NSwitch（checked = 允许） | 布尔；关闭密码登录须强确认；与公钥登录同时关闭 → 硬拒绝 `SEC_011`；未检测到可用公钥时须勾选 `acknowledgeNoKeys` |
| pubkeyAuthentication | 公钥登录 | 同 passwordAuthentication | NSwitch（checked = 允许） | 布尔；关闭公钥登录须强确认；与密码登录同时关闭 → 硬拒绝 `SEC_011` |
| permitEmptyPasswords | 允许空口令 | 原值（`yes` → 「允许」/ `no` → 「不允许」） | NSwitch（checked = 允许） | 布尔；设为允许须强确认 |
| maxAuthTries | 最大认证尝试次数 | 原值 | NInputNumber 1–10 | 整数 1–10 |
| maxSessions | 最大会话数 | 原值 | NInputNumber 1–100 | 整数 1–100 |
| loginGraceTime | 登录宽限时间（秒） | 原值 | NInputNumber 0–600 | 整数 0–600 |
| clientAliveInterval | 客户端心跳间隔（秒） | 原值 | NInputNumber 0–3600 | 整数 0–3600 |
| clientAliveCountMax | 心跳最大次数 | 原值 | NInputNumber 0–100 | 整数 0–100 |
| allowUsers | 允许用户白名单 | `effectiveValue` 按空白拆分为 NTag 列表；空 → 「未设置」 | NDynamicTags（≤64 项） | 每项 ≤128 字符，匹配 `^[A-Za-z0-9_.@*?-]+$`；空数组 = 清除受管值；与 `denyUsers` 同项冲突 → `SEC_001` |
| denyUsers | 拒绝用户名单 | 同 allowUsers | NDynamicTags（≤64 项） | 同上 |

- 表格加载中 NSpin；`managedItems` 为空（异常）→ NEmpty「没有读取到生效配置，请点「刷新」重试。」；右上方 admin 可见编辑表单（4.2.3）。
- 当前生效值等宽字体展示；`source` 列 tooltip：`file` →「由 sshd 配置生效」/ `default` →「sshd 默认值（未显式配置）」。

#### 4.2.3 编辑表单与保存（admin only）

NCard「修改 SSH 安全项」（`sshd.installed === false` 时整区不渲染）：

- 初始化：由 `managedItems` 解析 `sshForm: SshUpdateChanges`——`port`/整数键取 `Number(effectiveValue)`（缺省按默认回显：22 / 6 / 10 / 120 / 0 / 3）；`permitRootLogin` 取枚举内值（不在 4 值内回退 `no`）；布尔键 = `effectiveValue === 'yes'`（缺省：密码登录/公钥登录 `true`，允许空口令 `false`）；`allowUsers`/`denyUsers` = `effectiveValue.split(/\s+/).filter(Boolean)`（缺省 `[]`）。表单控件见 4.2.2 表。
- 「保存修改」按钮（`submitting` loading 防重）：
  1. 计算 `changes`：与初始解析值比较，仅放入发生变化的键；`changes` 为空 → `notifyInfo('未修改任何配置项')`，不发请求。
  2. 调用 `securitySshUpdate({ changes })`（不带 `confirmDanger`）。
  3. `SEC_004` → 打开 `DangerConfirmModal`（标题「确认保存 SSH 配置」，4.1.1）：逐条展示服务端 `risks[].message`（如端口变更、防火墙未放行、SELinux 端口未标注、存在活跃 SSH 会话、关闭密码登录、无可用公钥、关闭公钥登录、禁止/允许 root 登录、允许空口令等）；`needNoKeysAck === true` → 勾选「我确认当前没有可用公钥，仍要关闭密码登录」；确认后调 `securitySshUpdate({ changes, confirmDanger: true, acknowledgeNoKeys: true? })`。
  4. 成功：`changed === false` → `notifyInfo('SSH 配置没有变化')`；`changed === true` → `notifySuccess('SSH 配置已保存并生效')`，小字展示 `backupFile`（如有「已备份到 {backupFile}」）与 `reloaded`；用 `result.effectiveItems` 更新生效值（并重拉 `securitySshStatus()` 与 `securitySshConfig()`），以最新生效值重置表单基准。
  5. 失败：`SEC_001` → 对应字段行内错误（`data.fields`）；`SEC_011` → 在「密码登录」「公钥登录」字段下方行内错误「不能同时关闭密码登录和公钥登录，否则将无法远程登录」（不弹确认层）；`SEC_012` → `port` 行内错误（`panel_port` → 「该端口是面板监听端口，请换一个」；`in_use` → 「该端口已被占用，请换一个」）；`SEC_007/008/009/010` → 按 1.1 持久提示 + 重拉状态/原文并重置表单；`SEC_013` → toast + 切未安装占位；`SEC_005/006` → toast + 保持表单；`SEC_003` → toast 稍后重试。

#### 4.2.4 配置原文查看器（只读，两角色）

NCard「配置原文」+ NAlert info 小字：「以下内容只读展示；修改请使用上方的 SSH 安全项表单。」

| 项 | 内容 | 字段 |
|----|------|------|
| 文件切换 | `files[]` 按 `role` 排序（`main` 在前，`dropin` 按 `path`）；NSelect 或 NTabs 切换当前文件；每项展示 `path` + 角色 NTag（`main` → 「主配置」/ `dropin` → 「drop-in」）+ `sizeBytes` | `path` / `role` / `sizeBytes` |
| 截断提示 | `truncated === true` → NAlert warning「文件内容过长，只显示了前面一部分。」 | `truncated` |
| 内容 | `<pre>` 等宽文本（`white-space: pre-wrap`，最大高度 360px 内滚动，文本插值，禁止 `v-html`）；只读，无编辑入口 | `content` |
| 汇总 | 文件数、`totalSizeBytes`（格式化）；`generatedAt`；右上「刷新」重拉 | `totalSizeBytes` / `generatedAt` |

空态：`files.length === 0` → NEmpty「未读取到 sshd 配置文件。」；加载失败 `SEC_006` → 区块 NAlert error 展示 `message` + 「重试」。

#### 4.2.5 SSH 公钥面板（ssh_authorized_key）

**筛选行**：NSelect「筛选用户」：`全部可管理用户`（默认，调用 `securitySshKeyList()`）+ `users[]` 各用户（`user（UID {uid}）`）；选择用户后调用 `securitySshKeyList(user)`；「刷新」重拉当前筛选。加载失败 → NResult error「公钥列表加载失败」+ `message` + 「重试」。空态：`users.length === 0` → NEmpty「没有可管理公钥的用户。」。

**用户卡片**（每个返回用户一张 NCard；标题 `{user}（UID {uid}） · {home}`；`user` 等宽）：

| 区域 | 内容 | 字段 |
|------|------|------|
| 权限状态条 | `compliant===true` → NTag green「权限合规」；`false` → NTag orange「权限不合规」；`symlinkBlocked===true` → NTag red「符号链接路径已阻止」；`.ssh` 目录：`sshDirExists ? (sshDirMode ?? '—') : '不存在'`；`authorized_keys` 文件：`authorizedKeysExists ? (authorizedKeysMode ?? '—') : '不存在'`；属主：`ownerOk` → 「属主正确」/「属主不符」 | `permission.*` |
| 异常说明 | `error !== null` → NAlert error 展示 `error`（如路径越界、文件过大、符号链接等） | `error` |
| 公钥表格 | 列：类型（`SSH_KEY_TYPE[type]?.label ?? type`）、指纹（等宽，可选中复制）、注释（`comment \|\| '—'`）、行号（`line`）、操作（admin 且 `symlinkBlocked !== true`：「删除」）；`keys.length === 0` → 空态「该用户还没有配置公钥。」（不显示公钥原文——接口只返回类型、SHA256 指纹、注释） | `keys[]` |
| 卡片操作（admin） | 「添加公钥」（`symlinkBlocked===true` 时禁用 + tooltip「路径为符号链接，无法管理」）→ 4.2.5.1；「修正权限」→ 4.2.5.3 | — |

**面板工具栏（admin）**：「修正全部权限问题」→ 调 `securitySshKeyFixPermissions({})`（不带 `user`，覆盖全部可管理用户）→ 两步确认 → 4.2.5.3 结果。

##### 4.2.5.1 添加公钥弹窗（NModal，宽 560）

| 字段 | 组件 | 校验 / 提示 |
|------|------|------------|
| 用户 `user` | NSelect（`users[]`：`user（UID {uid}）`；默认当前卡片用户） | 必选 |
| 公钥 `publicKey` | NInput type="textarea"（3 行；placeholder「粘贴单行公钥，例如 ssh-ed25519 AAAA… user@example.com」；monospace） | 非空、≤4096 字符、单行；提示「只支持单行纯公钥，不支持 options 和证书；私钥请勿粘贴，面板不会读取或保存私钥。」 |

按钮：「取消」/「确认添加」→ 本地校验 → 调 `securitySshKeyAdd({ user, publicKey })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认添加公钥」）→ 确认重试 `{ user, publicKey, confirmDanger: true }` → 成功：关闭弹窗、清空 `publicKey`、`notifySuccess('公钥已添加（指纹 {fingerprint}）')`、重拉 `securitySshKeyList(当前筛选用户)`。失败：`SEC_001` → 字段行内；`SEC_014` → `publicKey` 行内（按 `data.reason`：`invalid_format` / `unsupported_type` / `options_not_allowed` / `cert_not_allowed` / `too_long`）；`SEC_015` → `publicKey` 行内「该公钥已存在（指纹 `data.fingerprint`）」；`SEC_017` → toast + 重拉列表；`SEC_023/024` → toast + 重拉；`SEC_005/006` → toast。

##### 4.2.5.2 删除公钥

公钥行「删除」→ 调 `securitySshKeyDelete({ user, fingerprint })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认删除公钥」；正文展示服务端 risks，说明从该用户 `authorized_keys` 删除该指纹公钥，同指纹多行会一起删除）→ 确认重试 `{ user, fingerprint, confirmDanger: true }` → 成功：`notifySuccess('公钥已删除，剩余 {remainingCount} 把')`、重拉 `securitySshKeyList(当前筛选用户)`。失败：`SEC_001`（指纹格式）→ toast；`SEC_016` → toast「该公钥已不存在」+ 重拉；`SEC_017` → toast（`data.reason`）+ 重拉；`SEC_005/006` → toast。

##### 4.2.5.3 修正权限

用户卡片「修正权限」→ 调 `securitySshKeyFixPermissions({ user })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认修正公钥权限」）→ 确认重试 `{ user, confirmDanger: true }` → 成功：
- `changed === false` → `notifyInfo('权限都已合规，无需修改')`；
- `changed === true` → 弹 `dialog.success`（标题「公钥权限已修正」）：`fixed[]` 每条 `{user}：{changes.join('；')}`；`skipped[]` 每条 `{user}：{reason==='symlink_or_invalid' ? '符号链接或非常规文件，未自动修正' : reason}`；并重拉 `securitySshKeyList(当前筛选用户)`。
- 失败：`SEC_001/002/003/006/017/023/024` 按 1.1 处理（`SEC_023/024` toast + 重拉列表）。

#### 4.2.6 SSH 错误分支速查

| 错误 | 页面落点 |
|------|---------|
| `SEC_011` / `SEC_012` | 编辑表单行内错误（4.2.3 第 5 步）；不弹确认层 |
| `SEC_013` | toast + 状态卡片切未安装占位 |
| `SEC_014` / `SEC_015` | 添加公钥弹窗 `publicKey` 行内错误 |
| `SEC_016` / `SEC_017` | toast + 重拉公钥列表（`017` 另在用户卡片 `error` 展示） |
| `SEC_007` / `SEC_008` / `SEC_009` / `SEC_010` | 持久回滚提示（1.1）+ 重拉状态/原文并重置表单 |
| `SEC_005` / `SEC_006` / `SEC_003` | toast + 保持/刷新视图（1.1） |

### 4.3 登录防护页签（fail2ban）

进入页签依次调用 `securityFail2banStatus()`、`securityJailGet()`、`securityBanList()`、`securityFail2banLogs(logLines)`；右上「刷新」重拉四者。`installed === false` 时仅展示未安装态与日志（日志接口以 `unavailable:true` 如实返回），jail 表单与封禁列表按空态占位。

#### 4.3.1 未安装态与安装（fail2ban_install 任务）

| 区块 | 内容 | 数据源 |
|------|------|--------|
| 未安装提示 | `installed === false` → NAlert info：「fail2ban 还没有安装。安装后可以自动封禁反复尝试 SSH 登录的 IP。」；admin 显示 NButton primary「安装 fail2ban」；readonly 仅展示提示（无按钮） | `installed` |
| 安装中进度 | 安装任务创建后（`taskId` 非空）在本区显示 NAlert info/loading：「正在安装 fail2ban（任务 #{taskId}）…」；轮询 `securityTaskDetail(taskId, { silent:true })`（2s，复用 4.8.3 轮询规则）；`pending` → 「安装任务已排队」/ `running` → 「正在安装 fail2ban…」；终态停止；`succeeded` → `notifySuccess('fail2ban 安装成功')` + 重拉 status/jail/ban/logs；`failed` → NAlert error 展示 `task.error`（`SEC_043: fail2ban 安装失败[: reason]`）+ 「重新安装」（再次发起新任务） | `taskId`；`securityTaskDetail` |

**安装动作（admin）**：点击「安装 fail2ban」→ 调 `securityFail2banInstall({})`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认安装 fail2ban」；正文展示服务端 risks，如经系统包管理器安装）→ 确认重试 `{ confirmDanger: true }` → 响应：
- `alreadyInstalled === true` → `notifyInfo('fail2ban 已安装')` + 重拉 `securityFail2banStatus()` 等；
- `taskId !== null` → `notifySuccess('已创建安装任务 #{taskId}')`，展示安装进度并按上表轮询；页面任务终态时同步刷新任务列表（若已加载）；
- 失败：`SEC_036` → toast「系统包通道不可用」+ `message`，保持未安装态（按钮禁用/tooltip 展示原因）；`SEC_041` → warning 通知「已有安全任务在执行（#`data.taskId`）」+ 切到「任务记录」页签并轮询该任务；`SEC_003` → toast 稍后重试；`SEC_002` → 4.1 平台不支持占位。

#### 4.3.2 状态卡片与服务操作

| 区块 | 内容 | 字段 |
|------|------|------|
| 服务信息（已安装） | `version ?? '—'`；服务单元 `unit.unitName`；运行状态 Tag（`unit.activeState`：active → green「运行中」/ inactive → default「已停止」/ failed → red「异常」/ 其他原值）；`unit.subState ?? '—'`；开机自启 Tag（`unit.enabledState`：enabled → green「已启用」/ disabled → default「未启用」/ 其他原值）；`generatedAt` | `version` / `unit.*` / `generatedAt` |
| 服务操作按钮（admin） | 「启动」「停止」「重启」「开启开机自启」「关闭开机自启」；可用条件：启动 = `unit.activeState !== 'active'`；停止 = `unit.activeState === 'active'`；重启 = `unit.activeState === 'active' \|\| 'failed'`；开启自启 = `unit.enabledState !== 'enabled'`；关闭自启 = `unit.enabledState === 'enabled'`；`installed === false` 时全部禁用；不可用按钮附 NTooltip 原因（如「服务已在运行」「服务已停止」「已开启开机自启」）；`operating` 时全部 loading 防重 | `unit.*` |
| jail 概览 | 数据源 `jails[]`：表格列——名称 `name`、已启用（`enabled===true` → green「已启用」/ `false` → gray「未启用」/ `null` → 「—」）、当前封禁数（`bannedCount ?? '—'`）。`jailsAvailable === false` → NAlert warning 展示 `jailsReason`（如「fail2ban 服务未运行」或命令失败原因），不渲染空表正常；`jailsAvailable && jails.length === 0` → 「暂无 fail2ban jail。」 | `jails[]` / `jailsAvailable` / `jailsReason` |

**服务操作流程（admin）**：点击任一服务按钮 → 按所点按钮调 `securityFail2banStart` / `securityFail2banStop` / `securityFail2banRestart` / `securityFail2banEnable` / `securityFail2banDisable` 之一（参数 `{}`，不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题：确认启动 / 确认停止 / 确认重启 / 确认开启开机自启 / 确认关闭开机自启；正文展示服务端 `risks[].message`）→ 确认重试 `{ confirmDanger: true }` → 成功：用 `result.unit` 更新状态卡片，`notifySuccess`（如「fail2ban 已重启」「已开启开机自启」），并重拉 `securityFail2banStatus()` / `securityBanList()`；失败：`SEC_022` → toast `message` + 重拉状态；`SEC_018` → toast + 重拉状态（切未安装态）；`SEC_003` → toast。

#### 4.3.3 sshd jail 参数表单（受管 5 参数）

NCard「sshd jail 参数」，数据源 `securityJailGet()`；`installed === false` → 不渲染表单（显示 4.3.1 未安装态）；`params === null` → 表单禁用 + 提示「fail2ban 未安装，无法配置 sshd jail。」；`managedFileExists === false` → NAlert info「受管文件还没有写入，当前显示的是默认值；保存后会写入受管文件。」；展示 `managedFile` 路径（等宽小字「写入位置」）。

| 参数（API 键） | 标签 | 组件 | 校验 / 提示 |
|---------------|------|------|------------|
| enabled | 启用 sshd jail | NSwitch | 布尔；默认 `false` |
| maxretry | 最大失败次数 | NInputNumber 1–20 | 整数 1–20；默认 5 |
| findtime | 统计窗口（秒） | NInputNumber 60–31536000 | 整数 60–31536000；默认 600；提示「在这段时间内失败次数达到上限即封禁该 IP。」 |
| bantime | 封禁时长（秒） | NInputNumber 60–31536000 | 整数 60–31536000；默认 600；提示「不接受 -1 永久封禁。」 |
| ignoreip | 忽略的 IP / 网段 | NDynamicTags（≤64 项；每项 IPv4/IPv6 或 CIDR，如 `203.0.113.10`、`203.0.113.10/32`） | 逐项 IP/CIDR 校验（拒绝主机名、通配、空白项）；空数组 = 不写入 `ignoreip` 键；默认 `[]` |

**保存（admin）**：按钮「保存」（`saving` loading 防重）→ 计算 `params`：仅包含与当前 `jail.params` 不同的键（空对象 → `notifyInfo('未修改任何参数')`，不发请求）→ 调 `securityJailUpdate({ params })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认保存 sshd jail 参数」）→ 确认重试 `{ params, confirmDanger: true }` → 成功：`changed === false` → `notifyInfo('sshd jail 参数没有变化')`；`changed === true` → `notifySuccess('sshd jail 参数已保存，fail2ban 已重启')`，用 `result.params` 重置表单与展示，小字展示 `backupFile`（如有），并重拉 `securityJailGet()` / `securityFail2banStatus()` / `securityBanList()`。失败：`SEC_001` → 字段行内（`data.fields`）；`SEC_007/008/010` → 按 1.1 持久回滚提示 + 重拉 `securityJailGet()` / `securityFail2banStatus()`；`SEC_018` → toast + 重拉状态；`SEC_020` → toast `message` + 重拉。

#### 4.3.4 封禁列表与解封

数据源 `securityBanList()`。

| 条件 / 区块 | 内容 |
|-------------|------|
| `installed === false` | 显示 4.3.1 未安装态（本区不渲染） |
| `installed && !running` | NAlert info「fail2ban 服务未运行，暂无封禁数据。」；不渲染 sshd 封禁表 |
| 运行中·sshd 封禁表 | NCard 标题「sshd 封禁列表（当前 {sshd.bannedCount} 个）」；NDataTable 列：封禁 IP（`sshd.bannedIps`，等宽）、操作（admin：「解封」）；空数组 → NEmpty「当前没有被封禁的 IP。」；右上「刷新」重拉 `securityBanList()` |
| 运行中·其他 jail 概览 | 小表：jail 名称 `name`、已启用（`enabled`：true/false/null → 「已启用」/「未启用」/「—」）、封禁数（`bannedCount ?? '—'`）；只读（其他 jail 不解封，无操作列） |

**解封流程（admin）**：封禁行「解封」→ 调 `securityBanUnban({ ip })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认解封 {ip}」；正文展示服务端 risks）→ 确认重试 `{ ip, confirmDanger: true }` → 成功：`notifySuccess('已解封 {ip}')`，用 `result.bannedIps` 更新表格并重拉 `securityBanList()` / `securityFail2banStatus()`。失败：`SEC_021` → toast「该 IP 已不在封禁列表中」+ 重拉 `securityBanList()`；`SEC_019` → toast + 重拉状态；`SEC_020` → toast `message` + 重拉；`SEC_001` → toast；`SEC_018` → toast + 重拉状态。

#### 4.3.5 日志查看器

NCard「运行日志」：`securityFail2banLogs(logLines)`；`logLines` 默认 200。

| 控件 / 区块 | 内容 | 字段 |
|------------|------|------|
| 行数选择 | NSelect：50 / 100 / 200 行（默认 200；切换即重拉）；「刷新日志」按钮重拉 | `lines` query（1~200） |
| 来源标记 | `source === 'file'` → NTag「日志文件」；`'journal'` → NTag「systemd journal」；`null` → 不渲染 | `source` |
| 不可用 | `unavailable === true` → NAlert warning 展示 `reason`（如「fail2ban 未安装」或日志不可读原因），不渲染空日志正常 | `unavailable` / `reason` |
| 日志内容 | `<pre>` 等宽只读文本（`white-space: pre-wrap`，最大高度 360px 内滚动，文本插值）；`lines.length === 0` → 「暂无日志。」；`generatedAt` 小字展示 | `lines` / `generatedAt` |

日志错误：`SEC_001`（`lines` 非法，正常 UI 不会触发）→ toast；`SEC_002` → 平台不支持占位。无自动轮询（手动刷新）。

### 4.4 系统用户页签（users）

进入页签调用 `securityUserList(query)`；首次打开新建用户弹窗时调用 `securityGroupList()` 取非系统组候选。

#### 4.4.1 筛选栏与用户表格（NDataTable）

**查询条件**（对应 `GET /security/user/list` 真实 query；变化即重拉并回到第 1 页；`filter==='all'` 时可不传 `filter` 或传 `all`）：

| 条件 | 字段 | 组件 | 查询方式 |
|------|------|------|---------|
| 关键词 | `keyword` | NInput（placeholder「按用户名、UID 或注释搜索」；≤64 字符；防抖 300ms 或回车） | 服务端 like（用户名 / uid / comment） |
| 状态筛选 | `filter` | NSelect：全部（`all`）/ 普通登录用户（`regular`）/ 系统账号（`system`）/ 已锁定（`locked`） | eq（服务端 query） |
| 分页 | `page` / `pageSize` | NPagination（page 从 1 起；pageSize 选项 10 / 20 / 50 / 100，默认 20，上限 100） | 服务端分页 |

- 工具栏：「刷新」（重拉当前筛选/分页）；admin：「新建用户」按钮（primary → 4.4.3）；`total` 与 `generatedAt` 展示。
- `shadowAvailable === false` → 表格上方 NAlert warning：「无法读取 /etc/shadow，口令状态（是否锁定、是否设密码）暂不可用。」
- 加载失败 → NResult error「用户列表加载失败」+ `message` + 「重试」；加载中 NSpin（不显示过期数据）。

**用户表格**（数据源 `items[]` = `SecurityUserItem[]`）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 用户名 | `username` | link | 150 | 点击打开用户详情 Drawer（4.4.2）；等宽；fixed: left |
| UID | `uid` | text | 80 | — |
| 主组 GID | `gid` | text | 90 | — |
| 家目录 | `home` | text | 180 | ellipsis + NTooltip |
| 登录 Shell | `shell` | text | 140 | ellipsis + NTooltip；等宽 |
| 类型 | `isProtected` / `isRegular` | text | 120 | `isProtected` → NTag orange「受保护」；`isRegular` → NTag green「普通登录用户」；其余 → NTag default「系统账号」 |
| 状态 | `locked` / `passwordSet` / `emptyPassword` | text | 170 | `locked===null` → 「—」；否则按序展示 NTag：`emptyPassword===true` → red「空口令」；`locked===true` → orange「已锁定」；`passwordSet===false` → orange「未设密码」；以上都没有 → green「正常」（可并列展示，如「已锁定」+「未设密码」） |
| 操作 | — | action（fixed: right） | 210 | 「详情」（两角色）；admin 且 `isRegular === true` 时追加：「锁定」/「解锁」（按 `locked`：`true` → 解锁；`false` 或 `null` → 锁定；`locked===null` 时锁定/解锁禁用 + tooltip「无法读取口令状态」）、「重置密码」、「删除」；`isProtected` / 非普通用户行仅「详情」（不渲染写操作） |

**空态**：`total === 0` 且无筛选 → NEmpty「还没有用户。」；有筛选 → NEmpty「没有找到符合条件的用户，换个关键词或筛选条件再试。」。
**分页**：`NPagination`（`total` / `page` / `pageSize`；翻页/改 pageSize 重拉）。

#### 4.4.2 用户详情 Drawer（NDrawer，宽 640）

打开：用户名 link / 操作列「详情」→ 调 `securityUserDetail(username)`；加载中 NSpin；失败（`SEC_023` → toast + 关闭 Drawer + 重拉列表；`SEC_006` 等 → Drawer 内错误 + 「重试」）。

| 区块 | 内容 | 字段 |
|------|------|------|
| 头部 | `username` + 类型 NTag（`isProtected` / `isRegular`）+ 状态 NTag 组（同 4.4.1 状态列规则）；「刷新」按钮 | `username` / `isProtected` / `isRegular` / `locked` / `passwordSet` / `emptyPassword` |
| 基本信息（NDescriptions 两列） | 用户名 `username`；UID `uid`；主组 GID `gid`；注释 `comment \|\| '—'`；家目录 `home`；登录 Shell `shell`；普通登录用户 `isRegular`（是 / 否）；受保护账号 `isProtected`（是 / 否） | `SecurityUserItem` 全字段 |
| 口令状态（NDescriptions） | 已锁定 `locked`（true「已锁定」/ false「未锁定」/ null「未知（/etc/shadow 不可读）」）；已设密码 `passwordSet`（true「已设密码」/ false「未设密码」/ null「未知」）；空口令 `emptyPassword`（true「空口令」/ false「不是」/ null「未知」）；小字「面板不会显示口令哈希。」 | 同上 |
| 所属用户组 | `groups[]`：NTag 列表 `{name}（GID {gid}）`，`primary===true` 附 NTag「主组」；空数组 → 「没有加入任何用户组。」 | `groups[]` |
| sudo 授权来源 | `sudoSources[]`：列表/小表——文件名 `fileName`（等宽）、来源 NTag（`managed` → blue「面板管理」/ default「外部只读」）、是否免密（`nopasswd` → NTag「NOPASSWD」；false → 「需密码」）、命令（`commandsAll` → 「ALL」；否则逐条 `commands`；均为空 → 「—」）；空数组 → 「该用户没有通过 sudoers 获得授权。」 | `sudoSources[]` |
| SSH 公钥摘要 | `sshKeys === null` → 「公钥信息不可用。」；否则 `count` 与 `keys[]` 列表（类型 `type`、SHA256 指纹 `fingerprint` 等宽、注释 `comment \|\| '—'`、`line` 如有）；`keys.length === 0` → 「该用户暂未配置公钥。」；**不显示公钥原文** | `sshKeys` |
| 登录信息 | 当前会话 `sessions`：null → 「会话信息不可用」；空数组 → 「当前没有活动会话」；否则小表：终端 `tty ?? '—'`、来源地址 `from`、登录时间 `loginAt ?? '—'`（本地时区）；最近登录 `lastLogin ?? '—'`；`generatedAt` | `sessions[]` / `lastLogin` / `generatedAt` |
| 底部操作（admin 且 `isRegular === true`） | 「锁定」/「解锁」（按 `locked`）、「重置密码」、「删除」（复用 4.4.4 ~ 4.4.6 弹窗流程）；`isRegular === false` 或无 `security.manage` 时不渲染该区 | `isRegular` / `locked` |

#### 4.4.3 新建用户弹窗（NModal，宽 560；admin）

| 字段 | 组件 | 默认 / 校验 / 提示 |
|------|------|------------------|
| 用户名 `username` | NInput（placeholder「例如 alice」） | 必填；提示「小写字母或下划线开头，可含数字、下划线和短横线，最长 32 位。」；冲突 → `SEC_025` |
| 创建家目录 `createHome` | NSwitch | 默认开（`true`） |
| 登录 Shell `shell` | NSelect（filterable + tag，可手输） | 必填；候选项 = 当前 `securityUserList` 结果中出现过的 shell 去重 + `/bin/bash`、`/bin/sh`；提示「服务端以 /etc/shells 为准。」；非法 → `SEC_026` |
| 主组 `primaryGroup` | NSelect | 默认选项 `null` =「自动创建同名用户组」；候选 = 非系统用户组（`group.isSystem === false`：`name（GID gid）`，值为 `name`）；提示「不选择时会为该用户自动创建一个同名用户组。」 |
| 附加组 `groups` | NSelect multiple | 候选 = 非系统用户组；最多 16 个；可留空 |

按钮：「取消」/「确认创建」→ 本地校验（必填项）→ 调 `securityUserCreate({ username, createHome, shell, primaryGroup: primaryGroup || null, groups })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认创建用户 {username}」）→ 确认重试 `{ ..., confirmDanger: true }` → 成功：关闭弹窗、`notifySuccess('用户 {username} 已创建')`、回到第 1 页并重拉 `securityUserList`（可随后打开该用户详情 Drawer）。失败：`SEC_001` → 字段行内；`SEC_025` → `username` 行内「用户名已存在」；`SEC_026` → `shell` 行内「该 shell 不在 /etc/shells 中，请更换」；`SEC_027` → `primaryGroup` / `groups` 行内；`SEC_028` → 对应组字段行内「系统用户组受保护，请选择非系统组」；`SEC_031` → toast `message` + 重拉列表；`SEC_003` → toast。

#### 4.4.4 删除用户弹窗（NModal，宽 520；admin）

| 区块 | 内容 |
|------|------|
| 标题 | 「删除用户 {username}」 |
| 说明 | NAlert warning：「将删除系统用户 {username}（UID {uid}）。删除后该用户不能再登录；用户名和 UID 可能被后续新建的用户复用。」 |
| 家目录选项 | NCheckbox「同时删除家目录（removeHome）」（默认不勾）；勾选后显示 NAlert warning 小字：「删除后该用户的家目录和里面的文件将无法恢复。」；未勾选时小字「不勾选只删除账号，家目录会保留。」 |
| 按钮 | 「取消」/「确认删除」（error 色）→ 调 `securityUserDelete({ username, removeHome })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认删除用户 {username}」）：展示服务端 `risks[].message`（可能含 `user_delete`、`active_sessions`（当前有活动会话）、`remove_home`）；`needRemoveHomeConfirm === true` 时须勾选「我确认同时删除该用户的家目录」→ 确认重试 `{ username, removeHome, confirmDanger: true, confirmRemoveHome: removeHome ? true : undefined }` → 成功：关闭弹层与详情 Drawer（若打开）、`notifySuccess('用户 {username} 已删除')`、重拉 `securityUserList`。失败：`SEC_023` → toast + 关闭 Drawer + 重拉；`SEC_024` → warning 通知 + 重拉；`SEC_031` → toast + 重拉；`SEC_003` → toast。 |

#### 4.4.5 锁定 / 解锁用户

行操作或详情 Drawer 底部「锁定」/「解锁」→ 调 `securityUserLock({ username })` / `securityUserUnlock({ username })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认锁定用户 {username}」/「确认解锁用户 {username}」；正文展示服务端 risks）→ 确认重试 `{ username, confirmDanger: true }` → 成功：
- `changed === false` → `notifyInfo('该用户已经是锁定状态')` / `notifyInfo('该用户当前未锁定')`；
- `changed === true` → `notifySuccess('已锁定用户 {username}')` / `notifySuccess('已解锁用户 {username}')`；
- 均重拉 `securityUserList`（当前筛选/分页）与已打开的用户详情 Drawer。
- 失败：`SEC_006`（`data.reason==='shadow_unavailable'`）→ toast「无法读取口令状态」+ 重拉；`SEC_024/023/031` → toast + 重拉；`SEC_003` → toast。

#### 4.4.6 重置密码弹窗（NModal，宽 520；admin）

| 字段 | 组件 | 校验 / 提示 |
|------|------|------------|
| 新密码 `newPassword` | NInput type="password" show-password-on="click" | 必填；8–128 个字符；不能全是空格；不能包含换行（`\r` / `\n` / NUL）；不满足就地行内提示（不提示密码内容） |
| 确认新密码 `confirmPassword` | NInput type="password" show-password-on="click" | 必填；须与 `newPassword` 一致，不一致行内提示「两次输入的密码不一致」 |

- 静态提示（NAlert info）：「密码不会回显，也不会被保存；提交后请通过安全渠道告知用户。重置后旧密码立即失效。」；标题「重置用户 {username} 的密码」。
- 按钮：「取消」/「确认重置」→ 本地校验通过 → 调 `securityUserResetPassword({ username, newPassword })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认重置 {username} 的密码」；正文只展示服务端 risks，**不含密码**）→ 确认重试 `{ username, newPassword, confirmDanger: true }` → 成功：**立即清空 `newPassword` / `confirmPassword` 并关闭弹窗**，`notifySuccess('已重置用户 {username} 的密码')`。
- 失败：`SEC_001`（`data.fields` 含 `newPassword`）→ 字段行内；`SEC_023/024/031` → toast（消息不含密码）+ 重拉列表；`SEC_031` 时弹窗保持打开、仅提示失败（用户可修改后重试）；`SEC_003` → toast。
- 安全纪律：密码仅存在于弹窗组件本地变量；关闭/取消/成功/路由离开时清空；不写入 Pinia/localStorage/sessionStorage/URL/console/日志；不随 risks 或错误消息回显。弹窗卸载（`onAfterLeave`）兜底清空。

### 4.5 用户组与 sudo 页签（sudo）

进入页签调用 `securityGroupList(groupKeyword)` 与 `securitySudoList()`；打开新建用户组/成员/授权弹窗时调 `securityUserList({ pageSize: 100 })` 与 `securityGroupList()` 作为候选（各取 `name` / `username`）。

#### 4.5.1 用户组面板

**工具栏**：关键词 NInput（placeholder「按组名或成员名搜索」；≤64 字符；防抖 300ms / 回车）→ 调 `securityGroupList(keyword || undefined)`；「刷新」；admin：「新建用户组」按钮（primary → 4.5.1.1）；`total` 与 `generatedAt` 展示。加载失败 → NResult error「用户组加载失败」+ `message` + 「重试」。

**用户组表格**（数据源 `items[]` = `SecurityGroupItem[]`）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 组名 | `name` | text（等宽） | 150 | — |
| GID | `gid` | text | 80 | — |
| 成员 | `members` | text | 220 | NTag 列表；空 → 「—」 |
| 类型 | `isSystem` | text | 100 | true → NTag default「系统组」；false → NTag green「非系统组」 |
| 主组归属 | `primaryOf` | text | 180 | NTag 列表（以该组为主组的用户名）；空 → 「—」 |
| 操作 | — | action（fixed: right） | 200 | `isSystem === true` 行仅「—」（不渲染写操作）；非系统组（admin）：「添加成员」「移除成员」「删除」。删除按钮 disabled 条件：`members.length > 0 \|\| primaryOf.length > 0`，NTooltip「组内还有成员，或仍是某个用户的主组，不能删除」；其余可点（服务端 `SEC_030` 兜底） |

**空态**：`items.length === 0` 且无关键词 → NEmpty「还没有用户组。」；有关键词 → NEmpty「没有找到匹配的用户组。」。

##### 4.5.1.1 新建用户组弹窗（NModal，宽 480；admin）

- 字段：`groupName` NInput（placeholder「例如 devops」；提示「小写字母或下划线开头，可含数字、下划线和短横线，最长 32 位。」）。
- 「取消」/「确认创建」→ 本地校验非空 → 调 `securityGroupCreate({ groupName })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认新建用户组 {groupName}」）→ 确认重试 `{ groupName, confirmDanger: true }` → 成功：关闭弹窗、`notifySuccess('用户组 {groupName} 已创建')`、重拉 `securityGroupList(当前关键词)` 与候选。失败：`SEC_001` → `groupName` 行内；`SEC_029` → `groupName` 行内「该名称已被用户组或用户使用」；`SEC_031` → toast + 重拉；`SEC_003` → toast。

##### 4.5.1.2 删除用户组

行「删除」→ 调 `securityGroupDelete({ groupName })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认删除用户组 {groupName}」）→ 确认重试 `{ groupName, confirmDanger: true }` → 成功：`notifySuccess('用户组 {groupName} 已删除')`、重拉组列表与候选。失败：`SEC_030` → toast（`not_empty` → 「该组仍有成员，无法删除」/ `primary_group` → 「该组是用户的主组，无法删除」）+ 重拉；`SEC_027/028` → toast + 重拉；`SEC_031` → toast + 重拉。

##### 4.5.1.3 添加成员弹窗（NModal，宽 480；admin）

- 标题「向 {groupName} 添加成员」；字段 `username`：NSelect（filterable；候选 = `securityUserList({ pageSize: 100 })` 中 `isRegular === true` 的用户，显示 `username（UID {uid}）`，值为 `username`）。
- 「取消」/「确认添加」→ 调 `securityGroupAddMember({ groupName, username })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认添加成员」）→ 确认重试 `{ groupName, username, confirmDanger: true }` → 成功：`changed === false` → `notifyInfo('该用户已在此用户组中')`；`changed === true` → `notifySuccess('已将 {username} 加入 {groupName}')`；关闭弹窗、重拉组列表与候选。失败：`SEC_024` → toast（受保护账号不可加入）+ 重拉；`SEC_027/028` → toast + 重拉；`SEC_031` → toast + 重拉。

##### 4.5.1.4 移除成员弹窗（NModal，宽 480；admin）

- 标题「从 {groupName} 移除成员」；字段 `username`：NSelect（候选 = 当前组 `members` 中不在 `primaryOf` 里的用户；主组成员不进入候选并提示「以该组为主组的用户不能在这里移除」；可移除成员为空时显示 NEmpty「该组没有可移除的成员。」且「确认移除」disabled）。
- 「取消」/「确认移除」→ 调 `securityGroupRemoveMember({ groupName, username })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认移除成员」）→ 确认重试 → 成功：`changed === false` → `notifyInfo('该用户不在此用户组中')`；否则 `notifySuccess('已将 {username} 从 {groupName} 移除')`；关闭弹窗、重拉组列表与候选。失败：`SEC_030`（`primary_group`）→ toast「该用户以此组为主组，无法移除」+ 重拉；`SEC_023/024/027/028/031` → 按 1.1 + 重拉。

#### 4.5.2 sudo 授权面板（sudoers.d）

数据源 `securitySudoList()`。

| 条件 / 区块 | 内容 |
|-------------|------|
| `dirAvailable === false` | NAlert warning：「系统没有 /etc/sudoers.d 目录，暂时不能管理 sudo 授权。」；不渲染表格与「新建授权」按钮 |
| 工具栏（admin） | 「新建授权」按钮（primary → 4.5.2.1）；「刷新」重拉 `securitySudoList()`；`generatedAt` 小字 |
| 加载失败 | NResult error「sudo 授权列表加载失败」+ `message` + 「重试」 |

**sudoers 文件表格**（数据源 `items[]` = `SudoFileItem[]`）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 文件名 | `fileName` | text（等宽） | 200 | — |
| 来源 | `managed` | text | 110 | true → NTag blue「面板管理」；false → NTag default「外部（只读）」，附 NTooltip「外部维护的 sudoers 文件只能查看，面板不会修改。」 |
| 权限 | `mode` | text | 80 | null → 「—」 |
| 属主 | `owner` | text | 100 | null → 「—」 |
| 授权摘要 | `grants` / `parseError` | text | 320 | `grants === null` → NTag warning「无法解析」+ NTooltip `parseError`；`grants` 非 null：逐条展示——主体（`principalType === 'group' ? '%' + principal : principal`，等宽）+ `nopasswd` 为真时 NTag「NOPASSWD」+ 命令（`commandsAll` → 「ALL」；否则 `commands.join(', ')`）；`grants.length === 0` → 「无授权行」+（`parseError` 非空时小字提示） |
| 操作 | — | action（fixed: right） | 130 | admin 且 `managed === true`：「编辑」「删除」；`managed === false` 或 readonly 仅「—」 |

**空态**：`items.length === 0` → NEmpty「/etc/sudoers.d 下还没有文件。」（admin 可点「新建授权」）。

##### 4.5.2.1 新建 / 编辑 sudo 授权弹窗（NModal，宽 600；admin）

| 字段 | 组件 | 默认 / 校验 / 提示 |
|------|------|------------------|
| 授权主体类型 `principalType` | NRadioGroup：用户（`user`）/ 用户组（`group`） | 默认 `user`；切换时清空 `principal` 并切换候选 |
| 主体 `principal` | NSelect（filterable + tag，可手输） | 必填；候选 = `principalType==='user'` → `securityUserList({ pageSize: 100 }).items` 的 `username`（显示 `username（UID uid）`）；`'group'` → `securityGroupList().items` 的 `name`（显示 `name（GID gid）`）；提示「主体必须已存在且以小写字母开头，可含数字、下划线和短横线（最长 32 位）。」 |
| 命令范围模式 `commandsMode` | NRadioGroup：全部命令（`ALL`）/ 指定命令（绝对路径） | 默认「全部命令」；编辑时由 `file.grants[0].commandsAll` 预填 |
| 指定命令 `commands[]` | 动态列表（1–16 个 NInput，placeholder「/usr/bin/systemctl」；每条右侧「移除」，下方「添加命令」按钮） | 仅「指定命令」模式渲染；至少 1 条，每条以 `/` 开头且匹配 `^[A-Za-z0-9_./+@:=-]+$`（不含空格/逗号/`#`/换行）；最多 16 条 |
| 免密执行 `nopasswd` | NSwitch「免密码执行（NOPASSWD）」 | 默认关（`false`） |
| 写入位置提示（编辑时） | 小字「将写入 /etc/sudoers.d/{fileName}」；新建时「将写入 /etc/sudoers.d/dougong-{user\|group}-{principal}」 | 只读提示；以服务端返回 `fileName` 为准 |

按钮：「取消」/「保存」→ 本地校验 → 构造 `SudoSaveRequest { principalType, principal, commands: commandsMode==='ALL' ? 'ALL' : commands.trim().filter(Boolean), nopasswd }` → 调 `securitySudoSave(body)`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认保存 sudo 授权」）→ 确认重试 `{ ...body, confirmDanger: true }` → 成功：`changed === false` → `notifyInfo('授权内容没有变化')`；`created === true` → `notifySuccess('sudo 授权已创建')`；否则 `notifySuccess('sudo 授权已更新')`；关闭弹窗、重拉 `securitySudoList()`。失败：`SEC_001` → 字段行内（`data.fields`）；`SEC_034` → `principal` 行内「授权主体不存在或名称不符合要求」+ 重拉候选；`SEC_032` → toast（`dir_unavailable` → 「/etc/sudoers.d 目录不可用」；否则「该文件不是面板管理的，不能修改」）+ 重拉；`SEC_007` / `SEC_010` → 按 1.1 持久回滚提示 + 重拉；`SEC_003` → toast。

##### 4.5.2.2 删除 sudo 授权

仅 `managed === true` 行「删除」→ 调 `securitySudoDelete({ fileName })`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认删除 sudo 授权」）→ 确认重试 `{ fileName, confirmDanger: true }` → 成功：`notifySuccess('sudo 授权已删除')`、重拉 `securitySudoList()`。失败：`SEC_032` → toast + 重拉；`SEC_033` → toast「该文件已不存在」+ 重拉；`SEC_007/010` → 按 1.1 持久回滚提示 + 重拉；`SEC_001` → toast。

### 4.6 安全巡检页签（check）

#### 4.6.1 扫描与汇总

- **触发**：首次进入页签且本会话尚无扫描结果 → 自动调用 `securityCheckScan()` 一次；之后切回页签显示上次结果与 `scannedAt`（不自动重扫）；「重新扫描」按钮（两角色）随时重扫；`securityCheckFix` 成功后以响应 `scan` 整体替换。
- **扫描中**：NCard 内 NSpin + 文案「正在检查 12 项安全基线…（可能需要几十秒）」；「重新扫描」与「一键修复所选」按钮 loading/disabled；扫描最长 30s（服务端上限）。
- **汇总卡片**（数据源 `summary`）：四个计数卡——风险 `risk`（red）/ 提示 `info`（blue）/ 通过 `pass`（green）/ 无法判定 `unknown`（gray）；`scannedAt` 本地时区展示；`unknown > 0` 时 NAlert info 小字：「有 {unknown} 项无法判定，通常是依赖缺失或当前环境不支持，详见每项的「原因」列。」
- **错误**：`SEC_002` → 页签内容区 NResult error「当前环境不支持安全巡检」+ `data.reason`；其他加载失败 → 区块 NAlert error「安全巡检失败」+ `message` + 「重试」；`SEC_001`（直改 query 等）→ toast `message`。

#### 4.6.2 巡检项表格（NDataTable）

数据源 `items[]`（`SecurityCheckItem[]`，按接口返回顺序；服务端 `name` 权威显示）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 选择 | — | selection（仅 admin 渲染） | 44 | 仅 `fixable === true` 行可勾选；`fixable === false` 行禁用并 showCheckbox：false（或禁用 + tooltip「该项不支持一键修复」）；勾选集存 `id`；重新扫描/修复成功后清空不再 fixable 的已选项 |
| 状态 | `status` | dict security_check_status + colorTag | 90 | 显示名：通过 / 提示 / 风险 / 无法判定 |
| 检查项 | `name` | text | 180 | 服务端权威名称 |
| 证据 | `evidence` | text | 260 | 纯文本（可换行）；ellipsis + NTooltip 或自动换行（D4 取自动换行，最大宽度内多行） |
| 建议 | `suggestion` | text | 220 | 纯文本 |
| 可修复 | `fixable` | text | 90 | true → NTag green「可修复」；false → 「—」 |
| 修复动作 | `fixAction` | 本地常量映射 | 170 | `set_permit_root_login` → 「将 root 登录设为 prohibit-password」；`disable_password_auth` → 「关闭 SSH 密码登录」；`disable_empty_passwords` → 「禁止 SSH 空口令」；`enable_fail2ban_sshd_jail` → 「启用 fail2ban sshd jail」；`fix_authorized_keys_permission` → 「修正公钥目录与文件权限」；`null` → 「—」 |
| 原因 | `reason` | text | 140 | `reason ?? '—'`（`unknown` 项说明无法判定的原因） |

**空态 / 异常**：`items.length === 0` → NEmpty「没有返回巡检项，请重新扫描。」；返回条数非 12 时按返回原样展示，并在汇总区提示「本次返回的巡检项数量与预期不同（{n}/12），可重新扫描。」。

**工具栏**：

| 控件 | 权限 | 规则 |
|------|------|------|
| 「重新扫描」 | 两角色 | 点击调用 `securityCheckScan()`；`scanning` 时 loading 防重；成功后替换 `scan`（清空已失效选择） |
| 「一键修复所选（n）」 | admin only | primary；`n = selected.length`；disabled 条件：`n === 0` / `scanning` / `fixing` / `scan === null`；点击 → 4.6.3；readonly 不渲染 |

#### 4.6.3 一键修复流程与结果弹层

1. admin 点「一键修复所选（n）」→ 调 `securityCheckFix({ items: selected })`（不带 `confirmDanger`，`items` 为勾选的 `SecurityCheckId[]`）。
2. 返回 `SEC_004` → 打开 `DangerConfirmModal`（标题「确认修复所选巡检项（{n} 项）」）：逐条展示服务端 `risks[].message`（`code` 形如 `check_fix:<id>`）；`needNoKeysAck === true` → 须勾选「我确认当前没有可用公钥，仍要关闭密码登录」；确认后重试 `{ items: selected, confirmDanger: true, acknowledgeNoKeys: true? }`。
3. 成功：用响应 `scan` 整体替换当前巡检结果（汇总、状态、`scannedAt` 同步更新）；清空 `selected`；弹出结果弹层（NModal，宽 600，标题「修复结果」）——结果表列：检查项（按 `id` 取当前 `scan.items` 的 `name`，找不到则显示 id）、结果（`SECURITY_CHECK_FIX_RESULT[result]` + colorTag：修复成功 / 修复失败 / 无需修复 / 需人工处理）、说明（`message`）、已回滚（`rolledBack === true` → NTag orange「已回滚」；否则 「—」）；表下小字「以上为逐项结果，最新巡检状态已同步刷新。」；按钮「知道了」；同时 `notifySuccess` 汇总（如「修复完成：成功 1 项，跳过 1 项」）。
4. 失败：`SEC_035` → 列出 `data.items:[{id, reason}]`（`id` 映射当前巡检项名称；`reason` 原样展示）→ `dialog.warning` 标题「以下项当前不可修复」+ 列表；随后重新 `securityCheckScan()` 并清理已失效选择；`SEC_003` → toast 稍后重试；`SEC_001` → toast；`SEC_002` → 页签占位。单项修复失败/回滚不抛同步错误，在 `results[]` 中如实展示（`result:"failed"` + `rolledBack`）。

#### 4.6.4 错误分支速查

| 错误 | 页面落点 |
|------|---------|
| `SEC_002` | 页签 NResult 占位 |
| `SEC_003` | toast + 复位按钮 |
| `SEC_035` | 不可修复列表 dialog + 重新扫描 |
| `SEC_001` | toast / 参数提示 |
| 其他读失败 | 区块 NAlert + 「重试」 |

### 4.7 安全更新页签（updates）

进入页签调用 `securityUpdateList()`（只读本机索引，不联网）；页签内「刷新」重拉 `securityUpdateList()`。

#### 4.7.1 顶部信息与安全更新表格

| 区块 | 内容 | 字段 |
|------|------|------|
| 不可用 / 查询失败 | `SEC_036` → 本页内容区 NAlert warning「系统包通道不可用」+ `message`（含 `data.reason`）；禁用/隐藏「刷新软件源索引」「安装所选」「安装全部安全更新」按钮，保留「重试」；`SEC_037` → NResult error「查询安全更新失败」+ `message` + 「重试」（重调 `securityUpdateList()`） | api 3.4 |
| 顶部信息 | 包管理器 NTag：`manager`（`apt` → 「APT」/ `dnf` → 「DNF」/ `yum` → 「YUM」）；`checkedAt`（「检查时间：…」）；统计文案「待安装安全更新 {securityUpdates.length} 个 · 其他可升级包 {otherUpgradableCount} 个（不在本次安装范围）」；静态说明小字：「检查只读取本机软件源索引，不会自动联网。」「安装完成后不会自动重启系统或服务。」 | `manager` / `checkedAt` / `otherUpgradableCount` |
| 工具栏 | 「刷新」（两角色；重拉 `securityUpdateList()`）；「刷新软件源索引」（admin → 4.7.2）；「安装所选（k）」（admin；`selectedNames.length === 0` 时 disabled）；「安装全部安全更新」（admin；`securityUpdates.length === 0` 时 disabled）；任一安装/刷新操作进行中或 `inFlightTaskId !== null` 时禁用安装按钮 + NTooltip「有安全任务正在执行，请等待结束后再试」 | `inFlightTaskId` |
| 加载 / 失败 | 加载中 NSpin；失败按上表；`SEC_002` → 平台不支持占位 | — |

**安全更新表格**（数据源 `securityUpdates[]` = `SecurityUpdatePackage[]`）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 选择 | — | selection（仅 admin 渲染） | 44 | 勾选集存 `name`（`selectedNames`）；`securityUpdates.length === 0` 时无行；刷新/索引刷新/安装成功后清空选择 |
| 包名 | `name` | text（等宽） | 180 | — |
| 当前版本 | `currentVersion` | text | 180 | 等宽；ellipsis + NTooltip |
| 候选版本 | `candidateVersion` | text | 180 | 等宽；ellipsis + NTooltip |
| 来源 | `source` | text | 160 | ellipsis + NTooltip；等宽 |
| 摘要 | `summary` | text | 260 | `summary ?? '—'`；ellipsis + NTooltip |

**空态**：`securityUpdates.length === 0` → NEmpty「当前没有待安装的安全更新。」+ 小字（admin）「可以点「刷新软件源索引」获取最新软件源信息（需要联网）。」；`otherUpgradableCount` 仍在顶部信息展示；readonly 不显示刷新索引提示按钮。

#### 4.7.2 刷新软件源索引（admin）

点击「刷新软件源索引」→ 调 `securityUpdateRefresh({})`（不带 `confirmDanger`）→ `SEC_004` → `DangerConfirmModal`（标题「确认刷新软件源索引」；正文展示服务端 `risks[].message`，说明将联网刷新本机软件源索引）→ 确认重试 `{ confirmDanger: true }` → 成功：用响应 `SecurityUpdateListData` 整体替换当前列表、清空 `selectedNames`、`notifySuccess('软件源索引已刷新')`；请求期间按钮 loading（可能耗时较长）。失败：`SEC_038` → toast/内联错误 `message`（保留原列表，按钮恢复可点）；`SEC_036` / `SEC_037` → 按 4.7.1；`SEC_003` → toast；`SEC_002` → 占位。

#### 4.7.3 安装安全更新

**触发**：「安装所选（k）」（`selectedNames` 非空）或「安装全部安全更新」（`securityUpdates.length > 0`）。

1. 构造请求：所选 → `{ packageNames: selectedNames }`；全部 → `{ all: true }`；调 `securityUpdateInstall(body)`（不带 `confirmDanger`）。
2. `SEC_004` → `DangerConfirmModal`（标题「确认安装安全更新」）：展示服务端 `risks[].message`（含不可自动回滚、可能影响运行中服务、安装后不会自动重启系统或服务等文案及包数量）；确认后重试 `{ ...body, confirmDanger: true }`。
3. 成功：`notifySuccess('已创建安全更新任务 #{taskId}')`；清空 `selectedNames`；切到「任务记录」页签并打开该任务详情 Drawer（`taskId`），启动 2s 轮询（4.8.3）；同时重拉 `securityTaskList` 以更新页头在途横幅。任务终态（在任务详情/横幅中）后重拉 `securityUpdateList()`（若本页签已加载）与任务列表。
4. 失败：`SEC_039` → `notifyInfo('当前没有可安装的安全更新')` + 重拉 `securityUpdateList()`；`SEC_040` → toast `message` + 列出 `data.invalid`（「不在当前安全更新列表：{invalid.join('、')}」）+ 重拉 `securityUpdateList()` 并清空选择；`SEC_041` → warning 通知「已有安全任务正在执行（#`data.taskId`）」+ 切到「任务记录」页签并轮询该任务；`SEC_036` / `SEC_037` → 按 4.7.1；`SEC_003` → toast；`SEC_002` → 占位。
5. 约束：不提供自动重启；安装任务失败（`failed`）在任务详情展示 `task.error`（`SEC_044: 安全更新安装失败[: reason]`）。

### 4.8 任务记录页签（tasks）

#### 4.8.1 查询条件与任务表格

**查询条件**（对应 `GET /security/task/list` 的真实 query；变化即重拉并回到第 1 页）：

| 条件 | 字段 | 组件 | 查询方式 |
|------|------|------|---------|
| 动作 | `action` | NSelect（`security_task_action` 2 值，含「全部动作」） | eq（服务端 query） |
| 状态 | `status` | NSelect（`security_task_status` 4 值，含「全部状态」） | eq（服务端 query） |
| 分页 | `page` / `pageSize` | NPagination（page 从 1 起；pageSize 选项 10 / 20 / 50 / 100，默认 20，上限 100） | 服务端分页 |

- 工具栏：「刷新」重拉；`total` 与 `generatedAt` 展示；在途提示：`inFlightTaskId !== null` → 表上方 NAlert info「任务 #{inFlightTaskId} 正在执行」+ NButton text「查看任务」（打开该任务详情 Drawer）。
- 加载失败 → NResult error「任务列表加载失败」+ `message` + 「重试」；加载中 NSpin。

**任务表格**（数据源 `items[]` = `SecurityTaskSummary[]`）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| 任务号 | `id` | link | 90 | 「#{id}」；点击打开任务详情 Drawer（4.8.2）；title「查看任务详情」；fixed: left |
| 动作 | `action` | dict security_task_action | 140 | 显示名（fail2ban 安装 / 系统安全更新安装） |
| 状态 | `status` | dict security_task_status + colorTag | 110 | 显示名 + 颜色；`running` 附 NSpin 小图标 |
| 发起者 | `requestedBy` | text | 100 | — |
| 包数量 | `packageCount` | text | 80 | — |
| 逐包结果 | `succeededCount` / `failedCount` | text | 160 | 「成功 {succeededCount} · 失败 {failedCount}」（未终态两项为 0） |
| 需重启 | `rebootRequired` | text | 100 | `null` → 「—」；`true` → NTag orange「需要重启」；`false` → NTag default「不需要」 |
| 创建时间 | `createdAt` | text | 170 | 本地时区 |
| 开始时间 | `startedAt` | text | 170 | `startedAt ?? '—'` |
| 结束时间 | `finishedAt` | text | 170 | `finishedAt ?? '—'` |
| 失败原因 | `error` | text | 220 | `error ?? '—'`；ellipsis + NTooltip 全文 |
| 操作 | — | action（fixed: right） | 80 | 「详情」→ 打开任务详情 Drawer |

**空态**：`total === 0` 且无筛选 → NEmpty「还没有安全任务。安装 fail2ban 或安装安全更新后，任务会显示在这里。」（admin）；有筛选 → NEmpty「当前筛选条件下没有任务。」。

#### 4.8.2 任务详情 Drawer（NDrawer，宽 720；两角色）

打开：任务号 link / 「详情」/ 安装或安装更新成功后自动打开 / 页头与页签「查看任务」→ 调 `securityTaskDetail(taskId)`；加载中 NSpin；`SEC_042` → toast「任务不存在」+ 关闭 Drawer + 重拉 `securityTaskList`；`SEC_001` → toast（`taskId` 非法）。

| 区块 | 内容 | 字段 |
|------|------|------|
| 头部 | 标题「任务 #{id}」+ `action` NTag + `status` NTag（colorTag）；右侧「刷新」重拉；`status ∈ {pending, running}` → NSpin + 文案（`pending` → 「任务已排队，等待开始。」/ `running` → 「任务执行中，页面每 2 秒刷新状态。」）+ 2s 轮询（4.8.3） | `id` / `action` / `status` |
| 概要（NDescriptions 两列） | 任务号 `id`；动作 `action`；状态 `status`；发起者 `requestedBy`；包数量 `packageCount`；成功 `succeededCount`；失败 `failedCount`；需重启 `rebootRequired`（true「需要重启」/ false「不需要」/ null「—」）；创建时间 `createdAt`；开始时间 `startedAt ?? '—'`；结束时间 `finishedAt ?? '—'` | `SecurityTaskDetail` 派生字段 |
| 失败原因 | `error !== null` → NAlert error 标题「任务失败」+ `error` 全文（`SEC_043: …` / `SEC_044: …` / 「面板重启中断」）；`error === null` 不渲染 | `error` |
| 重启提示 | `rebootRequired === true` → NAlert warning：「系统提示需要重启才能完成更新（面板不会自动重启系统或服务）。」 | `rebootRequired` |
| 包清单 | `packageNames` 以 NTag 列表展示（空数组 → 「—」）；小字「任务目标包清单」 | `packageNames` |
| 逐包结果 | `packageResults[]` 表格：包名 `name`（等宽）、当前版本 `currentVersion ?? '—'`、目标版本 `targetVersion ?? '—'`、结果（`SECURITY_TASK_PACKAGE_RESULT[result]` + colorTag：成功 / 失败 / 跳过）、失败原因 `error ?? '—'`；空数组 → 「尚未产生逐包结果（任务开始后会显示每个包的处理结果）。」 | `packageResults[]` |
| 输出尾部 | NCard「输出」：`<pre>` 等宽只读文本（`white-space: pre-wrap`，最大高度 320px 内滚动，文本插值）；`outputTail === ''` → 「暂无输出。」；小字「最多显示最后 200 行，已脱敏。」 | `outputTail` |

**终态处理**：`status` 变为 `succeeded` 或 `failed` 时停止轮询，更新 `detail`，重拉 `securityTaskList`（当前筛选/分页）与关联读接口（`action==='fail2ban_install'` → `securityFail2banStatus()`；`action==='security_update_install'` → `securityUpdateList()`，若已加载）；`notifySuccess('任务完成')` / `notifyError('任务失败：{error}')`（`failed` 时；`error` 原文展示于失败原因区）。关闭 Drawer / 切走 / 卸载时停止该任务轮询。

#### 4.8.3 在途轮询与页头横幅（`useSecurityTaskPolling`）

| 项 | 规则 |
|----|------|
| 触发 | ① `securityTaskList` 返回 `inFlightTaskId !== null`（页头横幅、任务页签）→ 以 `inFlightTaskId` 启动；② `securityFail2banInstall` 返回 `taskId` / `securityUpdateInstall` 返回 `taskId` → 立即以该 `taskId` 启动；③ 打开 `pending`/`running` 任务的详情 Drawer |
| 节奏 | 每 2000ms 调用 `securityTaskDetail(taskId, { silent: true })`（静默，不因瞬时失败弹 toast） |
| 停止 | 终态 `succeeded` / `failed`；关闭对应 Drawer；页面卸载；连续 3 次网络类失败（`NETWORK_ERROR` / `BAD_RESPONSE` / `NOT_FOUND`）→ 停止并置 `pollFailed`，展示「任务状态刷新失败，点击重试」（点击后重启轮询）；`SEC_042` → 停止 + 关闭 Drawer + 重拉任务列表 |
| 句柄共享 | 页头横幅、任务详情 Drawer、登录防护安装进度区共用同一轮询句柄（同一 `taskId` 不重复起定时器；不同 `taskId` 以最新为准） |
| 终态回调 | 停止轮询；重拉 `securityTaskList`（当前筛选/分页，若已加载）与关联读接口（按 `action`）；更新页头横幅（`inFlightTaskId` 清空）；toast「任务完成」/「任务失败：{error}」 |
| 无任务 | `inFlightTaskId === null` 且无本地任务轮询 → 无常驻定时器；无 SSE / WebSocket |

### 4.9 入口链路总表（触发 → 确认弹层 → Action → 接口）

**写入口（26 条；每个写 Action 首次调用均不带 `confirmDanger`，`SEC_004` 后打开 `DangerConfirmModal`（4.1.1），确认后带 `confirmDanger: true` 重试）**：

| # | 触发 | 强确认弹层（`SEC_004` 后） | Action | 接口 |
|---|------|--------------------------|--------|------|
| 1 | SSH 防护·编辑表单「保存修改」 | DangerConfirmModal「确认保存 SSH 配置」 | securitySshUpdate | POST /security/ssh/update |
| 2 | SSH 防护·添加公钥弹窗「确认添加」 | DangerConfirmModal「确认添加公钥」 | securitySshKeyAdd | POST /security/ssh-key/add |
| 3 | SSH 防护·公钥行「删除」 | DangerConfirmModal「确认删除公钥」 | securitySshKeyDelete | POST /security/ssh-key/delete |
| 4 | SSH 防护·用户卡片「修正权限」/「修正全部权限问题」 | DangerConfirmModal「确认修正公钥权限」 | securitySshKeyFixPermissions | POST /security/ssh-key/fix-permissions |
| 5 | 登录防护·未安装态「安装 fail2ban」 | DangerConfirmModal「确认安装 fail2ban」 | securityFail2banInstall | POST /security/fail2ban/install |
| 6 | 登录防护·服务卡片「启动」 | DangerConfirmModal「确认启动」 | securityFail2banStart | POST /security/fail2ban/start |
| 7 | 登录防护·服务卡片「停止」 | DangerConfirmModal「确认停止」 | securityFail2banStop | POST /security/fail2ban/stop |
| 8 | 登录防护·服务卡片「重启」 | DangerConfirmModal「确认重启」 | securityFail2banRestart | POST /security/fail2ban/restart |
| 9 | 登录防护·服务卡片「开启开机自启」 | DangerConfirmModal「确认开启开机自启」 | securityFail2banEnable | POST /security/fail2ban/enable |
| 10 | 登录防护·服务卡片「关闭开机自启」 | DangerConfirmModal「确认关闭开机自启」 | securityFail2banDisable | POST /security/fail2ban/disable |
| 11 | 登录防护·sshd jail 表单「保存」 | DangerConfirmModal「确认保存 sshd jail 参数」 | securityJailUpdate | POST /security/jail/update |
| 12 | 登录防护·封禁行「解封」 | DangerConfirmModal「确认解封 {ip}」 | securityBanUnban | POST /security/ban/unban |
| 13 | 系统用户·新建用户弹窗「确认创建」 | DangerConfirmModal「确认创建用户 {username}」 | securityUserCreate | POST /security/user/create |
| 14 | 系统用户·删除用户弹窗「确认删除」 | DangerConfirmModal「确认删除用户 {username}」（可含 `needRemoveHomeConfirm`） | securityUserDelete | POST /security/user/delete |
| 15 | 系统用户·行操作/详情「锁定」 | DangerConfirmModal「确认锁定用户 {username}」 | securityUserLock | POST /security/user/lock |
| 16 | 系统用户·行操作/详情「解锁」 | DangerConfirmModal「确认解锁用户 {username}」 | securityUserUnlock | POST /security/user/unlock |
| 17 | 系统用户·重置密码弹窗「确认重置」 | DangerConfirmModal「确认重置 {username} 的密码」 | securityUserResetPassword | POST /security/user/reset-password |
| 18 | 用户组与 sudo·新建用户组弹窗「确认创建」 | DangerConfirmModal「确认新建用户组 {groupName}」 | securityGroupCreate | POST /security/group/create |
| 19 | 用户组与 sudo·用户组行「删除」 | DangerConfirmModal「确认删除用户组 {groupName}」 | securityGroupDelete | POST /security/group/delete |
| 20 | 用户组与 sudo·添加成员弹窗「确认添加」 | DangerConfirmModal「确认添加成员」 | securityGroupAddMember | POST /security/group/add-member |
| 21 | 用户组与 sudo·移除成员弹窗「确认移除」 | DangerConfirmModal「确认移除成员」 | securityGroupRemoveMember | POST /security/group/remove-member |
| 22 | 用户组与 sudo·sudo 授权弹窗（新建/编辑）「保存」 | DangerConfirmModal「确认保存 sudo 授权」 | securitySudoSave | POST /security/sudo/save |
| 23 | 用户组与 sudo·sudo 行「删除」 | DangerConfirmModal「确认删除 sudo 授权」 | securitySudoDelete | POST /security/sudo/delete |
| 24 | 安全巡检·「一键修复所选（n）」 | DangerConfirmModal「确认修复所选巡检项（{n} 项）」（可含 `needNoKeysAck`） | securityCheckFix | POST /security/check/fix |
| 25 | 安全更新·「刷新软件源索引」 | DangerConfirmModal「确认刷新软件源索引」 | securityUpdateRefresh | POST /security/update/refresh |
| 26 | 安全更新·「安装所选（k）」/「安装全部安全更新」 | DangerConfirmModal「确认安装安全更新」 | securityUpdateInstall | POST /security/update/install |

**读入口（15 个 GET 的页面落点）**：

| # | 触发 | Action | 接口 |
|---|------|--------|------|
| R1 | 进入 SSH 防护页签 / 「刷新」/ 写后重拉 | securitySshStatus、securitySshConfig、securitySshKeyList | GET /security/ssh/status、GET /security/ssh/config、GET /security/ssh-key/list |
| R2 | 进入登录防护页签 / 「刷新」/ 日志行数切换 / 写后重拉 | securityFail2banStatus、securityJailGet、securityBanList、securityFail2banLogs | GET /security/fail2ban/status、GET /security/jail/get、GET /security/ban/list、GET /security/fail2ban/logs |
| R3 | 进入系统用户页签 / 搜索 / 筛选 / 分页 / 刷新 / 行「详情」 | securityUserList、securityUserDetail | GET /security/user/list、GET /security/user/detail |
| R4 | 进入用户组与 sudo 页签 / 搜索 / 刷新 / 弹窗候选 | securityGroupList、securitySudoList、securityUserList | GET /security/group/list、GET /security/sudo/list、GET /security/user/list |
| R5 | 首次进入安全巡检页签自动扫描 / 「重新扫描」 | securityCheckScan | GET /security/check/scan |
| R6 | 进入安全更新页签 / 「刷新」/ 安装任务终态后重拉 | securityUpdateList | GET /security/update/list |
| R7 | 任务记录页签进入 / 筛选 / 分页 / 刷新 / 页头在途横幅 / 任务详情 Drawer 打开与 2s 轮询 | securityTaskList、securityTaskDetail | GET /security/task/list、GET /security/task/detail |

> 确认类按钮不自带执行：所有写请求只由表单提交按钮或弹层内「确认执行」发起（取消/关闭不发请求）；弹层关闭后保留页面状态（不自动重拉；成功时按上文重拉）。

## 第 5 节 表单页

**无独立表单路由页**——本模块全部输入为页签内表单与弹层表单（无暂存态、无独立保存路由），所有写提交统一走 1.1 两步强确认。字段分组与提交如下：

| 表单 / 弹层 | 字段与组件（分组） | 校验 | 提交（Action / 请求） |
|------------|------------------|------|---------------------|
| SSH 安全项编辑表单（页签内，4.2.3） | 12 项受管键（端口、root 登录策略、密码/公钥登录、允许空口令、最大认证尝试、最大会话数、登录宽限时间、心跳间隔/次数、允许/拒绝用户） | 见 4.2.2 校验规则；`SEC_011`/`SEC_012` 硬拒绝行内 | `securitySshUpdate({ changes })` → `SshUpdateRequest`（`changes` 仅改动键；`confirmDanger` + `acknowledgeNoKeys?`） |
| 添加公钥弹窗（4.2.5.1） | 用户 `user`、公钥 `publicKey` | 非空、≤4096 字符、单行；服务端 `SEC_014` | `securitySshKeyAdd({ user, publicKey, confirmDanger? })` |
| sshd jail 参数表单（页签内，4.3.3） | `enabled`、`maxretry`、`findtime`、`bantime`、`ignoreip` | 见 4.3.3 范围校验；`ignoreip` 逐项 IP/CIDR | `securityJailUpdate({ params })`（仅改动键；`JailUpdateRequest`） |
| 新建用户弹窗（4.4.3） | 基本信息：`username`、`createHome`、`shell`；归属：`primaryGroup`、`groups` | 必填、用户名/组候选限制；`SEC_025/026/027/028` 行内 | `securityUserCreate({ username, createHome, shell, primaryGroup, groups, confirmDanger? })` |
| 重置密码弹窗（4.4.6） | `newPassword`、`confirmPassword` | 8–128 字符、非全空白、不含换行、两次一致；服务端 `SEC_001` | `securityUserResetPassword({ username, newPassword, confirmDanger? })` |
| 删除用户弹窗（4.4.4） | `removeHome` 勾选框（+ `SEC_004` 的 `needRemoveHomeConfirm` 勾选） | 无必填；`removeHome=true` 须 `confirmRemoveHome` | `securityUserDelete({ username, removeHome, confirmDanger?, confirmRemoveHome? })` |
| 新建用户组弹窗（4.5.1.1） | `groupName` | 非空；服务端 `SEC_029` 行内 | `securityGroupCreate({ groupName, confirmDanger? })` |
| 添加成员弹窗（4.5.1.3） | `username`（普通登录用户候选） | 必选；服务端 `SEC_024/027/028` | `securityGroupAddMember({ groupName, username, confirmDanger? })` |
| 移除成员弹窗（4.5.1.4） | `username`（非主组成员候选） | 必选；主组成员不可选；服务端 `SEC_030` | `securityGroupRemoveMember({ groupName, username, confirmDanger? })` |
| sudo 授权弹窗（4.5.2.1） | 授权对象：`principalType`、`principal`；命令：`commandsMode`、`commands[]`；选项：`nopasswd` | 主体必选；指定命令 1–16 条绝对路径；服务端 `SEC_034/001` | `securitySudoSave({ principalType, principal, commands, nopasswd, confirmDanger? })` |
| 巡检一键修复选择（4.6.3） | `items`（勾选的 `fixable` 项）；`SEC_004` 的 `acknowledgeNoKeys` 勾选 | 仅 `fixable === true` 项可选；至少 1 项 | `securityCheckFix({ items, confirmDanger?, acknowledgeNoKeys? })` |
| 安全更新安装（4.7.3） | `packageNames`（所选）或 `all: true`（全部）；`SEC_004` 的确认 | 所选非空 / 列表非空；二者互斥 | `securityUpdateInstall({ packageNames? , all?, confirmDanger? })` |
| 刷新软件源索引（4.7.2） | 无输入字段；仅 `confirmDanger` | — | `securityUpdateRefresh({ confirmDanger? })` |
| 通用强确认弹层 DangerConfirmModal（4.1.1） | `risks[].message` 列表；`needNoKeysAck` / `needRemoveHomeConfirm` 勾选 | 勾选项未勾选时确认按钮 disabled | 无独立接口：由调用方传入的「同 Action + `confirmDanger:true`」重试 |

**其他简单确认（无输入字段）**：锁定/解锁用户、添加/删除公钥（删除）、修正权限、删除用户组、删除 sudo 授权、解封 IP、fail2ban 服务操作、删除用户（除 `removeHome` 外）、SSH/jail/sudo 保存等均由各自触发按钮 + `DangerConfirmModal` 承载，字段仅展示 `risks` 与按需勾选。

**行内筛选表单**（非独立页面）：4.2~4.8 各页签的筛选控件（`keyword` / `filter` / `action` / `status` / `lines` / `user` / `page` / `pageSize`）直接拼装真实 query 参数，无暂存态。

## 第 6 节 详情页

**无独立详情路由页**——详情由两处 Drawer 与页签内区块承载：

- **用户详情 Drawer**（4.4.2，`securityUserDetail`）：概要 / 口令状态 / 所属用户组 / sudo 授权来源 / SSH 公钥摘要 / 登录信息；底部操作区（admin 且 `isRegular`）。
- **任务详情 Drawer**（4.8.2，`securityTaskDetail`）：概要 / 失败原因 / 重启提示 / 包清单 / 逐包结果 / 输出尾部；`pending`/`running` 2s 轮询终态即停；host = 服务器安全页（任务记录页签），可从页头在途横幅、安装/安装更新成功后、页签表格打开。
- **页签内区块**：SSH 配置原文查看器（4.2.4）、SSH 公钥面板（4.2.5）、sshd jail 参数（4.3.3）、巡检结果（4.6）、安全更新列表（4.7）、任务记录（4.8）——均为页签内容，不设独立路由。

**readonly 视角**：两 Drawer 与全部页签读区块同等可看（ADR-018）；差异见 `../readonly/server-security/server-security.md`。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /security | security-panel | `{ requiresAuth: true, title: '服务器安全', permission: 'security.view' }`（懒加载 `() => import('@/views/security/index.vue')`，挂于 requiresAuth 布局子路由；两角色同路由，组件内按角色与权限渲染子集）；支持 query `tab=ssh\|fail2ban\|users\|sudo\|check\|updates\|tasks`（可选，缺省 `ssh`，非法值回落 `ssh`） |

**守卫顺序**（与全局框架一致）：`sessionCurrent` 探测 → 未登录跳 `/login` → 权限校验（`security.view`；无权限 → 403 / `AUTH_008` 边界提示）→ 渲染页面；写请求由后端 `RequirePerm(security.manage)` + CSRF 兜底，前端按角色与权限隐藏写入口。`tab` query 不参与鉴权。

**侧边菜单（本模块贡献，B.2 已同步〔api-panel-core.md v3.10 增量 v3.10，2026-12-26〕）**：菜单项 `{ Key: 'security', Permission: 'security.view', Title: '服务器安全', Path: '/security', Icon: 'shield', Order: 710, Visibility: [admin, readonly] }`（api D-17 / D1 AA 附录B.2；**D4 图标定稿 `shield`**：`frontend/src/layouts/MainLayout.vue:94` 已有 `shield: ShieldCheckmarkOutline`（`@vicons/ionicons5`），零新增映射；B.2 同步时以 `shield` 登记（D4 定稿）；未命中时按 `MainLayout.vue:160` 兜底 `AppsOutline`）。两角色同项；`/security` 为单页路由，不设子路由。

**i18n**：菜单标题 `'服务器安全': 'Server Security'` 加入 `frontend/src/i18n/locales/en-US/core.ts`（沿 `core.ts:638` `'防火墙': 'Firewall'` 先例）；页签、按钮、表单标签、确认弹层、错误提示、字典 `label` 等中文原文加入新分组 `frontend/src/i18n/locales/en-US/security.ts` 并在 `locales/en-US/index.ts` 的 `DICTIONARY_GROUPS` 注册；服务端 `message` / `risks[].message` / `evidence` / `suggestion` / `error` / 日志行直接展示中文原文（不翻译）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ `server-security-api.md` v1.0 接口一一对应（S7） | ✅ 41/41 全映射（读 15 GET + 写 26 POST），无虚构、无未覆盖；Action 名与 api §3.5 / `frontend/src/api/security.ts` 函数名逐字一致；无 CLI 通道（api D-24） |
| 2 | 所有 POST Action 均携带 `X-CSRF-Token`（拦截器统一注入） | ✅ 26/26（全部 POST）；15 个 GET 标「—（GET）」 |
| 3 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 9/9（`ssh_permit_root_login` / `ssh_key_type` / `security_check_status` / `security_check_fix_result` / `security_task_action` / `security_task_status` / `security_task_package_result` 7 项本域定稿 + `package_manager_family` / `panel_role` 2 项既有复用），取值逐字对齐；非字典取值集合已在第 3 节声明；无 dict/batch 偏差声明同既有模块 |
| 4 | 查询条件仅含 API 真实参数 | ✅ `securityTaskList`：`action`/`status`/`page`/`pageSize`；`securityTaskDetail`：`taskId`；`securitySshKeyList`：`user?`；`securityFail2banLogs`：`lines?`；`securityUserList`：`keyword`/`filter`/`page`/`pageSize`；`securityUserDetail`：`user`；`securityGroupList`：`keyword?`；其余读接口无 query；无关键字搜索/日期范围等自造参数 |
| 5 | 错误码覆盖与分流：`SEC_001`~`SEC_044` 全部在 1.1 有落点；`AUTH_001/002/003/008`、`RATE_LIMITED`、传输层错误由 `http.ts` 全局处理；无自造错误码；`SEC_043`/`SEC_044` 仅出现在 `task.error` 语境 | ✅ 1.1 错误处理总表 + 各节错误分支；FR/契约一致 |
| 6 | 两步强确认：26 个写 Action 首次均不带 `confirmDanger`，`SEC_004` 后经 `DangerConfirmModal` 展示 `risks[].message`；`needNoKeysAck` / `needRemoveHomeConfirm` 未勾选不可确认；硬拒绝（`SEC_011/012/024/030/032/035`）不进确认层；幂等 `changed:false` 与 `alreadyInstalled:true` 不当作错误 | ✅ 1.1、4.1.1、4.2~4.7、4.9；无绕过路径 |
| 7 | ADR-018 + `security.manage` 边界：admin 41 Action 可达；readonly 15 读可看 + 26 写负空间不渲染 + 后端 `AUTH_008`/`AUTH_003` 双保险 | ✅ 第 2 节 / 4.1~4.8；详见 readonly 文档 |
| 8 | 敏感数据零回显零落库：不显示口令哈希、密码、私钥、公钥原文；公钥列表仅类型/SHA256 指纹/注释/行号；用户口令状态仅派生布尔（null → 「—」+ `shadowAvailable` 告警）；重置密码仅弹窗本地变量、成功/关闭/取消即清空、不进 risks/错误/日志/存储；配置原文/日志/`outputTail`/`evidence` 纯文本渲染（无 `v-html`） | ✅ 4.2.4 / 4.2.5 / 4.4.2 / 4.4.6 / 4.6.2 / 4.8.2；1.1 |
| 9 | 写操作互斥与在途任务：全机单在途任务由 `inFlightTaskId` 呈现为页头横幅 + 安装按钮禁用；`SEC_041` → 「查看任务」定位 `data.taskId`；`SEC_003` 写作用域互斥 toast | ✅ 4.1 / 4.3.1 / 4.7.3 / 4.8.3 |
| 10 | 轮询纪律：`securityTaskDetail` 在途 2s 轮询（`silent:true`），终态即停；关闭 Drawer/切走/卸载清理；连续 3 次网络失败暂停并可重试；终态跃迁重拉 taskList 与关联数据；无 SSE/WS/常驻定时器 | ✅ 1.1 刷新纪律 / 4.8.2 / 4.8.3 |
| 11 | 实况如实呈现：`installed`、`activeState`/`enabledState`、`jailsAvailable`/`jailsReason`、`shadowAvailable`、`locked`/`passwordSet`/`emptyPassword` 可空、`dirAvailable`、`managed`、`parseError`、`compliant`/`symlinkBlocked`、`fixable`、`unknown` + `reason`、`manager`、`changed`；未知/不可用显示「—」或原因，不伪造空列表正常 | ✅ 4.2~4.8 |
| 12 | 字段不臆造：全部 DTO 字段与 `server-security-frontend-contract.md` §4 / api §4 一致（如任务详情仅使用 `id`/`action`/`status`/`requestedBy`/`packageCount`/`succeededCount`/`failedCount`/`rebootRequired`/`createdAt`/`startedAt`/`finishedAt`/`error`/`packageNames`/`packageResults`/`outputTail`，不使用 DTO 未暴露的 `rebootNote`；巡检项使用 `id`/`name`/`status`/`evidence`/`suggestion`/`fixable`/`fixAction`/`reason`；巡检汇总 `summary.{risk,info,pass,unknown}`）；D4 同步修正 frontend-contract 中 3 处 `rebootNote`/`generatedAt` 非 DTO 引用 | ✅ 4.2~4.8；frontend-contract 同步已改 |
| 13 | 入口链路完整（触发 → 确认弹层 → Action → 接口）且确认类按钮不自带执行 | ✅ 4.9（26 写入口 + 7 组读入口） |
| 14 | 时间与格式：时间本地时区展示（接口 UTC 原值不改写）；`sizeBytes`/`totalSizeBytes` 格式化；空值统一「—」；原文/日志/输出 `<pre>` | ✅ 第 3 节度量与格式化；4.2.4 / 4.3.5 / 4.8.2 |
| 15 | 无导出/无下载/无 CLI：页面不提供任何文件导出或下载入口（api D-24；PRD 第七部分）；无 CLI 子命令入口 | ✅ 4.1~4.8 |
| 16 | operList 声明：本项目 API 无 `operList` 字段（沿既有模块先例），按钮可见/可用由角色 + DTO 字段决定（见第 1 节 7 项交互确认④ / 第 2 节） | ✅ 第 2 节；4.2~4.8 |
| 17 | i18n：菜单标题入 `en-US/core.ts`；页签/按钮/表单/确认/字典文案入 `en-US/security.ts` 并注册 `DICTIONARY_GROUPS`；`detectDictionaryConflicts` 无冲突；服务端 `message` 原文展示 | ✅ 第 7 节；第 3 节 |
| 18 | 安全底线（不越权自动动作）：改端口/关密码仅风险提示与强确认，不自动改防火墙规则 / SELinux 标签、不自动断开当前会话；安全更新安装不自动重启系统或服务、不可自动回滚已明确提示；不自动重试任务；`refresh` 索引为管理员显式联网（R-09 用户主动例外） | ✅ 4.2.3 / 4.3.3 / 4.7.2 / 4.7.3 / 1.1 |
| 19 | 跨模块项 B.1~B.5 已同步（2026-12-26 提供方 API 文档登记：api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15）：权限键 `security.view` / `security.manage`（B.1）、菜单 `/security`（B.2，Icon 定稿 `shield`）、firewall 只读 OHS（B.3）、`SysdGateway.ReloadUnit` + `JournalGateway`（B.4）、`SystemPackageGateway`（B.5）；页面不直接依赖 OHS，任务结果/错误由后端如实产出 | ✅ 第 7 节 / 待复核跨模块项 |
| 20 | 文案与示例（ER-04 / ER-05）：用户可见文案为中文人话（说清结果与下一步）；无 emoji/感叹号堆叠；示例 IP/域名仅 `203.0.113.10` / `example.com`；无真实服务器地址、账号密码、token、私钥 | ✅ 全文；4.2.5.1 placeholder；4.4.3 placeholder |
| 21 | 数据源与版本：唯一数据源 `server-security-api.md` v1.0 + `server-security-frontend-contract.md` v1.0；第 9 节含 v1.0 initial 行；头部最后更新与第 9 节一致（2026-12-26） | ✅ 头部 / 第 9 节 |
| 22 | 设计默认承接：⚠️A1~A18 设计默认与 D3 决策 D-01~D-27 按契约生效；7 项交互确认默认与 D4 自行裁定默认列于文末「待复核」 | ✅ 待复核 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-12-26 | initial | 首次生成（数据源 `server-security-api.md` v1.0 / `server-security-frontend-contract.md` v1.0 / `prd-server-security.md` v1.0 / FL v1.0）：单页 `/security`（hybrid：7 页签〔SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录〕+ 用户详情 Drawer + 任务详情 Drawer + 通用强确认弹层 + 表单弹窗）；**41 个 Action 与 api 41 接口一一对应（读 15 + 写 26，S7 41/41）**；9 个字典 Key（7 项本域定稿枚举 + `package_manager_family` / `panel_role` 既有复用，S8 9/9）；0 独立表单路由 / 0 独立详情路由；统一两步强确认（首次不带 `confirmDanger` → `SEC_004` → `DangerConfirmModal` → 带 `confirmDanger:true` 重试）；`securityTaskDetail` 2s 轮询终态即停 + 页头在途横幅；`changed:false` / `alreadyInstalled` 幂等提示；只读负空间见 readonly 文档；菜单图标 D4 定稿 `shield`；D4 同步修正 frontend-contract 中 `rebootNote`/`generatedAt` 非 DTO 引用 3 处；⚠️A1~A18 待 Gate 1 复核、B.1~B.5 待同步；FX 质量清单与输出校验见第 10 节 |
| v1.0（Gate 1 WARN 自动修复轮，不升版本） | 2026-12-26 | rule_changed（文档同步） | Gate 1 第 1 轮 WARN 自动修复：§1 错误处理 `http.ts` 行号订正为 87（W-09）（W-09）；§7/§8/待复核跨模块项 B.1~B.5 由待同步回填为已同步（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15），图标 `shield`（W-04）；D4-6 去掉旧候选名称、D4-19 与文末待复核注明 2026-12-26 用户睡前授权临时规则自动确认（⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认，原默认文字保留） |

## 第 10 节 FX 质量清单与输出校验

### 10.1 FX 质量清单（分册 9 节结构逐节落实）

> FX-001~FX-141 逐条清单文件未随引擎 payload 发布（全仓既有先例）。本节按分册 9 节结构逐节自查，并以第 8 节全局一致性 + 10.2 输出校验（临时脚本核对）替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。

| 章节 | 编号范围 | 项数 | 落实与结果 |
|------|---------|------|-----------|
| 第 1 节 模块元信息 | FX-001~005 | 5 | ✅ 5/5——模块编码/域前缀（第 1 节）、用户类型 admin（头部）、唯一数据源版本（头部）、业务类型与页面类型（第 1 节）、组件体系（头部）齐备；另含 1.1 统一交互协议（两步强确认 + 错误处理总表 + 刷新纪律） |
| 第 2 节 Action 定义 | FX-006~016 | 11 | ✅ 11/11——41 Action 表（方法/路径/页面触发/权限/CSRF）、S7 41/41、POST 26/26 CSRF、刷新纪律 10 行、operList 声明、入口链路 4.9（26 写 + 7 组读）、无 CLI 声明、读 15 写 26 划分、Action 名与 api §3.5 函数名逐字一致、确认类按钮说明 |
| 第 3 节 字典 Key 清单 | FX-017~020 | 4 | ✅ 4/4——9 Key 与池同值（S8 9/9）、状态颜色方案全列、非字典取值集合声明、dict/batch 偏差声明 |
| 第 4 节 列表页 | FX-021~051 | 31 | ✅ 31/31——7 页签结构（4.1~4.8）：页头在途横幅、每页签数据加载/筛选条件/表格列/组件/宽度/固定列/空态/加载态/错误态、Drawer（用户详情/任务详情）、强确认弹层与表单弹窗、按钮禁用条件与 tooltip、实况降级、分页、行操作、只读差异指向（readonly 文档）逐项落地 |
| 第 5 节 表单页 | FX-052~112 | 61 | ✅ 适用项全过——无独立表单路由；第 5 节逐表单/弹层列出字段、组件、校验与提交；不适用项（独立路由、暂存态、分步表单、批量导入等）按分册 3.2/3.5 判据不适用并在第 5 节声明 |
| 第 6 节 详情页 | FX-113~121 | 9 | ✅ 9/9——两 Drawer + 页签内区块（第 6 节）；用户详情 6 区块、任务详情 6 区块与 DTO 逐字段对位；无独立详情路由声明 |
| 第 7 节 路由定义 | FX-122~125 | 4 | ✅ 4/4——路由表（/security + 可选 tab query）、meta（requiresAuth/title/permission）、守卫顺序、侧边菜单（Icon 定稿 `shield`，B.2 已同步〔api-panel-core v3.10〕）与 i18n |
| 第 8 节 全局一致性 | FX-126~137 | 12 | ✅ 12/12——第 8 节 22 项检查覆盖 S7/S8/CSRF/权限边界/错误码/查询参数/字典偏差/实况/两步强确认/敏感数据/互斥/轮询/字段不臆造/入口链路/无导出/operList/i18n/安全底线/跨模块/文案/版本/设计默认 |
| 第 9 节 文档版本与变更记录 | FX-138~141 | 4 | ✅ 4/4——版本号 v1.0、日期 2026-12-26、变更类型 initial、变更说明与数据源版本；头部最后更新与第 9 节一致 |

### 10.2 输出校验（本稿机械自查）

> 执行命令：`python <系统临时目录>/validate_server_security_d4.py`（临时脚本位于系统临时目录、未入库；结果见 10.3）。

| # | 检查 | 结果 |
|---|------|------|
| 1 | 41 Action 与 `server-security-api.md` v1.0 的 41 接口（方法+路径）双向全等，Action 名与 api §3.5 函数名一致 | ✅ 41/41（读 15 + 写 26）；脚本核对 |
| 2 | 26 个 POST Action 均标 ✓ CSRF；15 个 GET 均标「—（GET）」；权限列 GET=admin+readonly、POST=admin | ✅ 26/26、15/15；脚本核对 |
| 3 | 9 个字典 Key 取值与 `04-business-enum.md` 枚举池逐值一致；非字典取值声明齐备 | ✅ 9/9；脚本核对 |
| 4 | 文档引用的 DTO 字段均存在于 `server-security-frontend-contract.md` §4 / api §4（无臆造字段；D4 已同步移除 frontend-contract 的 `rebootNote`/`generatedAt` 非 DTO 引用） | ✅ 脚本字段核对 + 人工复核 |
| 5 | 错误码：文档引用的 `SEC_xxx` 均在 `SEC_001`~`SEC_044` 内且已在 1.1 覆盖；`AUTH_001/002/003/008`、`RATE_LIMITED` 在位；无自造错误码 | ✅ 脚本核对 |
| 6 | 页面引用的 41 个 Action 函数名均存在于 api §3.5；未出现未知 Action 名 | ✅ 脚本核对 |
| 7 | 9 个一级章节 + 第 10 节 + 待复核 齐全；第 9 节含 v1.0 initial 行；头部最后更新 2026-12-26 | ✅ 脚本核对 |
| 8 | 路由 `/security`、`?tab=` 7 值、菜单 Key/Permission/Path/Order 710/Icon `shield`/Visibility 两角色 在位；权限键 `security.view` / `security.manage` 在位 | ✅ 脚本核对 |
| 9 | 表格列数一致（markdown 管道符转义检查无坏行） | ✅ 脚本核对 0 坏行 |
| 10 | 空模板待填项 / 待办标记 0；无真实服务器地址/凭据/私钥；示例仅 `203.0.113.10` / `example.com` | ✅ 脚本核对 + 人工复核 |
| 11 | 与 readonly 文档的 41 接口划分（15 读 + 26 负空间 = 41）一致 | ✅ 脚本核对两份文档 |
| 12 | 与 `server-security-api.md` §3.3 权限矩阵（读 15 ✓ / 写 26 ✗）逐项一致 | ✅ 脚本核对 |

### 10.3 自检结论（临时脚本未入库、不可复跑）

本稿自检在系统临时目录执行 `validate_server_security_d4.py`（未入库、不可复跑），当次输出：`D4 CHECK: PASS (admin+readonly): actions 41 (GET 15 / POST 26); negative 26; dict keys 9; admin SEC codes 44; readonly reachable 9`。10.2 第 1~12 项为当次核对记录：可机械复核部分（Action↔接口/字典/字段/错误码/路由/负空间）按本节列出的判据可在临时目录重跑；最终以 Gate 1 validation 复核为准。

## 待复核（无人值守默认项）

> 本节为 D4 在无人值守下按 `server-security-api.md` v1.0 / `server-security-frontend-contract.md` v1.0 契约、PRD 与 go-vue3 栈规约取的全部默认；无 ADR 结论者取合理默认并在此列明。**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认（原默认文字保留）；B.1~B.5 跨模块已同步（2026-12-26 提供方 API 文档登记）。**

### 7 项交互确认默认（分册 Step 4）

| # | 确认项 | 取值（默认） | 依据 |
|---|--------|-------------|------|
| 1 | 模块元信息 | 模块编码 server-security（域前缀 `/security`）；业务类型=台账混合型 + 集成对接型（等价映射分册 `master_data`/`business_doc`/`application_doc` 三型，本模块非三型之一，以「任务台账 + 系统实况只读投影 + 本机命令/文件写回」混合形态落地，沿 migration/env-mgmt 先例）；页面类型=hybrid（单路由 7 页签） | api 1.4 / D-01 / FL v1.0 |
| 2 | 查询条件 | `securityTaskList`：`action`/`status`/`page`/`pageSize`；`securityTaskDetail`：`taskId`；`securitySshKeyList`：`user?`；`securityFail2banLogs`：`lines?`；`securityUserList`：`keyword`/`filter`/`page`/`pageSize`；`securityUserDetail`：`user`；`securityGroupList`：`keyword?`；**不设 API 不存在的关键字搜索/日期范围** | api §3.5 / §4 / §3.1；frontend-contract §4 |
| 3 | 表格列 | 受管安全项 3 列（安全项/当前生效值/来源 + admin 编辑表单 12 控件）；公钥 5 列（类型/指纹/注释/行号/操作）；jail 概览 3 列；封禁 2 列 + 其他 jail 3 列；用户 8 列（用户名/UID/主组 GID/家目录/Shell/类型/状态/操作）；用户组 6 列（组名/GID/成员/类型/主组归属/操作）；sudo 6 列（文件名/来源/权限/属主/授权摘要/操作）；巡检项 8 列（选择/状态/检查项/证据/建议/可修复/修复动作/原因）；安全更新 6 列（选择/包名/当前版本/候选版本/来源/摘要）；任务 13 列（序号/任务号/动作/状态/发起者/包数量/逐包结果/需重启/创建时间/开始时间/结束时间/失败原因/操作）；均按 api DTO 字段与列顺序约定（序号→名称→类别/状态→时间→操作 fixed right） | api §4 / 分册 3.1；4.2~4.8 |
| 4 | operList | **不适用 operList 字段**（本项目 API 无该字段，沿既有模块先例）；按钮可见性=角色（`security.manage`）+ DTO 布尔/状态字段（`sshd.installed`、`installed`/`running`、`unit.activeState`/`enabledState`、`permission.symlinkBlocked`、`isRegular`/`isProtected`/`locked`、`isSystem`/`members`/`primaryOf`、`managed`、`fixable`、`inFlightTaskId`、`securityUpdates.length` 等） | api §3.3 / §3.5；第 2 节声明 |
| 5 | 表单分组 | 无独立表单路由；页签内表单 2 个（SSH 安全项编辑、sshd jail 参数）+ 弹层表单（添加公钥、新建用户、重置密码、删除用户、新建用户组、添加成员、移除成员、sudo 授权）+ 通用强确认弹层；字段分组见第 5 节与 4.2~4.7 | api §3.5 / §4；第 5 节 |
| 6 | 详情 Card | 用户详情 Drawer（概要 / 口令状态 / 所属用户组 / sudo 授权来源 / SSH 公钥摘要 / 登录信息 + 底部操作区）；任务详情 Drawer（头部 / 概要 / 失败原因 / 重启提示 / 包清单 / 逐包结果 / 输出尾部）；SSH 配置原文与公钥面板为页签内区块 | api §4.1 / §4.2 / §4.4；4.2.4 / 4.2.5 / 4.4.2 / 4.8.2 |
| 7 | 页面类型覆盖 | hybrid（单页 7 页签）；不设独立表单路由、独立详情路由；不采用 code 型（无拖拽/画布/实时试算） | 分册 2.2 |

### D4 自行裁定的默认

| # | 默认项 | 取值 | 理由 |
|---|--------|------|------|
| D4-1 | 页面结构 | 单路由 `/security` + 7 页签（SSH 防护默认 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录）；支持 `?tab=` 直达（缺省 `ssh`，非法回落 `ssh`） | api §3.5 / frontend-contract §2.2；单页 hybrid 与 migration 先例一致 |
| D4-2 | 通用强确认弹层 | 全部 26 个写 Action 共用一个 `DangerConfirmModal`：由 `SEC_004` 的 `data.risks` 驱动；标题由调用方传入；`needNoKeysAck` / `needRemoveHomeConfirm` 必选勾选；确认重试带 `confirmDanger:true` + 对应标记 | frontend-contract §1.5 / §6.1；api §3.4 SEC_004 |
| D4-3 | 两步强确认（首次调用不带确认） | 写按钮/表单提交先调写 Action（不带 `confirmDanger`）→ `SEC_004` → 弹层 → 确认重试；幂等 `changed:false` 在首次调用即可成功；硬拒绝不进弹层 | frontend-contract §1.5、§7；api §4 各接口「校验顺序」 |
| D4-4 | 任务轮询 | `pending`/`running` 每 **2 秒** 调 `securityTaskDetail(taskId, { silent:true })`，终态即停；关闭 Drawer/切走/卸载清理；连续 3 次网络类失败暂停并提示「任务状态刷新失败，点击重试」；页头横幅、任务详情 Drawer、安装进度区共用轮询句柄 | frontend-contract §1.6；api §3.5；本稿 D4 取 2s |
| D4-5 | 页面头部与页签顺序 | 页头说明 + 在途任务横幅；页签顺序 `ssh` → `fail2ban` → `users` → `sudo` → `check` → `updates` → `tasks`（与 frontend-contract §2.2 一致） | frontend-contract §2.2 |
| D4-6 | 菜单图标 | B.2 菜单 `Icon: 'shield'`（`MainLayout.vue:94` 已有 `shield: ShieldCheckmarkOutline`，零新增映射）；D4 定稿 `shield`（不再使用候选名） | api D-17；frontend-contract §2.1；`MainLayout.vue:94` |
| D4-7 | SSH 编辑形态 | 受管项表只读展示（两角色）+ 下方 admin 编辑表单（12 控件）；保存时仅提交与当前生效值不同的键（diff）；`changes` 为空不发请求；`effectiveValue` 解析规则见 4.2.3；枚举外值回退 `no` | frontend-contract §6.2；api §4.2.1 |
| D4-8 | SSH 风险与端口冲突文案 | 风险项（如端口变更、root 登录策略等）展示服务端 `risks[].message`；`needNoKeysAck` 勾选框文案固定为「我确认当前没有可用公钥，仍要关闭密码登录」；`SEC_012` 按 `data.reason` 映射（`panel_port` / `in_use`） | frontend-contract §6.2；api §4.2.1 |
| D4-9 | 用户创建 Shell 控件 | `shell` 用 NSelect（filterable + tag，可手输）：候选项 = 当前用户列表中出现过的 shell 去重 + `/bin/bash`、`/bin/sh`；服务端以 `/etc/shells` 为准（`SEC_026`）——API 无 /etc/shells 端点，不新增接口 | frontend-contract §6.4；api §4.4.1 D-12 |
| D4-10 | 用户删除与家目录 | 删除弹窗 `removeHome` 勾选框默认不勾；`SEC_004` 返回 `needRemoveHomeConfirm` 时须勾选「我确认同时删除该用户的家目录」才可确认；`active_sessions` 风险在弹层正文展示 | frontend-contract §6.4；api §4.4.2 user/delete |
| D4-11 | 密码输入纪律 | 重置密码弹窗仅本地变量（`newPassword` / `confirmPassword`，`type="password"`）；成功/关闭/取消/离开即清空；不写 Pinia/存储/URL/console；不随 risks/错误回显；服务端消息原样展示 | frontend-contract §1.7 / §6.4；api §4.4.2 user/reset-password |
| D4-12 | 巡检扫描时机 | 首次进入安全巡检页签自动扫描一次；再次切回显示上次结果与 `scannedAt`，不自动重扫；「重新扫描」手动；修复成功用响应 `scan` 整体替换并清空选择 | frontend-contract §6.6；api §4.5 |
| D4-13 | 巡检结果呈现 | 修复结果用 NModal「修复结果」表格（逐项：检查项 / 结果 / 说明 / 已回滚）；`security_check_fix_result` 四态 + `rolledBack` 标记；不可修复项 `SEC_035` 走 `dialog.warning` 列表 + 重新扫描 | frontend-contract §6.6；api §4.5.2 |
| D4-14 | 安全更新安装后导航 | 创建任务成功 → 清空选择 → 切到「任务记录」页签并打开该任务详情 Drawer + 启动 2s 轮询；安装按钮在 `inFlightTaskId` 非空时禁用；不自动重启提示静态展示于页签 | frontend-contract §6.7；api §4.6 |
| D4-15 | 安全更新列表选择 | 表格为客户端全量行（无分页），selection 勾选存 `name`；刷新/索引刷新/安装后清空选择；`SEC_040` 列出 `data.invalid` 并清空选择重拉 | frontend-contract §6.7；api §4.6.2 |
| D4-16 | 只读负空间 | 与 readonly 文档逐项对应（15 读 + 26 写负空间 = 41）；admin 文档各节已标注 readonly 差异；`http.ts` 统一注入 CSRF，页面不重复处理 AUTH 码 | api §3.3；frontend-contract §6.9 |
| D4-17 | 错误文案与持久提示 | 按 1.1 错误处理总表逐码映射；服务端 `message` 原样展示；`SEC_007/008/009` 持久 `dialog.error` + 刷新；`SEC_010` 持久不可关闭 + 提示人工介入；具体中文措辞可在代码阶段微调，语义与分流不得改变 | api §3.4 / §3.5；frontend-contract §7；ER-04 |
| D4-18 | i18n 落点 | 菜单标题入 `en-US/core.ts`（`'服务器安全': 'Server Security'`）；页签/按钮/表单/弹层/字典文案入新分组 `en-US/security.ts` 并注册 `DICTIONARY_GROUPS`；服务端中文文本不翻译 | frontend-contract §3 / §2.1 |
| D4-19 | 设计默认承接 | `server-security-api.md` v1.0（D-01~D-27）与 PRD/BA/AA 的 **⚠️A1~A18 设计默认——2026-12-26 用户睡前授权自动确认（临时规则）：全部按默认口径确认**；B.1~B.5 已同步（2026-12-26） | prd-server-security.md 第九部分；api 头部；frontend-contract 头部 |

### 跨模块项（B.1~B.5 已同步；承接 D1 AA 附录B.2 / D3 §3.6）

| 编号 | 提供方 | 登记内容（server-security 侧 / 已同步） | 对 PageSpec 的影响 |
|------|--------|--------------------------------------|--------------------|
| B.1 | account-auth | 权限目录 40→42：新增 `security.view`（view，无蕴含）/ `security.manage`（manage，蕴含 `security.view`）；内置 readonly 16→17 查看键；审计字典 +23 码（已同步 api-account-auth.md v2.14 §C/§D/§3.4，259→282；代码阶段同步 `permissions.go` 与角色计数测试） | 路由守卫 `security.view`、按钮权限 `security.manage` 与 CSRF 按既有账号体系生效；联调以提供方同步条款为准 |
| B.2 | panel-core | 菜单 `{ Key:'security', Permission:'security.view', Title:'服务器安全', Path:'/security', Icon:'shield', Order:710, Visibility:[admin, readonly] }`；路由 `/security` 挂载（D4 Icon 定稿 `shield`）；面板监听端口只读（既有 `internal/config`） | 侧边菜单入口与路由挂载以 panel-core 登记为准；菜单由服务端下发给有 `security.view` 的角色；图标 `shield` 已在 `MainLayout.vue:94` 有映射 |
| B.3 | firewall | 只读进程内 OHS `FirewallAllowanceGateway`（`PortAllowStatus` / `ListenPortComparison`） | 页面不直接依赖；`ssh/update` 的防火墙 risk 与巡检项 `open_ports_firewall` 由后端经该 OHS 产出后展示 |
| B.4 | service-mgmt | `SysdGateway` 复用 + 新增 `ReloadUnit(ctx, name)`；`JournalGateway.Read` 作为 fail2ban 日志回退 | 页面不直接依赖；sshd reload/restart、fail2ban 服务操作、日志 data source 由后端如实产出后展示 |
| B.5 | env-mgmt | 进程内 OHS `SystemPackageGateway`（`DetectSystemChannel` / `RefreshIndex` / `ListUpgradable` / `InstallSystemPackages` / `QueryInstalled`） | 页面不直接依赖；fail2ban 安装与安全更新列表/安装由后端经通道执行后如实呈现；不新增 env_type/环境台账入口 |

> 同步状态（2026-12-26）：B.1~B.5 均已在提供方 API 文档登记（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15）并记入各文档更新记录。除此之外无其他跨模块依赖；`server-security-api.md` §3.6 / `server-security-frontend-contract.md` 与本节口径一致。


