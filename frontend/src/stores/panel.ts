/**
 * panelStore —— PageSpec 第 1 节声明的跨页面共享状态：
 * configDetail/pendingRestart（settings 页 + 页面级横幅）、menuTree（框架侧边菜单，全局）。
 * D-P07：menuList 服务端按角色过滤下发，前端不硬编码菜单、不做二次过滤；
 * 布局每次挂载重新拉取（登出换角色登录后不残留上一角色菜单）。
 * v3.8（在线更新，PageSpec panel-core 第 1 节状态管理行）：+updateStatus（更新 Card / 关于页共享）、
 * +restartMask（安装 / 回退提交成功后置位——全局遮罩 UpdateRestartMask 据此渲染并探测版本；
 * 遮罩文案与「超过 150 秒」计时由遮罩组件自持，store 只记目标版本与任务种类）。
 * v3.11（侧栏菜单显示偏好，PageSpec panel-core v1.15 第 1 节状态管理行 / 前端契约 v1.0 §5）：
 * +hiddenMenus / menuPrefsLoaded / menuPrefsError 与 loadMenuPrefs / saveMenuPrefs /
 * clearHiddenMenus / resetMenuPrefs（隐藏只影响侧栏渲染；偏好按账号，退出登录清空）。
 * v3.12（v1.16 登录后新版本提醒，PageSpec panel-core v1.16 第 1/7 节 / 前端契约 v1.1 §11.5）：
 * +loginUpdatePending / loginUpdateNotice / pendingUpdateAutoDownload 与 markLoginUpdatePending /
 * runLoginUpdateCheck / dismissLoginUpdateNotice / requestUpdateAutoDownload / consumeUpdateAutoDownload /
 * resetLoginUpdatePrompt（全部瞬态内存态，不写 localStorage / sessionStorage / user_pref）。
 */
import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import {
  certStatus as fetchCertStatus,
  configDetail as fetchConfigDetail,
  menuList as fetchMenuList,
  menuPrefsGet as fetchMenuPrefsGet,
  menuPrefsUpdate as fetchMenuPrefsUpdate,
  updateCheckRun as fetchUpdateCheckRun,
  updateStatus as fetchUpdateStatus
} from '@/api/panel'
import { useAuthStore } from '@/stores/auth'
import type {
  MenuPrefsData,
  MenuPrefsUpdateReq,
  PanelCertStatusData,
  PanelConfigDetail,
  PanelMenuItem,
  PanelUpdateStatusData,
  UpdateCheckResultData
} from '@/types/panel'

/** 重启等待的任务种类（遮罩 toast 文案：安装 →「已更新到」/ 回退 →「已回退到」） */
export type RestartWaitKind = 'install' | 'rollback'

export const usePanelStore = defineStore('panel', () => {
  /** 面板配置单例（null=未加载；settings 各 Card 数据源） */
  const configDetail = ref<PanelConfigDetail | null>(null)
  const configLoading = ref(false)
  /** loadConfig 失败标记（settings 页错误态 + 重试） */
  const configError = ref(false)

  /** 面板证书状态视图（v2.0 增量：null=未加载；面板证书 Card 数据源，两角色可见） */
  const certStatusData = ref<PanelCertStatusData | null>(null)
  const certStatusLoading = ref(false)
  /** loadCertStatus 失败标记（失败保留既有值，同 loadConfig 语义） */
  const certStatusError = ref(false)

  /**
   * 在线更新状态视图（v3.8：null=未加载；更新 Card 在线更新区 / 关于页更新状态行的数据源）。
   * silent=true 时请求失败不弹全局提示（轮询用）并只置 updateStatusError——面板重启中失败属预期。
   */
  const updateStatus = ref<PanelUpdateStatusData | null>(null)
  const updateStatusLoading = ref(false)
  const updateStatusError = ref(false)

  /** 重启等待遮罩（安装 / 回退提交成功后置位；目标版本供版本探测比对） */
  const restartMask = ref(false)
  const restartTarget = ref<string | null>(null)
  const restartKind = ref<RestartWaitKind>('install')
  /** 重启等待探测到「自动回退也未成功」时的页面级提示文案（更新 Card NAlert error；null=无） */
  const updateRestartFailure = ref<string | null>(null)

  /** 框架侧边菜单（服务端按角色过滤后的可见集） */
  const menuItems = ref<PanelMenuItem[]>([])
  const menuLoading = ref(false)
  const menuError = ref(false)

  /** 侧栏菜单显示偏好（v3.11：当前账号隐藏菜单 Key；初始 []，加载完成前与读取失败时按「全部显示」回落） */
  const hiddenMenus = ref<string[]>([])
  /** 是否已完成读取（成功或按回落读取过偏好，避免设置页 Card 加载态误导） */
  const menuPrefsLoaded = ref(false)
  /** 读取失败标记（失败按空数组回落，不阻断侧栏；供设置页 Card 展示行内错误与重试） */
  const menuPrefsError = ref(false)

  /**
   * 登录后新版本提醒（v3.12 / v1.16，全部瞬态内存态，不写任何本地存储或 user_pref）：
   * - loginUpdatePending：登录成功回调（authStore.applySession）置位的一次性自动检查标记；
   * - loginUpdateNotice：非 null 即全局弹窗 NewVersionDialog 可见（仅 updateAvailable=true 时置值）；
   * - pendingUpdateAutoDownload：「开始更新」跳转设置页后自动发起一次下载的瞬态标记（消费即清零）。
   */
  const loginUpdatePending = ref(false)
  const loginUpdateNotice = ref<UpdateCheckResultData | null>(null)
  const pendingUpdateAutoDownload = ref(false)

  /** 监听配置待重启（D-P02 派生标识；settings 页警示横幅，重启后随 false 自动消失） */
  const pendingRestart = computed(() => configDetail.value?.pendingRestart === true)

  /** 拉取配置单例（进入 settings + 每次变更成功后统一 re-fetch，PageSpec 5.1 提交粒度决策） */
  async function loadConfig(): Promise<void> {
    configLoading.value = true
    configError.value = false
    try {
      configDetail.value = await fetchConfigDetail()
    } catch {
      configError.value = true
      // 错误已由拦截器统一提示
    } finally {
      configLoading.value = false
    }
  }

  /** 拉取面板证书状态（进入 settings 与 loadConfig 并行；申请/重试成功后 re-fetch，PageSpec 5.1 Card 5） */
  async function loadCertStatus(): Promise<void> {
    certStatusLoading.value = true
    certStatusError.value = false
    try {
      certStatusData.value = await fetchCertStatus()
    } catch {
      certStatusError.value = true
      // 错误已由拦截器统一提示
    } finally {
      certStatusLoading.value = false
    }
  }

  /** 框架侧边菜单（进入框架后调用一次，D-P07） */
  async function loadMenu(): Promise<void> {
    menuLoading.value = true
    menuError.value = false
    menuItems.value = []
    try {
      const data = await fetchMenuList()
      menuItems.value = data.items
    } catch {
      menuError.value = true
      // 错误已由拦截器统一提示
    } finally {
      menuLoading.value = false
    }
  }

  /**
   * 拉取当前账号的菜单显示偏好（v3.11 D-P35/D-P36；MainLayout 挂载时与 loadMenu 并行）。
   * 失败按空数组「全部显示」回落、不阻断侧栏；menuPrefsError 供设置页 Card 显示行内错误与重试。
   */
  async function loadMenuPrefs(): Promise<void> {
    try {
      const data = await fetchMenuPrefsGet()
      hiddenMenus.value = Array.isArray(data.hidden) ? [...data.hidden] : []
      menuPrefsError.value = false
    } catch {
      hiddenMenus.value = []
      menuPrefsError.value = true
    } finally {
      menuPrefsLoaded.value = true
    }
  }

  /**
   * 保存隐藏菜单列表（成功用响应 hidden 覆盖本地集合——响应为服务端合并保留项后的
   * 完整有效列表，可能含当前菜单树中看不到的 Key；失败抛出由调用方回滚并提示）。
   */
  async function saveMenuPrefs(req: MenuPrefsUpdateReq): Promise<MenuPrefsData> {
    const data = await fetchMenuPrefsUpdate(req)
    hiddenMenus.value = Array.isArray(data.hidden) ? [...data.hidden] : []
    menuPrefsLoaded.value = true
    menuPrefsError.value = false
    return data
  }

  /** 「显示全部」：清空本账号全部隐藏项（含暂不可见已存项；POST {hidden:[], clearAll:true}） */
  async function clearHiddenMenus(): Promise<MenuPrefsData> {
    return saveMenuPrefs({ hidden: [], clearAll: true })
  }

  /** 退出登录 / 切换账号：清空本账号偏好状态，防止串用上一账号的隐藏列表 */
  function resetMenuPrefs(): void {
    hiddenMenus.value = []
    menuPrefsLoaded.value = false
    menuPrefsError.value = false
  }

  /** 登录成功回调置一次性自动检查标记（仅 authStore.applySession 调用；probeCurrent 刷新不置） */
  function markLoginUpdatePending(): void {
    loginUpdatePending.value = true
  }

  /**
   * 消费登录后自动检查标记并最多触发一次 update-check（PageSpec 第 7 节 v1.16「登录后新版本提醒」；
   * 前端契约 v1.1 §11.5 / §11.6）：
   * ① 标记为假直接返回；② 同步消耗标记（确保只触发一次）；③ 仅管理员调用接口
   * （只读 / 自定义角色不调用、不弹窗）；④ silent=true 静默调用——任何失败不弹错、不弹窗、不重试；
   * 仅 updateAvailable=true 时置 loginUpdateNotice（无新版本不弹窗）。
   */
  async function runLoginUpdateCheck(): Promise<void> {
    if (!loginUpdatePending.value) return
    loginUpdatePending.value = false
    if (!useAuthStore().isAdmin) return
    try {
      const data = await fetchUpdateCheckRun({ silent: true })
      if (data.updateAvailable === true) loginUpdateNotice.value = data
    } catch {
      // 静默：不弹窗、不提示、不重试（PANEL_004 / PANEL_005 / 网络 / INTERNAL 一律忽略）
    }
  }

  /** 关闭新版本提醒弹窗（「稍后」/ ESC / 遮罩：仅关闭本次，不写任何存储） */
  function dismissLoginUpdateNotice(): void {
    loginUpdateNotice.value = null
  }

  /** 「开始更新」：置自动下载标记（仅 canDownload=true 时由弹窗调用；设置页更新卡消费一次） */
  function requestUpdateAutoDownload(): void {
    pendingUpdateAutoDownload.value = true
  }

  /** 设置页更新卡消费自动下载标记：读取并清零后返回原值（仅消费一次，刷新不再触发） */
  function consumeUpdateAutoDownload(): boolean {
    const pending = pendingUpdateAutoDownload.value
    pendingUpdateAutoDownload.value = false
    return pending
  }

  /** 退出登录 / 会话失效：清空登录后提醒瞬态状态（不串用上一账号状态） */
  function resetLoginUpdatePrompt(): void {
    loginUpdatePending.value = false
    loginUpdateNotice.value = null
    pendingUpdateAutoDownload.value = false
  }

  /**
   * 拉取更新状态（更新 Card 进入 / 轮询 / 关于页）。silent=true：失败不弹全局提示（轮询与重启等待期
   * 面板不可达属预期），只置 updateStatusError；两种情况均保留上次状态值。
   */
  async function loadUpdateStatus(silent = false): Promise<void> {
    updateStatusLoading.value = true
    updateStatusError.value = false
    try {
      // silent=false 时不传该项（api 层默认行为不变）
      updateStatus.value = await fetchUpdateStatus(silent ? { silent: true } : {})
    } catch {
      updateStatusError.value = true
      // 错误已由拦截器统一提示（silent 时由调用方按需提示）
    } finally {
      updateStatusLoading.value = false
    }
  }

  /** 写入一份更新状态（download 受理响应 / 遮罩探测后重拉；不经 loading 态） */
  function setUpdateStatus(data: PanelUpdateStatusData): void {
    updateStatus.value = data
  }

  /** 安装 / 回退提交成功：进入重启等待（全局遮罩开始探测版本） */
  function beginRestartWait(target: string, kind: RestartWaitKind): void {
    restartTarget.value = target
    restartKind.value = kind
    restartMask.value = true
  }

  /** 结束重启等待（版本已切换 / 已回退 / 回退失败——遮罩消失） */
  function endRestartWait(): void {
    restartMask.value = false
  }

  function setUpdateRestartFailure(text: string | null): void {
    updateRestartFailure.value = text
  }

  return {
    configDetail,
    configLoading,
    configError,
    certStatusData,
    certStatusLoading,
    certStatusError,
    menuItems,
    menuLoading,
    menuError,
    hiddenMenus,
    menuPrefsLoaded,
    menuPrefsError,
    loginUpdatePending,
    loginUpdateNotice,
    pendingUpdateAutoDownload,
    pendingRestart,
    loadConfig,
    loadCertStatus,
    loadMenu,
    loadMenuPrefs,
    saveMenuPrefs,
    clearHiddenMenus,
    resetMenuPrefs,
    markLoginUpdatePending,
    runLoginUpdateCheck,
    dismissLoginUpdateNotice,
    requestUpdateAutoDownload,
    consumeUpdateAutoDownload,
    resetLoginUpdatePrompt,
    updateStatus,
    updateStatusLoading,
    updateStatusError,
    loadUpdateStatus,
    setUpdateStatus,
    restartMask,
    restartTarget,
    restartKind,
    updateRestartFailure,
    beginRestartWait,
    endRestartWait,
    setUpdateRestartFailure
  }
})
