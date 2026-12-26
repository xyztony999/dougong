/**
 * account-auth 业务类型 —— 与 api-account-auth.md v1.0/v1.1 请求/响应字段逐字对齐（F02）。
 * 字段名以 API 文档接口详情为准（camelCase，如 session list 的 current 布尔）。
 */
import { currentLang, t, translatedRecord } from '@/i18n'
import type {
  AuditCategory,
  AuditResult,
  AuditSource,
  PanelRole,
  PanelUserStatus
} from './enums'

/** 错误码标识（api 3.4；AUTH_001~AUTH_023——v1.3 登录安全 +015~018，
 *  v2.0 补入错误码表；v2.12 角色与权限管理 +019~023） */
export type AuthErrorCode =
  | 'AUTH_001'
  | 'AUTH_002'
  | 'AUTH_003'
  | 'AUTH_004'
  | 'AUTH_005'
  | 'AUTH_006'
  | 'AUTH_007'
  | 'AUTH_008'
  | 'AUTH_009'
  | 'AUTH_010'
  | 'AUTH_011'
  | 'AUTH_012'
  | 'AUTH_013'
  | 'AUTH_014'
  | 'AUTH_015'
  | 'AUTH_016'
  | 'AUTH_017'
  | 'AUTH_018'
  | 'AUTH_019'
  | 'AUTH_020'
  | 'AUTH_021'
  | 'AUTH_022'
  | 'AUTH_023'

/** 传输层失败标识（非后端错误码：网络不可达/响应异常/标准 404——D-P03 EntryPathGuard 语义） */
export type TransportErrorCode = 'NETWORK_ERROR' | 'BAD_RESPONSE' | 'NOT_FOUND'

/** 拦截器统一提示文案（PageSpec 第 1 节错误处理分流；页面专属码由页面处理，不在此列） */
export const AUTH_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  AUTH_003: '安全校验失败（CSRF），请刷新页面后重试',
  AUTH_008: '权限不足：只读角色禁止变更操作',
  AUTH_009: '面板已初始化，无需重复初始化',
  AUTH_010: '系统需保留至少一个管理员账户',
  AUTH_014: '不能删除当前登录账户'
})

/** ---- 通用数据结构 ---- */

export interface SessionUser {
  id: number
  username: string
  role: PanelRole
  /** v2.12：角色展示名（内置角色按请求语言本地化；自定义角色名称） */
  roleName: string
  /** v2.14：有效权限键数组（admin 全部 42 键 / readonly 17 查看键 / 自定义角色权限集合） */
  permissions: string[]
}

/** login / totp-verify / init-wizard 成功响应 data（等同登录成功响应，api 4.4.4） */
export interface LoginResultData {
  csrfToken: string
  user: SessionUser
}

/** GET /auth/init/check（api 4.4.4；v2.7 additive +lang 面板全局默认界面语言，未登录页渲染用） */
export interface InitCheckData {
  initialized: boolean
  allowWizard: boolean
  lang: 'zh-CN' | 'en-US'
}

/** GET /auth/session/current（api 4.2.4；未登录返回 AUTH_001 非错误流） */
export interface SessionCurrentData {
  authenticated: boolean
  user: SessionUser
  csrfToken: string
}

/** ---- panel_user（api 4.1） ---- */

export interface UserListItem {
  id: number
  username: string
  /** 内置角色取值域（admin / readonly）；自定义角色用户在库中为 readonly 占位，展示以 roleName 为准 */
  role: PanelRole
  /** v2.12：角色展示名（内置角色本地化名 / 自定义角色名称；为空时回退 role 字典名） */
  roleName: string
  /** v2.12：自定义角色 id（内置角色为 null） */
  roleId: number | null
  status: PanelUserStatus
  totpEnabled: boolean
  /** v0.7 D-12：首次动态码验证通过时间（RFC3339）；未启用或早期绑定未记录为 null */
  totpConfirmedAt: string | null
  lockedUntil: string | null
  createdAt: string
}

/** GET /auth/user/check（api D-11，v0.7 B5①）：available=true 可用 / false 已占用 */
export interface UserCheckData {
  available: boolean
}

export interface UserCreateReq {
  username: string
  password: string
  /** v2.12：内置角色 code（admin / readonly）或自定义角色 code（custom-<id>） */
  role: string
}

export interface UserCreatedData {
  id: number
  username: string
  role: PanelRole
  roleName?: string
  createdAt: string
}

export interface UserDeleteReq {
  userId: number
}

export interface UserResetPasswordReq {
  userId: number
  newPassword: string
}

export interface PasswordChangeReq {
  oldPassword: string
  newPassword: string
}

export interface TotpEnableReq {
  code: string
}

export interface TotpDisableReq {
  password: string
}

export interface TotpSetupData {
  otpauthUri: string
  secret: string
}

/** POST /auth/init/wizard（api 4.4.4）：TOTP 可选一步完成，totpSecret+totpCode 成对（Gate 1 W4） */
export interface InitWizardReq {
  username: string
  password: string
  totpSecret?: string
  totpCode?: string
}

/** ---- session（api 4.2） ---- */

export interface LoginReq {
  username: string
  password: string
}

export interface TotpVerifyReq {
  loginTicket: string
  code: string
}

/** 在线会话行：id=token_hash 前 8 位摘要；current=是否当前会话（api 4.2.4）；
 * userAgent=登录签发时记录的浏览器标识原文（v0.7 D-12 下发，旧会话无值为 null——来源列悬浮展示） */
export interface SessionListItem {
  id: string
  username: string
  createdAt: string
  lastActiveAt: string
  sourceIp: string | null
  userAgent: string | null
  current: boolean
}

export interface SessionRevokeReq {
  sessionId: string
}

/** ---- audit_log（api 4.3） ---- */

export interface AuditLogItem {
  id: number
  actorName: string
  category: AuditCategory
  action: string
  objectType: string
  objectId: string | null
  detail: string | null
  result: AuditResult
  source: AuditSource
  createdAt: string
}

/** query 与导出共用筛选参数（api 4.3.4；objectId 等值匹配 Gate 1 W3） */
export interface AuditFilter {
  from?: string
  to?: string
  actorName?: string
  category?: AuditCategory
  action?: string
  objectType?: string
  objectId?: string
}

export type AuditListQuery = AuditFilter & {
  page: number
  pageSize: number
}

/** ---- 错误 data 收窄（无 any：unknown + 类型守卫） ---- */

/** AUTH_012 data.fields[]（R-14 逐字段错误） */
export interface FieldError {
  field: string
  message: string
}

export function isFieldErrorList(v: unknown): v is FieldError[] {
  if (!Array.isArray(v)) return false
  return v.every(
    (it) =>
      typeof it === 'object' &&
      it !== null &&
      'field' in it &&
      'message' in it &&
      typeof (it as Record<string, unknown>).field === 'string' &&
      typeof (it as Record<string, unknown>).message === 'string'
  )
}

/** AUTH_004 data.remainingSeconds（登录锁定倒计时） */
export function extractRemainingSeconds(v: unknown): number | null {
  if (typeof v === 'object' && v !== null && 'remainingSeconds' in v) {
    const s = (v as Record<string, unknown>).remainingSeconds
    if (typeof s === 'number' && Number.isFinite(s)) return s
  }
  return null
}

/** AUTH_007 data.loginTicket（二步式一次性票据，5 分钟） */
export function extractLoginTicket(v: unknown): string | null {
  if (typeof v === 'object' && v !== null && 'loginTicket' in v) {
    const t = (v as Record<string, unknown>).loginTicket
    if (typeof t === 'string' && t.length > 0) return t
  }
  return null
}

/** AUTH_012 fields 拼接为可读文案 */
export function fieldErrorsToText(v: unknown): string | null {
  if (!isFieldErrorList(v) || v.length === 0) return null
  return v.map((f) => `${f.field}: ${f.message}`).join(t('；'))
}

/** RATE_LIMITED data.retryAfterSeconds（访问频次超限等待秒数；缺失/非法返回 null） */
export function extractRetryAfterSeconds(v: unknown): number | null {
  if (typeof v === 'object' && v !== null && 'retryAfterSeconds' in v) {
    const s = (v as Record<string, unknown>).retryAfterSeconds
    if (typeof s === 'number' && Number.isFinite(s) && s >= 0) return Math.ceil(s)
  }
  return null
}

/** ---- 用户名失焦查重（v0.7 B5①，PageSpec 4.1；逻辑入 types 供 vitest 覆盖） ---- */

/** 用户名格式（api I-10：非空、≤32 字符、[a-zA-Z0-9_.-]；check 与 create 服务端同一校验函数） */
export const USERNAME_PATTERN = /^[a-zA-Z0-9_.-]{1,32}$/

/**
 * 失焦是否发起查重（PageSpec 4.1「触发」行）：值非空、前端格式预检通过（不通过只显示
 * 格式错误，不发请求）、与上一次查询过的值不同；输入过程不查询，提交期间由调用方短路。
 */
export function usernameCheckTrigger(current: string, lastChecked: string | null): boolean {
  return current !== '' && USERNAME_PATTERN.test(current) && current !== lastChecked
}

export type UsernameCheckConclusion = 'available' | 'taken'

/**
 * 响应 → 查重结论（PageSpec 4.1「竞态处理」行）：响应返回时输入框的值已变化则丢弃该次
 * 响应（返回 null，只认与当前值一致的结论）；consistent 时 available=true→可用 / false→已占用。
 */
export function usernameCheckConclusion(
  current: string,
  responded: string,
  available: boolean
): UsernameCheckConclusion | null {
  if (current !== responded) return null
  return available ? 'available' : 'taken'
}


/** ---- 角色与权限管理（api-account-auth.md v2.12，v0.8.1 B4） ---- */

/** 服务端目录/角色返回的双语文本：文档允许 {zh, en} 对象或按请求语言选定后的单语言字符串 */
export type LocalizedText = { zh: string; en: string } | string

/** 取双语文本的当前界面语言值（兼容对象与字符串两种契约形态；缺省回退另一语言） */
export function localizedText(value: LocalizedText | null | undefined): string {
  if (value === null || value === undefined) return ''
  if (typeof value === 'string') return value
  if (currentLang.value === 'en-US') return value.en !== '' ? value.en : value.zh
  return value.zh !== '' ? value.zh : value.en
}

/** GET /auth/permission/list 分组 */
export interface PermissionGroup {
  key: string
  name: LocalizedText
}

/** GET /auth/permission/list 权限目录项（42 键；category: view / manage / sensitive） */
export interface PermissionItem {
  code: string
  group: string
  name: LocalizedText
  description: LocalizedText
  category: string
  /** 保留权限（仅内置 admin 持有，自定义角色不可选） */
  reserved: boolean
  /** 蕴含的权限键（管理类自动包含同模块查看权限） */
  implies: string[]
}

/** GET /auth/permission/list 响应 data */
export interface PermissionListData {
  groups: PermissionGroup[]
  items: PermissionItem[]
  total: number
  generatedAt: string
}

/** 角色条目（内置 admin / readonly 与自定义角色；内置角色 id/createdAt/updatedAt 为 null） */
export interface RoleItem {
  id: number | null
  /** admin / readonly / custom-<id> */
  code: string
  name: string
  description: string
  builtin: boolean
  permissions: string[]
  userCount: number
  createdAt: string | null
  updatedAt: string | null
}

/** GET /auth/role/list 响应 data */
export interface RoleListData {
  items: RoleItem[]
  total: number
  generatedAt: string
}

/** POST /auth/role/create 请求（name 去空白后 2~32 字符；description ≤128；permissions 非空） */
export interface RoleCreateReq {
  name: string
  description?: string
  permissions: string[]
}

/** POST /auth/role/update 请求（至少给出 name / description / permissions 之一） */
export interface RoleUpdateReq {
  roleId: number
  name?: string
  description?: string
  permissions?: string[]
}

/** POST /auth/role/create · update 响应 data */
export interface RoleMutationData {
  role: RoleItem
}

/** POST /auth/role/delete 请求 */
export interface RoleDeleteReq {
  roleId: number
}

/** POST /auth/role/delete 响应 data */
export interface RoleDeleteData {
  deleted: boolean
  roleCode: string
}

/** 角色校验常量（PageSpec 4.4a / api v2.12） */
export const ROLE_NAME_MIN = 2
export const ROLE_NAME_MAX = 32
export const ROLE_DESC_MAX = 128
export const ROLE_LIMIT = 50

/** 角色名称：去首尾空白后 2~32 字符 */
export function validRoleName(name: string): boolean {
  const trimmed = name.trim()
  const len = [...trimmed].length
  return len >= ROLE_NAME_MIN && len <= ROLE_NAME_MAX
}

/** 角色说明：可空；非空时不超过 128 字符 */
export function validRoleDescription(description: string): boolean {
  return [...description].length <= ROLE_DESC_MAX
}

/** 保留权限不可授予自定义角色（复选框置灰 + 保存拒绝） */
export function selectablePermissions(items: readonly PermissionItem[]): PermissionItem[] {
  return items.filter((it) => !it.reserved)
}

/**
 * 权限集合规范化（服务端同规则的前端镜像）：递归补齐 implies，按目录顺序去重；未知码丢弃。
 * 用于勾选联动与提交前整理，服务端仍会再次补齐与校验。
 */
export function normalizePermissions(
  selected: readonly string[],
  items: readonly PermissionItem[]
): string[] {
  const byCode = new Map(items.map((it) => [it.code, it]))
  const set = new Set<string>()
  const add = (code: string): void => {
    if (set.has(code)) return
    const item = byCode.get(code)
    if (item === undefined) return
    set.add(code)
    for (const imp of item.implies) add(imp)
  }
  for (const code of selected) add(code)
  return items.filter((it) => set.has(it.code)).map((it) => it.code)
}

/**
 * 被已选管理类权限自动包含的权限码（勾选联动：这些权限自动勾上并锁定，不因取消勾选而丢失）。
 * 返回集合不含用户直接勾选的项本身。
 */
export function impliedPermissionCodes(
  selected: readonly string[],
  items: readonly PermissionItem[]
): Set<string> {
  const byCode = new Map(items.map((it) => [it.code, it]))
  const implied = new Set<string>()
  const walk = (code: string, root: string, seen: Set<string>): void => {
    const item = byCode.get(code)
    if (item === undefined) return
    for (const imp of item.implies) {
      if (imp === root) continue
      implied.add(imp)
      if (!seen.has(imp)) {
        seen.add(imp)
        walk(imp, root, seen)
      }
    }
  }
  for (const code of selected) walk(code, code, new Set<string>())
  return implied
}

/** 权限类别中文名（查看 / 管理 / 敏感；未知原样展示） */
export function permissionCategoryLabel(category: string): string {
  if (category === 'view') return t('查看')
  if (category === 'manage') return t('管理')
  if (category === 'sensitive') return t('敏感')
  return category
}

/**
 * 权限键 → 中文/英文名回退表（api-account-auth.md v2.14 权限目录 42 键）。
 * 角色管理页以服务端 permission/list 为准；本表仅用于全局错误提示（AUTH_008
 * data.missingPermission）与未加载目录时的可读展示 —— 不虚构表外码，未知码原样显示。
 */
export const PERMISSION_NAME_FALLBACK: Readonly<Record<string, LocalizedText>> = {
  'panel.view': { zh: '查看面板信息与系统状态', en: 'View panel info and system status' },
  'panel.settings': { zh: '修改面板设置', en: 'Change panel settings' },
  'panel.cert': { zh: '管理面板证书', en: 'Manage the panel certificate' },
  'panel.update': { zh: '面板在线更新', en: 'Update the panel online' },
  'account.user.view': { zh: '查看用户与在线会话', en: 'View users and online sessions' },
  'account.user.manage': {
    zh: '管理用户（创建/删除/重置密码/强制下线/用户名查重）',
    en: 'Manage users (create, delete, reset password, force logout, username check)'
  },
  'account.role.manage': { zh: '管理角色与权限', en: 'Manage roles and permissions' },
  'account.audit.view': { zh: '查看审计日志', en: 'View the audit log' },
  'account.audit.export': { zh: '导出审计日志', en: 'Export the audit log' },
  'monitoring.view': { zh: '查看监控与告警', en: 'View monitoring and alerts' },
  'monitoring.manage': {
    zh: '管理告警规则/通知渠道/进程操作/保留天数',
    en: 'Manage alert rules, notification channels, process actions, and retention'
  },
  'service.view': { zh: '查看 systemd 服务', en: 'View systemd services' },
  'service.manage': {
    zh: '管理 systemd 服务（启停/重启/自启）',
    en: 'Manage systemd services (start, stop, restart, autostart)'
  },
  'file.view': { zh: '浏览文件与回收站', en: 'Browse files and the trash' },
  'file.manage': {
    zh: '文件变更（上传/编辑/移动/删除/权限/压缩解压/回收站/版本恢复/配额配置与刷新）',
    en: 'Change files (upload, edit, move, delete, permissions, archive, trash, version restore, quota settings and refresh)'
  },
  'file.download': { zh: '下载文件与打包下载', en: 'Download files and archives' },
  'site.view': { zh: '查看站点、证书与配置', en: 'View sites, certificates, and configs' },
  'site.manage': {
    zh: '管理站点、证书、配置、安全头/TLS/OCSP、配置迁移',
    en: 'Manage sites, certificates, configs, security headers/TLS/OCSP, and config migration'
  },
  'site.cert_export': {
    zh: '导出站点证书（含私钥 ZIP）',
    en: 'Export site certificates (ZIP with private keys)'
  },
  'database.view': { zh: '查看数据库实例、库表与用户', en: 'View database instances, tables, and users' },
  'database.manage': {
    zh: '管理数据库实例、库、用户、数据与导入导出',
    en: 'Manage database instances, databases, users, data, and import/export'
  },
  'terminal.use': { zh: '使用 Web 终端（主机与容器终端）', en: 'Use the web terminal (host and container)' },
  'firewall.view': {
    zh: '查看防火墙后端、规则、对照与状态',
    en: 'View the firewall backend, rules, port checks, and status'
  },
  'firewall.manage': {
    zh: '管理全部防火墙规则与设置（含高风险动作）',
    en: 'Manage all firewall rules and settings (including high-risk actions)'
  },
  'docker.view': {
    zh: '查看容器、镜像、卷、网络、Compose 与面板应用',
    en: 'View containers, images, volumes, networks, Compose projects, and panel apps'
  },
  'docker.manage': {
    zh: '管理容器、镜像、卷、网络、Compose 与面板应用',
    en: 'Manage containers, images, volumes, networks, Compose projects, and panel apps'
  },
  'backup.view': { zh: '查看计划任务、备份任务与还原记录', en: 'View cron jobs, backup jobs, and restore records' },
  'backup.manage': {
    zh: '管理计划任务与备份任务、手动执行、下载备份产物',
    en: 'Manage cron and backup jobs, run them manually, and download artifacts'
  },
  'backup.restore': {
    zh: '备份还原、回退与恢复前快照管理',
    en: 'Restore backups, roll back, and manage pre-restore snapshots'
  },
  'env.view': { zh: '查看环境目录、实况、任务与包清单', en: 'View environment catalog, status, tasks, and package lists' },
  'env.manage': {
    zh: '管理环境安装/升级/卸载/服务/配置/包与扩展（含包清单导出）',
    en: 'Manage environment install/upgrade/uninstall, services, config, packages and extensions (including package list export)'
  },
  'app.view': { zh: '查看应用、部署模板与任务', en: 'View apps, templates, and tasks' },
  'app.manage': {
    zh: '管理应用、自定义模板、已部署应用与备份',
    en: 'Manage apps, custom templates, deployed apps, and backups'
  },
  'dbtools.view': { zh: '查看数据库工具清单与就绪度', en: 'View database tools and readiness' },
  'dbtools.manage': {
    zh: '管理工具安装/升级/卸载与凭据轮换',
    en: 'Manage tool install/upgrade/uninstall and credential rotation'
  },
  'dbtools.access': { zh: '打开/访问数据库工具', en: 'Open/access database tools' },
  'k8s.view': { zh: '查看集群、工作负载与资源', en: 'View clusters, workloads, and resources' },
  'k8s.manage': { zh: '管理 K8s 资源', en: 'Manage Kubernetes resources' },
  'migration.view': {
    zh: '查看迁移预览、任务、标准版切换计划与残留清理预览',
    en: 'View migration preview, tasks, standard-version switch plans and cleanup preview'
  },
  'migration.manage': {
    zh: '管理迁移：开始迁移 / 回滚 / 标准版切换 / 切换回滚 / 清理与恢复',
    en: 'Manage migration: apply / rollback / standard-version switch / switch rollback / cleanup and restore'
  },
  'security.view': {
    zh: '查看 SSH 配置、登录防护、系统用户与授权、安全巡检与安全更新',
    en: 'View SSH configuration, login protection, system users/grants, security checks and updates'
  },
  'security.manage': {
    zh: '管理服务器安全：SSH 配置、公钥、fail2ban、系统用户与授权、巡检修复、安全更新',
    en: 'Manage server security: SSH configuration, keys, fail2ban, system users/grants, check fixes and updates'
  }
}

/** 权限键的可见名称（目录回退表优先；未知码原样显示） */
export function permissionDisplayName(code: string): string {
  const known = PERMISSION_NAME_FALLBACK[code]
  return known !== undefined ? localizedText(known) : code
}

/** 角色错误码文案（页面专属处理；AUTH_021 带 userCount 用 roleInUseText） */
export const ROLE_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  AUTH_019: '角色不存在，请刷新后重试',
  AUTH_020: '内置角色不可修改或删除',
  AUTH_022: '角色名称已被使用',
  AUTH_023: '自定义角色已达上限（50）'
})

/** AUTH_021 data.userCount 收窄（缺失返回 null） */
export function extractRoleUserCount(v: unknown): number | null {
  if (typeof v === 'object' && v !== null && 'userCount' in v) {
    const n = (v as Record<string, unknown>).userCount
    if (typeof n === 'number' && Number.isFinite(n) && n >= 0) return n
  }
  return null
}

/** AUTH_021 文案：该角色仍被 {userCount} 个用户使用 */
export function roleInUseText(userCount: number | null): string {
  if (userCount === null) return t('该角色仍被用户使用，请先删除或调整这些用户')
  return t('该角色仍被 {userCount} 个用户使用，请先删除或调整这些用户', { userCount })
}
