/**
 * firewallStore —— PageSpec 第 1 节显式声明的状态面：
 * backend（status 结论）/ ruleItems / portItems / generatedAt / listParams / inFlight / addDialog 态；
 * v1.1 增：serviceRuleItems / availableServices / addressRuleItems / addressListTypeFilter /
 * zoneItems / zoneInterfaces / defaultZone / 各清单 loading·loaded·stale 标记 /
 * addServiceDialog·addAddressDialog·bindInterfaceModal 态 / 当前默认区域 zone。
 *
 * 刷新纪律（api D-01 按需拉取 + PageSpec 第 2 节纪律表）：
 * - 进入页面 backendStatus 先行 → backend≠none 时激活 Tab 懒加载对应清单（首次切 Tab 亦然；
 *   页签按 capabilities 能力面渲染，D-19）；刷新页头时重新判定能力面；
 * - rule create/delete 成功 → 重拉 ruleList + portList 标记过期（D-04 派生口径）；
 *   serviceRule 增删成功 → 重拉 serviceRuleList + portList 标记过期（放行判定含服务规则，D-20）；
 *   addressRule 增删成功 → 重拉 addressRuleList（名单不影响端口对照，不标记 portList）；
 *   zone 切换/网卡调整成功 → 重拉 zoneList；ruleList / serviceRuleList / addressRuleList /
 *   portList 全部标记过期（默认区域可能已变，清单所呈现的区域随之变化，D-12）；
 *   backendStatus 不重拉（规则操作不改变后端识别结论）；FW_006（等价已存在）未发生变更 → 不重拉；
 * - 无自动轮询（store 不持定时器）；页面卸载 resetView() 清理 Dialog/inFlight/Tab 过期标记。
 * FW_009（正常流程不可达，status 先行）→ 兜底降级引导态；FW_010 → listUnavailable=true 且清空数据
 * （I-01 不显示过期数据，数据区不渲染）。
 */
import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { ApiError } from '@/api/http'
import {
  addressRuleList as fetchAddressRuleList,
  backendStatus as fetchBackendStatus,
  portList,
  ruleList,
  serviceRuleList as fetchServiceRuleList,
  zoneList as fetchZoneList
} from '@/api/firewall'
import type {
  FirewallAddressRuleItem,
  FirewallBackendStatusData,
  FirewallPortItem,
  FirewallRuleItem,
  FirewallServiceRuleItem,
  FirewallZoneInterface,
  FirewallZoneItem
} from '@/types/firewall'
import type { FirewallRuleAction, FirewallRuleProtocol } from '@/types/enums'

/** Tab 1 查询条件（PageSpec 4.1：参数变更即触发 ruleList） */
export interface FirewallListParams {
  /** firewall_rule_action 多选，空=全部（逗号拼接 query action） */
  action: FirewallRuleAction[]
  /** 单选，null=全部 */
  protocol: FirewallRuleProtocol | null
}

/** 页面页签标识（懒加载粒度；服务规则/区域仅 firewalld 能力面渲染，D-19） */
export type FirewallTab = 'rules' | 'serviceRules' | 'addressRules' | 'zones' | 'ports'

/** 名单类型筛选（4.6：白名单=allow / 黑名单=deny,reject / null=全部） */
export type FirewallAddressListType = 'whitelist' | 'blacklist' | null

/** 调整网卡所属区域 Modal 目标（5.7：网卡只读 + 默认值=当前所属区域） */
export interface FirewallBindInterfaceTarget {
  name: string
  zone: string | null
}

export const useFirewallStore = defineStore('firewall', () => {
  /** ---- 页头后端状态（4.0，恒为页面第一数据源） ---- */
  const backend = ref<FirewallBackendStatusData | null>(null)
  const statusLoading = ref(false)
  /** 首拉网络级失败（拦截器已提示；页头呈重试入口） */
  const statusFailed = ref(false)
  /** backend=none 引导态判定（api FW_009/I-01：无后端≠无规则，不呈现空规则列表） */
  const noBackend = computed(() => backend.value?.backend === 'none')
  /** 能力面（D-19：页签照此渲染；null=status 未就绪） */
  const capabilities = computed(() => backend.value?.capabilities ?? null)

  /** 规则所在区域（4.0/4.1 v1.1：取最近一次清单响应 backend.zone / zoneList.defaultZone；ufw 为 null 不呈现） */
  const currentZone = ref<string | null>(null)

  /** ---- Tab 1 端口规则 ---- */
  const ruleItems = ref<FirewallRuleItem[]>([])
  const ruleTotal = ref(0)
  const ruleGeneratedAt = ref<string | null>(null)
  const ruleLoading = ref(false)
  /** Tab 懒加载标记（首次进入 Tab 拉取） */
  const ruleLoaded = ref(false)
  /** 区域切换后的过期标记（切回 Tab 时重拉，D-12） */
  const ruleStale = ref(false)
  const listParams = ref<FirewallListParams>({ action: [], protocol: null })

  /** ---- Tab 2 服务规则（v1.1，仅 firewalld） ---- */
  const serviceRuleItems = ref<FirewallServiceRuleItem[]>([])
  const serviceRuleTotal = ref(0)
  const serviceRuleGeneratedAt = ref<string | null>(null)
  const serviceRuleLoading = ref(false)
  const serviceRuleLoaded = ref(false)
  const serviceRuleStale = ref(false)
  /** 添加服务规则弹窗的服务下拉候选（serviceRuleList 响应 availableServices，D-14） */
  const availableServices = ref<string[]>([])

  /** ---- Tab 3 IP 黑白名单（v1.1，ufw 与 firewalld 均有） ---- */
  const addressRuleItems = ref<FirewallAddressRuleItem[]>([])
  const addressRuleTotal = ref(0)
  const addressRuleGeneratedAt = ref<string | null>(null)
  const addressRuleLoading = ref(false)
  const addressRuleLoaded = ref(false)
  /** 名单类型筛选（默认空=全部；变更即触发 addressRuleList，4.6） */
  const addressListType = ref<FirewallAddressListType>(null)

  /** ---- Tab 4 区域（v1.1，仅 firewalld） ---- */
  const zoneItems = ref<FirewallZoneItem[]>([])
  const zoneTotal = ref(0)
  const zoneGeneratedAt = ref<string | null>(null)
  const zoneInterfaces = ref<FirewallZoneInterface[]>([])
  const zoneLoading = ref(false)
  const zoneLoaded = ref(false)
  const defaultZone = ref('')
  /** 区域级在途互斥（4.7：切换进行中时「设为默认区域」与「调整所属区域」全部禁用） */
  const zoneBusy = ref(false)

  /** ---- Tab 5 监听端口对照 ---- */
  const portItems = ref<FirewallPortItem[]>([])
  const portTotal = ref(0)
  const portGeneratedAt = ref<string | null>(null)
  const portLoading = ref(false)
  const portLoaded = ref(false)
  /** 写操作成功后的过期标记（D-04：openState 为规则×监听读取时派生；切回 Tab 时重拉） */
  const portStale = ref(false)

  /** FW_010 页面级横幅开关（后端已识别但不可用；true=数据区不渲染，I-01） */
  const listUnavailable = ref(false)
  /** FW_013 能力面缺失提示（页签按 capabilities 渲染后正常 UI 不可达；兜底 NAlert） */
  const featureMissing = ref(false)

  /** ---- 行级在途互斥（PageSpec 4.3：该行删除按钮 loading/禁用 + 添加按钮禁用） ---- */
  const inFlightKeys = ref<ReadonlySet<string>>(new Set<string>())
  const hasInFlight = computed(() => inFlightKeys.value.size > 0)

  /** ---- 弹窗态（第 1 节 addDialog / v1.1 addServiceDialog·addAddressDialog·bindInterfaceModal） ---- */
  const addDialogVisible = ref(false)
  const addServiceDialogVisible = ref(false)
  const addAddressDialogVisible = ref(false)
  const bindInterfaceTarget = ref<FirewallBindInterfaceTarget | null>(null)

  /** 清空全部清单投影（FW_009/010 兜底共用） */
  function clearAllLists(): void {
    ruleItems.value = []
    ruleTotal.value = 0
    ruleGeneratedAt.value = null
    serviceRuleItems.value = []
    serviceRuleTotal.value = 0
    serviceRuleGeneratedAt.value = null
    availableServices.value = []
    addressRuleItems.value = []
    addressRuleTotal.value = 0
    addressRuleGeneratedAt.value = null
    zoneItems.value = []
    zoneTotal.value = 0
    zoneGeneratedAt.value = null
    zoneInterfaces.value = []
    defaultZone.value = ''
    currentZone.value = null
    portItems.value = []
    portTotal.value = 0
    portGeneratedAt.value = null
  }

  /** FW_009 兜底：合成 none 结论降级引导态（正常流程不可达——status 先行判定；generatedAt 为本地近似时刻） */
  function markNoBackend(): void {
    backend.value = {
      backend: 'none',
      active: false,
      version: null,
      supportedActions: [],
      capabilities: [],
      generatedAt: new Date().toISOString()
    }
    clearAllLists()
    listUnavailable.value = false
  }

  /** FW_010：清空过期数据 + 页面级横幅（I-01 不显示过期数据） */
  function markUnavailable(): void {
    listUnavailable.value = true
    clearAllLists()
  }

  /** 清单响应随行后端摘要同步页头（api D-02/D-12：backend 摘要随行携带 zone） */
  function syncBackendSummary(summary: {
    backend: 'ufw' | 'firewalld' | 'none'
    active: boolean
    zone?: string | null
  }): void {
    if (backend.value === null) return
    backend.value.backend = summary.backend
    backend.value.active = summary.active
    if (summary.zone !== undefined) currentZone.value = summary.zone
  }

  async function loadStatus(): Promise<void> {
    if (statusLoading.value) return // 刷新按钮 loading 防抖
    statusLoading.value = true
    statusFailed.value = false
    try {
      backend.value = await fetchBackendStatus()
    } catch {
      // 网络/会话级错误已由 http 拦截器统一提示；首拉失败时页头呈重试入口
      if (backend.value === null) statusFailed.value = true
    } finally {
      statusLoading.value = false
    }
  }

  /** backend 可用性守卫（status 先行，PageSpec 第 2 节纪律；引导态不触清单） */
  function listAllowed(): boolean {
    return backend.value !== null && !noBackend.value
  }

  /** FW_009/FW_010 清单加载兜底分流 */
  function handleListError(e: unknown): void {
    if (e instanceof ApiError && e.is('FW_009')) markNoBackend()
    else if (e instanceof ApiError && e.is('FW_010')) markUnavailable()
    else if (e instanceof ApiError && e.is('FW_013')) featureMissing.value = true
    // FW_001（筛选值非法）正常 UI 下拉不可达（PageSpec 第 1 节）；其余由拦截器提示
  }

  async function loadRules(): Promise<void> {
    if (!listAllowed() || ruleLoading.value) return
    ruleLoading.value = true
    listUnavailable.value = false
    try {
      const data = await ruleList({
        action:
          listParams.value.action.length > 0 ? listParams.value.action.join(',') : undefined,
        protocol: listParams.value.protocol ?? undefined
      })
      ruleItems.value = data.items
      ruleTotal.value = data.total
      ruleGeneratedAt.value = data.generatedAt
      ruleLoaded.value = true
      ruleStale.value = false
      syncBackendSummary(data.backend)
    } catch (e) {
      handleListError(e)
    } finally {
      ruleLoading.value = false
    }
  }

  async function loadServiceRules(): Promise<void> {
    if (!listAllowed() || serviceRuleLoading.value) return
    serviceRuleLoading.value = true
    listUnavailable.value = false
    try {
      const data = await fetchServiceRuleList()
      serviceRuleItems.value = data.items
      serviceRuleTotal.value = data.total
      serviceRuleGeneratedAt.value = data.generatedAt
      serviceRuleLoaded.value = true
      serviceRuleStale.value = false
      availableServices.value = data.availableServices
      syncBackendSummary(data.backend)
    } catch (e) {
      handleListError(e)
    } finally {
      serviceRuleLoading.value = false
    }
  }

  async function loadAddressRules(): Promise<void> {
    if (!listAllowed() || addressRuleLoading.value) return
    addressRuleLoading.value = true
    listUnavailable.value = false
    try {
      // 名单类型筛选 → query action（白名单=allow；黑名单=deny,reject；空=不传，api 4.3.4）
      const action =
        addressListType.value === 'whitelist'
          ? 'allow'
          : addressListType.value === 'blacklist'
            ? 'deny,reject'
            : undefined
      const data = await fetchAddressRuleList({ action })
      addressRuleItems.value = data.items
      addressRuleTotal.value = data.total
      addressRuleGeneratedAt.value = data.generatedAt
      addressRuleLoaded.value = true
      syncBackendSummary(data.backend)
    } catch (e) {
      handleListError(e)
    } finally {
      addressRuleLoading.value = false
    }
  }

  async function loadZones(): Promise<void> {
    if (!listAllowed() || zoneLoading.value) return
    zoneLoading.value = true
    listUnavailable.value = false
    try {
      const data = await fetchZoneList()
      zoneItems.value = data.items
      zoneTotal.value = data.total
      zoneGeneratedAt.value = data.generatedAt
      zoneInterfaces.value = data.interfaces
      zoneLoaded.value = true
      defaultZone.value = data.defaultZone
      currentZone.value = data.defaultZone
      syncBackendSummary(data.backend)
    } catch (e) {
      handleListError(e)
    } finally {
      zoneLoading.value = false
    }
  }

  async function loadPorts(): Promise<void> {
    if (!listAllowed() || portLoading.value) return
    portLoading.value = true
    listUnavailable.value = false
    try {
      const data = await portList()
      portItems.value = data.items
      portTotal.value = data.total
      portGeneratedAt.value = data.generatedAt
      portLoaded.value = true
      portStale.value = false
    } catch (e) {
      handleListError(e)
    } finally {
      portLoading.value = false
    }
  }

  /** Tab 懒加载（首次进入拉取；切回仅在已标记过期时重拉，PageSpec 第 2 节纪律） */
  function ensureTabLoaded(tab: FirewallTab): void {
    if (!listAllowed()) return
    switch (tab) {
      case 'rules':
        if (!ruleLoaded.value || ruleStale.value) void loadRules()
        break
      case 'serviceRules':
        if (!serviceRuleLoaded.value || serviceRuleStale.value) void loadServiceRules()
        break
      case 'addressRules':
        if (!addressRuleLoaded.value) void loadAddressRules()
        break
      case 'zones':
        if (!zoneLoaded.value) void loadZones()
        break
      case 'ports':
        if (!portLoaded.value || portStale.value) void loadPorts()
        break
    }
  }

  /** 当前 Tab 清单刷新（页头/Tab 内刷新按钮共用） */
  function reloadTab(tab: FirewallTab): void {
    switch (tab) {
      case 'rules':
        void loadRules()
        break
      case 'serviceRules':
        void loadServiceRules()
        break
      case 'addressRules':
        void loadAddressRules()
        break
      case 'zones':
        void loadZones()
        break
      case 'ports':
        void loadPorts()
        break
    }
  }

  function setActionFilter(actions: FirewallRuleAction[]): void {
    listParams.value.action = [...actions]
    void loadRules()
  }

  function setProtocolFilter(protocol: FirewallRuleProtocol | null): void {
    listParams.value.protocol = protocol
    void loadRules()
  }

  function setAddressListType(t: FirewallAddressListType): void {
    addressListType.value = t
    void loadAddressRules()
  }

  /** 写后关联清单标记（PageSpec 第 2 节纪律 v1.1 增补） */
  function markPortsStale(): void {
    portStale.value = true
  }

  function markRulesStale(): void {
    ruleStale.value = true
  }

  function markServiceRulesStale(): void {
    serviceRuleStale.value = true
  }

  /** 区域切换/网卡调整成功后：四份清单全部标记过期（默认区域可能已变，D-12/D-20） */
  function markAllRuleListsStale(): void {
    ruleStale.value = true
    serviceRuleStale.value = true
    addressRuleLoaded.value = false // 名单重新进入页签时按当前筛选重拉
    portStale.value = true
  }

  function setInFlight(ruleKey: string): void {
    const next = new Set(inFlightKeys.value)
    next.add(ruleKey)
    inFlightKeys.value = next
  }

  function releaseInFlight(ruleKey: string): void {
    const next = new Set(inFlightKeys.value)
    next.delete(ruleKey)
    inFlightKeys.value = next
  }

  function isInFlight(ruleKey: string): boolean {
    return inFlightKeys.value.has(ruleKey)
  }

  function openAddDialog(): void {
    addDialogVisible.value = true
  }

  function closeAddDialog(): void {
    addDialogVisible.value = false
  }

  function openAddServiceDialog(): void {
    addServiceDialogVisible.value = true
  }

  function closeAddServiceDialog(): void {
    addServiceDialogVisible.value = false
  }

  function openAddAddressDialog(): void {
    addAddressDialogVisible.value = true
  }

  function closeAddAddressDialog(): void {
    addAddressDialogVisible.value = false
  }

  function openBindInterface(target: FirewallBindInterfaceTarget): void {
    bindInterfaceTarget.value = target
  }

  function closeBindInterface(): void {
    bindInterfaceTarget.value = null
  }

  /** 页面卸载：清理 Dialog/inFlight/Tab 过期标记（PageSpec 第 2 节纪律末行；投影数据不驻留缓存层） */
  function resetView(): void {
    addDialogVisible.value = false
    addServiceDialogVisible.value = false
    addAddressDialogVisible.value = false
    bindInterfaceTarget.value = null
    inFlightKeys.value = new Set<string>()
    portStale.value = false
    ruleStale.value = false
    serviceRuleStale.value = false
    zoneBusy.value = false
    featureMissing.value = false
  }

  return {
    backend,
    statusLoading,
    statusFailed,
    noBackend,
    capabilities,
    currentZone,
    ruleItems,
    ruleTotal,
    ruleGeneratedAt,
    ruleLoading,
    ruleLoaded,
    ruleStale,
    listParams,
    serviceRuleItems,
    serviceRuleTotal,
    serviceRuleGeneratedAt,
    serviceRuleLoading,
    serviceRuleLoaded,
    serviceRuleStale,
    availableServices,
    addressRuleItems,
    addressRuleTotal,
    addressRuleGeneratedAt,
    addressRuleLoading,
    addressRuleLoaded,
    addressListType,
    zoneItems,
    zoneTotal,
    zoneGeneratedAt,
    zoneInterfaces,
    zoneLoading,
    zoneLoaded,
    defaultZone,
    zoneBusy,
    portItems,
    portTotal,
    portGeneratedAt,
    portLoading,
    portLoaded,
    portStale,
    listUnavailable,
    featureMissing,
    hasInFlight,
    addDialogVisible,
    addServiceDialogVisible,
    addAddressDialogVisible,
    bindInterfaceTarget,
    loadStatus,
    loadRules,
    loadServiceRules,
    loadAddressRules,
    loadZones,
    loadPorts,
    ensureTabLoaded,
    reloadTab,
    setActionFilter,
    setProtocolFilter,
    setAddressListType,
    markPortsStale,
    markRulesStale,
    markServiceRulesStale,
    markAllRuleListsStale,
    markNoBackend,
    markUnavailable,
    setInFlight,
    releaseInFlight,
    isInFlight,
    openAddDialog,
    closeAddDialog,
    openAddServiceDialog,
    closeAddServiceDialog,
    openAddAddressDialog,
    closeAddAddressDialog,
    openBindInterface,
    closeBindInterface,
    resetView
  }
})
