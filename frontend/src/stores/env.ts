/**
 * envStore —— 环境管理状态（PageSpec env-mgmt 第 1 节）：
 * 环境全景投影缓存（loadList 成败流/generatedAt/通道状态；D-01 无列表轮询——手动
 * 刷新+写后刷新）与新版本结论表 upgradeMap（v0.7 C5：envList 成功后异步
 * envUpgradeCheck，不阻塞卡片渲染；失败静默保留旧标记；D-24 结论 null≠false）
 * 与任务 Drawer 态（清单筛选 + 当前任务详情 running 5s 轮询终态即停，
 * 终态跃迁触发环境全景与任务清单重拉——v0.1.4 反馈第 1 项 refresh 语义；
 * cron-backup 详情 Drawer 先例；onUnmounted 配对清理由页面承载）。
 * v0.7.1：包任务同构的一份（清单筛选 + 当前包任务详情 5s 轮询；「包与扩展」页签的
 * 在途横幅与 Drawer「包任务」详情区共用同一份详情与轮询；终态跃迁只重拉包任务清单
 * 并通知页签——不重拉环境全景，包任务不改变环境条目实况）。
 */
import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  envList,
  envPackageTaskDetail,
  envPackageTaskList,
  envTaskDetail,
  envTaskList,
  envUpgradeCheck
} from '@/api/env'
import type {
  EnvListData,
  EnvPackageTaskDetail,
  EnvPackageTaskItem,
  EnvTaskDetail,
  EnvTaskItem,
  EnvUpgradeCheckItem
} from '@/types/env'
import type { EnvTaskStatus, EnvType, PackageManager } from '@/types/enums'

export const useEnvStore = defineStore('env', () => {
  /** 环境全景投影 */
  const items = ref<EnvListData['items']>([])
  const channel = ref<EnvListData['channel']>({ family: null, available: false })
  const generatedAt = ref('')
  const listLoading = ref(false)
  const listError = ref(false)

  let listInFlight = false
  async function loadList(): Promise<void> {
    if (listInFlight) return // 刷新防抖（service-mgmt 先例）
    listInFlight = true
    listLoading.value = true
    listError.value = false
    try {
      const data = await envList()
      items.value = data.items
      channel.value = data.channel
      generatedAt.value = data.generatedAt
      // 「有新版本可升」标记：列表返回后异步补充（rpm 系检测可达数秒，标记后到属
      // 正常——PageSpec 4.1.1；不阻塞卡片渲染；失败静默）。全景重拉时同步重拉——
      // 服务端缓存在环境任务终态时已失效，重拉即得新结论。
      void loadUpgradeCheck()
    } catch {
      listError.value = true // 如实降级：页面 NAlert+重试（loadError 规范）
    } finally {
      listLoading.value = false
      listInFlight = false
    }
  }

  /** 新版本结论表（按 envType 对位；upgradeAvailable===true 才渲染卡片标记） */
  const upgradeMap = ref<Partial<Record<EnvType, EnvUpgradeCheckItem>>>({})
  let upgradeInFlight = false

  /** envUpgradeCheck 一次性拉取（查看类；失败静默——不显示错误、保留旧标记，
   *  PageSpec 4.1.1「查看类不打扰列表」；在途防重入） */
  async function loadUpgradeCheck(): Promise<void> {
    if (upgradeInFlight) return
    upgradeInFlight = true
    try {
      const data = await envUpgradeCheck()
      const next: Partial<Record<EnvType, EnvUpgradeCheckItem>> = {}
      for (const row of data.items) next[row.envType] = row
      upgradeMap.value = next
    } catch {
      // 静默：结论拿不到不冒充「已是最新」，旧标记保留到下次成功
    } finally {
      upgradeInFlight = false
    }
  }

  /** 任务清单（Drawer 历史 Tab） */
  const tasks = ref<EnvTaskItem[]>([])
  const tasksTotal = ref(0)
  const tasksLoading = ref(false)
  const taskFilter = ref<{ envType: EnvType | null; status: EnvTaskStatus | null }>({
    envType: null,
    status: null
  })

  async function loadTasks(page = 1): Promise<void> {
    tasksLoading.value = true
    try {
      const data = await envTaskList({
        envType: taskFilter.value.envType ?? undefined,
        status: taskFilter.value.status ?? undefined,
        page,
        pageSize: 50
      })
      tasks.value = data.items
      tasksTotal.value = data.total
    } finally {
      tasksLoading.value = false
    }
  }

  function setTaskFilter(envType: EnvType | null, status: EnvTaskStatus | null): void {
    taskFilter.value = { envType, status }
  }

  /** 当前任务详情（running/pending 5s 轮询，终态即停） */
  const currentTask = ref<EnvTaskDetail | null>(null)
  const detailLoading = ref(false)
  let pollTimer: ReturnType<typeof setInterval> | null = null

  /** 在途态判定（pending/running=轮询继续；succeeded/failed=终态） */
  function isInFlight(s: EnvTaskStatus): boolean {
    return s === 'pending' || s === 'running'
  }

  /** 详情到达统一入口：在途→终态跃迁时重拉环境全景与任务清单
   *（v0.1.4 用户反馈第 1 项：任务完成后 installed/version/service 态与
   * 在途标记需落定——旧实现终态即停不刷新，用户看到旧环境状态；
   * 语义=「终态触发重拉」，保持 5s 轮询纪律，无 SSE/WebSocket） */
  function onDetailArrived(d: EnvTaskDetail): void {
    const prev = currentTask.value
    currentTask.value = d
    if (prev !== null && isInFlight(prev.status) && !isInFlight(d.status)) {
      void loadList()
      void loadTasks(1)
    }
    schedulePoll(d.status)
  }

  async function loadTaskDetail(taskId: number): Promise<void> {
    detailLoading.value = true
    try {
      const data = await envTaskDetail(taskId)
      onDetailArrived(data)
    } finally {
      detailLoading.value = false
    }
  }

  function schedulePoll(status: EnvTaskStatus): void {
    stopPoll()
    if (isInFlight(status)) {
      const id = currentTask.value?.id
      if (id == null) return
      pollTimer = setInterval(() => {
        const tid = currentTask.value?.id
        if (tid == null) {
          stopPoll()
          return
        }
        void envTaskDetail(tid)
          .then((d) => {
            onDetailArrived(d)
            if (!isInFlight(d.status)) stopPoll()
          })
          .catch(() => stopPoll()) // 轮询失败即停（手动刷新兜底）
      }, 5000)
    }
  }

  function stopPoll(): void {
    if (pollTimer !== null) {
      clearInterval(pollTimer)
      pollTimer = null
    }
  }

  function clearTaskDetail(): void {
    stopPoll()
    currentTask.value = null
  }

  /** 写后刷新组合（任务创建后：清单+全景在途标记） */
  async function refreshAfterWrite(): Promise<void> {
    await Promise.all([loadList(), loadTasks(1)])
  }

  /** ---- 包任务（v0.7.1；与上方环境任务同构，数据源 env_package_task） ---- */

  /** 包任务清单（Drawer「包任务」历史区） */
  const packageTasks = ref<EnvPackageTaskItem[]>([])
  const packageTasksTotal = ref(0)
  const packageTasksLoading = ref(false)
  const packageTaskFilter = ref<{
    envType: EnvType | null
    manager: PackageManager | null
    status: EnvTaskStatus | null
  }>({ envType: null, manager: null, status: null })

  async function loadPackageTasks(page = 1): Promise<void> {
    packageTasksLoading.value = true
    try {
      const data = await envPackageTaskList({
        envType: packageTaskFilter.value.envType ?? undefined,
        manager: packageTaskFilter.value.manager ?? undefined,
        status: packageTaskFilter.value.status ?? undefined,
        page,
        pageSize: 50
      })
      packageTasks.value = data.items
      packageTasksTotal.value = data.total
    } finally {
      packageTasksLoading.value = false
    }
  }

  function setPackageTaskFilter(
    envType: EnvType | null,
    manager: PackageManager | null,
    status: EnvTaskStatus | null
  ): void {
    packageTaskFilter.value = { envType, manager, status }
  }

  /** 当前包任务详情（页签在途横幅与 Drawer 详情区共用；running/pending 5s 轮询，终态即停） */
  const currentPackageTask = ref<EnvPackageTaskDetail | null>(null)
  const packageDetailLoading = ref(false)
  let pkgPollTimer: ReturnType<typeof setInterval> | null = null

  /** 「包与扩展」页签登记的回调：页签正在跟踪的包任务到达终态时调用（页签卸载时清空；
   *  未登记时终态跃迁只重拉包任务清单） */
  const packageTaskSettledHook = ref<((task: EnvPackageTaskDetail) => void) | null>(null)

  /** 详情到达统一入口：同一任务在途→终态跃迁时重拉包任务清单并通知页签（页签据此
   *  重拉包清单并出结果提示）。不重拉环境全景——包任务不改变环境条目实况。 */
  function onPackageDetailArrived(d: EnvPackageTaskDetail): void {
    const prev = currentPackageTask.value
    currentPackageTask.value = d
    if (prev !== null && prev.id === d.id && isInFlight(prev.status) && !isInFlight(d.status)) {
      void loadPackageTasks(1)
      packageTaskSettledHook.value?.(d)
    }
    schedulePackagePoll(d.status)
  }

  async function loadPackageTaskDetail(taskId: number): Promise<void> {
    packageDetailLoading.value = true
    try {
      const data = await envPackageTaskDetail(taskId)
      onPackageDetailArrived(data)
    } finally {
      packageDetailLoading.value = false
    }
  }

  function schedulePackagePoll(status: EnvTaskStatus): void {
    stopPackagePoll()
    if (isInFlight(status)) {
      const id = currentPackageTask.value?.id
      if (id == null) return
      pkgPollTimer = setInterval(() => {
        const tid = currentPackageTask.value?.id
        if (tid == null) {
          stopPackagePoll()
          return
        }
        void envPackageTaskDetail(tid)
          .then((d) => {
            onPackageDetailArrived(d)
            if (!isInFlight(d.status)) stopPackagePoll()
          })
          .catch(() => stopPackagePoll()) // 轮询失败即停（手动刷新兜底）
      }, 5000)
    }
  }

  function stopPackagePoll(): void {
    if (pkgPollTimer !== null) {
      clearInterval(pkgPollTimer)
      pkgPollTimer = null
    }
  }

  function clearPackageTaskDetail(): void {
    stopPackagePoll()
    currentPackageTask.value = null
  }

  return {
    items,
    channel,
    generatedAt,
    listLoading,
    listError,
    loadList,
    upgradeMap,
    loadUpgradeCheck,
    tasks,
    tasksTotal,
    tasksLoading,
    taskFilter,
    loadTasks,
    setTaskFilter,
    currentTask,
    detailLoading,
    loadTaskDetail,
    clearTaskDetail,
    stopPoll,
    refreshAfterWrite,
    packageTasks,
    packageTasksTotal,
    packageTasksLoading,
    packageTaskFilter,
    loadPackageTasks,
    setPackageTaskFilter,
    currentPackageTask,
    packageDetailLoading,
    loadPackageTaskDetail,
    packageTaskSettledHook,
    clearPackageTaskDetail,
    stopPackagePoll
  }
})
