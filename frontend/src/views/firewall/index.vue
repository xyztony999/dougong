<script setup lang="ts">
/**
 * 防火墙页（PageSpec 第 4 节，路由 /firewall；hybrid·Tab 布局）。
 * 结构：页头后端状态 Card（4.0，恒为第一区块，含刷新）→ backend=none 整页引导态（NEmpty，
 * 不渲染页签与任何规则/对照内容）| FW_010 页面级 NAlert（不显示过期数据）| 页签（v1.1 起最多
 * 五页签，按后端能力面 capabilities 渲染 D-19：端口规则 /〔服务规则〕/ IP 黑白名单 /〔区域〕/
 * 监听端口对照——ufw 三页签、firewalld 五页签）+ 添加规则 / 添加服务规则 / 添加名单条目 Dialog
 * + 调整网卡所属区域 Modal（第 5 节，admin 专属）。
 * readonly 子集（ADR-018 负空间）：工具栏无添加按钮、各表操作列整列不渲染；筛选/刷新/页头/
 * 引导态/标注（命中面板端口、包含你当前的访问地址、未放行/无法判定）全部保留（全可看）。
 * 刷新纪律（D-01 按需拉取）：status 先行 / 页签懒加载 / 写后重拉本清单+关联对照标记过期 /
 * 区域切换成功后端口规则、服务规则、名单、端口对照四份清单标记过期（D-12）/ 无轮询无定时器。
 */
import { computed, h, onMounted, onUnmounted, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton, NPopconfirm, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import type { VNode } from 'vue'
import { ApiError } from '@/api/http'
import {
  addressRuleCreate,
  addressRuleDelete,
  appRuleCreate,
  appRuleDelete,
  forwardRuleCreate,
  forwardRuleDelete,
  geoRuleCreate,
  geoRuleDelete,
  icmpRuleCreate,
  icmpRuleDelete,
  masqueradeSet,
  outboundRuleCreate,
  outboundRuleDelete,
  ruleCreate,
  ruleDelete,
  serviceRuleCreate,
  serviceRuleDelete,
  zoneBindInterface,
  zoneSetDefault
} from '@/api/firewall'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useFirewallStore } from '@/stores/firewall'
import type { FirewallTab } from '@/stores/firewall'
import {
  FIREWALL_BACKEND,
  FIREWALL_RULE_ACTION,
  FIREWALL_RULE_PROTOCOL,
  LISTEN_PORT_STATE,
  boolTag,
  dictItem
} from '@/types/enums'
import type { DictItem, FirewallRuleAction, FirewallRuleProtocol } from '@/types/enums'
import type {
  FirewallAddressRuleCreateReq,
  FirewallAddressRuleItem,
  FirewallAppRuleCreateReq,
  FirewallAppRuleItem,
  FirewallDangerInfo,
  FirewallForwardRuleCreateReq,
  FirewallForwardRuleItem,
  FirewallGeoRuleCreateReq,
  FirewallGeoRuleItem,
  FirewallHighRiskInfo,
  FirewallIcmpRuleItem,
  FirewallOutboundRuleCreateReq,
  FirewallOutboundRuleItem,
  FirewallPortItem,
  FirewallRuleCreateReq,
  FirewallRuleItem,
  FirewallServiceRuleCreateReq,
  FirewallServiceRuleItem,
  FirewallZoneItem
} from '@/types/firewall'
import {
  FW_ERROR_TEXT,
  dangerClientIpText,
  dangerHintText,
  highRiskActionLabel,
  isDangerInfo,
  isHighRiskInfo
} from '@/types/firewall'
import { formatDateTime } from '@/utils/format'
import AddRuleModal from './components/AddRuleModal.vue'
import AddServiceRuleModal from './components/AddServiceRuleModal.vue'
import AddAddressRuleModal from './components/AddAddressRuleModal.vue'
import BindInterfaceModal from './components/BindInterfaceModal.vue'
import AddForwardRuleModal from './components/AddForwardRuleModal.vue'
import AddIcmpRuleModal from './components/AddIcmpRuleModal.vue'
import AddOutboundRuleModal from './components/AddOutboundRuleModal.vue'
import GeoRuleModal from './components/GeoRuleModal.vue'
import AddAppRuleModal from './components/AddAppRuleModal.vue'
import {
  countryLabel,
  destinationText,
  entryCountText,
  icmpTypeLabel,
  toAddrText
} from './firewallMeta'

const store = useFirewallStore()
const authStore = useAuthStore()
const message = useMessage()

/** ---- 页签框架（v1.1：按 capabilities 能力面渲染，懒加载；Gate 1 W-07——最多五页签） ---- */

const activeTab = ref<FirewallTab>('rules')

/** 能力面 → 页签集合（PageSpec 4.7a：ufw 五页签 / firewalld 十页签；port_rule 与端口对照恒在） */
const visibleTabs = computed<FirewallTab[]>(() => {
  const caps = store.capabilities
  if (caps === null) return ['rules']
  const tabs: FirewallTab[] = ['rules']
  if (caps.includes('service_rule')) tabs.push('serviceRules')
  if (caps.includes('app_rule')) tabs.push('appRules')
  if (caps.includes('address_rule')) tabs.push('addressRules')
  if (caps.includes('zone')) tabs.push('zones')
  if (caps.includes('forward_port')) tabs.push('forwards')
  if (caps.includes('masquerade')) tabs.push('masquerade')
  if (caps.includes('icmp_block')) tabs.push('icmpRules')
  if (caps.includes('outbound_rule')) tabs.push('outboundRules')
  if (caps.includes('geo_block')) tabs.push('geoRules')
  tabs.push('ports')
  return tabs
})

// 能力面变化（页头刷新后后端切换）时当前页签失效 → 回到端口规则
watch(visibleTabs, (tabs) => {
  if (!tabs.includes(activeTab.value)) activeTab.value = 'rules'
})

watch(activeTab, (tab) => {
  if (!store.noBackend) store.ensureTabLoaded(tab)
})

/** ---- 页头（4.0 后端状态 Card） ---- */

const backendDict = computed<DictItem | null>(() =>
  store.backend === null ? null : dictItem(FIREWALL_BACKEND, store.backend.backend)
)
const activeDict = computed<DictItem | null>(() =>
  store.backend === null ? null : boolTag(store.backend.active, t('运行中'), t('未启用'))
)
const statusGeneratedAtText = computed(() => formatDateTime(store.backend?.generatedAt ?? null))
/** firewalld 时呈现「规则所在区域」（取最近一次清单响应 backend.zone / zoneList.defaultZone，D-12） */
const showZoneRow = computed(
  () => store.backend?.backend === 'firewalld' && store.currentZone != null && store.currentZone !== ''
)

/** 动作支持面灰字说明（supportedActions 服务端权威面，D-01；firewalld v1.1 起为 放行/丢弃/拒绝） */
const supportedText = computed(() => {
  const acts = store.backend?.supportedActions ?? []
  if (acts.length === 0) return '—'
  return acts.map((a) => dictItem(FIREWALL_RULE_ACTION, a).label).join(t('，'))
})

/** 页头刷新：重拉 backendStatus + 当前 Tab 清单（loading 防抖在 store） */
async function refreshAll(): Promise<void> {
  await store.loadStatus()
  if (store.backend === null || store.noBackend) return
  store.reloadTab(activeTab.value)
}

/** ---- Tab 1 工具条（4.1 参数变更即触发 ruleList；readonly 无添加按钮——负空间） ---- */

const actionOptions = computed<SelectOption[]>(() =>
  (Object.keys(FIREWALL_RULE_ACTION) as FirewallRuleAction[]).map((v) => ({
    label: FIREWALL_RULE_ACTION[v].label,
    value: v
  }))
)
const protocolOptions = computed<SelectOption[]>(() =>
  (Object.keys(FIREWALL_RULE_PROTOCOL) as FirewallRuleProtocol[]).map((v) => ({
    label: FIREWALL_RULE_PROTOCOL[v].label,
    value: v
  }))
)

const actionFilter = ref<FirewallRuleAction[]>([...store.listParams.action])
const protocolFilter = ref<FirewallRuleProtocol | null>(store.listParams.protocol)

watch(actionFilter, (v) => store.setActionFilter(v))
watch(protocolFilter, (v) => store.setProtocolFilter(v))

const ruleGeneratedAtText = computed(() => formatDateTime(store.ruleGeneratedAt))

/** 名单类型筛选下拉（4.6：白名单/黑名单两值；空=全部） */
const addressTypeOptions = computed<SelectOption[]>(() => [
  { label: t('白名单'), value: 'whitelist' },
  { label: t('黑名单'), value: 'blacklist' }
])

/** 调整网卡所属区域 Modal 显隐（目标非空=打开） */
const bindInterfaceShow = computed({
  get: () => store.bindInterfaceTarget !== null,
  set: (v: boolean) => {
    if (!v) store.closeBindInterface()
  }
})

/** 区域下拉候选（区域表全部区域名，5.7） */
const zoneNameOptions = computed<string[]>(() => store.zoneItems.map((z) => z.name))
const serviceRuleGeneratedAtText = computed(() => formatDateTime(store.serviceRuleGeneratedAt))
const addressRuleGeneratedAtText = computed(() => formatDateTime(store.addressRuleGeneratedAt))
const zoneGeneratedAtText = computed(() => formatDateTime(store.zoneGeneratedAt))
const portGeneratedAtText = computed(() => formatDateTime(store.portGeneratedAt))
const forwardGeneratedAtText = computed(() => formatDateTime(store.forwardRuleGeneratedAt))
const masqueradeGeneratedAtText = computed(() => formatDateTime(store.masquerade?.generatedAt ?? null))
const icmpGeneratedAtText = computed(() => formatDateTime(store.icmpRuleGeneratedAt))
const outboundGeneratedAtText = computed(() => formatDateTime(store.outboundRuleGeneratedAt))
const geoGeneratedAtText = computed(() => formatDateTime(store.geoRuleGeneratedAt))
const appGeneratedAtText = computed(() => formatDateTime(store.appRuleGeneratedAt))

/** ---- 添加规则 Dialog（第 5 节，admin 专属；提交由本页编排以承载 FW_005/006/007/008 分流） ---- */

const createSubmitting = ref(false)
const createServerErrors = ref<{ port: string | null; source: string | null }>({
  port: null,
  source: null
})

function setCreateErrors(port: string | null, source: string | null): void {
  createServerErrors.value = { port, source }
}

function openAddDialog(): void {
  setCreateErrors(null, null)
  store.openAddDialog()
}

/** ---- FW_005 三维度危险确认（5.3 v1.1：端口 / 来源 / 区域共用；服务端权威判定，
 *      确认后原请求追加 confirmDanger 重提交，不记忆——pendingDanger 八类） ---- */

type PendingDanger =
  | { kind: 'ruleCreate'; req: Omit<FirewallRuleCreateReq, 'confirmDanger'> }
  | { kind: 'ruleDelete'; ruleKey: string }
  | { kind: 'serviceRuleCreate'; req: Omit<FirewallServiceRuleCreateReq, 'confirmDanger'> }
  | { kind: 'serviceRuleDelete'; ruleKey: string }
  | { kind: 'addressRuleCreate'; req: Omit<FirewallAddressRuleCreateReq, 'confirmDanger'> }
  | { kind: 'addressRuleDelete'; ruleKey: string }
  | { kind: 'zoneSetDefault'; zone: string }
  | { kind: 'zoneBindInterface'; zone: string; iface: string }
  // v1.2 新增涉险请求（与 FW_016 共用 confirmDanger 标记；服务端权威顺序 FW_005 → FW_016）
  | { kind: 'forwardRuleCreate'; req: Omit<FirewallForwardRuleCreateReq, 'confirmDanger'> }
  | { kind: 'forwardRuleDelete'; ruleKey: string }
  | { kind: 'masqueradeSet'; enabled: boolean }
  | { kind: 'geoRuleCreate'; req: Omit<FirewallGeoRuleCreateReq, 'confirmDanger'>; countryName?: string }
  | { kind: 'geoRuleDelete'; ruleKey: string }
  | { kind: 'appRuleCreate'; req: Omit<FirewallAppRuleCreateReq, 'confirmDanger'> }
  | { kind: 'appRuleDelete'; ruleKey: string }

const pendingDanger = ref<PendingDanger | null>(null)
const dangerInfo = ref<FirewallDangerInfo | null>(null)
const dangerBusy = ref(false)

function openDanger(pending: PendingDanger, data: unknown): void {
  pendingDanger.value = pending
  dangerInfo.value = isDangerInfo(data) ? data : null
}

function closeDanger(): void {
  pendingDanger.value = null
  dangerInfo.value = null
}

/** 警示文案（5.3：data.hint 服务端优先；client_source 且访问地址未知时换替代文案——Gate 1 W-03） */
const dangerHint = computed(() => dangerHintText(dangerInfo.value))

/** 命中详情（NDescriptions 单列；空值不显示）：按维度列出 5.3 表字段 */
/** v1.2 新涉险请求的操作用自然语言（服务端 data.action 为 create/delete/set，不套规则动作字典） */
function dangerActionLabelOf(pending: PendingDanger | null, info: FirewallDangerInfo): string {
  if (pending !== null) {
    switch (pending.kind) {
      case 'forwardRuleCreate':
        return t('添加端口转发')
      case 'forwardRuleDelete':
        return t('删除端口转发')
      case 'masqueradeSet':
        return t('切换地址伪装')
      case 'geoRuleCreate':
        return t('添加地区封禁', undefined, 'action')
      case 'geoRuleDelete':
        return t('删除地区封禁', undefined, 'action')
      case 'appRuleCreate':
        return t('添加应用配置规则', undefined, 'action')
      case 'appRuleDelete':
        return t('删除应用配置规则', undefined, 'action')
      default:
        break
    }
  }
  return dictItem(FIREWALL_RULE_ACTION, info.action).label
}

const dangerDetailRows = computed<{ label: string; value: string }[]>(() => {
  const info = dangerInfo.value
  const pending = pendingDanger.value
  if (info === null) return []
  const actionLabel = dangerActionLabelOf(pending, info)
  const rows: { label: string; value: string }[] = [
    { label: t('面板端口'), value: String(info.panelPort) }
  ]
  if (info.hit === 'panel_port') {
    rows.push({ label: t('规则端口 / 服务'), value: info.service ?? info.rulePort })
    rows.push({ label: t('动作'), value: actionLabel })
  } else if (info.hit === 'client_source') {
    if (info.countryCode != null && info.countryCode !== '') {
      rows.push({ label: t('国家/地区'), value: info.countryCode })
    }
    rows.push({ label: t('条目地址'), value: info.address ?? '' })
    const ip = dangerClientIpText(info)
    if (ip !== null) rows.push({ label: t('你的访问地址'), value: ip })
    rows.push({ label: t('动作'), value: actionLabel })
  } else {
    rows.push({ label: t('目标区域'), value: info.zone ?? '' })
    const isBind = pending?.kind === 'zoneBindInterface'
    rows.push({ label: t('操作'), value: isBind ? t('调整网卡所属区域') : t('设为默认区域') })
    if (isBind) rows.push({ label: t('网卡'), value: info.interface ?? '' })
  }
  return rows.filter((r) => r.value !== '')
})

async function onDangerConfirm(): Promise<void> {
  const pending = pendingDanger.value
  if (pending === null) return
  dangerBusy.value = true
  try {
    switch (pending.kind) {
      case 'ruleCreate':
        await execCreate(pending.req, true)
        break
      case 'ruleDelete':
        await execDelete(pending.ruleKey, true)
        break
      case 'serviceRuleCreate':
        await execServiceCreate(pending.req, true)
        break
      case 'serviceRuleDelete':
        await execServiceDelete(pending.ruleKey, true)
        break
      case 'addressRuleCreate':
        await execAddressCreate(pending.req, true)
        break
      case 'addressRuleDelete':
        await execAddressDelete(pending.ruleKey, true)
        break
      case 'zoneSetDefault':
        await execZoneSetDefault(pending.zone, true)
        break
      case 'zoneBindInterface':
        await execZoneBind(pending.zone, pending.iface, true)
        break
      case 'forwardRuleCreate':
        await execForwardCreate(pending.req, true)
        break
      case 'forwardRuleDelete':
        await execForwardDelete(pending.ruleKey, true)
        break
      case 'masqueradeSet':
        await execMasquerade(pending.enabled, true)
        break
      case 'geoRuleCreate':
        await execGeoCreate(pending.req.countryCode, true, pending.countryName)
        break
      case 'geoRuleDelete':
        await execGeoDelete(pending.ruleKey, true)
        break
      case 'appRuleCreate':
        await execAppCreate(pending.req, true)
        break
      case 'appRuleDelete':
        await execAppDelete(pending.ruleKey, true)
        break
    }
  } finally {
    dangerBusy.value = false
    closeDanger() // 本次涉险提交已终结（成功/终态错误均由各自路径反馈）
  }
}

/** ---- FW_007 部分生效说明（5.4：如实反馈两层状态，不虚构全成功；关闭后重拉当前清单） ---- */

const partialVisible = ref(false)

function closePartial(): void {
  partialVisible.value = false
  // 关闭后重拉当前页签清单 + 端口对照（涉及区域操作时区域清单由各自路径另拉）
  store.reloadTab(activeTab.value)
}

/** ---- FW_008 data.reason 收窄 ---- */

function execReason(data: unknown): string {
  if (typeof data === 'object' && data !== null) {
    const reason = (data as Record<string, unknown>).reason
    if (typeof reason === 'string' && reason !== '') return reason
  }
  return t('未知原因')
}

/** 错误码文案拼接执行原因（全角冒号保留在词条中，英文用 ASCII 冒号） */
function errorWithReason(code: string, data: unknown): string {
  return t('{message}：{reason}', { message: FW_ERROR_TEXT[code], reason: execReason(data) })
}

/** ---- 端口规则写动作（4.3 在途互斥：行级 inFlight + 添加按钮禁用；成功重拉规则+对照标记过期） ---- */

async function execCreate(
  req: Omit<FirewallRuleCreateReq, 'confirmDanger'>,
  confirmed: boolean
): Promise<void> {
  try {
    await ruleCreate({ ...req, confirmDanger: confirmed ? true : undefined })
    message.success(t('规则已添加'))
    store.closeAddDialog()
    setCreateErrors(null, null)
    await store.loadRules()
    store.markPortsStale()
  } catch (e) {
    handleCreateError(e, req)
  }
}

function handleCreateError(e: unknown, req: Omit<FirewallRuleCreateReq, 'confirmDanger'>): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'ruleCreate', req }, e.data)
    return
  }
  if (e.is('FW_006')) {
    // 等价规则已存在，不静默（D-07）；未发生变更 → 关闭 Dialog、不重拉
    message.warning(FW_ERROR_TEXT['FW_006'])
    store.closeAddDialog()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    store.closeAddDialog()
    store.markPortsStale()
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data)) // Dialog 保持打开供修正重试
    return
  }
  if (e.is('FW_001')) {
    setCreateErrors(FW_ERROR_TEXT['FW_001'], null) // Dialog 内字段错误（正常 UI 预校验不可达）
    return
  }
  if (e.is('FW_002')) {
    setCreateErrors(null, FW_ERROR_TEXT['FW_002'])
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend() // 兜底跳引导态（正常流程不可达，status 先行）
    store.closeAddDialog()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    store.closeAddDialog()
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text) // FW_004 兜底（动作下拉仅列权威面，正常 UI 不可达）
}

async function onCreateSubmit(
  values: { port: string; protocol: FirewallRuleProtocol; source?: string; action: FirewallRuleAction }
): Promise<void> {
  createSubmitting.value = true
  try {
    await execCreate(values, false)
  } finally {
    createSubmitting.value = false
  }
}

async function onDelete(row: FirewallRuleItem): Promise<void> {
  await execDelete(row.ruleKey, false)
}

async function execDelete(ruleKey: string, confirmed: boolean): Promise<void> {
  store.setInFlight(ruleKey) // 该行按钮 loading/禁用 + 添加按钮禁用（防重复提交）
  try {
    await ruleDelete({ ruleKey, confirmDanger: confirmed ? true : undefined })
    message.success(t('规则已删除'))
    await store.loadRules()
    store.markPortsStale()
  } catch (e) {
    handleDeleteError(e, ruleKey)
  } finally {
    store.releaseInFlight(ruleKey)
  }
}

function handleDeleteError(e: unknown, ruleKey: string): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'ruleDelete', ruleKey }, e.data)
    return
  }
  if (e.is('FW_003')) {
    message.warning(FW_ERROR_TEXT['FW_003'])
    void store.loadRules() // 实况同步（可能已在面板外删除，api D-07）
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    store.markPortsStale()
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text) // FW_001（ruleKey 非空）正常 UI 不可达兜底
}

/** ---- 服务规则写动作（4.5 v1.1；成功重拉服务规则 + 端口对照标记过期 D-20） ---- */

const serviceCreateSubmitting = ref(false)
const serviceCreateServerErrors = ref<{ service: string | null; source: string | null }>({
  service: null,
  source: null
})

function setServiceCreateErrors(service: string | null, source: string | null): void {
  serviceCreateServerErrors.value = { service, source }
}

function openAddServiceDialog(): void {
  setServiceCreateErrors(null, null)
  store.openAddServiceDialog()
}

async function execServiceCreate(
  req: Omit<FirewallServiceRuleCreateReq, 'confirmDanger'>,
  confirmed: boolean
): Promise<void> {
  try {
    await serviceRuleCreate({ ...req, confirmDanger: confirmed ? true : undefined })
    message.success(t('服务规则已添加'))
    store.closeAddServiceDialog()
    setServiceCreateErrors(null, null)
    await store.loadServiceRules()
    store.markPortsStale()
  } catch (e) {
    handleServiceCreateError(e, req)
  }
}

function handleServiceCreateError(
  e: unknown,
  req: Omit<FirewallServiceRuleCreateReq, 'confirmDanger'>
): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'serviceRuleCreate', req }, e.data)
    return
  }
  if (e.is('FW_006')) {
    message.warning(t('等价规则已存在，未重复添加'))
    store.closeAddServiceDialog()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    store.closeAddServiceDialog()
    store.markPortsStale()
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data)) // Dialog 保持打开供修正重试
    return
  }
  if (e.is('FW_012')) {
    setServiceCreateErrors(FW_ERROR_TEXT['FW_012'], null) // Dialog 内字段错误（保持打开）
    return
  }
  if (e.is('FW_002')) {
    setServiceCreateErrors(null, FW_ERROR_TEXT['FW_002'])
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    store.closeAddServiceDialog()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    store.closeAddServiceDialog()
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text) // FW_001（动作值域）正常 UI 不可达兜底
}

async function onServiceCreateSubmit(values: {
  service: string
  source?: string
  action: FirewallRuleAction
}): Promise<void> {
  serviceCreateSubmitting.value = true
  try {
    await execServiceCreate(values, false)
  } finally {
    serviceCreateSubmitting.value = false
  }
}

async function execServiceDelete(ruleKey: string, confirmed: boolean): Promise<void> {
  store.setInFlight(ruleKey)
  try {
    await serviceRuleDelete({ ruleKey, confirmDanger: confirmed ? true : undefined })
    message.success(t('服务规则已删除'))
    await store.loadServiceRules()
    store.markPortsStale()
  } catch (e) {
    handleServiceDeleteError(e, ruleKey)
  } finally {
    store.releaseInFlight(ruleKey)
  }
}

function handleServiceDeleteError(e: unknown, ruleKey: string): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'serviceRuleDelete', ruleKey }, e.data)
    return
  }
  if (e.is('FW_003')) {
    message.warning(FW_ERROR_TEXT['FW_003'])
    void store.loadServiceRules()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    store.markPortsStale()
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

/** ---- 名单写动作（4.6 v1.1；成功重拉名单——不影响端口对照，不标记 portList） ---- */

const addressCreateSubmitting = ref(false)
const addressCreateServerErrors = ref<{ address: string | null }>({ address: null })

function openAddAddressDialog(): void {
  addressCreateServerErrors.value = { address: null }
  store.openAddAddressDialog()
}

/** FW_003 名单口径文案（4.6：「该条目已不存在」） */
const ADDRESS_GONE_TEXT = '该条目已不存在（可能已在面板外删除）'

async function execAddressCreate(
  req: Omit<FirewallAddressRuleCreateReq, 'confirmDanger'>,
  confirmed: boolean
): Promise<void> {
  try {
    await addressRuleCreate({ ...req, confirmDanger: confirmed ? true : undefined })
    message.success(t('名单条目已添加'))
    store.closeAddAddressDialog()
    addressCreateServerErrors.value = { address: null }
    await store.loadAddressRules() // 名单类型筛选保持（以当前参数重拉）
  } catch (e) {
    handleAddressCreateError(e, req)
  }
}

function handleAddressCreateError(
  e: unknown,
  req: Omit<FirewallAddressRuleCreateReq, 'confirmDanger'>
): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    // 来源维度（client_source）：地址范围包含你的访问地址，或服务端无法确定访问地址（一律二次确认，D-16②）
    openDanger({ kind: 'addressRuleCreate', req }, e.data)
    return
  }
  if (e.is('FW_006')) {
    message.warning(t('等价条目已存在，未重复添加'))
    store.closeAddAddressDialog()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    store.closeAddAddressDialog()
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data)) // Dialog 保持打开供修正重试
    return
  }
  if (e.is('FW_011')) {
    addressCreateServerErrors.value = { address: FW_ERROR_TEXT['FW_011'] } // 地址字段错误（保持打开）
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    store.closeAddAddressDialog()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    store.closeAddAddressDialog()
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

async function onAddressCreateSubmit(values: {
  address: string
  action: FirewallRuleAction
}): Promise<void> {
  addressCreateSubmitting.value = true
  try {
    await execAddressCreate(values, false)
  } finally {
    addressCreateSubmitting.value = false
  }
}

async function execAddressDelete(ruleKey: string, confirmed: boolean): Promise<void> {
  store.setInFlight(ruleKey)
  try {
    await addressRuleDelete({ ruleKey, confirmDanger: confirmed ? true : undefined })
    message.success(t('名单条目已删除'))
    await store.loadAddressRules()
  } catch (e) {
    handleAddressDeleteError(e, ruleKey)
  } finally {
    store.releaseInFlight(ruleKey)
  }
}

function handleAddressDeleteError(e: unknown, ruleKey: string): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'addressRuleDelete', ruleKey }, e.data)
    return
  }
  if (e.is('FW_003')) {
    message.warning(t(ADDRESS_GONE_TEXT))
    void store.loadAddressRules()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

/** ---- 区域写动作（4.7 v1.1；区域级互斥 zoneBusy——切换进行中两表按钮全部禁用；
 *      成功重拉 zoneList + 四份清单标记过期 D-12；changed=false 未执行不重拉） ---- */

const zoneBindSubmitting = ref(false)
const zoneBindServerError = ref<string | null>(null)

async function execZoneSetDefault(zone: string, confirmed: boolean): Promise<void> {
  if (store.zoneBusy) return // 区域级互斥（切换进行中不接受第二个提交，防重复写）
  store.zoneBusy = true
  try {
    const out = await zoneSetDefault({ zone, confirmDanger: confirmed ? true : undefined })
    if (out.changed) {
      message.success(t('默认区域已切换为 {zone}', { zone: out.zone }))
      await store.loadZones()
      store.markAllRuleListsStale()
    } else {
      message.info(t('{zone} 已经是默认区域', { zone: out.zone })) // 目标状态已达成，未执行、不重拉
    }
  } catch (e) {
    handleZoneSetDefaultError(e)
  } finally {
    store.zoneBusy = false
  }
}

function handleZoneSetDefaultError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    // 区域维度（zone_switch）：目标区域未放行面板端口（运行态+永久配置双层从严评估，D-17）
    // ——zone 参数从最近一次区域行取（openDanger 前已持有）
    const zone = lastZoneTarget.value
    if (zone !== null) openDanger({ kind: 'zoneSetDefault', zone }, e.data)
    return
  }
  if (e.is('FW_014')) {
    message.error(FW_ERROR_TEXT['FW_014'])
    void store.loadZones()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    void store.loadZones()
    store.markAllRuleListsStale()
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

/** FW_005 触发时暂存的区域目标（ApiError.data 不含请求参数，pendingDanger 需要回提值） */
const lastZoneTarget = ref<string | null>(null)

function requestZoneSetDefault(zone: string): void {
  lastZoneTarget.value = zone
  void execZoneSetDefault(zone, false)
}

async function execZoneBind(zone: string, iface: string, confirmed: boolean): Promise<void> {
  if (store.zoneBusy) return // 区域级互斥（同上）
  store.zoneBusy = true
  zoneBindServerError.value = null
  try {
    const out = await zoneBindInterface({
      zone,
      interface: iface,
      confirmDanger: confirmed ? true : undefined
    })
    if (out.changed) {
      message.success(t('网卡 {iface} 已调整到区域 {zone}', { iface: out.interface, zone: out.zone }))
      store.closeBindInterface()
      await store.loadZones()
      store.markAllRuleListsStale()
    } else {
      message.info(t('网卡 {iface} 已在该区域', { iface: out.interface })) // 目标状态已达成，未执行
      store.closeBindInterface()
    }
  } catch (e) {
    handleZoneBindError(e, zone, iface)
  } finally {
    store.zoneBusy = false
  }
}

function handleZoneBindError(e: unknown, zone: string, iface: string): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    lastZoneTarget.value = zone
    lastBindInterface.value = iface
    openDanger({ kind: 'zoneBindInterface', zone, iface }, e.data)
    return
  }
  if (e.is('FW_014')) {
    zoneBindServerError.value = t('区域不存在，请刷新后重试') // Modal 内错误（保持打开）
    void store.loadZones()
    return
  }
  if (e.is('FW_015')) {
    zoneBindServerError.value = FW_ERROR_TEXT['FW_015'] // Modal 内错误（保持打开）
    void store.loadZones()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    store.closeBindInterface()
    void store.loadZones()
    store.markAllRuleListsStale()
    return
  }
  if (e.is('FW_008')) {
    zoneBindServerError.value = errorWithReason('FW_008', e.data) // Modal 内错误
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    store.closeBindInterface()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    store.closeBindInterface()
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

const lastBindInterface = ref<string | null>(null)

function onZoneBindSubmit(zone: string): void {
  const target = store.bindInterfaceTarget
  if (target === null) return
  void execZoneBind(zone, target.name, false)
}

/** ---- v1.2 高风险操作二次确认（FW_016，PageSpec 5.13；服务端权威判定，前端不预弹） ---- */

type PendingHighRisk =
  | { kind: 'forwardRuleCreate'; req: Omit<FirewallForwardRuleCreateReq, 'confirmDanger'> }
  | { kind: 'forwardRuleDelete'; ruleKey: string; sourcePort?: string }
  | { kind: 'masqueradeSet'; enabled: boolean }
  | { kind: 'geoRuleCreate'; req: Omit<FirewallGeoRuleCreateReq, 'confirmDanger'>; countryName?: string }
  | { kind: 'geoRuleDelete'; ruleKey: string; countryName?: string }
  | { kind: 'appRuleCreate'; req: Omit<FirewallAppRuleCreateReq, 'confirmDanger'> }
  | { kind: 'appRuleDelete'; ruleKey: string }

const pendingHighRisk = ref<PendingHighRisk | null>(null)
const highRiskInfo = ref<FirewallHighRiskInfo | null>(null)
const highRiskBusy = ref(false)

function openHighRisk(pending: PendingHighRisk, data: unknown): void {
  pendingHighRisk.value = pending
  highRiskInfo.value = isHighRiskInfo(data) ? data : null
}

function closeHighRisk(): void {
  pendingHighRisk.value = null
  highRiskInfo.value = null
}

const highRiskHint = computed(() => highRiskInfo.value?.hint ?? '')

/** 操作名：优先服务端 data.action 映射（api 取值域 forward_add 等），缺失按当前待确认请求兜底 */
const highRiskActionText = computed(() => {
  const info = highRiskInfo.value
  if (info !== null) return highRiskActionLabel(info.action)
  const p = pendingHighRisk.value
  if (p === null) return ''
  if (p.kind === 'masqueradeSet') return p.enabled ? t('开启地址伪装', undefined, 'action') : t('关闭地址伪装', undefined, 'action')
  if (p.kind === 'forwardRuleCreate' || p.kind === 'forwardRuleDelete') return t('端口转发')
  if (p.kind === 'geoRuleCreate' || p.kind === 'geoRuleDelete') return t('地区封禁')
  return t('应用配置规则')
})

/** 高风险确认详情：操作 + 关键参数（来自当前请求） */
const highRiskDetailRows = computed<{ label: string; value: string }[]>(() => {
  const p = pendingHighRisk.value
  const rows: { label: string; value: string }[] = [
    { label: t('操作'), value: highRiskActionText.value }
  ]
  if (p === null) return rows
  if (p.kind === 'forwardRuleCreate') {
    rows.push({ label: t('来源端口'), value: p.req.port })
    rows.push({ label: t('协议'), value: p.req.protocol })
    rows.push({ label: t('目标端口'), value: p.req.toPort })
    rows.push({
      label: t('目标地址'),
      value: p.req.toAddr ?? t('本机')
    })
  } else if (p.kind === 'forwardRuleDelete') {
    rows.push({ label: t('转发规则'), value: p.sourcePort ?? p.ruleKey })
  } else if (p.kind === 'masqueradeSet') {
    rows.push({ label: t('目标状态'), value: p.enabled ? t('开启') : t('关闭') })
  } else if (p.kind === 'geoRuleCreate') {
    rows.push({ label: t('国家/地区'), value: p.countryName ?? p.req.countryCode })
  } else if (p.kind === 'geoRuleDelete') {
    rows.push({ label: t('国家/地区'), value: p.countryName ?? p.ruleKey })
  } else if (p.kind === 'appRuleCreate') {
    rows.push({ label: t('应用配置'), value: p.req.app })
    rows.push({ label: t('来源限制'), value: p.req.source ?? t('任意') })
    rows.push({ label: t('处理方式'), value: p.req.action })
  } else {
    rows.push({ label: t('规则'), value: p.ruleKey })
  }
  return rows.filter((r) => r.value !== '')
})

async function onHighRiskConfirm(): Promise<void> {
  const pending = pendingHighRisk.value
  if (pending === null) return
  highRiskBusy.value = true
  try {
    switch (pending.kind) {
      case 'forwardRuleCreate':
        await execForwardCreate(pending.req, true)
        break
      case 'forwardRuleDelete':
        await execForwardDelete(pending.ruleKey, true)
        break
      case 'masqueradeSet':
        await execMasquerade(pending.enabled, true)
        break
      case 'geoRuleCreate':
        await execGeoCreate(pending.req.countryCode, true, pending.countryName)
        break
      case 'geoRuleDelete':
        await execGeoDelete(pending.ruleKey, true)
        break
      case 'appRuleCreate':
        await execAppCreate(pending.req, true)
        break
      case 'appRuleDelete':
        await execAppDelete(pending.ruleKey, true)
        break
    }
  } finally {
    highRiskBusy.value = false
    closeHighRisk()
  }
}

/** ---- v1.2 端口转发写动作（仅 firewalld；FW_005 端口维度 → FW_016 高风险；成功重拉清单） ---- */

const forwardDialogShow = ref(false)
const forwardCreateSubmitting = ref(false)
const forwardServerErrors = ref<{ port: string | null; toPort: string | null; toAddr: string | null }>({
  port: null,
  toPort: null,
  toAddr: null
})

function openAddForwardDialog(): void {
  forwardServerErrors.value = { port: null, toPort: null, toAddr: null }
  forwardDialogShow.value = true
}

async function execForwardCreate(
  req: Omit<FirewallForwardRuleCreateReq, 'confirmDanger'>,
  confirmed: boolean
): Promise<void> {
  try {
    await forwardRuleCreate({ ...req, confirmDanger: confirmed ? true : undefined })
    message.success(t('端口转发规则已添加'))
    forwardDialogShow.value = false
    forwardServerErrors.value = { port: null, toPort: null, toAddr: null }
    await store.loadForwardRules()
  } catch (e) {
    handleForwardCreateError(e, req)
  }
}

function handleForwardCreateError(
  e: unknown,
  req: Omit<FirewallForwardRuleCreateReq, 'confirmDanger'>
): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'forwardRuleCreate', req }, e.data)
    return
  }
  if (e.is('FW_016')) {
    openHighRisk({ kind: 'forwardRuleCreate', req }, e.data)
    return
  }
  if (e.is('FW_006')) {
    message.warning(FW_ERROR_TEXT['FW_006'])
    forwardDialogShow.value = false
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    forwardDialogShow.value = false
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_001')) {
    forwardServerErrors.value = {
      ...forwardServerErrors.value,
      port: FW_ERROR_TEXT['FW_001']
    }
    return
  }
  if (e.is('FW_011')) {
    forwardServerErrors.value = { ...forwardServerErrors.value, toAddr: FW_ERROR_TEXT['FW_011'] }
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    forwardDialogShow.value = false
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    forwardDialogShow.value = false
    return
  }
  if (e.is('FW_013')) {
    message.info(FW_ERROR_TEXT['FW_013'])
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

async function onForwardCreateSubmit(values: {
  port: string
  protocol: FirewallRuleProtocol
  toPort: string
  toAddr?: string
}): Promise<void> {
  forwardCreateSubmitting.value = true
  try {
    await execForwardCreate(values, false)
  } finally {
    forwardCreateSubmitting.value = false
  }
}

async function execForwardDelete(ruleKey: string, confirmed: boolean): Promise<void> {
  store.setInFlight(ruleKey)
  try {
    await forwardRuleDelete({ ruleKey, confirmDanger: confirmed ? true : undefined })
    message.success(t('端口转发规则已删除'))
    await store.loadForwardRules()
  } catch (e) {
    handleForwardDeleteError(e, ruleKey)
  } finally {
    store.releaseInFlight(ruleKey)
  }
}

function handleForwardDeleteError(e: unknown, ruleKey: string): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'forwardRuleDelete', ruleKey }, e.data)
    return
  }
  if (e.is('FW_016')) {
    const row = store.forwardRuleItems.find((r) => r.ruleKey === ruleKey)
    openHighRisk({ kind: 'forwardRuleDelete', ruleKey, sourcePort: row?.sourcePort }, e.data)
    return
  }
  if (e.is('FW_003')) {
    message.warning(FW_ERROR_TEXT['FW_003'])
    void store.loadForwardRules()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    return
  }
  if (e.is('FW_013')) {
    message.info(FW_ERROR_TEXT['FW_013'])
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

/** ---- v1.2 地址伪装（仅 firewalld；FW_016 高风险确认；changed=false 不重拉不记审计） ---- */

async function execMasquerade(enabled: boolean, confirmed: boolean): Promise<void> {
  if (store.masqueradeBusy) return
  store.masqueradeBusy = true
  try {
    const out = await masqueradeSet({ enabled, confirmDanger: confirmed ? true : undefined })
    if (out.changed) {
      message.success(out.enabled ? t('地址伪装已开启') : t('地址伪装已关闭'))
      await store.loadMasquerade()
    } else {
      message.info(t('地址伪装已处于该状态'))
    }
  } catch (e) {
    handleMasqueradeError(e, enabled)
  } finally {
    store.masqueradeBusy = false
  }
}

function handleMasqueradeError(e: unknown, enabled: boolean): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_016')) {
    openHighRisk({ kind: 'masqueradeSet', enabled }, e.data)
    return
  }
  if (e.is('FW_005')) {
    openDanger({ kind: 'masqueradeSet', enabled }, e.data)
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    void store.loadMasquerade()
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    return
  }
  if (e.is('FW_013')) {
    message.info(FW_ERROR_TEXT['FW_013'])
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

function onMasqueradeToggle(enabled: boolean): void {
  if (!authStore.isAdmin) return
  if (store.masquerade === null) return
  void execMasquerade(enabled, false)
}

/** ---- v1.2 ICMP 阻断写动作（仅 firewalld；FW_019 字段错误；成功重拉清单） ---- */

const icmpDialogShow = ref(false)
const icmpCreateSubmitting = ref(false)
const icmpServerError = ref<string | null>(null)

function openAddIcmpDialog(): void {
  icmpServerError.value = null
  icmpDialogShow.value = true
}

async function execIcmpCreate(icmpType: string): Promise<void> {
  try {
    await icmpRuleCreate({ icmpType })
    message.success(t('已阻断 {type}', { type: icmpType }))
    icmpDialogShow.value = false
    icmpServerError.value = null
    await store.loadIcmpRules()
  } catch (e) {
    handleIcmpCreateError(e)
  }
}

function handleIcmpCreateError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_019')) {
    icmpServerError.value = FW_ERROR_TEXT['FW_019'] // 字段错误（保持打开）
    return
  }
  if (e.is('FW_006')) {
    message.warning(FW_ERROR_TEXT['FW_006'])
    icmpDialogShow.value = false
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    icmpDialogShow.value = false
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    icmpDialogShow.value = false
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    icmpDialogShow.value = false
    return
  }
  if (e.is('FW_013')) {
    message.info(FW_ERROR_TEXT['FW_013'])
    return
  }
  if (e.is('FW_005')) {
    message.warning(FW_ERROR_TEXT['FW_005'])
    return
  }
  if (e.is('FW_016')) {
    message.warning(FW_ERROR_TEXT['FW_016'])
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

async function onIcmpCreateSubmit(icmpType: string): Promise<void> {
  icmpCreateSubmitting.value = true
  try {
    await execIcmpCreate(icmpType)
  } finally {
    icmpCreateSubmitting.value = false
  }
}

async function execIcmpDelete(ruleKey: string): Promise<void> {
  store.setInFlight(ruleKey)
  try {
    await icmpRuleDelete({ ruleKey })
    message.success(t('已取消该 ICMP 阻断'))
    await store.loadIcmpRules()
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('FW_003')) {
      message.warning(FW_ERROR_TEXT['FW_003'])
      void store.loadIcmpRules()
      return
    }
    if (e.is('FW_006')) {
      message.warning(FW_ERROR_TEXT['FW_006'])
      void store.loadIcmpRules()
      return
    }
    if (e.is('FW_007')) {
      partialVisible.value = true
      return
    }
    if (e.is('FW_008')) {
      message.error(errorWithReason('FW_008', e.data))
      return
    }
    if (e.is('FW_009')) {
      store.markNoBackend()
      return
    }
    if (e.is('FW_010')) {
      store.markUnavailable()
      return
    }
    if (e.is('FW_013')) {
      message.info(FW_ERROR_TEXT['FW_013'])
      return
    }
    const text = FW_ERROR_TEXT[e.code]
    if (text !== undefined) message.error(text)
  } finally {
    store.releaseInFlight(ruleKey)
  }
}

/** ---- v1.2 出站规则写动作（ufw / firewalld；成功重拉清单） ---- */

const outboundDialogShow = ref(false)
const outboundCreateSubmitting = ref(false)
const outboundServerErrors = ref<{ port: string | null; destination: string | null }>({
  port: null,
  destination: null
})

function openAddOutboundDialog(): void {
  outboundServerErrors.value = { port: null, destination: null }
  outboundDialogShow.value = true
}

async function execOutboundCreate(
  req: Omit<FirewallOutboundRuleCreateReq, 'confirmDanger'>,
  confirmed: boolean
): Promise<void> {
  try {
    await outboundRuleCreate({ ...req, confirmDanger: confirmed ? true : undefined })
    message.success(t('出站规则已添加'))
    outboundDialogShow.value = false
    outboundServerErrors.value = { port: null, destination: null }
    await store.loadOutboundRules()
  } catch (e) {
    handleOutboundCreateError(e)
  }
}

function handleOutboundCreateError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_001')) {
    outboundServerErrors.value = { ...outboundServerErrors.value, port: FW_ERROR_TEXT['FW_001'] }
    return
  }
  if (e.is('FW_002')) {
    outboundServerErrors.value = {
      ...outboundServerErrors.value,
      destination: FW_ERROR_TEXT['FW_002']
    }
    return
  }
  if (e.is('FW_005')) {
    message.warning(FW_ERROR_TEXT['FW_005'])
    return
  }
  if (e.is('FW_006')) {
    message.warning(FW_ERROR_TEXT['FW_006'])
    outboundDialogShow.value = false
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    outboundDialogShow.value = false
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    outboundDialogShow.value = false
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    outboundDialogShow.value = false
    return
  }
  if (e.is('FW_013')) {
    message.info(FW_ERROR_TEXT['FW_013'])
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

async function onOutboundCreateSubmit(values: {
  port: string
  protocol: FirewallRuleProtocol
  destination?: string
  action: FirewallRuleAction
}): Promise<void> {
  outboundCreateSubmitting.value = true
  try {
    await execOutboundCreate(values, false)
  } finally {
    outboundCreateSubmitting.value = false
  }
}

async function execOutboundDelete(ruleKey: string): Promise<void> {
  store.setInFlight(ruleKey)
  try {
    await outboundRuleDelete({ ruleKey })
    message.success(t('出站规则已删除'))
    await store.loadOutboundRules()
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('FW_003')) {
      message.warning(FW_ERROR_TEXT['FW_003'])
      void store.loadOutboundRules()
      return
    }
    if (e.is('FW_006')) {
      message.warning(FW_ERROR_TEXT['FW_006'])
      void store.loadOutboundRules()
      return
    }
    if (e.is('FW_007')) {
      partialVisible.value = true
      return
    }
    if (e.is('FW_008')) {
      message.error(errorWithReason('FW_008', e.data))
      return
    }
    if (e.is('FW_009')) {
      store.markNoBackend()
      return
    }
    if (e.is('FW_010')) {
      store.markUnavailable()
      return
    }
    if (e.is('FW_013')) {
      message.info(FW_ERROR_TEXT['FW_013'])
      return
    }
    const text = FW_ERROR_TEXT[e.code]
    if (text !== undefined) message.error(text)
  } finally {
    store.releaseInFlight(ruleKey)
  }
}

/** ---- v1.2 地区封禁写动作（仅 firewalld；FW_005 来源维度 → FW_016 高风险；FW_018 拉取失败） ---- */

const geoDialogShow = ref(false)
const geoCreateSubmitting = ref(false)
const geoFieldError = ref<string | null>(null)
const geoSourceError = ref<string | null>(null)
/** 最近一次提交的国家（FW_018 重试沿用已选国家，不重选） */
const lastGeoAttempt = ref<{ code: string; name: string } | null>(null)

function openAddGeoDialog(): void {
  geoFieldError.value = null
  geoSourceError.value = null
  lastGeoAttempt.value = null
  geoDialogShow.value = true
}

function geoCountryName(code: string): string {
  return store.availableCountries.find((c) => c.code === code)?.name ?? code
}

async function execGeoCreate(
  countryCode: string,
  confirmed: boolean,
  countryName?: string
): Promise<void> {
  geoCreateSubmitting.value = true
  geoFieldError.value = null
  geoSourceError.value = null
  const name = countryName ?? geoCountryName(countryCode)
  lastGeoAttempt.value = { code: countryCode, name }
  try {
    const out = await geoRuleCreate({ countryCode, confirmDanger: confirmed ? true : undefined })
    message.success(t('已封禁 {name}', { name: out.countryName || name }))
    geoDialogShow.value = false
    await store.loadGeoRules()
  } catch (e) {
    handleGeoCreateError(e, countryCode, name)
  } finally {
    geoCreateSubmitting.value = false
  }
}

function handleGeoCreateError(e: unknown, countryCode: string, countryName: string): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'geoRuleCreate', req: { countryCode }, countryName }, e.data)
    return
  }
  if (e.is('FW_016')) {
    openHighRisk({ kind: 'geoRuleCreate', req: { countryCode }, countryName }, e.data)
    return
  }
  if (e.is('FW_017')) {
    geoFieldError.value = FW_ERROR_TEXT['FW_017'] // 字段错误（保持打开）
    return
  }
  if (e.is('FW_018')) {
    geoSourceError.value = t('获取 {name} 地址段失败：{reason}', {
      name: countryName,
      reason: execReason(e.data)
    })
    return
  }
  if (e.is('FW_006')) {
    message.warning(t('该国家/地区已封禁'))
    geoDialogShow.value = false
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    geoDialogShow.value = false
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    geoDialogShow.value = false
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    geoDialogShow.value = false
    return
  }
  if (e.is('FW_013')) {
    message.info(FW_ERROR_TEXT['FW_013'])
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

async function onGeoCreateSubmit(countryCode: string): Promise<void> {
  await execGeoCreate(countryCode, false, geoCountryName(countryCode))
}

function onGeoRetry(): void {
  const attempt = lastGeoAttempt.value
  if (attempt === null) return
  void execGeoCreate(attempt.code, false, attempt.name)
}

async function execGeoDelete(ruleKey: string, confirmed: boolean): Promise<void> {
  const name = store.geoRuleItems.find((r) => r.ruleKey === ruleKey)?.countryName ?? ruleKey
  store.setInFlight(ruleKey)
  try {
    await geoRuleDelete({ ruleKey, confirmDanger: confirmed ? true : undefined })
    message.success(t('已取消对 {name} 的封禁', { name }))
    await store.loadGeoRules()
  } catch (e) {
    handleGeoDeleteError(e, ruleKey, name)
  } finally {
    store.releaseInFlight(ruleKey)
  }
}

function handleGeoDeleteError(e: unknown, ruleKey: string, countryName: string): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'geoRuleDelete', ruleKey }, e.data)
    return
  }
  if (e.is('FW_016')) {
    openHighRisk({ kind: 'geoRuleDelete', ruleKey, countryName }, e.data)
    return
  }
  if (e.is('FW_003')) {
    message.warning(FW_ERROR_TEXT['FW_003'])
    void store.loadGeoRules()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    return
  }
  if (e.is('FW_013')) {
    message.info(FW_ERROR_TEXT['FW_013'])
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

/** ---- v1.2 应用配置规则写动作（仅 ufw；FW_005 端口维度；增删标记端口对照过期） ---- */

const appDialogShow = ref(false)
const appCreateSubmitting = ref(false)
const appServerErrors = ref<{ app: string | null; source: string | null }>({
  app: null,
  source: null
})

function openAddAppDialog(): void {
  appServerErrors.value = { app: null, source: null }
  appDialogShow.value = true
}

async function execAppCreate(
  req: Omit<FirewallAppRuleCreateReq, 'confirmDanger'>,
  confirmed: boolean
): Promise<void> {
  try {
    await appRuleCreate({ ...req, confirmDanger: confirmed ? true : undefined })
    message.success(t('应用配置规则已添加'))
    appDialogShow.value = false
    appServerErrors.value = { app: null, source: null }
    await store.loadAppRules()
    store.markPortsStale()
  } catch (e) {
    handleAppCreateError(e, req)
  }
}

function handleAppCreateError(
  e: unknown,
  req: Omit<FirewallAppRuleCreateReq, 'confirmDanger'>
): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'appRuleCreate', req }, e.data)
    return
  }
  if (e.is('FW_016')) {
    openHighRisk({ kind: 'appRuleCreate', req }, e.data)
    return
  }
  if (e.is('FW_020')) {
    appServerErrors.value = { ...appServerErrors.value, app: FW_ERROR_TEXT['FW_020'] }
    return
  }
  if (e.is('FW_002')) {
    appServerErrors.value = { ...appServerErrors.value, source: FW_ERROR_TEXT['FW_002'] }
    return
  }
  if (e.is('FW_001') || e.is('FW_004')) {
    appServerErrors.value = { ...appServerErrors.value, app: FW_ERROR_TEXT[e.code] }
    return
  }
  if (e.is('FW_006')) {
    message.warning(FW_ERROR_TEXT['FW_006'])
    appDialogShow.value = false
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    appDialogShow.value = false
    store.markPortsStale()
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    appDialogShow.value = false
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    appDialogShow.value = false
    return
  }
  if (e.is('FW_013')) {
    message.info(FW_ERROR_TEXT['FW_013'])
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

async function onAppCreateSubmit(values: {
  app: string
  source?: string
  action: FirewallRuleAction
}): Promise<void> {
  appCreateSubmitting.value = true
  try {
    await execAppCreate(values, false)
  } finally {
    appCreateSubmitting.value = false
  }
}

async function execAppDelete(ruleKey: string, confirmed: boolean): Promise<void> {
  store.setInFlight(ruleKey)
  try {
    await appRuleDelete({ ruleKey, confirmDanger: confirmed ? true : undefined })
    message.success(t('应用配置规则已删除'))
    await store.loadAppRules()
    store.markPortsStale()
  } catch (e) {
    handleAppDeleteError(e, ruleKey)
  } finally {
    store.releaseInFlight(ruleKey)
  }
}

function handleAppDeleteError(e: unknown, ruleKey: string): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FW_005')) {
    openDanger({ kind: 'appRuleDelete', ruleKey }, e.data)
    return
  }
  if (e.is('FW_016')) {
    openHighRisk({ kind: 'appRuleDelete', ruleKey }, e.data)
    return
  }
  if (e.is('FW_003')) {
    message.warning(FW_ERROR_TEXT['FW_003'])
    void store.loadAppRules()
    return
  }
  if (e.is('FW_007')) {
    partialVisible.value = true
    store.markPortsStale()
    return
  }
  if (e.is('FW_008')) {
    message.error(errorWithReason('FW_008', e.data))
    return
  }
  if (e.is('FW_009')) {
    store.markNoBackend()
    return
  }
  if (e.is('FW_010')) {
    store.markUnavailable()
    return
  }
  if (e.is('FW_013')) {
    message.info(FW_ERROR_TEXT['FW_013'])
    return
  }
  const text = FW_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}

/** ---- 表格列（4.2/4.5/4.6/4.7/4.4；readonly 操作列整列不渲染——负空间） ---- */

function dictTag(map: Readonly<Record<string, DictItem>>, value: string): VNode {
  const item = dictItem(map, value)
  return h(NTag, { type: item.tag, size: 'small', bordered: false }, { default: () => item.label })
}

function withTooltip(node: VNode, text: string): VNode {
  return h(NTooltip, null, { trigger: () => node, default: () => text })
}

/** 监听进程：null → 「—」；否则 `{name} ({pid})`（字段缺失不虚构，api 4.1.1） */
function processText(row: FirewallPortItem): string {
  const p = row.process
  if (p === null) return '—'
  if (p.name !== null && p.pid !== null) return `${p.name} (${p.pid})`
  if (p.name !== null) return p.name
  if (p.pid !== null) return String(p.pid)
  return '—'
}

const ruleColumns = computed<DataTableColumns<FirewallRuleItem>>(() => {
  const base: DataTableColumns<FirewallRuleItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('端口'), key: 'port', width: 140, render: (row) => row.port },
    {
      title: t('协议'),
      key: 'protocol',
      width: 90,
      render: (row) => dictItem(FIREWALL_RULE_PROTOCOL, row.protocol).label
    },
    { title: t('方向'), key: 'direction', width: 90, render: () => t('入站') }, // direction 恒 "ingress" 常量列（api 4.1.1）
    {
      title: t('来源限制'),
      key: 'source',
      width: 170,
      render: (row) =>
        row.source === null ? h('span', { class: 'muted' }, t('任意')) : row.source // null=任意来源灰字
    },
    { title: t('动作'), key: 'action', width: 110, render: (row) => dictTag(FIREWALL_RULE_ACTION, row.action) },
    {
      title: t('面板端口'),
      key: 'isPanelPort',
      width: 100,
      render: (row) =>
        row.isPanelPort
          ? h(NTag, { type: 'warning', size: 'small', bordered: false }, { default: () => t('面板端口') })
          : null // false → 空白（预警线索标注，权威判定在服务端 FW_005）
    },
    {
      title: t('后端原始规则'),
      key: 'rawSpec',
      width: 260,
      render: (row) => h('span', { class: 'mono' }, row.rawSpec) // 原值透传不翻译，等宽呈现
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 120,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(row.ruleKey)
        // isPanelPort 仅为预警线索前置（4.3）；权威兜底=服务端 FW_005 两段式（D-06/I-05）
        const confirmText = row.isPanelPort
          ? t('该规则直接命中面板自身端口（{port}），删除后可能导致面板失去访问。', { port: row.port })
          : t('确认删除该规则？删除后即时生效。')
        return h(
          NPopconfirm,
          { onPositiveClick: () => void onDelete(row) },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', type: 'error', ghost: true, loading: inFlight, disabled: inFlight },
                { default: () => t('删除') }
              ),
            default: () => confirmText
          }
        )
      }
    })
  }
  return base
})

/** readonly 视角无 fixed:right 操作列（负空间：fixed:right 列消失） */
const ruleScrollX = computed(() => (authStore.isAdmin ? 1140 : 1020))

const portColumns = computed<DataTableColumns<FirewallPortItem>>(() => [
  { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
  { title: t('协议'), key: 'proto', width: 100, render: (row) => row.proto }, // 原值透传（tcp/tcp6/udp/udp6 开放集合不翻译）
  { title: t('监听地址'), key: 'addr', width: 170, render: (row) => row.addr },
  { title: t('端口'), key: 'port', width: 100, render: (row) => row.port },
  { title: t('监听进程'), key: 'process', width: 200, render: processText },
  {
    title: t('对外'),
    key: 'external',
    width: 90,
    render: (row) =>
      h(
        NTag,
        { type: row.external ? 'info' : 'default', size: 'small', bordered: false },
        { default: () => (row.external ? t('对外') : t('仅本机')) } // loopback 维度（D-04）
      )
  },
  { title: t('开放状态'), key: 'openState', width: 140, render: (row) => dictTag(LISTEN_PORT_STATE, row.openState) }
])

/** 风险敞口行高亮：openState=no_allow_rule ∧ external=true（4.4，PRD FR-04） */
function portRowClass(row: FirewallPortItem): string {
  return row.external && row.openState === 'no_allow_rule' ? 'risk-row' : ''
}

/** ---- 服务规则表（4.5） ---- */

/** 面板端口列：true=命中 / null=可能命中（端口定义解析失败，从严）+ Tooltip / false=空白（I-11） */
function panelPortCell(isPanelPort: boolean | null): VNode {
  if (isPanelPort === true) {
    return h(NTag, { type: 'warning', size: 'small', bordered: false }, { default: () => t('命中面板端口') })
  }
  if (isPanelPort === null) {
    return withTooltip(
      h(NTag, { type: 'warning', size: 'small', bordered: false }, { default: () => t('可能命中面板端口') }),
      t('该服务的端口定义无法解析，删除前请确认是否涉及面板端口')
    )
  }
  return h('span', null, '')
}

const serviceRuleColumns = computed<DataTableColumns<FirewallServiceRuleItem>>(() => {
  const base: DataTableColumns<FirewallServiceRuleItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('服务'), key: 'service', width: 160, render: (row) => h('span', { class: 'mono' }, row.service) },
    {
      title: t('来源限制'),
      key: 'source',
      width: 180,
      render: (row) =>
        row.source === null ? h('span', { class: 'muted' }, t('任意')) : row.source // null=任意来源灰字
    },
    { title: t('动作'), key: 'action', width: 100, render: (row) => dictTag(FIREWALL_RULE_ACTION, row.action) },
    { title: t('面板端口'), key: 'isPanelPort', width: 150, render: (row) => panelPortCell(row.isPanelPort) },
    {
      title: t('后端原始语义'),
      key: 'rawSpec',
      width: 300,
      render: (row) => h('span', { class: 'mono' }, row.rawSpec) // 原值透传（与后端自身工具输出互认）
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(row.ruleKey)
        // isPanelPort true/null → 加强文案（预警线索前置；权威兜底 FW_005 服务端）
        const confirmText =
          row.isPanelPort !== false
            ? t('服务 {service} 覆盖面板自身端口，删除后可能导致面板失去访问。', { service: row.service })
            : t('确认删除服务规则 {service}？', { service: row.service })
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execServiceDelete(row.ruleKey, false) },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', type: 'error', ghost: true, loading: inFlight, disabled: inFlight },
                { default: () => t('删除') }
              ),
            default: () => confirmText
          }
        )
      }
    })
  }
  return base
})

const serviceRuleScrollX = computed(() => (authStore.isAdmin ? 1110 : 1010))

/** ---- 名单表（4.6） ---- */

/** 地址族：ipv4 → IPv4 / ipv6 → IPv6（其余透传原值，不虚构翻译） */
function familyText(family: string): string {
  if (family === 'ipv4') return 'IPv4'
  if (family === 'ipv6') return 'IPv6'
  return family
}

const addressRuleColumns = computed<DataTableColumns<FirewallAddressRuleItem>>(() => {
  const base: DataTableColumns<FirewallAddressRuleItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('来源地址'), key: 'address', width: 220, render: (row) => h('span', { class: 'mono' }, row.address) },
    { title: t('地址族'), key: 'family', width: 90, render: (row) => familyText(row.family) },
    {
      title: t('名单类型'),
      key: 'listType',
      width: 100,
      render: (row) =>
        row.listType === 'whitelist'
          ? h(NTag, { type: 'success', size: 'small', bordered: false }, { default: () => t('白名单') })
          : row.listType === 'blacklist'
            ? h(NTag, { type: 'error', size: 'small', bordered: false }, { default: () => t('黑名单') })
            : dictTag(FIREWALL_RULE_ACTION, row.action) // 未知派生值按动作呈现，不虚构名单归属
    },
    { title: t('动作'), key: 'action', width: 100, render: (row) => dictTag(FIREWALL_RULE_ACTION, row.action) },
    {
      title: t('备注'),
      key: 'isClientSource',
      width: 220,
      render: (row) =>
        row.isClientSource
          ? withTooltip(
              h(NTag, { type: 'warning', size: 'small', bordered: false }, {
                default: () => t('包含你当前的访问地址')
              }),
              t('修改这条规则可能让你立即失去面板访问')
            )
          : null // false → 空白（预警线索，权威判定在增删时 FW_005 来源维度）
    },
    {
      title: t('后端原始语义'),
      key: 'rawSpec',
      width: 300,
      render: (row) => h('span', { class: 'mono' }, row.rawSpec)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(row.ruleKey)
        // isClientSource ∧ 放行 → 加强文案（删除放行类白名单条目可能挡住自己；权威兜底 FW_005）
        const confirmText =
          row.isClientSource && row.action === 'allow'
            ? t('该条目放行了包含你当前访问地址的范围（{address}），删除后可能导致面板失去访问。', { address: row.address })
            : t('确认删除名单条目 {address}？', { address: row.address })
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execAddressDelete(row.ruleKey, false) },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', type: 'error', ghost: true, loading: inFlight, disabled: inFlight },
                { default: () => t('删除') }
              ),
            default: () => confirmText
          }
        )
      }
    })
  }
  return base
})

const addressRuleScrollX = computed(() => (authStore.isAdmin ? 1210 : 1110))

/** ---- 区域表（4.7 表 A） ---- */

function joinedOrDash(items: string[]): string {
  return items.length === 0 ? '—' : items.join(', ')
}

/** 省略 + Tooltip 全量（服务/端口列，4.7） */
function ellipsisListCell(items: string[]): VNode {
  if (items.length === 0) return h('span', { class: 'muted' }, '—')
  const text = items.join(', ')
  return withTooltip(h('span', { class: 'cell-ellipsis' }, text), text)
}

/** 富规则：`{n} 条` + Tooltip 逐行原文（含面板不解析的高级形态——只读呈现，不提供增删） */
function richRulesCell(rules: string[]): VNode {
  if (rules.length === 0) return h('span', { class: 'muted' }, t('0 条'))
  return withTooltip(h('span', null, t('{n} 条', { n: rules.length })), rules.join('\n'))
}

/** 区域是否放行面板端口：true=已放行 / false=未放行 / null=无法判定（从严，D-17） */
function allowsPanelPortCell(v: boolean | null): VNode {
  if (v === true) {
    return h(NTag, { type: 'success', size: 'small', bordered: false }, { default: () => t('已放行') })
  }
  if (v === false) {
    return h(NTag, { type: 'error', size: 'small', bordered: false }, { default: () => t('未放行') })
  }
  return h(NTag, { type: 'warning', size: 'small', bordered: false }, { default: () => t('无法判定') })
}

const zoneColumns = computed<DataTableColumns<FirewallZoneItem>>(() => {
  const base: DataTableColumns<FirewallZoneItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('区域'),
      key: 'name',
      width: 160,
      render: (row) =>
        h('span', { class: 'zone-name' }, [
          row.name,
          row.isDefault
            ? h(NTag, { type: 'info', size: 'small', bordered: false, class: 'zone-default-tag' }, {
                default: () => t('默认')
              })
            : null
        ])
    },
    {
      title: t('状态'),
      key: 'active',
      width: 90,
      render: (row) =>
        row.active
          ? h(NTag, { type: 'success', size: 'small', bordered: false }, { default: () => t('使用中') })
          : h(NTag, { size: 'small', bordered: false }, { default: () => t('未使用') })
    },
    { title: t('目标'), key: 'target', width: 130, render: (row) => row.target }, // 原值透传不翻译（D-17）
    { title: t('网卡'), key: 'interfaces', width: 160, render: (row) => joinedOrDash(row.interfaces) },
    { title: t('来源'), key: 'sources', width: 160, render: (row) => joinedOrDash(row.sources) },
    { title: t('服务'), key: 'services', width: 200, render: (row) => ellipsisListCell(row.services) },
    { title: t('端口'), key: 'ports', width: 200, render: (row) => ellipsisListCell(row.ports) },
    { title: t('富规则'), key: 'richRules', width: 100, render: (row) => richRulesCell(row.richRules) },
    { title: t('面板端口'), key: 'allowsPanelPort', width: 110, render: (row) => allowsPanelPortCell(row.allowsPanelPort) }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 150,
      fixed: 'right',
      render: (row) => {
        // isDefault=true 的行不显示操作（当前默认区域无可切换目标，4.7 表 A）
        if (row.isDefault) return h('span', { class: 'muted' }, '—')
        const disabled = store.zoneBusy
        const confirmText =
          row.allowsPanelPort !== true
            ? t('区域 {zone} 未放行面板自身端口，切换后可能导致面板失去访问。', { zone: row.name })
            : t('将默认区域切换为 {zone}？之后新连接和未指定区域的网卡都按该区域处理。', { zone: row.name })
        return h(
          NPopconfirm,
          { onPositiveClick: () => requestZoneSetDefault(row.name) },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', disabled },
                { default: () => t('设为默认区域') }
              ),
            default: () => confirmText
          }
        )
      }
    })
  }
  return base
})

const zoneScrollX = computed(() => (authStore.isAdmin ? 1640 : 1490))

/** ---- 网卡归属表（4.7 表 B；readonly 整列不渲染——负空间） ---- */

interface FirewallInterfaceRow {
  name: string
  zone: string | null
}

const interfaceColumns = computed<DataTableColumns<FirewallInterfaceRow>>(() => {
  const base: DataTableColumns<FirewallInterfaceRow> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('网卡'), key: 'name', width: 220, render: (row) => h('span', { class: 'mono' }, row.name) },
    {
      title: t('当前区域'),
      key: 'zone',
      width: 220,
      render: (row) =>
        row.zone === null
          ? h(NTag, { size: 'small', bordered: false }, { default: () => t('跟随默认区域') }) // null=跟随默认区域（I-21）
          : row.zone
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 150,
      fixed: 'right',
      render: (row) =>
        h(
          NButton,
          {
            size: 'small',
            disabled: store.zoneBusy,
            onClick: () => {
              zoneBindServerError.value = null
              store.openBindInterface({ name: row.name, zone: row.zone })
            }
          },
          { default: () => t('调整所属区域') }
        )
    })
  }
  return base
})

function ruleRowKey(row: FirewallRuleItem): string {
  return row.ruleKey
}
function serviceRuleRowKey(row: FirewallServiceRuleItem): string {
  return row.ruleKey
}
function addressRuleRowKey(row: FirewallAddressRuleItem): string {
  return row.ruleKey
}
function zoneRowKey(row: FirewallZoneItem): string {
  return row.name
}
function interfaceRowKey(row: FirewallInterfaceRow): string {
  return row.name
}
function portRowKey(row: FirewallPortItem): string {
  return `${row.proto}|${row.addr}|${row.port}`
}

/** ---- v1.2 端口转发表（4.8；仅 firewalld；readonly 操作列整列不渲染） ---- */

const forwardColumns = computed<DataTableColumns<FirewallForwardRuleItem>>(() => {
  const base: DataTableColumns<FirewallForwardRuleItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('来源端口'), key: 'sourcePort', width: 120, render: (row) => row.sourcePort },
    {
      title: t('协议'),
      key: 'protocol',
      width: 90,
      render: (row) => dictItem(FIREWALL_RULE_PROTOCOL, row.protocol).label
    },
    { title: t('目标端口'), key: 'toPort', width: 110, render: (row) => row.toPort },
    {
      title: t('目标地址'),
      key: 'toAddr',
      width: 170,
      render: (row) =>
        row.toAddr === null
          ? h('span', { class: 'muted' }, toAddrText(null))
          : h('span', { class: 'mono' }, row.toAddr)
    },
    {
      title: t('面板端口'),
      key: 'isPanelPort',
      width: 110,
      render: (row) =>
        row.isPanelPort
          ? h(NTag, { type: 'warning', size: 'small', bordered: false }, {
              default: () => t('命中面板端口')
            })
          : null
    },
    {
      title: t('后端原始语义'),
      key: 'rawSpec',
      width: 280,
      render: (row) => h('span', { class: 'mono' }, row.rawSpec)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(row.ruleKey)
        const confirmText = row.isPanelPort
          ? t('该端口转发命中面板自身端口（{port}），删除后可能导致面板失去访问。', {
              port: row.sourcePort
            })
          : t('确认删除该端口转发规则？')
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execForwardDelete(row.ruleKey, false) },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', type: 'error', ghost: true, loading: inFlight, disabled: inFlight },
                { default: () => t('删除') }
              ),
            default: () => confirmText
          }
        )
      }
    })
  }
  return base
})

const forwardScrollX = computed(() => (authStore.isAdmin ? 1110 : 1010))

/** ---- v1.2 ICMP 阻断表（4.10；仅 firewalld） ---- */

const icmpColumns = computed<DataTableColumns<FirewallIcmpRuleItem>>(() => {
  const base: DataTableColumns<FirewallIcmpRuleItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('ICMP 类型'),
      key: 'icmpType',
      width: 220,
      render: (row) => h('span', { class: 'mono' }, icmpTypeLabel(row.icmpType))
    },
    {
      title: t('后端原始语义'),
      key: 'rawSpec',
      width: 280,
      render: (row) => h('span', { class: 'mono' }, row.rawSpec)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(row.ruleKey)
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execIcmpDelete(row.ruleKey) },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', type: 'error', ghost: true, loading: inFlight, disabled: inFlight },
                { default: () => t('删除') }
              ),
            default: () => t('确认取消对 {type} 的阻断？', { type: row.icmpType })
          }
        )
      }
    })
  }
  return base
})

const icmpScrollX = computed(() => (authStore.isAdmin ? 760 : 660))

/** ---- v1.2 出站规则表（4.11；ufw / firewalld） ---- */

const outboundColumns = computed<DataTableColumns<FirewallOutboundRuleItem>>(() => {
  const base: DataTableColumns<FirewallOutboundRuleItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('目标端口'), key: 'port', width: 120, render: (row) => row.port },
    {
      title: t('协议'),
      key: 'protocol',
      width: 90,
      render: (row) => dictItem(FIREWALL_RULE_PROTOCOL, row.protocol).label
    },
    {
      title: t('目标地址'),
      key: 'destination',
      width: 170,
      render: (row) =>
        row.destination === null
          ? h('span', { class: 'muted' }, destinationText(null))
          : h('span', { class: 'mono' }, row.destination)
    },
    { title: t('动作'), key: 'action', width: 100, render: (row) => dictTag(FIREWALL_RULE_ACTION, row.action) },
    {
      title: t('后端原始语义'),
      key: 'rawSpec',
      width: 280,
      render: (row) => h('span', { class: 'mono' }, row.rawSpec)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(row.ruleKey)
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execOutboundDelete(row.ruleKey) },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', type: 'error', ghost: true, loading: inFlight, disabled: inFlight },
                { default: () => t('删除') }
              ),
            default: () => t('确认删除该出站规则？')
          }
        )
      }
    })
  }
  return base
})

const outboundScrollX = computed(() => (authStore.isAdmin ? 1030 : 930))

/** ---- v1.2 地区封禁表（4.12；仅 firewalld） ---- */

const geoColumns = computed<DataTableColumns<FirewallGeoRuleItem>>(() => {
  const base: DataTableColumns<FirewallGeoRuleItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('国家/地区'),
      key: 'country',
      width: 200,
      render: (row) => countryLabel({ code: row.countryCode, name: row.countryName })
    },
    {
      title: t('IPv4 地址段'),
      key: 'v4EntryCount',
      width: 110,
      render: (row) => entryCountText(row.v4EntryCount)
    },
    {
      title: t('IPv6 地址段'),
      key: 'v6EntryCount',
      width: 110,
      render: (row) => entryCountText(row.v6EntryCount)
    },
    {
      title: t('后端原始语义'),
      key: 'rawSpec',
      width: 280,
      render: (row) => h('span', { class: 'mono' }, row.rawSpec)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(row.ruleKey)
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execGeoDelete(row.ruleKey, false) },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', type: 'error', ghost: true, loading: inFlight, disabled: inFlight },
                { default: () => t('删除') }
              ),
            default: () => t('确认取消对 {name} 的封禁？', { name: row.countryName })
          }
        )
      }
    })
  }
  return base
})

const geoScrollX = computed(() => (authStore.isAdmin ? 960 : 860))

/** ---- v1.2 应用配置规则表（4.13；仅 ufw） ---- */

const appColumns = computed<DataTableColumns<FirewallAppRuleItem>>(() => {
  const base: DataTableColumns<FirewallAppRuleItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('应用配置'), key: 'app', width: 160, render: (row) => h('span', { class: 'mono' }, row.app) },
    {
      title: t('来源限制'),
      key: 'source',
      width: 170,
      render: (row) =>
        row.source === null ? h('span', { class: 'muted' }, t('任意')) : row.source
    },
    { title: t('动作'), key: 'action', width: 100, render: (row) => dictTag(FIREWALL_RULE_ACTION, row.action) },
    { title: t('面板端口'), key: 'isPanelPort', width: 150, render: (row) => panelPortCell(row.isPanelPort) },
    {
      title: t('后端原始语义'),
      key: 'rawSpec',
      width: 280,
      render: (row) => h('span', { class: 'mono' }, row.rawSpec)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(row.ruleKey)
        const confirmText =
          row.isPanelPort !== false && row.action === 'allow'
            ? t('应用配置 {app} 覆盖面板自身端口，删除后可能导致面板失去访问。', { app: row.app })
            : t('确认删除应用配置规则 {app}？', { app: row.app })
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execAppDelete(row.ruleKey, false) },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', type: 'error', ghost: true, loading: inFlight, disabled: inFlight },
                { default: () => t('删除') }
              ),
            default: () => confirmText
          }
        )
      }
    })
  }
  return base
})

const appScrollX = computed(() => (authStore.isAdmin ? 1090 : 990))

function forwardRuleRowKey(row: FirewallForwardRuleItem): string {
  return row.ruleKey
}
function icmpRuleRowKey(row: FirewallIcmpRuleItem): string {
  return row.ruleKey
}
function outboundRuleRowKey(row: FirewallOutboundRuleItem): string {
  return row.ruleKey
}
function geoRuleRowKey(row: FirewallGeoRuleItem): string {
  return row.ruleKey
}
function appRuleRowKey(row: FirewallAppRuleItem): string {
  return row.ruleKey
}

/** ---- 生命周期（进入页面 status 先行；卸载清理 Dialog/inFlight/Tab 过期标记） ---- */

onMounted(() => {
  void store.loadStatus().then(() => {
    if (store.backend !== null && !store.noBackend) void store.loadRules()
  })
})

onUnmounted(() => {
  store.resetView()
})
</script>

<template>
  <div class="page">
    <!-- 4.0 页头：后端状态 Card（恒为第一区块；引导态下保留刷新=安装后重试入口） -->
    <n-card size="small" :title="t('防火墙后端')">
      <template #header-extra>
        <n-button size="small" :loading="store.statusLoading" @click="refreshAll()">{{ t('刷新') }}</n-button>
      </template>
      <n-spin v-if="store.statusLoading && store.backend === null" size="small" class="header-state" />
      <n-alert v-else-if="store.statusFailed" type="error" :title="t('后端状态获取失败')">
        <n-button size="small" @click="refreshAll()">{{ t('重试') }}</n-button>
      </n-alert>
      <template v-else-if="backendDict !== null && activeDict !== null && store.backend !== null">
        <div class="status-row">
          <span class="status-label">{{ t('后端类型') }}</span>
          <n-tag :type="backendDict.tag" size="small" :bordered="false">{{ backendDict.label }}</n-tag>
          <span class="status-label">{{ t('运行状态') }}</span>
          <n-tag :type="activeDict.tag" size="small" :bordered="false">{{ activeDict.label }}</n-tag>
          <span class="status-label">{{ t('版本') }}</span>
          <span class="meta">{{ store.backend.version ?? '—' }}</span>
          <span class="status-label">{{ t('动作支持') }}</span>
          <span class="meta">{{ supportedText }}</span>
          <!-- v1.1：规则所在区域（firewalld；取最近一次清单响应，D-12） -->
          <template v-if="showZoneRow">
            <span class="status-label">{{ t('规则所在区域') }}</span>
            <span class="meta">{{ store.currentZone }}</span>
          </template>
        </div>
        <div class="meta">{{ t('数据生成于 {time}', { time: statusGeneratedAtText }) }}</div>
      </template>
    </n-card>

    <!-- 引导态（backend=none）：整页降级 NEmpty，不渲染页签与任何规则/对照内容（FL S-42-02） -->
    <n-card v-if="store.noBackend" size="small">
      <n-empty
        :description="t('未检测到受支持的防火墙后端（ufw / firewalld）。请在服务器上安装并启用其一后刷新重试。')"
        class="empty"
      />
    </n-card>

    <!-- FW_010：后端已识别但不可用——页面级 NAlert + 重试，不渲染过期数据（I-01） -->
    <n-card v-else-if="store.listUnavailable" size="small">
      <n-alert type="error" :title="t('防火墙后端不可用（如 firewalld 服务停止）')">
        <n-button size="small" @click="refreshAll()">{{ t('重试') }}</n-button>
      </n-alert>
    </n-card>

    <!-- 页签：端口规则 /〔服务规则〕/ IP 黑白名单 /〔区域〕/ 监听端口对照（按 capabilities 渲染） -->
    <n-card v-else size="small">
      <n-tabs v-model:value="activeTab" type="line">
        <!-- Tab 1 端口规则（4.1 工具条 + 4.2 表格） -->
        <n-tab-pane name="rules" :tab="t('端口规则')">
          <div class="controls-row">
            <n-select
              v-model:value="actionFilter"
              multiple
              clearable
              :options="actionOptions"
              class="ctrl-filter"
              :placeholder="t('动作（空=全部）')"
            />
            <n-select
              v-model:value="protocolFilter"
              clearable
              :options="protocolOptions"
              class="ctrl-filter"
              :placeholder="t('协议（空=全部）')"
            />
            <!-- 添加入口在工具栏（admin 专属；在途互斥期间禁用） -->
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.hasInFlight"
              @click="openAddDialog()"
            >
              {{ t('添加规则') }}
            </n-button>
            <n-button :loading="store.ruleLoading" @click="store.loadRules()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            <template v-if="showZoneRow">{{ t('规则所在区域：{zone} · ', { zone: store.currentZone ?? '' }) }}</template>
            {{ t('数据生成于 {time} · 共 {n} 条规则', { time: ruleGeneratedAtText, n: store.ruleTotal }) }}
          </div>
          <n-data-table
            :columns="ruleColumns"
            :data="store.ruleItems"
            :loading="store.ruleLoading"
            :scroll-x="ruleScrollX"
            :row-key="ruleRowKey"
          >
            <template #empty>
              <n-empty :description="t('后端无端口规则')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 2 服务规则（4.5 v1.1；仅 capabilities 含 service_rule——即 firewalld） -->
        <n-tab-pane v-if="visibleTabs.includes('serviceRules')" name="serviceRules" :tab="t('服务规则')">
          <div class="controls-row">
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.hasInFlight"
              @click="openAddServiceDialog()"
            >
              {{ t('添加服务规则') }}
            </n-button>
            <n-button :loading="store.serviceRuleLoading" @click="store.loadServiceRules()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 条服务规则 · 规则所在区域：{zone}', { time: serviceRuleGeneratedAtText, n: store.serviceRuleTotal, zone: store.currentZone ?? '—' }) }}
          </div>
          <n-alert v-if="store.featureMissing" type="info" :bordered="false" class="tab-alert">
            {{ t('该功能仅适用于 firewalld') }}
          </n-alert>
          <n-data-table
            :columns="serviceRuleColumns"
            :data="store.serviceRuleItems"
            :loading="store.serviceRuleLoading"
            :scroll-x="serviceRuleScrollX"
            :row-key="serviceRuleRowKey"
          >
            <template #empty>
              <n-empty :description="t('当前区域没有服务规则')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 应用配置（4.13 v1.2；仅 capabilities 含 app_rule——即 ufw） -->
        <n-tab-pane v-if="visibleTabs.includes('appRules')" name="appRules" :tab="t('应用配置')">
          <div class="controls-row">
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.hasInFlight"
              @click="openAddAppDialog()"
            >
              {{ t('添加应用配置规则', undefined, 'action') }}
            </n-button>
            <n-button :loading="store.appRuleLoading" @click="store.loadAppRules()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 条 · 按 ufw 应用配置（application profile）放行或拦截', { time: appGeneratedAtText, n: store.appRuleTotal }) }}
          </div>
          <n-data-table
            :columns="appColumns"
            :data="store.appRuleItems"
            :loading="store.appRuleLoading"
            :scroll-x="appScrollX"
            :row-key="appRuleRowKey"
          >
            <template #empty>
              <n-empty :description="t('暂无应用配置规则')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 3 IP 黑白名单（4.6 v1.1；ufw 与 firewalld 均有） -->
        <n-tab-pane v-if="visibleTabs.includes('addressRules')" name="addressRules" :tab="t('IP 黑白名单')">
          <div class="controls-row">
            <n-select
              :value="store.addressListType"
              clearable
              :options="addressTypeOptions"
              class="ctrl-filter"
              :placeholder="t('名单类型（空=全部）')"
              @update:value="(v: string | null) => store.setAddressListType(v === 'whitelist' || v === 'blacklist' ? v : null)"
            />
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.hasInFlight"
              @click="openAddAddressDialog()"
            >
              {{ t('添加名单条目') }}
            </n-button>
            <n-button :loading="store.addressRuleLoading" @click="store.loadAddressRules()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">{{ t('数据生成于 {time} · 共 {n} 条', { time: addressRuleGeneratedAtText, n: store.addressRuleTotal }) }}</div>
          <div class="meta">{{ t('名单作用于全部端口。只对特定端口放行或拒绝某个来源，请在端口规则中填写来源限制。') }}</div>
          <n-data-table
            :columns="addressRuleColumns"
            :data="store.addressRuleItems"
            :loading="store.addressRuleLoading"
            :scroll-x="addressRuleScrollX"
            :row-key="addressRuleRowKey"
          >
            <template #empty>
              <n-empty
                :description="store.addressListType === null ? t('名单为空') : t('没有符合条件的项目')"
                class="empty"
              />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 4 区域（4.7 v1.1；仅 capabilities 含 zone——即 firewalld）：区域表 + 网卡归属表 -->
        <n-tab-pane v-if="visibleTabs.includes('zones')" name="zones" :tab="t('区域')">
          <div class="controls-row">
            <n-button :loading="store.zoneLoading" @click="store.loadZones()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 个区域 · 当前默认区域：{zone}', { time: zoneGeneratedAtText, n: store.zoneTotal, zone: store.defaultZone }) }}
          </div>
          <div class="meta">{{ t('面板的规则清单针对默认区域。切换默认区域后，端口规则、服务规则与名单显示新默认区域的内容。') }}</div>
          <div class="table-title">{{ t('区域') }}</div>
          <n-data-table
            :columns="zoneColumns"
            :data="store.zoneItems"
            :loading="store.zoneLoading"
            :scroll-x="zoneScrollX"
            :row-key="zoneRowKey"
          >
            <template #empty>
              <n-empty :description="t('未读取到区域信息')" class="empty" />
            </template>
          </n-data-table>
          <div class="table-title">{{ t('网卡所属区域') }}</div>
          <n-data-table
            :columns="interfaceColumns"
            :data="store.zoneInterfaces"
            :loading="store.zoneLoading"
            :scroll-x="authStore.isAdmin ? 600 : 450"
            :row-key="interfaceRowKey"
          >
            <template #empty>
              <n-empty :description="t('未读取到网卡信息')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 端口转发（4.8 v1.2；仅 capabilities 含 forward_port——即 firewalld） -->
        <n-tab-pane v-if="visibleTabs.includes('forwards')" name="forwards" :tab="t('端口转发')">
          <div class="controls-row">
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.hasInFlight"
              @click="openAddForwardDialog()"
            >
              {{ t('添加端口转发') }}
            </n-button>
            <n-button :loading="store.forwardRuleLoading" @click="store.loadForwardRules()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 条规则 · 规则所在区域：{zone}', { time: forwardGeneratedAtText, n: store.forwardRuleTotal, zone: store.currentZone ?? '—' }) }}
          </div>
          <div class="meta">{{ t('端口转发在流量到达时生效，不列入监听端口对照；转发到其他主机通常还需要开启地址伪装。') }}</div>
          <n-data-table
            :columns="forwardColumns"
            :data="store.forwardRuleItems"
            :loading="store.forwardRuleLoading"
            :scroll-x="forwardScrollX"
            :row-key="forwardRuleRowKey"
          >
            <template #empty>
              <n-empty :description="t('暂无端口转发规则')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 地址伪装（4.9 v1.2；仅 capabilities 含 masquerade——即 firewalld） -->
        <n-tab-pane v-if="visibleTabs.includes('masquerade')" name="masquerade" :tab="t('地址伪装')">
          <div class="controls-row">
            <n-button :loading="store.masqueradeLoading" @click="store.loadMasquerade()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">{{ t('数据生成于 {time}', { time: masqueradeGeneratedAtText }) }}</div>
          <div class="masq-row">
            <span class="status-label">{{ t('当前状态') }}</span>
            <n-tag
              :type="store.masquerade?.enabled === true ? 'success' : 'default'"
              size="small"
              :bordered="false"
            >
              {{ store.masquerade?.enabled === true ? t('已开启') : t('未开启') }}
            </n-tag>
            <n-switch
              v-if="authStore.isAdmin"
              :value="store.masquerade?.enabled === true"
              :loading="store.masqueradeBusy"
              :disabled="store.masquerade === null"
              @update:value="onMasqueradeToggle"
            />
          </div>
          <div class="meta">{{ t('把转发到其他主机的流量伪装成本机地址；开启/关闭会立即生效并写入永久配置。') }}</div>
          <div class="meta">{{ t('通常需要配合转发到其他主机的端口转发规则使用。') }}</div>
        </n-tab-pane>

        <!-- Tab ICMP 阻断（4.10 v1.2；仅 capabilities 含 icmp_block——即 firewalld） -->
        <n-tab-pane v-if="visibleTabs.includes('icmpRules')" name="icmpRules" :tab="t('ICMP 阻断')">
          <div class="controls-row">
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.hasInFlight"
              @click="openAddIcmpDialog()"
            >
              {{ t('添加 ICMP 阻断', undefined, 'action') }}
            </n-button>
            <n-button :loading="store.icmpRuleLoading" @click="store.loadIcmpRules()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 条 · 已阻断的 ICMP 类型将被丢弃（默认区域生效）', { time: icmpGeneratedAtText, n: store.icmpRuleTotal }) }}
          </div>
          <n-data-table
            :columns="icmpColumns"
            :data="store.icmpRuleItems"
            :loading="store.icmpRuleLoading"
            :scroll-x="icmpScrollX"
            :row-key="icmpRuleRowKey"
          >
            <template #empty>
              <n-empty :description="t('暂无 ICMP 阻断')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 出站规则（4.11 v1.2；ufw / firewalld 均有） -->
        <n-tab-pane v-if="visibleTabs.includes('outboundRules')" name="outboundRules" :tab="t('出站规则')">
          <div class="controls-row">
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.hasInFlight"
              @click="openAddOutboundDialog()"
            >
              {{ t('添加出站规则', undefined, 'action') }}
            </n-button>
            <n-button :loading="store.outboundRuleLoading" @click="store.loadOutboundRules()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 条 · 出站规则只约束从本机发出的连接，不影响面板访问。', { time: outboundGeneratedAtText, n: store.outboundRuleTotal }) }}
          </div>
          <n-data-table
            :columns="outboundColumns"
            :data="store.outboundRuleItems"
            :loading="store.outboundRuleLoading"
            :scroll-x="outboundScrollX"
            :row-key="outboundRuleRowKey"
          >
            <template #empty>
              <n-empty :description="t('暂无出站规则')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 地区封禁（4.12 v1.2；仅 capabilities 含 geo_block——即 firewalld） -->
        <n-tab-pane v-if="visibleTabs.includes('geoRules')" name="geoRules" :tab="t('地区封禁')">
          <div class="controls-row">
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.hasInFlight"
              @click="openAddGeoDialog()"
            >
              {{ t('添加地区封禁', undefined, 'action') }}
            </n-button>
            <n-button :loading="store.geoRuleLoading" @click="store.loadGeoRules()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 个国家/地区已封禁 · 封禁基于公开国家地址段，添加时需要联网获取地址段', { time: geoGeneratedAtText, n: store.geoRuleTotal }) }}
          </div>
          <n-data-table
            :columns="geoColumns"
            :data="store.geoRuleItems"
            :loading="store.geoRuleLoading"
            :scroll-x="geoScrollX"
            :row-key="geoRuleRowKey"
          >
            <template #empty>
              <n-empty :description="t('暂无地区封禁')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 5 监听端口对照（4.4：无筛选参数全量视图；风险敞口橙底高亮） -->
        <n-tab-pane v-if="visibleTabs.includes('ports')" name="ports" :tab="t('监听端口对照')">
          <div class="controls-row">
            <span class="meta">{{ t('橙色行=对外监听但没有放行规则') }}</span>
            <n-button :loading="store.portLoading" @click="store.loadPorts()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">{{ t('数据生成于 {time} · 共 {n} 个监听端口', { time: portGeneratedAtText, n: store.portTotal }) }}</div>
          <!-- readonly 处置线索（无处置入口，不虚构操作路径） -->
          <div v-if="!authStore.isAdmin" class="meta">{{ t('如需处置，请联系管理员或经服务器本地操作') }}</div>
          <n-data-table
            :columns="portColumns"
            :data="store.portItems"
            :loading="store.portLoading"
            :scroll-x="860"
            :row-key="portRowKey"
            :row-class-name="portRowClass"
          >
            <template #empty>
              <n-empty :description="t('当前无监听端口')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>
      </n-tabs>
    </n-card>

    <!-- 添加规则 Dialog（admin 专属；readonly 不渲染整组件——无入口即无表单形态） -->
    <add-rule-modal
      v-if="authStore.isAdmin"
      v-model:show="store.addDialogVisible"
      :supported-actions="store.backend?.supportedActions ?? []"
      :submitting="createSubmitting"
      :server-errors="createServerErrors"
      @submit="onCreateSubmit"
    />

    <!-- 添加服务规则 Dialog（5.5 v1.1；仅 firewalld 页签可达） -->
    <add-service-rule-modal
      v-if="authStore.isAdmin"
      v-model:show="store.addServiceDialogVisible"
      :available-services="store.availableServices"
      :zone="store.defaultZone"
      :submitting="serviceCreateSubmitting"
      :server-errors="serviceCreateServerErrors"
      @submit="onServiceCreateSubmit"
    />

    <!-- 添加名单条目 Dialog（5.6 v1.1；默认白名单） -->
    <add-address-rule-modal
      v-if="authStore.isAdmin"
      v-model:show="store.addAddressDialogVisible"
      :submitting="addressCreateSubmitting"
      :server-errors="addressCreateServerErrors"
      @submit="onAddressCreateSubmit"
    />

    <!-- 调整网卡所属区域 Modal（5.7 v1.1；仅 firewalld 页签可达） -->
    <bind-interface-modal
      v-if="authStore.isAdmin"
      v-model:show="bindInterfaceShow"
      :target="store.bindInterfaceTarget ?? { name: '', zone: null }"
      :zone-options="zoneNameOptions"
      :default-zone="store.defaultZone"
      :submitting="zoneBindSubmitting"
      :server-error="zoneBindServerError"
      @submit="onZoneBindSubmit"
    />

    <!-- 添加端口转发规则 Dialog（5.8 v1.2；仅 firewalld 页签可达） -->
    <add-forward-rule-modal
      v-if="authStore.isAdmin"
      v-model:show="forwardDialogShow"
      :submitting="forwardCreateSubmitting"
      :server-errors="forwardServerErrors"
      @submit="onForwardCreateSubmit"
    />

    <!-- 添加 ICMP 阻断 Dialog（5.9 v1.2；仅 firewalld 页签可达） -->
    <add-icmp-rule-modal
      v-if="authStore.isAdmin"
      v-model:show="icmpDialogShow"
      :available-types="store.availableIcmpTypes"
      :submitting="icmpCreateSubmitting"
      :server-error="icmpServerError"
      @submit="onIcmpCreateSubmit"
    />

    <!-- 添加出站规则 Dialog（5.10 v1.2；ufw / firewalld 均可达） -->
    <add-outbound-rule-modal
      v-if="authStore.isAdmin"
      v-model:show="outboundDialogShow"
      :submitting="outboundCreateSubmitting"
      :server-errors="outboundServerErrors"
      @submit="onOutboundCreateSubmit"
    />

    <!-- 添加地区封禁 Modal（5.11 v1.2；仅 firewalld 页签可达） -->
    <geo-rule-modal
      v-if="authStore.isAdmin"
      v-model:show="geoDialogShow"
      :available-countries="store.availableCountries"
      :submitting="geoCreateSubmitting"
      :field-error="geoFieldError"
      :source-error="geoSourceError"
      @submit="onGeoCreateSubmit"
      @retry="onGeoRetry"
    />

    <!-- 添加应用配置规则 Dialog（5.12 v1.2；仅 ufw 页签可达） -->
    <add-app-rule-modal
      v-if="authStore.isAdmin"
      v-model:show="appDialogShow"
      :available-apps="store.availableApps"
      :submitting="appCreateSubmitting"
      :server-errors="appServerErrors"
      @submit="onAppCreateSubmit"
    />

    <!-- FW_005 危险确认 Modal（5.3 v1.1 三维度共用：端口 / 来源 / 区域——服务端权威判定触发） -->
    <n-modal
      :show="pendingDanger !== null"
      preset="card"
      :title="t('危险操作：面板端口保护')"
      style="width: 480px"
      :mask-closable="false"
    >
      <n-alert type="error">{{ dangerHint }}</n-alert>
      <n-descriptions
        v-if="dangerDetailRows.length > 0"
        :column="1"
        label-placement="left"
        bordered
        size="small"
        class="danger-detail"
      >
        <n-descriptions-item v-for="row in dangerDetailRows" :key="row.label" :label="row.label">
          {{ row.value }}
        </n-descriptions-item>
      </n-descriptions>
      <template #footer>
        <div class="modal-footer">
          <n-button :disabled="dangerBusy" @click="closeDanger()">{{ t('取消') }}</n-button>
          <n-button type="error" :loading="dangerBusy" @click="onDangerConfirm()">{{ t('确认执行') }}</n-button>
        </div>
      </template>
    </n-modal>

    <!-- FW_016 高风险操作二次确认 Modal（5.13 v1.2：服务端权威触发，确认后 confirmDanger=true 重提） -->
    <n-modal
      :show="pendingHighRisk !== null"
      preset="card"
      :title="t('高风险操作确认')"
      style="width: 480px"
      :mask-closable="false"
    >
      <n-alert type="warning">{{ t('该操作会直接影响主机网络转发/封禁行为，请确认后执行。') }}</n-alert>
      <div v-if="highRiskHint !== ''" class="meta high-risk-hint">{{ highRiskHint }}</div>
      <n-descriptions
        v-if="highRiskDetailRows.length > 0"
        :column="1"
        label-placement="left"
        bordered
        size="small"
        class="danger-detail"
      >
        <n-descriptions-item v-for="row in highRiskDetailRows" :key="row.label" :label="row.label">
          {{ row.value }}
        </n-descriptions-item>
      </n-descriptions>
      <template #footer>
        <div class="modal-footer">
          <n-button :disabled="highRiskBusy" @click="closeHighRisk()">{{ t('取消') }}</n-button>
          <n-button type="error" :loading="highRiskBusy" @click="onHighRiskConfirm()">
            {{ t('确认执行') }}
          </n-button>
        </div>
      </template>
    </n-modal>

    <!-- FW_007 部分生效说明（5.4：permanent 已写入/runtime 失败，不回滚不虚构；关闭后重拉当前清单） -->
    <n-modal
      :show="partialVisible"
      preset="card"
      :title="t('部分生效')"
      style="width: 480px"
      :mask-closable="false"
      @update:show="
        (v: boolean) => {
          if (!v) closePartial()
        }
      "
    >
      <n-alert type="warning">{{ t('永久配置已写入，运行态应用失败——规则将在防火墙服务重启后生效。') }}</n-alert>
      <template #footer>
        <div class="modal-footer">
          <n-button @click="closePartial()">{{ t('关闭') }}</n-button>
        </div>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.status-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.status-label {
  font-size: 12px;
  opacity: 0.6;
}
.header-state {
  display: inline-flex;
}
.controls-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}
.ctrl-filter {
  width: 220px;
}
.meta {
  font-size: 12px;
  opacity: 0.6;
  margin-bottom: 8px;
}
.muted {
  opacity: 0.55;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
}
.empty {
  padding: 24px 0;
}
.tab-alert {
  margin-bottom: 8px;
}
.table-title {
  font-size: 13px;
  font-weight: 600;
  margin: 12px 0 8px;
}
.zone-name {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.zone-default-tag {
  flex-shrink: 0;
}
.cell-ellipsis {
  display: inline-block;
  max-width: 176px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}
.danger-detail {
  margin-top: 12px;
}
.high-risk-hint {
  margin-top: 8px;
}
.masq-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 10px;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
/* 风险敞口行高亮（PageSpec 4.4；warn 12% 语义淡底，随明暗主题走 --dg-* 令牌） */
:deep(.risk-row td) {
  background: color-mix(in srgb, var(--dg-warn) 12%, transparent);
}
</style>
