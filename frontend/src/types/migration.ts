/**
 * migration API 类型与呈现助手 —— 与 api-migration.md v1.0 §3.5 逐字段对齐（唯一事实源）。
 *
 * 约定：
 * - 接口 13 个（读 7 + 写 6）；7 个读接口 admin + readonly 均可调（migration.view），6 个写接口
 *   admin 专属（migration.manage）；页面不直接 fetch，统一经 api/migration.ts 调 request（http.ts）。
 * - 可空字段逐形状显式 `| null`（JSON null ≠ TS undefined，api 3.1 DTO 可空纪律）。
 * - DTO 无凭据字段（I-06 / I-14）：cert 仅 keyPathPresent 存在性、db_instance 仅 users 用户名与
 *   credentialReady、providerRef 为登记标识快照；本文件不定义任何密码/私钥/宝塔凭据字段。
 * - 迁移项 kind / failedStage / 切换步骤 / 清理 finding kind / protected kind 等为非字典取值集合
 *   （编译期常量，PageSpec 第 3 节）——中文名由本文件常量映射，未知值原样显示。
 * - 本模块无独立表单路由（6 个即时动作弹层）与独立详情路由（2 个 Drawer + 页内预检区块）。
 */
import { t, translatedRecord } from '@/i18n'
import type {
  DictItem,
  EnvType,
  MigrationCleanupKind,
  MigrationItemCategory,
  MigrationItemFeasibility,
  MigrationItemResult,
  MigrationSourceState,
  MigrationSwitchConclusion,
  MigrationTaskAction,
  MigrationTaskStatus
} from './enums'
import {
  CONTAINER_STATUS,
  DB_CONN_MODE,
  DB_ENGINE,
  ENV_TYPE,
  FIREWALL_BACKEND,
  MIGRATION_CLEANUP_KIND,
  MIGRATION_ITEM_CATEGORY,
  MIGRATION_ITEM_FEASIBILITY,
  MIGRATION_ITEM_RESULT,
  MIGRATION_SOURCE_STATE,
  MIGRATION_SWITCH_CONCLUSION,
  MIGRATION_TASK_ACTION,
  MIGRATION_TASK_STATUS,
  dictItem
} from './enums'
import { formatBytes, formatDateTime } from '@/utils/format'

/** 迁移任务发起来源（编译期常量，非枚举池：web=面板 / cli=命令行） */
export type MigrationTaskSource = 'web' | 'cli'

/* ------------------------------------------------------------------ */
/* §3.5 TS 类型（逐字段对齐 api-migration.md v1.0 §3.5）              */
/* ------------------------------------------------------------------ */

export interface MigrationItem {
  itemId: string
  category: MigrationItemCategory
  kind: string
  name: string
  sourcePath: string | null
  version: string | null
  summary: string
  feasibility: MigrationItemFeasibility
  risk: string | null
  reason: string | null
  guidance: string | null
  processed: boolean
  suggestedOrder: number
  credentialReady: boolean | null
  detail: Record<string, unknown>
}

export interface MigrationPreviewListQuery {
  category?: MigrationItemCategory
  feasibility?: MigrationItemFeasibility
  processed?: boolean
}

export interface MigrationSourceInfo {
  panelPath: string
  panelVersion: string | null
  panelRunning: boolean | null
  metadataRead: boolean
  metadataNote: string | null
}

export interface MigrationPreviewSummary {
  total: number
  migratable: number
  manual: number
  unmigratable: number
  processed: number
}

export interface MigrationSnapshotInfo {
  count: number
  keep: number
  pruneNeeded: boolean
}

export interface MigrationPreviewListData {
  sourceState: MigrationSourceState
  source: MigrationSourceInfo
  summary: MigrationPreviewSummary
  items: MigrationItem[]
  snapshots: MigrationSnapshotInfo
  runningTaskId: number | null
  scannedAt: string
}

export interface MigrationPreviewDetailData {
  item: MigrationItem
  runningTaskId: number | null
  scannedAt: string
}

export interface MigrationTaskItem {
  itemId: string | null
  category: MigrationItemCategory | null
  kind: string | null
  name: string
  sourcePath: string | null
  service: EnvType | null
  fromVersion: string | null
  targetVersion: string | null
  detail: string | null
}

export interface MigrationTaskItemResult {
  itemId: string | null
  step: string | null
  category: MigrationItemCategory | null
  kind: string | null
  name: string
  result: MigrationItemResult
  reason: string | null
  providerRef: string | null
  rollbackResult: MigrationItemResult | null
}

export interface MigrationTaskSnapshot {
  dir: string
  createdAt: string
  totalBytes: number
  fileCount: number
}

export interface MigrationCleanupManifestEntry {
  itemId: string
  kind: MigrationCleanupKind
  name: string
  originalPath: string
  quarantinePath: string
  sizeBytes: number
  sha256: string
  movedAt: string
  serviceActiveBefore: boolean | null
  autostartEnabledBefore: boolean | null
}

export interface MigrationCleanupManifest {
  quarantineDir: string
  entries: MigrationCleanupManifestEntry[]
  cleanedAt: string
  operator: string
}

export interface MigrationTaskSummary {
  id: number
  action: MigrationTaskAction
  status: MigrationTaskStatus
  source: MigrationTaskSource
  requestedBy: string
  createdAt: string
  startedAt: string | null
  finishedAt: string | null
  itemCount: number
  succeededCount: number
  failedCount: number
  skippedCount: number
  manualCount: number
  relatedTaskId: number | null
  targetService: EnvType | null
  error: string | null
  followUpTaskId: number | null
  followUpDone: boolean
  rollbackable: boolean
}

export interface MigrationTaskDetail extends MigrationTaskSummary {
  failedStage: string | null
  outputTail: string
  items: MigrationTaskItem[]
  itemResults: MigrationTaskItemResult[]
  snapshot: MigrationTaskSnapshot | null
  cleanupManifest: MigrationCleanupManifest | null
}

export interface MigrationTaskListQuery {
  action?: MigrationTaskAction
  status?: MigrationTaskStatus
  page?: number
  pageSize?: number
}

export interface MigrationTaskListData {
  items: MigrationTaskSummary[]
  total: number
  page: number
  pageSize: number
  inFlightTaskId: number | null
  generatedAt: string
}

export interface MigrationSwitchCandidate {
  service: EnvType
  displayName: string
  engine: string | null
  version: string | null
  running: boolean | null
  installRoot: string | null
  supported: boolean
  unsupportedReason: string | null
}

export interface MigrationSwitchListData {
  items: MigrationSwitchCandidate[]
  generatedAt: string
}

export interface MigrationSwitchStep {
  step: string
  title: string
  description: string
  impact: string
  verifyPoint: string
  reversible: boolean
}

export interface MigrationSwitchPlan {
  steps: MigrationSwitchStep[]
  backupRequired: boolean
  downtimeHint: string
  rollbackPlan: string
}

export interface MigrationSwitchPreviewData {
  service: EnvType
  conclusion: MigrationSwitchConclusion
  reasons: string[]
  currentVersion: string | null
  targetVersion: string | null
  supportedPlatform: boolean
  plan: MigrationSwitchPlan | null
  generatedAt: string
}

export interface MigrationCleanupItem {
  itemId: string
  kind: MigrationCleanupKind
  name: string
  path: string | null
  service: string | null
  sizeBytes: number | null
  description: string
  cleanable: boolean
  blockReason: string | null
}

export interface MigrationCleanupFinding {
  kind: string
  name: string
  reason: string
}

export interface MigrationProtectedItem {
  kind: string
  path: string
  reason: string
}

export interface MigrationCleanupPreviewData {
  items: MigrationCleanupItem[]
  protectedItems: MigrationProtectedItem[]
  dependencyCheck: { blocked: boolean; findings: MigrationCleanupFinding[] }
  defaultKeep: true
  confirmPhrase: string
  quarantineAvailable: boolean
  quarantineReason: string | null
  scannedAt: string
}

export interface MigrationTaskCreated {
  taskId: number
  status: 'pending'
}

export interface MigrationFollowUpCreated {
  taskId: number
  sourceTaskId: number
  status: 'pending'
}

export interface MigrationTaskApplyRequest {
  items: string[]
  pruneOldSnapshots?: boolean
}

export interface MigrationTaskRollbackRequest {
  taskId: number
}

export interface MigrationSwitchApplyRequest {
  service: EnvType
}

export interface MigrationSwitchRollbackRequest {
  service: EnvType
  uninstallStandardPackage?: boolean
}

export interface MigrationCleanupApplyRequest {
  itemIds: string[]
  confirmText: string
}

export interface MigrationCleanupRestoreRequest {
  taskId: number
  itemIds?: string[]
}

/* ------------------------------------------------------------------ */
/* 常量与分页约定（api-migration.md §3.1 / §3.4 / PageSpec 4.3.1）      */
/* ------------------------------------------------------------------ */

/** 在途任务详情轮询间隔（PageSpec D4-3 取 2s；终态即停，卸载清理） */
export const MIGRATION_POLL_INTERVAL_MS = 2000

/** 任务台账分页（PageSpec 4.3.1：默认 20，上限 100，选项 10/20/50/100） */
export const MIGRATION_TASK_PAGE_SIZE_DEFAULT = 20
export const MIGRATION_TASK_PAGE_SIZE_MAX = 100
export const MIGRATION_TASK_PAGE_SIZES = [10, 20, 50, 100] as const

/* ------------------------------------------------------------------ */
/* 错误码（api-migration.md v1.0 §3.4 MIG_001~026）                    */
/* ------------------------------------------------------------------ */

/**
 * MIG 错误码兜底文案（PageSpec 第 1 节错误处理表；页面级分流，全局拦截器不含 MIG 码集）。
 * 展示时优先用后端 message（已按账号语言输出），本表仅供兜底与锚点测试。
 */
export const MIG_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  MIG_001: '参数不正确',
  MIG_002: '迁移项已变化，请刷新预览',
  MIG_003: '有项目已不符合迁移条件',
  MIG_004: '已有任务在进行中',
  MIG_005: '任务不存在',
  MIG_006: '任务当前状态不允许这个操作',
  MIG_007: '迁移前备份失败',
  MIG_008: '迁移执行失败',
  MIG_009: '迁移回滚失败',
  MIG_010: '该服务不支持标准版切换',
  MIG_011: '预检有需要人工处理的项，不能自动切换',
  MIG_012: '标准版切换失败，已自动回滚',
  MIG_013: '该服务当前不是标准版登记状态',
  MIG_014: '存在无法自动回滚的变更，请按说明人工处理',
  MIG_015: '标准版切换回滚失败',
  MIG_016: '还有未迁移的依赖，暂时不能清理',
  MIG_017: '确认短语不一致，请重新输入',
  MIG_018: '有清理项已变化，请刷新预览',
  MIG_019: '清理宝塔残留失败',
  MIG_020: '隔离目录或清理清单不可用，无法恢复',
  MIG_021: '原路径被占用或不满足恢复条件，未执行恢复',
  MIG_022: '清理恢复失败',
  MIG_023: '当前环境不支持迁移',
  MIG_024: '扫描失败',
  MIG_025: '隔离目录不可用，不能清理',
  MIG_026: '迁移前快照缺失或不完整，无法回滚'
})

/** 错误码全集（防缺码回归锚点；api 3.4 MIG_001~026） */
export const MIGRATION_ERROR_CODES: readonly string[] = Object.keys(MIG_ERROR_TEXT)

/** ApiError.data（unknown）→ data.reason 收窄（如实展示） */
export function migReasonOf(data: unknown): string | null {
  if (typeof data === 'object' && data !== null) {
    const v = (data as Record<string, unknown>).reason
    if (typeof v === 'string' && v !== '') return v
  }
  return null
}

/** ApiError.data（unknown）→ data.taskId 收窄（MIG_004 在途任务定位） */
export function migTaskIdOf(data: unknown): number | null {
  if (typeof data === 'object' && data !== null) {
    const v = (data as Record<string, unknown>).taskId
    if (typeof v === 'number' && Number.isInteger(v)) return v
  }
  return null
}

/** ApiError.data（unknown）→ data.rollbackTaskId 收窄（MIG_006 已成功的回滚任务引导） */
export function migRollbackTaskIdOf(data: unknown): number | null {
  if (typeof data === 'object' && data !== null) {
    const v = (data as Record<string, unknown>).rollbackTaskId
    if (typeof v === 'number' && Number.isInteger(v)) return v
  }
  return null
}

/** ApiError.data（unknown）→ data.itemId 收窄（MIG_002 / MIG_021 高亮对应项） */
export function migItemIdOf(data: unknown): string | null {
  if (typeof data === 'object' && data !== null) {
    const v = (data as Record<string, unknown>).itemId
    if (typeof v === 'string' && v !== '') return v
  }
  return null
}

/** ApiError.data（unknown）→ data.service 收窄（MIG_013 回滚目标服务） */
export function migServiceOf(data: unknown): EnvType | null {
  if (typeof data === 'object' && data !== null) {
    const v = (data as Record<string, unknown>).service
    if (typeof v === 'string' && Object.prototype.hasOwnProperty.call(ENV_TYPE, v)) {
      return v as EnvType
    }
  }
  return null
}

/** ApiError.data（unknown）→ data.missingFiles 收窄（MIG_026 快照缺失文件列表） */
export function migMissingFilesOf(data: unknown): string[] {
  if (typeof data !== 'object' || data === null) return []
  const raw = (data as Record<string, unknown>).missingFiles
  if (!Array.isArray(raw)) return []
  return raw.filter((v): v is string => typeof v === 'string')
}

/** MIG_003 / MIG_018 data.items 的收窄形状（itemId + 原因；MIG_003 另带 feasibility） */
export interface MigrationInvalidItem {
  itemId: string
  reason: string
  feasibility?: MigrationItemFeasibility
}

/** ApiError.data（unknown）→ data.items 收窄（MIG_003 不合规项 / MIG_018 失效清理项） */
export function migItemsOf(data: unknown): MigrationInvalidItem[] {
  if (typeof data !== 'object' || data === null) return []
  const raw = (data as Record<string, unknown>).items
  if (!Array.isArray(raw)) return []
  const out: MigrationInvalidItem[] = []
  for (const it of raw) {
    if (typeof it !== 'object' || it === null) continue
    const o = it as Record<string, unknown>
    if (typeof o.itemId !== 'string' || typeof o.reason !== 'string') continue
    const entry: MigrationInvalidItem = { itemId: o.itemId, reason: o.reason }
    if (o.feasibility === 'migratable' || o.feasibility === 'manual' || o.feasibility === 'unmigratable') {
      entry.feasibility = o.feasibility
    }
    out.push(entry)
  }
  return out
}

/** ApiError.data（unknown）→ data.findings 收窄（MIG_016 依赖阻断清单） */
export function migFindingsOf(data: unknown): MigrationCleanupFinding[] {
  if (typeof data !== 'object' || data === null) return []
  const raw = (data as Record<string, unknown>).findings
  if (!Array.isArray(raw)) return []
  const out: MigrationCleanupFinding[] = []
  for (const it of raw) {
    if (typeof it !== 'object' || it === null) continue
    const o = it as Record<string, unknown>
    if (typeof o.kind === 'string' && typeof o.name === 'string' && typeof o.reason === 'string') {
      out.push({ kind: o.kind, name: o.name, reason: o.reason })
    }
  }
  return out
}

/** MIG 错误 → 兜底展示文案（附 data.reason；未知码返回 null 不提示——AUTH 族/网络错误由拦截器分流） */
export function migErrorText(code: string, data: unknown): string | null {
  const base = MIG_ERROR_TEXT[code]
  if (base === undefined) return null
  const reason = migReasonOf(data)
  return reason !== null ? t('{message}：{reason}', { message: base, reason }) : base
}

/* ------------------------------------------------------------------ */
/* 非字典取值集合中文名（PageSpec 第 3 节：编译期常量，未知值原样显示）  */
/* ------------------------------------------------------------------ */

/** 迁移项 kind 中文名（site / cert / db_instance / cron_job / firewall_rule / env_service / node_project / docker_container / compose_project） */
export const MIGRATION_ITEM_KIND_TEXT: Readonly<Record<string, string>> = translatedRecord({
  site: '站点',
  cert: '证书',
  db_instance: '数据库实例',
  cron_job: '计划任务',
  firewall_rule: '防火墙规则',
  env_service: '环境服务',
  node_project: 'Node 项目',
  docker_container: 'Docker 容器',
  compose_project: 'Compose 项目'
})

/** failedStage 步骤码中文名（含 interrupted=面板重启中断，W-02） */
export const MIGRATION_FAILED_STAGE_TEXT: Readonly<Record<string, string>> = translatedRecord({
  backup: '备份',
  execute: '执行',
  rollback: '回滚',
  cleanup: '清理',
  restore: '恢复',
  stop_bt: '停止宝塔版服务',
  install_standard: '安装标准版',
  map_config: '映射配置',
  verify: '校验',
  register: '切换登记来源',
  auto_rollback: '自动回滚失败（需人工介入）',
  interrupted: '面板重启中断',
  // W-03：switch_standard_rollback 步骤码（service/migration/consts.go switchRollbackSteps）
  stop_standard: '停止标准版服务',
  restore_bt: '恢复宝塔版服务',
  handle_standard: '处理标准版安装',
  register_bt: '恢复环境登记来源'
})

/** 标准版切换步骤码中文名（与 api §3.4 MIGRATION_SWITCH_STEPS 同值） */
export const MIGRATION_SWITCH_STEP_TEXT: Readonly<Record<string, string>> = translatedRecord({
  backup: '备份配置与数据',
  stop_bt: '停止宝塔版服务',
  install_standard: '安装标准版',
  map_config: '映射配置',
  verify: '校验',
  register: '切换登记来源'
})

/** 任务来源（web 面板 / cli 命令行） */
export const MIGRATION_TASK_SOURCE_TEXT: Readonly<Record<string, string>> = translatedRecord({
  web: '面板',
  cli: '命令行'
})

/** 清理依赖检测 finding kind 中文名（非枚举池；未知值原样） */
export const MIGRATION_FINDING_KIND_TEXT: Readonly<Record<string, string>> = translatedRecord({
  cron_ref: '计划任务',
  cert_renewal_ref: '证书续期脚本',
  site_config_ref: '站点配置',
  external_env: '外部环境',
  // W-04：清理依赖检测产出（service/migration/cleanup.go）
  read_failed: '读取失败',
  node_project_ref: 'Node 项目'
})

/** 受保护对象 kind 中文名（非枚举池；未知值原样） */
export const MIGRATION_PROTECTED_KIND_TEXT: Readonly<Record<string, string>> = translatedRecord({
  service_dir: '在用服务目录',
  site_root: '站点根目录',
  data_dir: '数据目录'
})

/** 迁移项 detail.cert.source 中文名 */
export const MIGRATION_CERT_SOURCE_TEXT: Readonly<Record<string, string>> = translatedRecord({
  letsencrypt: "Let's Encrypt",
  imported: '导入证书'
})

/** 迁移项 detail.cron_job.origin 中文名 */
export const MIGRATION_CRON_ORIGIN_TEXT: Readonly<Record<string, string>> = translatedRecord({
  crontab_existing: 'crontab 已有条目',
  panel_data: '面板任务'
})

/**
 * 不合规项原因中文名（MIG_003 data.items[].reason，PageSpec 4.2.3 / 第 1 节）：
 * not_found 已不存在 / manual 需要人工处理 / unmigratable 不可迁移 / processed 已处理。
 */
export const MIGRATION_INVALID_REASON_TEXT: Readonly<Record<string, string>> = translatedRecord({
  not_found: '已不存在',
  manual: '需要人工处理',
  unmigratable: '不可迁移',
  processed: '已处理'
})

function lookupText(map: Readonly<Record<string, string>>, key: string): string {
  return Object.prototype.hasOwnProperty.call(map, key) ? map[key] : key
}

/** 迁移项 kind 中文名（未知值原样显示） */
export function itemKindLabel(kind: string): string {
  return lookupText(MIGRATION_ITEM_KIND_TEXT, kind)
}

/** failedStage 中文名（null → '—'；未知值原样） */
export function failedStageLabel(stage: string | null): string {
  if (stage === null || stage === '') return '—'
  return lookupText(MIGRATION_FAILED_STAGE_TEXT, stage)
}

/** 切换步骤中文名（null → '—'；未知值原样） */
export function switchStepLabel(step: string | null): string {
  if (step === null || step === '') return '—'
  return lookupText(MIGRATION_SWITCH_STEP_TEXT, step)
}

/** 任务来源中文名（未知值原样） */
export function taskSourceLabel(source: string): string {
  return lookupText(MIGRATION_TASK_SOURCE_TEXT, source)
}

/** 清理依赖 finding kind 中文名（未知值原样） */
export function findingKindLabel(kind: string): string {
  return lookupText(MIGRATION_FINDING_KIND_TEXT, kind)
}

/** 受保护对象 kind 中文名（未知值原样） */
export function protectedKindLabel(kind: string): string {
  return lookupText(MIGRATION_PROTECTED_KIND_TEXT, kind)
}

/** 不合规项原因中文名（未知值原样） */
export function invalidReasonLabel(reason: string): string {
  return lookupText(MIGRATION_INVALID_REASON_TEXT, reason)
}

/* ------------------------------------------------------------------ */
/* 呈现助手（PageSpec 第 3 节颜色方案 + 4.2~4.5 文案；vitest 共用）      */
/* ------------------------------------------------------------------ */

/** 任务是否在途（pending / running；2s 轮询与写入口禁用判据） */
export function isMigrationTaskInFlight(status: MigrationTaskStatus): boolean {
  return status === 'pending' || status === 'running'
}

/** 迁移项可行性 Tag（migratable green / manual orange / unmigratable red） */
export function feasibilityTag(feasibility: MigrationItemFeasibility): DictItem {
  return dictItem(MIGRATION_ITEM_FEASIBILITY, feasibility)
}

/** 凭据就绪 Tag（仅数据库类）：true green「凭据可用」/ false orange「凭据缺失或校验失败」/ null 不渲染 */
export function credentialReadyTag(ready: boolean | null): DictItem | null {
  if (ready === null) return null
  return ready
    ? { label: t('凭据可用'), tag: 'success' }
    : { label: t('凭据缺失或校验失败'), tag: 'warning' }
}

/** 已处理 Tag：true blue「已处理」/ false 不渲染 */
export function processedTag(processed: boolean): DictItem | null {
  return processed ? { label: t('已处理'), tag: 'info' } : null
}

/** 运行状态三态 Tag（切换候选 / env_service.detail / 宝塔面板服务）：
 * true green「运行中」/ false gray「已停止」/ null orange「状态未知」（不虚构） */
export function runningStateTag(running: boolean | null): DictItem {
  if (running === null) return { label: t('状态未知'), tag: 'warning' }
  return running
    ? { label: t('运行中'), tag: 'success' }
    : { label: t('已停止'), tag: 'default' }
}

/** 能否切换 Tag：true green「支持」/ false gray「不支持」 */
export function supportedTag(supported: boolean): DictItem {
  return supported
    ? { label: t('支持'), tag: 'success' }
    : { label: t('不支持'), tag: 'default' }
}

/** 切换步骤可回滚 Tag：true green「可回滚」/ false orange「不可回滚」 */
export function reversibleTag(reversible: boolean): DictItem {
  return reversible
    ? { label: t('可回滚'), tag: 'success' }
    : { label: t('不可回滚'), tag: 'warning' }
}

/** 清理项可清理 Tag：true green「可清理」/ false orange「暂不可清理」 */
export function cleanableTag(cleanable: boolean): DictItem {
  return cleanable
    ? { label: t('可清理'), tag: 'success' }
    : { label: t('暂不可清理'), tag: 'warning' }
}

/** 逐项结果 Tag（succeeded green / failed red / skipped gray / manual orange） */
export function itemResultTag(result: MigrationItemResult): DictItem {
  return dictItem(MIGRATION_ITEM_RESULT, result)
}

/** 任务状态 Tag（pending gray / running blue / succeeded green / partial orange / failed red） */
export function taskStatusTag(status: MigrationTaskStatus): DictItem {
  return dictItem(MIGRATION_TASK_STATUS, status)
}

/** 切换预检结论 Tag（switchable green / manual orange / unsupported red） */
export function switchConclusionTag(conclusion: MigrationSwitchConclusion): DictItem {
  return dictItem(MIGRATION_SWITCH_CONCLUSION, conclusion)
}

/** 来源状态条分流（PageSpec 4.2.1）：present → success / uninstalled → warning / absent → default */
export function sourceStateAlertType(state: MigrationSourceState): 'success' | 'warning' | 'default' {
  if (state === 'present') return 'success'
  if (state === 'uninstalled') return 'warning'
  return 'default'
}

/** 后续任务完成 Tag（blue）：apply / switch_standard →「已回滚」；cleanup →「已恢复」 */
export function followUpDoneTag(action: MigrationTaskAction): DictItem {
  const restored = action === 'cleanup'
  return { label: restored ? t('已恢复') : t('已回滚'), tag: 'info' }
}

/** 关联任务列 title 说明（PageSpec 4.3.1） */
export function relatedTaskTitle(action: MigrationTaskAction): string {
  if (action === 'rollback') return t('原迁移任务')
  if (action === 'switch_standard_rollback') return t('原切换任务')
  if (action === 'cleanup_restore') return t('原清理任务')
  return ''
}

/** 逐项结果组合文案「成功 s · 失败 f · 跳过 sk · 需人工 m」 */
export function resultSummaryText(counts: {
  succeededCount: number
  failedCount: number
  skippedCount: number
  manualCount: number
}): string {
  return t('成功 {succeeded} · 失败 {failed} · 跳过 {skipped} · 需人工 {manual}', {
    succeeded: counts.succeededCount,
    failed: counts.failedCount,
    skipped: counts.skippedCount,
    manual: counts.manualCount
  })
}

/** 清理项「路径或服务」列（PageSpec 4.5）：path 非空显 path；否则 service 非空显「服务：{service}」；都 null → '—' */
export function cleanupPathText(item: Pick<MigrationCleanupItem, 'path' | 'service'>): string {
  if (item.path !== null && item.path !== '') return item.path
  if (item.service !== null && item.service !== '') return t('服务：{service}', { service: item.service })
  return '—'
}

/** 任务表目标服务显示名（dict env_type displayName；null → '—'） */
export function targetServiceLabel(service: EnvType | null): string {
  if (service === null) return '—'
  return dictItem(ENV_TYPE, service).label
}

/** 按 suggestedOrder 升序稳定排序（同序保持接口原序，PageSpec 4.2.3） */
export function sortBySuggestedOrder(items: MigrationItem[]): MigrationItem[] {
  return items
    .map((item, index) => ({ item, index }))
    .sort((a, b) => a.item.suggestedOrder - b.item.suggestedOrder || a.index - b.index)
    .map((x) => x.item)
}

/**
 * 标准版切换回滚入口派生（PageSpec 4.4 / D4-6，纯函数不新增接口）：
 * 从 `migrationTaskList(action='switch_standard', pageSize=100)` 的 items 中，按
 * `targetService === service` 取 `id` 最大且 `status === 'succeeded'` 的任务；
 * 若该任务 `followUpDone === false` 则返回（显示「回滚到宝塔版…」），否则（含无成功任务、
 * 已有后续任务完成/进行中）返回 null 不显示。
 */
export function latestSwitchRollbackTask(
  tasks: MigrationTaskSummary[],
  service: EnvType
): MigrationTaskSummary | null {
  let best: MigrationTaskSummary | null = null
  for (const task of tasks) {
    if (task.action !== 'switch_standard') continue
    if (task.targetService !== service) continue
    if (task.status !== 'succeeded') continue
    if (best === null || task.id > best.id) best = task
  }
  if (best === null || best.followUpDone) return null
  return best
}

/** 任务表/详情错误提示（failed/partial 且 error 非空时展示；其余 null） */
export function taskErrorText(task: Pick<MigrationTaskSummary, 'status' | 'error'>): string | null {
  if (task.status !== 'failed' && task.status !== 'partial') return null
  if (task.error === null || task.error === '') return null
  return task.error
}

/* ------------------------------------------------------------------ */
/* 迁移项 detail 按 kind 键值表（PageSpec 4.2.4；仅渲染 detail 存在字段） */
/* ------------------------------------------------------------------ */

export interface MigrationDetailRow {
  key: string
  label: string
  value: string
  mono?: boolean
  note?: string
}

interface DetailFieldSpec {
  key: string
  label: () => string
  format?: (value: unknown) => string
  mono?: boolean
  note?: () => string
}

function dash(value: unknown): string {
  if (value === null || value === undefined) return '—'
  if (typeof value === 'string') return value === '' ? '—' : value
  if (typeof value === 'number') return String(value)
  if (typeof value === 'boolean') return value ? t('是') : t('否')
  if (Array.isArray(value)) {
    if (value.length === 0) return '—'
    return value.map((it) => dash(it)).join(', ')
  }
  try {
    return JSON.stringify(value)
  } catch {
    return String(value)
  }
}

function dashTime(value: unknown): string {
  if (typeof value !== 'string' || value === '') return '—'
  return formatDateTime(value)
}

function dashPort(value: unknown): string {
  if (typeof value !== 'number') return '—'
  return String(value)
}

function yesNo(value: unknown): string {
  if (typeof value !== 'boolean') return '—'
  return value ? t('是') : t('否')
}

function mapped(map: Readonly<Record<string, DictItem>>, value: unknown): string {
  if (typeof value !== 'string' || value === '') return '—'
  return Object.prototype.hasOwnProperty.call(map, value) ? dictItem(map, value).label : value
}

function rawMap(map: Readonly<Record<string, string>>, value: unknown): string {
  if (typeof value !== 'string' || value === '') return '—'
  return lookupText(map, value)
}

const DETAIL_FIELDS: Readonly<Record<string, readonly DetailFieldSpec[]>> = {
  site: [
    { key: 'configFile', label: () => t('配置文件'), mono: true },
    { key: 'domains', label: () => t('域名') },
    { key: 'listen', label: () => t('监听') },
    { key: 'rootPath', label: () => t('站点根目录'), mono: true },
    { key: 'proxyUpstreams', label: () => t('反向代理上游') },
    { key: 'certPath', label: () => t('证书文件'), mono: true },
    { key: 'certExpiresAt', label: () => t('证书到期'), format: dashTime },
    { key: 'renewalScriptPath', label: () => t('续期脚本'), mono: true }
  ],
  cert: [
    { key: 'domains', label: () => t('域名') },
    { key: 'certPath', label: () => t('证书文件'), mono: true },
    {
      key: 'keyPathPresent',
      label: () => t('私钥文件'),
      format: (v) => (v === true ? t('存在') : v === false ? t('未发现') : '—')
    },
    { key: 'issuer', label: () => t('签发者') },
    { key: 'notAfter', label: () => t('到期时间'), format: dashTime },
    { key: 'source', label: () => t('来源'), format: (v) => rawMap(MIGRATION_CERT_SOURCE_TEXT, v) },
    { key: 'referencedBy', label: () => t('被引用') },
    { key: 'renewalScriptPath', label: () => t('续期脚本'), mono: true }
  ],
  db_instance: [
    { key: 'engine', label: () => t('引擎'), format: (v) => mapped(DB_ENGINE, v) },
    { key: 'connMode', label: () => t('连接方式'), format: (v) => mapped(DB_CONN_MODE, v) },
    { key: 'host', label: () => t('主机'), mono: true },
    { key: 'port', label: () => t('端口'), format: dashPort },
    { key: 'socketPath', label: () => t('Socket 路径'), mono: true },
    { key: 'dataDir', label: () => t('数据目录'), mono: true },
    { key: 'serviceUnit', label: () => t('服务单元'), mono: true },
    { key: 'databases', label: () => t('数据库') },
    { key: 'users', label: () => t('用户') },
    {
      key: 'credentialReady',
      label: () => t('凭据就绪'),
      format: (v) => (v === true ? t('可用') : v === false ? t('缺失或校验失败') : '—'),
      note: () => t('凭据不会在页面显示')
    }
  ],
  cron_job: [
    { key: 'cronExpr', label: () => t('表达式'), mono: true },
    { key: 'command', label: () => t('命令'), mono: true },
    { key: 'origin', label: () => t('来源'), format: (v) => rawMap(MIGRATION_CRON_ORIGIN_TEXT, v) },
    { key: 'dependsOnPanelPath', label: () => t('依赖宝塔路径'), format: yesNo },
    { key: 'scriptPath', label: () => t('脚本路径'), mono: true }
  ],
  firewall_rule: [
    { key: 'portRange', label: () => t('端口范围'), mono: true },
    { key: 'protocol', label: () => t('协议') },
    { key: 'source', label: () => t('来源') },
    { key: 'action', label: () => t('动作') },
    { key: 'backend', label: () => t('后端'), format: (v) => mapped(FIREWALL_BACKEND, v) },
    {
      key: 'mappable',
      label: () => t('可映射'),
      format: (v) => (v === true ? t('可导入') : v === false ? t('需人工') : '—')
    },
    { key: 'mappedNote', label: () => t('映射说明') }
  ],
  env_service: [
    { key: 'envType', label: () => t('环境类型'), format: (v) => mapped(ENV_TYPE, v) },
    { key: 'binaryPath', label: () => t('二进制'), mono: true },
    { key: 'configRoot', label: () => t('配置根'), mono: true },
    { key: 'dataDir', label: () => t('数据目录'), mono: true },
    { key: 'serviceUnit', label: () => t('服务单元'), mono: true },
    {
      key: 'running',
      label: () => t('运行状态'),
      format: (v) => (v === true ? t('运行中') : v === false ? t('已停止') : t('状态未知'))
    },
    { key: 'conflictsWithStandard', label: () => t('与标准版冲突'), format: yesNo }
  ],
  node_project: [
    { key: 'projectDir', label: () => t('项目目录'), mono: true },
    { key: 'nodeVersion', label: () => t('Node 版本') },
    { key: 'startMode', label: () => t('启动方式') },
    { key: 'pm2ProcessName', label: () => t('PM2 进程名') },
    { key: 'pm2Detected', label: () => t('已发现 PM2'), format: yesNo },
    { key: 'port', label: () => t('端口'), format: dashPort },
    { key: 'domains', label: () => t('域名') }
  ],
  docker_container: [
    { key: 'containerId', label: () => t('容器 ID'), mono: true },
    { key: 'containerName', label: () => t('容器名') },
    { key: 'image', label: () => t('镜像') },
    { key: 'state', label: () => t('状态'), format: (v) => mapped(CONTAINER_STATUS, v) },
    { key: 'composeProject', label: () => t('Compose 项目') }
  ],
  compose_project: [
    { key: 'projectName', label: () => t('项目名') },
    { key: 'workDir', label: () => t('工作目录'), mono: true },
    { key: 'composeFile', label: () => t('Compose 文件'), mono: true },
    { key: 'containerNames', label: () => t('容器') }
  ]
}

/**
 * 迁移项详情键值行（PageSpec 4.2.4「detail 按 kind 字段表」）：
 * - 已知 kind：按表顺序渲染 detail 中存在的字段（键不存在跳过；值为 null 呈现 '—'）；
 * - 未知 kind：原样键值展示（保持 detail 键顺序，值用通用格式化）；
 * - 绝不输出凭据/私钥内容（cert 仅 keyPathPresent 存在性；db_instance 仅 users 用户名与 credentialReady）。
 */
export function itemDetailRows(kind: string, detail: Record<string, unknown>): MigrationDetailRow[] {
  const fields = Object.prototype.hasOwnProperty.call(DETAIL_FIELDS, kind)
    ? DETAIL_FIELDS[kind]
    : null
  if (fields === null) {
    return Object.entries(detail).map(([key, value]) => ({
      key,
      label: key,
      value: dash(value)
    }))
  }
  const rows: MigrationDetailRow[] = []
  for (const field of fields) {
    if (!Object.prototype.hasOwnProperty.call(detail, field.key)) continue
    const raw = detail[field.key]
    const value = field.format !== undefined ? field.format(raw) : dash(raw)
    const row: MigrationDetailRow = { key: field.key, label: field.label(), value }
    if (field.mono === true) row.mono = true
    if (field.note !== undefined) row.note = field.note()
    rows.push(row)
  }
  return rows
}

/** 迁移项凭据就绪概览文案（PageSpec 4.2.4 概要：仅数据库类；true「可用」/ false「缺失或校验失败」/ null → —） */
export function credentialOverviewText(ready: boolean | null): string {
  if (ready === null) return '—'
  return ready ? t('可用') : t('缺失或校验失败')
}

/** 快照大小格式化（totalBytes / sizeBytes → B/KiB/MiB/GiB 1024 进制 1 位小数；null → —） */
export function formatMigrationBytes(bytes: number | null | undefined): string {
  return formatBytes(bytes)
}

export { MIGRATION_ITEM_CATEGORY, MIGRATION_ITEM_FEASIBILITY, MIGRATION_SOURCE_STATE, MIGRATION_TASK_ACTION, MIGRATION_TASK_STATUS, MIGRATION_ITEM_RESULT, MIGRATION_SWITCH_CONCLUSION, MIGRATION_CLEANUP_KIND }
export type {
  EnvType,
  MigrationCleanupKind,
  MigrationItemCategory,
  MigrationItemFeasibility,
  MigrationItemResult,
  MigrationSourceState,
  MigrationSwitchConclusion,
  MigrationTaskAction,
  MigrationTaskStatus
}
