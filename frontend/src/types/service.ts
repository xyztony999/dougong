/**
 * service-mgmt API 类型 —— 与 api-service-mgmt.md v1.2 4.1.4 对齐（唯一事实源）。
 * 投影条目字段（列表/属性/动作响应共同数据源，4.1.1 字段清单）：
 * - enabledState/subState/loadState 为 systemd 透传 string（D-04；enabledState 可含 static
 *   等非两态值 ⚠️A14/D-05——展示走 dictItem 兜底原值灰字）；
 * - activeState 为三态枚举（service_active_state 定稿）；
 * - canOperate/canToggleAutostart/canViewLogs 为服务端权威计算布尔（I-07：前端不自行推断；
 *   v1.2 +canViewLogs——admin 恒 true，readonly=未命中应用单元前缀，D-12）。
 * 无分页（D-02 全量返回，total=过滤后条数）；generatedAt=投影生成时刻（数据新旧可辨识）。
 */
import { translatedRecord } from '@/i18n'
import type { ServiceActiveState, UnitType } from './enums'

/** 列表条目（list items；不含 description——单点 detail 承载，载荷考虑） */
export interface ServiceUnitItem {
  /** unit 全名（如 nginx.service），投影标识与动作寻址（D-09） */
  name: string
  unitType: UnitType
  activeState: ServiceActiveState
  /** 运行细分透传（running/exited/waiting…，跨类型不统一，D-04 原值展示） */
  subState: string
  /** 自启状态透传（两态主轴 enabled/disabled，可含 static 等，⚠️A14/D-05） */
  enabledState: string
  /** 服务端计算：unitType==service（操作入口判定，D-05） */
  canOperate: boolean
  /** 服务端计算：canOperate ∧ enabledState∈两态（⚠️A14；readonly 恒不渲染开关） */
  canToggleAutostart: boolean
  /**
   * 服务端计算（v1.2 用户裁决 1，D-12）：当前会话角色可否查看该单元日志——
   * 「日志」页签是否渲染的唯一依据（admin 恒 true；readonly 对应用管理创建的服务为 false）；
   * 前端不根据名称自行判断、不内置任何名称前缀
   */
  canViewLogs: boolean
}

/** GET /services/unit/list 响应 data */
export interface ServiceUnitListData {
  items: ServiceUnitItem[]
  total: number
  generatedAt: string
}

/** GET /services/unit/detail 响应 data（含 description/loadState，可 null） */
export interface ServiceUnitDetail extends ServiceUnitItem {
  description: string | null
  loadState: string | null
}

/** POST start/stop/restart 成功 data：操作后投影快照（免二次查询，D-03） */
export interface ServiceUnitActionResult {
  name: string
  activeState: ServiceActiveState
  subState: string
  enabledState: string
}

/** POST enable/disable 成功 data：{name, enabledState}（刷新值） */
export interface ServiceUnitEnableResult {
  name: string
  enabledState: string
}

/** SVC_007 data：{name, reason, activeState}——结果 Modal 渲染失败原因 + 实际终态（api 3.4） */
export interface ServiceUnitFailResult {
  name: string
  reason: string
  /** 后端可为 null（调用期拒绝无终态，dto.go ActionFailureData.ActiveState *string）——null 时 Modal 展示「—」（Gate 2 I1 修复）；非 null 透传 string，非三态经 dictItem 兜底（防御收窄） */
  activeState: string | null
}

/**
 * SVC_001~008 错误文案（PageSpec 第 1 节错误处理，逐条对应 api 3.4）：
 * 001/002/004/005=「参数非法」兜底（正常 UI 由控件与权威布尔约束不可达）；
 * 003/006/007/008 为行为分支文案（SVC_007 Modal / SVC_008 页面横幅在其处理路径引用）。
 */
export const SVC_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  SVC_001: '参数非法',
  SVC_002: '参数非法',
  SVC_003: '该服务已不存在（可能已被卸载）',
  SVC_004: '参数非法',
  SVC_005: '参数非法',
  SVC_006: '操作仍在执行，请稍后刷新列表确认结果',
  SVC_007: '操作失败',
  SVC_008: 'systemd 不可用，无法获取服务列表'
})

/** ---- 服务日志（v0.7 C3，api 4.1.4 GET /services/unit/logs） ---- */

/** 行数档位（api LOG_TAIL_OPTIONS；默认 200） */
export const LOG_TAIL_OPTIONS = [200, 500, 1000] as const
export type LogTailLines = (typeof LOG_TAIL_OPTIONS)[number]

/** 单条日志（entries 按时间升序；cursor=日志读取位置标识，只透传不解析不展示——渲染 key 用它） */
export interface ServiceLogEntry {
  ts: string
  message: string
  cursor: string
}

/** GET /services/unit/logs 响应 data */
export interface ServiceUnitLogsData {
  name: string
  lines: number
  entries: ServiceLogEntry[]
  /** 最后一条的读取位置标识；无条目时原样回传入参值，无入参值且无条目 → null（实现约定 ③） */
  nextCursor: string | null
  /** 续读时新增条目超过 lines（只返回了最新部分）→ 中间插入「中间部分日志未显示」分隔行 */
  truncated: boolean
  generatedAt: string
}

/**
 * 续取参数决策（api 4.1.4 实现约定 ③）：nextCursor 非 null 时续取携带 afterCursor=nextCursor；
 * 为 null（尾部读取无条目）时省略 afterCursor——退化为尾部读取，重新建立读取位置基线。
 */
export function nextAfterCursor(nextCursor: string | null | undefined): string | undefined {
  return nextCursor === null || nextCursor === undefined || nextCursor === ''
    ? undefined
    : nextCursor
}

/** 日志区视图行：log=日志行（key=cursor）；gap=截断分隔行（「中间部分日志未显示」，不参与时间列） */
export interface LogViewRow {
  kind: 'log' | 'gap'
  key: string
  ts: string
  message: string
}

export interface LogRowsResult {
  rows: LogViewRow[]
  /** 空 cursor 兜底 key 的序号（跨次调用连续递增，避免空 cursor 行之间 key 撞车） */
  seq: number
}

/** entries → 视图行（key=cursor；cursor 为空的异常条目按服务端约定存在——兜底序号 key 防撞车） */
function entryRows(entries: ServiceLogEntry[], seqStart: number): LogRowsResult {
  const rows: LogViewRow[] = []
  let seq = seqStart
  for (const e of entries) {
    if (e.cursor !== '') {
      rows.push({ kind: 'log', key: e.cursor, ts: e.ts, message: e.message })
    } else {
      seq += 1
      rows.push({ kind: 'log', key: `nocursor-${seq}`, ts: e.ts, message: e.message })
    }
  }
  return { rows, seq }
}

/** 尾部读取 / 重新加载 / 切换档位：行整体替换，不保留分隔行（读取位置重置） */
export function resetLogRows(entries: ServiceLogEntry[], seqStart = 0): LogRowsResult {
  return entryRows(entries, seqStart)
}

/**
 * 跟随续取追加（PageSpec 6.1 日志区）：truncated=true 在追加位置插入分隔行；
 * 总行数（含分隔行）超出档位从最旧端丢弃（与 tail -n 语义一致；1000 行档位单次响应
 * 上限约 4 MiB，渲染按此上限设计——实现约定 ④）。
 */
export function appendLogRows(
  prev: LogViewRow[],
  entries: ServiceLogEntry[],
  opts: { truncated: boolean; gapKey: string; cap: number; seqStart: number }
): LogRowsResult {
  const { rows, seq } = entryRows(entries, opts.seqStart)
  const next: LogViewRow[] = opts.truncated
    ? [...prev, { kind: 'gap', key: opts.gapKey, ts: '', message: '' }]
    : [...prev]
  next.push(...rows)
  while (next.length > opts.cap) next.shift()
  return { rows: next, seq }
}
