/**
 * securityStore —— 服务器安全模块跨页签共享状态（PageSpec server-security 第 1 节声明 Pinia）：
 * - 七个页签的读数据与 loading/error（SSH 状态/配置/公钥、fail2ban 状态/jail/封禁/日志、
 *   系统用户列表/详情、用户组、sudoers 列表、巡检结果、安全更新列表、任务列表/详情）；
 * - 在途任务单一来源：`inFlightTaskId`（任何一次 task/list 响应）+ `securityTaskDetail` 2s 轮询
 *   （与任务详情 Drawer、安装进度区共用同一轮询句柄，由 composables/useSecurityTaskPolling 承载）；
 * - 终态事件 `lastTerminal` / `terminalEpoch`：页面 toast 并向失败/成功关联页签广播刷新；
 * - 平台不支持 `platformUnsupported`（SEC_002）：系统类页签展示不可用占位，任务记录页签不受影响；
 * - 无 SSE / 无 WebSocket / 无常驻定时器；`dispose()` 在页面卸载时清理轮询。
 *
 * readonly 负空间由视图层不渲染写入口承载，store 不按角色过滤读数据（ADR-018 两角色同可看）。
 */
import { defineStore } from 'pinia'
import { ref } from 'vue'
import { createSecurityTaskPoller } from '@/composables/useSecurityTaskPolling'
import {
  securityBanList,
  securityCheckScan,
  securityFail2banLogs,
  securityFail2banStatus,
  securityGroupList,
  securityJailGet,
  securitySshConfig,
  securitySshKeyList,
  securitySshStatus,
  securitySudoList,
  securityTaskDetail,
  securityTaskList,
  securityUpdateList,
  securityUserDetail,
  securityUserList
} from '@/api/security'
import {
  SECURITY_PAGE_SIZE_DEFAULT,
  SECURITY_PAGE_SIZE_MAX,
  isSecurityTaskInFlight,
  securityErrorView
} from '@/types/security'
import type {
  Fail2banBanListData,
  Fail2banLogData,
  Fail2banStatusData,
  JailGetData,
  SecurityCheckScanData,
  SecurityErrorView,
  SecurityGroupItem,
  SecurityGroupListData,
  SecurityTaskAction,
  SecurityTaskDetail,
  SecurityTaskListData,
  SecurityTaskListQuery,
  SecurityTaskStatus,
  SecurityUpdateListData,
  SecurityUserDetail,
  SecurityUserItem,
  SecurityUserListData,
  SecurityUserListQuery,
  SshConfigData,
  SshKeyListData,
  SshStatusData,
  SudoListData
} from '@/types/security'

/** 读接口失败留痕（页面按 code 分流：SEC_002 → 环境不支持占位；其余 → 区块错误 + 重试） */
export interface SecurityLoadError {
  code: string
  message: string
  reason: string | null
}

/** 任务终态事件（succeeded / failed；一次终态跃迁产生一条，seq 递增） */
export interface SecurityTerminalEvent {
  seq: number
  taskId: number
  action: SecurityTaskAction
  status: SecurityTaskStatus
  error: string | null
}

function toLoadError(e: unknown): SecurityLoadError {
  const view = securityErrorView(e)
  return { code: view.code, message: view.message, reason: view.reason ?? view.detail }
}

export const useSecurityStore = defineStore('security', () => {
  /* ---------------- 平台不支持（SEC_002） ---------------- */

  const platformUnsupported = ref(false)
  const platformReason = ref<string | null>(null)

  function noteError(e: unknown): boolean {
    const view = securityErrorView(e)
    if (view.code === 'SEC_002') {
      platformUnsupported.value = true
      platformReason.value = view.reason ?? view.message
      return true
    }
    return false
  }

  function clearPlatform(): void {
    platformUnsupported.value = false
    platformReason.value = null
  }

  /* ---------------- 在途任务 + 轮询（共享句柄） ---------------- */

  const inFlightTaskId = ref<number | null>(null)
  const inFlightAction = ref<SecurityTaskAction | null>(null)
  const inFlightStatus = ref<SecurityTaskStatus | null>(null)
  const inFlightDetail = ref<SecurityTaskDetail | null>(null)
  const pollFailed = ref(false)
  const lastTerminal = ref<SecurityTerminalEvent | null>(null)
  /** 轮询期间任务被删除（SEC_042）：通知任务详情 Drawer 关闭 */
  const taskNotFound = ref<{ taskId: number; seq: number } | null>(null)
  let notFoundSeq = 0
  const terminalEpoch = ref(0)
  let terminalSeq = 0

  const taskList = ref<SecurityTaskListData | null>(null)
  const taskListLoading = ref(false)
  const taskListError = ref<SecurityLoadError | null>(null)
  let lastTaskQuery: SecurityTaskListQuery = { page: 1, pageSize: SECURITY_PAGE_SIZE_DEFAULT }

  const currentTask = ref<SecurityTaskDetail | null>(null)
  const currentTaskId = ref<number | null>(null)
  const currentTaskLoading = ref(false)
  const currentTaskError = ref<SecurityLoadError | null>(null)

  function applyInFlightFromList(data: SecurityTaskListData): void {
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

  function applyDetail(taskId: number, detail: SecurityTaskDetail): void {
    if (currentTaskId.value === taskId) {
      currentTask.value = detail
      currentTaskError.value = null
    }
    if (inFlightTaskId.value === taskId) {
      inFlightDetail.value = detail
      inFlightAction.value = detail.action
      inFlightStatus.value = detail.status
    }
  }

  function pollTarget(): number | null {
    if (
      currentTaskId.value !== null &&
      currentTask.value !== null &&
      currentTask.value.id === currentTaskId.value &&
      isSecurityTaskInFlight(currentTask.value.status)
    ) {
      return currentTaskId.value
    }
    if (inFlightTaskId.value !== null) return inFlightTaskId.value
    return null
  }

  function handleTerminal(taskId: number, detail: SecurityTaskDetail): void {
    applyDetail(taskId, detail)
    if (inFlightTaskId.value === taskId) {
      inFlightTaskId.value = null
      inFlightAction.value = null
      inFlightStatus.value = null
      inFlightDetail.value = null
    }
    pollFailed.value = false
    terminalSeq += 1
    lastTerminal.value = {
      seq: terminalSeq,
      taskId,
      action: detail.action,
      status: detail.status,
      error: detail.error
    }
    terminalEpoch.value += 1
    void loadTasks(lastTaskQuery)
  }

  function handleTaskNotFound(taskId: number): void {
    notFoundSeq += 1
    taskNotFound.value = { taskId, seq: notFoundSeq }
    if (currentTaskId.value === taskId) {
      currentTaskId.value = null
      currentTask.value = null
      currentTaskError.value = null
      currentTaskLoading.value = false
    }
    pollFailed.value = false
    void loadTasks(lastTaskQuery)
  }

  const poller = createSecurityTaskPoller<SecurityTaskDetail>({
    fetchDetail: (taskId) => securityTaskDetail(taskId, { silent: true }),
    isInFlight: (detail) => isSecurityTaskInFlight(detail.status),
    onDetail: (taskId, detail) => applyDetail(taskId, detail),
    onTerminal: (taskId, detail) => handleTerminal(taskId, detail),
    onPollFailed: () => {
      pollFailed.value = true
    },
    onTaskNotFound: (taskId) => handleTaskNotFound(taskId)
  })

  /** 按当前在途目标同步轮询（Drawer 在途任务优先，其次页头/安装进度在途任务） */
  function syncPoll(): void {
    const target = pollTarget()
    if (target === null) {
      poller.stop()
      pollFailed.value = false
      return
    }
    poller.start(target)
  }

  /** 新建任务成功（安装 fail2ban / 安装安全更新）后立即以 taskId 启动 2s 轮询 */
  function startPoll(taskId: number): void {
    pollFailed.value = false
    poller.start(taskId)
  }

  /** 轮询连续失败后点击「重试」 */
  function retryPoll(): void {
    pollFailed.value = false
    poller.retry()
  }

  /** 页面卸载：清理轮询定时器 */
  function dispose(): void {
    poller.dispose()
    pollFailed.value = false
  }

  async function loadTasks(q: SecurityTaskListQuery = lastTaskQuery): Promise<void> {
    const query: SecurityTaskListQuery = {
      page: q.page ?? 1,
      pageSize: q.pageSize ?? SECURITY_PAGE_SIZE_DEFAULT,
      ...(q.action !== undefined ? { action: q.action } : {}),
      ...(q.status !== undefined ? { status: q.status } : {})
    }
    lastTaskQuery = query
    taskListLoading.value = true
    taskListError.value = null
    try {
      const data = await securityTaskList(query)
      taskList.value = data
      applyInFlightFromList(data)
      clearPlatform()
      syncPoll()
    } catch (e) {
      taskListError.value = toLoadError(e)
      noteError(e)
    } finally {
      taskListLoading.value = false
    }
  }

  /** 页头在途横幅轻量探测（page=1, pageSize=1；不覆盖任务页签列表） */
  async function loadInFlight(): Promise<void> {
    try {
      const data = await securityTaskList({ page: 1, pageSize: 1 })
      applyInFlightFromList(data)
      clearPlatform()
      syncPoll()
    } catch (e) {
      noteError(e)
    }
  }

  /** 打开任务详情（Drawer）：返回错误视图供调用方分流（SEC_042 → 关闭 Drawer + 重拉列表） */
  async function openTask(taskId: number): Promise<SecurityErrorView | null> {
    currentTaskId.value = taskId
    currentTask.value = null
    currentTaskError.value = null
    currentTaskLoading.value = true
    pollFailed.value = false
    poller.stop()
    try {
      const detail = await securityTaskDetail(taskId)
      if (currentTaskId.value !== taskId) return null
      applyDetail(taskId, detail)
      if (isSecurityTaskInFlight(detail.status)) {
        poller.start(taskId)
      } else {
        syncPoll()
      }
      return null
    } catch (e) {
      const view = securityErrorView(e)
      if (currentTaskId.value === taskId) currentTaskError.value = toLoadError(e)
      noteError(e)
      if (view.code === 'SEC_042') {
        currentTaskId.value = null
        currentTask.value = null
        currentTaskLoading.value = false
      }
      return view
    } finally {
      currentTaskLoading.value = false
    }
  }

  /** 手动刷新当前任务详情（保留已显示内容直至新数据到达） */
  async function refreshCurrentTask(): Promise<SecurityErrorView | null> {
    const taskId = currentTaskId.value
    if (taskId === null) return null
    currentTaskLoading.value = true
    currentTaskError.value = null
    try {
      const detail = await securityTaskDetail(taskId)
      if (currentTaskId.value !== taskId) return null
      applyDetail(taskId, detail)
      syncPoll()
      return null
    } catch (e) {
      const view = securityErrorView(e)
      if (currentTaskId.value === taskId) currentTaskError.value = toLoadError(e)
      noteError(e)
      if (view.code === 'SEC_042') {
        currentTaskId.value = null
        currentTask.value = null
      }
      return view
    } finally {
      currentTaskLoading.value = false
    }
  }

  /** 关闭任务详情 Drawer：停止该任务轮询（仍有页头在途任务时由 syncPoll 继续静默观测） */
  function closeTask(): void {
    currentTaskId.value = null
    currentTask.value = null
    currentTaskError.value = null
    currentTaskLoading.value = false
    syncPoll()
  }

  /* ---------------- SSH 防护（读 3 接口） ---------------- */

  const sshStatus = ref<SshStatusData | null>(null)
  const sshStatusLoading = ref(false)
  const sshStatusError = ref<SecurityLoadError | null>(null)
  const sshConfig = ref<SshConfigData | null>(null)
  const sshConfigLoading = ref(false)
  const sshConfigError = ref<SecurityLoadError | null>(null)
  const sshKeys = ref<SshKeyListData | null>(null)
  const sshKeysLoading = ref(false)
  const sshKeysError = ref<SecurityLoadError | null>(null)
  const sshKeyUser = ref<string | undefined>(undefined)

  async function loadSshStatus(): Promise<void> {
    sshStatusLoading.value = true
    sshStatusError.value = null
    try {
      sshStatus.value = await securitySshStatus()
      clearPlatform()
    } catch (e) {
      sshStatusError.value = toLoadError(e)
      noteError(e)
    } finally {
      sshStatusLoading.value = false
    }
  }

  async function loadSshConfig(): Promise<void> {
    sshConfigLoading.value = true
    sshConfigError.value = null
    try {
      sshConfig.value = await securitySshConfig()
      clearPlatform()
    } catch (e) {
      sshConfigError.value = toLoadError(e)
      noteError(e)
    } finally {
      sshConfigLoading.value = false
    }
  }

  async function loadSshKeys(user?: string): Promise<void> {
    sshKeyUser.value = user
    sshKeysLoading.value = true
    sshKeysError.value = null
    try {
      sshKeys.value = await securitySshKeyList(user)
      clearPlatform()
    } catch (e) {
      sshKeysError.value = toLoadError(e)
      noteError(e)
    } finally {
      sshKeysLoading.value = false
    }
  }

  async function refreshSshKeys(): Promise<void> {
    await loadSshKeys(sshKeyUser.value)
  }

  /* ---------------- fail2ban 登录防护（读 4 接口） ---------------- */

  const f2bStatus = ref<Fail2banStatusData | null>(null)
  const f2bStatusLoading = ref(false)
  const f2bStatusError = ref<SecurityLoadError | null>(null)
  const jail = ref<JailGetData | null>(null)
  const jailLoading = ref(false)
  const jailError = ref<SecurityLoadError | null>(null)
  const bans = ref<Fail2banBanListData | null>(null)
  const bansLoading = ref(false)
  const bansError = ref<SecurityLoadError | null>(null)
  const logs = ref<Fail2banLogData | null>(null)
  const logsLoading = ref(false)
  const logsError = ref<SecurityLoadError | null>(null)
  const logLines = ref(200)

  async function loadFail2banStatus(): Promise<void> {
    f2bStatusLoading.value = true
    f2bStatusError.value = null
    try {
      f2bStatus.value = await securityFail2banStatus()
      clearPlatform()
    } catch (e) {
      f2bStatusError.value = toLoadError(e)
      noteError(e)
    } finally {
      f2bStatusLoading.value = false
    }
  }

  async function loadJail(): Promise<void> {
    jailLoading.value = true
    jailError.value = null
    try {
      jail.value = await securityJailGet()
      clearPlatform()
    } catch (e) {
      jailError.value = toLoadError(e)
      noteError(e)
    } finally {
      jailLoading.value = false
    }
  }

  async function loadBans(): Promise<void> {
    bansLoading.value = true
    bansError.value = null
    try {
      bans.value = await securityBanList()
      clearPlatform()
    } catch (e) {
      bansError.value = toLoadError(e)
      noteError(e)
    } finally {
      bansLoading.value = false
    }
  }

  async function loadLogs(lines: number = logLines.value): Promise<void> {
    logLines.value = lines
    logsLoading.value = true
    logsError.value = null
    try {
      logs.value = await securityFail2banLogs(lines)
      clearPlatform()
    } catch (e) {
      logsError.value = toLoadError(e)
      noteError(e)
    } finally {
      logsLoading.value = false
    }
  }

  /* ---------------- 系统用户（读 2 接口） ---------------- */

  const userList = ref<SecurityUserListData | null>(null)
  const userListLoading = ref(false)
  const userListError = ref<SecurityLoadError | null>(null)
  let lastUserQuery: SecurityUserListQuery = {
    page: 1,
    pageSize: SECURITY_PAGE_SIZE_DEFAULT
  }
  const userDetail = ref<SecurityUserDetail | null>(null)
  const userDetailLoading = ref(false)
  const userDetailError = ref<SecurityLoadError | null>(null)
  const userDetailName = ref<string | null>(null)

  async function loadUsers(q: SecurityUserListQuery = lastUserQuery): Promise<void> {
    const query: SecurityUserListQuery = {
      page: q.page ?? 1,
      pageSize: q.pageSize ?? SECURITY_PAGE_SIZE_DEFAULT,
      ...(q.keyword !== undefined && q.keyword !== '' ? { keyword: q.keyword } : {}),
      ...(q.filter !== undefined && q.filter !== 'all' ? { filter: q.filter } : {})
    }
    lastUserQuery = query
    userListLoading.value = true
    userListError.value = null
    try {
      userList.value = await securityUserList(query)
      clearPlatform()
    } catch (e) {
      userListError.value = toLoadError(e)
      noteError(e)
    } finally {
      userListLoading.value = false
    }
  }

  async function refreshUsers(): Promise<void> {
    await loadUsers(lastUserQuery)
  }

  async function loadUserDetail(username: string): Promise<SecurityErrorView | null> {
    userDetailName.value = username
    userDetailLoading.value = true
    userDetailError.value = null
    userDetail.value = null
    try {
      userDetail.value = await securityUserDetail(username)
      clearPlatform()
      return null
    } catch (e) {
      userDetailError.value = toLoadError(e)
      noteError(e)
      return securityErrorView(e)
    } finally {
      userDetailLoading.value = false
    }
  }

  function closeUserDetail(): void {
    userDetailName.value = null
    userDetail.value = null
    userDetailError.value = null
    userDetailLoading.value = false
  }

  /* ---------------- 用户组与 sudo（读 2 接口 + 候选） ---------------- */

  const groups = ref<SecurityGroupListData | null>(null)
  const groupsLoading = ref(false)
  const groupsError = ref<SecurityLoadError | null>(null)
  const groupKeyword = ref<string | undefined>(undefined)
  const sudoList = ref<SudoListData | null>(null)
  const sudoLoading = ref(false)
  const sudoError = ref<SecurityLoadError | null>(null)
  const userCandidates = ref<SecurityUserItem[]>([])
  const groupCandidates = ref<SecurityGroupItem[]>([])

  async function loadGroups(keyword?: string): Promise<void> {
    groupKeyword.value = keyword
    groupsLoading.value = true
    groupsError.value = null
    try {
      groups.value = await securityGroupList(keyword)
      clearPlatform()
    } catch (e) {
      groupsError.value = toLoadError(e)
      noteError(e)
    } finally {
      groupsLoading.value = false
    }
  }

  async function refreshGroups(): Promise<void> {
    await loadGroups(groupKeyword.value)
  }

  async function loadSudoList(): Promise<void> {
    sudoLoading.value = true
    sudoError.value = null
    try {
      sudoList.value = await securitySudoList()
      clearPlatform()
    } catch (e) {
      sudoError.value = toLoadError(e)
      noteError(e)
    } finally {
      sudoLoading.value = false
    }
  }

  async function loadUserCandidates(): Promise<void> {
    try {
      const data = await securityUserList({ pageSize: SECURITY_PAGE_SIZE_MAX })
      userCandidates.value = data.items
      clearPlatform()
    } catch (e) {
      noteError(e)
    }
  }

  async function loadGroupCandidates(): Promise<void> {
    try {
      const data = await securityGroupList()
      groupCandidates.value = data.items
      clearPlatform()
    } catch (e) {
      noteError(e)
    }
  }

  /* ---------------- 安全巡检（读 1 接口；首次进入自动扫描一次） ---------------- */

  const scan = ref<SecurityCheckScanData | null>(null)
  const scanLoading = ref(false)
  const scanError = ref<SecurityLoadError | null>(null)
  const scanAttempted = ref(false)

  async function loadScan(): Promise<void> {
    scanAttempted.value = true
    scanLoading.value = true
    scanError.value = null
    try {
      scan.value = await securityCheckScan()
      clearPlatform()
    } catch (e) {
      scanError.value = toLoadError(e)
      noteError(e)
    } finally {
      scanLoading.value = false
    }
  }

  /** 一键修复成功后用响应 scan 整体替换当前巡检结果 */
  function applyScan(data: SecurityCheckScanData): void {
    scan.value = data
    scanError.value = null
    scanAttempted.value = true
  }

  /* ---------------- 安全更新（读 1 接口） ---------------- */

  const updateList = ref<SecurityUpdateListData | null>(null)
  const updateLoading = ref(false)
  const updateError = ref<SecurityLoadError | null>(null)
  const updateLoaded = ref(false)

  async function loadUpdates(): Promise<void> {
    updateLoaded.value = true
    updateLoading.value = true
    updateError.value = null
    try {
      updateList.value = await securityUpdateList()
      clearPlatform()
    } catch (e) {
      updateError.value = toLoadError(e)
      noteError(e)
    } finally {
      updateLoading.value = false
    }
  }

  /** 刷新索引成功：响应即最新 SecurityUpdateListData，整体替换（避免二次请求） */
  function applyUpdates(data: SecurityUpdateListData): void {
    updateList.value = data
    updateError.value = null
    updateLoaded.value = true
  }

  return {
    /* 平台 */
    platformUnsupported,
    platformReason,
    noteError,
    clearPlatform,
    /* 任务 + 轮询 */
    inFlightTaskId,
    inFlightAction,
    inFlightStatus,
    inFlightDetail,
    pollFailed,
    lastTerminal,
    taskNotFound,
    terminalEpoch,
    taskList,
    taskListLoading,
    taskListError,
    currentTask,
    currentTaskId,
    currentTaskLoading,
    currentTaskError,
    syncPoll,
    startPoll,
    retryPoll,
    dispose,
    loadTasks,
    loadInFlight,
    openTask,
    refreshCurrentTask,
    closeTask,
    /* SSH */
    sshStatus,
    sshStatusLoading,
    sshStatusError,
    sshConfig,
    sshConfigLoading,
    sshConfigError,
    sshKeys,
    sshKeysLoading,
    sshKeysError,
    sshKeyUser,
    loadSshStatus,
    loadSshConfig,
    loadSshKeys,
    refreshSshKeys,
    /* fail2ban */
    f2bStatus,
    f2bStatusLoading,
    f2bStatusError,
    jail,
    jailLoading,
    jailError,
    bans,
    bansLoading,
    bansError,
    logs,
    logsLoading,
    logsError,
    logLines,
    loadFail2banStatus,
    loadJail,
    loadBans,
    loadLogs,
    /* 用户 */
    userList,
    userListLoading,
    userListError,
    userDetail,
    userDetailLoading,
    userDetailError,
    userDetailName,
    loadUsers,
    refreshUsers,
    loadUserDetail,
    closeUserDetail,
    /* 组 / sudo */
    groups,
    groupsLoading,
    groupsError,
    groupKeyword,
    sudoList,
    sudoLoading,
    sudoError,
    userCandidates,
    groupCandidates,
    loadGroups,
    refreshGroups,
    loadSudoList,
    loadUserCandidates,
    loadGroupCandidates,
    /* 巡检 */
    scan,
    scanLoading,
    scanError,
    scanAttempted,
    loadScan,
    applyScan,
    /* 更新 */
    updateList,
    updateLoading,
    updateError,
    updateLoaded,
    loadUpdates,
    applyUpdates
  }
})
