/**
 * cron-backup API 类型 —— 与 api-cron-backup.md v2.4 §4 对齐（唯一事实源）。
 * 三线并存一模块（PageSpec 第 1 节）：
 * - cron_job 通道投影型（零台账 D2 口径-1）：jobList 为 crontab 实况投影，
 *   jobKey=D-01 内容寻址规范串，前端作不透明引用透传（不解析不展示）；
 * - backup_job 主数据类：list 下发概要（sourceSummary/targetBrief/enabled），
 *   结构化定义（sourceItems/targetConfig）仅在 detail 下发（v2.0 D-15——编辑
 *   Drawer 回填的唯一来源，v1.0 时代「编辑须整体重选」的实现偏差已消除）；
 * - backup_run 业务流程类：running→success/failure（ADR-016），jobId 弱引用 +
 *   jobName 快照（D-12，任务已删历史仍可读）；
 * - restore_run 业务流程类（v2.4，v0.8.1 B1 备份自动还原，ADR-035）：running→
 *   success/partial/failure；回退=新记录（rollbackOf 指向被回退记录），不回退状态。
 * v2.0 增量（v0.7 迭代，PageSpec admin/readonly v1.1）：list +enabled /
 * sourceSummary[].engine（实例已移除时 null）；启停两动作 enable/disable
 * （D-16 幂等，update 不触碰 enabled）；detail 读接口（两角色，D-15）。
 * v2.4 增量（PageSpec admin v1.4 / readonly v1.2）：run detail +restorable/restoreCount
 * （additive）；还原六接口类型（preview / execute / rollback / snapshot-delete / list / detail）。
 * 错误码 CB_001~015 文案逐条落 PageSpec 第 1 节错误处理行。
 */
import { t, translatedRecord } from '@/i18n'
import type { ListResult } from './api'
import type {
  BackupRunStatus,
  BackupSourceType,
  BackupTargetType,
  BackupTrigger,
  CronSource,
  RestoreItemStatus,
  RestoreRunStatus
} from './enums'

/** ---- cron_job（通道投影型，api 4.3） ---- */

/** root crontab 任务条目（行序如实呈现不重排，D-02） */
export interface CronJobItem {
  /** 内容寻址规范串（表达式+\t+命令原文，D-01）——update/delete/trigger 寻址的不透明引用 */
  jobKey: string
  /** 五段表达式原值（宏已归一化，D-03） */
  expr: string
  /** 命令原文（原样透传，等宽呈现） */
  command: string
  /** `# dugong: remark:` 注释行文本；null=无备注注释行（D-02） */
  remark: string | null
  /** 来源：标记注释存在⇔panel / 缺失⇔existing（D-02） */
  source: CronSource
  /** 服务端人话。解析失败为空串；旧响应缺字段时归为空串 */
  description: string
}

/** /etc/cron.d/ 文件内任务行（文件粒度呈现，D-02） */
export interface CronDFileEntry {
  expr: string
  command: string
  /** 服务端人话。解析失败为空串；旧响应缺字段时归为空串 */
  description: string
}

export interface CronDFile {
  file: string
  entries: CronDFileEntry[]
}

/** cron.hourly/daily/weekly/monthly 目录（脚本文件名清单） */
export interface CronDir {
  dir: string
  scripts: string[]
}

/** 系统预置位只读分区（D1 口径-1：仅展示无任何写操作） */
export interface CronSystemEntries {
  cronDFiles: CronDFile[]
  cronDirs: CronDir[]
}

/** GET /cron/job/list 响应 data（无参数全量，crontab 行序） */
export interface CronJobListData {
  items: CronJobItem[]
  systemEntries: CronSystemEntries
}

/** POST /cron/job/create req */
export interface CronJobCreateReq {
  expr: string
  command: string
  /** 空=不写备注注释行（D-02） */
  remark?: string
}

/** create 成功 data：写入后定位引用 */
export interface CronJobCreateResult {
  jobKey: string
}

/** POST /cron/job/update req（jobKey=编辑前原引用；执行=删旧行+写新行，jobKey 随内容变更） */
export interface CronJobUpdateReq extends CronJobCreateReq {
  jobKey: string
}

/** update 成功 data：新 jobKey */
export interface CronJobUpdateResult {
  jobKey: string
}

/** POST /cron/job/delete req */
export interface CronJobDeleteReq {
  jobKey: string
}

/** POST /cron/job/validate req（D-03：POST 计算 服务，表达式串不以查询串承载） */
export interface CronJobValidateReq {
  expr: string
}

/** validate 成功 data：未来 5 次执行时间（PREVIEW_COUNT=5，ISO-8601）与人话 */
export interface CronJobValidateResult {
  nextFires: string[]
  /** 服务端人话。解析失败为空串；旧响应缺字段时归为空串 */
  description: string
}

/** 人话字段：只认字符串。缺字段、null 或其他类型当空串，避免旧响应缺 description 时崩掉 */
export function cronDescription(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

/** POST /cron/job/trigger req（I-08：命令原文取自 crontab 不经请求） */
export interface CronJobTriggerReq {
  jobKey: string
}

/** trigger 成功 data（同步 120s，D-05；执行失败/超时为业务结果非请求错误） */
export interface CronJobTriggerResult {
  /** null=未正常退出（异常终止） */
  exitCode: number | null
  /** stdout+stderr 合并，尾部 64KB 截断（超限保留尾部+头部省略标记） */
  output: string
  timedOut: boolean
  durationMs: number
}

/** ---- backup_job（主数据类，api 4.1） ---- */

/** 备份源清单项（I-09 判别联合；database 项 database 缺省=整实例全库） */
export type BackupSourceItem =
  | { type: 'site_dir'; path: string }
  | { type: 'database'; instanceId: number; database?: string }

/** 备份目标配置。s3 的 secret 只在保存时提交，详情不回显。 */
export type BackupTargetConfig =
  | { path: string }
  | { host: string; user: string; port?: number; path: string }
  | {
      endpoint: string
      bucket: string
      region: string
      accessKey: string
      secret?: string
      secretSet?: boolean
    }

/**
 * 概要引用（list sourceSummary 与 run detail sources 共用；ref=目录路径 / 实例·库名）。
 * type 为契约枚举 ∪ 后端透传 string（docker ContainerStatus|string 先例）——
 * Gate 2 E1：后端 dto.go SourceItemDTO 未产出契约 ref 字段（实际 {type,path?,instanceId?,database?}），
 * 响应经 utils/cronback.ts 归一后 ref 恒为 string（不可推导时 ''，渲染层降级不崩溃）；
 * type 未知值渲染走 dictItem 兜底原值灰字（⚠️A14 口径）。
 * v2.0：engine=db_engine 原值（api D-10/D-18；实例已移除时 null——经 utils 归一，
 * 后端并行期字段缺失亦归 null，渲染层降级不显示引擎前缀）。
 */
export interface BackupSourceRef {
  type: BackupSourceType | string
  ref: string
  /** db_engine 原值（mysql/mariadb/mongodb/redis）；null=实例已被移除（api v2.0，如实呈现） */
  engine: string | null
}

/** 最近执行结论（读时子查询派生，D-11，不落冗余列） */
export interface BackupJobLastRun {
  id: number
  status: BackupRunStatus
  trigger: BackupTrigger
  startedAt: string
  finishedAt: string | null
}

/** backup-job/list 条目 */
export interface BackupJobListItem {
  id: number
  name: string
  sourceSummary: BackupSourceRef[]
  targetType: BackupTargetType
  /** 目标概要灰字（非结构化定义；结构化回填走 detail，D-15） */
  targetBrief: string
  retentionCount: number
  scheduleCron: string
  /** 启用标记（v2.0 D-16）：true=参与定时调度；false=停用（nextFireAt 恒 null） */
  enabled: boolean
  /** 调度器推算下次执行（读时派生 D-11）；null=不可推算；停用任务恒 null（D-16） */
  nextFireAt: string | null
  lastRun: BackupJobLastRun | null
}

/** GET /cron/backup-job/list 响应 data（无分页，任务个位数~十余，按 id 升序） */
export interface BackupJobListData {
  items: BackupJobListItem[]
}

/** POST /cron/backup-job/create req（四要素） */
export interface BackupJobCreateReq {
  /** ≤64 字符（R-14）；唯一性服务端 CB_005 */
  name: string
  sourceItems: BackupSourceItem[]
  targetType: BackupTargetType
  targetConfig: BackupTargetConfig
  /** 1-100（I-05 水位） */
  retentionCount: number
  /** 五段表达式（I-07/CB_002） */
  scheduleCron: string
}

/** create 成功 data */
export interface BackupJobCreateResult {
  id: number
}

/** POST /cron/backup-job/update req（整体替换语义：值对象替换；不含 enabled——保持原值，v2.0 D-16） */
export interface BackupJobUpdateReq extends BackupJobCreateReq {
  jobId: number
}

/** POST /cron/backup-job/delete req（run/产物不级联，FR-09） */
export interface BackupJobDeleteReq {
  jobId: number
}

/**
 * GET /cron/backup-job/detail 的 sourceItems 条目（v2.0 D-15 结构化值；编辑回填用）。
 * 与请求侧 BackupSourceItem 的差异：database 项 +engine（读取时经 InstanceArchive
 * 解析——引擎不冗余存储在源项内，实例已移除时 null）；database 仅在指定库时下发
 * （无该键=整实例，与 create 请求形态一致）。
 */
export type BackupJobDetailSourceItem =
  | { type: 'site_dir'; path: string }
  | { type: 'database'; instanceId: number; database?: string; engine: string | null }

/**
 * GET /cron/backup-job/detail 响应 data（v2.0 D-15，两角色；编辑回填的唯一来源）。
 * targetConfig 按 targetType 取对应形态（rsync 形态恒含 port——存储值 0 缺省已由
 * 服务端归一为 22）；其余可空字段显式 null（JSON null≠TS undefined）。
 */
export interface BackupJobDetailData {
  id: number
  name: string
  sourceItems: BackupJobDetailSourceItem[]
  targetType: BackupTargetType
  targetConfig: BackupTargetConfig
  retentionCount: number
  scheduleCron: string
  /** 启用标记（v2.0 D-16）；编辑抽屉内只读展示（update 请求不含 enabled） */
  enabled: boolean
  nextFireAt: string | null
  lastRun: BackupJobLastRun | null
  createdAt: string
  updatedAt: string
}

/** POST /cron/backup-job/{enable,disable} req（v2.0 D-16；幂等——标记已一致=无操作成功） */
export interface BackupJobToggleReq {
  jobId: number
}

/** enable/disable 成功 data */
export interface BackupJobToggleResult {
  jobId: number
  enabled: boolean
}

/** POST /cron/backup-job/run req（异步提交，D-07） */
export interface BackupJobRunReq {
  jobId: number
}

/** run 成功 data：立即返回（执行后台进行，进度经 detail 轮询） */
export interface BackupJobRunResult {
  runId: number
}

/** ---- backup_run（业务流程类，api 4.2） ---- */

/** backup-run/list 条目（按 id 倒序） */
export interface BackupRunListItem {
  id: number
  jobId: number
  /** 快照（D-12：任务删除/改名后历史仍可读） */
  jobName: string
  trigger: BackupTrigger
  status: BackupRunStatus
  startedAt: string
  finishedAt: string | null
  /** 派生耗时（running 时 null） */
  durationMs: number | null
  artifactSize: number | null
  errorBrief: string | null
}

/** backup-run/list query（公共分页 page/pageSize） */
export interface BackupRunListQuery {
  jobId?: number
  status?: BackupRunStatus
  trigger?: BackupTrigger
  from?: string
  to?: string
  page: number
  pageSize: number
}

/** GET /cron/backup-run/list 响应 data */
export interface BackupRunListData extends ListResult<BackupRunListItem> {}

/** 产物清单文件（manifest files 快照，success 时写——download 枚举依据） */
export interface BackupRunFile {
  name: string
  size: number
}

/** GET /cron/backup-run/detail 响应 data（running 态 finishedAt 及产物字段为 null） */
export interface BackupRunDetailData {
  id: number
  jobId: number
  jobName: string
  trigger: BackupTrigger
  status: BackupRunStatus
  startedAt: string
  finishedAt: string | null
  durationMs: number | null
  artifactPath: string | null
  artifactSize: number | null
  files: BackupRunFile[] | null
  /** 失败原因（failure 时写；含失败源标识与超时/传输/写入错误摘要） */
  errorMessage: string | null
  /** 执行时源清单快照（manifest 语义） */
  sources: BackupSourceRef[]
  /**
   * v2.4 additive：status=success 且目标类型 ∈ {local, s3}——可发起还原（I-15；rsync 远程目标不回读）。
   * 执行详情 Drawer「还原此备份」入口的判定依据；后端并行期字段缺失按 false（不虚构可还原）。
   */
  restorable?: boolean
  /** v2.4 additive：以该记录为来源的还原记录数（「已还原 n 次 · 查看记录」链接；缺失按 0） */
  restoreCount?: number
}

/** GET /cron/backup-run/download query（file ∈ run.files 清单；流式下载 D-10/D-16） */
export interface BackupRunDownloadQuery {
  runId: number
  file: string
}

/** ---- restore_run（业务流程类，api v2.4 §4.4；v0.8.1 备份自动还原，ADR-035） ---- */

/**
 * 恢复前快照事实标注（api 字段取值约定 available / deleted / expired，非枚举池条目；
 * 未知值经 dictItem 同款兜底原值呈现）。快照物理路径不外发。
 */
export type RestoreSnapshotState = 'available' | 'deleted' | 'expired'

export interface RestoreSnapshot {
  size: number | null
  state: RestoreSnapshotState | string
}

/** 还原逐源条目基础字段（预检 sources 与详情 sources 共用；形态同 run detail sources 的 manifest 语义） */
export interface RestoreSourceBase {
  /** 源序号（execute 的 sources 数组取值；1 起） */
  index: number
  type: BackupSourceType | string
  /** 引用（目录路径 / 实例·库）；后端未下发时经 utils/cronback 归一为可推导文本或 '' */
  ref: string
  engine: string | null
  path?: string | null
  instanceId?: number | null
  instanceName?: string | null
  database?: string | null
}

/** GET /cron/backup-restore/preview 的 sources 条目 */
export interface RestorePreviewSource extends RestoreSourceBase {
  /** 产物可用（产物缺失时 false——该行勾选禁用） */
  artifactAvailable: boolean
  /** 原位置可用（站点目录存在且为目录 / 数据库实例仍在纳管且引擎一致） */
  targetAvailable: boolean
}

/** 预检阻断项（code ∈ {CB_009, CB_013, CB_015}；message 为可直接展示的中文说明） */
export interface RestoreBlocker {
  code: string
  sourceIndex?: number | null
  reason?: string | null
  message: string
}

/** 预检提醒项（code ∈ {backup_running, db_connections_active, long_running}；可继续） */
export interface RestoreWarning {
  code: string
  message: string
}

/** GET /cron/backup-restore/preview 响应 data（无副作用，不缓存——每次打开重拉，api 4.4.4） */
export interface BackupRestorePreviewData {
  runId: number
  jobId: number
  jobName: string
  /** false 时阻断项全量返回（一次看全） */
  restorable: boolean
  blockers: RestoreBlocker[]
  warnings: RestoreWarning[]
  sources: RestorePreviewSource[]
  /** 预计快照占用 / 数据目录可用 / 预计耗时（估算值；缺失 null） */
  snapshotSpaceBytes: number | null
  freeSpaceBytes: number | null
  estimatedDurationSec: number | null
}

/** POST /cron/backup-restore/execute req（强确认：confirmRunId 必须等于 runId，CB_012） */
export interface BackupRestoreExecuteReq {
  runId: number
  confirmRunId: number
  /** 已选源序号；缺省=全部源 */
  sources?: number[]
}

/** execute 成功 data：异步受理，立即返回（进度经还原详情 Drawer 轮询，D-26） */
export interface BackupRestoreExecuteResult {
  restoreRunId: number
}

/** POST /cron/backup-restore/rollback req（强确认：confirmRestoreRunId 必须等于 restoreRunId） */
export interface BackupRestoreRollbackReq {
  restoreRunId: number
  confirmRestoreRunId: number
}

/** rollback 成功 data：新建一条还原记录（rollbackOf=原记录） */
export interface BackupRestoreRollbackResult {
  restoreRunId: number
}

export interface BackupRestoreSnapshotDeleteReq {
  restoreRunId: number
}

/** snapshot-delete 成功 data（无可用快照时幂等成功 removed=0） */
export interface BackupRestoreSnapshotDeleteResult {
  restoreRunId: number
  removed: number
}

/** 逐源结果汇总（列表「源结果」列） */
export interface RestoreSummary {
  success: number
  failure: number
  skipped: number
}

/** GET /cron/backup-restore/list 条目（按 id 倒序；不轮转——量小且审计价值高） */
export interface BackupRestoreListItem {
  /** 即 restoreRunId */
  id: number
  /** 来源 backup_run.id（弱引用——来源记录被轮转删除后还原记录保留） */
  runId: number
  jobId: number
  jobName: string
  /** null=手动还原；非空=快照回退，值为被回退的还原记录 id */
  rollbackOf: number | null
  status: RestoreRunStatus
  /** 发起者用户名快照 */
  requestedBy: string
  startedAt: string
  finishedAt: string | null
  durationMs: number | null
  summary: RestoreSummary
  /** 任一源快照 available */
  snapshotAvailable: boolean
}

/** GET /cron/backup-restore/list query（公共分页 page/pageSize） */
export interface BackupRestoreListQuery {
  jobId?: number
  runId?: number
  status?: RestoreRunStatus
  /** true=仅看回退记录 */
  rollbackOnly?: boolean
  from?: string
  to?: string
  page: number
  pageSize: number
}

export interface BackupRestoreListData extends ListResult<BackupRestoreListItem> {}

/** 还原详情逐源条目（running 态 status 反映当前进度：pending / running 仅出现在 running 记录内） */
export interface RestoreDetailSource extends RestoreSourceBase {
  artifact: { name: string; size: number | null } | null
  status: RestoreItemStatus | string
  /** 失败原因（failure 时写；error 注明阶段 snapshot / fetch / extract / import） */
  error: string | null
  /** 恢复前快照信息；该源未建快照时 null */
  snapshot: RestoreSnapshot | null
}

/** GET /cron/backup-restore/detail 响应 data（两角色；running 态 finishedAt 为 null） */
export interface BackupRestoreDetailData {
  id: number
  runId: number
  jobId: number
  jobName: string
  rollbackOf: number | null
  status: RestoreRunStatus
  requestedBy: string
  startedAt: string
  finishedAt: string | null
  durationMs: number | null
  /** 整体失败原因（failure 时写；partial 的逐源原因在 sources[].error） */
  errorMessage: string | null
  sources: RestoreDetailSource[]
  snapshotAvailable: boolean
  /** 终态且 snapshotAvailable（「回退到还原前」入口判定） */
  canRollback: boolean
}

/** ---- 错误文案与 data 收窄（PageSpec 第 1 节错误处理，逐条对应 api 3.4） ---- */

/**
 * CB_001~015（AUTH 码族走全局拦截器不复述）。
 * 001=Dialog/Drawer 字段级（data.fields[]）；002=表达式段位级（data.errors[]）；
 * 003/004/007=实况投影 warning+自动重拉；005=Drawer 名称字段错误；006=执行互斥 warning；
 * 008/009=下载前置校验 warning；
 * v2.4 还原族（PageSpec 第 1 节）：010=还原记录不存在（关 Drawer+重拉）；
 * 011=入口不渲染时的兜底；012=确认输入框字段错误（两场景文案见 restoreConfirmMismatchText）；
 * 013=互斥 warning（重拉预览 / 回退 Modal 保留）；014=回退兜底（关 Modal+重拉详情）；
 * 015=预览阻断项逐条呈现（提交时实况变化 → warning + 重拉预览）。
 */
export const CB_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  CB_001: '参数校验失败',
  CB_002: '表达式解析失败',
  CB_003: '该任务已不存在（可能已在面板外修改）',
  CB_004: '备份任务不存在',
  CB_005: '名称已存在',
  CB_006: '该任务已有备份正在执行，请稍后再试',
  CB_007: '执行记录不存在',
  CB_008: '仅成功的执行记录可下载产物',
  CB_009: '产物文件已缺失（可能在目标位置被删除），执行记录保留为历史事实',
  CB_010: '还原记录不存在',
  CB_011: '仅成功的执行记录可还原，且备份产物须在本机目录或对象存储（rsync 远程目标不回读）',
  CB_012: '输入的编号与要还原的执行记录编号不一致',
  CB_013: '已有还原正在进行，请等待其结束后再试',
  CB_014: '恢复前快照已不可用，无法回退',
  CB_015: '原位置不可用，请重新检查后继续'
})

/** CB_012 两种场景的确认输入框字段错误文案（execute=执行记录编号 / rollback=还原记录编号） */
export function restoreConfirmMismatchText(scope: 'execute' | 'rollback'): string {
  return scope === 'rollback'
    ? t('输入的编号与要回退的还原记录编号不一致')
    : CB_ERROR_TEXT['CB_012']
}

/** ---- 还原呈现纯函数（PageSpec admin v1.4 5.4 / 4.2.5 / 第 6 节；逻辑入 types 供 vitest 覆盖） ---- */

/**
 * 强确认输入匹配（D-21，不提供「不再询问」）：去首尾空白、可带前导 #，与目标编号数值相等才算匹配。
 * 非数字、负数、小数一律不匹配。
 */
export function confirmIdMatches(input: string, expectedId: number): boolean {
  const text = input.trim().replace(/^#/, '').trim()
  if (!/^\d+$/.test(text)) return false
  return Number(text) === expectedId
}

/** 列表「源结果」列（4.2.5）：全成功「{n} 个源全部成功」；否则「{s} 成功 · {f} 失败 · {k} 跳过」 */
export function restoreSummaryText(summary: RestoreSummary): string {
  const total = summary.success + summary.failure + summary.skipped
  if (total > 0 && summary.success === total) {
    return t('{count} 个源全部成功', { count: summary.success })
  }
  return t('{success} 成功 · {failure} 失败 · {skipped} 跳过', {
    success: summary.success,
    failure: summary.failure,
    skipped: summary.skipped
  })
}

/** 源结果是否需要红色标注（失败数非零） */
export function restoreSummaryHasFailure(summary: RestoreSummary): boolean {
  return summary.failure > 0
}

/** 预览源行是否不可勾选（产物或原位置不可用，5.4 源清单） */
export function restoreSourceSelectable(source: RestorePreviewSource): boolean {
  return source.artifactAvailable !== false && source.targetAvailable !== false
}

/** 预览源行不可选原因（tooltip 说明；可选时 null） */
export function restoreSourceDisabledReason(source: RestorePreviewSource): string | null {
  if (source.artifactAvailable === false) return t('备份产物缺失')
  if (source.targetAvailable === false) return t('原位置不可用')
  return null
}

/** 秒数 → 人性化时长（预计耗时 / 单源时限等；≥1 小时 →「N 小时 M 分钟」、≥1 分钟 →「N 分钟」、否则「N 秒」） */
export function formatSecondsHuman(sec: number | null | undefined): string {
  if (sec === null || sec === undefined || !Number.isFinite(sec) || sec < 0) return '—'
  const total = Math.round(sec)
  if (total < 60) return t('{n} 秒', { n: total })
  const minutes = Math.floor(total / 60)
  if (minutes < 60) return t('{n} 分钟', { n: minutes })
  const hours = Math.floor(minutes / 60)
  const rest = minutes % 60
  return rest === 0 ? t('{n} 小时', { n: hours }) : t('{hours} 小时 {minutes} 分钟', { hours, minutes: rest })
}

/** 快照状态文案（局部常量，PageSpec 第 3 节：可用 / 已删除 / 已过期；未知值原样呈现） */
export function restoreSnapshotStateText(state: string): string {
  switch (state) {
    case 'available':
      return t('可用')
    case 'deleted':
      return t('已删除')
    case 'expired':
      return t('已过期')
    default:
      return state
  }
}

/** CB_002 data.errors[]（段位级错误文案串）收窄 */
export function isStringArray(v: unknown): v is string[] {
  return (
    Array.isArray(v) && v.every((it) => typeof it === 'string')
  )
}

/** CB_002 data.errors[] 提取（形状不符回退空数组，由调用方走兜底文案） */
export function cronValidateErrors(data: unknown): string[] {
  if (typeof data === 'object' && data !== null) {
    const errors = (data as Record<string, unknown>).errors
    if (isStringArray(errors)) return errors
  }
  return []
}
