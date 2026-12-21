/**
 * file-manager API 类型 —— 与 api-file-manager.md v1.2 4.1.1/4.1.4/4.2.4 对齐（唯一事实源）。
 * - file_entry 为文件系统实时投影（零持久化 I-07）：list 响应恒为当次读取快照（I-06 含隐藏条目）；
 * - 无分页（D-03 全量返回 + 服务端排序）；trash/list 无 generatedAt（api 4.1.4——页面不渲染投影时刻）；
 * - 冲突决策 onConflict（D-07）：ask=预检发现冲突返回 FILE_005 data.conflicts[] 零落盘；
 * - 回收站 entryType 为内联两值域 file/directory（api 4.1.1 CHECK，与 file_type 三值不同——symlink 删除归 file）；
 * - v1.2：trash/list +source/+sourceRef（来源标记 D-19）；FILE_016 仅进程内契约返回、前端无映射不虚构文案。
 */
import { t, translatedRecord } from '@/i18n'
import { formatBytes } from '@/utils/format'
import { QUOTA_STATUS } from './enums'
import type { ArchiveFormat, FileEntryType, QuotaAlertLevel, QuotaStatus } from './enums'

/** ---- 投影条目（entry/list items，api 4.2.1 字段清单） ---- */
export interface FileEntry {
  /** 条目名（不含路径） */
  name: string
  /** 受管根内绝对路径（单点寻址标识，D-01） */
  path: string
  entryType: FileEntryType
  /** 字节数（目录恒 0，api 4.2.1） */
  size: number
  /** 权限位八进制原值（如 `0644`；rwx 分组呈现归后续迭代，PageSpec 4.2 从简） */
  mode: string
  ownerUser: string
  ownerGroup: string
  /** 修改时间（ISO-8601 UTC） */
  mtime: string
}

/** GET /files/entry/list 响应 data（符号链接不展开目标、按链接自身呈现，api 4.2.4） */
export interface EntryListData {
  path: string
  items: FileEntry[]
  total: number
  generatedAt: string
}

/** ---- 路径边界（path-scope，⚠️A12） ---- */
export interface PathScopeData {
  rootPath: string
  excludedDirs: string[]
}

/** ---- 上传（D-04/D-10：直传 ≤5MiB / 分块三段式） ---- */
export interface UploadResultItem {
  name: string
  path: string
  status: 'ok' | 'skipped'
}

/** POST /files/entry/upload 响应 data */
export interface UploadData {
  results: UploadResultItem[]
  uploadedCount: number
}

/** POST /files/upload/chunk-init 响应 data */
export interface ChunkInitData {
  uploadId: string
}

/** POST /files/upload/chunk 响应 data（过程块进度） */
export interface ChunkProgressData {
  uploadId: string
  received: number
  total: number
}

/** POST /files/upload/chunk-complete 响应 data（合并落盘终值） */
export interface ChunkCompleteData {
  path: string
  size: number
}

/** GET /files/upload/chunk-status 响应 data（已收到的块序号，刷新后续传） */
export interface ChunkStatusData {
  uploadId: string
  fileName: string
  dir: string
  totalSize: number
  totalChunks: number
  /** 无块时为 [] */
  received: number[]
}

/** ---- 在线编辑（D-05） ---- */
export interface EntryContentData {
  path: string
  size: number
  mtime: string
  /** UTF-8 文本全量（≤1MiB，服务端探测通过才返回） */
  content: string
}

/** POST /files/entry/content-save 响应 data（新值供前端刷新；v1.4 versionId/versionRecorded additive） */
export interface ContentSaveData {
  path: string
  size: number
  mtime: string
  /** 本次留存写前内容的版本标识（未留存为 null；并行期旧后端缺省 undefined） */
  versionId?: number | null
  /** false=保存成功但未能生成历史版本（如实带出，不阻断保存，api D-22 ②） */
  versionRecorded?: boolean
}

/** ---- 整理动作 ---- */
export interface EntryCreateData {
  path: string
  entryType: FileEntryType
}

export interface EntryRenameData {
  /** 新路径 */
  path: string
}

export interface MoveResultItem {
  from: string
  to: string
}

export interface EntryMoveData {
  moved: MoveResultItem[]
  skippedCount: number
}

export interface EntryDeleteData {
  trashId: number
  trashName: string
}

/** ---- 元数据（D-06 不递归；v1.1 chmod 可选递归 D-17；响应含刷新值供行直更） ---- */
export interface EntryChmodData {
  path: string
  mode: string
  /** v1.1 additive：是否递归生效（非递归恒 false） */
  recursive: boolean
  /** v1.1 additive：生效条目数（递归时含目标自身；并行期旧后端缺省按 1 归一） */
  appliedCount: number
  /** v1.1 additive：跳过条目数（子树内符号链接，不改动） */
  skippedCount: number
  /** v1.1 additive：失败子项数（>0 时仍为 200+code=0，如实汇总） */
  failedCount: number
  /** v1.1 additive：失败明细（至多 CHMOD_FAILURES_LIST_MAX=20 条，failedCount 为总数） */
  failures: ChmodFailureItem[]
}

/** 递归 chmod 失败明细项（api D-17 ⑤：路径 + 原因） */
export interface ChmodFailureItem {
  path: string
  reason: string
}

/** 并行期归一：additive 字段缺省时按非递归成功形状补齐（不虚构计数） */
export function normalizeChmodData(d: EntryChmodData): EntryChmodData {
  return {
    path: d.path,
    mode: d.mode,
    recursive: d.recursive === true,
    appliedCount: typeof d.appliedCount === 'number' ? d.appliedCount : 1,
    skippedCount: typeof d.skippedCount === 'number' ? d.skippedCount : 0,
    failedCount: typeof d.failedCount === 'number' ? d.failedCount : 0,
    failures: Array.isArray(d.failures) ? d.failures : []
  }
}

/**
 * FILE_011（递归 chmod 清点超上限）兜底文案（PageSpec 4.4.4/第 1 节；data.reason 优先）。
 * 原导出字符串常量改为函数：文案须在调用期按当前语言求值（i18n 约定）。
 */
export function chmodRecursiveLimitText(): string {
  return t('目录内条目超过 50000 项，无法一次性应用，请分目录操作')
}

/**
 * chmod 成功结果反馈文案（PageSpec 4.4.4）：
 * 部分失败 → warning 汇总；递归全成功 → 「已应用到目录内全部内容：N 项」；非递归 → 「权限已修改」。
 */
export function chmodResultSummary(d: EntryChmodData): string {
  const data = normalizeChmodData(d)
  if (data.failedCount > 0) {
    return t('已生效 {applied} 项，跳过 {skipped} 项（符号链接），失败 {failed} 项', {
      applied: data.appliedCount,
      skipped: data.skippedCount,
      failed: data.failedCount
    })
  }
  if (data.recursive) {
    return t('已应用到目录内全部内容：{count} 项', { count: data.appliedCount })
  }
  return t('权限已修改')
}

/** 部分失败明细行（页面级 NAlert 呈现，至多 20 条：路径 + 原因） */
export function chmodFailureLines(failures: ChmodFailureItem[]): string[] {
  return failures.map((f) => t('{path}：{reason}', { path: f.path, reason: f.reason }))
}

export interface EntryChownData {
  path: string
  ownerUser: string
  ownerGroup: string
}

export interface SystemAccountItem {
  name: string
  uid: number
}

export interface SystemAccountGroup {
  name: string
  gid: number
}

/** GET /files/system-accounts/list 响应 data（D-14 实时读取；仅 name/uid、name/gid） */
export interface SystemAccountsData {
  users: SystemAccountItem[]
  groups: SystemAccountGroup[]
}

/** ---- 压缩/解压 ---- */
export interface EntryArchiveData {
  /** 产物路径（落当前浏览目录） */
  path: string
  size: number
  format: ArchiveFormat
}

export interface EntryUnarchiveData {
  extractedCount: number
  targetDir: string
}

/** ---- 回收站（trash_entry，api 4.1.1/4.1.4；v1.2 +source/+sourceRef 来源标记 D-19） ---- */
export interface TrashItem {
  /** trashId 寻址键（不渲染为可见列，PageSpec 4A.2） */
  id: number
  /** 原路径（还原目标） */
  originalPath: string
  /** 内联两值域（symlink 删除归 file） */
  entryType: TrashEntryType
  /** 删除入站时快照（目录为累计值，与 4.2 实时投影「目录恒 0」不同） */
  size: number
  /** 操作者快照（D-12） */
  operatorName: string
  deletedAt: string
  /** 来源编码（v1.2 additive，TRASH_ENTRY_SOURCES；回收站「来源」列） */
  source: string
  /** 来源补充标识（v1.2 additive，如站点主域名；后端可空 → null，PageSpec 4A.2） */
  sourceRef: string | null
}

/** 回收站来源编码 → 展示名（v1.2 D-19/PageSpec 第 3 节局部常量：说人话，不显示英文原值） */
export const TRASH_ENTRY_SOURCES: Readonly<Record<string, string>> = translatedRecord({
  file_manager: '文件管理',
  site_mgmt: '站点管理'
})

/**
 * 「来源」列文本（PageSpec 4A.2）：file_manager → 灰字「文件管理」；site_mgmt → 「站点管理」，
 * sourceRef 非空时追加「 · {sourceRef}」（如站点主域名）；未登记编码原样显示，不虚构名称；
 * 后端并行期字段缺失（undefined）时如实留空（additive 字段 null≠undefined 判空纪律）。
 */
export function trashSourceText(
  source: string | null | undefined,
  sourceRef: string | null | undefined
): string {
  const label =
    source !== null && source !== undefined
      ? (TRASH_ENTRY_SOURCES[source] ?? source)
      : ''
  const ref = sourceRef !== null && sourceRef !== undefined && sourceRef !== '' ? sourceRef : null
  return ref !== null ? `${label} · ${ref}` : label
}

export interface TrashListData {
  items: TrashItem[]
  total: number
  /** 孤儿对账剔除事实标注（后端 A-F11 增补，omitempty——非空时页面 NAlert 呈现，PRD N2） */
  warning?: string
}

export interface TrashRestoreData {
  id: number
  originalPath: string
  status: 'restored'
}

export interface TrashPurgeData {
  purgedCount: number
}

/** GET/POST 回收站自动清理设置（默认关，保留天数 1–90） */
export interface TrashCleanupData {
  enabled: boolean
  retainDays: number
}

/** ---- FILE_005 冲突载荷（D-07：ask 预检零落盘，携带决策重发） ----
 * api 逐场景形状：upload=[{name}]（4.2.4）、restore=[{path}]（4.1.4）、move/unarchive 为
 * data.conflicts[] 未逐字段声明——统一为可选双字段 + 展示器取 path ?? name（诚实承接，不虚构必填键）。 */
export interface ConflictEntry {
  name?: string
  path?: string
}

/** 冲突项展示文案（名称或路径，二者皆缺降级占位） */
export function conflictLabel(c: ConflictEntry): string {
  return c.path ?? c.name ?? t('未知条目')
}

/** ApiError.data（unknown）→ ConflictEntry[] 收窄 */
export function isConflictList(d: unknown): d is ConflictEntry[] {
  return (
    Array.isArray(d) &&
    d.every(
      (it) =>
        typeof it === 'object' &&
        it !== null &&
        (typeof (it as Record<string, unknown>).name === 'string' ||
          typeof (it as Record<string, unknown>).path === 'string')
    )
  )
}

/** ApiError.data → FILE_002 data.reason 收窄（PageSpec 第 1 节：越界原因两类之一） */
export function scopeReason(d: unknown): string | null {
  if (typeof d !== 'object' || d === null) return null
  const reason = (d as Record<string, unknown>).reason
  return typeof reason === 'string' ? reason : null
}

/** ApiError.data → FILE_013 data.reason 收窄（磁盘满/权限等如实呈现） */
export function fsReason(d: unknown): string | null {
  return scopeReason(d)
}

/** ---- 局部常量（PageSpec 第 3 节：非枚举池条目，前端 TS 常量） ---- */

/** 排序域（api 3.4 SORT_FIELDS/ORDERS：接口参数非业务枚举；默认 name/asc，D-03） */
export type EntrySortField = 'name' | 'size' | 'mtime'
export type EntrySortOrder = 'asc' | 'desc'

export const ENTRY_SORT_FIELD: Readonly<Record<EntrySortField, string>> = translatedRecord({
  name: '名称',
  size: '大小',
  mtime: '修改时间'
})

export const ENTRY_SORT_ORDER: Readonly<Record<EntrySortOrder, string>> = translatedRecord({
  asc: '升序',
  desc: '降序'
})

/** 冲突策略（api 3.4 ON_CONFLICT：ask 默认；还原仅 ask|overwrite，D-07） */
export type ConflictStrategy = 'ask' | 'overwrite' | 'skip'

export const CONFLICT_STRATEGY: Readonly<Record<ConflictStrategy, string>> = translatedRecord({
  ask: '逐项询问',
  overwrite: '覆盖',
  skip: '跳过'
})

/** 回收站条目类型（api 4.1.1 内联 CHECK 两值，与 file_type 值域不同） */
export type TrashEntryType = 'file' | 'directory'

export const TRASH_ENTRY_TYPE: Readonly<Record<TrashEntryType, string>> = translatedRecord({
  file: '文件',
  directory: '目录'
})

/** 新建类型（api 4.2.4 create req：type=file|directory 两值，无 symlink） */
export type CreateEntryType = 'file' | 'directory'

/** 上传阈值（api 3.4 业务常量 D-04：单请求直传上限=分块大小=5MiB，前端分支判定） */
export const DIRECT_UPLOAD_LIMIT = 5 * 1024 * 1024
export const UPLOAD_CHUNK_SIZE = 5 * 1024 * 1024

/**
 * FILE_001~015 错误文案（PageSpec 第 1 节错误处理，逐条对应 api 3.4）：
 * FILE_005（冲突决策 Modal）与 FILE_006（编辑页拒绝进入）为行为分支不经本表 toast；
 * FILE_002 页面横幅 / FILE_003 自动刷新 / FILE_004 warning 等在页面处理路径引用本表。
 */
export const FILE_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  FILE_001: '参数非法',
  FILE_002: '该路径不受管理（越界或命中排除目录）',
  FILE_003: '条目不存在（可能已被删除）',
  FILE_004: '目标已存在',
  FILE_005: '目标位置存在同名条目',
  FILE_006: '该文件为二进制或超过 1MiB，请下载后本地编辑',
  FILE_007: '参数非法',
  FILE_008: '参数非法',
  FILE_009: '压缩包包含越界条目（安全拦截），已整体取消解压',
  FILE_010: '参数非法',
  FILE_011: '超过单请求 5MiB 上限',
  FILE_012: '目标目录不存在',
  FILE_013: '文件系统错误',
  FILE_014: '回收站条目不存在或已处理',
  FILE_015: '参数非法',
  FILE_017: '目录超出打包下载上限',
  // v1.4（v0.8.1 B3，api-file-manager.md v1.3）
  FILE_018: '历史版本不存在或已被清理',
  FILE_019: '配额不存在或已被删除',
  FILE_020: '该目录已存在配额'
})

/** ---- v1.4（v0.8.1 B3）：目录内搜索与路径输入跳转（api-file-manager.md v1.3 D-21） ---- */

/** GET /files/entry/search 响应 data（items 按 path 升序；truncated=达上限停止） */
export interface EntrySearchData {
  /** 真实路径 */
  path: string
  q: string
  recursive: boolean
  items: FileEntry[]
  /** 命中结果数（items.length） */
  total: number
  truncated: boolean
  scannedCount: number
  generatedAt: string
}

export interface EntrySearchQuery {
  path: string
  q: string
  recursive?: boolean
}

/** GET /files/entry/resolve 响应 data（符号链接按解析后的真实目标类型） */
export interface EntryResolveData {
  requestedPath: string
  path: string
  entryType: 'file' | 'directory'
  name: string
  /** 文件时为所在目录真实路径；目录时为上一级真实路径（受管根为 null） */
  parentPath: string | null
}

/** 搜索上限常量（api 3.4 业务常量，仅文案引用，不参与计算） */
export const SEARCH_QUERY_MAX = 128
export const SEARCH_MAX_RESULTS = 500
export const SEARCH_MAX_SCANNED = 100000

/** 路径输入跳转前端校验：空串或非绝对路径（不以 / 开头）→ 内联提示，不发请求（PageSpec 4.7.2） */
export function resolvePathInputError(input: string): string | null {
  const trimmed = input.trim()
  if (trimmed === '' || !trimmed.startsWith('/')) {
    return t('请输入绝对路径（如 /www/example.com）')
  }
  return null
}

/** ApiError.data.fields[].message 第一条（AUTH_012 字段级兜底文案） */
export function firstFieldMessageOf(d: unknown): string | null {
  if (typeof d !== 'object' || d === null) return null
  const fields = (d as { fields?: unknown }).fields
  if (!Array.isArray(fields)) return null
  for (const f of fields) {
    if (typeof f !== 'object' || f === null) continue
    const msg = (f as { message?: unknown }).message
    if (typeof msg === 'string' && msg !== '') return msg
  }
  return null
}

/** 搜索结果条目所在目录（path 去掉最后一段；根目录返回 '/'） */
export function parentDirOf(filePath: string): string {
  const idx = filePath.lastIndexOf('/')
  if (idx <= 0) return '/'
  return filePath.slice(0, idx)
}

/** 搜索关键词规范化：去首尾空白；超长截断到 128 字符并标记 truncatedInput（AUTH_012 field=q 兜底） */
export function normalizeSearchQuery(raw: string): { q: string; tooLong: boolean } {
  const trimmed = raw.trim()
  if (trimmed.length <= SEARCH_QUERY_MAX) return { q: trimmed, tooLong: false }
  return { q: trimmed.slice(0, SEARCH_QUERY_MAX), tooLong: true }
}

/** ---- v1.4：文件版本历史（api-file-manager.md v1.3 4.4 / D-22） ---- */

export interface VersionItem {
  id: number
  size: number
  createdAt: string
  operatorName: string
}

/** 版本保留设置 + 当前全局占用（version/list retention 与 version/setting 同形） */
export interface VersionRetention {
  keepPerFile: number
  capacityBytes: number
  usedBytes: number
  versionCount: number
}

/** GET /files/version/list 响应 data */
export interface VersionListData {
  path: string
  items: VersionItem[]
  total: number
  retention: VersionRetention
}

/** GET /files/version/content 响应 data（binary=true 时 content 为空，不提供下载/导出） */
export interface VersionContentData {
  id: number
  path: string
  size: number
  createdAt: string
  operatorName: string
  content: string
  binary: boolean
}

/** POST /files/version/restore 响应 data（changed=false 时 previousVersionId=null） */
export interface VersionRestoreData {
  path: string
  restoredVersionId: number | null
  previousVersionId: number | null
  changed: boolean
  size?: number
  mtime?: string
}

/** GET /files/version/setting 响应 data（与 VersionRetention 同形） */
export type VersionSettingData = VersionRetention

/** POST /files/version/setting-save 响应 data */
export interface VersionSettingSaveResult extends VersionRetention {
  prunedCount: number
}

/** 版本常量（api 3.4：VERSION_KEEP_* / VERSION_CAPACITY_*） */
export const VERSION_KEEP_DEFAULT = 20
export const VERSION_KEEP_MIN = 1
export const VERSION_KEEP_MAX = 100
export const VERSION_CAPACITY_DEFAULT = 512 * 1024 * 1024
export const VERSION_CAPACITY_MIN = 64 * 1024 * 1024
export const VERSION_CAPACITY_MAX = 10 * 1024 * 1024 * 1024
export const MIB = 1024 * 1024

/** 版本设置保存 toast（prunedCount=0 时「版本设置已保存」） */
export function versionSettingSavedText(prunedCount: number): string {
  if (prunedCount > 0) {
    return t('版本设置已保存，已清理 {count} 个最旧版本', { count: prunedCount })
  }
  return t('版本设置已保存')
}

/** 恢复成功 toast（changed=true） */
export function versionRestoredText(data: VersionRestoreData): string {
  return t('已恢复到版本 #{restored}，原内容已保存为版本 #{previous}', {
    restored: data.restoredVersionId ?? '',
    previous: data.previousVersionId ?? ''
  })
}

/** ---- v1.4：磁盘配额（api-file-manager.md v1.3 4.5 / D-23 / D-24） ---- */

/** GET /files/quota/list 条目（status=null 表示尚未评估；usedPercent 由服务端计算） */
export interface QuotaItem {
  id: number
  path: string
  limitBytes: number
  warnPercent: number
  enabled: boolean
  status: QuotaStatus | null
  usedBytes: number | null
  fileCount: number | null
  dirCount: number | null
  usedPercent: number | null
  partial: boolean
  lastError: string | null
  lastEvaluatedAt: string | null
  createdAt: string
  updatedAt: string
}

export interface QuotaTotals {
  count: number
  exceededCount: number
  warningCount: number
  unavailableCount: number
  okCount: number
  pendingCount: number
}

/** GET /files/quota/list 响应 data */
export interface QuotaListData {
  items: QuotaItem[]
  totals: QuotaTotals
  generatedAt: string
}

/** GET /files/quota/usage 响应 data（即时统计，不落库不告警） */
export interface QuotaUsageData {
  path: string
  usedBytes: number
  fileCount: number
  dirCount: number
  partial: boolean
  error: string | null
  generatedAt: string
}

/** GET /files/quota/alert-list 条目 */
export interface QuotaAlertItem {
  id: number
  quotaId: number
  path: string
  level: QuotaAlertLevel
  usedBytes: number
  limitBytes: number
  usedPercent: number
  createdAt: string
}

export interface QuotaAlertListData {
  items: QuotaAlertItem[]
  total: number
  generatedAt: string
}

/** POST /files/quota/create req */
export interface QuotaCreateRequest {
  path: string
  limitBytes: number
  warnPercent?: number
  enabled?: boolean
}

/** POST /files/quota/update req（至少一项；path 不可改） */
export interface QuotaUpdateRequest {
  id: number
  limitBytes?: number
  warnPercent?: number
  enabled?: boolean
}

export interface QuotaDeleteResult {
  id: number
  deletedAlerts: number
}

/** POST /files/quota/refresh 响应 data */
export interface QuotaRefreshResult {
  item: QuotaItem
  alertsAdded: QuotaAlertItem[]
}

/** 配额常量（api 3.4：QUOTA_LIMIT_MIN/MAX、QUOTA_WARN_PERCENT_*、QUOTA_ALERT_*） */
export const QUOTA_LIMIT_MIN = 1024 * 1024
export const QUOTA_LIMIT_MAX = 10 * 1024 * 1024 * 1024 * 1024
export const QUOTA_LIMIT_MIN_MIB = 1
export const QUOTA_LIMIT_MAX_MIB = 10 * 1024 * 1024
export const QUOTA_LIMIT_DEFAULT_MIB = 1024
export const QUOTA_WARN_PERCENT_DEFAULT = 80
export const QUOTA_WARN_PERCENT_MIN = 1
export const QUOTA_WARN_PERCENT_MAX = 99
export const QUOTA_ALERT_KEEP = 200
export const QUOTA_ALERT_LIST_DEFAULT = 50
export const QUOTA_ALERT_LIST_MAX = 200

/** 配额状态展示名（status=null → 待统计；不虚构枚举值） */
export function quotaStatusText(status: QuotaStatus | null | undefined): string {
  if (status === null || status === undefined) return t('待统计')
  return QUOTA_STATUS[status]?.label ?? status
}

/** unavailable 原因中文映射（PageSpec 4.8.2：未知原因原样显示） */
export function quotaUnavailableReason(reason: string | null | undefined): string {
  switch (reason) {
    case 'not_found':
      return t('目录不存在')
    case 'not_directory':
      return t('已不是目录')
    case 'out_of_scope':
      return t('不在受管范围')
    case 'read_error':
      return t('读取失败')
    case 'timeout':
      return t('统计超时')
    default:
      return reason ?? ''
  }
}

/** 占用速查/预览文本（PageSpec 4.8.1 / 4.8.2） */
export function quotaUsageText(u: QuotaUsageData): string {
  const base = t('{path}：{used}，{files} 个文件 / {dirs} 个目录', {
    path: u.path,
    used: formatBytes(u.usedBytes),
    files: u.fileCount,
    dirs: u.dirCount
  })
  const suffix = u.partial ? t('（部分条目无法读取）') : ''
  if (u.error !== null && u.error !== '') {
    return `${base}${suffix}${t('；{reason}', { reason: u.error })}`
  }
  return `${base}${suffix}`
}

/** 容量上限（字节）→ 人类可读（MiB/GiB：整数不带小数，PageSpec 示例「= 1 GiB」「512 MiB」） */
export function formatCapacity(bytes: number): string {
  if (bytes >= 1024 ** 3) {
    const gib = bytes / 1024 ** 3
    return `${Number.isInteger(gib) ? gib : gib.toFixed(1)} GiB`
  }
  const mib = bytes / MIB
  return `${Number.isInteger(mib) ? mib : mib.toFixed(1)} MiB`
}

/** 启用状态文本（Tag） */
export function quotaEnabledText(enabled: boolean): string {
  return enabled ? t('启用') : t('停用')
}

/** 配额新建/编辑表单前端校验（服务端 AUTH_012 为权威；返回 null=通过） */
export function validateQuotaForm(input: {
  path?: string
  limitMiB: number | null
  warnPercent: number | null
  isCreate: boolean
}): { path: string | null; limitMiB: string | null; warnPercent: string | null } {
  let path: string | null = null
  if (input.isCreate) {
    const p = (input.path ?? '').trim()
    if (p === '' || !p.startsWith('/')) path = t('请输入绝对路径（如 /www/example.com）')
  }
  let limitMiB: string | null = null
  if (
    input.limitMiB === null ||
    !Number.isInteger(input.limitMiB) ||
    input.limitMiB < QUOTA_LIMIT_MIN_MIB ||
    input.limitMiB > QUOTA_LIMIT_MAX_MIB
  ) {
    limitMiB = t('容量上限须为 1~10 TiB 的整数（单位 MiB）')
  }
  let warnPercent: string | null = null
  if (
    input.warnPercent === null ||
    !Number.isInteger(input.warnPercent) ||
    input.warnPercent < QUOTA_WARN_PERCENT_MIN ||
    input.warnPercent > QUOTA_WARN_PERCENT_MAX
  ) {
    warnPercent = t('预警阈值须为 1~99 的整数')
  }
  return { path, limitMiB, warnPercent }
}

/** 版本设置表单前端校验（1~100 / 64MiB~10GiB；返回 null=通过） */
export function validateVersionSetting(input: {
  keepPerFile: number | null
  capacityMiB: number | null
}): { keepPerFile: string | null; capacityMiB: string | null } {
  let keepPerFile: string | null = null
  if (
    input.keepPerFile === null ||
    !Number.isInteger(input.keepPerFile) ||
    input.keepPerFile < VERSION_KEEP_MIN ||
    input.keepPerFile > VERSION_KEEP_MAX
  ) {
    keepPerFile = t('每文件保留版本数须为 1~100 的整数')
  }
  let capacityMiB: string | null = null
  if (
    input.capacityMiB === null ||
    !Number.isInteger(input.capacityMiB) ||
    input.capacityMiB < VERSION_CAPACITY_MIN / MIB ||
    input.capacityMiB > VERSION_CAPACITY_MAX / MIB
  ) {
    capacityMiB = t('全局容量上限须为 64~10240 MiB 的整数')
  }
  return { keepPerFile, capacityMiB }
}
