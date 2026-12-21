/**
 * cronStore —— PageSpec 第 1 节显式声明的状态面：
 * jobItems/systemEntries（cron 页 Tab1 含预置位分区）/ logTailText（Tab2）/
 * backupJobItems/backupJobDetail/backupJobDetailLoading/runItems/runTotal/listParams（backup 页双 Tab）/
 * inFlight（行级与表单级在途互斥，前缀键覆盖写 Action）/
 * triggerModal（手动触发结果呈现态）/ runDrawer（执行详情 Drawer 态）/
 * backupFormDrawer（备份任务表单态）。
 * v0.8.1 B1（PageSpec admin v1.4）还原态：restoreItems / restoreTotal / restoreListParams（Tab 3 还原记录）/
 * restoreDetail / restoreDetailLoading（还原详情 Drawer 数据通道）/ restoreWizard{step, preview,
 * selectedSourceIds, confirmInput}（还原向导）/ restoreRollbackModal{open, confirmInput}。
 *
 * 刷新纪律（PageSpec 第 2 节纪律表）：
 * - 进入页面当前 Tab 清单按需拉取（Tab 懒加载，切回不重拉除非过期）；
 * - jobCreate/Update/Delete 成功 → 重拉 jobList（crontab 实况已变）；
 *   jobTrigger 完成 → 不重拉 jobList（代执行不改 crontab），结果经 triggerResult 呈现；
 * - backupJobCreate/Update/Delete 成功 → 重拉 backupJobList（含派生列刷新）；
 *   backupJobEnable/Disable 成功 → 重拉 backupJobList（启用状态/下次执行随之刷新，v0.7）；
 *   backupJobRun 成功 → runId 反馈 + 历史 Tab 重拉 + 新记录行高亮 10s（页面编排）；
 * - 编辑抽屉打开 → 先拉 backupJobDetail（抽屉骨架/表单 loading，防止用清单概要回填，v0.7 D-15）；
 *   CB_004 → backupDetailError 通道（Drawer 组件提示+关抽屉）+ 重拉 backupJobList；
 * - 执行详情 Drawer：running 态 5s 轮询 backupRunDetail（定时器由 RunDetailDrawer
 *   组件持有并 onUnmounted 配对清理，store 提供数据通道）；转终态即停并刷新一次
 *   backupRunList；CB_007（轮转后记录消失）→ 关 Drawer + 重拉列表；
 * - 备份历史列表 running 态不自动轮询（克制原则）；
 * - 还原向导打开即 restorePreview（无副作用；预检结论不缓存，每次打开重拉）；
 *   CB_007 / CB_011 → 还原向导错误通道（组件提示）+ 关向导；
 * - 还原详情 Drawer：running 态 5s 轮询 restoreDetail（定时器由 RestoreDetailDrawer 组件持有）；
 *   转终态即停并刷新一次 restoreList；CB_010 → 关 Drawer + 重拉 restoreList；
 * - 页面卸载 resetCronView/resetBackupView 清理 Dialog/Drawer/inFlight/高亮定时器。
 */
import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { ApiError } from '@/api/http'
import {
  backupJobDetail as fetchBackupJobDetail,
  backupJobList,
  backupRunDetail,
  backupRunList,
  jobList,
  logTail,
  restoreDetail as fetchRestoreDetail,
  restoreList,
  restorePreview
} from '@/api/cron'
import type {
  BackupJobDetailData,
  BackupJobListItem,
  BackupRestoreDetailData,
  BackupRestoreListItem,
  BackupRestorePreviewData,
  BackupRunDetailData,
  BackupRunListItem,
  CronJobItem,
  CronJobTriggerResult,
  CronSystemEntries
} from '@/types/cron'
import { CB_ERROR_TEXT, restoreSourceSelectable } from '@/types/cron'
import type { BackupRunStatus, BackupTrigger, RestoreRunStatus } from '@/types/enums'

/** backup 页 Tab 2 查询条件（api list query 一一对应，PageSpec 4.2.4） */
export interface CronRunListParams {
  jobId: number | null
  status: BackupRunStatus | null
  trigger: BackupTrigger | null
  from: string | undefined
  to: string | undefined
  page: number
  pageSize: number
}

/** 手动触发结果呈现态（PageSpec 5.2；readonly 无触发入口不可达） */
export interface CronTriggerDisplay {
  expr: string
  result: CronJobTriggerResult
}

/** backup 页 Tab 3 还原记录查询条件（api list query 一一对应，PageSpec 4.2.5；v1.4） */
export interface CronRestoreListParams {
  jobId: number | null
  status: RestoreRunStatus | null
  /** 来源执行记录编号（「已还原 n 次 · 查看记录」链接预填） */
  runId: number | null
  rollbackOnly: boolean
  from: string | undefined
  to: string | undefined
  page: number
  pageSize: number
}

/**
 * 还原向导呈现态（PageSpec 5.4；admin 专属）：打开即 restorePreview `{runId}`（向导骨架 loading）；
 * selectedSourceIds 默认全选（至少保留 1 项）；confirmInput 为 step 2 强确认输入框原值
 * （匹配判定见 types/cron.ts confirmIdMatches）；向导关闭即丢弃预览（预检结论不缓存，api 4.4.4）。
 */
export interface CronRestoreWizard {
  runId: number
  jobName: string
  /** 来源执行记录的开始时间（step 2 汇总展示；打开向导时自执行详情快照） */
  startedAt: string | null
  step: 1 | 2
  preview: BackupRestorePreviewData | null
  previewLoading: boolean
  selectedSourceIds: number[]
  confirmInput: string
  /** 强确认输入框字段错误文案（CB_012；null=无错误） */
  confirmError: string | null
}

/** 立即备份 / 发起还原后新记录行高亮时长（PageSpec 第 2 节纪律表：浅蓝高亮 10s） */
const HIGHLIGHT_MS = 10_000

export const useCronStore = defineStore('cron', () => {
  /** ---- cron 页 Tab 1 计划任务（crontab 实况投影，D-02） ---- */
  const jobItems = ref<CronJobItem[]>([])
  const systemEntries = ref<CronSystemEntries | null>(null)
  const jobLoading = ref(false)
  const jobLoaded = ref(false)

  /** ---- cron 页 Tab 2 执行日志（text/plain 尾部，D-04） ---- */
  const logTailText = ref<string | null>(null)
  const logLines = ref(200)
  const logLoading = ref(false)
  const logLoaded = ref(false)

  /** ---- 手动触发结果 Modal（admin 专属数据，readonly 无入口） ---- */
  const triggerResult = ref<CronTriggerDisplay | null>(null)

  /** ---- cron 任务 Dialog（admin 专属；表单字段在组件内） ---- */
  const jobFormVisible = ref(false)
  const editingJob = ref<CronJobItem | null>(null)

  /** ---- backup 页 Tab 1 备份任务 ---- */
  const backupJobItems = ref<BackupJobListItem[]>([])
  const backupJobLoading = ref(false)
  const backupJobLoaded = ref(false)

  /** ---- 备份任务表单 Drawer（admin 专属；表单字段在组件内） ---- */
  const backupFormVisible = ref(false)
  const editingBackupJob = ref<BackupJobListItem | null>(null)

  /**
   * 备份任务详情通道（v0.7 D-15，编辑回填与 readonly 只读抽屉共用——两抽屉角色互斥不同时打开）：
   * 打开编辑抽屉/详情抽屉时先拉 detail（表单 loading 防止用清单概要回填）；
   * CB_004（任务已被删除）→ backupDetailError 文案通道（Drawer 组件提示+关抽屉）+ 重拉清单。
   */
  const backupJobDetail = ref<BackupJobDetailData | null>(null)
  const backupDetailLoading = ref(false)
  const backupDetailError = ref<string | null>(null)

  /** ---- backup 页 Tab 2 备份历史（remote 分页 + 筛选） ---- */
  const runItems = ref<BackupRunListItem[]>([])
  const runTotal = ref(0)
  const runLoading = ref(false)
  const runLoaded = ref(false)
  const listParams = ref<CronRunListParams>({
    jobId: null,
    status: null,
    trigger: null,
    from: undefined,
    to: undefined,
    page: 1,
    pageSize: 20
  })

  /** ---- 执行详情 Drawer（backupRunDetail；轮询定时器在 RunDetailDrawer 组件内） ---- */
  const runDrawerVisible = ref(false)
  const runDetailId = ref<number | null>(null)
  const runDetail = ref<BackupRunDetailData | null>(null)
  const runDetailLoading = ref(false)
  /** CB_007 等需 Drawer 组件（有 Message 上下文）提示的错误文案（store 无 Message，monitoring 先例） */
  const detailError = ref<string | null>(null)

  /** ---- 立即备份新记录行高亮（10s 定时器 store 持有，resetBackupView 配对清理） ---- */
  const highlightRunId = ref<number | null>(null)
  let highlightTimer: ReturnType<typeof setTimeout> | null = null

  /** ---- backup 页 Tab 3 还原记录（v1.4，remote 分页 + 筛选；两角色可看） ---- */
  const restoreItems = ref<BackupRestoreListItem[]>([])
  const restoreTotal = ref(0)
  const restoreLoading = ref(false)
  const restoreLoaded = ref(false)
  const restoreListParams = ref<CronRestoreListParams>({
    jobId: null,
    status: null,
    runId: null,
    rollbackOnly: false,
    from: undefined,
    to: undefined,
    page: 1,
    pageSize: 20
  })
  /** 发起还原 / 回退后新记录行高亮（10s） */
  const highlightRestoreId = ref<number | null>(null)
  let restoreHighlightTimer: ReturnType<typeof setTimeout> | null = null

  /** ---- 还原详情 Drawer（数据通道；5s 轮询节奏由 RestoreDetailDrawer 组件驱动） ---- */
  const restoreDrawerVisible = ref(false)
  const restoreDetailId = ref<number | null>(null)
  const restoreDetail = ref<BackupRestoreDetailData | null>(null)
  const restoreDetailLoading = ref(false)
  /** CB_010 文案通道（Drawer 组件提示；store 无 Message 上下文） */
  const restoreDetailError = ref<string | null>(null)

  /** ---- 还原向导（admin 专属；写动作 restoreExecute 由向导组件发起） ---- */
  const restoreWizard = ref<CronRestoreWizard | null>(null)
  /** 预检 CB_007 / CB_011 文案通道（向导组件提示并关闭；store 无 Message 上下文） */
  const restoreWizardError = ref<string | null>(null)

  /** ---- 回退确认 Modal（PageSpec 第 6 节；admin 专属；写动作 restoreRollback 由 Modal 组件发起） ---- */
  const restoreRollbackOpen = ref(false)
  const restoreRollbackConfirm = ref('')
  /** CB_012 字段错误文案通道（Modal 组件呈现） */
  const restoreRollbackError = ref<string | null>(null)

  /** ---- 在途互斥（PageSpec 4.1.3/4.2.2/4.2.3；前缀键覆盖写 Action：
   * job-form / job-del:{jobKey} / job-trigger:{jobKey} / backup-form /
   * backup-del:{id} / backup-run:{id} / backup-enable:{id} / backup-disable:{id} /
   * backup-download:{runId}:{file} / restore-execute:{runId} / restore-rollback:{id} /
   * restore-snapdel:{id}；validate 为机制型在组件 checking 态承载） ---- */
  const inFlightKeys = ref<ReadonlySet<string>>(new Set<string>())
  const hasInFlight = computed(() => inFlightKeys.value.size > 0)

  function setInFlight(key: string): void {
    const next = new Set(inFlightKeys.value)
    next.add(key)
    inFlightKeys.value = next
  }

  function releaseInFlight(key: string): void {
    const next = new Set(inFlightKeys.value)
    next.delete(key)
    inFlightKeys.value = next
  }

  function isInFlight(key: string): boolean {
    return inFlightKeys.value.has(key)
  }

  /** ---- cron 页数据加载 ---- */

  async function loadJobs(): Promise<void> {
    if (jobLoading.value) return // 刷新按钮 loading 防抖
    jobLoading.value = true
    try {
      const data = await jobList()
      jobItems.value = data.items
      systemEntries.value = data.systemEntries
      jobLoaded.value = true
    } catch {
      // 错误已由 http 拦截器统一提示
    } finally {
      jobLoading.value = false
    }
  }

  async function loadLogTail(): Promise<void> {
    if (logLoading.value) return
    logLoading.value = true
    try {
      logTailText.value = await logTail(logLines.value)
      logLoaded.value = true
    } catch {
      // 拦截器统一提示；保留上次尾部文本（刷新失败不静默清空已有内容）
    } finally {
      logLoading.value = false
    }
  }

  /** 行数档位变更（[50,100,200,500,1000]，api D-04 越档服务端归 200） */
  function setLogLines(lines: number): void {
    logLines.value = lines
    void loadLogTail()
  }

  /** ---- backup 页数据加载 ---- */

  async function loadBackupJobs(): Promise<void> {
    if (backupJobLoading.value) return
    backupJobLoading.value = true
    try {
      const data = await backupJobList()
      backupJobItems.value = data.items
      backupJobLoaded.value = true
    } catch {
      // 拦截器统一提示
    } finally {
      backupJobLoading.value = false
    }
  }

  async function loadRuns(): Promise<void> {
    if (runLoading.value) return
    runLoading.value = true
    try {
      const p = listParams.value
      const data = await backupRunList({
        jobId: p.jobId ?? undefined,
        status: p.status ?? undefined,
        trigger: p.trigger ?? undefined,
        from: p.from,
        to: p.to,
        page: p.page,
        pageSize: p.pageSize
      })
      runItems.value = data.items
      runTotal.value = data.total
      runLoaded.value = true
    } catch {
      // 拦截器统一提示
    } finally {
      runLoading.value = false
    }
  }

  /** 筛选变更（时间范围已由页面转为 ISO UTC 串）；page 复位后重拉 */
  function setRunFilter(patch: Partial<Omit<CronRunListParams, 'page' | 'pageSize'>>): void {
    listParams.value = { ...listParams.value, ...patch, page: 1 }
    void loadRuns()
  }

  function setRunPage(page: number): void {
    listParams.value.page = page
    void loadRuns()
  }

  function setRunPageSize(pageSize: number): void {
    listParams.value.pageSize = pageSize
    listParams.value.page = 1
    void loadRuns()
  }

  /** ---- 执行详情 Drawer（数据通道；5s 轮询节奏由 RunDetailDrawer 组件驱动） ---- */

  function openRunDetail(runId: number): void {
    runDetailId.value = runId
    runDetail.value = null // 切换目标：清旧内容避免闪烁
    detailError.value = null
    runDrawerVisible.value = true
    void loadDetail()
  }

  function closeRunDrawer(): void {
    runDrawerVisible.value = false
    runDetailId.value = null
    runDetail.value = null
    detailError.value = null
  }

  async function loadDetail(): Promise<void> {
    const id = runDetailId.value
    if (id === null || runDetailLoading.value) return
    runDetailLoading.value = true
    const wasRunning = runDetail.value?.status === 'running'
    try {
      const data = await backupRunDetail(id)
      // 迟到响应守卫（Drawer 已关闭或已切换目标）
      if (!runDrawerVisible.value || runDetailId.value !== data.id) return
      runDetail.value = data
      // 轮询观测到转终态：刷新一次 backupRunList（第 2 节纪律表）
      if (wasRunning && data.status !== 'running') void loadRuns()
    } catch (e) {
      if (e instanceof ApiError && e.is('CB_007')) {
        // 轮转清理后记录消失（api D-09 自然结果）：关 Drawer + 重拉列表；文案由 Drawer 组件提示
        detailError.value = CB_ERROR_TEXT['CB_007']
        runDrawerVisible.value = false
        runDetailId.value = null
        runDetail.value = null
        void loadRuns()
      }
      // 其余错误拦截器统一提示（轮询下一轮自然重试）
    } finally {
      runDetailLoading.value = false
    }
  }

  function clearDetailError(): void {
    detailError.value = null
  }

  /** ---- 备份任务详情通道（v0.7 D-15：编辑抽屉回填 / readonly 只读抽屉共用） ---- */

  /**
   * 拉取任务详情；返回 true=data 已就绪。每次拉取先清旧内容（防上一次任务数据串显）。
   * CB_004（任务已被删除）→ backupDetailError 文案 + 重拉 backupJobList；抽屉关闭由
   * 消费组件经 backupDetailError watch 承担（store 无 Message 上下文，runDetail 先例）。
   */
  async function loadBackupJobDetail(jobId: number): Promise<boolean> {
    if (backupDetailLoading.value) return false
    backupJobDetail.value = null
    backupDetailLoading.value = true
    try {
      const data = await fetchBackupJobDetail(jobId)
      backupJobDetail.value = data
      return true
    } catch (e) {
      if (e instanceof ApiError && e.is('CB_004')) {
        backupDetailError.value = CB_ERROR_TEXT['CB_004']
        void loadBackupJobs()
      }
      // 其余错误拦截器统一提示
      return false
    } finally {
      backupDetailLoading.value = false
    }
  }

  function clearBackupDetailError(): void {
    backupDetailError.value = null
  }

  /** 抽屉关闭/切换目标清详情内容（编辑抽屉与只读抽屉共用） */
  function clearBackupDetail(): void {
    backupJobDetail.value = null
    backupDetailError.value = null
  }

  /** ---- 还原记录清单（v1.4，PageSpec 4.2.5；无自动轮询——进行中结论经详情 Drawer 轮询承载） ---- */

  async function loadRestores(): Promise<void> {
    if (restoreLoading.value) return
    restoreLoading.value = true
    try {
      const p = restoreListParams.value
      const data = await restoreList({
        jobId: p.jobId ?? undefined,
        runId: p.runId ?? undefined,
        status: p.status ?? undefined,
        rollbackOnly: p.rollbackOnly === true ? true : undefined,
        from: p.from,
        to: p.to,
        page: p.page,
        pageSize: p.pageSize
      })
      restoreItems.value = data.items
      restoreTotal.value = data.total
      restoreLoaded.value = true
    } catch {
      // 拦截器统一提示
    } finally {
      restoreLoading.value = false
    }
  }

  /** 筛选变更（时间范围已由页面转为 ISO UTC 串）；page 复位后重拉 */
  function setRestoreFilter(
    patch: Partial<Omit<CronRestoreListParams, 'page' | 'pageSize'>>
  ): void {
    restoreListParams.value = { ...restoreListParams.value, ...patch, page: 1 }
    void loadRestores()
  }

  function setRestorePage(page: number): void {
    restoreListParams.value.page = page
    void loadRestores()
  }

  function setRestorePageSize(pageSize: number): void {
    restoreListParams.value.pageSize = pageSize
    restoreListParams.value.page = 1
    void loadRestores()
  }

  /** ---- 还原详情 Drawer（数据通道；5s 轮询节奏由 RestoreDetailDrawer 组件驱动） ---- */

  function openRestoreDetail(restoreRunId: number): void {
    restoreDetailId.value = restoreRunId
    restoreDetail.value = null // 切换目标：清旧内容避免闪烁
    restoreDetailError.value = null
    restoreDrawerVisible.value = true
    void loadRestoreDetail()
  }

  function closeRestoreDrawer(): void {
    restoreDrawerVisible.value = false
    restoreDetailId.value = null
    restoreDetail.value = null
    restoreDetailError.value = null
  }

  async function loadRestoreDetail(): Promise<void> {
    const id = restoreDetailId.value
    if (id === null || restoreDetailLoading.value) return
    restoreDetailLoading.value = true
    const wasRunning = restoreDetail.value?.status === 'running'
    try {
      const data = await fetchRestoreDetail(id)
      // 迟到响应守卫（Drawer 已关闭或已切换目标）
      if (!restoreDrawerVisible.value || restoreDetailId.value !== data.id) return
      restoreDetail.value = data
      // 轮询观测到转终态：刷新一次 restoreList（第 2 节纪律表）
      if (wasRunning && data.status !== 'running') void loadRestores()
    } catch (e) {
      if (e instanceof ApiError && e.is('CB_010')) {
        // 还原记录不存在（如实反馈）：关 Drawer + 重拉列表；文案由 Drawer 组件提示
        restoreDetailError.value = CB_ERROR_TEXT['CB_010']
        restoreDrawerVisible.value = false
        restoreDetailId.value = null
        restoreDetail.value = null
        void loadRestores()
      }
      // 其余错误拦截器统一提示（轮询下一轮自然重试）
    } finally {
      restoreDetailLoading.value = false
    }
  }

  function clearRestoreDetailError(): void {
    restoreDetailError.value = null
  }

  /** ---- 还原向导（v1.4，PageSpec 5.4；入口=执行详情 Drawer「还原此备份」→ 页面关闭执行详情并调用） ---- */

  /**
   * 打开向导并立即预检（无副作用）。默认全选可选源（产物与原位置均可用者）；
   * 预检失败（CB_007 来源记录已轮转消失 / CB_011 不可还原）→ restoreWizardError 通道
   * （向导组件提示）+ 关闭向导；其余错误拦截器统一提示、向导保留在 loading 结束态供重试。
   */
  function openRestoreWizard(runId: number, jobName: string, startedAt: string | null = null): void {
    restoreWizard.value = {
      runId,
      jobName,
      startedAt,
      step: 1,
      preview: null,
      // loading 由紧随的 loadRestorePreview 同步置位（其入口以 previewLoading 作在途守卫）
      previewLoading: false,
      selectedSourceIds: [],
      confirmInput: '',
      confirmError: null
    }
    restoreWizardError.value = null
    void loadRestorePreview()
  }

  function closeRestoreWizard(): void {
    restoreWizard.value = null // 关闭即丢弃预览（预检结论不缓存）
    restoreWizardError.value = null
  }

  async function loadRestorePreview(): Promise<void> {
    const wizard = restoreWizard.value
    if (wizard === null || wizard.previewLoading) return
    wizard.previewLoading = true
    try {
      const data = await restorePreview(wizard.runId)
      // 迟到响应守卫（向导已关闭或已切换来源）
      if (restoreWizard.value !== wizard) return
      wizard.preview = data
      // 默认全选：仅可选源（产物与原位置均可用）；全选时提交省略 sources 数组
      wizard.selectedSourceIds = data.sources
        .filter((s) => restoreSourceSelectable(s))
        .map((s) => s.index)
    } catch (e) {
      if (restoreWizard.value !== wizard) return
      if (e instanceof ApiError && (e.is('CB_007') || e.is('CB_011'))) {
        restoreWizardError.value = CB_ERROR_TEXT[e.code]
        restoreWizard.value = null
      }
      // 其余错误拦截器统一提示；「重新检查」可重拉
    } finally {
      wizard.previewLoading = false
    }
  }

  function setRestoreWizardStep(step: 1 | 2): void {
    const wizard = restoreWizard.value
    if (wizard === null) return
    wizard.step = step
    if (step === 1) {
      wizard.confirmInput = ''
      wizard.confirmError = null
    }
  }

  /** 勾选 / 取消勾选一个源（不可选源忽略；至少保留 1 项由「下一步/开始还原」可用性判定） */
  function toggleRestoreSource(index: number, selected: boolean): void {
    const wizard = restoreWizard.value
    if (wizard === null) return
    const source = wizard.preview?.sources.find((s) => s.index === index)
    if (source === undefined || !restoreSourceSelectable(source)) return
    wizard.selectedSourceIds = selected
      ? [...new Set([...wizard.selectedSourceIds, index])]
      : wizard.selectedSourceIds.filter((i) => i !== index)
  }

  /** 表格勾选列批量回写（NDataTable update:checked-row-keys；不可选源一律剔除） */
  function setRestoreSelectedIds(ids: ReadonlyArray<string | number>): void {
    const wizard = restoreWizard.value
    if (wizard === null) return
    const selectable = new Set(
      (wizard.preview?.sources ?? []).filter((s) => restoreSourceSelectable(s)).map((s) => s.index)
    )
    wizard.selectedSourceIds = [
      ...new Set(ids.map((i) => Number(i)).filter((i) => selectable.has(i)))
    ]
  }

  function setRestoreConfirmInput(text: string): void {
    const wizard = restoreWizard.value
    if (wizard === null) return
    wizard.confirmInput = text
    wizard.confirmError = null
  }

  function setRestoreConfirmError(text: string | null): void {
    const wizard = restoreWizard.value
    if (wizard === null) return
    wizard.confirmError = text
  }

  function clearRestoreWizardError(): void {
    restoreWizardError.value = null
  }

  /** ---- 回退确认 Modal（PageSpec 第 6 节；写动作由 Modal 组件发起） ---- */

  function openRestoreRollback(): void {
    restoreRollbackOpen.value = true
    restoreRollbackConfirm.value = ''
    restoreRollbackError.value = null
  }

  function closeRestoreRollback(): void {
    restoreRollbackOpen.value = false
    restoreRollbackConfirm.value = ''
    restoreRollbackError.value = null
  }

  function setRestoreRollbackConfirm(text: string): void {
    restoreRollbackConfirm.value = text
    restoreRollbackError.value = null
  }

  /** 回退强确认字段错误（CB_012；Modal 组件发请求后调用） */
  function setRestoreRollbackError(text: string | null): void {
    restoreRollbackError.value = text
  }

  /** ---- 发起还原 / 回退成功后的新记录高亮（10s 后自动清除） ---- */

  function markRestoreHighlight(restoreRunId: number): void {
    if (restoreHighlightTimer !== null) clearTimeout(restoreHighlightTimer)
    highlightRestoreId.value = restoreRunId
    restoreHighlightTimer = setTimeout(() => {
      highlightRestoreId.value = null
      restoreHighlightTimer = null
    }, HIGHLIGHT_MS)
  }

  /** ---- 立即备份高亮（10s 后自动清除） ---- */

  function markHighlight(runId: number): void {
    if (highlightTimer !== null) clearTimeout(highlightTimer)
    highlightRunId.value = runId
    highlightTimer = setTimeout(() => {
      highlightRunId.value = null
      highlightTimer = null
    }, HIGHLIGHT_MS)
  }

  /** ---- Dialog/Drawer 态 ---- */

  function openJobForm(job: CronJobItem | null): void {
    editingJob.value = job
    jobFormVisible.value = true
  }

  function closeJobForm(): void {
    jobFormVisible.value = false
    editingJob.value = null
  }

  function openBackupForm(job: BackupJobListItem | null): void {
    editingBackupJob.value = job
    clearBackupDetail()
    backupFormVisible.value = true
  }

  function closeBackupForm(): void {
    backupFormVisible.value = false
    editingBackupJob.value = null
    clearBackupDetail()
  }

  function showTriggerResult(expr: string, result: CronJobTriggerResult): void {
    triggerResult.value = { expr, result }
  }

  function closeTriggerResult(): void {
    triggerResult.value = null
  }

  /** ---- 页面卸载清理（PageSpec 第 2 节纪律表末行） ---- */

  /** cron 页卸载：清 Dialog/触发 Modal/inFlight（无 store 定时器） */
  function resetCronView(): void {
    jobFormVisible.value = false
    editingJob.value = null
    triggerResult.value = null
    inFlightKeys.value = new Set<string>()
  }

  /** backup 页卸载：清 Drawer/表单态/inFlight/详情态/高亮定时器（轮询定时器由 Drawer 组件自清） */
  function resetBackupView(): void {
    closeRunDrawer()
    backupFormVisible.value = false
    editingBackupJob.value = null
    clearBackupDetail()
    closeRestoreDrawer()
    restoreWizard.value = null
    restoreWizardError.value = null
    closeRestoreRollback()
    inFlightKeys.value = new Set<string>()
    if (highlightTimer !== null) {
      clearTimeout(highlightTimer)
      highlightTimer = null
    }
    highlightRunId.value = null
    if (restoreHighlightTimer !== null) {
      clearTimeout(restoreHighlightTimer)
      restoreHighlightTimer = null
    }
    highlightRestoreId.value = null
  }

  return {
    jobItems,
    systemEntries,
    jobLoading,
    jobLoaded,
    logTailText,
    logLines,
    logLoading,
    logLoaded,
    triggerResult,
    jobFormVisible,
    editingJob,
    backupFormVisible,
    editingBackupJob,
    backupJobDetail,
    backupDetailLoading,
    backupDetailError,
    backupJobItems,
    backupJobLoading,
    backupJobLoaded,
    runItems,
    runTotal,
    runLoading,
    runLoaded,
    listParams,
    runDrawerVisible,
    runDetail,
    runDetailLoading,
    detailError,
    highlightRunId,
    restoreItems,
    restoreTotal,
    restoreLoading,
    restoreLoaded,
    restoreListParams,
    highlightRestoreId,
    restoreDrawerVisible,
    restoreDetail,
    restoreDetailLoading,
    restoreDetailError,
    restoreWizard,
    restoreWizardError,
    restoreRollbackOpen,
    restoreRollbackConfirm,
    restoreRollbackError,
    hasInFlight,
    loadJobs,
    loadLogTail,
    setLogLines,
    loadBackupJobs,
    loadBackupJobDetail,
    clearBackupDetailError,
    clearBackupDetail,
    loadRuns,
    setRunFilter,
    setRunPage,
    setRunPageSize,
    openRunDetail,
    closeRunDrawer,
    loadDetail,
    clearDetailError,
    markHighlight,
    loadRestores,
    setRestoreFilter,
    setRestorePage,
    setRestorePageSize,
    openRestoreDetail,
    closeRestoreDrawer,
    loadRestoreDetail,
    clearRestoreDetailError,
    openRestoreWizard,
    closeRestoreWizard,
    loadRestorePreview,
    setRestoreWizardStep,
    toggleRestoreSource,
    setRestoreSelectedIds,
    setRestoreConfirmInput,
    setRestoreConfirmError,
    clearRestoreWizardError,
    openRestoreRollback,
    closeRestoreRollback,
    setRestoreRollbackConfirm,
    setRestoreRollbackError,
    markRestoreHighlight,
    openJobForm,
    closeJobForm,
    openBackupForm,
    closeBackupForm,
    showTriggerResult,
    closeTriggerResult,
    setInFlight,
    releaseInFlight,
    isInFlight,
    resetCronView,
    resetBackupView
  }
})
