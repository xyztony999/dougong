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
  FirewallDangerInfo,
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
  isDangerInfo
} from '@/types/firewall'
import { formatDateTime } from '@/utils/format'
import AddRuleModal from './components/AddRuleModal.vue'
import AddServiceRuleModal from './components/AddServiceRuleModal.vue'
import AddAddressRuleModal from './components/AddAddressRuleModal.vue'
import BindInterfaceModal from './components/BindInterfaceModal.vue'

const store = useFirewallStore()
const authStore = useAuthStore()
const message = useMessage()

/** ---- 页签框架（v1.1：按 capabilities 能力面渲染，懒加载；Gate 1 W-07——最多五页签） ---- */

const activeTab = ref<FirewallTab>('rules')

/** 能力面 → 页签集合（firewalld 五页签 / ufw 三页签；port_rule 与端口对照恒在） */
const visibleTabs = computed<FirewallTab[]>(() => {
  const caps = store.capabilities
  if (caps === null) return ['rules']
  const tabs: FirewallTab[] = ['rules']
  if (caps.includes('service_rule')) tabs.push('serviceRules')
  if (caps.includes('address_rule')) tabs.push('addressRules')
  if (caps.includes('zone')) tabs.push('zones')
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
const dangerDetailRows = computed<{ label: string; value: string }[]>(() => {
  const info = dangerInfo.value
  const pending = pendingDanger.value
  if (info === null) return []
  const actionLabel = dictItem(FIREWALL_RULE_ACTION, info.action).label
  const rows: { label: string; value: string }[] = [
    { label: t('面板端口'), value: String(info.panelPort) }
  ]
  if (info.hit === 'panel_port') {
    rows.push({ label: t('规则端口 / 服务'), value: info.service ?? info.rulePort })
    rows.push({ label: t('动作'), value: actionLabel })
  } else if (info.hit === 'client_source') {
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
