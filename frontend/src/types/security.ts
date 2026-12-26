/**
 * server-security API 类型与错误呈现助手 —— 与 server-security-api.md v1.0 / server-security-frontend-contract.md §4
 * 逐字段对齐（唯一事实源）。
 *
 * 约定：
 * - 接口 41 个（读 15 GET：admin+readonly `security.view`；写 26 POST：admin `security.manage` + CSRF）；
 *   页面不直接 fetch，统一经 api/security.ts 调 request（http.ts）。
 * - 可空字段逐形状显式 `| null`（JSON null ≠ TS undefined，D-02/D-20）。
 * - 敏感数据零字段：口令哈希、私钥、公钥 base64 原文、密码明文均不在 DTO 中出现（I-02）。
 * - SEC_001~044 错误呈现与 `data` 载荷收窄集中在 securityErrorView（纯函数，页面统一错误入口使用）。
 */
import { t, translatedRecord } from '@/i18n'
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

// 类型在下方 DTO 中被使用，同时统一经文件末尾再导出给页面
export type {
  PackageManagerFamily,
  SecurityCheckFixResult,
  SecurityCheckStatus,
  SecurityTaskAction,
  SecurityTaskPackageResultValue,
  SecurityTaskStatus,
  SshKeyType,
  SshPermitRootLogin
}

/** 任务轮询间隔（PageSpec D4-4 / frontend-contract §1.8：2000 ms） */
export const SECURITY_POLL_INTERVAL_MS = 2000
/** 连续网络类失败上限（达到后暂停轮询并可重试） */
export const SECURITY_POLL_MAX_FAILURES = 3
/** 列表分页默认 / 上限（api §3.4 业务常量） */
export const SECURITY_PAGE_SIZE_DEFAULT = 20
export const SECURITY_PAGE_SIZE_MAX = 100
export const SECURITY_PAGE_SIZE_OPTIONS = [10, 20, 50, 100] as const
/** 日志尾部行数默认与可选项（D-09 / PageSpec 4.3.5） */
export const SECURITY_LOG_LINES_DEFAULT = 200
export const SECURITY_LOG_LINES_OPTIONS = [50, 100, 200] as const
/** 公钥粘贴上限（D-08：≤ 4 KiB，按字符计 ≤4096） */
export const SECURITY_PUBLIC_KEY_MAX_CHARS = 4096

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

/** 强确认弹层勾选结果（确认重试时追加到请求体） */
export interface SecurityConfirmFlags {
  acknowledgeNoKeys?: boolean
  confirmRemoveHome?: boolean
}

export interface SecurityRisk {
  code: string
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

/* ------------------------------------------------------------------ */
/* 错误码默认文案（PageSpec 第 1.1 错误处理总表；服务端 message 优先）      */
/* ------------------------------------------------------------------ */

/** SEC_001~SEC_044 默认人读文案（与 PageSpec 1.1 错误处理总表语义一致；服务端 message 存在时以服务端为准） */
export const SECURITY_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  SEC_001: '参数不合法',
  SEC_002: '当前环境不支持该功能（仅支持 Linux + systemd）',
  SEC_003: '有同类操作正在进行，请稍后重试',
  SEC_004: '该操作风险较高，请确认后再提交',
  SEC_005: '改前备份失败，操作没有执行',
  SEC_006: '读取或写入系统配置文件失败',
  SEC_007: '配置校验失败，已自动回滚',
  SEC_008: '服务重载失败，已自动回滚',
  SEC_009: '配置未生效，已自动回滚',
  SEC_010: '自动回滚失败，请立即在服务器本地人工核查',
  SEC_011: '不能同时关闭密码登录与公钥登录，否则将无法远程登录',
  SEC_012: 'SSH 端口被占用或与面板端口冲突',
  SEC_013: '未检测到 sshd 服务',
  SEC_014: '公钥格式无效',
  SEC_015: '该公钥已存在',
  SEC_016: '公钥不存在',
  SEC_017: '公钥路径异常',
  SEC_018: 'fail2ban 未安装',
  SEC_019: 'fail2ban 服务未运行',
  SEC_020: 'fail2ban 命令执行失败',
  SEC_021: '该 IP 不在封禁列表',
  SEC_022: 'fail2ban 服务操作失败',
  SEC_023: '用户不存在',
  SEC_024: '该账号受保护，不可操作',
  SEC_025: '用户名已存在',
  SEC_026: '该 shell 不在 /etc/shells 中，请更换',
  SEC_027: '用户组不存在',
  SEC_028: '系统用户组受保护',
  SEC_029: '用户组已存在或与现有用户同名冲突',
  SEC_030: '用户组非空或为某用户的主组',
  SEC_031: '系统账号或用户组命令执行失败',
  SEC_032: '该 sudoers 文件非面板管理，不可修改',
  SEC_033: 'sudoers 文件不存在',
  SEC_034: '授权主体不存在或名称不合法',
  SEC_035: '所选巡检项当前不可修复',
  SEC_036: '系统包通道不可用',
  SEC_037: '软件包查询失败',
  SEC_038: '刷新软件源索引失败',
  SEC_039: '当前没有可安装的安全更新',
  SEC_040: '请求的包名不合法或不在当前安全更新列表',
  SEC_041: '已有安全任务正在执行',
  SEC_042: '安全任务不存在',
  SEC_043: 'fail2ban 安装失败',
  SEC_044: '安全更新安装失败'
})

/** 错误码默认文案（未收录返回 null） */
export function securityErrorText(code: string): string | null {
  return SECURITY_ERROR_TEXT[code] ?? null
}

/** 由 http.ts 全局拦截器统一提示/跳转的码（页面不重复 toast，仅复位 loading / 关闭弹层） */
const GLOBALLY_HANDLED_CODES: ReadonlySet<string> = new Set([
  'AUTH_001',
  'AUTH_002',
  'AUTH_003',
  'AUTH_008',
  'AUTH_009',
  'AUTH_010',
  'AUTH_014',
  'RATE_LIMITED',
  'NETWORK_ERROR',
  'BAD_RESPONSE',
  'NOT_FOUND'
])

export function isGloballyHandledCode(code: string): boolean {
  return GLOBALLY_HANDLED_CODES.has(code)
}

/** SEC_* 业务码（页面错误入口接管范围） */
export function isSecurityCode(code: string): boolean {
  return code.startsWith('SEC_')
}

/** 已自动回滚类错误（SEC_007/008/009）与回滚失败（SEC_010） */
export function isRollbackCode(code: string): boolean {
  return code === 'SEC_007' || code === 'SEC_008' || code === 'SEC_009' || code === 'SEC_010'
}

/** SEC_004 data 载荷收窄（非 SEC_004 或载荷缺失返回 null） */
export function securityRisksOf(data: unknown): SecurityRisksData | null {
  if (!isRecord(data)) return null
  const rawRisks = data.risks
  const risks: SecurityRisk[] = []
  if (Array.isArray(rawRisks)) {
    for (const item of rawRisks) {
      if (isRecord(item) && typeof item.code === 'string' && typeof item.message === 'string') {
        risks.push({ code: item.code, message: item.message })
      }
    }
  }
  return {
    risks,
    ...(data.needNoKeysAck === true ? { needNoKeysAck: true } : {}),
    ...(data.needRemoveHomeConfirm === true ? { needRemoveHomeConfirm: true } : {})
  }
}

function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null
}

function strOf(rec: Record<string, unknown> | null, key: string): string | null {
  if (rec === null) return null
  const v = rec[key]
  return typeof v === 'string' && v !== '' ? v : null
}

function numOf(rec: Record<string, unknown> | null, key: string): number | null {
  if (rec === null) return null
  const v = rec[key]
  return typeof v === 'number' && Number.isFinite(v) ? v : null
}

/** 页面错误视图：从 ApiError（duck-typed，避免 types 依赖 api 层）收窄出分流所需的全部字段 */
export interface SecurityErrorView {
  code: string
  message: string
  /** 原始 data（缺失/null 时为 null） */
  data: Record<string, unknown> | null
  risks: SecurityRisk[]
  needNoKeysAck: boolean
  needRemoveHomeConfirm: boolean
  fields: SecurityFieldError[]
  reason: string | null
  detail: string | null
  target: string | null
  invalid: string[]
  checkItems: { id: string; reason: string }[]
  ip: string | null
  taskId: number | null
  fingerprint: string | null
  scope: string | null
  action: string | null
  user: string | null
  group: string | null
  command: string | null
}

/** 页面统一错误入口的纯函数视图（FE-SEC-13）：任意异常 → 规范化错误视图 */
export function securityErrorView(e: unknown): SecurityErrorView {
  const rec = isRecord(e) ? e : null
  const code =
    rec !== null && typeof rec.code === 'string' && rec.code !== '' ? rec.code : 'NETWORK_ERROR'
  const rawMessage = rec !== null && typeof rec.message === 'string' ? rec.message : ''
  const message =
    rawMessage !== ''
      ? rawMessage
      : (securityErrorText(code) ?? t('操作没有完成，请检查网络后重试'))
  const data = rec !== null && isRecord(rec.data) ? rec.data : null

  const risks: SecurityRisk[] = []
  if (data !== null && Array.isArray(data.risks)) {
    for (const item of data.risks) {
      if (isRecord(item) && typeof item.code === 'string' && typeof item.message === 'string') {
        risks.push({ code: item.code, message: item.message })
      }
    }
  }
  const fields: SecurityFieldError[] = []
  if (data !== null && Array.isArray(data.fields)) {
    for (const item of data.fields) {
      if (isRecord(item) && typeof item.field === 'string' && typeof item.message === 'string') {
        fields.push({ field: item.field, message: item.message })
      }
    }
  }
  const invalid: string[] = []
  if (data !== null && Array.isArray(data.invalid)) {
    for (const v of data.invalid) {
      if (typeof v === 'string') invalid.push(v)
    }
  }
  const checkItems: { id: string; reason: string }[] = []
  if (data !== null && Array.isArray(data.items)) {
    for (const item of data.items) {
      if (isRecord(item) && typeof item.id === 'string') {
        checkItems.push({
          id: item.id,
          reason: typeof item.reason === 'string' ? item.reason : ''
        })
      }
    }
  }

  return {
    code,
    message,
    data,
    risks,
    needNoKeysAck: data !== null && data.needNoKeysAck === true,
    needRemoveHomeConfirm: data !== null && data.needRemoveHomeConfirm === true,
    fields,
    reason: strOf(data, 'reason'),
    detail: strOf(data, 'detail'),
    target: strOf(data, 'target'),
    invalid,
    checkItems,
    ip: strOf(data, 'ip'),
    taskId: numOf(data, 'taskId'),
    fingerprint: strOf(data, 'fingerprint'),
    scope: strOf(data, 'scope'),
    action: strOf(data, 'action'),
    user: strOf(data, 'user'),
    group: strOf(data, 'group') ?? strOf(data, 'groupName'),
    command: strOf(data, 'command')
  }
}

/** 任务是否在途（pending / running） */
export function isSecurityTaskInFlight(status: SecurityTaskStatus): boolean {
  return status === 'pending' || status === 'running'
}

/** 任务终态（succeeded / failed） */
export function isSecurityTaskTerminal(status: SecurityTaskStatus): boolean {
  return status === 'succeeded' || status === 'failed'
}

/** 复用既有 PackageManagerFamily 展示标签（APT / DNF / YUM；语言无关，PageSpec 第 3 节） */
export const SECURITY_PACKAGE_MANAGER_LABEL: Readonly<Record<PackageManagerFamily, string>> = {
  apt: 'APT',
  dnf: 'DNF',
  yum: 'YUM'
}

/** 字典再导出：页面从单一来源取枚举类型与字典（类型再导出在上方 import 之后） */
export {
  SECURITY_CHECK_FIX_RESULT,
  SECURITY_CHECK_STATUS,
  SECURITY_TASK_ACTION,
  SECURITY_TASK_PACKAGE_RESULT,
  SECURITY_TASK_STATUS,
  SSH_KEY_TYPE,
  SSH_PERMIT_ROOT_LOGIN,
  dictItem
} from './enums'
