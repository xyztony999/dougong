/**
 * migrationStore —— 迁移模块跨区块共享状态（PageSpec migration 第 1 节声明 Pinia）：
 * 预览清单（previewData/scannedAt）、任务列表与缓存、当前任务详情（Drawer 观测）、
 * 标准版候选与预检结果、清理预览与清理记录、`inFlightTaskId`/`runningTaskId`、轮询句柄。
 *
 * 关键纪律（PageSpec 第 2 节刷新纪律 / 第 8 节 #11 / D4-3）：
 * - 在途状态全页单一来源：`inFlightTaskId`（来自任意一次 migrationTaskList 响应）+
 *   `migrationTaskDetail` 2s 轮询（与任务详情 Drawer 共用同一轮询句柄，不重复起定时器）；
 * - 轮询仅对 `pending`/`running` 任务进行，终态（succeeded/partial/failed）即停；
 *   关闭 Drawer / 切换任务 / 页面卸载清理定时器（stopPoll）；
 * - 终态跃迁（在途→终态）时：清在途标记、`terminalEpoch++`（页面据此重拉当前页签数据）、
 *   重拉任务列表（`lastTaskQuery`）；
 * - 无 SSE / 无 WebSocket / 无常驻定时器；预览/切换/清理均无自动轮询（手动 + 写后刷新）；
 * - 两角色共享读取：store 不按角色过滤数据（readonly 负空间由视图层不渲染写入口承载）。
 */
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { ApiError } from '@/api/http'
import {
  migrationCleanupPreview,
  migrationPreviewDetail,
  migrationPreviewList,
  migrationSwitchList,
  migrationSwitchPreview,
  migrationTaskDetail,
  migrationTaskList
} from '@/api/migration'
import { t } from '@/i18n'
import { migReasonOf } from '@/types/migration'
import type {
  MigrationCleanupPreviewData,
  MigrationItem,
  MigrationPreviewListData,
  MigrationPreviewListQuery,
  MigrationSwitchCandidate,
  MigrationSwitchPreviewData,
  MigrationTaskAction,
  MigrationTaskDetail,
  MigrationTaskListData,
  MigrationTaskListQuery,
  MigrationTaskSummary,
  MigrationTaskStatus
} from '@/types/migration'
import type { EnvType } from '@/types/enums'
import { MIGRATION_POLL_INTERVAL_MS, MIGRATION_TASK_PAGE_SIZE_DEFAULT, isMigrationTaskInFlight, latestSwitchRollbackTask } from '@/types/migration'

/** 加载失败留痕（页面按 code 分流：MIG_023 页级 NResult / MIG_024 可重试 / 其他 NResult） */
export interface MigrationLoadError {
  code: string
  message: string
  reason: string | null
}

function toLoadError(e: unknown): MigrationLoadError {
  if (e instanceof ApiError) {
    return { code: e.code, message: e.message, reason: migReasonOf(e.data) }
  }
  return {
    code: 'NETWORK_ERROR',
    message: e instanceof Error && e.message !== '' ? e.message : t('加载失败'),
    reason: null
  }
}

export const useMigrationStore = defineStore('migration', () => {
  /* ---------------- 平台不支持（MIG_023 页级） ---------------- */

  const platformUnsupported = ref(false)
  const platformReason = ref<string | null>(null)

  function notePlatform(e: unknown): boolean {
    if (e instanceof ApiError && e.is('MIG_023')) {
      platformUnsupported.value = true
      platformReason.value = migReasonOf(e.data) ?? e.message
      return true
    }
    return false
  }

  function clearPlatform(): void {
    platformUnsupported.value = false
    platformReason.value = null
  }

  /** 组件侧捕获到 MIG_023 时登记页级「当前环境不支持迁移」（弹层内写请求） */
  function noteError(e: unknown): void {
    notePlatform(e)
  }

  /* ---------------- 迁移预览（进入/筛选/重新扫描拉取，无自动轮询） ---------------- */

  const previewData = ref<MigrationPreviewListData | null>(null)
  const previewLoading = ref(false)
  const previewError = ref<MigrationLoadError | null>(null)

  async function loadPreview(q: MigrationPreviewListQuery = {}): Promise<void> {
    previewLoading.value = true
    previewError.value = null
    try {
      const data = await migrationPreviewList(q)
      previewData.value = data
      clearPlatform()
    } catch (e) {
      previewError.value = toLoadError(e)
      notePlatform(e)
    } finally {
      previewLoading.value = false
    }
  }

  /** 迁移预览返回的 runningTaskId（在途提示与写入口禁用判据之一） */
  const runningTaskId = computed(() => previewData.value?.runningTaskId ?? null)

  /* ---------------- 项详情（打开时按 itemId 拉一次，不缓存不轮询） ---------------- */

  const itemDetail = ref<MigrationItem | null>(null)
  const itemDetailLoading = ref(false)
  const itemDetailError = ref<MigrationLoadError | null>(null)

  async function loadPreviewDetail(itemId: string): Promise<void> {
    itemDetailLoading.value = true
    itemDetailError.value = null
    itemDetail.value = null
    try {
      const data = await migrationPreviewDetail(itemId)
      itemDetail.value = data.item
    } catch (e) {
      itemDetailError.value = toLoadError(e)
      notePlatform(e)
    } finally {
      itemDetailLoading.value = false
    }
  }

  function clearItemDetail(): void {
    itemDetail.value = null
    itemDetailError.value = null
  }

  /* ---------------- 任务台账（进入/筛选/分页/刷新/终态重拉，无自动轮询） ---------------- */

  const tasks = ref<MigrationTaskSummary[]>([])
  const tasksTotal = ref(0)
  const tasksPage = ref(1)
  const tasksPageSize = ref(MIGRATION_TASK_PAGE_SIZE_DEFAULT)
  const tasksGeneratedAt = ref('')
  const tasksLoading = ref(false)
  const tasksError = ref<MigrationLoadError | null>(null)
  let lastTaskQuery: MigrationTaskListQuery = {
    page: 1,
    pageSize: MIGRATION_TASK_PAGE_SIZE_DEFAULT
  }

  /** 在途标记（全页单一来源）：来自任意一次 task/list 响应（全局非筛选维度） */
  const inFlightTaskId = ref<number | null>(null)
  const inFlightAction = ref<MigrationTaskAction | null>(null)
  const inFlightStatus = ref<MigrationTaskStatus | null>(null)
  /** 页头横幅静默轮询到的在途任务详情（不覆盖 Drawer 正在看的任务） */
  const inFlightDetail = ref<MigrationTaskDetail | null>(null)

  /** 数据刷新计数（终态跃迁 / 写操作成功：页面 watch 它重拉当前激活页签数据：预览/标准版切换/残留清理） */
  const refreshEpoch = ref(0)

  function applyInFlightFromList(data: MigrationTaskListData): void {
    const id = data.inFlightTaskId
    const prevId = inFlightTaskId.value
    inFlightTaskId.value = id
    if (id === null) {
      inFlightAction.value = null
      inFlightStatus.value = null
      inFlightDetail.value = null
      return
    }
    if (prevId !== id) {
      inFlightAction.value = null
      inFlightStatus.value = null
      inFlightDetail.value = null
    }
    const summary = data.items.find((it) => it.id === id)
    if (summary !== undefined) {
      inFlightAction.value = summary.action
      inFlightStatus.value = summary.status
    }
  }

  async function loadTasks(q: MigrationTaskListQuery = {}): Promise<void> {
    const query: MigrationTaskListQuery = {
      page: q.page ?? 1,
      pageSize: q.pageSize ?? MIGRATION_TASK_PAGE_SIZE_DEFAULT,
      ...(q.action !== undefined ? { action: q.action } : {}),
      ...(q.status !== undefined ? { status: q.status } : {})
    }
    lastTaskQuery = query
    tasksLoading.value = true
    tasksError.value = null
    try {
      const data = await migrationTaskList(query)
      tasks.value = data.items
      tasksTotal.value = data.total
      tasksPage.value = data.page
      tasksPageSize.value = data.pageSize
      tasksGeneratedAt.value = data.generatedAt
      applyInFlightFromList(data)
      clearPlatform()
      schedulePoll()
    } catch (e) {
      tasksError.value = toLoadError(e)
      notePlatform(e)
    } finally {
      tasksLoading.value = false
    }
  }

  /** 页头在途横幅轻量探测（页面挂载/横幅可见时调用；不改任务台账列表状态） */
  async function loadInFlight(): Promise<void> {
    try {
      const data = await migrationTaskList({ page: 1, pageSize: MIGRATION_TASK_PAGE_SIZE_DEFAULT })
      applyInFlightFromList(data)
      schedulePoll()
    } catch (e) {
      notePlatform(e)
    }
  }

  /* ---------------- 任务详情（Drawer 观测 + 在途 2s 轮询，共用句柄） ---------------- */

  const currentTask = ref<MigrationTaskDetail | null>(null)
  const currentTaskId = ref<number | null>(null)
  const currentTaskLoading = ref(false)
  const currentTaskError = ref<MigrationLoadError | null>(null)

  let pollTimer: ReturnType<typeof setInterval> | null = null
  let pollTargetId: number | null = null

  function stopPoll(): void {
    if (pollTimer !== null) {
      clearInterval(pollTimer)
      pollTimer = null
    }
    pollTargetId = null
  }

  /** 轮询目标（唯一句柄）：优先 Drawer 正在看的在途任务，其次页头在途任务 */
  function pollTarget(): number | null {
    if (
      currentTaskId.value !== null &&
      currentTask.value !== null &&
      currentTask.value.id === currentTaskId.value &&
      isMigrationTaskInFlight(currentTask.value.status)
    ) {
      return currentTaskId.value
    }
    if (inFlightTaskId.value !== null) return inFlightTaskId.value
    return null
  }

  function schedulePoll(): void {
    const target = pollTarget()
    if (target === null) {
      stopPoll()
      return
    }
    if (pollTimer !== null && pollTargetId === target) return // 同目标复用已有定时器
    stopPoll()
    pollTargetId = target
    pollTimer = setInterval(() => {
      void pollTick()
    }, MIGRATION_POLL_INTERVAL_MS)
  }

  /** 终态跃迁收口：清在途标记、通知页面重拉当前页签、重拉任务列表（不改变筛选） */
  function handleTerminal(taskId: number): void {
    if (inFlightTaskId.value === taskId) {
      inFlightTaskId.value = null
      inFlightAction.value = null
      inFlightStatus.value = null
    }
    inFlightDetail.value = null
    refreshEpoch.value += 1
    stopPoll()
    void loadTasks(lastTaskQuery)
  }

  /** 详情到达统一入口：更新 Drawer/在途状态，检测在途→终态跃迁并重排轮询 */
  function applyDetail(taskId: number, d: MigrationTaskDetail): void {
    let transition = false
    if (currentTaskId.value === taskId) {
      const prev = currentTask.value
      const prevInFlight = prev !== null && prev.id === taskId && isMigrationTaskInFlight(prev.status)
      currentTask.value = d
      currentTaskError.value = null
      if (prevInFlight && !isMigrationTaskInFlight(d.status)) transition = true
    }
    if (inFlightTaskId.value === taskId) {
      inFlightDetail.value = d
      inFlightAction.value = d.action
      inFlightStatus.value = d.status
      if (!isMigrationTaskInFlight(d.status)) transition = true
    }
    if (transition) {
      handleTerminal(taskId)
      return
    }
    schedulePoll()
  }

  async function pollTick(): Promise<void> {
    const id = pollTargetId
    if (id === null) {
      stopPoll()
      return
    }
    try {
      const d = await migrationTaskDetail(id)
      if (pollTargetId !== id) return // 目标已切换（关闭 Drawer / 换任务）
      applyDetail(id, d)
    } catch {
      stopPoll() // 轮询失败即停（手动「刷新」兜底）
    }
  }

  /** 打开任务详情（Drawer）：清空旧详情后按 taskId 拉一次；在途则进入 2s 轮询 */
  async function openTask(taskId: number): Promise<void> {
    currentTaskId.value = taskId
    currentTask.value = null
    currentTaskError.value = null
    currentTaskLoading.value = true
    stopPoll()
    try {
      const d = await migrationTaskDetail(taskId)
      applyDetail(taskId, d)
    } catch (e) {
      currentTaskError.value = toLoadError(e)
      notePlatform(e)
      schedulePoll()
    } finally {
      currentTaskLoading.value = false
    }
  }

  /** 手动「刷新」当前任务详情（不改任务、不重置已显示的旧内容直至新数据到达） */
  async function refreshCurrentTask(): Promise<void> {
    const id = currentTaskId.value
    if (id === null) return
    currentTaskLoading.value = true
    currentTaskError.value = null
    try {
      const d = await migrationTaskDetail(id)
      applyDetail(id, d)
    } catch (e) {
      currentTaskError.value = toLoadError(e)
      notePlatform(e)
    } finally {
      currentTaskLoading.value = false
    }
  }

  /** 关闭任务详情 Drawer：清理定时器与当前 Detail；若仍有在途任务则继续静默观测 */
  function closeTask(): void {
    stopPoll()
    currentTaskId.value = null
    currentTask.value = null
    currentTaskError.value = null
    currentTaskLoading.value = false
    schedulePoll()
  }

  /* ---------------- 标准版切换（候选 + 预检计划；写后/手动刷新，无自动轮询） ---------------- */

  const switchItems = ref<MigrationSwitchCandidate[]>([])
  const switchGeneratedAt = ref('')
  const switchLoading = ref(false)
  const switchError = ref<MigrationLoadError | null>(null)

  async function loadSwitchList(): Promise<void> {
    switchLoading.value = true
    switchError.value = null
    try {
      const data = await migrationSwitchList()
      switchItems.value = data.items
      switchGeneratedAt.value = data.generatedAt
      clearPlatform()
    } catch (e) {
      switchError.value = toLoadError(e)
      notePlatform(e)
    } finally {
      switchLoading.value = false
    }
  }

  /** 标准版切换任务缓存（action=switch_standard, pageSize=100）：派生「回滚到宝塔版…」入口（仅 admin 调） */
  const switchTasks = ref<MigrationTaskSummary[]>([])

  async function loadSwitchTasks(): Promise<void> {
    try {
      const data = await migrationTaskList({ action: 'switch_standard', page: 1, pageSize: 100 })
      switchTasks.value = data.items
      applyInFlightFromList(data)
      schedulePoll()
    } catch (e) {
      notePlatform(e)
    }
  }

  function switchRollbackCandidate(service: EnvType): MigrationTaskSummary | null {
    return latestSwitchRollbackTask(switchTasks.value, service)
  }

  const switchPreview = ref<MigrationSwitchPreviewData | null>(null)
  const switchPreviewLoading = ref(false)
  const switchPreviewError = ref<MigrationLoadError | null>(null)
  const switchPreviewService = ref<EnvType | null>(null)

  async function loadSwitchPreview(service: EnvType): Promise<void> {
    switchPreviewService.value = service
    switchPreviewLoading.value = true
    switchPreviewError.value = null
    try {
      const data = await migrationSwitchPreview(service)
      switchPreview.value = data
      clearPlatform()
    } catch (e) {
      switchPreview.value = null
      switchPreviewError.value = toLoadError(e)
      notePlatform(e)
    } finally {
      switchPreviewLoading.value = false
    }
  }

  function clearSwitchPreview(): void {
    switchPreview.value = null
    switchPreviewError.value = null
    switchPreviewService.value = null
  }

  /* ---------------- 宝塔残留清理（预览 + 清理记录；无自动轮询） ---------------- */

  const cleanupData = ref<MigrationCleanupPreviewData | null>(null)
  const cleanupLoading = ref(false)
  const cleanupError = ref<MigrationLoadError | null>(null)

  async function loadCleanupPreview(): Promise<void> {
    cleanupLoading.value = true
    cleanupError.value = null
    try {
      const data = await migrationCleanupPreview()
      cleanupData.value = data
      clearPlatform()
    } catch (e) {
      cleanupError.value = toLoadError(e)
      notePlatform(e)
    } finally {
      cleanupLoading.value = false
    }
  }

  /** 清理记录（migrationTaskList action=cleanup） */
  const cleanupTasks = ref<MigrationTaskSummary[]>([])
  const cleanupTasksLoading = ref(false)

  async function loadCleanupTasks(): Promise<void> {
    cleanupTasksLoading.value = true
    try {
      const data = await migrationTaskList({ action: 'cleanup', page: 1, pageSize: 100 })
      cleanupTasks.value = data.items
      applyInFlightFromList(data)
      schedulePoll()
    } catch (e) {
      notePlatform(e)
    } finally {
      cleanupTasksLoading.value = false
    }
  }

  /** 后续任务创建成功后的统一刷新：重拉任务列表（沿用上次筛选）并通知各页签重拉当前数据 */
  async function refreshAfterWrite(): Promise<void> {
    refreshEpoch.value += 1
    await loadTasks(lastTaskQuery)
  }

  /** 一次性任务详情读取（清理恢复弹层打开前读 cleanupManifest；不干扰 Drawer/轮询状态） */
  async function fetchTaskDetailOnce(taskId: number): Promise<MigrationTaskDetail> {
    return migrationTaskDetail(taskId)
  }

  return {
    // platform
    platformUnsupported,
    platformReason,
    clearPlatform,
    noteError,
    // preview
    previewData,
    previewLoading,
    previewError,
    runningTaskId,
    loadPreview,
    // item detail
    itemDetail,
    itemDetailLoading,
    itemDetailError,
    loadPreviewDetail,
    clearItemDetail,
    // tasks
    tasks,
    tasksTotal,
    tasksPage,
    tasksPageSize,
    tasksGeneratedAt,
    tasksLoading,
    tasksError,
    inFlightTaskId,
    inFlightAction,
    inFlightStatus,
    inFlightDetail,
    refreshEpoch,
    loadTasks,
    loadInFlight,
    // task detail + polling
    currentTask,
    currentTaskId,
    currentTaskLoading,
    currentTaskError,
    openTask,
    refreshCurrentTask,
    closeTask,
    stopPoll,
    // switch
    switchItems,
    switchGeneratedAt,
    switchLoading,
    switchError,
    switchTasks,
    switchPreview,
    switchPreviewLoading,
    switchPreviewError,
    switchPreviewService,
    loadSwitchList,
    loadSwitchTasks,
    switchRollbackCandidate,
    loadSwitchPreview,
    clearSwitchPreview,
    refreshAfterWrite,
    // cleanup
    cleanupData,
    cleanupLoading,
    cleanupError,
    cleanupTasks,
    cleanupTasksLoading,
    loadCleanupPreview,
    loadCleanupTasks,
    fetchTaskDetailOnce
  }
})
