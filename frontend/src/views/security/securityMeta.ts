/**
 * server-security 展示、表单解析与预校验纯函数（PageSpec admin/readonly v1.0 第 3/4 节；api v1.0）。
 * 不依赖组件实例，全部可在 vitest 中直接断言。
 */
import type { SelectOption } from 'naive-ui'
import { t, translatedRecord } from '@/i18n'
import type { TagType } from '@/types/enums'
import {
  SECURITY_CHECK_FIX_RESULT,
  SECURITY_TASK_ACTION,
  SECURITY_TASK_STATUS,
  SSH_KEY_TYPE,
  SSH_PERMIT_ROOT_LOGIN,
  dictItem
} from '@/types/enums'
import type {
  JailParams,
  JailUpdateParams,
  SecurityCheckFixAction,
  SecurityCheckScanData,
  SecurityGroupItem,
  SecurityTaskAction,
  SecurityTaskStatus,
  SecurityUserFilter,
  SecurityUserItem,
  SshManagedItem,
  SshManagedKey,
  SshUpdateChanges
} from '@/types/security'

/** 空串 / null / undefined 统一呈现「—」（PageSpec 第 3 节度量与格式化） */
export function textOrDash(value: string | null | undefined): string {
  if (value === null || value === undefined || value === '') return '—'
  return value
}

/** 字节数格式化：B / KB / MB / GB（1024 进制，1 位小数；PageSpec 第 3 节） */
export function formatSize(bytes: number | null | undefined): string {
  if (bytes === null || bytes === undefined || !Number.isFinite(bytes) || bytes < 0) return '—'
  if (bytes < 1024) return `${bytes} B`
  const units = ['KB', 'MB', 'GB'] as const
  let value = bytes / 1024
  let idx = 0
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024
    idx += 1
  }
  return `${value.toFixed(1)} ${units[idx]}`
}

/* ---------------- SSH 受管 12 键 ---------------- */

/** 12 受管键固定展示顺序（api §3.4 SECURITY_SSH_MANAGED_KEYS） */
export const SSH_MANAGED_KEY_ORDER: readonly SshManagedKey[] = [
  'port',
  'permitRootLogin',
  'passwordAuthentication',
  'pubkeyAuthentication',
  'permitEmptyPasswords',
  'maxAuthTries',
  'maxSessions',
  'loginGraceTime',
  'clientAliveInterval',
  'clientAliveCountMax',
  'allowUsers',
  'denyUsers'
]

/** 12 受管键中文名（admin PageSpec §4.2.2 定稿；服务端 key 权威） */
export const SSH_MANAGED_KEY_LABEL: Readonly<Record<SshManagedKey, string>> = translatedRecord({
  port: 'SSH 端口',
  permitRootLogin: 'root 登录策略',
  passwordAuthentication: '密码登录',
  pubkeyAuthentication: '公钥登录',
  permitEmptyPasswords: '允许空口令',
  maxAuthTries: '最大认证尝试次数',
  maxSessions: '最大会话数',
  loginGraceTime: '登录宽限时间（秒）',
  clientAliveInterval: '客户端心跳间隔（秒）',
  clientAliveCountMax: '心跳最大次数',
  allowUsers: '允许用户白名单',
  denyUsers: '拒绝用户名单'
})

/** SSH 12 受管键默认回显示意串（api §3.4 SECURITY_SSH_DEFAULTS；接口未返回键时展示兜底） */
const SSH_KEY_DEFAULTS: Readonly<Record<SshManagedKey, string>> = {
  port: '22',
  permitRootLogin: 'prohibit-password',
  passwordAuthentication: 'yes',
  pubkeyAuthentication: 'yes',
  permitEmptyPasswords: 'no',
  maxAuthTries: '6',
  maxSessions: '10',
  loginGraceTime: '120',
  clientAliveInterval: '0',
  clientAliveCountMax: '3',
  allowUsers: '',
  denyUsers: ''
}

/** 把接口返回的 managedItems 按 12 键固定顺序补齐（缺失键按默认回显，source='default'） */
export function normalizeSshManagedItems(items: readonly SshManagedItem[]): SshManagedItem[] {
  const byKey = new Map<SshManagedKey, SshManagedItem>()
  for (const item of items) byKey.set(item.key, item)
  return SSH_MANAGED_KEY_ORDER.map((key) => {
    const hit = byKey.get(key)
    if (hit !== undefined) return hit
    return { key, effectiveValue: SSH_KEY_DEFAULTS[key], source: 'default' }
  })
}

/** 受管项查找（展示行用） */
export function sshManagedItem(
  items: readonly SshManagedItem[],
  key: SshManagedKey
): SshManagedItem {
  const hit = items.find((it) => it.key === key)
  if (hit !== undefined) return hit
  return { key, effectiveValue: SSH_KEY_DEFAULTS[key], source: 'default' }
}

export function isPermitRootLogin(v: string): v is keyof typeof SSH_PERMIT_ROOT_LOGIN {
  return v === 'yes' || v === 'no' || v === 'prohibit-password' || v === 'forced-commands-only'
}

function intFromValue(raw: string | undefined, fallback: number): number {
  if (raw === undefined || raw === '') return fallback
  const n = Number(raw)
  return Number.isFinite(n) && Number.isInteger(n) ? n : fallback
}

function boolFromValue(raw: string | undefined, fallback: boolean): boolean {
  if (raw === undefined || raw === '') return fallback
  return raw === 'yes'
}

function listFromValue(raw: string | undefined): string[] {
  if (raw === undefined || raw.trim() === '') return []
  return raw.split(/\s+/).filter((s) => s !== '')
}

/** 由 managedItems（生效值）解析出 admin 编辑表单初值（PageSpec §4.2.3 初始化口径） */
export function parseSshForm(items: readonly SshManagedItem[]): Required<SshUpdateChanges> {
  const norm = normalizeSshManagedItems(items)
  const raw = new Map<SshManagedKey, string>(norm.map((it) => [it.key, it.effectiveValue]))
  const rootRaw = raw.get('permitRootLogin') ?? 'prohibit-password'
  return {
    port: intFromValue(raw.get('port'), 22),
    permitRootLogin: isPermitRootLogin(rootRaw) ? rootRaw : 'no',
    passwordAuthentication: boolFromValue(raw.get('passwordAuthentication'), true),
    pubkeyAuthentication: boolFromValue(raw.get('pubkeyAuthentication'), true),
    permitEmptyPasswords: boolFromValue(raw.get('permitEmptyPasswords'), false),
    maxAuthTries: intFromValue(raw.get('maxAuthTries'), 6),
    maxSessions: intFromValue(raw.get('maxSessions'), 10),
    loginGraceTime: intFromValue(raw.get('loginGraceTime'), 120),
    clientAliveInterval: intFromValue(raw.get('clientAliveInterval'), 0),
    clientAliveCountMax: intFromValue(raw.get('clientAliveCountMax'), 3),
    allowUsers: listFromValue(raw.get('allowUsers')),
    denyUsers: listFromValue(raw.get('denyUsers'))
  }
}

function sameList(a: readonly string[], b: readonly string[]): boolean {
  if (a.length !== b.length) return false
  return a.every((v, i) => v === b[i])
}

/** 对比表单与初始生效值，仅返回发生变化的键（PageSpec §4.2.3 第 1 步；空对象 = 未修改） */
export function diffSshChanges(
  base: Required<SshUpdateChanges>,
  current: Required<SshUpdateChanges>
): SshUpdateChanges {
  const changes: SshUpdateChanges = {}
  if (current.port !== base.port) changes.port = current.port
  if (current.permitRootLogin !== base.permitRootLogin) changes.permitRootLogin = current.permitRootLogin
  if (current.passwordAuthentication !== base.passwordAuthentication) {
    changes.passwordAuthentication = current.passwordAuthentication
  }
  if (current.pubkeyAuthentication !== base.pubkeyAuthentication) {
    changes.pubkeyAuthentication = current.pubkeyAuthentication
  }
  if (current.permitEmptyPasswords !== base.permitEmptyPasswords) {
    changes.permitEmptyPasswords = current.permitEmptyPasswords
  }
  if (current.maxAuthTries !== base.maxAuthTries) changes.maxAuthTries = current.maxAuthTries
  if (current.maxSessions !== base.maxSessions) changes.maxSessions = current.maxSessions
  if (current.loginGraceTime !== base.loginGraceTime) changes.loginGraceTime = current.loginGraceTime
  if (current.clientAliveInterval !== base.clientAliveInterval) {
    changes.clientAliveInterval = current.clientAliveInterval
  }
  if (current.clientAliveCountMax !== base.clientAliveCountMax) {
    changes.clientAliveCountMax = current.clientAliveCountMax
  }
  if (!sameList(current.allowUsers, base.allowUsers)) changes.allowUsers = [...current.allowUsers]
  if (!sameList(current.denyUsers, base.denyUsers)) changes.denyUsers = [...current.denyUsers]
  return changes
}

/** 受管键表单预校验（仅体验优化；服务端权威）：返回 { 字段: 文案 } */
export function validateSshForm(form: Required<SshUpdateChanges>): Record<string, string> {
  const errors: Record<string, string> = {}
  if (!Number.isInteger(form.port) || form.port < 1 || form.port > 65535) {
    errors.port = t('端口须为 1–65535 的整数')
  }
  if (!isPermitRootLogin(form.permitRootLogin)) {
    errors.permitRootLogin = t('请选择有效的 root 登录策略')
  }
  if (!Number.isInteger(form.maxAuthTries) || form.maxAuthTries < 1 || form.maxAuthTries > 10) {
    errors.maxAuthTries = t('最大认证尝试次数须为 1–10 的整数')
  }
  if (!Number.isInteger(form.maxSessions) || form.maxSessions < 1 || form.maxSessions > 100) {
    errors.maxSessions = t('最大会话数须为 1–100 的整数')
  }
  if (!Number.isInteger(form.loginGraceTime) || form.loginGraceTime < 0 || form.loginGraceTime > 600) {
    errors.loginGraceTime = t('登录宽限时间须为 0–600 的整数')
  }
  if (
    !Number.isInteger(form.clientAliveInterval) ||
    form.clientAliveInterval < 0 ||
    form.clientAliveInterval > 3600
  ) {
    errors.clientAliveInterval = t('客户端心跳间隔须为 0–3600 的整数')
  }
  if (
    !Number.isInteger(form.clientAliveCountMax) ||
    form.clientAliveCountMax < 0 ||
    form.clientAliveCountMax > 100
  ) {
    errors.clientAliveCountMax = t('心跳最大次数须为 0–100 的整数')
  }
  const userPattern = /^[A-Za-z0-9_.@*?-]+$/
  for (const key of ['allowUsers', 'denyUsers'] as const) {
    const list = form[key]
    if (list.length > 64) {
      errors[key] = t('最多填写 64 项')
      continue
    }
    const bad = list.find((item) => item.length > 128 || !userPattern.test(item))
    if (bad !== undefined) {
      errors[key] = t('每一项须不超过 128 个字符，且只含字母、数字与 _ . @ * ? -')
    }
  }
  if (errors.allowUsers === undefined && errors.denyUsers === undefined) {
    const deny = new Set(form.denyUsers)
    const conflict = form.allowUsers.find((u) => deny.has(u))
    if (conflict !== undefined) {
      errors.allowUsers = t('允许与拒绝名单中同时出现 {user}，请移除其中一项', { user: conflict })
    }
  }
  return errors
}

/* ---------------- IP / CIDR 校验（jail ignoreip） ---------------- */

export function isValidIpv4(value: string): boolean {
  const parts = value.split('.')
  if (parts.length !== 4) return false
  for (const part of parts) {
    if (!/^(0|[1-9]\d{0,2})$/.test(part)) return false
    const n = Number(part)
    if (n < 0 || n > 255) return false
  }
  return true
}

export function isValidIpv6(value: string): boolean {
  if (value === '' || !value.includes(':') || value.includes('%')) return false
  if (value.includes(':::')) return false
  const first = value.indexOf('::')
  if (first !== -1 && value.indexOf('::', first + 2) !== -1) return false
  const isHexGroup = (x: string): boolean => /^[0-9A-Fa-f]{1,4}$/.test(x)
  if (first === -1) {
    const groups = value.split(':')
    return groups.length === 8 && groups.every(isHexGroup)
  }
  const leftRaw = value.slice(0, first)
  const rightRaw = value.slice(first + 2)
  const left = leftRaw === '' ? [] : leftRaw.split(':')
  const right = rightRaw === '' ? [] : rightRaw.split(':')
  if (left.length + right.length >= 8) return false
  return left.every(isHexGroup) && right.every(isHexGroup)
}

/** 单个 IPv4/IPv6 地址或 CIDR（拒绝主机名、通配、空白项） */
export function isValidIpOrCidr(value: string): boolean {
  const raw = value.trim()
  if (raw === '' || raw !== value) return false
  const slash = raw.indexOf('/')
  if (slash === -1) return raw.includes(':') ? isValidIpv6(raw) : isValidIpv4(raw)
  const addr = raw.slice(0, slash)
  const prefix = raw.slice(slash + 1)
  if (addr.includes(':')) {
    if (!/^\d{1,3}$/.test(prefix) || !isValidIpv6(addr)) return false
    return Number(prefix) >= 0 && Number(prefix) <= 128
  }
  if (!/^\d{1,2}$/.test(prefix) || !isValidIpv4(addr)) return false
  return Number(prefix) >= 0 && Number(prefix) <= 32
}

/* ---------------- fail2ban jail 5 参数 ---------------- */

/** 校验 sshd jail 参数表单：返回 { 字段: 文案 } */
export function validateJailForm(form: JailParams): Record<string, string> {
  const errors: Record<string, string> = {}
  if (!Number.isInteger(form.maxretry) || form.maxretry < 1 || form.maxretry > 20) {
    errors.maxretry = t('最大失败次数须为 1–20 的整数')
  }
  if (!Number.isInteger(form.findtime) || form.findtime < 60 || form.findtime > 31536000) {
    errors.findtime = t('统计窗口须为 60–31536000 秒的整数')
  }
  if (!Number.isInteger(form.bantime) || form.bantime < 60 || form.bantime > 31536000) {
    errors.bantime = t('封禁时长须为 60–31536000 秒的整数')
  }
  if (form.ignoreip.length > 64) {
    errors.ignoreip = t('最多填写 64 项')
  } else {
    const bad = form.ignoreip.find((item) => !isValidIpOrCidr(item))
    if (bad !== undefined) {
      errors.ignoreip = t('{value} 不是合法的 IPv4 / IPv6 地址或网段', { value: bad })
    }
  }
  return errors
}

/** 对比 jail 表单与当前生效参数，仅返回发生变化的键（空对象 = 未修改） */
export function diffJailParams(base: JailParams, form: JailParams): JailUpdateParams {
  const diff: JailUpdateParams = {}
  if (form.enabled !== base.enabled) diff.enabled = form.enabled
  if (form.maxretry !== base.maxretry) diff.maxretry = form.maxretry
  if (form.findtime !== base.findtime) diff.findtime = form.findtime
  if (form.bantime !== base.bantime) diff.bantime = form.bantime
  if (!sameList(form.ignoreip, base.ignoreip)) diff.ignoreip = [...form.ignoreip]
  return diff
}

/* ---------------- 用户 / 组 / sudo 输入校验 ---------------- */

const USERNAME_RE = /^[a-z_][a-z0-9_-]{0,31}$/
const GROUP_NAME_RE = /^[a-z_][a-z0-9_-]{0,31}$/
const PRINCIPAL_RE = /^[a-z][a-z0-9_-]{0,31}$/
const SUDO_COMMAND_RE = /^\/[A-Za-z0-9_./+@:=-]+$/

export function isValidUsername(v: string): boolean {
  return USERNAME_RE.test(v)
}

export function isValidGroupName(v: string): boolean {
  return GROUP_NAME_RE.test(v)
}

export function isValidPrincipal(v: string): boolean {
  return PRINCIPAL_RE.test(v)
}

export function isValidSudoCommand(v: string): boolean {
  return SUDO_COMMAND_RE.test(v)
}

/** 公钥粘贴框预校验：非空、≤4096 字符、单行（服务端仍权威 SEC_014） */
export function validatePublicKeyInput(publicKey: string): string | null {
  const raw = publicKey.trim()
  if (raw === '') return t('请粘贴公钥内容')
  if (publicKey.length > 4096 || raw.length > 4096) return t('公钥内容不能超过 4096 个字符')
  if (/[\r\n]/.test(raw)) return t('只支持单行公钥，请去掉换行')
  return null
}

/** 公钥添加的本地格式预检：类型必须在 ssh_key_type 白名单（仍以服务端 SEC_014 为准） */
export function publicKeyTypeWhitelist(): readonly string[] {
  return Object.keys(SSH_KEY_TYPE)
}

/** 重置密码本地校验（8–128 字符、非全空白、不含换行/NUL、两次一致；不提示密码内容） */
export function validatePasswordPair(
  newPassword: string,
  confirmPassword: string
): { newPassword?: string; confirmPassword?: string } {
  const errors: { newPassword?: string; confirmPassword?: string } = {}
  if (newPassword === '') {
    errors.newPassword = t('请输入新密码')
  } else if (newPassword.length < 8 || newPassword.length > 128) {
    errors.newPassword = t('密码长度须为 8–128 个字符')
  } else if (newPassword.trim() === '') {
    errors.newPassword = t('密码不能全部为空白字符')
  } else if (/[\r\n\0]/.test(newPassword)) {
    errors.newPassword = t('密码不能包含换行或控制字符')
  }
  if (confirmPassword === '') {
    errors.confirmPassword = t('请再次输入新密码')
  } else if (newPassword !== confirmPassword) {
    errors.confirmPassword = t('两次输入的密码不一致')
  }
  return errors
}

/* ---------------- 状态 / 类型 Tag 映射（PageSpec 第 3 节颜色方案） ---------------- */

export interface TagView {
  label: string
  tag: TagType
}

export function installedTag(installed: boolean): TagView {
  return installed
    ? { label: t('已安装'), tag: 'success' }
    : { label: t('未安装'), tag: 'warning' }
}

/** 服务运行态：active 运行中 / inactive 已停止 / failed 异常 / 其他原值 */
export function activeStateTag(activeState: string | null): TagView {
  if (activeState === 'active') return { label: t('运行中'), tag: 'success' }
  if (activeState === 'inactive') return { label: t('已停止'), tag: 'default' }
  if (activeState === 'failed') return { label: t('异常'), tag: 'error' }
  return { label: textOrDash(activeState), tag: 'default' }
}

/** 开机自启：enabled 已启用 / disabled 未启用 / 其他原值 */
export function enabledStateTag(enabledState: string | null): TagView {
  if (enabledState === 'enabled') return { label: t('已启用'), tag: 'success' }
  if (enabledState === 'disabled') return { label: t('未启用'), tag: 'default' }
  return { label: textOrDash(enabledState), tag: 'default' }
}

/** jail enabled 三态（null → —） */
export function jailEnabledTag(enabled: boolean | null): TagView | null {
  if (enabled === null) return null
  return enabled
    ? { label: t('已启用'), tag: 'success' }
    : { label: t('未启用'), tag: 'default' }
}

/** 用户类型 Tag（isProtected / isRegular / 其余系统账号） */
export function userTypeTag(user: Pick<SecurityUserItem, 'isProtected' | 'isRegular'>): TagView {
  if (user.isProtected) return { label: t('受保护'), tag: 'warning' }
  if (user.isRegular) return { label: t('普通登录用户'), tag: 'success' }
  return { label: t('系统账号'), tag: 'default' }
}

/**
 * 用户口令/状态 Tag 组（PageSpec §4.4.1 定稿）：
 * locked===null → 无 Tag（显示「—」）；否则按序空口令 / 已锁定 / 未设密码；都没有 → 正常
 */
export function userStatusTags(
  user: Pick<SecurityUserItem, 'locked' | 'passwordSet' | 'emptyPassword'>
): TagView[] {
  if (user.locked === null) return []
  const tags: TagView[] = []
  if (user.emptyPassword === true) tags.push({ label: t('空口令'), tag: 'error' })
  if (user.locked === true) tags.push({ label: t('已锁定'), tag: 'warning' })
  if (user.passwordSet === false) tags.push({ label: t('未设密码'), tag: 'warning' })
  if (tags.length === 0) tags.push({ label: t('正常', undefined, 'user-status'), tag: 'success' })
  return tags
}

/** 用户口令状态单值文案（详情 Drawer：null → 未知） */
export function boolStateText(v: boolean | null, yes: string, no: string, unknown: string): string {
  if (v === null) return unknown
  return v ? yes : no
}

export function groupTypeTag(isSystem: boolean): TagView {
  return isSystem
    ? { label: t('系统组'), tag: 'default' }
    : { label: t('非系统组'), tag: 'success' }
}

/** 巡检修复动作中文映射（5 项；null → '—'） */
const CHECK_FIX_ACTION_TEXT: Readonly<Record<SecurityCheckFixAction, string>> = translatedRecord({
  set_permit_root_login: '将 root 登录设为 prohibit-password',
  disable_password_auth: '关闭 SSH 密码登录',
  disable_empty_passwords: '禁止 SSH 空口令',
  enable_fail2ban_sshd_jail: '启用 fail2ban sshd jail',
  fix_authorized_keys_permission: '修正公钥目录与文件权限'
})

export function checkFixActionText(action: SecurityCheckFixAction | null): string {
  if (action === null) return '—'
  return CHECK_FIX_ACTION_TEXT[action]
}

/** 巡检项名称映射（优先服务端 scan.items[].name；找不到回退 id） */
export function checkItemName(scan: SecurityCheckScanData | null, id: string): string {
  const hit = scan?.items.find((it) => it.id === id)
  return hit !== undefined && hit.name !== '' ? hit.name : id
}

/* ---------------- 字典下拉选项（全部… 空值项） ---------------- */

function dictOptions<K extends string>(
  map: Record<K, { label: string }>,
  allLabel?: string
): SelectOption[] {
  const options: SelectOption[] = []
  if (allLabel !== undefined) {
    options.push({
      get label() {
        return t(allLabel)
      },
      value: ''
    })
  }
  for (const key of Object.keys(map) as K[]) {
    options.push({
      get label() {
        return map[key].label
      },
      value: key
    })
  }
  return options
}

export const taskActionOptions: SelectOption[] = dictOptions(SECURITY_TASK_ACTION, '全部动作')
export const taskStatusOptions: SelectOption[] = dictOptions(SECURITY_TASK_STATUS, '全部状态')

/** 用户状态筛选：全部 / 普通登录用户 / 系统账号 / 已锁定 */
export const userFilterOptions: SelectOption[] = [
  {
    get label() {
      return t('全部')
    },
    value: 'all'
  },
  {
    get label() {
      return t('普通登录用户')
    },
    value: 'regular'
  },
  {
    get label() {
      return t('系统账号')
    },
    value: 'system'
  },
  {
    get label() {
      return t('已锁定')
    },
    value: 'locked'
  }
]

/** 日志行数选项（50 / 100 / 200 行） */
export const logLinesOptions: SelectOption[] = [50, 100, 200].map((n) => ({
  get label() {
    return t('{n} 行', { n })
  },
  value: n
}))

/** 分页 pageSize 选项（10 / 20 / 50 / 100） */
export function pageSizeOptions(): { label: string; value: number }[] {
  return [10, 20, 50, 100].map((n) => ({ label: t('{n} 条 / 页', { n }), value: n }))
}

/** 用户筛选值 → query.filter（all 省略） */
export function userFilterQuery(filter: SecurityUserFilter): SecurityUserFilter | undefined {
  return filter === 'all' ? undefined : filter
}

/* ---------------- 错误 reason 文案映射 ---------------- */

const SSH_KEY_INVALID_REASON_TEXT: Readonly<Record<string, string>> = translatedRecord({
  invalid_format: '公钥格式无效',
  unsupported_type: '不支持该密钥类型',
  options_not_allowed: '公钥不支持 options 前缀',
  cert_not_allowed: '不支持证书类型公钥',
  too_long: '公钥内容过长'
})

export function sshKeyInvalidReasonText(reason: string | null): string {
  if (reason === null) return t('公钥格式无效')
  return SSH_KEY_INVALID_REASON_TEXT[reason] ?? t('公钥格式无效')
}

export function sshPortConflictText(reason: string | null): string {
  if (reason === 'panel_port') return t('该端口是面板监听端口，请换一个')
  if (reason === 'in_use') return t('该端口已被占用，请换一个')
  return t('该端口不可用，请换一个')
}

export function groupNotEmptyText(reason: string | null, fallback: string): string {
  if (reason === 'primary_group') return t('该组是用户的主组，无法移除或删除')
  if (reason === 'not_empty') return t('该组仍有成员，无法删除')
  return fallback
}

export function sudoFileNotManagedText(reason: string | null, fallback: string): string {
  if (reason === 'dir_unavailable') return t('/etc/sudoers.d 目录不可用')
  return fallback
}

export function sudoFixSkippedReasonText(reason: string): string {
  if (reason === 'symlink_or_invalid') return t('符号链接或非常规文件，未自动修正')
  return reason
}

/* ---------------- 下拉选项文本 ---------------- */

export function userOptionLabel(user: Pick<SecurityUserItem, 'username' | 'uid'>): string {
  return t('{name}（UID {uid}）', { name: user.username, uid: user.uid })
}

export function groupOptionLabel(group: Pick<SecurityGroupItem, 'name' | 'gid'>): string {
  return t('{name}（GID {gid}）', { name: group.name, gid: group.gid })
}

/** 任务动作/状态筛选值 → query（空串 = 全部省略） */
export function taskActionQuery(v: string): SecurityTaskAction | undefined {
  return v === '' ? undefined : (v as SecurityTaskAction)
}

export function taskStatusQuery(v: string): SecurityTaskStatus | undefined {
  return v === '' ? undefined : (v as SecurityTaskStatus)
}

/** 任务状态字典项（label + tag） */
export function taskStatusView(status: SecurityTaskStatus): TagView {
  const item = dictItem(SECURITY_TASK_STATUS, status)
  return { label: item.label, tag: item.tag }
}

export function taskActionView(action: SecurityTaskAction): TagView {
  const item = dictItem(SECURITY_TASK_ACTION, action)
  return { label: item.label, tag: item.tag }
}

export function checkFixResultView(result: keyof typeof SECURITY_CHECK_FIX_RESULT): TagView {
  const item = SECURITY_CHECK_FIX_RESULT[result]
  return { label: item.label, tag: item.tag }
}
