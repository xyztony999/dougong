/**
 * serviceStore —— PageSpec 第 1 节声明的跨页面共享状态：
 * units/total/generatedAt/listParams/unitDetail/inFlightSet（含属性 Drawer 态）；
 * v0.7 C3 +日志页签态（logLines/logRows/logNextCursor/logFollowing/logLoading/logError/
 * logErrorReason/logLoadedFor/logTimer/logSeq）。
 *
 * 刷新纪律（api D-03 + PageSpec 第 2 节）：手动 + 操作驱动，列表无自动轮询；动作成功以响应内
 * 操作后快照直更该行 + generatedAt 更新为响应时刻，不整表重拉；页面卸载 resetView() 清理
 * Drawer/inFlight 状态。SVC_008 → listUnavailable=true 且清空数据（I-01 不显示过期数据）。
 *
 * 日志跟随（v0.7，api D-11 + PageSpec 6.1 跟随纪律——本模块唯一的定时请求）：
 * 开=立即续取一次后每 2s 带 afterCursor 轮询续读（不建 WebSocket/长连接）；请求在途不重入；
 * 迟到响应按请求序号丢弃（切换服务/关闭抽屉防串扰）；document.hidden 暂停、恢复可见立即续取；
 * 停止条件=关闭开关/切回「属性」页签/关闭 Drawer/打开另一个服务/页面卸载（定时器与
 * visibilitychange 监听配对清理，onUnmounted → resetView）；同一服务再次进入沿用已加载内容。
 */
import { ref } from 'vue'
import { defineStore } from 'pinia'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { unitDetail as fetchUnitDetail, unitList, unitLogs } from '@/api/service'
import { isServiceActiveState } from '@/types/enums'
import type { ServiceActiveState } from '@/types/enums'
import type {
  LogTailLines,
  LogViewRow,
  ServiceUnitDetail,
  ServiceUnitItem
} from '@/types/service'
import { SVC_ERROR_TEXT, appendLogRows, nextAfterCursor, resetLogRows } from '@/types/service'

/** 列表查询条件（PageSpec 4.1：参数变更即触发 unitList） */
export interface ServiceListParams {
  state: ServiceActiveState[]
  search: string
}

/** 日志实时跟随轮询间隔（api D-11：前端约 2s 一次续读；集中常量管理，monitoring 先例） */
export const LOG_FOLLOW_INTERVAL = 2000

/** Drawer 错误态：SVC_003 服务不存在 / SVC_008 通道不可用（PageSpec 第 6 节） */
export type DetailError = 'notfound' | 'unavailable' | null

/** 动作成功响应的行级直更补丁（generatedAt 同步更新为响应时刻） */
export interface UnitRowPatch {
  name: string
  activeState?: ServiceActiveState
  subState?: string
  enabledState?: string
}

/** ---- 日志读取失败分流（v0.7 C3；PageSpec 6.1 跟随纪律「续取失败」行） ---- */

/**
 * 日志失败去向：unavailable=SVC_009 页签内提示 + 服务端原因并停止跟随 /
 * notfound=SVC_003 服务已不存在并停止 / forbidden=AUTH_008 续取被拒（清空已加载内容）/
 * network=网络中断（保留已加载内容）。副作用（停止跟随、清空、页签内 Alert）由 store 落地。
 */
export type LogErrorKind = 'unavailable' | 'notfound' | 'forbidden' | 'network'

export interface LogErrorRoute {
  kind: LogErrorKind
  /** SVC_009 服务端原因（data.reason 固定文案，实现约定 ①；缺失回退包络 message）；其余为 null */
  reason: string | null
}

/** SVC_009 data.reason 收窄（ApiError.data 为 unknown；reason 为非空 string 才采用） */
function logReason(err: ApiError): string {
  const d = err.data
  if (typeof d === 'object' && d !== null && 'reason' in d) {
    const reason = (d as { reason?: unknown }).reason
    if (typeof reason === 'string' && reason !== '') return reason
  }
  return err.message
}

/** 日志读取失败分流（分支序=SVC_009 → SVC_003 → AUTH_008 → 其余按网络中断；非 ApiError 同网络） */
export function routeLogError(e: unknown): LogErrorRoute {
  if (!(e instanceof ApiError)) return { kind: 'network', reason: null }
  if (e.is('SVC_009')) return { kind: 'unavailable', reason: logReason(e) }
  if (e.is('SVC_003')) return { kind: 'notfound', reason: null }
  // 续取被拒（v1.2 D-12：跟随的每次续取独立鉴权）——全局拦截器已统一提示，页签内不再重复弹
  if (e.is('AUTH_008')) return { kind: 'forbidden', reason: null }
  return { kind: 'network', reason: null }
}

export const useServiceStore = defineStore('service', () => {
  /** ---- 列表（进入页面/刷新按钮/参数变更拉取） ---- */
  const units = ref<ServiceUnitItem[]>([])
  const total = ref(0)
  const generatedAt = ref<string | null>(null)
  const listLoading = ref(false)
  /** SVC_008 页面级横幅开关（true=表格区域不渲染） */
  const listUnavailable = ref(false)
  /** SVC_002 兜底文案（正常 UI 不可达；store 无 Message 上下文，页面 watch 提示——monitoring 先例） */
  const listBizError = ref<string | null>(null)
  const listParams = ref<ServiceListParams>({ state: [], search: '' })

  /** ---- 属性 Drawer（打开时刻快照，不自动刷新——PageSpec 第 6 节） ---- */
  const drawerOpen = ref(false)
  const drawerName = ref<string | null>(null)
  const unitDetail = ref<ServiceUnitDetail | null>(null)
  const detailLoading = ref(false)
  const detailError = ref<DetailError>(null)

  /** ---- 行级在途互斥（PageSpec 4.3：该行全部操作按钮与自启开关置 loading/禁用） ---- */
  const inFlightSet = ref<ReadonlySet<string>>(new Set<string>())

  /** ---- 日志页签（v0.7 C3；PageSpec 第 1 节 store 声明 + 6.1 控件条与跟随纪律） ---- */

  /** 行数档位（PageSpec 6.1 控件条；api LOG_TAIL_OPTIONS 默认 200） */
  const logLines = ref<LogTailLines>(200)
  /** 日志区视图行（log=日志行 key=cursor；gap=「中间部分日志未显示」分隔行） */
  const logRows = ref<LogViewRow[]>([])
  /** 上次响应的续取位置标识（null=尾部读取无条目，续取省略 afterCursor——实现约定 ③） */
  const logNextCursor = ref<string | null>(null)
  /** 实时跟随开关（false=停止续取，保留已加载内容） */
  const logFollowing = ref(false)
  /** 首次加载 / 重新加载 / 档位切换的 loading（跟随续取不置位，区域不闪 loading） */
  const logLoading = ref(false)
  /** 页签内错误态（NAlert/NEmpty 呈现；SVC_009 服务端原因附 logErrorReason） */
  const logError = ref<LogErrorKind | null>(null)
  const logErrorReason = ref<string | null>(null)
  /** 已加载内容归属的服务名（同一服务再次进入沿用已加载内容，不重复拉取——PageSpec 6.1） */
  const logLoadedFor = ref<string | null>(null)

  /** 跟随轮询间隔（api D-11 约 2s 一次；计入全局访问频次 D-P24，余量充足） */
  let logTimer: ReturnType<typeof setInterval> | null = null
  /** 请求序号：迟到响应按序号比对后丢弃（切服务/关闭抽屉/重新加载防串扰） */
  let logSeq = 0
  /** 空 cursor 行与分隔行的兜底 key 序号（跨请求连续递增） */
  let logKeySeq = 0
  /** 跟随续取在途标记（上一轮未返回则跳过本轮，PageSpec 6.1 开启跟随行） */
  let logInFlight = false
  let logVisibilityBound = false

  function clearLogTimer(): void {
    if (logTimer !== null) {
      clearInterval(logTimer)
      logTimer = null
    }
  }

  function bindLogVisibility(): void {
    if (logVisibilityBound) return
    document.addEventListener('visibilitychange', handleLogVisibility)
    logVisibilityBound = true
  }

  function unbindLogVisibility(): void {
    if (!logVisibilityBound) return
    document.removeEventListener('visibilitychange', handleLogVisibility)
    logVisibilityBound = false
  }

  /** document.hidden 暂停续取；恢复可见立即续取一次并重启节拍（后台标签页不持续请求） */
  function logVisibilityChange(hidden: boolean): void {
    if (hidden) {
      clearLogTimer()
      return
    }
    if (logFollowing.value && drawerOpen.value) {
      void followTick()
      if (logTimer === null) {
        logTimer = setInterval(() => {
          void followTick()
        }, LOG_FOLLOW_INTERVAL)
      }
    }
  }

  function handleLogVisibility(): void {
    logVisibilityChange(document.hidden)
  }

  /** 失败统一落地：停止跟随（开关回弹到关）；forbidden 另清空已加载内容（PageSpec 6.1 续取被拒行） */
  function applyLogError(e: unknown): void {
    stopLogFollow()
    const route = routeLogError(e)
    logError.value = route.kind
    logErrorReason.value = route.reason
    if (route.kind === 'forbidden') logRows.value = []
  }

  /** 首次进入 / 重新加载 / 切换档位：重取最近 N 行（读取位置重置；跟随状态保持） */
  async function loadLogs(): Promise<void> {
    const name = drawerName.value
    if (name === null || logLoading.value) return
    logLoading.value = true
    logError.value = null
    logErrorReason.value = null
    const seq = ++logSeq // 停止在途续取：在途响应按序号作废（PageSpec 6.1 切换档位行）
    try {
      const data = await unitLogs(name, { lines: logLines.value })
      if (seq !== logSeq || drawerName.value !== name || !drawerOpen.value) return // 迟到响应丢弃
      const r = resetLogRows(data.entries, logKeySeq)
      logKeySeq = r.seq
      logRows.value = r.rows
      logNextCursor.value = data.nextCursor
      logLoadedFor.value = name
    } catch (e) {
      if (seq !== logSeq) return
      applyLogError(e)
    } finally {
      logLoading.value = false
    }
  }

  /** 跟随续取一次（带 afterCursor 续读；在途不重入；总行数按档位裁剪） */
  async function followTick(): Promise<void> {
    if (!logFollowing.value || !drawerOpen.value || drawerName.value === null || logInFlight) return
    const name = drawerName.value
    const after = nextAfterCursor(logNextCursor.value)
    const seq = ++logSeq
    logInFlight = true
    try {
      const data = await unitLogs(name, { lines: logLines.value, afterCursor: after })
      if (seq !== logSeq || drawerName.value !== name || !drawerOpen.value) return // 迟到响应丢弃
      const r = appendLogRows(logRows.value, data.entries, {
        truncated: data.truncated === true,
        gapKey: `gap-${++logKeySeq}`,
        cap: logLines.value,
        seqStart: logKeySeq
      })
      logKeySeq = r.seq
      logRows.value = r.rows
      logNextCursor.value = data.nextCursor
      logError.value = null
      logErrorReason.value = null
    } catch (e) {
      if (seq !== logSeq) return
      applyLogError(e)
    } finally {
      logInFlight = false
    }
  }

  /** 停止跟随（清除定时器与隐藏页监听；开关回弹到关；保留已加载内容） */
  function stopLogFollow(): void {
    clearLogTimer()
    unbindLogVisibility()
    logFollowing.value = false
  }

  /** 实时跟随开关：开=立即续取一次，其后每 2s 一次（PageSpec 6.1 开启跟随行） */
  function setLogFollowing(on: boolean): void {
    if (on) {
      if (logFollowing.value || drawerName.value === null) return
      logFollowing.value = true
      bindLogVisibility()
      void followTick()
      if (logTimer === null) {
        logTimer = setInterval(() => {
          void followTick()
        }, LOG_FOLLOW_INTERVAL)
      }
    } else {
      stopLogFollow()
    }
  }

  /** 切到「日志」页签：首次进入才请求；同一服务再次进入沿用已加载内容，不重复拉取 */
  function onLogTabOpened(): void {
    const name = drawerName.value
    if (name === null) return
    if (logLoadedFor.value === name) return
    void loadLogs()
  }

  /** 行数档位变更：重新加载最近 N 行（丢弃已追加内容、读取位置重置、跟随状态保持） */
  function setLogLines(n: LogTailLines): void {
    if (n === logLines.value) return
    logLines.value = n
    void loadLogs()
  }

  /** 「重新加载」按钮 / 网络错误「重试」：以当前档位重取（读取位置重建基线） */
  function reloadLogs(): void {
    void loadLogs()
  }

  /** 日志页签全部状态复位（切换服务 / 页面卸载；使在途响应按序号作废） */
  function resetLogContent(): void {
    stopLogFollow()
    logRows.value = []
    logNextCursor.value = null
    logError.value = null
    logErrorReason.value = null
    logLoading.value = false
    logLoadedFor.value = null
    logLines.value = 200
    logSeq += 1
  }

  async function loadList(): Promise<void> {
    if (listLoading.value) return // 刷新按钮 loading 防抖
    listLoading.value = true
    listUnavailable.value = false
    listBizError.value = null
    try {
      const data = await unitList({
        state:
          listParams.value.state.length > 0 ? listParams.value.state.join(',') : undefined,
        search: listParams.value.search
      })
      units.value = data.items
      total.value = data.total
      generatedAt.value = data.generatedAt
    } catch (e) {
      if (e instanceof ApiError && e.is('SVC_008')) {
        listUnavailable.value = true
        units.value = []
        total.value = 0
        generatedAt.value = null
      } else if (e instanceof ApiError && e.is('SVC_002')) {
        listBizError.value = SVC_ERROR_TEXT['SVC_002'] ?? t('参数非法')
      }
      // 其余（网络等）已由 http 拦截器统一提示
    } finally {
      listLoading.value = false
    }
  }

  function setStateFilter(states: ServiceActiveState[]): void {
    listParams.value.state = [...states]
    void loadList()
  }

  function setSearch(term: string): void {
    listParams.value.search = term
    void loadList()
  }

  /** SVC_008（动作路径归一为页面级横幅 + 清空过期数据，I-01） */
  function markListUnavailable(): void {
    listUnavailable.value = true
    units.value = []
    total.value = 0
    generatedAt.value = null
  }

  function setInFlight(name: string): void {
    const next = new Set(inFlightSet.value)
    next.add(name)
    inFlightSet.value = next
  }

  function releaseInFlight(name: string): void {
    const next = new Set(inFlightSet.value)
    next.delete(name)
    inFlightSet.value = next
  }

  function isInFlight(name: string): boolean {
    return inFlightSet.value.has(name)
  }

  /** 动作成功：响应快照直更该行（不整表重拉，D-03）+ generatedAt=响应时刻 */
  function applySnapshot(patch: UnitRowPatch): void {
    const row = units.value.find((u) => u.name === patch.name)
    if (row !== undefined) {
      if (patch.activeState !== undefined) row.activeState = patch.activeState
      if (patch.subState !== undefined) row.subState = patch.subState
      if (patch.enabledState !== undefined) row.enabledState = patch.enabledState
    }
    generatedAt.value = new Date().toISOString()
  }

  /** SVC_007：行数据以响应实际终态直更（透传 string，非三态不入行——防御收窄） */
  function applyActiveStateRaw(name: string, raw: string): void {
    if (!isServiceActiveState(raw)) return
    applySnapshot({ name, activeState: raw })
  }

  /** ---- Drawer ---- */

  async function loadDetail(name: string): Promise<void> {
    detailLoading.value = true
    detailError.value = null
    unitDetail.value = null
    try {
      const data = await fetchUnitDetail(name)
      if (!drawerOpen.value) return // 关闭后到达的迟到响应不写入
      unitDetail.value = data
    } catch (e) {
      if (e instanceof ApiError) {
        if (e.is('SVC_003')) detailError.value = 'notfound'
        else if (e.is('SVC_008')) detailError.value = 'unavailable'
      }
      // SVC_001（名称形态）正常 UI 不可达（name 恒来自列表投影）；其余由拦截器提示
    } finally {
      detailLoading.value = false
    }
  }

  function openDrawer(name: string): void {
    // 打开另一个服务：日志内容与读取位置重置（旧服务的日志不带入、跟随即停——PageSpec 6.1 停止条件）
    if (logLoadedFor.value !== name) resetLogContent()
    drawerOpen.value = true
    drawerName.value = name
    void loadDetail(name)
  }

  /** Drawer 头部「刷新」图标按钮：重拉 unitDetail（快照不自动刷新） */
  function refreshDetail(): void {
    if (drawerName.value !== null) void loadDetail(drawerName.value)
  }

  function closeDrawer(): void {
    stopLogFollow() // 关闭抽屉即停（PageSpec 6.1 停止条件；内容保留供同一服务再次进入沿用）
    drawerOpen.value = false
    drawerName.value = null
    unitDetail.value = null
    detailError.value = null
    detailLoading.value = false
  }

  /** 页面卸载：清理 Drawer/inFlight 状态与日志页签全部状态（PageSpec 第 2 节刷新纪律末行） */
  function resetView(): void {
    closeDrawer()
    resetLogContent()
    inFlightSet.value = new Set<string>()
  }

  return {
    units,
    total,
    generatedAt,
    listLoading,
    listUnavailable,
    listBizError,
    listParams,
    drawerOpen,
    drawerName,
    unitDetail,
    detailLoading,
    detailError,
    inFlightSet,
    loadList,
    setStateFilter,
    setSearch,
    markListUnavailable,
    setInFlight,
    releaseInFlight,
    isInFlight,
    applySnapshot,
    applyActiveStateRaw,
    openDrawer,
    refreshDetail,
    closeDrawer,
    resetView,
    // ---- 日志页签（v0.7 C3） ----
    logLines,
    logRows,
    logNextCursor,
    logFollowing,
    logLoading,
    logError,
    logErrorReason,
    logLoadedFor,
    onLogTabOpened,
    setLogLines,
    setLogFollowing,
    stopLogFollow,
    reloadLogs,
    logVisibilityChange
  }
})
