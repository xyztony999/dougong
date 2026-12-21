/**
 * monitoring 业务类型 —— 与 api-monitoring.md v1.5 请求/响应字段逐字对齐（F02）。
 * D-08（采集失败不虚构数据）：快照/系统信息失败字段 null + degraded/errors 标注，
 * 指标组与叶子字段均可空；进程清单整体失败走 MON_004，而单项 cpuPercent/memBytes
 * 亦可空（无基线/单进程读取失败，backend *float64/*uint64）——两层降级并存。
 * v1.1 C4：net 组 +interfaces[] 逐网卡速率（D-09 所列网卡=物理网卡，合计=各行有值项之和 I-09）。
 * v1.5（v0.8.1 B1）：进程条目 +nice / canSetPriority / canKill（D-14）；history +device / from / to /
 * step / dataStart（D-11 / D-12 / D-13）；历史保留设置（GET / POST history/retention*）；
 * 通知渠道六接口与发送记录（ADR-036，机密只写不回显 I-19）。
 */
import { t, translatedRecord } from '@/i18n'
import type {
  AlertEventKind,
  MetricDimension,
  MetricScope,
  MetricWindow,
  NotifyChannelType,
  NotifyEventKind,
  NotifySendStatus,
  ProcessSignalName
} from './enums'

/** 字典枚举类型单一事实源在 enums.ts（PageSpec 第 3 节 S8）；此处再导出以保持既有导入路径 */
export type { AlertEventKind, ProcessSignalName } from './enums'

/** 错误码标识（MON_001~004 为原查询码；MON_005~008 为 v0.8 告警与进程信号；MON_009~013 为 v1.5 通知渠道与进程优先级） */
export type MonitorErrorCode =
  | 'MON_001'
  | 'MON_002'
  | 'MON_003'
  | 'MON_004'
  | 'MON_005'
  | 'MON_006'
  | 'MON_007'
  | 'MON_008'
  | 'MON_009'
  | 'MON_010'
  | 'MON_011'
  | 'MON_012'
  | 'MON_013'

/**
 * 页面级兜底文案（PageSpec 第 1 节错误处理行）：
 * MON_001/002/003 正常 UI 由选择器约束不会触发（R-14 服务端兜底）；MON_004 为空态非提示流；
 * MON_013 带 data.reason（见 priorityFailedText）。
 */
export const MON_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  MON_001: '查询参数非法：时间窗口不在支持范围内',
  MON_002: '查询参数非法：指标维度不在支持范围内',
  MON_003: '查询参数非法：统计方式仅 CPU 维度可用',
  MON_005: '告警规则不存在',
  MON_006: '不能向这个进程发信号（PID 过小，或是面板自己）',
  MON_007: '结束进程失败，进程可能已经退出或系统拒绝',
  MON_008: '告警规则已达上限（20 条）',
  MON_009: '通知渠道不存在',
  MON_010: '通知渠道最多 10 条',
  MON_011: '名称已存在',
  MON_012: '不能调整该进程的优先级',
  MON_013: '优先级调整失败'
})

/** ---- GET /monitoring/metrics/snapshot（api 4.1.4） ---- */

/**
 * TOP 进程项（I-06：≤10、按 cpuPercent 降序）。cpuPercent/memBytes 可空——
 * null = 该进程本轮读取失败或无基线（新进程首轮无 CPU 基线必 null，常态可达；
 * backend service/monitoring/types.go ProcessInfo 为 *float64/*uint64，D-08 不虚构默认值）；
 * 进程清单整体采集失败走 MON_004（区别于字段级降级）。
 * v1.5 additive：nice=当前 nice 值（读取失败 null）；canSetPriority / canKill=布尔派生
 * （pid > 1 且非面板自身——决定是否渲染「调整优先级」「结束进程」入口）；后端并行期字段缺失时
 * 按可操作呈现（v0.8.0 行为），undefined 不等于 false。
 */
export interface ProcessItem {
  pid: number
  name: string
  cpuPercent: number | null
  memBytes: number | null
  nice?: number | null
  canSetPriority?: boolean
  canKill?: boolean
}

export interface DiskCapacityItem {
  mount: string
  totalBytes: number | null
  usedBytes: number | null
}

/**
 * 网卡明细项（v1.1 C4，api D-09）：name=系统接口名（服务端按名称稳定排序，前端 rowKey=name
 * 原位刷新）；upBps/downBps 可空——新加入网卡首轮无基线、计数回绕、单块网卡回采失败
 * （不虚构 0，Card B-1 空值「—」）。合计 net.upBps/downBps=各行有值项之和（I-09）。
 */
export interface NetInterfaceItem {
  name: string
  upBps: number | null
  downBps: number | null
}

export interface MetricsSnapshot {
  /** 采样时间戳（ISO-8601 UTC，本地时区展示不改写原值） */
  ts: string
  /** 本轮存在采集失败指标（D-08；页面横幅） */
  degraded: boolean
  cpu: { totalPercent: number | null; perCore: number[] | null } | null
  memory: { usedBytes: number | null; totalBytes: number | null; usedPercent: number | null } | null
  disk: {
    capacity: DiskCapacityItem[] | null
    ioReadBps: number | null
    ioWriteBps: number | null
  } | null
  net: {
    upBps: number | null
    downBps: number | null
    /** 逐网卡速率清单（v1.1 D-09；所列网卡=物理网卡）：null=整轮网络采集失败；[]=没有可列示的网卡 */
    interfaces: NetInterfaceItem[] | null
  } | null
  load: { l1: number | null; l5: number | null; l15: number | null } | null
  /** 最新 TOP 清单（快照页一次取全，避免快照与 TOP 两次轮询错拍，api 4.1.4） */
  processes: ProcessItem[] | null
}

/** ---- GET /monitoring/metrics/history（api 4.1.4；D-03 统一形状） ---- */

export interface MetricsHistoryQuery {
  window: MetricWindow
  dimension: MetricDimension
  /** 省略时默认 total；仅 dimension=cpu 合法（D-04，api 层按此裁剪发送） */
  scope?: MetricScope
  /** v1.5：设备名（磁盘名 / 网卡名）；仅 dimension=disk / network 可带（否则 MON_003），清空=合计口径 */
  device?: string
  /** v1.5：window=last_custom 须同时给 from / to（ISO-8601，from < to，跨度 ≤ min(保留天数, 365 天)） */
  from?: string
  to?: string
}

/** 序列点：v=null 表达该分钟缺失（采样失败/未覆盖，D-03；前端断线不插值） */
export interface MetricPoint {
  ts: string
  v: number | null
}

/** series 单位（api series 契约；同一 dimension 内 unit 一致） */
export type MetricUnit = 'percent' | 'bytes' | 'bps' | 'value'

export interface MetricSeries {
  /** key 规范：cpu_total / cpu_core_{n} / memory_used / disk_capacity:{mount} / disk_io_read|write / network_up|down / load_1m|5m|15m；
   * v1.5 带 device：disk_io_read:{device} / disk_io_write:{device} / network_up:{interface} / network_down:{interface} */
  key: string
  label: string
  unit: MetricUnit
  points: MetricPoint[]
}

export interface MetricsHistoryData {
  window: MetricWindow
  dimension: MetricDimension
  scope: MetricScope
  /** v1.5 additive：回显查询的设备 / 自定义范围 */
  device?: string | null
  from?: string | null
  to?: string | null
  /** v1.5 additive：序列点间隔秒（60 / 300 / 1800 / 21600 / 86400，D-11 降采样步长） */
  step?: number
  /** 窗口内最早有效点（v1.5：受落库起点约束——I-04 改写；无数据 null） */
  startTime: string | null
  /** v1.5 additive：落库最早可回看时间（仅表达落库层起点；更早的历史没有记录）；无落库数据 null */
  dataStart?: string | null
  /** 窗口内存在 v=null 点或未被数据完整覆盖 */
  partial: boolean
  series: MetricSeries[]
}

/** ---- GET /monitoring/processes/top（api 4.1.4；独立契约，概览页默认不调用） ---- */

export interface ProcessesTopData {
  ts: string
  processes: ProcessItem[]
}

/** ---- GET /monitoring/system/info（api 4.2.4；准静态实时投影） ---- */

export interface SystemInfoFieldError {
  field: string
  reason: string
}

export interface SystemInfoData {
  distro: string | null
  kernel: string | null
  hostname: string | null
  uptimeSeconds: number | null
  /** 部分获取失败清单（D-08：失败字段 null + errors，不虚构默认值） */
  errors: SystemInfoFieldError[] | null
}

/** ---- Card B-1 网卡明细（v1.1 C4；PageSpec admin/readonly Card B-1 降级三态的判定源） ---- */

/** 网卡明细呈现三态（api 4.1.4 snapshot net.interfaces[] 语义） */
export type NicListView =
  | { kind: 'items'; rows: NetInterfaceItem[] }
  /** interfaces=[]：没有可列示的网卡——只显示合计行，不渲染明细表 */
  | { kind: 'empty' }
  /** interfaces=null（或 net 组整体缺失）：整轮网络采集失败——合计与明细均「—」 */
  | { kind: 'failed' }

/** net 组 → 网卡明细视图（null 与 [] 语义分明，判空写 x != null——后端 JSON null 非 undefined） */
export function nicListView(net: MetricsSnapshot['net'] | undefined): NicListView {
  if (net == null) return { kind: 'failed' }
  if (net.interfaces == null) return { kind: 'failed' }
  if (net.interfaces.length === 0) return { kind: 'empty' }
  return { kind: 'items', rows: net.interfaces }
}

/** ---- 概览布局偏好（api v1.3：GET/POST /monitoring/layout，按用户存取） ---- */

export type MonitorCardID = 'compute' | 'storage' | 'system' | 'processes'
export type MonitorModuleID = 'sites' | 'databases' | 'containers' | 'apps' | 'envs'

export interface MonitorLayoutItem {
  id: string
  hidden: boolean
  /** 缺省=系统卡。note=说明卡，shortcut=快捷入口 */
  kind?: 'note' | 'shortcut'
  title?: string
  body?: string
  /** shortcut 的页面路径 */
  target?: string
}

/** 说明卡上限与字数，与服务端 layoutNoteMax / layoutTitleMaxRunes / layoutBodyMaxRunes 同值 */
export const MONITOR_NOTE_MAX = 8
export const MONITOR_NOTE_TITLE_MAX = 32
export const MONITOR_NOTE_BODY_MAX = 500

type LocalizedItem = { label?: string; hint?: string }

/** 把列表项的 label/hint 换成 getter：访问时经 t(中文原文) 取当前语言（切语言自动生效） */
function localizedItems<T extends LocalizedItem>(items: T[]): T[] {
  for (const item of items) {
    for (const key of ['label', 'hint'] as const) {
      const source = item[key]
      if (typeof source !== 'string') continue
      Object.defineProperty(item, key, {
        enumerable: true,
        configurable: true,
        get(): string {
          return t(source)
        }
      })
    }
  }
  return items
}

/** 可钉到概览的页面（target、id 与服务端 layoutShortcuts 同源同值） */
export const MONITOR_SHORTCUTS: ReadonlyArray<{ target: string; id: string; label: string }> =
  localizedItems<{ target: string; id: string; label: string }>([
    { target: '/monitoring/history', id: 'smonitoringhistory', label: '历史趋势' },
    { target: '/sites', id: 'ssites', label: '网站管理' },
    { target: '/certificates', id: 'scertificates', label: 'SSL 证书' },
    { target: '/databases', id: 'sdatabases', label: '数据库' },
    { target: '/db-tools', id: 'sdbtools', label: '数据库工具' },
    { target: '/docker', id: 'sdocker', label: '容器管理' },
    { target: '/files', id: 'sfiles', label: '文件管理' },
    { target: '/files/trash', id: 'sfilestrash', label: '回收站' },
    { target: '/services', id: 'sservices', label: '服务管理' },
    { target: '/firewall', id: 'sfirewall', label: '防火墙' },
    { target: '/cron', id: 'scron', label: '计划任务' },
    { target: '/cron/backup', id: 'scronbackup', label: '备份' },
    { target: '/env', id: 'senv', label: '环境管理' },
    { target: '/settings', id: 'ssettings', label: '面板设置' },
    { target: '/about', id: 'sabout', label: '关于' },
    { target: '/users', id: 'susers', label: '用户管理' },
    { target: '/sessions', id: 'ssessions', label: '在线会话' },
    { target: '/audit-logs', id: 'sauditlogs', label: '审计日志' }
  ])

export function shortcutLabel(target: string | undefined): string {
  return MONITOR_SHORTCUTS.find((s) => s.target === target)?.label ?? target ?? t('快捷入口')
}

export interface MonitorLayoutData {
  v: number
  cards: MonitorLayoutItem[]
  modules: MonitorLayoutItem[]
}

/** 卡片注册表（id → 卡名/说明；顺序=默认展示顺序，与服务端 layoutCardIDs 同源同值） */
export const MONITOR_CARDS: ReadonlyArray<{ id: MonitorCardID; label: string; hint: string }> =
  localizedItems<{ id: MonitorCardID; label: string; hint: string }>([
    { id: 'compute', label: '算力', hint: 'CPU、内存与负载' },
    { id: 'storage', label: '存储与网络', hint: '磁盘容量、IO 与网卡明细' },
    { id: 'system', label: '系统信息', hint: '发行版、内核、主机名与运行时长' },
    { id: 'processes', label: 'TOP 进程', hint: '按 CPU 排序的进程列表' }
  ])

/** 统计条模块入口注册表（隐藏≠权限变更：仅隐藏概览上的统计块与直达链接） */
export const MONITOR_MODULES: ReadonlyArray<{ id: MonitorModuleID; label: string }> =
  localizedItems<{ id: MonitorModuleID; label: string }>([
    { id: 'sites', label: '网站' },
    { id: 'databases', label: '数据库' },
    { id: 'containers', label: '容器' },
    { id: 'apps', label: '项目' },
    { id: 'envs', label: '环境' }
  ])

/** ---- v0.8 告警规则与当前告警（alert_metric 取值域在本文件 ALERT_METRICS；alert_event_kind 字典见 enums.ts） ---- */

export type AlertMetric = 'cpu' | 'mem' | 'disk' | 'load'

/** 指标说明。cpu/mem/disk 的阈值是百分比；load 是 1 分钟负载原值。 */
export const ALERT_METRICS: ReadonlyArray<{ value: AlertMetric; label: string; percent: boolean }> =
  localizedItems<{ value: AlertMetric; label: string; percent: boolean }>([
    { value: 'cpu', label: 'CPU 使用率', percent: true },
    { value: 'mem', label: '内存使用率', percent: true },
    { value: 'disk', label: '磁盘使用率', percent: true },
    { value: 'load', label: '1 分钟负载', percent: false }
  ])

export interface AlertRule {
  id: number
  metric: AlertMetric
  threshold: number
  durationMinutes: number
  enabled: boolean
  updatedAt: string
}

export interface AlertRuleList {
  rules: AlertRule[]
}

export interface AlertRuleWrite {
  id?: number
  metric: AlertMetric
  threshold: number
  durationMinutes: number
  enabled: boolean
}

export interface ActiveAlert {
  ruleId: number
  metric: AlertMetric
  threshold: number
  durationMinutes: number
  value: number
  mount?: string
  since: string
  message: string
}

export interface AlertEvent {
  id: number
  ruleId: number
  metric: AlertMetric
  kind: AlertEventKind
  value: number
  threshold: number
  at: string
  message: string
}

export interface AlertsData {
  active: ActiveAlert[]
  events: AlertEvent[]
}

export interface ProcessSignalBody {
  pid: number
  signal: ProcessSignalName
}

export interface ProcessSignalResult {
  pid: number
  signal: ProcessSignalName
}

export function alertMetricLabel(metric: string): string {
  return ALERT_METRICS.find((item) => item.value === metric)?.label ?? metric
}

/** 规则阈值显示（百分比指标带 %，负载为原值） */
export function alertThresholdText(rule: Pick<AlertRule, 'metric' | 'threshold'>): string {
  const meta = ALERT_METRICS.find((item) => item.value === rule.metric)
  return meta?.percent ? `${rule.threshold}%` : String(rule.threshold)
}

/**
 * 告警规则显示名（v1.5 通知渠道「绑定规则」下拉选项与清单 Tag 用；规则无名称字段，以
 * 「指标 · 阈值 · 持续分钟 · #编号」表达，与告警规则弹层清单行同口径）。
 */
export function alertRuleLabel(
  rule: Pick<AlertRule, 'id' | 'metric' | 'threshold' | 'durationMinutes'>
): string {
  return t('{metric} · {threshold} · {minutes} 分钟 · #{id}', {
    metric: alertMetricLabel(rule.metric),
    threshold: alertThresholdText(rule),
    minutes: rule.durationMinutes,
    id: rule.id
  })
}

/** ---- v0.8.1 B1 进程优先级（api v1.5 §4.7 process/priority，D-14；PageSpec Card C / C-1） ---- */

/** nice 值取值范围（编译期常量；调整不跨进程重启保留） */
export const NICE_MIN = -20
export const NICE_MAX = 19

/** POST /monitoring/process/priority req（pid 必填；nice 为 -20~19 的整数，越界 AUTH_012 逐字段） */
export interface ProcessPriorityBody {
  pid: number
  nice: number
}

/** 成功 data：niceBefore=调整前 nice（取自最新一轮 TOP 清单，取不到为 null——Gate 1 订正 I-01 additive） */
export interface ProcessPriorityResult {
  pid: number
  nice: number
  niceBefore: number | null
}

/** nice 取值合法：-20~19 的整数（null / 非整数 / 越界均不合法）；类型守卫——通过后收窄为 number */
export function niceInRange(nice: number | null | undefined): nice is number {
  return typeof nice === 'number' && Number.isInteger(nice) && nice >= NICE_MIN && nice <= NICE_MAX
}

/**
 * 调整成功提示（PageSpec Card C-1 取数说明）：niceBefore 优先取响应字段；响应为 null 时回退打开 Modal 时
 * 该行的优先级列原值；仍无则退化为「已把 {name} 的 nice 值调整为 {after}」。
 */
export function prioritySuccessText(
  name: string,
  niceBefore: number | null | undefined,
  niceAfter: number
): string {
  const before = niceBefore ?? null
  return before === null
    ? t('已把 {name} 的 nice 值调整为 {after}', { name, after: niceAfter })
    : t('已把 {name} 的 nice 值从 {before} 调整为 {after}', { name, before, after: niceAfter })
}

/** MON_013 文案（PageSpec 第 1 节：附 data.reason；缺失时仅固定文案） */
export function priorityFailedText(reason: string | null | undefined): string {
  return reason !== null && reason !== undefined && reason !== ''
    ? t('优先级调整失败：{reason}', { reason })
    : MON_ERROR_TEXT['MON_013']
}

/** MON_012 / MON_013 的 data.reason 收窄（非法缺失时 null） */
export function monitorErrorReason(data: unknown): string | null {
  if (typeof data === 'object' && data !== null) {
    const v = (data as Record<string, unknown>).reason
    if (typeof v === 'string' && v !== '') return v
  }
  return null
}

/** 行内「调整优先级」入口是否渲染（admin 分支内再判：canSetPriority 缺失按可操作——v0.8.0 行为） */
export function canAdjustPriority(row: ProcessItem): boolean {
  return row.canSetPriority !== false
}

/** 行内「结束进程」入口是否渲染（canKill 缺失按可操作——v0.8.0 行为） */
export function canKillProcess(row: ProcessItem): boolean {
  return row.canKill !== false
}

/** ---- v0.8.1 B1 监控历史落库：保留设置与长窗口（api v1.5 §4.1.4，ADR-034 / D-11 / D-12 / D-13） ---- */

/** 历史保留天数范围与默认（api 3.4 常量：默认 30，范围 7~365；自定义窗口跨度上限 365 天） */
export const HISTORY_RETENTION_MIN = 7
export const HISTORY_RETENTION_MAX = 365
export const HISTORY_RETENTION_DEFAULT = 30
export const CUSTOM_SPAN_MAX_DAYS = 365
const MS_PER_DAY = 86_400_000
const MS_PER_HOUR = 3_600_000

/** GET /monitoring/history/retention 响应 data（两角色；devices 为 Gate 1 订正 W-01 additive） */
export interface HistoryRetentionData {
  retentionDays: number
  /** 落库最早一分钟（无数据 null） */
  earliestTs: string | null
  /** 监控历史各表占用估算（页数 × 页大小之和，估算值） */
  dataBytes: number | null
  /** 该维度落库明细中出现过的设备清单（disk=磁盘名 / net=网卡名；去重按名称排序；无明细为空数组） */
  devices: { disk: string[]; net: string[] }
  lastCleanupAt: string | null
  /** {deletedRows, error?}；尚未清理为 null */
  lastCleanupInfo: { deletedRows: number; error?: string | null } | null
  updatedAt: string | null
}

export interface HistoryRetentionUpdateReq {
  retentionDays: number
}

export interface HistoryRetentionUpdateResult {
  retentionDays: number
}

/** 保留天数合法：7~365 的整数（服务端 AUTH_012 为权威）；类型守卫——通过后收窄为 number */
export function retentionDaysValid(days: number | null | undefined): days is number {
  return (
    typeof days === 'number' &&
    Number.isInteger(days) &&
    days >= HISTORY_RETENTION_MIN &&
    days <= HISTORY_RETENTION_MAX
  )
}

/** 自定义范围跨度上限（天）= min(保留天数, 365)——保留天数未取到（或小于下限 7，视为无效）时按默认 30 */
export function customSpanMaxDays(retentionDays: number | null | undefined): number {
  if (
    typeof retentionDays !== 'number' ||
    !Number.isFinite(retentionDays) ||
    retentionDays < HISTORY_RETENTION_MIN
  ) {
    return HISTORY_RETENTION_DEFAULT
  }
  return Math.min(Math.floor(retentionDays), CUSTOM_SPAN_MAX_DAYS)
}

/** 自定义范围校验结论（PageSpec 6.2：未选全或非法时不发请求） */
export interface CustomRangeCheck {
  ok: boolean
  /** 本地时间戳 → ISO-8601 UTC 提交值 */
  from: string | undefined
  to: string | undefined
  /** 不合法原因（文案；合法时 null） */
  problem: string | null
}

/** 自定义范围校验：须选全、from < to、跨度 ≤ min(保留天数, 365 天) */
export function checkCustomRange(
  range: [number, number] | null,
  retentionDays: number | null | undefined
): CustomRangeCheck {
  if (range === null || !Number.isFinite(range[0]) || !Number.isFinite(range[1])) {
    return { ok: false, from: undefined, to: undefined, problem: t('请选择起止时间') }
  }
  const [fromMs, toMs] = range
  if (fromMs >= toMs) {
    return { ok: false, from: undefined, to: undefined, problem: t('开始时间须早于结束时间') }
  }
  const maxMs = customSpanMaxDays(retentionDays) * MS_PER_DAY
  if (toMs - fromMs > maxMs) {
    return {
      ok: false,
      from: undefined,
      to: undefined,
      problem: t('时间跨度不能超过 {days} 天', { days: customSpanMaxDays(retentionDays) })
    }
  }
  return { ok: true, from: new Date(fromMs).toISOString(), to: new Date(toMs).toISOString(), problem: null }
}

/**
 * 调小保留天数的预告（PageSpec 6.3 / api 4.1.4：确认框须写明将删除的最早日期）——
 * 输入值小于当前值时返回「保存后，{date} 之前的历史数据会在下一次每日清理时删除，删除后无法恢复。」
 * （date=今天 − 新天数的本地日期）；调大或未变化返回 null。
 */
export function retentionShrinkWarning(
  newDays: number | null | undefined,
  currentDays: number | null | undefined,
  now: Date = new Date()
): string | null {
  if (!retentionDaysValid(newDays) || typeof currentDays !== 'number') return null
  if (newDays >= currentDays) return null
  const cutoff = new Date(now.getFullYear(), now.getMonth(), now.getDate() - newDays)
  const pad = (n: number): string => String(n).padStart(2, '0')
  const date = `${cutoff.getFullYear()}-${pad(cutoff.getMonth() + 1)}-${pad(cutoff.getDate())}`
  return t('保存后，{date} 之前的历史数据会在下一次每日清理时删除，删除后无法恢复。', { date })
}

/** 上次清理失败原因（lastCleanupInfo.error 非空时呈现；否则 null） */
export function retentionCleanupError(
  info: HistoryRetentionData['lastCleanupInfo'] | null | undefined
): string | null {
  const err = info?.error
  return typeof err === 'string' && err !== '' ? t('上次清理失败：{error}', { error: err }) : null
}

/** 降采样步长文案（图下方灰字「每点间隔 {step 人性化}」；缺失或 ≤0 → null 不呈现） */
export function stepIntervalText(step: number | null | undefined): string | null {
  if (typeof step !== 'number' || !Number.isFinite(step) || step <= 0) return null
  if (step % 3600 === 0) return t('每点间隔 {n} 小时', { n: step / 3600 })
  if (step % 60 === 0) return t('每点间隔 {n} 分钟', { n: step / 60 })
  return t('每点间隔 {n} 秒', { n: step })
}

/** 时间窗口起点（ms）：last_custom 取 from；其余按窗口长度自 now 回推；缺失 / 非法 → null */
export function trendWindowStartMs(
  window: MetricWindow,
  from: string | null | undefined,
  now: number = Date.now()
): number | null {
  switch (window) {
    case 'last_1h':
      return now - MS_PER_HOUR
    case 'last_24h':
      return now - MS_PER_DAY
    case 'last_7d':
      return now - 7 * MS_PER_DAY
    case 'last_30d':
      return now - 30 * MS_PER_DAY
    case 'last_custom': {
      if (typeof from !== 'string' || from === '') return null
      const ms = Date.parse(from)
      return Number.isNaN(ms) ? null : ms
    }
  }
}

/**
 * 落库起点文案（PageSpec 6.2 完整性提示；D-12）：窗口起点早于落库最早可回看时间 dataStart 时
 * （窗口前段超出落库范围、确无数据——application-arch S-15-01「超出落库范围的时段无数据并在视图中明示」）
 * 返回「更早的历史没有记录（记录自 {time} 起，保留 {days} 天）」；窗口完全落在落库范围内 → null。
 */
export function dataStartHintText(
  dataStart: string | null | undefined,
  windowStartMs: number | null | undefined,
  retentionDays: number | null | undefined,
  formatTime: (iso: string) => string
): string | null {
  if (typeof dataStart !== 'string' || dataStart === '') return null
  const startMs = Date.parse(dataStart)
  if (Number.isNaN(startMs)) return null
  if (typeof windowStartMs !== 'number' || !Number.isFinite(windowStartMs)) return null
  if (windowStartMs >= startMs) return null // 窗口起点不早于落库起点：窗口内历史完整，无需提示
  const days = retentionDaysValid(retentionDays) ? (retentionDays as number) : HISTORY_RETENTION_DEFAULT
  return t('更早的历史没有记录（记录自 {time} 起，保留 {days} 天）', {
    time: formatTime(dataStart),
    days
  })
}

/** ---- v0.8.1 B1 告警通知渠道（api v1.5 §4.5，ADR-036；机密只写不回显 I-19） ---- */

/** SMTP 加密方式（缺省 starttls） */
export type NotifySmtpEncryption = 'none' | 'starttls' | 'ssl' | 'auto'

export interface NotifySmtpConfig {
  host: string
  /** 1..65535 */
  port: number
  encryption: NotifySmtpEncryption
  username: string
  from: string
  /** 邮箱列表 ≤20 */
  recipients: string[]
}

export interface NotifyWebhookConfig {
  /** 须 https */
  url: string
  /** 缺省 POST */
  method: 'GET' | 'POST'
}

/** wecom / dingtalk / feishu：无非机密配置字段（空对象） */
export type NotifyBotConfig = Record<string, never>

export interface NotifyTelegramConfig {
  chatId: string
}

export type NotifyChannelConfig =
  | NotifySmtpConfig
  | NotifyWebhookConfig
  | NotifyBotConfig
  | NotifyTelegramConfig

export interface NotifySmtpSecret {
  password: string
}

/** 自定义请求头（键值对；可空） */
export interface NotifyWebhookSecret {
  headers: Record<string, string>
}

export interface NotifyWecomSecret {
  /** 机器人 Webhook 地址（须 https） */
  webhookUrl: string
}

export interface NotifyBotSecret {
  webhookUrl: string
  /** 签名密钥（可选） */
  signSecret?: string
}

export interface NotifyTelegramSecret {
  botToken: string
}

export type NotifyChannelSecret =
  | NotifySmtpSecret
  | NotifyWebhookSecret
  | NotifyBotSecret
  | NotifyTelegramSecret

/** 渠道清单项 / 详情（GET list / detail；config 只含非机密字段，机密以 secretSet 布尔表达） */
export interface NotifyChannel {
  id: number
  name: string
  type: NotifyChannelType
  enabled: boolean
  /** 绑定的告警规则标识；空数组=全部规则 */
  ruleIds: number[]
  /** 告警解除时是否发送恢复通知 */
  notifyRecover: boolean
  config: NotifyChannelConfig
  secretSet: boolean
  createdAt: string
  updatedAt: string
}

export interface NotifyChannelListData {
  items: NotifyChannel[]
}

/** POST create req（按类型字段矩阵整体提交 config 与 secret） */
export interface NotifyChannelCreateReq {
  name: string
  type: NotifyChannelType
  enabled: boolean
  ruleIds: number[]
  notifyRecover: boolean
  config: NotifyChannelConfig
  secret: NotifyChannelSecret
}

/** POST update req（type 不在请求体——创建后不可改；secret 省略或空对象=保持原密文） */
export interface NotifyChannelUpdateReq {
  channelId: number
  name: string
  enabled: boolean
  ruleIds: number[]
  notifyRecover: boolean
  config: NotifyChannelConfig
  secret?: NotifyChannelSecret
}

/** POST test data（同步发送一条测试消息；无论成败均追加一条 kind=test 的发送记录） */
export interface NotifyChannelTestResult {
  success: boolean
  durationMs: number
  httpStatus: number | null
  error: string | null
}

/** 机密字段定义（按类型字段矩阵；https=true 的字段地址须以 https 开头） */
export interface NotifySecretField {
  key: string
  required: boolean
  https: boolean
}

/** 各类型的机密字段矩阵（api §4.5.1 字段矩阵的机密列；wecom/dingtalk/feishu 的 webhookUrl 内含机器人密钥） */
export const NOTIFY_SECRET_FIELDS: Readonly<Record<NotifyChannelType, ReadonlyArray<NotifySecretField>>> = {
  smtp: [{ key: 'password', required: true, https: false }],
  webhook: [{ key: 'headers', required: false, https: false }],
  wecom: [{ key: 'webhookUrl', required: true, https: true }],
  dingtalk: [
    { key: 'webhookUrl', required: true, https: true },
    { key: 'signSecret', required: false, https: false }
  ],
  feishu: [
    { key: 'webhookUrl', required: true, https: true },
    { key: 'signSecret', required: false, https: false }
  ],
  telegram: [{ key: 'botToken', required: true, https: false }]
}

/** 渠道上限（api 3.4 常量：渠道上限 10 条，MON_010） */
export const NOTIFY_CHANNEL_MAX = 10
/** SMTP 收件人上限（字段矩阵：邮箱列表 ≤20） */
export const NOTIFY_RECIPIENTS_MAX = 20
/** 名称长度上限（字段矩阵：≤64 字符） */
export const NOTIFY_NAME_MAX = 64

/** 读取机密字段值（表单对象 → 文本；对象值〔headers〕与非字符串按空处理） */
function secretText(secret: NotifyChannelSecret | null | undefined, key: string): string {
  if (secret === null || secret === undefined) return ''
  const v = (secret as unknown as Record<string, unknown>)[key]
  return typeof v === 'string' ? v.trim() : ''
}

/** 是否填写了任一机密字段（I-19：只要填写了任一，须把该类型必填机密字段填全） */
export function notifySecretAnyFilled(
  secret: NotifyChannelSecret | null | undefined,
  type: NotifyChannelType
): boolean {
  if (secret === null || secret === undefined) return false
  const fields = NOTIFY_SECRET_FIELDS[type]
  if (fields.some((f) => secretText(secret, f.key) !== '')) return true
  // webhook 自定义请求头：键值对任一非空即视为填写
  if (type === 'webhook') {
    const headers = (secret as NotifyWebhookSecret).headers
    return typeof headers === 'object' && headers !== null && Object.keys(headers).length > 0
  }
  return false
}

/** 机密字段缺失文案：填写了任一机密字段但必填项不全时返回提示（否则 null） */
export function notifySecretIncompleteProblem(
  secret: NotifyChannelSecret | null | undefined,
  type: NotifyChannelType
): string | null {
  if (!notifySecretAnyFilled(secret, type)) return null
  const missing = NOTIFY_SECRET_FIELDS[type].filter((f) => f.required && secretText(secret, f.key) === '')
  return missing.length > 0 ? t('请填写该渠道类型的全部必填机密字段') : null
}

/** 新建渠道时机密必填项校验（secret 必填齐全，api I-18） */
export function notifySecretRequiredProblem(
  secret: NotifyChannelSecret | null | undefined,
  type: NotifyChannelType
): string | null {
  const missing = NOTIFY_SECRET_FIELDS[type].filter((f) => f.required && secretText(secret, f.key) === '')
  return missing.length > 0 ? t('请填写该渠道类型的全部必填机密字段') : null
}

/** 机密地址须 https：首个不以 https:// 开头的 https 字段 → 字段名；否则 null */
export function notifySecretHttpsProblem(
  secret: NotifyChannelSecret | null | undefined,
  type: NotifyChannelType
): string | null {
  if (secret === null || secret === undefined) return null
  for (const f of NOTIFY_SECRET_FIELDS[type]) {
    const text = secretText(secret, f.key)
    if (f.https && text !== '' && !/^https:\/\//i.test(text)) return f.key
  }
  return null
}

/** Webhook 地址须 https（config.url） */
export function isHttpsUrl(url: string | null | undefined): boolean {
  return typeof url === 'string' && /^https:\/\//i.test(url.trim())
}

/** 请求头键值对行（表单动态行）↔ 机密 headers 对象 */
export interface HeaderRow {
  key: string
  value: string
}

export function headersToRows(headers: Record<string, string> | null | undefined): HeaderRow[] {
  if (typeof headers !== 'object' || headers === null) return []
  return Object.entries(headers).map(([key, value]) => ({ key, value }))
}

/** 键值对行 → headers 对象：键去首尾空白，空键行忽略（值原样保留） */
export function rowsToHeaders(rows: ReadonlyArray<HeaderRow>): Record<string, string> {
  const out: Record<string, string> = {}
  for (const row of rows) {
    const key = row.key.trim()
    if (key !== '') out[key] = row.value
  }
  return out
}

/** ---- v0.8.1 B1 通知发送记录（api v1.5 §4.6；只读台账，保留 30 天每日清理） ---- */

export interface NotifyLogItem {
  id: number
  kind: NotifyEventKind | string
  channelId: number
  /** 渠道写入时快照（渠道删除不级联，I-11） */
  channelName: string
  channelType: NotifyChannelType | string
  /** 渠道已删除（读时派生） */
  channelDeleted: boolean
  /** kind=test 为 null */
  ruleId: number | null
  ruleLabel: string | null
  status: NotifySendStatus | string
  /** 实际尝试次数（1~3；测试消息恒为 1） */
  attempts: number
  /** HTTP 类渠道的响应状态码；SMTP 为 null */
  httpStatus: number | null
  errorSummary: string | null
  durationMs: number
  createdAt: string
}

export interface NotifyLogListQuery {
  channelId?: number
  status?: NotifySendStatus
  kind?: NotifyEventKind
  from?: string
  to?: string
  page: number
  pageSize: number
}

export interface NotifyLogListData {
  items: NotifyLogItem[]
  total: number
}
