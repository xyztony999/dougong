/**
 * panelStore —— PageSpec 第 1 节声明的跨页面共享状态：
 * configDetail/pendingRestart（settings 页 + 页面级横幅）、menuTree（框架侧边菜单，全局）。
 * D-P07：menuList 服务端按角色过滤下发，前端不硬编码菜单、不做二次过滤；
 * 布局每次挂载重新拉取（登出换角色登录后不残留上一角色菜单）。
 * v3.8（在线更新，PageSpec panel-core 第 1 节状态管理行）：+updateStatus（更新 Card / 关于页共享）、
 * +restartMask（安装 / 回退提交成功后置位——全局遮罩 UpdateRestartMask 据此渲染并探测版本；
 * 遮罩文案与「超过 150 秒」计时由遮罩组件自持，store 只记目标版本与任务种类）。
 */
import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import {
  certStatus as fetchCertStatus,
  configDetail as fetchConfigDetail,
  menuList as fetchMenuList,
  updateStatus as fetchUpdateStatus
} from '@/api/panel'
import type {
  PanelCertStatusData,
  PanelConfigDetail,
  PanelMenuItem,
  PanelUpdateStatusData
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
    pendingRestart,
    loadConfig,
    loadCertStatus,
    loadMenu,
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
