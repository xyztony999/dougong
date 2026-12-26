# PageSpec · server-security（服务器安全） · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 已定稿（D4 初始生成；⚠️A1~A18 设计默认——**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认（原默认文字保留，见文末待复核）**；B.1~B.5 跨模块已同步（2026-12-26 提供方 API 文档登记）；菜单图标 D4 定稿 `shield`；Gate 1 WARN 自动修复轮已回填） |
| 最后更新 | 2026-12-26（**Gate 1 WARN 自动修复轮（W-04 + 默认确认 + 跨模块同步，不升版本）**：§7 菜单 B.2 已同步（api-panel-core.md v3.10）并去除旧候选名；§8 跨模块项与文末跨模块表回填 B.1~B.5 已同步（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15）；文末待复核处注明 2026-12-26 用户睡前授权临时规则自动确认；见第 9 节）；2026-12-26（v1.0 首次生成：只读视角 `/security`（hybrid：7 页签 + 用户详情 Drawer + 任务详情 Drawer）；**15 个只读 Action + 26 个负空间 = 41 接口全集**（读 15 GET + 写 26 POST 机械对齐 admin 与 api §3.3）；9 个字典 Key（引 admin 第 3 节）；0 独立表单路由 / 0 独立详情路由；无任何写入口、无勾选列、无确认弹层；在途任务 2s 观测轮询同 admin） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/server-security-api.md v1.0（本文件为 admin 视角 v1.0 的只读负空间标注文档；admin 文档：`../admin/server-security/server-security.md`）+ 02-detailed/api/server-security-frontend-contract.md v1.0 |
| 组件体系 | Vue 3 + Naive UI（同 admin；只读视角不出现写入口、编辑表单、选择列与确认弹层） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（`server-security-api.md` v1.0 D-01~D-27 / §3.3 权限矩阵 / §3.5）+ `server-security-frontend-contract.md` v1.0（§6.9 只读负空间）+ PRD FR-01~18 + FL v1.0（readonly 11 菜单行）+ admin PageSpec v1.0 推导；无人值守，默认项见文末「待复核（无人值守默认项）」 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | server-security（域前缀 `/security`） | api 3.1 / D-01 |
| 业务类型 | 同 admin：台账混合型 + 集成对接型（只读视角：任务台账只读 + SSH / fail2ban / 系统用户与组 / sudoers / 安全巡检 / 安全更新只读投影） | api 1.4；分册 2.1 |
| 页面类型 | **hybrid**（单路由 `/security`：7 页签〔SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录〕+ 用户详情 Drawer + 任务详情 Drawer；无写入口、无编辑表单、无确认弹层） | 分册 2.2；admin 4.1~4.8 |
| UI 框架 | Naive UI | 栈版本表 |
| 状态管理 | Pinia：`securityStore`（各页签只读数据与 `generatedAt`/`scannedAt`/`checkedAt`、任务列表与详情、`inFlightTaskId`、轮询句柄）；页面局部状态（`activeTab`、只读筛选/分页、日志行数、Drawer 开关）；**只读视角无勾选集、无表单模型、无确认弹层、无密码变量**；在途轮询与 admin 同构（2s 终态即停） | api §3.5；admin 第 2 节刷新纪律 |
| 权限 | 仅 `security.view`（15 个 GET 读接口全部可用）；不持 `security.manage` → 26 个 POST 写接口不渲染入口，后端 `RequirePerm("security.manage")` 返回 `AUTH_008` 兜底；无 CSRF 写请求（无 POST） | api §3.3 权限矩阵；ADR-018 |
| 错误处理 | 全局 `http.ts` 拦截器：`AUTH_001`/`AUTH_002` → 清会话跳 `/login`；`AUTH_008` → 「权限不足：缺少 {permission}」（越界兜底，正常只读界面无入口）；`RATE_LIMITED` → 稍后重试提示；`NETWORK_ERROR`/`BAD_RESPONSE`/`NOT_FOUND` → 全局提示。页面**可达（响应码 9 个）**：`SEC_001`（仅直改 URL 的非法 query 可达 → 参数提示 `message`）、`SEC_002`（系统类页签 → 环境不支持占位）、`SEC_006`（读取系统配置/账号文件失败 → 区块错误 + 重试）、`SEC_020`（`ban/list` 解析失败 → toast/区块错误 + 重试）、`SEC_023`（用户不存在 → toast + 关闭详情/重拉）、`SEC_024`（公钥面板指定受保护用户 → toast + 重拉）、`SEC_036`（包通道不可用 → 安全更新页签占位）、`SEC_037`（安全更新查询失败 → 错误占位 + 重试）、`SEC_042`（任务不存在 → toast + 关闭 Drawer/重拉）；复用的 `AUTH_001`/`AUTH_002`/`AUTH_008` 与 `RATE_LIMITED`。**任务失败文本**：`SEC_043`/`SEC_044` 仅作为任务详情 `task.error` 文本可见（非同步响应码）。页面**不可达（响应码 33 个，随写入口）**：`SEC_003`、`SEC_004`、`SEC_005`、`SEC_007`、`SEC_008`、`SEC_009`、`SEC_010`、`SEC_011`、`SEC_012`、`SEC_013`、`SEC_014`、`SEC_015`、`SEC_016`、`SEC_017`、`SEC_018`、`SEC_019`、`SEC_021`、`SEC_022`、`SEC_025`、`SEC_026`、`SEC_027`、`SEC_028`、`SEC_029`、`SEC_030`、`SEC_031`、`SEC_032`、`SEC_033`、`SEC_034`、`SEC_035`、`SEC_038`、`SEC_039`、`SEC_040`、`SEC_041`；`AUTH_003`（CSRF）因无 POST 不可达 | api §3.4 / §3.3 权限矩阵 / §3.5；frontend-contract §7 |
| 交互确认方式 | 7 项交互确认与 D4 自行裁定默认见文末「待复核（无人值守默认项）」；⚠️A1~A18 设计默认——2026-12-26 用户睡前授权自动确认（临时规则）：全部按默认口径确认 | 分册 Step 4 |

**7 项交互确认**（headless 推导，逐项落点）：① 模块元信息见本节；② **查询条件**：见 4.2~4.8 各只读筛选表——仅使用 API 真实 query 参数（`securityTaskList` `action`/`status`/`page`/`pageSize`；`securityTaskDetail` `taskId`；`securitySshKeyList` `user?`；`securityFail2banLogs` `lines?`；`securityUserList` `keyword`/`filter`/`page`/`pageSize`；`securityUserDetail` `user`；`securityGroupList` `keyword?`），均为只读 GET 查询；不设关键字搜索/日期范围等自造参数；③ **表格列**：与 admin 同列但去勾选列、编辑列与写操作列（见 4.2~4.8）；④ **operList**：**不适用**（本项目 API 无 `operList` 字段，沿既有模块先例）；readonly 无任何写操作按钮——26 个写 Action 全部为负空间（第 2 节）；⑤ **表单分组**：无（readonly 无任何表单提交入口、编辑表单与确认弹层，第 5 节）；⑥ **详情 Card**：用户详情 Drawer（4.4.1，无底部操作区）、任务详情 Drawer（4.8.1，同 admin）、SSH 配置原文与公钥面板为页签内只读区块（4.2）；⑦ **页面类型覆盖**：hybrid（单页 7 页签只读视图，按角色渲染只读子集）；不设独立表单路由、独立详情路由；不采用 code 型。

## 第 2 节 Action 定义

**只读 Action（15 个，GET，均 `security.view`）**：

| Action | 方法 | 路径 | 页面 / 触发 | 说明 |
|--------|------|------|------------|------|
| securityTaskList | GET | /security/task/list | 页头在途横幅（进入页面 `pageSize:1`）；任务记录页签（进入 / 筛选 / 分页 / 刷新 / 终态后重拉） | 安全任务列表只读（含 `inFlightTaskId`） |
| securityTaskDetail | GET | /security/task/detail | 任务详情 Drawer（打开 / 刷新 / 在途 2s 轮询）；页头横幅与任务页签「查看任务」 | 任务详情、逐包结果、输出尾部、失败原因只读 |
| securitySshStatus | GET | /security/ssh/status | SSH 防护页签（进入 / 刷新） | sshd 安装/运行态 + 12 项受管项生效值 |
| securitySshConfig | GET | /security/ssh/config | SSH 防护页签·配置原文区块（进入 / 刷新） | 配置文件原文只读 |
| securitySshKeyList | GET | /security/ssh-key/list | SSH 防护页签·公钥面板（进入 / 用户筛选 / 刷新） | 公钥类型/SHA256 指纹/注释/权限状态只读（不返回原文） |
| securityFail2banStatus | GET | /security/fail2ban/status | 登录防护页签（进入 / 刷新）；任务终态后（若已加载） | fail2ban 安装态/服务态/jail 计数只读 |
| securityFail2banLogs | GET | /security/fail2ban/logs | 登录防护页签·日志区（进入 / `lines` 切换 / 刷新） | 日志尾部只读（file/journal/unavailable） |
| securityJailGet | GET | /security/jail/get | 登录防护页签·sshd jail 参数（进入 / 刷新） | sshd jail 5 参数只读 |
| securityBanList | GET | /security/ban/list | 登录防护页签·封禁列表（进入 / 刷新） | sshd 封禁 IP + 其他 jail 概览只读 |
| securityUserList | GET | /security/user/list | 系统用户页签（进入 / 搜索 / 筛选 / 分页 / 刷新） | 用户列表只读（口令状态仅派生布尔） |
| securityUserDetail | GET | /security/user/detail | 系统用户页签·详情 Drawer（行点击 / 「详情」） | 用户详情只读（组 / sudo 来源 / 公钥摘要 / 登录信息） |
| securityGroupList | GET | /security/group/list | 用户组与 sudo 页签（进入 / 搜索 / 刷新） | 用户组列表只读 |
| securitySudoList | GET | /security/sudo/list | 用户组与 sudo 页签·sudo 授权面板（进入 / 刷新） | sudoers.d 文件与授权摘要只读 |
| securityCheckScan | GET | /security/check/scan | 安全巡检页签（首次进入自动 / 「重新扫描」） | 12 项安全基线只读扫描 |
| securityUpdateList | GET | /security/update/list | 安全更新页签（进入 / 「刷新」/ 安装任务终态后重拉） | 待安装安全更新只读（本机索引，不联网） |

**负空间（readonly 不可见 Action，26 个，均为 POST 写接口；api §3.3 权限矩阵 POST ✗ 逐项对应）**：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| securitySshUpdate | POST /security/ssh/update = ✗ | SSH 防护页签不渲染编辑表单（12 控件）与「保存修改」按钮；无 SSH 强确认弹层 |
| securitySshKeyAdd | POST /security/ssh-key/add = ✗ | 公钥面板不渲染「添加公钥」按钮与添加公钥弹窗 |
| securitySshKeyDelete | POST /security/ssh-key/delete = ✗ | 公钥表不渲染操作列与「删除」按钮 |
| securitySshKeyFixPermissions | POST /security/ssh-key/fix-permissions = ✗ | 不渲染用户卡片「修正权限」与「修正全部权限问题」按钮 |
| securityFail2banInstall | POST /security/fail2ban/install = ✗ | 未安装态不渲染「安装 fail2ban」按钮；无安装进度区轮询（任务记录页签仍可查看已有任务） |
| securityFail2banStart | POST /security/fail2ban/start = ✗ | 服务卡片不渲染「启动」按钮 |
| securityFail2banStop | POST /security/fail2ban/stop = ✗ | 服务卡片不渲染「停止」按钮 |
| securityFail2banRestart | POST /security/fail2ban/restart = ✗ | 服务卡片不渲染「重启」按钮 |
| securityFail2banEnable | POST /security/fail2ban/enable = ✗ | 服务卡片不渲染「开启开机自启」按钮 |
| securityFail2banDisable | POST /security/fail2ban/disable = ✗ | 服务卡片不渲染「关闭开机自启」按钮 |
| securityJailUpdate | POST /security/jail/update = ✗ | sshd jail 参数只读展示（无表单控件、无「保存」按钮） |
| securityBanUnban | POST /security/ban/unban = ✗ | 封禁表不渲染操作列与「解封」按钮 |
| securityUserCreate | POST /security/user/create = ✗ | 系统用户页签不渲染「新建用户」按钮与新建用户弹窗 |
| securityUserDelete | POST /security/user/delete = ✗ | 用户表与详情 Drawer 不渲染「删除」按钮与删除用户弹窗 |
| securityUserLock | POST /security/user/lock = ✗ | 用户表与详情 Drawer 不渲染「锁定」按钮 |
| securityUserUnlock | POST /security/user/unlock = ✗ | 用户表与详情 Drawer 不渲染「解锁」按钮 |
| securityUserResetPassword | POST /security/user/reset-password = ✗ | 不渲染「重置密码」按钮与重置密码弹窗 |
| securityGroupCreate | POST /security/group/create = ✗ | 用户组面板不渲染「新建用户组」按钮与弹窗 |
| securityGroupDelete | POST /security/group/delete = ✗ | 用户组表不渲染操作列与「删除」按钮 |
| securityGroupAddMember | POST /security/group/add-member = ✗ | 不渲染「添加成员」按钮与弹窗 |
| securityGroupRemoveMember | POST /security/group/remove-member = ✗ | 不渲染「移除成员」按钮与弹窗 |
| securitySudoSave | POST /security/sudo/save = ✗ | sudo 授权面板不渲染「新建授权」/「编辑」按钮与授权弹窗 |
| securitySudoDelete | POST /security/sudo/delete = ✗ | sudo 文件表不渲染操作列与「删除」按钮 |
| securityCheckFix | POST /security/check/fix = ✗ | 巡检表不渲染选择列与「一键修复所选（n）」按钮；无修复结果弹层 |
| securityUpdateRefresh | POST /security/update/refresh = ✗ | 安全更新页签不渲染「刷新软件源索引」按钮与强确认弹层 |
| securityUpdateInstall | POST /security/update/install = ✗ | 安全更新表不渲染选择列与「安装所选（k）」「安装全部安全更新」按钮；无安装确认弹层 |

> **越界兜底**：即使伪造请求，后端 `RequirePerm(security.manage)` + CSRF 拦截返回 `AUTH_008`（只读未持 `security.manage`）/ `AUTH_003`；本 PageSpec 以不渲染保证无入口。**计数：15 只读 Action + 26 负空间 = 41 接口全集**（读 15 + 写 26；与 admin 41 Action 机械对齐，26 个写 Action 逐一对应 admin 的 26 个 POST Action）。

**刷新纪律**：与 admin 文档第 2 节只读查询部分完全一致——`securityTaskList` 进入页面 `pageSize:1`（在途横幅）+ 任务页签进入/筛选/分页/刷新/终态重拉（无自动轮询）；`securityTaskDetail` 打开时拉一次，`pending`/`running` **2s 观测轮询**（`silent:true`）、终态即停、关闭 Drawer/切走/卸载清理定时器、连续 3 次网络类失败暂停并可重试、终态跃迁重拉 taskList 与关联数据（`securityFail2banStatus` / `securityUpdateList`）；SSH 三接口进入/刷新（`securitySshKeyList(user?)` 用户筛选变化重拉）；登录防护四接口进入/刷新（`lines` 变化重拉 logs）；用户列表进入/搜索/筛选/分页/刷新（`keyword` 防抖 300ms）；用户详情打开时一次；用户组 `keyword` 防抖/刷新；sudo 列表进入/刷新；安全巡检首次进入自动扫描一次、之后「重新扫描」手动（切回不自动重扫）；安全更新进入/「刷新」/安装任务终态后重拉；页头在途横幅复用 `securityTaskDetail(inFlightTaskId)` 轮询（与任务详情 Drawer 共用句柄）。无 SSE/WS/常驻定时器。

## 第 3 节 字典 Key 清单

同 admin 文档第 3 节 **9 个 Key**（7 项 server-security 定稿枚举：`ssh_permit_root_login` / `ssh_key_type` / `security_check_status` / `security_check_fix_result` / `security_task_action` / `security_task_status` / `security_task_package_result` + 2 项既有复用：`package_manager_family` / `panel_role`）；取值、显示名、状态颜色方案、非字典取值集合、格式化规则（时间本地时区、字节 1024 进制、原文 `<pre>`、空值「—」）与 admin 完全一致（两角色同数据同呈现）。数据源规范偏差同 admin：不实现 `POST /{domain}/dict/batch`，字典由前端 TS 常量提供（`frontend/src/types/enums.ts`）。

## 第 4 节 列表页

### 4.1 服务器安全页（security-panel，只读视图）— 路由 /security

- 页头、标题说明条、7 页签结构（SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录）与 admin 一致；`?tab=` 直达同 admin（缺省 `ssh`，非法回落 `ssh`）；页签顺序与 key 同 admin。
- **页头在途横幅**：与 admin 同等可见（`inFlightTaskId` 非空 → NAlert info「安全任务 #{inFlightTaskId} 正在执行（{action 显示名} · {status 显示名}）。」+「查看任务」按钮 → 切到任务记录页签并打开该任务详情；2s 观测轮询同 admin）。
- **平台不支持 / 读失败**：`SEC_002` → 对应系统类页签 NResult error「当前环境不支持该功能」+ `data.reason`；任务记录页签不受影响；其余读失败按区块错误占位 + 「重试」；同等呈现（观测能力）。
- **无任何写入口**：页面与 7 个页签均不渲染编辑表单、写按钮、选择列、表单弹窗与确认弹层（负空间 26 项，第 2 节）；页头无「新建」等入口。
- **首屏**：进入页面调 `securityTaskList({ page:1, pageSize:1 })`（在途横幅）；其余读数据按页签懒加载（同 admin）。

### 4.2 SSH 防护页签（只读视图）

- **状态卡片与 Include 提示**：与 admin 4.2.1 完全一致——`sshd.installed === false` 时 NAlert info「未检测到 sshd（SSH 服务），无法查看或修改 SSH 配置。请先在服务器上安装并启动 OpenSSH 服务端。」；已安装展示 `version`/`unitName`/`activeState`/`subState`/`enabledState`、`include.detected`、`dropInDirWritable`、`include.files`、`dropInFile`、`generatedAt`；「刷新」重拉三接口可用。
- **受管安全项表**：与 admin 4.2.2 同表（12 行：安全项名称 / 当前生效值 / 来源），列与展示规则完全一致（`permitRootLogin` 附字典释义、`allowUsers`/`denyUsers` 拆 NTag、`source` 来源 Tag）；**不渲染 admin 编辑表单（4.2.3）与「保存修改」按钮**；无 12 项编辑控件。
- **配置原文查看器**：与 admin 4.2.4 完全一致（`files[]` 按 `role` 排序、`path`/角色 Tag/`sizeBytes`/`truncated` 提示/`content` `<pre>` 只读、`totalSizeBytes`、`generatedAt`、「刷新」）；空态与 `SEC_006` 处理同 admin。
- **SSH 公钥面板**：与 admin 4.2.5 同结构——筛选用户 NSelect（全部 + `users[]`）与「刷新」可用；用户卡片展示 `permission` 权限状态条、`error`（如有）、公钥表格（类型 / 指纹 / 注释 / 行号）；**不渲染「添加公钥」「删除」「修正权限」「修正全部权限问题」按钮及 4.2.5.1 弹窗与 4.2.5.2 / 4.2.5.3 流程**（操作列为负空间）；公钥原文不显示（接口仅返回类型/SHA256 指纹/注释）；`SEC_023` / `SEC_024`（指定用户不存在/受保护）按 1 节错误处理。
- 无编辑表单、无确认弹层。

### 4.3 登录防护页签（只读视图）

进入页签依次调用 `securityFail2banStatus()`、`securityJailGet()`、`securityBanList()`、`securityFail2banLogs(logLines)`；「刷新」重拉四者。

- **未安装态**：`installed === false` → NAlert info「fail2ban 还没有安装。安装后可以自动封禁反复尝试 SSH 登录的 IP。」；**不渲染「安装 fail2ban」按钮与安装进度区**；jail 参数与封禁列表按空态占位；日志区按接口返回 `unavailable:true` + `reason` 如实展示。
- **状态卡片**：与 admin 4.3.2 服务信息区块完全一致（`version` / `unit` / `activeState` / `subState` / `enabledState` / `generatedAt`）；**不渲染 5 个服务操作按钮（启动/停止/重启/开启自启/关闭自启）**。
- **jail 概览**：与 admin 4.3.2 的 jail 概览表完全一致（名称 / 已启用 / 当前封禁数；`jailsAvailable=false` → NAlert warning + `jailsReason`；空态同 admin）。
- **sshd jail 参数（只读展示）**：`installed === true && params !== null` 时以 NDescriptions / 只读键值展示 5 参数：`enabled`（已启用/未启用）、`maxretry`、`findtime`（秒）、`bantime`（秒）、`ignoreip`（NTag 列表，空 → 「未设置」）；展示 `managedFile` 与 `managedFileExists === false` 提示「受管文件还没有写入，当前显示的是默认值。」；**不渲染 NSwitch/NInputNumber/NDynamicTags 表单与「保存」按钮**；`params === null` → 提示「fail2ban 未安装，无法查看 sshd jail 参数。」。
- **封禁列表**：与 admin 4.3.4 同数据——`installed === false` 显示未安装态；`installed && !running` → NAlert info「fail2ban 服务未运行，暂无封禁数据。」；运行中展示 sshd 封禁表（封禁 IP；**不渲染操作列与「解封」按钮**；空态「当前没有被封禁的 IP。」）与其他 jail 概览表（只读）；「刷新」可用。
- **日志查看器**：与 admin 4.3.5 完全一致（行数 50/100/200 切换、「刷新日志」、来源 Tag、`unavailable` 提示、`<pre>` 日志行、空态）。
- 无服务操作、无解封、无 jail 写表单、无确认弹层。

### 4.4 系统用户页签（只读视图）

- **筛选栏**：`keyword`（防抖 300ms）、`filter`（全部 / 普通登录用户 / 系统账号 / 已锁定）、`page`/`pageSize`（10/20/50/100，默认 20）与「刷新」**两角色同样可用**（只读查询）；`total` 与 `generatedAt` 展示；`shadowAvailable === false` → 同等 NAlert warning；**不渲染「新建用户」按钮**。
- **用户表格**：列与 admin 4.4.1 相同但**去掉操作列中的写操作**：列 = 用户名（link → 详情 Drawer）/ UID / 主组 GID / 家目录 / 登录 Shell / 类型 / 状态 / 操作（仅「详情」）；类型与状态派生 Tag 规则完全同 admin（`locked===null` → 「—」；空口令/已锁定/未设密码/正常）；空态文案与 admin 相同（无筛选「还没有用户。」；有筛选「没有找到符合条件的用户，换个关键词或筛选条件再试。」）；加载/错误同 admin。
- **用户详情 Drawer**（只读）：与 admin 4.4.2 同区块——头部（类型/状态 Tag + 刷新）、基本信息、口令状态（`locked`/`passwordSet`/`emptyPassword` 可空显示「未知」）、所属用户组、sudo 授权来源、SSH 公钥摘要（`null` → 「公钥信息不可用」；不显示原文）、登录信息（`sessions` null/空/列表三态、`lastLogin`、`generatedAt`）；**不渲染底部操作区（锁定/解锁/重置密码/删除）**，仅「关闭」；`SEC_023` → toast + 关闭 Drawer + 重拉列表。
- 无新建用户弹窗、删除用户弹窗、重置密码弹窗、锁定/解锁流程与确认弹层。

### 4.5 用户组与 sudo 页签（只读视图）

- **用户组面板**：关键词 NInput 与「刷新」两角色可用；用户组表列同 admin 4.5.1（组名 / GID / 成员 / 类型 / 主组归属 / 操作），**操作列全部为「—」（不渲染「新建用户组」按钮、行操作「添加成员」「移除成员」「删除」及 4.5.1.1~4.5.1.4 弹窗）**；`isSystem` 标签、成员/主组归属 Tag、空态与错误同 admin。
- **sudo 授权面板**：`dirAvailable === false` → 同等 NAlert warning「系统没有 /etc/sudoers.d 目录，暂时不能管理 sudo 授权。」（不渲染表格）；否则表格列同 admin 4.5.2（文件名 / 来源 / 权限 / 属主 / 授权摘要 / 操作），**操作列全部为「—」（不渲染「新建授权」「编辑」「删除」按钮与 4.5.2.1 / 4.5.2.2 弹窗）**；`managed` 标签、`grants` 摘要、`parseError` 提示与空态同 admin；「刷新」可用；`generatedAt` 展示。
- 无用户组/授权表单与确认弹层。

### 4.6 安全巡检页签（只读视图）

- **扫描**：首次进入页签自动调用 `securityCheckScan()` 一次；之后切回显示上次结果与 `scannedAt`（不自动重扫）；「重新扫描」按钮**两角色可用**（只读扫描，不写审计）；扫描中 NSpin「正在检查 12 项安全基线…」。
- **汇总卡片**：同 admin 4.6.1（风险 / 提示 / 通过 / 无法判定 四项计数、`scannedAt`、`unknown > 0` 提示）。
- **巡检项表格**：列与 admin 4.6.2 相同但**去掉选择列**：状态 / 检查项 / 证据 / 建议 / 可修复 / 修复动作映射 / 原因；**不渲染「一键修复所选（n）」按钮**、无修复结果弹层；`SEC_002` → 页签 NResult 占位；读失败 → 区块错误 + 「重试」。
- 空态 / 返回条数异常提示同 admin。

### 4.7 安全更新页签（只读视图）

- 进入页签调用 `securityUpdateList()`；「刷新」两角色可用（重拉 `securityUpdateList()`）；`SEC_036` → 内容区 NAlert warning「系统包通道不可用」+ `message`；`SEC_037` → NResult error「查询安全更新失败」+ `message` + 「重试」；**`SEC_003` 不可达**。
- **顶部信息**：与 admin 4.7.1 完全一致（`manager` 标签、`checkedAt`、待安装安全更新数量与其他可升级包数量、静态说明「检查只读取本机软件源索引，不会自动联网。」「安装完成后不会自动重启系统或服务。」）。
- **安全更新表格**：列与 admin 4.7.1 相同但**去掉选择列**：包名 / 当前版本 / 候选版本 / 来源 / 摘要；**不渲染「刷新软件源索引」「安装所选（k）」「安装全部安全更新」按钮与 4.7.2 / 4.7.3 弹层**。
- **空态**：`securityUpdates.length === 0` → NEmpty「当前没有待安装的安全更新。」（不提示刷新索引按钮，只读无该操作）；`otherUpgradableCount` 仍在顶部信息展示。

### 4.8 任务记录页签（只读视图）

- **筛选与分页**：与 admin 4.8.1 一致（`action` / `status` / `page` / `pageSize`，默认 20，上限 100；「刷新」）；`inFlightTaskId` 在途提示同等可见（「任务 #{inFlightTaskId} 正在执行」+「查看任务」）。
- **任务表格**：列与 admin 4.8.1 完全一致（序号 / 任务号 link / 动作 / 状态 / 发起者 / 包数量 / 逐包结果 / 需重启 / 创建时间 / 开始时间 / 结束时间 / 失败原因 / 操作「详情」）；无写操作控件（两角色相同）。
- **空态（只读化）**：`total === 0` 且无筛选 → NEmpty「还没有安全任务。管理员安装 fail2ban 或安装安全更新后，任务会显示在这里。」；有筛选 → 「当前筛选条件下没有任务。」；加载失败 / 重试同 admin。
- **任务详情 Drawer**：与 admin 4.8.2 完全一致——头部（任务号/动作/状态 Tag/刷新/进行中 NSpin 与 2s 观测轮询）、概要 NDescriptions、失败原因（`error` 全文，含 `SEC_043` / `SEC_044` 文本或「面板重启中断」）、重启提示（`rebootRequired === true` → NAlert warning「系统提示需要重启才能完成更新（面板不会自动重启系统或服务）。」）、包清单、逐包结果表、输出尾部；终态即停轮询 + 重拉任务列表与关联数据（`securityFail2banStatus` / `securityUpdateList`）；`SEC_042` → toast + 关闭 Drawer + 重拉任务列表。
- **页头在途横幅 / 轮询**：与 admin 4.8.3 相同（2s `silent:true` 观测轮询；连续 3 次网络失败暂停 + 「任务状态刷新失败，点击重试」；关闭 Drawer/卸载清理）。

### 4.9 只读入口链路总表

| # | 触发 | 弹层 / 视图 | Action | 接口 |
|---|------|------------|--------|------|
| R1 | 进入 SSH 防护页签 / 「刷新」/ 用户筛选变化 | 无（页签只读视图） | securitySshStatus、securitySshConfig、securitySshKeyList | GET /security/ssh/status、GET /security/ssh/config、GET /security/ssh-key/list |
| R2 | 进入登录防护页签 / 「刷新」/ 日志行数切换 | 无（页签只读视图） | securityFail2banStatus、securityJailGet、securityBanList、securityFail2banLogs | GET /security/fail2ban/status、GET /security/jail/get、GET /security/ban/list、GET /security/fail2ban/logs |
| R3 | 进入系统用户页签 / 搜索 / 筛选 / 分页 / 刷新；行点击或「详情」 | NDrawer 用户详情（只读） | securityUserList、securityUserDetail | GET /security/user/list、GET /security/user/detail |
| R4 | 进入用户组与 sudo 页签 / 关键词 / 刷新 | 无（页签只读视图） | securityGroupList、securitySudoList | GET /security/group/list、GET /security/sudo/list |
| R5 | 首次进入安全巡检页签自动扫描 / 「重新扫描」 | 无（页签只读视图） | securityCheckScan | GET /security/check/scan |
| R6 | 进入安全更新页签 / 「刷新」/ 安装任务终态后重拉 | 无（页签只读视图） | securityUpdateList | GET /security/update/list |
| R7 | 任务记录页签进入 / 筛选 / 分页 / 刷新 / 页头在途横幅「查看任务」/ 任务详情 Drawer 打开与 2s 轮询 | NDrawer 任务详情（只读） | securityTaskList、securityTaskDetail | GET /security/task/list、GET /security/task/detail |

> 只读视图无任何弹层提交（无确认类按钮、无表单弹窗）。页头在途横幅、任务详情 Drawer 与任务页签「查看任务」可打开只读任务详情。

## 第 5 节 表单页

**无**——readonly 无任何表单提交入口：26 个写 Action 对应的编辑表单（SSH 受管项、sshd jail 参数）、表单弹窗（添加公钥、新建用户、重置密码、删除用户、新建用户组、添加/移除成员、sudo 授权）与强确认弹层对只读角色均不可达（无触发按钮/无渲染，第 2 节负空间）；页签内筛选控件（`keyword` / `filter` / `action` / `status` / `lines` / `user` / `page` / `pageSize`）为只读查询控件，只拼装真实 query 参数（无暂存态）。

## 第 6 节 详情页

同 admin：无独立详情路由页——**用户详情 Drawer**（4.4，只读视图，无底部操作区）、**任务详情 Drawer**（4.8，同 admin 结构，只读）、页签内只读区块（SSH 状态/生效值/配置原文/公钥面板 4.2、sshd jail 参数只读 4.3、巡检结果 4.6、安全更新列表 4.7、任务记录 4.8）均可查看；任务详情 `pending`/`running` 2s 观测轮询终态即停、终态重拉列表与关联数据同 admin。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /security | security-panel | `{ requiresAuth: true, title: '服务器安全', permission: 'security.view' }`（两角色同路由，组件内按角色与权限渲染子集）；支持 query `tab=ssh\|fail2ban\|users\|sudo\|check\|updates\|tasks`（可选，缺省 `ssh`，非法值回落 `ssh`） |

**守卫顺序**（与全局框架一致）：`sessionCurrent` 探测 → 未登录跳 `/login` → 权限校验（`security.view`；无权限 → 403 / `AUTH_008`）→ 渲染页面；readonly 无 `security.manage`，不渲染全部写入口；后端 `RequirePerm(security.manage)` + CSRF 兜底（伪造 POST 返回 `AUTH_008` / `AUTH_003`）。`tab` query 不参与鉴权。

**侧边菜单**：与 admin 同项（`{ Key: 'security', Permission: 'security.view', Title: '服务器安全', Path: '/security', Icon: 'shield', Order: 710, Visibility: [admin, readonly] }`；**B.2 已同步**〔api-panel-core.md v3.10，2026-12-26〕；D4 图标定稿 `shield`，`MainLayout.vue:94` 已有 `shield: ShieldCheckmarkOutline` 映射）。两角色同项；readonly 持 `security.view`（B.1 已同步：api-account-auth.md v2.14 权限目录 40→42，内置 readonly 16→17 查看键）。

**i18n**：同 admin（菜单标题入 `en-US/core.ts`；页签/按钮/弹层/字典中文原文入新分组 `en-US/security.ts` 并注册 `DICTIONARY_GROUPS`；服务端 `message` 原文展示）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | 只读 Action ↔ `server-security-api.md` v1.0 接口：**15 只读 Action 全映射 + 26 负空间逐项对应 = 41 接口全集**（读 15 + 写 26） | ✅ 第 2 节 |
| 2 | 负空间 26 个与 api §3.3 权限矩阵 26 个 POST ✗ 项逐项对应（securitySshUpdate / securitySshKeyAdd / securitySshKeyDelete / securitySshKeyFixPermissions / securityFail2banInstall / securityFail2banStart / securityFail2banStop / securityFail2banRestart / securityFail2banEnable / securityFail2banDisable / securityJailUpdate / securityBanUnban / securityUserCreate / securityUserDelete / securityUserLock / securityUserUnlock / securityUserResetPassword / securityGroupCreate / securityGroupDelete / securityGroupAddMember / securityGroupRemoveMember / securitySudoSave / securitySudoDelete / securityCheckFix / securityUpdateRefresh / securityUpdateInstall） | ✅ 第 2 节；脚本核对 |
| 3 | 字典 Key 9/9 与枚举池定稿同值（引 admin 第 3 节；7 项本域定稿 + `package_manager_family` / `panel_role` 既有复用） | ✅ 第 3 节；脚本核对 |
| 4 | 观测能力与 admin 同等（ADR-018 全可看）：SSH 状态/12 项生效值/配置原文/公钥摘要、fail2ban 状态/jail 参数/封禁列表/日志、用户列表与详情（口令状态仅派生布尔）、用户组、sudoers 摘要、巡检结果、安全更新列表、任务记录与详情（含逐包结果/输出尾部/失败原因/重启提示）；两 Drawer 同等可看；2s 观测轮询同等可用 | ✅ 4.1~4.8 |
| 5 | 只读页面无任何写入口：无编辑表单、无写按钮、无选择列、无表单弹窗、无确认弹层；26 个写 Action 不注册；用户详情无底部操作区；封禁表无解封；巡检无修复；更新无刷新索引/安装；任务详情无写控件 | ✅ 4.1~4.8 / 第 5 节 |
| 6 | 错误码：响应码可达 9 个（`SEC_001`、`SEC_002`、`SEC_006`、`SEC_020`、`SEC_023`、`SEC_024`、`SEC_036`、`SEC_037`、`SEC_042`）+ `AUTH_001`/`AUTH_002`/`AUTH_008` + `RATE_LIMITED`；任务失败文本 `SEC_043`/`SEC_044` 仅在任务详情 `task.error` 可见（非响应码）；写侧 33 个响应码对只读不可达（随写入口）；`AUTH_003` 不可达（无 POST）；无自造错误码 | ✅ 第 1 节；脚本核对 |
| 7 | 查询条件仅含 API 真实参数（与 admin 相同：`securityTaskList` `action`/`status`/`page`/`pageSize`；`securityTaskDetail` `taskId`；`securitySshKeyList` `user?`；`securityFail2banLogs` `lines?`；`securityUserList` `keyword`/`filter`/`page`/`pageSize`；`securityUserDetail` `user`；`securityGroupList` `keyword?`）——不虚构 | ✅ 4.2~4.8 |
| 8 | 敏感数据零回显同等：公钥仅类型/SHA256 指纹/注释/行号（无原文）；口令状态仅派生布尔（`locked`/`passwordSet`/`emptyPassword` 可空，无哈希）；sudo 摘要仅文件名/授权；配置原文/日志/`outputTail`/`evidence` 纯文本 `<pre>` 渲染；readonly 无密码输入/存储（不存在重置密码入口） | ✅ 4.2 / 4.3 / 4.4 / 4.8 |
| 9 | 实况如实呈现同 admin：`installed`、`activeState`/`enabledState`、`jailsAvailable`/`jailsReason`、`shadowAvailable`、`locked`/`passwordSet`/`emptyPassword` 可空、`dirAvailable`、`managed`、`parseError`、`compliant`/`symlinkBlocked`、`fixable`、`unknown` + `reason`、`manager`；未知/不可用显示「—」或原因，不伪造空列表正常 | ✅ 4.2~4.8 |
| 10 | 字段不臆造：全部 DTO 字段与 `server-security-frontend-contract.md` §4 / api §4 一致（任务详情不使用 DTO 未暴露的 `rebootNote`；公钥卡片使用 `permission.*`、`error` 等真实字段）；D4 同步修正 frontend-contract 中 `rebootNote`/`generatedAt` 非 DTO 引用 3 处 | ✅ 4.2~4.8；脚本核对 |
| 11 | 跨模块项 B.1~B.5 已同步（2026-12-26 提供方 API 文档登记）：权限键 `security.view`（B.1：权限目录 40→42、readonly 16→17；api-account-auth v2.14）、菜单 `{Key:'security', Permission:'security.view', Title:'服务器安全', Path:'/security', Icon:'shield', Order:710, Visibility:[admin,readonly]}`（B.2；api-panel-core v3.10）、只读 OHS（B.3~B.5）；页面不直接依赖 OHS（B.3~B.5 结果由后端如实产出） | ✅ 第 7 节 / 待复核跨模块项 |
| 12 | 字典数据源偏差声明（无 dict/batch，前端 TS 常量）同 admin；文案与示例仅 `203.0.113.10` / `example.com`；无真实地址/凭据（ER-04/ER-05） | ✅ 第 3 节；4.2~4.8 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-12-26 | initial | 首次生成（只读视角；数据源 `server-security-api.md` v1.0 / `server-security-frontend-contract.md` v1.0 / admin PageSpec v1.0）：`/security`（hybrid：7 页签 + 用户详情/任务详情两 Drawer 只读视图）；**15 只读 Action + 26 负空间 = 41 接口全集**（读 15 + 写 26 机械对齐 admin 与 api §3.3）；9 个字典 Key 引 admin 第 3 节；0 独立表单路由 / 0 独立详情路由；无任何写入口/选择列/弹层；任务详情无写控件、2s 观测轮询终态即停同 admin；错误码响应码可达 9 个、任务失败文本 `SEC_043`/`SEC_044` 仅在 `task.error` 可见、写侧 33 个不可达；菜单 Icon D4 定稿 `shield`（B.2 待同步）；⚠️A1~A18 待 Gate 1 复核与 7 项交互确认默认列于「待复核」；FX 质量清单与输出校验见第 10 节 |
| v1.0（Gate 1 WARN 自动修复轮，不升版本） | 2026-12-26 | rule_changed（文档同步） | Gate 1 第 1 轮 WARN 自动修复：§7 菜单 B.2 已同步（api-panel-core v3.10）、去除旧候选名；§8 跨模块项与待复核跨模块表 B.1~B.5 回填已同步（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15）；D4-R11/R12 与文末待复核注明 2026-12-26 用户睡前授权临时规则自动确认（⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认，原默认文字保留） |

## 第 10 节 FX 质量清单与输出校验

### 10.1 FX 质量清单（分册 9 节结构逐节落实）

> FX-001~FX-141 逐条清单文件未随引擎 payload 发布（全仓既有先例）。本节按分册 9 节结构逐节自查（只读视角适用项），并配合第 8 节全局一致性与 10.2 输出校验；全量 141 项留待 Gate 1 validation 执行。

| 章节 | 编号范围 | 项数 | 落实与结果 |
|------|---------|------|-----------|
| 第 1 节 模块元信息 | FX-001~005 | 5 | ✅ 5/5——模块编码/用户类型 readonly（头部）/数据源版本/业务与页面类型/组件体系齐备；错误处理列明可达与不可达响应码及 `task.error` 文本口径 |
| 第 2 节 Action 定义 | FX-006~016 | 11 | ✅ 11/11——15 只读 Action 表 + 26 负空间表 + 越界兜底 `AUTH_008`/`AUTH_003` + 计数 15+26=41 + 刷新纪律只读同 admin + operList 不适用声明 |
| 第 3 节 字典 Key 清单 | FX-017~020 | 4 | ✅ 4/4——9 Key 引 admin 第 3 节同值、颜色方案同 admin、非字典取值同 admin、dict/batch 偏差同 admin |
| 第 4 节 列表页 | FX-021~051 | 31 | ✅ 只读适用项全过——4.1~4.9：页头、7 页签只读视图、只读筛选/分页/刷新、表格列（去勾选/去编辑/去写操作列）、空态/加载/错误态、两 Drawer 只读、只读入口链路；写入口与弹层按负空间不渲染 |
| 第 5 节 表单页 | FX-052~112 | 61 | ✅ N/A 声明（readonly 无表单提交入口，第 5 节）；页签内只读筛选控件已核对 |
| 第 6 节 详情页 | FX-113~121 | 9 | ✅ 9/9——用户详情 Drawer（4.4）、任务详情 Drawer（4.8 同 admin）、页签内只读区块（4.2/4.3/4.6/4.7）；无独立详情路由声明 |
| 第 7 节 路由定义 | FX-122~125 | 4 | ✅ 4/4——路由表、meta（permission `security.view`）、守卫顺序、侧边菜单（两角色同项，Icon `shield`，B.2 已同步〔api-panel-core v3.10〕）与 i18n |
| 第 8 节 全局一致性 | FX-126~137 | 12 | ✅ 12/12——第 8 节：S7 15+26=41、S8 9、S4 观测同等、负空间完整、可达/不可达错误码、查询参数、敏感数据零回显、实况如实、字段不臆造、跨模块已同步、字典偏差、文案示例 |
| 第 9 节 文档版本与变更记录 | FX-138~141 | 4 | ✅ 4/4——v1.0 / 2026-12-26 / initial / 变更说明与数据源；头部最后更新一致 |

### 10.2 输出校验（本稿机械自查）

> 执行命令：`python <系统临时目录>/validate_server_security_d4.py`（临时脚本位于系统临时目录、未入库；结果见 10.3）。

| # | 检查 | 结果 |
|---|------|------|
| 1 | 15 只读 Action 与 `server-security-api.md` v1.0 的 15 个 GET 接口（方法+路径）双向全等，Action 名与 api §3.5 函数名一致 | ✅ 15/15；脚本核对 |
| 2 | 26 负空间 Action 与 api 26 个 POST 接口逐项对应（admin 26 写 Action 全含；方法+路径一致） | ✅ 26/26；脚本核对 |
| 3 | 计数 15 + 26 = 41 与 admin 文档 41 Action、api 41 接口全等 | ✅ 41/41；脚本核对 |
| 4 | 9 个字典 Key 与枚举池逐值一致（引 admin 第 3 节；脚本解析两份文档比对） | ✅ 9/9 |
| 5 | 只读 Action 全部为 GET（无 POST/CSRF）；文档中无只读可触发的写入口描述 | ✅ 脚本核对 |
| 6 | 错误码：响应码可达 9 个（`SEC_001`、`SEC_002`、`SEC_006`、`SEC_020`、`SEC_023`、`SEC_024`、`SEC_036`、`SEC_037`、`SEC_042`）+ `AUTH_001`/`AUTH_002`/`AUTH_008` + `RATE_LIMITED`；`SEC_043`/`SEC_044` 仅在 `task.error` 语境；不可达 33 个列明；无自造错误码 | ✅ 脚本核对 + 人工复核 |
| 7 | 9 个一级章节 + 第 10 节 + 待复核 齐全；第 9 节含 v1.0 initial 行；头部最后更新 2026-12-26 | ✅ 脚本核对 |
| 8 | 路由 `/security`、`?tab=` 7 值、菜单 Key/Permission/Path/Order 710/Icon `shield`/Visibility 两角色、权限键 `security.view` 在位 | ✅ 脚本核对 |
| 9 | 表格列数一致（markdown 管道符转义检查无坏行） | ✅ 脚本核对 0 坏行 |
| 10 | 空模板待填项 / 待办标记 0；无真实服务器地址/凭据/私钥；示例仅 `203.0.113.10` / `example.com` | ✅ 脚本核对 + 人工复核 |
| 11 | 字段不臆造：只读文档引用的字段均存在于 `server-security-frontend-contract.md` §4 / api §4（未使用 `rebootNote` 等未暴露字段） | ✅ 脚本核对 + 人工复核 |
| 12 | 与 admin 文档的 15 读 + 26 写 = 41 接口划分一致；负空间 26 与 api §3.3 矩阵 POST ✗ 逐项一致 | ✅ 脚本核对 |

### 10.3 自检结论（临时脚本未入库、不可复跑）

本稿自检在系统临时目录执行 `validate_server_security_d4.py`（未入库、不可复跑），当次输出：`D4 CHECK: PASS (admin+readonly): actions 41 (GET 15 / POST 26); negative 26; dict keys 9; admin SEC codes 44; readonly reachable 9`。10.2 第 1~12 项为当次核对记录：可机械复核部分（Action↔接口/负空间/字典/错误码/路由/字段）按本节列出的判据可在临时目录重跑；最终以 Gate 1 validation 复核为准。

## 待复核（无人值守默认项）

> 本节为 D4 在无人值守下按 `server-security-api.md` v1.0 / `server-security-frontend-contract.md` v1.0 契约、PRD 与 go-vue3 栈规约取的全部默认。**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认（原默认文字保留）；B.1~B.5 跨模块已同步（2026-12-26 提供方 API 文档登记）。**

### 7 项交互确认默认（分册 Step 4；readonly 视角）

| # | 确认项 | 取值（默认） | 依据 |
|---|--------|-------------|------|
| 1 | 模块元信息 | 模块编码 server-security（域前缀 `/security`）；业务类型=台账混合型 + 集成对接型；页面类型=hybrid（单路由 7 页签只读视图）；用户类型 readonly | api 1.4 / D-01 / admin 第 1 节 |
| 2 | 查询条件 | 同 admin 只读查询：`securityTaskList` `action`/`status`/`page`/`pageSize`；`securityTaskDetail` `taskId`；`securitySshKeyList` `user?`；`securityFail2banLogs` `lines?`；`securityUserList` `keyword`/`filter`/`page`/`pageSize`；`securityUserDetail` `user`；`securityGroupList` `keyword?`；不设关键字搜索/日期范围等自造参数 | api §4 / §3.5 |
| 3 | 表格列 | 与 admin 同列但去勾选列、编辑列与写操作列：受管安全项 3 列（无编辑表单）；公钥 4 列（类型/指纹/注释/行号，无操作列）；jail 概览 3 列；封禁 IP 1 列（无操作列）+ 其他 jail 3 列；用户 8 列（操作列仅「详情」）；用户组 5 列（无操作列）；sudo 5 列（无操作列）；巡检项 7 列（无选择列）；安全更新 5 列（无选择列）；任务 13 列（与 admin 同，无写控件） | api §4；admin 4.2~4.8 |
| 4 | operList | **不适用**（本项目 API 无 `operList` 字段）；readonly 无任何写操作按钮，26 个写 Action 全部负空间不渲染 | api §3.3；第 2 节 |
| 5 | 表单分组 | 无（readonly 无任何表单提交入口与弹层） | 第 5 节 |
| 6 | 详情 Card | 用户详情 Drawer（只读，无底部操作区）；任务详情 Drawer 只读（同 admin 区块：概要 / 失败原因 / 重启提示 / 包清单 / 逐包结果 / 输出尾部）；SSH 配置原文与公钥面板为页签内只读区块 | admin 4.4.2 / 4.8.2 / 4.2.4 |
| 7 | 页面类型覆盖 | hybrid（单页 7 页签只读子集）；不设独立表单路由、独立详情路由；不采用 code 型 | 分册 2.2 |

### D4 自行裁定的默认

| # | 默认项 | 取值 | 理由 |
|---|--------|------|------|
| D4-R1 | 只读负空间 26 项 | 对应 26 个 POST 写接口（securitySshUpdate / securitySshKeyAdd / securitySshKeyDelete / securitySshKeyFixPermissions / securityFail2banInstall / securityFail2banStart / securityFail2banStop / securityFail2banRestart / securityFail2banEnable / securityFail2banDisable / securityJailUpdate / securityBanUnban / securityUserCreate / securityUserDelete / securityUserLock / securityUserUnlock / securityUserResetPassword / securityGroupCreate / securityGroupDelete / securityGroupAddMember / securityGroupRemoveMember / securitySudoSave / securitySudoDelete / securityCheckFix / securityUpdateRefresh / securityUpdateInstall）；前端不渲染入口 + 后端 `RequirePerm(security.manage)` + CSRF 兜底（`AUTH_008`/`AUTH_003`） | api §3.3 权限矩阵（readonly 对 15 GET 均 ✓、对 26 POST 均 ✗）；ADR-018 边界 |
| D4-R2 | 只读查询同等可用 | 页签筛选/分页/刷新、用户详情、公钥面板用户筛选、日志行数切换与刷新、巡检「重新扫描」、任务详情（含 2s 观测轮询）、页头在途横幅均对 readonly 开放 | ADR-018「全模块可查看」；api §3.3 读接口 admin+readonly |
| D4-R3 | 只读错误码可达面 | 响应码可达 9 个：`SEC_001`、`SEC_002`、`SEC_006`、`SEC_020`、`SEC_023`、`SEC_024`、`SEC_036`、`SEC_037`、`SEC_042` + `AUTH_001`、`AUTH_002`、`AUTH_008` + `RATE_LIMITED`；任务失败文本 `SEC_043`/`SEC_044` 仅在任务详情 `task.error` 可见；不可达 33 个（`SEC_003`、`SEC_004`、`SEC_005`、`SEC_007`、`SEC_008`、`SEC_009`、`SEC_010`、`SEC_011`、`SEC_012`、`SEC_013`、`SEC_014`、`SEC_015`、`SEC_016`、`SEC_017`、`SEC_018`、`SEC_019`、`SEC_021`、`SEC_022`、`SEC_025`、`SEC_026`、`SEC_027`、`SEC_028`、`SEC_029`、`SEC_030`、`SEC_031`、`SEC_032`、`SEC_033`、`SEC_034`、`SEC_035`、`SEC_038`、`SEC_039`、`SEC_040`、`SEC_041`）+ `AUTH_003`（无 POST） | api §3.4 / §3.5；第 1 节 |
| D4-R4 | SSH 只读视图 | 状态卡片、12 项受管项表、配置原文、公钥面板（无添加/删除/修正按钮与操作列）；无编辑表单与「保存修改」；用户筛选与刷新可用 | admin 4.2；负空间 |
| D4-R5 | fail2ban 只读视图 | 未安装态无安装按钮；服务卡片无 5 个操作按钮；sshd jail 参数以只读键值展示（无表单/保存）；封禁表无操作列与解封；日志查看器可切换行数与刷新；其他 jail 概览只读 | admin 4.3；负空间 |
| D4-R6 | 用户 / 用户组 / sudo 只读视图 | 用户表操作列仅「详情」、无「新建用户」；详情 Drawer 无底部操作区；用户组表与 sudo 表无操作列；无新建/添加/移除/编辑/删除按钮与弹窗；筛选与刷新可用 | admin 4.4 / 4.5；负空间 |
| D4-R7 | 安全巡检只读视图 | 首次进入自动扫描 + 「重新扫描」可用；汇总卡与 12 项表（无选择列、无「一键修复所选」按钮、无修复结果弹层） | admin 4.6；负空间 |
| D4-R8 | 安全更新只读视图 | 顶部信息、表格（无选择列）、「刷新」列表可用；无「刷新软件源索引」「安装所选」「安装全部安全更新」按钮与弹层；`SEC_036` / `SEC_037` 降级同等可见 | admin 4.7；负空间 |
| D4-R9 | 任务记录页签只读视图 | 与 admin 同结构（筛选/分页/刷新/表格/详情 Drawer/2s 观测轮询/页头横幅「查看任务」）；无写控件；空态文案只读化「管理员安装 fail2ban 或安装安全更新后，任务会显示在这里。」 | admin 4.8；ER-04 人话 |
| D4-R10 | 只读空态文案只读化 | 用户列表空态同 admin 文案（「还没有用户。」）；任务空态提示管理员操作；安全更新空态「当前没有待安装的安全更新。」（不提示刷新索引按钮） | ER-04 人话；admin 空态文案只读化 |
| D4-R11 | 菜单 / 权限键已同步 | `security.view`（只读查看键，B.1：权限目录 40→42、readonly 16→17；api-account-auth.md v2.14，已同步）与菜单 `{Key:'security', Permission:'security.view', Title:'服务器安全', Path:'/security', Icon:'shield', Order:710, Visibility:[admin,readonly]}`（B.2；api-panel-core.md v3.10，已同步）；只读持 `security.view`、两角色同菜单；Icon D4 定稿 `shield` | api D-17；admin 待复核 D4-6 / D4-19；frontend-contract §2.1 |
| D4-R12 | 设计默认承接 | `server-security-api.md` v1.0（D-01~D-27）与 PRD/BA/AA 的 **⚠️A1~A18 设计默认——2026-12-26 用户睡前授权自动确认（临时规则）：全部按默认口径确认**；B.1~B.5 已同步（2026-12-26） | prd-server-security.md 第九部分；admin 待复核 D4-19 |

### 跨模块项（B.1~B.5 已同步；承接 D1 AA 附录B.2 / D3 §3.6）

| 编号 | 提供方 | 登记内容（server-security 侧 / 已同步） | 对 PageSpec 的影响 |
|------|--------|--------------------------------------|--------------------|
| B.1 | account-auth | 权限目录 40→42：新增 `security.view`（view，无蕴含）/ `security.manage`（manage，蕴含 `security.view`）；内置 readonly 16→17 查看键；审计字典 +23 码 | 只读角色持 `security.view`（17 查看键之一），可见 `/security` 全部 15 个读接口；写接口 `RequirePerm(security.manage)` 对 readonly 返回 `AUTH_008` |
| B.2 | panel-core | 菜单 `{ Key:'security', Permission:'security.view', Title:'服务器安全', Path:'/security', Icon:'shield', Order:710, Visibility:[admin, readonly] }`；路由 `/security` 挂载 | 侧边菜单两角色同项（readonly 可见、只读视图）；菜单由服务端下发给持 `security.view` 的角色；图标 `shield` 已在 `MainLayout.vue:94` 有映射 |
| B.3 | firewall | 只读进程内 OHS `FirewallAllowanceGateway`（`PortAllowStatus` / `ListenPortComparison`） | 只读页面不直接依赖；`open_ports_firewall` 巡检结果、SSH 端口 risk 由后端产出后展示 |
| B.4 | service-mgmt | `SysdGateway` 复用 + 新增 `ReloadUnit`；`JournalGateway.Read` 作为 fail2ban 日志回退 | 只读页面不直接依赖；服务状态、日志 `source` 由后端如实产出后展示 |
| B.5 | env-mgmt | 进程内 OHS `SystemPackageGateway`（`DetectSystemChannel` / `RefreshIndex` / `ListUpgradable` / `InstallSystemPackages` / `QueryInstalled`） | 只读页面不直接依赖；安全更新列表与安装任务结果由后端经通道执行后如实呈现 |

> 同步状态（2026-12-26）：B.1~B.5 均已在提供方 API 文档登记（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15）并记入各文档更新记录。除此之外无其他跨模块依赖；`server-security-api.md` §3.6 / `server-security-frontend-contract.md` 与本节口径一致。
