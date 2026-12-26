# 斗拱面板 服务器安全（server-security）前端调用契约

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 已定稿（D3 初始生成；与 `server-security-api.md` v1.0 同步；⚠️A1~A18 设计默认——**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认**；B.1~B.5 跨模块已同步（2026-12-26 提供方 API 文档登记）；枚举 5 项 D2 定稿 + 2 项 D3 新增定稿；页签布局/文案/图标已由 D4 定稿〔admin/readonly PageSpec v1.0〕；Gate 1 WARN 自动修复轮已回填） |
| 最后更新 | 2026-12-26（**Gate 1 WARN 自动修复轮（W-04/W-05/W-09/W-10 + 默认确认 + 跨模块同步，不升版本）**：§2.1 图标统一 `shield`（删除旧候选图标名）；下游 PageSpec 路径改 `../interaction/admin/server-security/server-security.md` 与 `../interaction/readonly/server-security/server-security.md`；§3 注释来源改 `server-security-api.md`；§1 `http.ts` 行号订正为 87（W-09）；§6.4 分页 `pageSize` 统一 10/20/50/100；D4 定稿口径回填；§9 补记 D4 同步订正行；⚠️A1~A18 按用户睡前临时规则自动确认）；2026-12-26（v1.0 首次生成：41 个 HTTP 接口的调用契约——`frontend/src/api/security.ts` 41 函数、`frontend/src/types/security.ts` DTO 类型、`frontend/src/types/enums.ts` 7 项枚举字典、路由 `/security` 与 7 页签结构、页面数据绑定与交互（两步强确认、任务轮询、只读负空间）、错误处理表（SEC_001~044 + 复用 AUTH/RATE_LIMITED）、i18n、验收清单） |
| 输入 | `server-security-api.md` v1.0（§3.3 权限矩阵 / §3.4 公共规范 / §3.5 前端调用契约 / §4 接口设计 / §5.1 对外服务清单，权威源）、`prd-server-security.md` v1.0（FR-01~18；⚠️A1~A18）、D1 三文档 v1.0（FL 菜单行、AA 附录D）、`frontend-01-architecture.md`（api/types/router/stores 约定）、`backend-02-api-conventions.md`（包络/错误码总体约定）、`frontend/src/api/http.ts`（`request`/`ApiError` 现状）、`frontend/src/stores/auth.ts`（`can()` 权限判定）、`frontend/src/layouts/MainLayout.vue`（`MENU_ICONS`）、`frontend/src/types/enums.ts`（`PackageManagerFamily` 复用） |
| 下游 | D4 交互设计（PageSpec：`../interaction/admin/server-security/server-security.md`、`../interaction/readonly/server-security/server-security.md`，已产出）；前端代码阶段（`frontend/src/api/security.ts`、`frontend/src/types/security.ts`、`frontend/src/types/enums.ts`、`frontend/src/views/security/*`、`frontend/src/router/index.ts`、`frontend/src/i18n/locales/en-US/security.ts`） |
| 一致性声明 | 本文件与 `server-security-api.md` v1.0 不一致时以 `server-security-api.md` 为权威并同步修正本文件；本文件不引入任何新增 HTTP 接口、权限键、审计码、错误码或枚举值 |

## 1. 总则

1. **唯一 fetch 出口**：全部调用经 `frontend/src/api/http.ts` 的 `request<T>(path, { method, query, body, silent? })`（`request`，`http.ts:138`）；页面与组件不直接 `fetch`；不新增请求封装。
2. **文件落点（与既有 17 个前端域同构）**：
   - `frontend/src/api/security.ts`：41 个接口函数（§5），函数名与 `server-security-api.md` §3.5 清单逐一一致，不增不减不虚构。
   - `frontend/src/types/security.ts`：全部 DTO 类型（§4），逐字段对齐 `server-security-api.md` §4；可空字段显式 `| null`（JSON null ≠ TS undefined）。
   - `frontend/src/types/enums.ts`：追加 7 项本域枚举类型与 `DictItem` 字典（§3），紧接 help 字典之后；复用既有 `PackageManagerFamily`（`enums.ts:1081`）。
   - `frontend/src/views/security/`：`index.vue`（单路由 + 7 页签容器）与 `tabs/`、`components/` 子目录（§2、§6）。
   - `frontend/src/router/index.ts`：`/security` 懒加载路由（requiresAuth 布局子路由，`meta.permission: 'security.view'`）。
   - `frontend/src/i18n/locales/en-US/security.ts`（新增分组，注册进 `locales/en-US/index.ts` 的 `DICTIONARY_GROUPS`）+ `en-US/core.ts` 的菜单标题词条。
3. **权限视角**：写入口可见性一律以 `authStore.can('security.manage')` 判定（`stores/auth.ts` `can()`；admin 恒 true，readonly 与无该键的自定义角色为 false）；只读视角不渲染任何写按钮/表单/操作列（**负空间**，§6.9）；页面不自行推断角色（菜单由服务端按 `security.view` 下发，前端不硬编码菜单）。
4. **错误对象与分流**：业务失败统一抛出 `ApiError { code, message, data }`（`http.ts:22`）。
   - `AUTH_001/002/003/008` 与 `RATE_LIMITED`（及网络类 `NETWORK_ERROR`/`BAD_RESPONSE`/`NOT_FOUND`）由 `http.ts` 全局拦截器统一提示/跳转（`http.ts:87` `handleGlobalError`）；页面 `catch` 只负责复位 loading/按钮态并**不重复 toast**。
   - `SEC_*` 不在拦截器提示集内 → 全部由页面统一入口按 §7 错误处理表处理（`e.code === 'SEC_004'` 走两步强确认，其余 toast/就地提示/行内错误 + 必要时刷新数据）。
5. **两步强确认协议（全部 26 个写接口共用）**：
   - 第 1 步：用户点击写入动作，页面先做本地表单校验（仅体验优化，服务端仍权威校验），然后**不带** `confirmDanger`（或 `confirmDanger: false`）调用写函数。
   - 第 2 步：服务端返回 `SEC_004`，`data.risks: [{ code, message }]`（可能伴随 `data.needNoKeysAck === true`、`data.needRemoveHomeConfirm === true`）；页面弹出 `DangerConfirmModal` 逐条展示 `message`，若带 `needNoKeysAck` 须勾选「我已确认无可用公钥，仍要关闭密码登录」后才允许确认；若 `needRemoveHomeConfirm` 须勾选「我确认同时删除该用户家目录」；用户确认后带 `confirmDanger: true`（+ `acknowledgeNoKeys: true` / `confirmRemoveHome: true` 按标志追加）重试同一请求；用户取消则关闭弹层不发请求。
   - 硬拒绝（`SEC_011/012/024/030` 等）不是 `SEC_004`，不进入确认弹层，直接按 §7 就地提示。
   - 幂等无变化（`changed: false`）成功返回：提示「未发生变化」并刷新对应视图（不视为错误）。
6. **任务轮询协议**：`POST /security/fail2ban/install` 返回 `taskId`、`POST /security/update/install` 返回 `taskId` 后，或 `securityTaskList` 返回 `inFlightTaskId !== null` 时：每 2000 ms 调 `securityTaskDetail(taskId)`，直到 `status` 为 `succeeded` 或 `failed`（终态停止）；页面切换/组件卸载（`onBeforeUnmount`）立即停止；连续 3 次网络类失败暂停轮询并显示「任务状态刷新失败，点击重试」；终态后刷新任务列表与相关列表（fail2ban 安装 → `securityFail2banStatus`；安全更新安装 → `securityUpdateList`）。轮询请求带 `silent: true` 语义（避免瞬时失败反复弹 toast；`securityTaskDetail` 可接受可选第二参 `{ silent?: boolean }`，默认 false）。
7. **脱敏与安全纪律**：密码（`newPassword`）仅存在于重置密码弹窗组件本地响应式变量，提交后立即清空，关闭弹窗/离开页面时销毁；**绝不**写入 Pinia/localStorage/sessionStorage/URL/console/日志/审计；公钥粘贴框内容不持久化、不回显原文（响应只回类型/指纹/注释）；配置文件原文、日志行、`outputTail`、`error`、`evidence`、`suggestion`、`message` 一律按纯文本渲染（`<pre>`/文本插值，不使用 `v-html`）；页面不提供导出/下载；示例数据中的 IP/域名一律仅用文档保留值 `203.0.113.10` / `example.com`。
8. **无新增运行期配置**：分页默认 `pageSize=20`、上限 100；日志默认 200 行；任务轮询 2000 ms；均按 `server-security-api.md` §3.4 业务常量。
9. **降级与如实**：依赖不可用（`SEC_002` 平台不支持、sshd/fail2ban 未安装、shadow 不可读、日志不可读、安全更新通道不可用等）时展示明确的原因与引导文案，不伪造空列表正常；`task/list`、`task/detail` 仅读 SQLite 台账，平台不支持时任务页签仍可用。

## 2. 路由、菜单与页面结构契约

### 2.1 路由与菜单

| 项 | 契约 | 依据 / 备注 |
|----|------|------------|
| 路由 path | `/security`（requiresAuth 布局子路由 `path: 'security'`，name `security`） | 懒加载 `component: () => import('@/views/security/index.vue')`；`meta: { title: '服务器安全', permission: 'security.view' }`；沿 `router/index.ts` firewall/migration 先例 |
| 页签 query | `?tab=ssh \| fail2ban \| users \| sudo \| check \| updates \| tasks`（缺省/非法值回退 `ssh`） | 页签 key 与顺序已定稿（D4 PageSpec §2.2）；建议切换用 `router.replace({ query: { ...route.query, tab } })`，支持刷新/深链保持页签 |
| 权限 | 读：`security.view`（admin + readonly 同路由）；写：组件内 `authStore.can('security.manage')` | 无权限用户菜单不下发；直接访问 URL 由路由守卫按 `meta.permission` 拦截（沿既有守卫） |
| 菜单项（服务端下发，B.2 已同步） | `{ Key: "security", Permission: "security.view", Title: "服务器安全", Path: "/security", Icon: "shield", Order: 710, Visibility: [admin, readonly] }` | `server-security-api.md` D-17；已同步 api-panel-core.md v3.10 增量 v3.10（2026-12-26）；前端不硬编码菜单，`MainLayout.vue` 按服务端 `menuList` 渲染 |
| 菜单图标 | 已定稿 `shield`；`MainLayout.vue:94` 已有 `shield: ShieldCheckmarkOutline`（`@vicons/ionicons5`）映射，零新增映射；未命中兜底 `AppsOutline`（`MainLayout.vue:160`） | D4 定稿（admin PageSpec §7 / D4-6）；D4 定稿 `shield`，B.2 已按 `shield` 登记 |
| i18n 菜单标题 | `en-US/core.ts` 追加 `'服务器安全': 'Server Security'`（沿 `core.ts:638` `'防火墙': 'Firewall'` 先例） | 英文界面菜单与页面标题显示 `Server Security` |

### 2.2 7 页签结构（单页多页签）

| 顺序 | 页签 key | 页签文案（D4 定稿） | 组件（`views/security/`，D4 建议落点） | 加载时首先调用的读接口 | 写能力（仅 admin / `security.manage`） | readonly 可见内容 |
|------|---------|-----------------|------------------------------|----------------------|----------------------------------------|------------------|
| 1 | ssh | SSH 防护 | `tabs/SshTab.vue` + `components/SshConfigViewer.vue`、`SshKeyPanel.vue`、`DangerConfirmModal.vue` | `securitySshStatus()`；懒加载 `securitySshConfig()`、`securitySshKeyList()` | `ssh/update`、`ssh-key/add`、`ssh-key/delete`、`ssh-key/fix-permissions` | 状态卡片、12 项生效值表、配置原文（只读）、公钥列表（只读） |
| 2 | fail2ban | 登录防护 | `tabs/Fail2banTab.vue` + `components/Fail2banLogs.vue`、`JailForm.vue`、`BanTable.vue` | `securityFail2banStatus()`；懒加载 `securityJailGet()`、`securityBanList()`、`securityFail2banLogs()` | `fail2ban/install\|start\|stop\|restart\|enable\|disable`、`jail/update`、`ban/unban` | 状态卡片、sshd jail 参数（只读）、封禁列表（只读）、日志尾部（只读） |
| 3 | users | 系统用户 | `tabs/UsersTab.vue` + `components/UserDetailDrawer.vue`、`UserCreateModal.vue`、`UserResetPasswordModal.vue` | `securityUserList()`（进入页签时）；`securityGroupList()`（创建表单候选） | `user/create\|delete\|lock\|unlock\|reset-password` | 用户列表（搜索/筛选/分页）、用户详情抽屉（只读） |
| 4 | sudo | 用户组与 sudo | `tabs/SudoTab.vue` + `components/GroupPanel.vue`、`SudoGrantForm.vue` | `securityGroupList()`、`securitySudoList()`、`securityUserList({ pageSize: 100 })`（候选主体） | `group/create\|delete\|add-member\|remove-member`、`sudo/save\|delete` | 用户组列表（只读）、sudoers.d 文件清单与授权摘要（只读；外部文件仅只读） |
| 5 | check | 安全巡检 | `tabs/CheckTab.vue` + `components/CheckItemTable.vue` | `securityCheckScan()`（进入时自动扫描一次；提供「重新扫描」按钮） | `check/fix` | 扫描结果（12 项状态/证据/建议/汇总） |
| 6 | updates | 安全更新 | `tabs/UpdatesTab.vue` | `securityUpdateList()` | `update/refresh`、`update/install` | 安全更新列表（只读）、只读提示「检查基于本机软件源索引」 |
| 7 | tasks | 任务记录 | `tabs/TasksTab.vue` + `components/TaskDetailDrawer.vue` | `securityTaskList({ page: 1 })`（进入时）；详情 `securityTaskDetail(id)` | 无（任务仅由 fail2ban 安装 / 安全更新安装创建） | 任务列表 + 详情抽屉（逐包结果/输出尾部/失败原因/重启提示） |

- 页签容器：进入某页签才调用该页签读接口（懒加载），页签内提供「刷新」按钮重新调用；顶部常驻**在途任务横幅**：进入页面调一次 `securityTaskList({ page: 1, pageSize: 1 })`（或复用任务页签数据），`inFlightTaskId !== null` 时展示横幅「有安全任务正在执行（#<id>）· 查看」，点击切到 `tasks` 页签并轮询；任务进入终态后横幅消失并提示结果。
- 页签切换不重置其他页签已加载数据（`v-show` 或 `<KeepAlive>`，D4 定稿）；切走时可停止任务轮询并在回到 `tasks` 页签/横幅存在时恢复。

## 3. 枚举字典与 i18n（`frontend/src/types/enums.ts` 追加）

> 取值全部来自 `04-business-enum.md` 定稿；`label`/`tag` 为 D3 建议（D4 PageSpec §3 已定稿，颜色方案见 admin PageSpec §3，须保持 `DictItem` 结构与 `localized` 写法，沿 `enums.ts:1258-1305` migration 字典先例）。**不得**在本列表之外新增枚举取值。

```ts
/** ---- server-security 字典（server-security-api.md v1.0 §3.4；取值 = 04-business-enum.md 定稿） ---- */

/** ssh_permit_root_login：PermitRootLogin 取值域（表单下拉选项；列表展示 raw effectiveValue 时可按需附 label） */
export type SshPermitRootLogin = 'yes' | 'no' | 'prohibit-password' | 'forced-commands-only'
export const SSH_PERMIT_ROOT_LOGIN: Record<SshPermitRootLogin, DictItem> = localized({
  yes: { label: '允许 root 登录（yes）', tag: 'warning' },
  no: { label: '禁止 root 登录（no）', tag: 'success' },
  'prohibit-password': { label: '禁止密码登录（prohibit-password）', tag: 'success' },
  'forced-commands-only': { label: '仅允许强制命令（forced-commands-only）', tag: 'info' }
})

/** ssh_key_type：authorized_keys 公钥类型白名单（7 值；列表 type 列与添加校验提示） */
export type SshKeyType =
  | 'ssh-ed25519'
  | 'ssh-rsa'
  | 'ecdsa-sha2-nistp256'
  | 'ecdsa-sha2-nistp384'
  | 'ecdsa-sha2-nistp521'
  | 'sk-ssh-ed25519@openssh.com'
  | 'sk-ecdsa-sha2-nistp256@openssh.com'
export const SSH_KEY_TYPE: Record<SshKeyType, DictItem> = localized({
  'ssh-ed25519': { label: 'ssh-ed25519', tag: 'default' },
  'ssh-rsa': { label: 'ssh-rsa', tag: 'default' },
  'ecdsa-sha2-nistp256': { label: 'ecdsa-sha2-nistp256', tag: 'default' },
  'ecdsa-sha2-nistp384': { label: 'ecdsa-sha2-nistp384', tag: 'default' },
  'ecdsa-sha2-nistp521': { label: 'ecdsa-sha2-nistp521', tag: 'default' },
  'sk-ssh-ed25519@openssh.com': { label: 'sk-ssh-ed25519@openssh.com', tag: 'default' },
  'sk-ecdsa-sha2-nistp256@openssh.com': { label: 'sk-ecdsa-sha2-nistp256@openssh.com', tag: 'default' }
})

/** security_check_status：巡检项逐项状态（pass green / info blue / risk red / unknown gray） */
export type SecurityCheckStatus = 'pass' | 'info' | 'risk' | 'unknown'
export const SECURITY_CHECK_STATUS: Record<SecurityCheckStatus, DictItem> = localized({
  pass: { label: '通过', tag: 'success' },
  info: { label: '提示', tag: 'info' },
  risk: { label: '风险', tag: 'error' },
  unknown: { label: '无法判定', tag: 'default' }
})

/** security_check_fix_result：巡检一键修复逐项结果（succeeded green / failed red / skipped gray / manual orange） */
export type SecurityCheckFixResult = 'succeeded' | 'failed' | 'skipped' | 'manual'
export const SECURITY_CHECK_FIX_RESULT: Record<SecurityCheckFixResult, DictItem> = localized({
  succeeded: { label: '修复成功', tag: 'success' },
  failed: { label: '修复失败', tag: 'error' },
  skipped: { label: '无需修复', tag: 'default' },
  manual: { label: '需人工处理', tag: 'warning' }
})

/** security_task_action：任务动作（列表/详情/筛选） */
export type SecurityTaskAction = 'fail2ban_install' | 'security_update_install'
export const SECURITY_TASK_ACTION: Record<SecurityTaskAction, DictItem> = localized({
  fail2ban_install: { label: 'fail2ban 安装', tag: 'default' },
  security_update_install: { label: '系统安全更新安装', tag: 'default' }
})

/** security_task_status：任务四态（pending gray / running blue / succeeded green / failed red） */
export type SecurityTaskStatus = 'pending' | 'running' | 'succeeded' | 'failed'
export const SECURITY_TASK_STATUS: Record<SecurityTaskStatus, DictItem> = localized({
  pending: { label: '等待执行', tag: 'default' },
  running: { label: '执行中', tag: 'info' },
  succeeded: { label: '成功', tag: 'success' },
  failed: { label: '失败', tag: 'error' }
})

/** security_task_package_result：任务逐包结果（类型别名加 Value 后缀，避免与 DTO 接口 SecurityTaskPackageResult 重名） */
export type SecurityTaskPackageResultValue = 'succeeded' | 'failed' | 'skipped'
export const SECURITY_TASK_PACKAGE_RESULT: Record<SecurityTaskPackageResultValue, DictItem> = localized({
  succeeded: { label: '成功', tag: 'success' },
  failed: { label: '失败', tag: 'error' },
  skipped: { label: '跳过', tag: 'default' }
})

/** 既有复用：export type PackageManagerFamily = 'apt' | 'dnf' | 'yum'（enums.ts:1081；update/list manager 字段） */
```

**i18n 分工**：

| 内容 | 落点 | 说明 |
|------|------|------|
| 菜单标题「服务器安全」 | `frontend/src/i18n/locales/en-US/core.ts` | `'服务器安全': 'Server Security'`（沿 `core.ts:638` 先例） |
| 页签、按钮、表单标签、确认弹层、错误提示、字典 `label` 等中文原文 | `frontend/src/i18n/locales/en-US/security.ts`（新增分组 `default export Record<string, string>`）并在 `locales/en-US/index.ts` 的 `DICTIONARY_GROUPS` 与 import 注册 | 键 = 中文原文，值 = 英文；`localized` 字典中文原文自动经 `t()` 取当前语言；不得与既有分组同键不同值（冲突检测 `detectDictionaryConflicts`） |
| 服务端 `message` / `risks[].message` / `evidence` / `suggestion` / `error` / 日志行 | 直接展示服务端中文文本（不翻译） | 后端按语言无关的固定中文文案下发（与既有模块一致） |

## 4. DTO 类型定义（`frontend/src/types/security.ts`）

> 与 `server-security-api.md` §4 逐字段对齐；`| null` 必须在类型中出现（不得用可选 `?` 替代可空）；请求可选字段用 `?`。类型引入：`import type { PackageManagerFamily, SshKeyType, SshPermitRootLogin, SecurityCheckFixResult, SecurityCheckStatus, SecurityTaskAction, SecurityTaskPackageResultValue, SecurityTaskStatus } from './enums'`。

```ts
import type {
  PackageManagerFamily,
  SecurityCheckFixResult,
  SecurityCheckStatus,
  SecurityTaskAction,
  SecurityTaskPackageResultValue,
  SecurityTaskStatus,
  SshKeyType,
  SshPermitRootLogin
} from './enums'

/* ---------- 通用 ---------- */

/** 全部写接口共有的强确认字段 */
export interface SecurityConfirmFields {
  confirmDanger?: boolean
}

/** SEC_004 data 载荷 */
export interface SecurityRisksData {
  risks: { code: string; message: string }[]
  needNoKeysAck?: boolean
  needRemoveHomeConfirm?: boolean
}

/** SEC_001 data.fields 载荷（字段级校验） */
export interface SecurityFieldError {
  field: string
  message: string
}

/* ---------- security_task 聚合（§4.1） ---------- */

export interface SecurityTaskListQuery {
  action?: SecurityTaskAction
  status?: SecurityTaskStatus
  page?: number
  pageSize?: number
}

export interface SecurityTaskSummary {
  id: number
  action: SecurityTaskAction
  status: SecurityTaskStatus
  requestedBy: string
  packageCount: number
  succeededCount: number
  failedCount: number
  /** 未终态 null；终态 boolean（无 result 的失败任务为 false） */
  rebootRequired: boolean | null
  createdAt: string
  startedAt: string | null
  finishedAt: string | null
  error: string | null
}

export interface SecurityTaskPackageResult {
  name: string
  currentVersion: string | null
  targetVersion: string | null
  result: SecurityTaskPackageResultValue
  error: string | null
}

export interface SecurityTaskListData {
  items: SecurityTaskSummary[]
  total: number
  page: number
  pageSize: number
  /** 当前在途任务 id（pending/running，至多一个）或 null */
  inFlightTaskId: number | null
  generatedAt: string
}

export interface SecurityTaskDetail extends SecurityTaskSummary {
  packageNames: string[]
  packageResults: SecurityTaskPackageResult[]
  /** 执行输出尾部（已脱敏截断；空串=无输出） */
  outputTail: string
}

/* ---------- SSH 安全防护（§4.2） ---------- */

export type SshManagedKey =
  | 'port'
  | 'permitRootLogin'
  | 'passwordAuthentication'
  | 'pubkeyAuthentication'
  | 'permitEmptyPasswords'
  | 'maxAuthTries'
  | 'maxSessions'
  | 'loginGraceTime'
  | 'clientAliveInterval'
  | 'clientAliveCountMax'
  | 'allowUsers'
  | 'denyUsers'

export interface UnitState {
  unitName: string | null
  activeState: string | null
  subState: string | null
  enabledState: string | null
}

export interface SshdInfo {
  installed: boolean
  version: string | null
  unitName: string | null
  activeState: string | null
  subState: string | null
  enabledState: string | null
}

export interface SshIncludeInfo {
  detected: boolean
  dropInDir: string
  dropInDirWritable: boolean
  files: string[]
}

export interface SshManagedItem {
  key: SshManagedKey
  /** 生效值字符串：布尔 "yes"/"no"、整数十进制、列表单空格连接（空列表 ""） */
  effectiveValue: string
  source: 'file' | 'default'
}

export interface SshStatusData {
  sshd: SshdInfo
  include: SshIncludeInfo
  dropInFile: string
  managedItems: SshManagedItem[]
  generatedAt: string
}

export interface SshConfigFile {
  path: string
  role: 'main' | 'dropin'
  content: string
  sizeBytes: number
  truncated: boolean
}

export interface SshConfigData {
  files: SshConfigFile[]
  totalSizeBytes: number
  generatedAt: string
}

/** ssh/update 的 changes：12 受管键子集（API 类型：port number、permitRootLogin 枚举、boolean、number、string[]） */
export interface SshUpdateChanges {
  port?: number
  permitRootLogin?: SshPermitRootLogin
  passwordAuthentication?: boolean
  pubkeyAuthentication?: boolean
  permitEmptyPasswords?: boolean
  maxAuthTries?: number
  maxSessions?: number
  loginGraceTime?: number
  clientAliveInterval?: number
  clientAliveCountMax?: number
  allowUsers?: string[]
  denyUsers?: string[]
}

export interface SshUpdateRequest extends SecurityConfirmFields {
  changes: SshUpdateChanges
  acknowledgeNoKeys?: boolean
}

export interface SshUpdateResult {
  changed: boolean
  appliedKeys: SshManagedKey[]
  backupFile: string | null
  reloaded: boolean
  serviceState: UnitState | null
  effectiveItems: SshManagedItem[]
}

export interface SshKeyPermission {
  sshDirExists: boolean
  sshDirMode: string | null
  authorizedKeysExists: boolean
  authorizedKeysMode: string | null
  ownerOk: boolean
  compliant: boolean
  symlinkBlocked: boolean
}

export interface SshAuthorizedKey {
  type: SshKeyType
  fingerprint: string
  comment: string
  line: number
}

export interface SshKeyUser {
  user: string
  uid: number
  home: string
  keys: SshAuthorizedKey[]
  permission: SshKeyPermission
  error: string | null
}

export interface SshKeyListData {
  users: SshKeyUser[]
  generatedAt: string
}

export interface SshKeyAddRequest extends SecurityConfirmFields {
  user: string
  publicKey: string
}

export interface SshKeyAddResult {
  user: string
  added: true
  key: SshAuthorizedKey
  permission: SshKeyPermission
}

export interface SshKeyDeleteRequest extends SecurityConfirmFields {
  user: string
  fingerprint: string
}

export interface SshKeyDeleteResult {
  user: string
  deleted: true
  fingerprint: string
  remainingCount: number
}

export interface SshKeyFixRequest extends SecurityConfirmFields {
  user?: string
}

export interface SshKeyFixResult {
  changed: boolean
  fixed: { user: string; changes: string[] }[]
  skipped: { user: string; reason: string }[]
}

/* ---------- fail2ban 登录防护（§4.3） ---------- */

export interface Fail2banUnitState {
  unitName: string
  activeState: string | null
  subState: string | null
  enabledState: string | null
}

export interface Fail2banJailSummary {
  name: string
  enabled: boolean | null
  bannedCount: number | null
}

export interface Fail2banStatusData {
  installed: boolean
  version: string | null
  unit: Fail2banUnitState
  jails: Fail2banJailSummary[]
  jailsAvailable: boolean
  jailsReason: string | null
  generatedAt: string
}

export interface Fail2banLogData {
  source: 'file' | 'journal' | null
  lines: string[]
  unavailable: boolean
  reason: string | null
  generatedAt: string
}

export interface Fail2banInstallResult {
  installed: boolean
  alreadyInstalled: boolean
  taskId: number | null
  action: SecurityTaskAction | null
  status: 'pending' | null
}

export type Fail2banServiceAction = 'start' | 'stop' | 'restart' | 'enable' | 'disable'

export interface Fail2banServiceResult {
  action: Fail2banServiceAction
  unit: Fail2banUnitState
}

export interface JailParams {
  enabled: boolean
  maxretry: number
  findtime: number
  bantime: number
  ignoreip: string[]
}

export interface JailGetData {
  installed: boolean
  jail: 'sshd'
  params: JailParams | null
  managedFile: string
  managedFileExists: boolean
  generatedAt: string
}

export interface JailUpdateParams {
  enabled?: boolean
  maxretry?: number
  findtime?: number
  bantime?: number
  ignoreip?: string[]
}

export interface JailUpdateRequest extends SecurityConfirmFields {
  params: JailUpdateParams
}

export interface JailUpdateResult {
  changed: boolean
  params: JailParams
  backupFile: string | null
  unit: Fail2banUnitState | null
}

export interface Fail2banBanListData {
  installed: boolean
  running: boolean
  sshd: { name: 'sshd'; bannedIps: string[]; bannedCount: number }
  jails: Fail2banJailSummary[]
  generatedAt: string
}

export interface BanUnbanRequest extends SecurityConfirmFields {
  ip: string
}

export interface BanUnbanResult {
  ip: string
  unbanned: true
  bannedIps: string[]
}

/* ---------- Linux 系统用户与权限（§4.4） ---------- */

export type SecurityUserFilter = 'all' | 'regular' | 'system' | 'locked'

export interface SecurityUserListQuery {
  keyword?: string
  filter?: SecurityUserFilter
  page?: number
  pageSize?: number
}

export interface SecurityUserItem {
  username: string
  uid: number
  gid: number
  comment: string
  home: string
  shell: string
  isRegular: boolean
  isProtected: boolean
  locked: boolean | null
  passwordSet: boolean | null
  emptyPassword: boolean | null
}

export interface SecurityUserListData {
  items: SecurityUserItem[]
  total: number
  page: number
  pageSize: number
  /** false = /etc/shadow 不可读（locked/passwordSet/emptyPassword 均为 null） */
  shadowAvailable: boolean
  generatedAt: string
}

export interface SecurityUserGroupRef {
  name: string
  gid: number
  primary: boolean
}

export interface UserSudoSource {
  fileName: string
  managed: boolean
  nopasswd: boolean
  commandsAll: boolean
  commands: string[]
}

export interface SshKeyBrief {
  type: SshKeyType
  fingerprint: string
  comment: string
  line?: number
}

export interface UserSshKeySummary {
  count: number
  keys: SshKeyBrief[]
}

export interface UserSession {
  tty: string | null
  from: string
  loginAt: string | null
}

export interface SecurityUserDetail extends SecurityUserItem {
  groups: SecurityUserGroupRef[]
  sudoSources: UserSudoSource[]
  sshKeys: UserSshKeySummary | null
  sessions: UserSession[] | null
  lastLogin: string | null
  generatedAt: string
}

export interface UserCreateRequest extends SecurityConfirmFields {
  username: string
  createHome?: boolean
  shell: string
  primaryGroup?: string | null
  groups?: string[]
}

export interface UserCreateResult {
  user: SecurityUserDetail
}

export interface UserDeleteRequest extends SecurityConfirmFields {
  username: string
  removeHome?: boolean
  confirmRemoveHome?: boolean
}

export interface UserDeleteResult {
  username: string
  uid: number
  deleted: true
  homeRemoved: boolean
}

export interface UserNameConfirmRequest extends SecurityConfirmFields {
  username: string
}

export interface UserLockResult {
  username: string
  locked: boolean
  changed: boolean
}

export interface UserResetPasswordRequest extends SecurityConfirmFields {
  username: string
  newPassword: string
}

export interface UserResetPasswordResult {
  username: string
  passwordReset: true
}

export interface SecurityGroupItem {
  name: string
  gid: number
  members: string[]
  isSystem: boolean
  primaryOf: string[]
}

export interface SecurityGroupListData {
  items: SecurityGroupItem[]
  total: number
  generatedAt: string
}

export interface GroupCreateRequest extends SecurityConfirmFields {
  groupName: string
}

export interface GroupCreateResult {
  group: SecurityGroupItem
}

export interface GroupDeleteRequest extends SecurityConfirmFields {
  groupName: string
}

export interface GroupDeleteResult {
  groupName: string
  deleted: true
}

export interface GroupMemberRequest extends SecurityConfirmFields {
  groupName: string
  username: string
}

export interface GroupMemberResult {
  groupName: string
  username: string
  changed: boolean
}

export type SudoPrincipalType = 'user' | 'group'

export interface SudoGrant {
  principalType: SudoPrincipalType
  principal: string
  nopasswd: boolean
  commandsAll: boolean
  commands: string[]
}

export interface SudoFileItem {
  fileName: string
  managed: boolean
  mode: string | null
  owner: string | null
  grants: SudoGrant[] | null
  parseError: string | null
}

export interface SudoListData {
  dirAvailable: boolean
  items: SudoFileItem[]
  generatedAt: string
}

export interface SudoSaveRequest extends SecurityConfirmFields {
  principalType: SudoPrincipalType
  principal: string
  commands: 'ALL' | string[]
  nopasswd: boolean
}

export interface SudoSaveResult {
  fileName: string
  created: boolean
  changed: boolean
  file: SudoFileItem
}

export interface SudoDeleteRequest extends SecurityConfirmFields {
  fileName: string
}

export interface SudoDeleteResult {
  fileName: string
  deleted: true
}

/* ---------- 安全基线巡检（§4.5） ---------- */

export type SecurityCheckId =
  | 'empty_password'
  | 'uid_zero_extra'
  | 'root_ssh_login'
  | 'password_auth_enabled'
  | 'permit_empty_passwords'
  | 'max_auth_tries'
  | 'ssh_port'
  | 'open_ports_firewall'
  | 'security_updates'
  | 'selinux_apparmor'
  | 'fail2ban_status'
  | 'authorized_keys_permission'

export type SecurityCheckFixAction =
  | 'set_permit_root_login'
  | 'disable_password_auth'
  | 'disable_empty_passwords'
  | 'enable_fail2ban_sshd_jail'
  | 'fix_authorized_keys_permission'

export interface SecurityCheckItem {
  id: SecurityCheckId
  name: string
  status: SecurityCheckStatus
  evidence: string
  suggestion: string
  fixable: boolean
  fixAction: SecurityCheckFixAction | null
  reason: string | null
}

export interface SecurityCheckSummary {
  risk: number
  info: number
  pass: number
  unknown: number
}

export interface SecurityCheckScanData {
  items: SecurityCheckItem[]
  summary: SecurityCheckSummary
  scannedAt: string
}

export interface CheckFixRequest extends SecurityConfirmFields {
  items: SecurityCheckId[]
  acknowledgeNoKeys?: boolean
}

export interface CheckFixItemResult {
  id: SecurityCheckId
  result: SecurityCheckFixResult
  message: string
  rolledBack: boolean
}

export interface CheckFixResult {
  results: CheckFixItemResult[]
  scan: SecurityCheckScanData
}

/* ---------- 系统安全更新（§4.6） ---------- */

export interface SecurityUpdatePackage {
  name: string
  currentVersion: string
  candidateVersion: string
  source: string
  summary: string | null
}

export interface SecurityUpdateListData {
  manager: PackageManagerFamily
  securityUpdates: SecurityUpdatePackage[]
  otherUpgradableCount: number
  checkedAt: string
}

export interface UpdateInstallRequest extends SecurityConfirmFields {
  packageNames?: string[]
  all?: boolean
}

export interface UpdateInstallResult {
  taskId: number
  action: 'security_update_install'
  status: 'pending'
  packageNames: string[]
}
```

## 5. API 函数清单（`frontend/src/api/security.ts`，41 个）

**实现约定**：全部函数体仅一行 `return request<T>('/security/...', { query })`（GET）或 `return request<T>('/security/...', { method: 'POST', body })`（POST），不拼接 URL 字符串、不自定义 headers（CSRF 由 `http.ts` 注入）；函数名与 `server-security-api.md` §3.5 表逐字一致。签名中的 `SecurityConfirmFields` 即 `{ confirmDanger?: boolean }`。`securityTaskDetail` 的第二参 `opts?: { silent?: boolean }` 仅用于轮询静默（透传 `request` 的 `silent` 选项），不改变 HTTP 查询参数。

```ts
import { request } from './http'
import type {
  BanUnbanRequest, BanUnbanResult, CheckFixRequest, CheckFixResult, Fail2banBanListData, Fail2banInstallResult,
  Fail2banLogData, Fail2banServiceResult, Fail2banStatusData, GroupCreateRequest, GroupCreateResult,
  GroupDeleteRequest, GroupDeleteResult, GroupMemberRequest, GroupMemberResult, JailGetData, JailUpdateRequest,
  JailUpdateResult, SecurityCheckScanData, SecurityConfirmFields, SecurityGroupListData, SecurityTaskDetail,
  SecurityTaskListData, SecurityTaskListQuery, SecurityUpdateListData, SecurityUserDetail, SecurityUserListData,
  SecurityUserListQuery, SshConfigData, SshKeyAddRequest, SshKeyAddResult, SshKeyDeleteRequest, SshKeyDeleteResult,
  SshKeyFixRequest, SshKeyFixResult, SshKeyListData, SshStatusData, SshUpdateRequest, SshUpdateResult,
  SudoDeleteRequest, SudoDeleteResult, SudoListData, SudoSaveRequest, SudoSaveResult, UpdateInstallRequest,
  UpdateInstallResult, UserCreateRequest, UserCreateResult, UserDeleteRequest, UserDeleteResult, UserLockResult,
  UserNameConfirmRequest, UserResetPasswordRequest, UserResetPasswordResult
} from '@/types/security'

export function securityTaskList(q?: SecurityTaskListQuery): Promise<SecurityTaskListData> {
  return request<SecurityTaskListData>('/security/task/list', { query: q })
}
export function securityTaskDetail(taskId: number, opts?: { silent?: boolean }): Promise<SecurityTaskDetail> {
  return request<SecurityTaskDetail>('/security/task/detail', { query: { taskId }, silent: opts?.silent })
}
// 其余 39 个函数同构（GET 传 query；POST 传 { method: 'POST', body }）；下方清单为权威。
```

| # | 函数 | 签名（请求 → 响应 data） | 方法与路径 | 权限 | 说明 |
|---|------|--------------------------|-----------|------|------|
| 1 | securityTaskList | `(q?: SecurityTaskListQuery) => Promise<SecurityTaskListData>` | GET /security/task/list | admin+readonly | query 传 `q`；两角色可看 |
| 2 | securityTaskDetail | `(taskId: number, opts?: { silent?: boolean }) => Promise<SecurityTaskDetail>` | GET /security/task/detail | admin+readonly | query `{taskId}`；轮询可传 `{silent:true}` |
| 3 | securitySshStatus | `() => Promise<SshStatusData>` | GET /security/ssh/status | admin+readonly | ssh 页签首屏 |
| 4 | securitySshConfig | `() => Promise<SshConfigData>` | GET /security/ssh/config | admin+readonly | 配置原文只读 |
| 5 | securitySshUpdate | `(body: SshUpdateRequest) => Promise<SshUpdateResult>` | POST /security/ssh/update | admin | 两步确认；`changes` 仅含改动键 |
| 6 | securitySshKeyList | `(user?: string) => Promise<SshKeyListData>` | GET /security/ssh-key/list | admin+readonly | query `{user?}`；缺省全部可管理用户 |
| 7 | securitySshKeyAdd | `(body: SshKeyAddRequest) => Promise<SshKeyAddResult>` | POST /security/ssh-key/add | admin | 粘贴单行公钥 |
| 8 | securitySshKeyDelete | `(body: SshKeyDeleteRequest) => Promise<SshKeyDeleteResult>` | POST /security/ssh-key/delete | admin | 按指纹删除 |
| 9 | securitySshKeyFixPermissions | `(body: SshKeyFixRequest) => Promise<SshKeyFixResult>` | POST /security/ssh-key/fix-permissions | admin | `{user?}` 缺省=全部可管理用户 |
| 10 | securityFail2banStatus | `() => Promise<Fail2banStatusData>` | GET /security/fail2ban/status | admin+readonly | 安装态/服务态/jail 计数 |
| 11 | securityFail2banLogs | `(lines?: number) => Promise<Fail2banLogData>` | GET /security/fail2ban/logs | admin+readonly | query `{lines?}`（默认 200，1~200） |
| 12 | securityFail2banInstall | `(body: SecurityConfirmFields) => Promise<Fail2banInstallResult>` | POST /security/fail2ban/install | admin | 已安装时返回 `alreadyInstalled:true` 不建任务 |
| 13 | securityFail2banStart | `(body: SecurityConfirmFields) => Promise<Fail2banServiceResult>` | POST /security/fail2ban/start | admin | 两步确认 |
| 14 | securityFail2banStop | `(body: SecurityConfirmFields) => Promise<Fail2banServiceResult>` | POST /security/fail2ban/stop | admin | 两步确认 |
| 15 | securityFail2banRestart | `(body: SecurityConfirmFields) => Promise<Fail2banServiceResult>` | POST /security/fail2ban/restart | admin | 两步确认 |
| 16 | securityFail2banEnable | `(body: SecurityConfirmFields) => Promise<Fail2banServiceResult>` | POST /security/fail2ban/enable | admin | 两步确认 |
| 17 | securityFail2banDisable | `(body: SecurityConfirmFields) => Promise<Fail2banServiceResult>` | POST /security/fail2ban/disable | admin | 两步确认 |
| 18 | securityJailGet | `() => Promise<JailGetData>` | GET /security/jail/get | admin+readonly | 未安装返回 `installed:false, params:null` |
| 19 | securityJailUpdate | `(body: JailUpdateRequest) => Promise<JailUpdateResult>` | POST /security/jail/update | admin | 两步确认；`params` 仅含改动键 |
| 20 | securityBanList | `() => Promise<Fail2banBanListData>` | GET /security/ban/list | admin+readonly | sshd 封禁 IP + 其他 jail 概览 |
| 21 | securityBanUnban | `(body: BanUnbanRequest) => Promise<BanUnbanResult>` | POST /security/ban/unban | admin | 仅 sshd jail；两步确认 |
| 22 | securityUserList | `(q?: SecurityUserListQuery) => Promise<SecurityUserListData>` | GET /security/user/list | admin+readonly | query 传 `q` |
| 23 | securityUserDetail | `(user: string) => Promise<SecurityUserDetail>` | GET /security/user/detail | admin+readonly | query `{user}`（用户名或数字 UID） |
| 24 | securityUserCreate | `(body: UserCreateRequest) => Promise<UserCreateResult>` | POST /security/user/create | admin | 两步确认 |
| 25 | securityUserDelete | `(body: UserDeleteRequest) => Promise<UserDeleteResult>` | POST /security/user/delete | admin | 两步确认；`removeHome` 需 `confirmRemoveHome` |
| 26 | securityUserLock | `(body: UserNameConfirmRequest) => Promise<UserLockResult>` | POST /security/user/lock | admin | 幂等：`changed:false` |
| 27 | securityUserUnlock | `(body: UserNameConfirmRequest) => Promise<UserLockResult>` | POST /security/user/unlock | admin | 幂等：`changed:false` |
| 28 | securityUserResetPassword | `(body: UserResetPasswordRequest) => Promise<UserResetPasswordResult>` | POST /security/user/reset-password | admin | 两步确认；密码不落任何前端存储 |
| 29 | securityGroupList | `(keyword?: string) => Promise<SecurityGroupListData>` | GET /security/group/list | admin+readonly | query `{keyword?}` |
| 30 | securityGroupCreate | `(body: GroupCreateRequest) => Promise<GroupCreateResult>` | POST /security/group/create | admin | 两步确认 |
| 31 | securityGroupDelete | `(body: GroupDeleteRequest) => Promise<GroupDeleteResult>` | POST /security/group/delete | admin | 两步确认；非空/主组 → SEC_030 |
| 32 | securityGroupAddMember | `(body: GroupMemberRequest) => Promise<GroupMemberResult>` | POST /security/group/add-member | admin | 幂等：`changed:false` |
| 33 | securityGroupRemoveMember | `(body: GroupMemberRequest) => Promise<GroupMemberResult>` | POST /security/group/remove-member | admin | 主组成员 → SEC_030 |
| 34 | securitySudoList | `() => Promise<SudoListData>` | GET /security/sudo/list | admin+readonly | 外部文件只读展示 |
| 35 | securitySudoSave | `(body: SudoSaveRequest) => Promise<SudoSaveResult>` | POST /security/sudo/save | admin | 两步确认；`commands` 为 `"ALL"` 或绝对路径数组 |
| 36 | securitySudoDelete | `(body: SudoDeleteRequest) => Promise<SudoDeleteResult>` | POST /security/sudo/delete | admin | 仅面板管理文件；两步确认 |
| 37 | securityCheckScan | `() => Promise<SecurityCheckScanData>` | GET /security/check/scan | admin+readonly | 12 项实时只读扫描；无审计 |
| 38 | securityCheckFix | `(body: CheckFixRequest) => Promise<CheckFixResult>` | POST /security/check/fix | admin | 两步确认；响应含复扫 `scan` |
| 39 | securityUpdateList | `() => Promise<SecurityUpdateListData>` | GET /security/update/list | admin+readonly | 只读本机索引，不联网 |
| 40 | securityUpdateRefresh | `(body: SecurityConfirmFields) => Promise<SecurityUpdateListData>` | POST /security/update/refresh | admin | 两步确认；联网刷新（R-09 用户主动例外） |
| 41 | securityUpdateInstall | `(body: UpdateInstallRequest) => Promise<UpdateInstallResult>` | POST /security/update/install | admin | 两步确认；`packageNames` 与 `all:true` 二选一 |

## 6. 页面数据绑定与交互

### 6.1 通用规范（全页签共用）

1. **权限与负空间**：`const canManage = computed(() => authStore.can('security.manage'))`；所有写按钮/操作列/选择列/表单一律 `v-if="canManage"`（或 `v-if="canManage && ..."`）；读区域不使用 `canManage` 条件；§6.9 为负空间验收清单。
2. **错误统一入口**（建议 `views/security/useSecurityAction.ts` 或组件内 helper）：

```ts
// 伪代码：页面统一错误处理（与 §7 表一一对应）
async function runAction<T>(ctx: {
  form?: 'ssh' | 'ssh-key-add' | 'user-create' | 'user-reset-password' | 'group-create' | 'sudo-save' | 'check-fix' | 'update-install' | null
  refresh?: () => Promise<void> | void
  onConfirm: (flags: { acknowledgeNoKeys?: boolean; confirmRemoveHome?: boolean }) => Promise<T>
  confirmBody: () => Record<string, unknown>   // 不带 confirmDanger 的原始请求体
}, e: unknown, retry: (confirm: boolean, flags?: { acknowledgeNoKeys?: boolean; confirmRemoveHome?: boolean }) => Promise<T>) { /* 见下 */ }
```

   - `e.code === 'SEC_004'`：读取 `e.data as SecurityRisksData`，调用 `DangerConfirmModal.open({ risks, needNoKeysAck, needRemoveHomeConfirm })`；用户确认 → `retry(true, { acknowledgeNoKeys, confirmRemoveHome })`；取消 → 结束（不发请求）。
   - `e.code === 'SEC_001'`：`form !== null` 且 `(e.data as { fields?: SecurityFieldError[] })?.fields` 非空 → 逐字段 `form.fields[field] = message`（就地错误）；否则 `notifyError(e.message)`。
   - `e.code === 'SEC_040'`：`data.invalid` 非空 → toast `e.message` + 列出 `data.invalid`，调用 `refresh()`（重新拉取安全更新列表并清空选择）。
   - `e.code === 'SEC_035'`：展示 `data.items:[{id, reason}]`（巡检项名称映射），随后调用 `refresh()`（重新扫描）。
   - `e.code` ∈ `SEC_002/013/018/036`：toast `e.message` 并调用 `refresh()`（切到不可用/未安装降级形态）；`SEC_023/016/017/021/024/027/028/030/032/033/042`：toast `e.message` 并调用 `refresh()`。
   - `SEC_007/008/009`：`dialog.error({ title: '配置未生效，已自动回滚', content: e.message + (e.data?.detail ? '\n' + detail : ''), positiveText: '知道了' })` + `refresh()`；`SEC_010`：同类 `dialog.error` 且 `closable: false`、`maskClosable: false`（需点「知道了」）+ `refresh()` + 提示人工介入文案。
   - 其余 `SEC_*`：`notifyError(e.message)`（或 §7 指定文案）。
   - `AUTH_*` / `RATE_LIMITED` / 传输层错误：已由 `http.ts` 全局处理；页面 `catch` 只复位 loading、关闭确认弹层，不重复 `notifyError`。
3. **幂等无变化**：写接口成功返回 `changed === false` → `notifyInfo('未发生变化')`（或「配置未发生变化」）+ 刷新对应视图；不视为错误。`fail2ban/install` 返回 `alreadyInstalled === true` → `notifyInfo('fail2ban 已安装')` + 刷新。
4. **按钮态**：每个写动作独立 `submitting` 标记，调用期间 `:loading="submitting"` + `:disabled="submitting"`，`finally` 复位；同一时刻除 `SEC_003` 外不做前端互斥预判（服务端权威）。
5. **并发读取**：进入页签加载读接口时显示 loading 骨架/转圈；加载失败显示区块错误占位 + 「重试」按钮（`SEC_002` 显示环境不支持占位，不显示重试）；刷新按钮点击后重新调用对应读函数并替换数据。
6. **在途任务横幅**（`index.vue` 页签容器）：进入页面调用 `securityTaskList({ page: 1, pageSize: 1 })`；`inFlightTaskId !== null` → 顶部 `NAlert` 横幅「安全任务 #<id> 正在执行」+「查看」按钮（切 `tab=tasks`）。`TaskPolling`（`composables/useSecurityTaskPolling.ts` 建议）：`start(taskId)` 每 2000ms 调 `securityTaskDetail(taskId, { silent: true })`；`status === 'succeeded' || status === 'failed'` → `stop()` 并触发 `onFinish(detail)`；连续 3 次网络类异常 → `stop()` 并置 `pollFailed=true`（显示「任务状态刷新失败，点击重试」）；`dispose()` 在 `onBeforeUnmount` 调用。终态后按 action 刷新：`fail2ban_install` → `securityFail2banStatus()`；`security_update_install` → `securityUpdateList()`；并刷新任务列表。
7. **时间与空值展示**：时间字段为 RFC3339 UTC 字符串，展示统一经既有时间格式化工具（沿既有模块约定，D4 定稿）；`null` 一律渲染 `—`（不得显示 "null"/"undefined"）；空数组显示空态文案而非空白。

### 6.2 ssh 页签（SSH 防护）

**数据与加载**：`sshStatus: SshStatusData | null`（挂载即 `securitySshStatus()`）；`sshConfig: SshConfigData | null`（进入配置区/子页签时 `securitySshConfig()`）；`sshKeys: SshKeyListData | null` + `keyUser: string | undefined`（进入公钥区时 `securitySshKeyList(keyUser)`）；`sshForm`（可编辑副本，见下）；`sshErrors: Record<string, string>`（行内错误）；`loading/saving`。

- **状态卡片**：`sshd.installed === false` → `NAlert type="info"`「未检测到 sshd（SSH 服务），无法查看或修改 SSH 配置」+ 写入口禁用；否则展示 `version`、`unitName`、运行态 `activeState` Tag（`active`→success / `inactive`→default / `failed`→error / 其他→default）、`enabledState` Tag；`include.detected === false` → `NAlert type="warning"`「主配置未包含 sshd_config.d 目录，保存时将回退写入主配置受控块」；`include.dropInDirWritable === false` → `NAlert type="warning"`「sshd_config.d 目录不可写，保存时将回退写入主配置」；`include.files` 展示已包含文件清单（`[]` → 「无已包含的 drop-in 文件」）；`dropInFile` 与 `generatedAt` 随标注展示。
- **12 项生效值表**：行数据 = `sshStatus.managedItems`（按 `key` 固定展示顺序，缺失键以默认回显兜底展示为 `—`）；列：安全项名称（12 键中文名，D4 定稿，见 admin PageSpec §4.2.2：`port`=SSH 端口、`permitRootLogin`=root 登录策略、`passwordAuthentication`=密码登录、`pubkeyAuthentication`=公钥登录、`permitEmptyPasswords`=允许空口令、`maxAuthTries`=最大认证尝试次数、`maxSessions`=最大会话数、`loginGraceTime`=登录宽限时间(秒)、`clientAliveInterval`=客户端心跳间隔(秒)、`clientAliveCountMax`=心跳最大次数、`allowUsers`=允许用户白名单、`denyUsers`=拒绝用户名单）、当前生效值（`effectiveValue` 原文；`allowUsers`/`denyUsers` 非空时按空格拆分为 Tag 列表；`permitRootLogin` 可附 `SSH_PERMIT_ROOT_LOGIN[value]?.label ?? value`）、来源（`source==='file'`→「配置文件」info Tag；`'default'`→「默认值」default Tag）。
- **编辑表单（admin）**：由 `sshStatus.managedItems` 初始化 `sshForm: SshUpdateChanges`：`port=Number(effectiveValue)`；`permitRootLogin` 取白名单内值（不在枚举内回退 `no`）；布尔键 = `effectiveValue === 'yes'`；整数键 = `Number(effectiveValue)`；`allowUsers`/`denyUsers` = `effectiveValue.split(/\s+/).filter(Boolean)`。控件：`port` `NInputNumber` 1–65535；`permitRootLogin` `NSelect` 选项来自 `SSH_PERMIT_ROOT_LOGIN` 字典（4 项）；布尔键 `NSwitch`；`maxAuthTries` 1–10、`maxSessions` 1–100、`loginGraceTime` 0–600、`clientAliveInterval` 0–3600、`clientAliveCountMax` 0–100 `NInputNumber`；`allowUsers`/`denyUsers` 动态标签输入（≤64 项，每项 ≤128 字符，提示 `user@host` 模式）。
- **保存（admin）**：点击「保存修改」→ 计算 `changes`：与初始解析值比较，仅放入发生变化的键；`changes` 为空 → `notifyInfo('未修改任何配置项')`，不发请求。否则 `runAction` 调 `securitySshUpdate({ changes })`：`SEC_004` → 确认弹层展示 `risks`（如 `port_changed`、`firewall_not_allowing_port`、`selinux_port_unlabeled`、`active_ssh_sessions`、`disable_password_auth`、`no_usable_keys`、`disable_pubkey_auth` 等实际返回项），`data.needNoKeysAck === true` 时展示必选勾选「我确认当前没有可用公钥，仍要关闭密码登录」；确认后重试 `securitySshUpdate({ changes, confirmDanger: true, acknowledgeNoKeys: true? })`。成功：`changed === false` → 提示未变化；`changed === true` → `notifySuccess('SSH 配置已保存并生效')`；均以 `result.effectiveItems` 更新生效值（或重新 `securitySshStatus()`）+ 重新 `securitySshConfig()`；重置 `sshForm` 基准。错误：`SEC_011` → 行内错误（`passwordAuthentication`/`pubkeyAuthentication` 下方，「不能同时关闭密码登录与公钥登录」）；`SEC_012` → `port` 行内错误（按 `data.reason`）；`SEC_007/008/009/010` → §6.1 回滚提示 + 重新 `securitySshStatus()`/`securitySshConfig()` 并以最新值重置表单。
- **配置原文（只读）**：`sshConfig.files` 按 `role` 排序（`main` 在前，`dropin` 按路径），以 `NCollapse`/子页签展示 `path`（+ `main`/`dropin` Tag）、`sizeBytes`、`truncated === true` 时的 `NAlert`「内容过长已截断」；`content` 用 `<pre class="security-raw">` 文本插值渲染（禁止 `v-html`）；`files.length === 0` → 「未读取到配置文件」；顶部展示 `totalSizeBytes` 与 `generatedAt`。
- **SSH 公钥面板**：用户选择器（选项来自 `sshKeys.users`：`user（uid）` + `isProtected` 不出现，因为列表仅 root + UID 1000~65533）；逐用户卡片（或选中单用户）：`home`、权限状态 Tag（`compliant===true`→「权限合规」success；否则「权限不合规」warning；`symlinkBlocked===true`→「符号链接路径已阻止」error）、`.ssh` 目录模式 `sshDirMode ?? '—'`、`authorized_keys` 模式 `authorizedKeysMode ?? '—'`、`ownerOk`、`error` 存在时 `NAlert` error 展示；`keys` 表格列：类型（`SSH_KEY_TYPE[k.type]?.label ?? k.type`）、指纹（等宽字体）、注释（`comment || '—'`）、行号（`line`）、操作（admin 且 `permission.symlinkBlocked !== true`：删除）；`keys.length === 0` → 「该用户暂无公钥」+ 提示（仅显示类型/指纹/注释，不显示公钥原文）。
  - 「添加公钥」（admin，用户需为可管理用户）：弹窗 `NForm`：`user`（当前选中用户，可改下拉）、`publicKey` `NInput type="textarea"`（提示：粘贴单行纯公钥，如 `ssh-ed25519 AAAA… comment`；不支持 options、证书、ssh-dss；≤4096 字符）；提交 → `securitySshKeyAdd({ user, publicKey })` 两步确认 → 成功关闭弹窗、清空输入、`notifySuccess`、重新 `securitySshKeyList(keyUser)`；`SEC_014/015` → `publicKey` 行内错误（按 `data.reason`）；`SEC_005/006/017` → toast + 刷新。
  - 「删除公钥」：行内确认（`useDialog.warning` 或 `DangerConfirmModal`，message 含指纹与用户）→ 不带确认调 `securitySshKeyDelete({ user, fingerprint })`（若直接走确认弹窗流程则先不带 `confirmDanger` 以取得服务端 risks）→ `SEC_004` → 确认 → 成功 `notifySuccess('公钥已删除')`、刷新列表（用返回 `remainingCount` 可即时更新）；`SEC_016` → toast + 刷新。
  - 「修正权限」（用户卡片按钮，`user` 传入当前用户；顶部「修正全部权限问题」不传 `user`）：两步确认 → 成功：`changed===false` → 提示「权限均已合规」；否则列出 `fixed[].changes` 与 `skipped[].reason`（如 `symlink_or_invalid` → 「符号链接路径未自动修正」），刷新 `securitySshKeyList`。

### 6.3 fail2ban 页签（登录防护）

**数据与加载**：`f2bStatus: Fail2banStatusData | null`、`jail: JailGetData | null`、`bans: Fail2banBanListData | null`、`logs: Fail2banLogData | null`、`logLines: number = 200`、`jailForm: JailParams`（可编辑副本）、`jailErrors`、`installTaskId: number | null`（安装中轮询任务）。

- **未安装态**（`f2bStatus.installed === false`）：顶部 `NAlert type="info"`「fail2ban 未安装，登录防护尚未生效」+（admin）「安装 fail2ban」按钮；点击 → 两步确认（首次 `securityFail2banInstall({})` → `SEC_004` risks：将经系统包管理器安装 fail2ban → 确认重试 `{ confirmDanger: true }`）→ 响应 `alreadyInstalled===true` → `notifyInfo('fail2ban 已安装')` + 刷新；`taskId !== null` → `notifySuccess('已创建安装任务 #'+taskId)`，启动任务轮询（§6.1.6），在页签内显示任务进度条/状态（`pending`/`running`，终态后停止）：`succeeded` → 刷新 `securityFail2banStatus()`/`securityJailGet()`/`securityBanList()`；`failed` → 展示 `task.error`（`SEC_043: …`），刷新状态。`SEC_036` → toast + 保持未安装态（按钮禁用/提示通道不可用）；`SEC_041` → toast 在途任务 + 跳 `tasks` 页签。未安装时 jail 表单/封禁列表/日志区显示对应降级提示（不渲染空表单）。
- **状态卡片**（已安装）：`version`、`unit.activeState`/`subState`/`enabledState` Tag；服务操作按钮（admin）：启动（`activeState !== 'active'` 时可点）、停止（`activeState === 'active'` 时可点）、重启（`activeState === 'active'` 或 `'failed'` 时可点）、开启自启（`enabledState !== 'enabled'` 时可点）、关闭自启（`enabledState === 'enabled'` 时可点；与 admin PageSpec §4.3.2 一致）；每个按钮 → 两步确认（`securityFail2ban{Start|Stop|Restart|Enable|Disable}({})` → `SEC_004` → 确认重试 `{confirmDanger:true}`）→ 成功用 `result.unit` 更新状态卡并重新 `securityFail2banStatus()`（jails 计数可能变化）；`SEC_022` → toast `message` + 重新拉状态；`SEC_018` → toast + 刷新状态。
- **jail 列表概览**：`f2bStatus.jails` 表格（name、enabled（null→`—`，true/false Tag）、bannedCount（null→`—`））；`jailsAvailable === false` → `NAlert type="warning"` 展示 `jailsReason`（如「fail2ban 未运行」或命令失败原因），不渲染空表正常；`jails.length === 0 && jailsAvailable` → 「暂无 jail」。
- **sshd jail 参数表单**（`jail` 已加载且 `installed===true && params!==null`）：`enabled` `NSwitch`；`maxretry` `NInputNumber` 1–20；`findtime` `NInputNumber` 60–31536000（单位秒，提示可换算）；`bantime` `NInputNumber` 60–31536000（提示：不接受 -1 永久封禁）；`ignoreip` 动态标签输入（每项 IPv4/IPv6/CIDR，≤64 项；空数组=不写该键）；`managedFileExists === false` → 提示「尚未写入受管文件，当前显示默认值」；`managedFile` 路径展示。提交（admin）：「保存」→ 计算 `params` 仅含与 `jail.params` 不同的键（无变化 → `notifyInfo('未修改任何参数')`，不发请求）→ 两步确认 `securityJailUpdate({ params })` → 成功：`changed===false` → 提示未变化；否则 `notifySuccess('sshd jail 参数已保存')`，用 `result.params` 重置表单与展示 `backupFile`，重新 `securityJailGet()`/`securityFail2banStatus()`/`securityBanList()`；`SEC_007/008/010` → 回滚提示 + 重新 `securityJailGet()`/`securityFail2banStatus()`；`SEC_001` → 字段行内错误（按 `data.fields`）；`SEC_018` → toast + 刷新状态。
- **封禁列表**（`bans`）：`installed===false` → 「fail2ban 未安装」占位；`installed && !running` → `NAlert type="info"`「fail2ban 服务未运行，暂无封禁数据」；运行中：sshd 封禁 IP 表（`bans.sshd.bannedIps`，空数组 → 「当前没有被封禁的 IP」），每行「解封」（admin）→ 两步确认（`securityBanUnban({ ip })` → `SEC_004` risks（含 IP）→ 确认重试）→ 成功用 `result.bannedIps` 更新表格并重新 `securityBanList()`/`securityFail2banStatus()`；`SEC_021` → toast + 刷新；`SEC_019` → toast + 刷新状态；其他 jail 概览表（name、enabled、bannedCount，只读；`null`→`—`）。
- **日志**（`logs`）：进入日志区时调 `securityFail2banLogs(logLines)`；`logLines` 选择 50/100/200（切换重拉）；`unavailable===true` → `NAlert type="warning"` 展示 `reason`；否则 `source` Tag（`file`→「日志文件」/`journal`→「systemd journal」）+ `<pre>` 逐行文本渲染 `lines`（空数组 → 「暂无日志」）；展示 `generatedAt`；「刷新日志」按钮重拉；不做自动轮询（D4 可加可选自动刷新，默认关）。

### 6.4 users 页签（系统用户）

**数据与加载**：`query = reactive<SecurityUserListQuery>({ keyword: '', filter: 'all', page: 1, pageSize: 20 })`；`userList: SecurityUserListData | null`；列表加载 `securityUserList({ keyword: query.keyword || undefined, filter: query.filter === 'all' ? undefined : query.filter, page: query.page, pageSize: query.pageSize })`（注：`filter: 'all'` 可省略或传 `all`，服务端均接受；D4 定稿）；`groupOptions: SecurityGroupItem[]`（`securityGroupList()` 取 `isSystem === false` 供创建表单，进入页签或首次打开创建弹窗时加载）。

- **筛选栏**：关键词搜索（`NInput`，输入防抖 300ms 或回车/按钮触发；`keyword` ≤64 字符）、状态筛选 `NSelect`：全部（`all`）/普通登录用户（`regular`）/系统账号（`system`）/已锁定（`locked`）；分页 `NPagination`（`page`、`pageSize`，`pageSize` 可选 10/20/50/100，默认 20，上限 100；与 admin/readonly PageSpec 一致，API 允许 1~100）。`userList.shadowAvailable === false` → 顶部 `NAlert type="warning"`「无法读取 /etc/shadow，口令状态列不可用」。
- **用户表格**：列：用户名 `username`、UID `uid`、主组 GID `gid`、家目录 `home`、登录 Shell `shell`、类型 Tag（`isProtected` → 「受保护」warning；`isRegular` → 「普通登录用户」success；其余系统账号 `!isRegular && !isProtected`（如 65534）→ 「系统账号」default——以 `isRegular`/`isProtected` 服务端布尔为准，不按 uid 自行判断）、状态列：`locked===null` → `—`；否则按 `emptyPassword===true` → 「空口令」error Tag、`locked===true` → 「已锁定」warning Tag、`passwordSet===false` → 「未设密码」warning Tag、其余 → 「正常」success Tag（多标签可并列，如「已锁定」+「未设密码」；D4 定稿，见 admin PageSpec §4.4.1）、`isProtected` 行操作列仅「详情」。操作列（admin）：详情、锁定/解锁（按 `locked` 切换；`locked===null` 时禁用并 tooltip「shadow 不可读」）、重置密码、删除（`isProtected` 行不渲染任何写操作，`isRegular` 才可写）。`items.length === 0` → 「未找到匹配的用户」空态。
- **详情抽屉**：点击行/「详情」→ `securityUserDetail(user.username)`（`loading` 骨架）；展示：基本信息（`username`/`uid`/`gid`/`comment || '—'`/`home`/`shell`/`isRegular`/`isProtected`）、口令状态（`locked`/`passwordSet`/`emptyPassword`，null → 「未知（/etc/shadow 不可读）」）、`groups`（Tag：`name` + 主组标记 + gid）、`sudoSources`（空数组 → 「无 sudo 授权来源」；每条：`fileName` + `managed` Tag（「面板管理」/「外部只读」）+ `nopasswd`（「NOPASSWD」Tag 或省略）+ 命令（`commandsAll` → `ALL`，否则逐条 `commands`））、`sshKeys`（`null` → 「公钥信息不可用」；否则 `count` + 类型/指纹/注释列表）、`sessions`（`null` → 「会话信息不可用」；`[]` → 「当前无活动会话」；否则 tty/from/loginAt）、`lastLogin ?? '—'`、`generatedAt`；`SEC_023` → toast + 关闭抽屉 + 刷新列表。抽屉内 footer（admin 且 `isRegular`）：锁定/解锁、重置密码、删除（复用下表动作）。
- **新建用户弹窗（admin）**：字段 `username`（提示正则，前端仅提示；服务端 `SEC_001`/`SEC_025`）、`createHome` `NSwitch` 默认 `true`、`shell` 可输入下拉（`NSelect` filterable + tag；候选 = 当前 `userList.items` 中出现过的 `shell` 去重 + `/bin/bash`、`/bin/sh`；服务端以 `/etc/shells` 为准 `SEC_026`）、`primaryGroup` 下拉（默认选项 = 「自动创建同名用户组」值 `null`；候选 = `groupOptions` 的 `name`）、`groups` 多选（候选 = `groupOptions` 的 `name`，最多 16）。提交：前端仅做必填提示，随后 `securityUserCreate({ username, createHome, shell, primaryGroup: primaryGroup || null, groups })` 两步确认 → 成功：关闭弹窗、`notifySuccess`、重置到第 1 页并刷新 `securityUserList()`（可选：打开新用户详情）；`SEC_001` → 行内字段错误；`SEC_025` → `username` 行内；`SEC_026` → `shell` 行内；`SEC_027` → `primaryGroup`/`groups` 行内；`SEC_028` → 对应组字段行内（「系统组受保护，请选择非系统组」）；`SEC_031` → toast + 刷新列表。
- **删除用户**：行操作/抽屉按钮 → 弹窗：展示用户名与 UID，`NCheckbox`「同时删除家目录（removeHome）」（默认不勾，警告文案：删除后不可恢复）→ 点击确认：不带确认调 `securityUserDelete({ username, removeHome })` → `SEC_004` 弹层展示 `risks`（可能含 `user_delete`、`active_sessions`、`remove_home`）；若 `data.needRemoveHomeConfirm === true` 必须勾选「我确认同时删除该用户的家目录」；确认后重试 `{ username, removeHome, confirmDanger: true, confirmRemoveHome: removeHome ? true : undefined }` → 成功 `notifySuccess('用户已删除')`、关闭抽屉（若开）、刷新列表；`SEC_023/024/031` → toast + 刷新列表（`SEC_031` 时列表保持，关闭弹窗由用户决定）。
- **锁定/解锁**：行操作 → 两步确认（`securityUserLock` / `securityUserUnlock` `{ username }` → `SEC_004` → 确认重试）→ 成功：`changed === false` → `notifyInfo('账号已处于该状态')`；否则 `notifySuccess`；刷新列表与已打开的详情抽屉；`SEC_024` → toast + 刷新。
- **重置密码弹窗**：字段 `newPassword`、`confirmPassword`（`NInput type="password" show-password-on="click"`；本地校验：8–128 字符、非全空白、不含换行、两次一致；不满足就地提示不发请求）；静态提示「密码不会回显，也不会被保存；提交后请自行妥善告知用户」。提交：调用 `securityUserResetPassword({ username, newPassword })`（首次不带 `confirmDanger`）→ `SEC_004` → 确认弹层仅展示 `risks`（不含密码）→ 确认后重试 `{ username, newPassword, confirmDanger: true }` → 成功：立即清空两个密码变量、关闭弹窗、`notifySuccess('密码已重置')`；失败：toast（`SEC_031`/`SEC_001` 消息不含密码），**密码输入框在弹窗关闭/取消时清空**；弹窗关闭（`onAfterLeave`）与组件卸载均清空变量；密码不写入 Pinia/存储/URL/console，不随 `risks`/日志回显。
- **readonly**：无操作列、无新建/删除/锁定/重置按钮；行点击可开详情抽屉（只读）。

### 6.5 sudo 页签（用户组与 sudo）

**数据与加载**：`groups: SecurityGroupListData | null`（`securityGroupList(groupKeyword)` 进入页签加载）；`sudoList: SudoListData | null`（`securitySudoList()`）；`candidates: { users: SecurityUserItem[]; groups: SecurityGroupItem[] }`（`securityUserList({ pageSize: 100 })` 与 `securityGroupList()`，进入页签或打开弹窗时加载）。

- **用户组面板**：顶部「新建用户组」（admin）→ 弹窗 `groupName`（提示正则 `^[a-z_][a-z0-9_-]{0,31}$`）→ 两步确认 `securityGroupCreate({ groupName })` → 成功：关闭弹窗、刷新 `securityGroupList()`；`SEC_029` → `groupName` 行内；`SEC_031` → toast + 刷新。表格列：组名 `name`、GID `gid`、成员 `members`（Tag 列表；空 → `—`）、类型（`isSystem` → 「系统组」default；否则「非系统组」success）、主组归属 `primaryOf`（Tag；空 → `—`）、操作（admin；系统组行不渲染写操作）：「添加成员」「移除成员」（按成员 Tag 上的关闭按钮逐个移除，或展开成员列表）、「删除」。删除按钮可用条件：`!isSystem && members.length === 0 && primaryOf.length === 0`（否则禁用并 tooltip 说明；服务端仍权威 `SEC_030`）；点击 → 两步确认 → 成功刷新；`SEC_030` → toast（按 `data.reason`）+ 刷新。添加成员弹窗：用户下拉（候选 = `candidates.users.filter(u => u.isRegular)`，显示 `username（uid）`）→ 两步确认 `securityGroupAddMember({ groupName, username })` → 成功 `changed===false` → 提示「已是该组成员」；否则成功提示；刷新组列表与候选。移除成员：两步确认 `securityGroupRemoveMember({ groupName, username })` → `SEC_030`（`reason==='primary_group'`）→ 行内/toast「该用户以此组为主组，无法移除」+ 刷新组列表。
- **sudo 授权面板**：`sudoList.dirAvailable === false` → `NAlert type="warning"`「系统未提供 /etc/sudoers.d 目录，无法管理 sudo 授权」+ 隐藏「新建授权」按钮。文件清单表格列：文件名 `fileName`、来源 Tag（`managed` → 「面板管理」info；否则「外部（只读）」default）、权限 `mode ?? '—'`、属主 `owner ?? '—'`、授权摘要 `grants`（`null` → 「无法解析」+ `parseError`；否则逐条：`principalType==='group' ? '%'+principal : principal` + `NOPASSWD` Tag（若 `nopasswd`）+ 命令（`commandsAll` → `ALL`；否则 `commands.join(', ')`））、操作（admin 且 `managed===true`：编辑、删除；`managed===false` 无操作且行提示「外部维护文件仅只读展示」）。`parseError !== null` 的行展示 warning 图标 + tooltip 文本 `parseError`。`items.length === 0` → 「/etc/sudoers.d 下暂无文件」。
- **新建/编辑授权弹窗（admin）**：字段：`principalType` 单选（用户 `user` / 用户组 `group`）；`principal` 可输入下拉（候选 = `principalType==='user'` 时 `candidates.users` 的 `username`，`'group'` 时 `candidates.groups` 的 `name`；允许手输；提示「主体须已存在且匹配 `^[a-z][a-z0-9_-]{0,31}$`」）；`commandsMode` 单选（「全部命令（ALL）」/「指定命令（绝对路径）」）；指定命令时动态输入列表（1–16 个 `NInput`，placeholder `/usr/bin/systemctl`，每条须以 `/` 开头）；`nopasswd` 开关。编辑时由 `file.grants[0]` 预填（`commandsAll` → commandsMode=ALL；否则逐条）。提交：构造 `SudoSaveRequest { principalType, principal, commands: commandsMode==='ALL' ? 'ALL' : commandList.filter(Boolean), nopasswd }` → 两步确认 `securitySudoSave(...)` → 成功：`changed===false` → `notifyInfo('授权未发生变化')`；`created===true` → `notifySuccess('授权已创建')`；否则 `notifySuccess('授权已更新')`；刷新 `securitySudoList()`；`SEC_034` → `principal` 行内；`SEC_032` → toast + 刷新；`SEC_007/010` → 回滚提示 + 刷新；`SEC_001` → 字段行内（`data.fields`）。
- **删除授权**：仅 `managed===true` → 两步确认 `securitySudoDelete({ fileName })` → 成功刷新；`SEC_032/033` → toast + 刷新；`SEC_007/010` → 回滚提示 + 刷新。
- **readonly**：仅展示用户组表与 sudo 文件清单（无任何按钮、无操作列、无新建弹窗）。

### 6.6 check 页签（安全巡检）

**数据与加载**：进入页签自动 `securityCheckScan()` 一次（`scan: SecurityCheckScanData | null`、`scanning`）；「重新扫描」按钮重跑（扫描最长 30s，按钮 loading 防重复点击）；`selected: SecurityCheckId[]`（默认空；D4 定稿：重新扫描/修复成功后清空不再 fixable 的已选项）。

- **汇总卡片**：`scan.summary` 四项计数（`risk`/`info`/`pass`/`unknown`）分别用对应语义色 + 标签；`scannedAt` 展示；`unknown > 0` 时提示「部分项无法判定（依赖缺失或不支持），详见原因」。
- **巡检项表格**：列：选择列（仅 admin：`fixable === true` 行可勾选；不可修复行显示禁用复选框或留空）、状态 Tag（`SECURITY_CHECK_STATUS[item.status]`，label+tag）、检查项 `item.name`（服务端权威）、证据 `item.evidence`（等宽/正文换行；纯文本）、建议 `item.suggestion`、可修复（`item.fixable` → 「可修复」success Tag；否则 `—`）、修复动作（`item.fixAction` 映射中文：`set_permit_root_login`→「将 root 登录设为 prohibit-password」、`disable_password_auth`→「关闭 SSH 密码登录」、`disable_empty_passwords`→「禁止 SSH 空口令」、`enable_fail2ban_sshd_jail`→「启用 fail2ban sshd jail」、`fix_authorized_keys_permission`→「修正公钥目录/文件权限」；`null` → `—`）、原因（`item.reason ?? '—'`）。`items.length !== 12`（异常响应）时按返回条目展示并记录告警（不崩溃）。
- **一键修复（admin）**：`selected.length === 0` 时按钮禁用；点击「一键修复所选（n）」→ 首次不带 `confirmDanger` 调 `securityCheckFix({ items: selected })` → `SEC_004` → 弹层逐条展示 `risks[].message`（`code` 形如 `check_fix:root_ssh_login`），`data.needNoKeysAck === true` 时展示必选勾选「我确认当前没有可用公钥，仍要关闭密码登录」→ 确认后重试 `{ items: selected, confirmDanger: true, acknowledgeNoKeys: true? }` → 成功：`scan = result.scan`（用复扫结果整体替换）；展示结果对话框/列表：每项 `{ id → 名称, result Tag（SECURITY_CHECK_FIX_RESULT）, message, rolledBack ? '已回滚' warning Tag : '' }`；`selected = []`；并按需刷新 `securitySshStatus`/`securityFail2banStatus`（若对应页签已加载，或延迟到下次进入）。`SEC_035` → 列出 `data.items`（id → 巡检项名称）「以下项当前不可修复或无依赖：…」+ 重新 `securityCheckScan()` 并清空不可修复的已选项。`SEC_002` → 环境不支持占位。`SEC_003` → toast 稍后重试并复位 loading。
- **readonly**：无选择列、无「一键修复」按钮；可看汇总/12 项/证据/建议/原因，可点「重新扫描」（只读操作，不写审计）。

### 6.7 updates 页签（安全更新）

**数据与加载**：`updateList: SecurityUpdateListData | null`（进入页签 `securityUpdateList()`）；`selectedNames: string[]`（admin；表格勾选）；`refreshing`、`installing`。

- **顶部信息**：包管理器类型 Tag（`manager`：`apt`→APT / `dnf`→DNF / `yum`→YUM）；`checkedAt`（本机索引检查时间）；文案统计「待安装安全更新 N 个；其他可升级包 M 个（不在安装范围）」；静态提示「检查基于本机软件源索引，不会自动联网；刷新索引需管理员操作」与「安装完成后不会自动重启系统或服务」。`SEC_036` → 顶部不可用占位（展示 `message`，隐藏/禁用刷新与安装按钮）；`SEC_037` → 错误占位 + 「重试」按钮（重新 `securityUpdateList()`）。
- **安全更新表格**：列：选择列（admin；`securityUpdates.length === 0` 时无行）、包名 `name`、当前版本 `currentVersion`、候选版本 `candidateVersion`、来源 `source`、摘要 `summary ?? '—'`。`securityUpdates.length === 0` → 空态「当前没有待安装的安全更新」（仍展示 `otherUpgradableCount` 与 `checkedAt`；admin 可点「刷新软件源索引」）。
- **刷新软件源索引（admin）**：点击「刷新软件源索引」→ 首次 `securityUpdateRefresh({})` → `SEC_004`（risks 含 `refresh_index` 文案：将联网刷新本机软件源索引）→ 确认重试 `{ confirmDanger: true }` → 成功：用响应 `SecurityUpdateListData` 替换 `updateList`、清空 `selectedNames`、`notifySuccess('软件源索引已刷新')`；`SEC_038` → toast/内联错误 `message`、保留原列表；`SEC_036/037` → 对应处理。
- **安装安全更新（admin）**：按钮「安装所选（k）」（`selectedNames.length === 0` 时禁用）与「安装全部安全更新」（`securityUpdates.length === 0` 时禁用）；点击 → 构造请求：所选 `{ packageNames: selectedNames }`；全部 `{ all: true }` → 首次不带 `confirmDanger` 调 `securityUpdateInstall(req)` → `SEC_004` → 弹层展示 `risks`（含不可自动回滚/可能影响运行中服务/不自动重启文案及包数量）→ 确认后重试 `{ ...req, confirmDanger: true }` → 成功：`notifySuccess('已创建安全更新任务 #'+taskId)`；清空选择；取 `result.taskId` 启动任务轮询（§6.1.6），并跳转 `tasks` 页签并高亮该任务（D4 定稿，见 admin PageSpec §4.7.3）；终态 `failed` 展示 `task.error`（`SEC_044: …`），`succeeded` 后重新 `securityUpdateList()`。错误：`SEC_039` → `notifyInfo('当前没有可安装的安全更新')` + 重新 `securityUpdateList()`；`SEC_040` → toast + 列出 `data.invalid` + 重新 `securityUpdateList()` 并清空选择；`SEC_041` → toast「已有任务在途（#`data.taskId`）」+ 跳 `tasks` 页签；`SEC_036/037` → 对应处理。
- **readonly**：无选择列、无刷新/安装按钮；只读列表与统计、静态提示。

### 6.8 tasks 页签（任务记录）

**数据与加载**：`query = reactive<{ action?: SecurityTaskAction; status?: SecurityTaskStatus; page: number; pageSize: number }>({ page: 1, pageSize: 20 })`；`taskList: SecurityTaskListData | null`（`securityTaskList({ action, status, page, pageSize })`）；`detail: SecurityTaskDetail | null` + `detailId: number | null`（`securityTaskDetail(id)`）；`pollingId: number | null`（在途任务轮询，§6.1.6）。

- **筛选栏**：动作下拉（全部 + `SECURITY_TASK_ACTION` 两项）、状态下拉（全部 + `SECURITY_TASK_STATUS` 四项）、「刷新」按钮；分页 `NPagination`。筛选变化/翻页重调列表。
- **任务表格**：列：任务号 `id`（`#<id>`）、动作 Tag（`SECURITY_TASK_ACTION[action]`）、状态 Tag（`SECURITY_TASK_STATUS[status]`；`running` 附转圈图标）、发起者 `requestedBy`、包数量 `packageCount`、逐包计数 `succeededCount`/`failedCount`（显示 `成功 x / 失败 y`；未终态两项为 0）、需重启 `rebootRequired`（`null` → `—`；`true` → 「需要重启」warning Tag；`false` → 「不需要」default Tag）、创建时间 `createdAt`、开始时间 `startedAt ?? '—'`、结束时间 `finishedAt ?? '—'`、失败原因 `error ?? '—'`（超长截断 + tooltip）、操作「详情」。`items.length === 0` → 「暂无安全任务记录」。
- **详情抽屉**：点击行/「详情」→ 打开抽屉，`securityTaskDetail(id)`；内容：头部 `#id` + 动作 + 状态 Tag；`error !== null` → `NAlert type="error"` 展示 `error` 全文；`rebootRequired === true` → `NAlert type="warning"`「系统提示需要重启才能完成更新（面板不会自动重启）」；`packageNames` 展示（Tag）；`packageResults` 表格：包名 `name`、当前版本 `currentVersion ?? '—'`、目标版本 `targetVersion ?? '—'`、结果 Tag（`SECURITY_TASK_PACKAGE_RESULT[result]`）、失败原因 `error ?? '—'`；`packageResults.length === 0` → 「尚未产生逐包结果」（`pending`/`running` 时）；`outputTail` 区块 `<pre>` 文本渲染（空串 → 「无输出」）；时间线：`createdAt`/`startedAt ?? '—'`/`finishedAt ?? '—'`；`requestedBy`。抽屉打开期间若该任务 `pending`/`running` → 对该任务轮询（2s，`silent: true`，随抽屉关闭停止）；终态后更新 `detail`、`taskList` 并提示。
- **轮询与横幅**：`taskList.inFlightTaskId !== null` → 横幅（`index.vue` 与页签内均可显示）+ `pollingId = inFlightTaskId` 启动轮询；`onFinish(detail)` → 停止轮询、`notifySuccess/notifyError`（成功：「任务完成」；失败：「任务失败：`detail.error`」）、重新 `securityTaskList(...)`；若详情抽屉打开的是该任务则同步 `detail`；连续 3 次网络失败 → 停止并显示「任务状态刷新失败，点击重试」（点击后重新 `start(pollingId)`）。离开页面/组件卸载调用 `dispose()`。两角色均可看任务列表与详情，无写操作（创建入口在 fail2ban 安装与安全更新页签）。

### 6.9 只读负空间清单（`canManage === false` 时不渲染的写入口）

| 范围 | 不渲染的元素（负空间） | 仍可见内容 |
|------|----------------------|-----------|
| 全页签 | 任何写按钮、写表单、选择列/复选框、确认弹层、安装/刷新/修复/安装更新按钮 | 顶部在途任务横幅（只读）+ 7 页签读视图 |
| ssh | 「保存修改」按钮、编辑态表单（改为只读展示生效值）、添加公钥按钮与弹窗、删除公钥按钮、修正权限按钮 | 状态卡片、12 项生效值表、配置原文、公钥列表（类型/指纹/注释/权限状态） |
| fail2ban | 「安装 fail2ban」按钮、服务启停/自启按钮、jail 表单保存按钮（参数只读展示）、解封按钮、日志刷新以外的写操作 | 状态卡片、jail 列表、sshd 参数只读值、封禁列表（只读）、日志尾部（可手动刷新日志） |
| users | 新建用户按钮与弹窗、删除/锁定解锁/重置密码按钮、操作列 | 用户列表（搜索/筛选/分页）、详情抽屉（只读）、用户组只读候选不暴露 |
| sudo | 新建用户组、删除组、添加/移除成员、新建授权、编辑、删除按钮与弹窗 | 用户组表（只读）、sudoers.d 文件与授权摘要（含外部文件只读标记） |
| check | 选择列、「一键修复所选」按钮、修复结果对话框 | 汇总卡片、12 项巡检结果、证据/建议/原因、「重新扫描」按钮（只读扫描，不写审计） |
| updates | 选择列、「安装所选」「安装全部」「刷新软件源索引」按钮 | 安全更新列表、manager/checkedAt/统计、静态提示 |
| tasks | 无写控件（两角色相同） | 任务列表、筛选、详情抽屉、轮询状态 |

> 双保险：readonly（或无 `security.manage` 的自定义角色）直接构造写请求时，服务端 `RequirePerm("security.manage")` 返回 `AUTH_008`，由 `http.ts` 全局提示「权限不足」，页面不重复 toast。

## 7. 错误处理表（`SEC_*` 页面统一处理；复用码由全局 `http.ts` 处理）

> `e: ApiError`（`http.ts:22`）；`data = e.data as Record<string, unknown> | null`。表中「页面处理」均指 §6.1.2 的统一入口；「刷新」指当前上下文重新调用对应读接口。`SEC_043/044` 为任务终态文本（非同步包络错误码）。错误码与 `server-security-api.md` §3.4 逐条一致。

| code | 标识 | 界面默认呈现 | 前端处理 | 重试 |
|------|------|-------------|---------|------|
| SEC_001 | INVALID_PARAM | 参数错误 | 表单上下文：`data.fields` 逐字段映射行内错误（`field → message`）；否则 toast `message`（分页/筛选非法同样 toast） | 修改后手动重试 |
| SEC_002 | UNSUPPORTED_PLATFORM | 当前环境不支持该功能（仅支持 Linux + systemd） | 系统类页签顶部/区块展示不可用占位（含 `reason` 文案），隐藏写入口；tasks 页签不受影响 | 不重试（环境限制） |
| SEC_003 | OPERATION_IN_PROGRESS | 有同类操作正在进行，请稍后重试 | toast `message`；按钮 loading 复位；可附 `data.scope` 语境 | 稍后手动重试 |
| SEC_004 | CONFIRM_REQUIRED | 该操作风险较高，请确认后再提交 | 打开 `DangerConfirmModal`：逐条展示 `data.risks[].message`；`data.needNoKeysAck` → 必选勾选（无可用公钥确认）；`data.needRemoveHomeConfirm` → 必选勾选（删除家目录确认）；确认后带 `confirmDanger: true` + 对应标记重试；取消关闭 | 用户确认后重试 |
| SEC_005 | BACKUP_FAILED | 备份失败，操作未执行 | error 通知 `message`（可附 `data.target`）；不改视图；提示检查磁盘空间与 `security-backup` 目录权限 | 处理后手动重试 |
| SEC_006 | FILE_IO_FAILED | 读取或写入系统配置文件失败 | 读接口：区块错误占位 + 「重试」；写接口：toast `message` + 刷新当前视图确认状态 | 手动重试 |
| SEC_007 | VALIDATION_FAILED_ROLLED_BACK | 配置校验失败，已自动回滚 | `dialog.error` 持久提示（`message` + `data.detail` 校验器摘要）不可自动消失；刷新当前页签视图（status/config/jail/sudo list）确认已回滚 | 不自动重试；修改后手动重试 |
| SEC_008 | RELOAD_FAILED_ROLLED_BACK | 服务重载失败，已自动回滚 | 同 SEC_007（持久 `dialog.error` + 刷新当前视图） | 不自动重试 |
| SEC_009 | NOT_EFFECTIVE_ROLLED_BACK | 配置未生效，已自动回滚 | 同 SEC_007（持久 `dialog.error` + 刷新当前视图） | 不自动重试 |
| SEC_010 | ROLLBACK_FAILED | 自动回滚失败，请立即人工介入 | 持久 `dialog.error`（不自动关闭，展示 `message`、`data.target`、`data.reason`）；刷新当前视图；提示立即在服务器本地核查 | 不自动重试；人工介入 |
| SEC_011 | SSH_LOCKOUT_REFUSED | 不能同时关闭密码登录与公钥登录 | ssh 表单行内错误（`passwordAuthentication` / `pubkeyAuthentication` 附近，`message`）；不进入确认弹层 | 修改表单后重试 |
| SEC_012 | SSH_PORT_CONFLICT | SSH 端口被占用或与面板端口冲突 | `port` 字段行内错误：`data.reason==='panel_port'` → 「该端口为面板监听端口，请更换」；`'in_use'` → 「该端口已被占用，请更换」；否则 `message` | 修改端口后重试 |
| SEC_013 | SSHD_NOT_INSTALLED | 未检测到 sshd | toast `message` + 刷新 `securitySshStatus()`（切到未安装占位、禁用写入口） | 不重试（先安装 sshd） |
| SEC_014 | SSH_KEY_INVALID | 公钥格式无效 | 添加公钥弹窗 `publicKey` 行内错误（按 `data.reason`：`invalid_format` / `unsupported_type` / `options_not_allowed` / `cert_not_allowed` / `too_long` 对应文案） | 修改公钥后重试 |
| SEC_015 | SSH_KEY_DUPLICATE | 该公钥已存在 | `publicKey` 行内错误「该公钥已存在于目标用户（指纹 `data.fingerprint`）」 | 不重试（已存在） |
| SEC_016 | SSH_KEY_NOT_FOUND | 公钥不存在 | toast `message` + 刷新 `securitySshKeyList(keyUser)` | 刷新后手动重试 |
| SEC_017 | SSH_KEY_PATH_INVALID | 公钥路径异常 | toast `message`（按 `data.reason`）+ 刷新 `securitySshKeyList(keyUser)` | 不自动重试 |
| SEC_018 | FAIL2BAN_NOT_INSTALLED | fail2ban 未安装 | toast `message` + 刷新 `securityFail2banStatus()`（切未安装占位） | 不重试（先安装） |
| SEC_019 | FAIL2BAN_NOT_RUNNING | fail2ban 服务未运行 | toast `message` + 刷新 `securityFail2banStatus()` / `securityBanList()` | 启动服务后手动重试 |
| SEC_020 | FAIL2BAN_CMD_FAILED | fail2ban 命令执行失败 | toast `message` + 刷新封禁列表/状态/日志（按当前动作上下文） | 手动刷新后重试 |
| SEC_021 | BAN_NOT_FOUND | 该 IP 不在封禁列表 | toast `message`（含 `data.ip`）+ 重新 `securityBanList()` | 刷新后手动重试 |
| SEC_022 | FAIL2BAN_SERVICE_FAILED | fail2ban 服务操作失败 | toast `message`（可附 `data.action`）+ 刷新 `securityFail2banStatus()` | 手动重试 |
| SEC_023 | USER_NOT_FOUND | 用户不存在 | toast `message` + 刷新用户列表；若详情抽屉打开则关闭；公钥面板刷新 `securitySshKeyList` | 刷新后手动重试 |
| SEC_024 | USER_PROTECTED | 该账号受保护，不可操作 | warning 通知 `message`（`data.user`/`data.reason`）+ 刷新对应用户/组/公钥列表；UI 本应对 `isProtected`/`isSystem` 行隐藏写操作 | 不重试 |
| SEC_025 | USER_EXISTS | 用户名已存在 | 创建用户弹窗 `username` 行内错误 `message` | 修改后重试 |
| SEC_026 | SHELL_INVALID | 登录 shell 不在系统允许列表 | 创建用户弹窗 `shell` 行内错误「该 shell 不在 /etc/shells 中，请更换」 | 修改后重试 |
| SEC_027 | GROUP_NOT_FOUND | 用户组不存在 | 用户创建表单的 `primaryGroup`/`groups` 字段行内错误；其他上下文 toast + 刷新 `securityGroupList()` | 修改后重试 |
| SEC_028 | GROUP_PROTECTED | 系统用户组受保护 | 用户创建表单字段行内错误「系统组受保护，请选择非系统组」；其他上下文 toast + 刷新 `securityGroupList()` | 不重试（改选非系统组） |
| SEC_029 | GROUP_EXISTS | 用户组已存在或与用户同名冲突 | 新建用户组弹窗 `groupName` 行内错误 `message` | 修改后重试 |
| SEC_030 | GROUP_NOT_EMPTY | 组非空或为用户主组 | toast `message`（`data.reason==='primary_group'` → 「该组是用户的主组，无法移除或删除」；`'not_empty'` → 「该组仍有成员，无法删除」）+ 刷新 `securityGroupList()` | 不重试（满足条件后再操作） |
| SEC_031 | USER_OP_FAILED | 系统账号命令执行失败 | error 通知 `message`（`data.command`、`data.reason` 脱敏摘要；**绝不含密码**）+ 刷新用户/组列表；重置密码弹窗保持打开、密码不回显不落存储 | 修正后手动重试 |
| SEC_032 | SUDO_FILE_NOT_MANAGED | 该 sudoers 文件非面板管理，不可修改 | toast `message`（`data.reason==='dir_unavailable'` → 「/etc/sudoers.d 目录不可用」）+ 刷新 `securitySudoList()` | 不重试（外部文件只读） |
| SEC_033 | SUDO_FILE_NOT_FOUND | sudoers 文件不存在 | toast `message` + 刷新 `securitySudoList()` | 刷新后手动重试 |
| SEC_034 | SUDO_PRINCIPAL_INVALID | 授权主体不存在或名称不合法 | 授权表单 `principal` 行内错误 `message` + 刷新用户/组候选 | 修改后重试 |
| SEC_035 | CHECK_ITEM_NOT_FIXABLE | 所选巡检项不可修复 | 列出 `data.items:[{id, reason}]`（映射巡检项名称）「以下项当前不可修复：…」+ 重新 `securityCheckScan()` 并清理选择 | 改选后重试 |
| SEC_036 | PACKAGE_CHANNEL_UNAVAILABLE | 系统包通道不可用 | 安装 fail2ban / 安全更新页签展示不可用占位（`message` 含 `data.reason`），隐藏或禁用安装/刷新按钮；toast `message` | 不重试（环境限制） |
| SEC_037 | PACKAGE_QUERY_FAILED | 软件包查询失败 | 安全更新页签错误占位 + 「重试」按钮；toast `message` | 手动重试 |
| SEC_038 | INDEX_REFRESH_FAILED | 刷新软件源索引失败 | toast/内联错误 `message`；保留原安全更新列表；刷新按钮恢复可点 | 手动重试 |
| SEC_039 | NO_SECURITY_UPDATES | 当前没有可安装的安全更新 | info 通知 `message` + 重新 `securityUpdateList()` 刷新列表 | 不重试 |
| SEC_040 | SECURITY_UPDATE_INVALID | 请求的包名不合法或不在当前安全更新列表 | toast `message`；`data.invalid` 非空时列出不合法包名；重新 `securityUpdateList()` 并清空选择 | 重新勾选后重试 |
| SEC_041 | TASK_IN_FLIGHT | 已有安全任务在途 | warning 通知「已有任务正在执行（#`data.taskId`）」+ 跳 `tasks` 页签并轮询该任务 | 不重试 |
| SEC_042 | TASK_NOT_FOUND | 任务不存在 | toast `message` + 关闭详情抽屉 + 刷新 `securityTaskList()` | 刷新后操作 |
| SEC_043 | FAIL2BAN_INSTALL_FAILED | fail2ban 安装失败 | 任务终态 `failed` 时展示 `task.error`（`SEC_043: …`）于详情抽屉/任务进度区/横幅；停止轮询并刷新任务列表 | 不自动重试（重新发起=新任务） |
| SEC_044 | SECURITY_UPDATE_INSTALL_FAILED | 安全更新安装失败 | 同上（`task.error` 文本 `SEC_044: …`） | 不自动重试（重新发起=新任务） |
| AUTH_001/002/003/008 | （复用） | 未登录 / 会话过期 / CSRF 失败 / 权限不足 | 由 `http.ts` 全局拦截器处理（001/002 跳登录；003 提示刷新；008 提示缺少权限）；页面 `catch` 仅复位 loading、关闭确认弹层，不重复提示 | 按全局提示 |
| RATE_LIMITED | （复用） | 访问频次超限 | 由 `http.ts` 全局提示；页面复位 loading、保留已有数据 | 稍后手动重试 |
| NETWORK_ERROR / BAD_RESPONSE / NOT_FOUND | （传输层，`http.ts`） | 网络请求失败 / 响应解析失败 / 资源不存在（404） | 由 `http.ts` 全局 toast；页面复位 loading；轮询按 §6.1.6 连续 3 次暂停并提示重试 | 手动刷新重试 |

## 8. 验收清单（D4 / 前端阶段逐条）

| # | 验收项 | 通过标准 |
|---|--------|---------|
| FE-SEC-01 | 文件与函数齐全 | `frontend/src/api/security.ts` 41 个函数与 §5 表逐一对应（名称/方法/路径/请求类型/响应类型）；`views/security/` 与组件内无直接 `fetch`（grep 检查）；`types/security.ts` 全部类型导出 |
| FE-SEC-02 | 路由与菜单 | `/security` 需登录可达；`?tab=` 7 页签（ssh/fail2ban/users/sudo/check/updates/tasks）切换、刷新保持、非法值回退 `ssh`；未登录跳 `/login`；无 `security.view` 由守卫拦截；菜单由服务端下发（B.2 同步后 admin/readonly 均见「服务器安全」，图标映射正常，en-US 显示 `Server Security`） |
| FE-SEC-03 | 类型与枚举对齐 | `types/security.ts` 与 `server-security-api.md` §4 字段名/可空一致；`enums.ts` 7 项枚举取值与 `04-business-enum.md` 定稿一致（`SSH_PERMIT_ROOT_LOGIN` 4 值、`SSH_KEY_TYPE` 7 值、`SECURITY_CHECK_STATUS` 4 值、`SECURITY_CHECK_FIX_RESULT` 4 值、`SECURITY_TASK_ACTION` 2 值、`SECURITY_TASK_STATUS` 4 值、`SECURITY_TASK_PACKAGE_RESULT` 3 值）；前端类型检查通过（实跑并记录命令） |
| FE-SEC-04 | 两步强确认 | 26 个写操作全部首次不带 `confirmDanger`；`SEC_004` 展示 `risks[].message`；`needNoKeysAck` 与 `needRemoveHomeConfirm` 未勾选时确认按钮禁用；取消不发请求；`SEC_011/012/024/030` 等硬拒绝不进入确认弹层 |
| FE-SEC-05 | 只读负空间 | readonly 账号 7 页签无任何写入口、无选择列、无确认弹层（对照 §6.9 清单逐项勾选）；写请求被服务端 `AUTH_008` 拒绝并被全局拦截器提示一次（无重复 toast） |
| FE-SEC-06 | ssh 页签 | 状态/12 项生效值/配置原文/公钥列表只读展示正确；`installed=false`、`include.detected=false`、`dropInDirWritable=false`、`symlinkBlocked`、`truncated` 降级提示正确；diff 保存（未改动不发请求）；`changed=false` 提示；`SEC_007/008/009/010` 回滚提示并刷新；`SEC_011/012` 行内错误；公钥添加/删除/修正权限全流程；界面与网络响应中不出现公钥 base64 原文 |
| FE-SEC-07 | fail2ban 页签 | 未安装占位 + 安装两步确认 + 任务轮询进度；`alreadyInstalled` 幂等提示；服务按钮可用性随状态；jail 表单范围与 diff 提交；封禁列表/解封（`SEC_021` 处理）；日志 file/journal/unavailable 三态展示；`jailsAvailable=false` 不伪造空列表 |
| FE-SEC-08 | users 页签 | 搜索/筛选/分页；`shadowAvailable=false` 时状态列 `—` + 告警；详情抽屉；创建/删除（`removeHome` 勾选与 `confirmRemoveHome`）/锁定/解锁/重置密码全流程；密码不回显、不落 Pinia/localStorage/sessionStorage/URL/console（DevTools 检查）；`SEC_025/026/027/028/030/031` 提示正确 |
| FE-SEC-09 | sudo 页签 | 用户组新建/删除/成员增删与系统组/主组保护；`dirAvailable=false` 降级；sudo 外部文件只读（无编辑/删除入口）；面板管理文件新建/编辑/删除；`SEC_032/033/034/007/010` 处理正确 |
| FE-SEC-10 | check 页签 | 进入自动扫描、重新扫描、汇总计数与 12 项表格；仅 admin 可勾选 `fixable` 项；一键修复两步确认（含 `needNoKeysAck`）；修复结果（`SECURITY_CHECK_FIX_RESULT` 四态 + `rolledBack` 标记）与复扫 `scan` 替换；`SEC_035` 不可修复列表 + 复扫 |
| FE-SEC-11 | updates 页签 | 列表/manager/checkedAt/otherUpgradableCount；空安全更新空态；刷新索引两步确认并替换列表；安装所选/全部两步确认；`SEC_039/040/041` 处理；静态「不自动重启」提示；`SEC_036/037/038` 降级 |
| FE-SEC-12 | tasks 页签与轮询 | 筛选/分页/在途横幅；详情抽屉（逐包结果、输出尾部、`error`、`rebootRequired`）；2s 轮询到终态停止；切走/卸载停止；连续 3 次网络失败暂停并可重试；终态后按 action 刷新关联数据 |
| FE-SEC-13 | 错误处理全覆盖 | §7 表 44 个 `SEC_*` + 复用码逐条实现；`SEC_001` 的 `data.fields` 行内映射；`SEC_007/008/009/010` 持久错误不可自动消失；错误处理纯函数（`securityErrorView(e)` 建议）与关键组件有单测（沿既有测试框架） |
| FE-SEC-14 | 安全与脱敏 | 配置/日志/输出/证据/建议全部纯文本渲染（无 `v-html`）；无导出/下载入口；无外部请求/外链资源；示例 IP/域名仅 `203.0.113.10` / `example.com`；密码不进入 console/URL/存储/错误上报 |
| FE-SEC-15 | i18n | `en-US/security.ts` 新建并注册进 `locales/en-US/index.ts`；`en-US/core.ts` 含 `'服务器安全': 'Server Security'`；`detectDictionaryConflicts` 无冲突；英文界面无遗漏中文（服务端 `message` 除外） |
| FE-SEC-16 | 回归与构建 | 既有 17 域页面/测试不受影响；新增代码通过前端 lint/类型检查/单测/构建（实现期实跑并记录命令与结果）；`router`、`MainLayout`、`enums.ts` 变更不破坏既有测试 |

## 9. 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.0 | 2026-12-26 | 初始生成：与 `server-security-api.md` v1.0 同步的前端调用契约。41 个接口函数（`frontend/src/api/security.ts`，§5）；7 项枚举字典（`frontend/src/types/enums.ts`，§3；5 项 D2 定稿 + 2 项 D3 新增定稿）；全部 DTO 类型（`frontend/src/types/security.ts`，§4）；路由 `/security` + 7 页签（ssh / fail2ban / users / sudo / check / updates / tasks）、菜单图标候选与 i18n（§2、§3）；通用两步强确认协议与任务轮询协议（§1、§6.1）；7 页签数据绑定与交互（§6.2~§6.8）；只读负空间清单（§6.9）；错误处理表（SEC_001~044 + 复用 AUTH_001/002/003/008、RATE_LIMITED、传输层，§7）；验收清单 FE-SEC-01~16（§8）。**⚠️A1~A18 设计默认——2026-12-26 用户睡前授权自动确认（临时规则）：全部按默认口径确认；B.1~B.5 跨模块已同步；页签布局/文案/图标（`shield`）与字典颜色由 D4 定稿（admin/readonly PageSpec v1.0）** |
| v1.0（D4 同步订正，不升版本） | 2026-12-26 | D4 同步订正（沿 migration W-R8 先例）：移除 `SecurityTaskDetail` 未暴露字段 `rebootNote` 引用 3 处（§6.8 / FE-SEC-12；`rebootNote` 仅存在于任务 `result` 内部 JSON，不经 DTO 下发）与 §6.8 非 DTO 的 `generatedAt（如有）` 引用；§2.2 页签流程与 admin/readonly PageSpec 对齐（fail2ban 安装进度在登录防护页签内轮询；用户组与 sudo 为独立页签）；§2.1 图标 `shield` 定稿  |
| v1.0（Gate 1 WARN 自动修复轮，不升版本） | 2026-12-26 | Gate 1 第 1 轮 WARN 自动修复（W-04/W-05/W-09/W-10 + 默认确认 + 跨模块同步）：§2.1 菜单图标统一 `shield`（删除旧候选图标名）；下游 PageSpec 路径改为 `../interaction/admin/server-security/server-security.md` 与 `../interaction/readonly/server-security/server-security.md`；§3 注释来源改 `server-security-api.md`；§1 `http.ts` 行号订正为 87（W-09）；§6.4 分页 `pageSize` 统一 10/20/50/100（与 PageSpec 一致，API 允许 1~100）；D4 定稿项（7 页签顺序、两步强确认、2s 轮询、图标 `shield`、字典颜色）回填；B.1~B.5 已同步；⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认按 2026-12-26 用户睡前授权临时规则自动确认  |

## 待复核（无人值守默认项）

> 本节为 FE 契约在无人值守下取的全部默认。**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认（原默认文字保留）；B.1~B.5 跨模块已同步（2026-12-26 提供方 API 文档登记）；页签布局/文案/图标 `shield`/字典颜色由 D4 定稿（admin/readonly PageSpec v1.0）**。
