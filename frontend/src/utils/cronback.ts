/**
 * cron-backup 源清单投影归一器（Gate 2 E1 前端侧修复，2026-11-14 报告）。
 *
 * 断裂事实（报告 E1）：api-cron-backup.md §4.1.4 契约 sourceSummary[{type, ref, engine}] /
 * detail sources[]，而后端 service/cronback/dto.go SourceItemDTO 实际下发
 * {type, path?, instanceId?, database?}——全链无 ref 字段；前端 BackupSourceRef{type,ref}
 * 消费处（备份源 Tag/失败源标注）对 ref undefined 崩溃或失效。
 *
 * 修复口径（account-auth Gate 2 E1/E2 同判——api 层归一、契约类型单一来源、
 * 后端补 ref 后契约分支直通零改动）：
 * - ① 契约分支：ref 字符串直通（后端修复后自然接管）；
 * - ② 后端现状分支：site_dir→ref=path；database→ref=`实例 {id}·{库}`（缺库=整实例全库；
 *   instanceId 为快照事实，实例名跨域不可得——已删实例如实以 id 呈现，D-12 同判）；
 * - 无可推导字段 → ref=''（渲染层降级「—」不崩溃，不虚构）；
 * - 非对象/缺 type → null 剔除（协议违规不构造行）；
 * - type 保持契约枚举 ∪ 后端透传 string（docker ContainerStatus|string 先例），
 *   渲染层走 dictItem 兜底原值灰字（service-mgmt ⚠️A14 同口径）。
 *
 * v0.7 增量（api-cron-backup.md v2.0，D0 批4）：
 * - engine 归一：契约 engine 直通；缺失/null → null（后端并行期字段未发时如实降级为
 *   「实例已移除」渲染，不虚构引擎）；
 * - enabled 归一：显式 false 才算停用，缺失 → true（后端并行期字段未发时沿 v0.6
 *   全启用行为——迁移 021 存量任务一律 DEFAULT 1，语义一致）；
 * - detail 归一（D-15）：sourceItems database 项 engine 缺失 → null；
 * - 呈现助手：engineDisplayLabel（db_engine 字典映射）/ sourceRefText（MongoDB 整实例
 *   ref「{实例名}·*」→「{实例名}·全部库」，PageSpec 4.2.2/第 6 节）/ detailSourceRefText。
 */
import type { DbEngine } from '@/types/enums'
import { DB_ENGINE } from '@/types/enums'
import { t } from '@/i18n'
import type {
  BackupJobDetailData,
  BackupJobDetailSourceItem,
  BackupJobListData,
  BackupRestoreDetailData,
  BackupRestoreListData,
  BackupRestorePreviewData,
  BackupRunDetailData,
  BackupSourceRef,
  RestoreBlocker,
  RestoreSourceBase
} from '@/types/cron'

/** 单项归一：契约 ref 直通 / 现状字段推导 / 空串降级；非对象缺 type 剔除；engine 缺失→null */
export function normalizeSourceRef(raw: unknown): BackupSourceRef | null {
  if (typeof raw !== 'object' || raw === null) return null
  const rec = raw as Record<string, unknown>
  const type = typeof rec.type === 'string' ? rec.type : ''
  if (type === '') return null
  // ① 契约分支（api §4.1.4：{type, ref, engine}——后端投影层补齐 ref 后零改动接管）
  if (typeof rec.ref === 'string' && rec.ref !== '') {
    return { type, ref: rec.ref, engine: normalizeEngine(rec.engine) }
  }
  // ② 后端现状分支（dto.go SourceItemDTO：{type, path?, instanceId?, database?}）
  if (type === 'site_dir') {
    return { type, ref: typeof rec.path === 'string' ? rec.path : '', engine: normalizeEngine(rec.engine) }
  }
  if (type === 'database') {
    const instanceId = typeof rec.instanceId === 'number' ? rec.instanceId : null
    const database =
      typeof rec.database === 'string' && rec.database !== '' ? rec.database : null
    if (instanceId === null) {
      return { type, ref: '', engine: normalizeEngine(rec.engine) }
    }
    return {
      type,
      ref:
        database === null
          ? t('实例 {id}', { id: instanceId })
          : t('实例 {id}·{database}', { id: instanceId, database }),
      engine: normalizeEngine(rec.engine)
    }
  }
  // 未知 type（I-09 服务端值集校验下不可达）：ref 空串降级，dict 兜底原值呈现
  return { type, ref: '', engine: normalizeEngine(rec.engine) }
}

/** engine 归一：string 原值直通（db_engine 枚举 ∪ 透传，dictItem 兜底）；缺失/null → null */
function normalizeEngine(raw: unknown): string | null {
  return typeof raw === 'string' && raw !== '' ? raw : null
}

/** 清单归一：非数组容忍为空清单（协议违规不构造行） */
export function normalizeSourceRefList(raw: unknown): BackupSourceRef[] {
  if (!Array.isArray(raw)) return []
  const out: BackupSourceRef[] = []
  for (const it of raw) {
    const n = normalizeSourceRef(it)
    if (n !== null) out.push(n)
  }
  return out
}

/**
 * backup-job/list 响应归一：items[].sourceSummary 逐项过归一器 +
 * enabled 归一（显式 false 才算停用；后端并行期字段缺失 → true，不虚构停用）。
 */
export function normalizeBackupJobListData(raw: unknown): BackupJobListData {
  const data = raw as BackupJobListData
  if (typeof data === 'object' && data !== null && Array.isArray(data.items)) {
    for (const item of data.items) {
      item.sourceSummary = normalizeSourceRefList(item.sourceSummary)
      // v2.0 D-16：enabled 为服务端布尔；并行期缺失按启用呈现（迁移 021 DEFAULT 1 同语义）
      item.enabled = item.enabled !== false
    }
  }
  return data
}

/** backup-run/detail 响应归一：sources 逐项过归一器（其余字段后端已对齐，直通） */
export function normalizeBackupRunDetail(raw: unknown): BackupRunDetailData {
  const data = raw as BackupRunDetailData
  if (typeof data === 'object' && data !== null) {
    data.sources = normalizeSourceRefList(data.sources)
  }
  return data
}

/**
 * backup-job/detail 响应归一（v2.0 D-15）：sourceItems database 项 engine 缺失 → null
 * （后端并行期字段未发时「实例已移除」降级呈现，不虚构引擎）；其余字段契约直通。
 */
export function normalizeBackupJobDetail(raw: unknown): BackupJobDetailData {
  const data = raw as BackupJobDetailData
  if (typeof data === 'object' && data !== null && Array.isArray(data.sourceItems)) {
    for (const item of data.sourceItems) {
      if (item.type === 'database') {
        const rec = item as Record<string, unknown>
        rec.engine = normalizeEngine(rec.engine)
      }
    }
  }
  return data
}

/** ---- v0.7 呈现助手（PageSpec admin v1.1 4.2.2/第 6 节 + readonly 第 6 节；vitest 共用） ---- */

/**
 * 引擎显示名（db_engine 字典映射：MySQL/MariaDB/Redis/MongoDB；未知值原样呈现不虚构）；
 * null → null（调用方按「实例已移除」降级渲染）。
 */
export function engineDisplayLabel(engine: string | null): string | null {
  if (engine === null) return null
  const dict = DB_ENGINE[engine as DbEngine]
  return dict !== undefined ? dict.label : engine
}

/**
 * 源引用呈现文本：MongoDB 整实例项 ref 以「·*」结尾（api D-17 单归档语义）→
 * 呈现「{实例名}·全部库」（PageSpec 4.2.2/第 6 节）；其余原样。
 */
export function sourceRefText(ref: string): string {
  return ref.endsWith('·*') ? t('{ref}·全部库', { ref: ref.slice(0, -2) }) : ref
}

/**
 * detail sourceItems → 呈现引用（readonly 详情抽屉第 6 节；实例显示名跨域不可得——
 * 以「实例 #id」如实呈现不虚构，D-12 同判；database 仅指定库时下发，无该键=整实例→「全部库」）。
 */
export function detailSourceRefText(item: BackupJobDetailSourceItem): string {
  if (item.type === 'site_dir') return item.path
  const base = t('实例 #{id}', { id: item.instanceId })
  return item.database !== undefined && item.database !== ''
    ? `${base}·${item.database}`
    : t('{base}·全部库', { base })
}

/**
 * 可备份引擎门槛（api-cron-backup.md v2.3 D-18/I-12 前端镜像）：mysql / mariadb /
 * mongodb / postgres 可选；redis 不出现（其他未知引擎也不出现）。
 */
export function backupableEngine(engine: string): boolean {
  return engine === 'mysql' || engine === 'mariadb' || engine === 'mongodb' || engine === 'postgres'
}

/**
 * 该引擎在当前连接方式下不可备份：mongodb 与 postgres 仅支持 TCP 连接方式，
 * socket 选项禁用并在 tooltip 说明（PageSpec 5.3 v1.3；沿 D-18 同口径）。
 */
export function backupSocketUnsupported(engine: string, connMode: string): boolean {
  return (engine === 'mongodb' || engine === 'postgres') && connMode === 'socket'
}

/** ---- v0.8.1 备份还原响应归一（api-cron-backup.md v2.4 §4.4.4；预检 / 清单 / 详情三条读通道） ---- */

function strField(rec: Record<string, unknown>, key: string): string | null {
  const v = rec[key]
  return typeof v === 'string' && v !== '' ? v : null
}

function numField(rec: Record<string, unknown>, key: string): number | null {
  const v = rec[key]
  return typeof v === 'number' && Number.isFinite(v) ? v : null
}

function boolField(rec: Record<string, unknown>, key: string, fallback: boolean): boolean {
  const v = rec[key]
  return typeof v === 'boolean' ? v : fallback
}

/**
 * 还原逐源条目基础字段归一：契约 ref 直通；缺失（后端未产出 ref 的现状分支）时按
 * path / instanceName·database 推导，无可推导字段 → ''（渲染层降级不虚构）；engine 缺失 → null；
 * 非对象或缺 type 的条目剔除（协议违规不构造行）。
 */
export function normalizeRestoreSourceBase(raw: unknown): RestoreSourceBase | null {
  if (typeof raw !== 'object' || raw === null) return null
  const rec = raw as Record<string, unknown>
  const type = strField(rec, 'type')
  if (type === null) return null
  const path = strField(rec, 'path')
  const instanceName = strField(rec, 'instanceName')
  const instanceId = numField(rec, 'instanceId')
  const database = strField(rec, 'database')
  let ref = strField(rec, 'ref')
  if (ref === null) {
    if (type === 'site_dir') {
      ref = path ?? ''
    } else if (type === 'database') {
      // 与 normalizeSourceRef（run detail sources 现状分支）同一推导口径
      const base = instanceName ?? (instanceId !== null ? t('实例 {id}', { id: instanceId }) : null)
      ref =
        base === null
          ? ''
          : database === null
            ? t('{base}·全部库', { base })
            : `${base}·${database}`
    } else {
      ref = ''
    }
  }
  return {
    index: numField(rec, 'index') ?? 0,
    type,
    ref,
    engine: normalizeEngine(rec.engine),
    path,
    instanceId,
    instanceName,
    database
  }
}

function normalizeSourceList<T extends RestoreSourceBase>(
  raw: unknown,
  decorate: (rec: Record<string, unknown>, base: RestoreSourceBase) => T
): T[] {
  if (!Array.isArray(raw)) return []
  const out: T[] = []
  for (const it of raw) {
    const base = normalizeRestoreSourceBase(it)
    if (base === null) continue
    out.push(decorate(it as Record<string, unknown>, base))
  }
  return out
}

function normalizeMessageList(raw: unknown): RestoreBlocker[] {
  if (!Array.isArray(raw)) return []
  const out: RestoreBlocker[] = []
  for (const it of raw) {
    if (typeof it !== 'object' || it === null) continue
    const rec = it as Record<string, unknown>
    const message = typeof rec.message === 'string' ? rec.message : ''
    if (message === '') continue
    out.push({
      code: typeof rec.code === 'string' ? rec.code : '',
      sourceIndex: numField(rec, 'sourceIndex'),
      reason: strField(rec, 'reason'),
      message
    })
  }
  return out
}

/** GET /cron/backup-restore/preview 归一：sources 逐项过归一器（产物/原位置可用性缺失按 false，不虚构可用） */
export function normalizeRestorePreview(raw: unknown): BackupRestorePreviewData {
  const data = raw as BackupRestorePreviewData
  if (typeof data === 'object' && data !== null) {
    const rec = data as unknown as Record<string, unknown>
    data.restorable = boolField(rec, 'restorable', false)
    data.blockers = normalizeMessageList(data.blockers)
    data.warnings = normalizeMessageList(data.warnings)
    data.sources = normalizeSourceList(data.sources, (item, base) => ({
      ...base,
      artifactAvailable: boolField(item, 'artifactAvailable', false),
      targetAvailable: boolField(item, 'targetAvailable', false)
    }))
    data.snapshotSpaceBytes = numField(rec, 'snapshotSpaceBytes')
    data.freeSpaceBytes = numField(rec, 'freeSpaceBytes')
    data.estimatedDurationSec = numField(rec, 'estimatedDurationSec')
  }
  return data
}

/** GET /cron/backup-restore/list 归一：非数组容忍为空清单；逐条补齐 rollbackOf / summary / 快照可用性 */
export function normalizeRestoreList(raw: unknown): BackupRestoreListData {
  const data = raw as BackupRestoreListData
  if (typeof data === 'object' && data !== null) {
    const items = Array.isArray(data.items) ? data.items : []
    data.items = items.map((item) => {
      const rec = item as unknown as Record<string, unknown>
      const summary = (typeof rec.summary === 'object' && rec.summary !== null ? rec.summary : {}) as Record<string, unknown>
      return {
        ...item,
        rollbackOf: numField(rec, 'rollbackOf'),
        summary: {
          success: numField(summary, 'success') ?? 0,
          failure: numField(summary, 'failure') ?? 0,
          skipped: numField(summary, 'skipped') ?? 0
        },
        snapshotAvailable: boolField(rec, 'snapshotAvailable', false)
      }
    })
    if (typeof data.total !== 'number') data.total = data.items.length
  }
  return data
}

/** GET /cron/backup-restore/detail 归一：sources 逐项过归一器（artifact / snapshot / error 缺失按 null） */
export function normalizeRestoreDetail(raw: unknown): BackupRestoreDetailData {
  const data = raw as BackupRestoreDetailData
  if (typeof data === 'object' && data !== null) {
    const rec = data as unknown as Record<string, unknown>
    data.rollbackOf = numField(rec, 'rollbackOf')
    data.snapshotAvailable = boolField(rec, 'snapshotAvailable', false)
    data.canRollback = boolField(rec, 'canRollback', false)
    data.sources = normalizeSourceList(data.sources, (item, base) => {
      const artifactRec =
        typeof item.artifact === 'object' && item.artifact !== null
          ? (item.artifact as Record<string, unknown>)
          : null
      const snapshotRec =
        typeof item.snapshot === 'object' && item.snapshot !== null
          ? (item.snapshot as Record<string, unknown>)
          : null
      return {
        ...base,
        artifact:
          artifactRec === null
            ? null
            : { name: strField(artifactRec, 'name') ?? '', size: numField(artifactRec, 'size') },
        status: strField(item, 'status') ?? 'pending',
        error: strField(item, 'error'),
        snapshot:
          snapshotRec === null
            ? null
            : { size: numField(snapshotRec, 'size'), state: strField(snapshotRec, 'state') ?? '' }
      }
    })
  }
  return data
}
