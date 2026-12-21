/**
 * PHP-FPM pool 管理纯函数（PageSpec site-mgmt v1.7 4.5.2；api v3.5 D-28）。
 * 表单默认值 / 预校验（池名、用户组、进程数组合、限额格式与 post_max_size≥upload_max_filesize）/
 * 详情回填 / 提交载荷 / 错误 data 收窄与文案——无 DOM 依赖，vitest 行为级覆盖。
 * 服务端 AUTH_012 字段级校验为权威，前端同口径预校验只是提前拦截。
 */
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import type {
  PhpPoolDetailData,
  PhpPoolItem,
  PhpPoolReference,
  PhpPoolSettings,
  PhpPoolWriteRequest
} from '@/types/site'
import { phpPoolReferenceLabel } from '@/types/site'

/** pool 名白名单（POOL_NAME_PATTERN）与保留名（www） */
export const PHP_POOL_NAME_RE = /^[a-z0-9][a-z0-9_-]{0,31}$/
export const PHP_POOL_RESERVED_NAMES: readonly string[] = ['www']
/** 进程数取值域（POOL_PM_COUNT_RANGE 1~10000） */
export const PHP_POOL_COUNT_MIN = 1
export const PHP_POOL_COUNT_MAX = 10000
/** 进程管理模式 */
export const PHP_POOL_PM_MODES = ['static', 'dynamic', 'ondemand'] as const
/** 限额字符串白名单（POOL_SIZE_VALUE_PATTERN：数字 + 可选 K/M/G；memory_limit 另接受 -1） */
export const PHP_POOL_SIZE_RE = /^[0-9]+[KMG]?$/
export const PHP_POOL_MAX_EXECUTION_MAX = 86400
/** 空闲超时时长（后端 poolIdleTimeoutPattern：^([0-9]+)(s|m|h)?$，值 >= 1s） */
export const PHP_POOL_IDLE_RE = /^[0-9]+[smh]?$/

export interface PhpPoolFormState {
  phpVersion: string
  name: string
  user: string
  group: string
  pm: 'static' | 'dynamic' | 'ondemand' | string
  pmMaxChildren: number | null
  pmStartServers: number | null
  pmMinSpare: number | null
  pmMaxSpare: number | null
  pmMaxRequests: number | null
  /** 时长串（如 10s / 2m；ondemand 必填） */
  pmProcessIdleTimeout: string
  uploadMaxFilesize: string
  postMaxSize: string
  memoryLimit: string
  maxExecutionTime: number | null
}

export interface PhpPoolFormErrors {
  name: string | null
  user: string | null
  group: string | null
  pm: string | null
  pmMaxChildren: string | null
  pmStartServers: string | null
  pmMinSpare: string | null
  pmMaxSpare: string | null
  pmMaxRequests: string | null
  pmProcessIdleTimeout: string | null
  uploadMaxFilesize: string | null
  postMaxSize: string | null
  memoryLimit: string | null
  maxExecutionTime: string | null
  values: string | null
}

/** 新建 pool 表单默认值（user/group www-data；dynamic 组合；限额 64M/64M/256M/30） */
export function emptyPhpPoolForm(phpVersion = ''): PhpPoolFormState {
  return {
    phpVersion,
    name: '',
    user: 'www-data',
    group: 'www-data',
    pm: 'dynamic',
    pmMaxChildren: 10,
    pmStartServers: 2,
    pmMinSpare: 1,
    pmMaxSpare: 3,
    pmMaxRequests: null,
    pmProcessIdleTimeout: '10s',
    uploadMaxFilesize: '64M',
    postMaxSize: '64M',
    memoryLimit: '256M',
    maxExecutionTime: 30
  }
}

export function emptyPhpPoolErrors(): PhpPoolFormErrors {
  return {
    name: null,
    user: null,
    group: null,
    pm: null,
    pmMaxChildren: null,
    pmStartServers: null,
    pmMinSpare: null,
    pmMaxSpare: null,
    pmMaxRequests: null,
    pmProcessIdleTimeout: null,
    uploadMaxFilesize: null,
    postMaxSize: null,
    memoryLimit: null,
    maxExecutionTime: null,
    values: null
  }
}

function numOrNull(raw: unknown): number | null {
  if (typeof raw === 'number' && Number.isFinite(raw)) return raw
  if (typeof raw === 'string' && raw.trim() !== '' && Number.isFinite(Number(raw))) {
    return Number(raw)
  }
  return null
}

function strOr(raw: unknown, fallback: string): string {
  return typeof raw === 'string' ? raw : fallback
}

/** pool 详情 → 表单回填 */
export function phpPoolFormFromDetail(detail: PhpPoolDetailData): PhpPoolFormState {
  const s: Partial<PhpPoolSettings> = detail.settings ?? {}
  return {
    phpVersion: detail.phpVersion ?? '',
    name: detail.pool,
    user: strOr(s.user, 'www-data'),
    group: strOr(s.group, 'www-data'),
    pm: strOr(s.pm, 'dynamic'),
    pmMaxChildren: numOrNull(s.pmMaxChildren),
    pmStartServers: numOrNull(s.pmStartServers),
    pmMinSpare: numOrNull(s.pmMinSpare),
    pmMaxSpare: numOrNull(s.pmMaxSpare),
    pmMaxRequests: numOrNull(s.pmMaxRequests),
    pmProcessIdleTimeout: strOr(s.pmProcessIdleTimeout, '10s'),
    uploadMaxFilesize: strOr(s.uploadMaxFilesize, '64M'),
    postMaxSize: strOr(s.postMaxSize, '64M'),
    memoryLimit: strOr(s.memoryLimit, '256M'),
    maxExecutionTime: numOrNull(s.maxExecutionTime) ?? 30
  }
}

/** pool 清单行 → 编辑表单回填（编辑入口无需再拉 detail：list 条目已含表单管理键解析值） */
export function phpPoolFormFromPool(pool: PhpPoolItem): PhpPoolFormState {
  const s: Partial<PhpPoolSettings> = {
    user: pool.user,
    group: pool.group,
    pm: pool.pm,
    pmMaxChildren: pool.pmMaxChildren,
    pmStartServers: pool.pmStartServers,
    pmMinSpare: pool.pmMinSpare,
    pmMaxSpare: pool.pmMaxSpare,
    pmMaxRequests: pool.pmMaxRequests,
    pmProcessIdleTimeout: strOr(pool.pmProcessIdleTimeout, '10s'),
    uploadMaxFilesize: pool.limits?.uploadMaxFilesize,
    postMaxSize: pool.limits?.postMaxSize,
    memoryLimit: pool.limits?.memoryLimit,
    maxExecutionTime: pool.limits?.maxExecutionTime
  }
  return {
    phpVersion: pool.phpVersion ?? '',
    name: pool.name,
    user: strOr(s.user, 'www-data'),
    group: strOr(s.group, 'www-data'),
    pm: strOr(s.pm, 'dynamic'),
    pmMaxChildren: numOrNull(s.pmMaxChildren),
    pmStartServers: numOrNull(s.pmStartServers),
    pmMinSpare: numOrNull(s.pmMinSpare),
    pmMaxSpare: numOrNull(s.pmMaxSpare),
    pmMaxRequests: numOrNull(s.pmMaxRequests),
    pmProcessIdleTimeout: strOr(s.pmProcessIdleTimeout, '10s'),
    uploadMaxFilesize: strOr(s.uploadMaxFilesize, '64M'),
    postMaxSize: strOr(s.postMaxSize, '64M'),
    memoryLimit: strOr(s.memoryLimit, '256M'),
    maxExecutionTime: numOrNull(s.maxExecutionTime) ?? 30
  }
}

/** PHP 限额字符串 → 字节数（K/M/G 1024 进制；-1 或不合法返回 null） */
export function parsePhpSize(raw: string): number | null {
  const s = raw.trim()
  if (s === '' || s === '-1') return null
  if (!PHP_POOL_SIZE_RE.test(s)) return null
  const unit = s.slice(-1)
  const factor = unit === 'G' ? 1024 ** 3 : unit === 'M' ? 1024 ** 2 : unit === 'K' ? 1024 : 1
  const num = unit === 'K' || unit === 'M' || unit === 'G' ? s.slice(0, -1) : s
  const n = Number(num)
  if (!Number.isFinite(n) || n < 0) return null
  return n * factor
}

function countError(value: number | null): string | null {
  if (value === null || !Number.isInteger(value) || value < PHP_POOL_COUNT_MIN || value > PHP_POOL_COUNT_MAX) {
    return t('进程数须为 {min}~{max} 的整数', { min: PHP_POOL_COUNT_MIN, max: PHP_POOL_COUNT_MAX })
  }
  return null
}

/** 池名预校验（新建查重由服务端 AUTH_012 field=name 兜底） */
export function validatePhpPoolName(name: string): string | null {
  const s = name.trim()
  if (s === '') return t('请填写 pool 名')
  if (PHP_POOL_RESERVED_NAMES.includes(s)) return t('pool 名 www 为保留名，请换一个')
  if (!PHP_POOL_NAME_RE.test(s)) {
    return t('pool 名须为小写字母、数字、下划线或连字符，以字母或数字开头，最长 32 个字符')
  }
  return null
}

/** 表单预校验（同 api AUTH_012 口径） */
export function validatePhpPoolForm(
  form: PhpPoolFormState,
  opts: { isCreate: boolean }
): PhpPoolFormErrors {
  const errors = emptyPhpPoolErrors()
  if (opts.isCreate) errors.name = validatePhpPoolName(form.name)
  if (form.user.trim() === '') errors.user = t('请填写运行用户')
  if (form.group.trim() === '') errors.group = t('请填写运行组')
  if (!(PHP_POOL_PM_MODES as readonly string[]).includes(form.pm)) {
    errors.pm = t('请选择进程管理模式')
  } else if (form.pm === 'static') {
    errors.pmMaxChildren = countError(form.pmMaxChildren)
  } else if (form.pm === 'dynamic') {
    errors.pmMaxChildren = countError(form.pmMaxChildren)
    errors.pmStartServers = countError(form.pmStartServers)
    errors.pmMinSpare = countError(form.pmMinSpare)
    errors.pmMaxSpare = countError(form.pmMaxSpare)
    if (
      errors.pmMaxChildren === null &&
      errors.pmStartServers === null &&
      errors.pmMinSpare === null &&
      errors.pmMaxSpare === null
    ) {
      const min = form.pmMinSpare as number
      const start = form.pmStartServers as number
      const maxSpare = form.pmMaxSpare as number
      const children = form.pmMaxChildren as number
      if (!(min <= start && start <= maxSpare && maxSpare <= children)) {
        errors.pmMinSpare = t('须满足 min_spare ≤ start ≤ max_spare ≤ max_children')
      }
    }
  } else if (form.pm === 'ondemand') {
    const idle = form.pmProcessIdleTimeout.trim()
    if (!PHP_POOL_IDLE_RE.test(idle) || Number(idle.match(/^[0-9]+/)?.[0] ?? '0') < 1) {
      errors.pmProcessIdleTimeout = t('空闲超时须为不小于 1s 的时长（如 10s）')
    }
  }
  if (form.pmMaxRequests !== null) {
    if (!Number.isInteger(form.pmMaxRequests) || form.pmMaxRequests < 0) {
      errors.pmMaxRequests = t('max_requests 须为不小于 0 的整数')
    }
  }
  for (const key of ['uploadMaxFilesize', 'postMaxSize', 'memoryLimit'] as const) {
    const raw = form[key].trim()
    const valid =
      key === 'memoryLimit' ? raw === '-1' || PHP_POOL_SIZE_RE.test(raw) : PHP_POOL_SIZE_RE.test(raw)
    if (!valid) {
      errors[key] = t('须为数字加可选单位 K/M/G（如 64M）；memory_limit 可填 -1')
    }
  }
  if (errors.uploadMaxFilesize === null && errors.postMaxSize === null) {
    const upload = parsePhpSize(form.uploadMaxFilesize)
    const post = parsePhpSize(form.postMaxSize)
    if (upload !== null && post !== null && post < upload) {
      errors.postMaxSize = t('post_max_size 不能小于 upload_max_filesize')
    }
  }
  if (form.maxExecutionTime !== null) {
    const v = form.maxExecutionTime
    if (!Number.isInteger(v) || v < 0 || v > PHP_POOL_MAX_EXECUTION_MAX) {
      errors.maxExecutionTime = t('最大执行时间须为 0~{max} 的整数秒', { max: PHP_POOL_MAX_EXECUTION_MAX })
    }
  } else {
    errors.maxExecutionTime = t('请填写最大执行时间')
  }
  return errors
}

export function hasPhpPoolFormErrors(errors: PhpPoolFormErrors): boolean {
  return Object.values(errors).some((v) => v !== null)
}

/** 表单是否有改动（编辑时至少改一项；服务端 AUTH_012 field=values 兜底） */
export function phpPoolFormChanged(initial: PhpPoolFormState, form: PhpPoolFormState): boolean {
  const keys: Array<keyof PhpPoolFormState> = [
    'user',
    'group',
    'pm',
    'pmMaxChildren',
    'pmStartServers',
    'pmMinSpare',
    'pmMaxSpare',
    'pmMaxRequests',
    'uploadMaxFilesize',
    'postMaxSize',
    'memoryLimit',
    'maxExecutionTime'
  ]
  // pmProcessIdleTimeout 为字符串：去首尾空白后比较
  if (initial.pmProcessIdleTimeout.trim() !== form.pmProcessIdleTimeout.trim()) return true
  return keys.some((k) => initial[k] !== form[k])
}

/** 表单 → 提交载荷（按 pm 只带适用的进程数键；用户/组去空白） */
export function phpPoolPayloadFromForm(form: PhpPoolFormState): PhpPoolWriteRequest {
  const payload: PhpPoolWriteRequest = {
    phpVersion: form.phpVersion,
    name: form.name.trim(),
    user: form.user.trim(),
    group: form.group.trim(),
    pm: form.pm,
    uploadMaxFilesize: form.uploadMaxFilesize.trim(),
    postMaxSize: form.postMaxSize.trim(),
    memoryLimit: form.memoryLimit.trim(),
    maxExecutionTime: form.maxExecutionTime ?? 30
  }
  if (form.pm === 'static' && form.pmMaxChildren !== null) {
    payload.pmMaxChildren = form.pmMaxChildren
  }
  if (form.pm === 'dynamic') {
    if (form.pmMaxChildren !== null) payload.pmMaxChildren = form.pmMaxChildren
    if (form.pmStartServers !== null) payload.pmStartServers = form.pmStartServers
    if (form.pmMinSpare !== null) payload.pmMinSpare = form.pmMinSpare
    if (form.pmMaxSpare !== null) payload.pmMaxSpare = form.pmMaxSpare
  }
  if (form.pm === 'ondemand' && form.pmProcessIdleTimeout.trim() !== '') {
    payload.pmProcessIdleTimeout = form.pmProcessIdleTimeout.trim()
  }
  if (form.pmMaxRequests !== null) payload.pmMaxRequests = form.pmMaxRequests
  return payload
}

/** 服务端 AUTH_012 字段名（点号形态）→ 前端表单字段键 */
const PHP_POOL_FIELD_ALIASES: Readonly<Record<string, string>> = {
  'pm.max_children': 'pmMaxChildren',
  'pm.start_servers': 'pmStartServers',
  'pm.min_spare_servers': 'pmMinSpare',
  'pm.max_spare_servers': 'pmMaxSpare',
  'pm.max_requests': 'pmMaxRequests',
  'pm.process_idle_timeout': 'pmProcessIdleTimeout'
}

/** AUTH_012 字段级错误映射（field → message；点号进程键归一为表单键） */
export function fieldErrorsOf(data: unknown): Record<string, string> {
  if (!Array.isArray(data)) return {}
  const out: Record<string, string> = {}
  for (const item of data) {
    if (typeof item !== 'object' || item === null) continue
    const o = item as Record<string, unknown>
    if (typeof o.field === 'string' && typeof o.message === 'string') {
      const key = PHP_POOL_FIELD_ALIASES[o.field] ?? o.field
      out[key] = o.message
    }
  }
  return out
}

/** SITE_022 data：引用站点/配置块文案清单（sites[] 或 references[]） */
export function poolInUseRefs(data: unknown): { sites: string[]; references: string[] } {
  if (typeof data !== 'object' || data === null) return { sites: [], references: [] }
  const o = data as Record<string, unknown>
  const sites = Array.isArray(o.sites)
    ? o.sites.filter((s): s is string => typeof s === 'string')
    : []
  const references = Array.isArray(o.references)
    ? o.references
        .filter((r): r is PhpPoolReference => typeof r === 'object' && r !== null)
        .map((r) => phpPoolReferenceLabel(r))
    : []
  return { sites, references }
}

export interface PoolConfigErrorView {
  errors: string[]
  diff: string
  reasonText: string
  reasonCode: string
}

/** SITE_023 data：检测输出 errors[] / diff / 未写入原因（pool_dir_missing 等） */
export function poolConfigErrorView(data: unknown): PoolConfigErrorView {
  if (typeof data !== 'object' || data === null) {
    return { errors: [], diff: '', reasonText: '', reasonCode: '' }
  }
  const o = data as Record<string, unknown>
  const errors = Array.isArray(o.errors)
    ? o.errors.filter((x): x is string => typeof x === 'string')
    : []
  const diff = typeof o.diff === 'string' ? o.diff : ''
  const reasonCode = typeof o.reason === 'string' ? o.reason : ''
  const reasonText =
    reasonCode === 'pool_dir_missing'
      ? t('目标 PHP 版本的 pool 目录不存在')
      : reasonCode === 'test_binary_missing'
        ? t('找不到该版本的 PHP-FPM 检测程序')
        : reasonCode === 'backup_failed'
          ? t('写前快照失败，未做修改')
          : reasonCode
  return { errors, diff, reasonText, reasonCode }
}

/** pool 列表按版本分组（版本升序、保留名 www 在前）——服务端已排好，前端按同口径稳健排序 */
export function sortPhpPools(pools: readonly PhpPoolItem[]): PhpPoolItem[] {
  return [...pools].sort((a, b) => {
    const va = a.phpVersion ?? ''
    const vb = b.phpVersion ?? ''
    if (va !== vb) return va.localeCompare(vb, undefined, { numeric: true })
    if (a.reserved !== b.reserved) return a.reserved ? -1 : 1
    return a.name.localeCompare(b.name)
  })
}

/** 新建/编辑 pool：服务端错误统一收窄（SITE_021 / SITE_022 / SITE_023 / SITE_024 / AUTH_012） */
export interface PhpPoolWriteError {
  kind: 'field' | 'in_use' | 'not_managed' | 'config_invalid' | 'reload_failed' | 'other'
  fieldErrors: Record<string, string>
  message: string
  configError?: PoolConfigErrorView
  inUse?: { sites: string[]; references: string[] }
}

export function classifyPhpPoolError(e: unknown): PhpPoolWriteError {
  if (!(e instanceof ApiError)) {
    return { kind: 'other', fieldErrors: {}, message: t('操作失败') }
  }
  if (e.is('AUTH_012')) {
    return {
      kind: 'field',
      fieldErrors: fieldErrorsOf(e.data),
      message: e.message
    }
  }
  if (e.is('SITE_021')) {
    return { kind: 'not_managed', fieldErrors: {}, message: t('该 pool 不是面板创建的，请在服务器上的配置文件中手动处理') }
  }
  if (e.is('SITE_022')) {
    return {
      kind: 'in_use',
      fieldErrors: {},
      message: t('该 pool 仍被站点使用，不能删除'),
      inUse: poolInUseRefs(e.data)
    }
  }
  if (e.is('SITE_023')) {
    return {
      kind: 'config_invalid',
      fieldErrors: {},
      message: t('pool 配置未能保存，已恢复为保存前的内容'),
      configError: poolConfigErrorView(e.data)
    }
  }
  if (e.is('SITE_024')) {
    const reason = (e.data as Record<string, unknown> | null)?.reason
    return {
      kind: 'reload_failed',
      fieldErrors: {},
      message:
        typeof reason === 'string' && reason !== ''
          ? t('配置已保存，但 PHP-FPM 服务未能重启：{reason}', { reason })
          : t('配置已保存，但 PHP-FPM 服务未能重启')
    }
  }
  if (e.is('SITE_025')) {
    return {
      kind: 'other',
      fieldErrors: {},
      message: t('该 PHP 版本未安装，请先到环境管理安装该版本')
    }
  }
  if (e.is('SITE_009')) {
    return { kind: 'other', fieldErrors: {}, message: t('该 PHP 版本下没有这个 pool') }
  }
  return { kind: 'other', fieldErrors: {}, message: e.message !== '' ? e.message : t('操作失败') }
}

/** 服务未运行追加提示（pool 保存/删除 成功但 serviceRestarted=false 时的警告 toast 文案） */
export function poolServiceNotRunningText(): string {
  return t('配置已保存；PHP-FPM 服务当前未运行，配置将在下次启动时生效')
}
