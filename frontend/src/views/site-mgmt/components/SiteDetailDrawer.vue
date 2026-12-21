<script setup lang="ts">
/**
 * 站点详情 Drawer（PageSpec 4.4，hybrid 宿主 site-list；width 640）。
 * 顶部：serverNames 标题 + 来源 tag（v1.4，面板创建/存量导入+旧版建站标注）+ enabled
 * 开关（admin：NSwitch+NPopconfirm；readonly 只读 tag）。
 * server 块级切换（v0.7.0，D-17 代码对齐补记五条边界）：多块聚合条目（blocks>1）在
 * 标题/开关之下、Card 之上渲染「server 块清单」区（只读行：siteId/监听/启停/证书引用，
 * 当前块高亮；两角色可见可切换）——点击某块只重发 detail 与日志（GET 读操作，不写任何
 * 配置）；「当前块」初值=打开抽屉时传入的 siteId（列表行=组内首块，展开块清单点击=该块）；
 * 顶部启停开关呈现所选块的 enabled（取 blocks[] 对应项，非组级聚合值），启停写操作作用
 * 于所选块 siteId，成功后按响应 siteId 回写该块并刷新列表；抽屉内全部按 siteId 寻址的
 * 操作（基本信息编辑、反代更新、安全响应头开关、查看配置源文件、终点动作、日志定位）
 * 一律作用于所选块；写请求进行中禁用切换；迟到响应按 siteId 比对丢弃。
 * Card：基本信息（admin 编辑态 siteUpdate）/ 反向代理（admin 反代站点编辑 proxyUpdate——
 * M3 验收主场景，成功反馈含「其余站点无变化」R-16 语义）/ 证书（呈现所选块证书引用，
 * 未托管 orange 提示 + 去证书页路由链接）/ 安全响应头（v1.4 D-27：状态 tag + admin
 * NSwitch+NPopconfirm 开关，SITE_015 内联提示并回弹）/ location 只读清单 / Raw 块只读
 * （R-07 原样保留提示 + admin 源码编辑链接）/ 日志（NTabs access/error + 行数
 * 100/500/1000 + 刷新；两角色可看）。
 * 底部终点动作区（v1.4，admin only）：按来源一项（panel→删除站点 / existing→移出管理），
 * 点击仅 emit('remove') 由宿主打开弹窗（不自带执行）。
 * SITE_003 → 共用回滚 diff 弹窗；SITE_004 → output 弹窗；SITE_011 → 日志空态如实呈现。
 */
import { computed, nextTick, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useDialog, useMessage } from 'naive-ui'
import type { DataTableColumns, FormInst, FormRules, SelectOption } from 'naive-ui'
import {
  logTail,
  phpPoolsList,
  proxyUpdate,
  siteDetail as fetchSiteDetail,
  siteDisable,
  siteEnable,
  sitePhpSwitch,
  siteSecurityHeaders,
  siteTls,
  siteUpdate
} from '@/api/site'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useSitesStore } from '@/stores/site'
import {
  CERT_STATUS,
  SITE_ENABLED,
  SITE_ORIGIN,
  TLS_CIPHER_PRESET,
  TLS_PROTOCOL,
  WEB_SERVER,
  dictItem
} from '@/types/enums'
import type { SiteLogType, TlsCipherPreset, TlsProtocol, WebServer } from '@/types/enums'
import type {
  LogTailData,
  PhpPoolItem,
  PhpVersionOption,
  SiteBlock,
  SiteDetail,
  SiteRollbackData,
  SiteSecurityHeaderItem,
  TlsState
} from '@/types/site'
import {
  applyToggleResult,
  currentBlockOf,
  hasCapability,
  isSiteRollbackData,
  sitePhpText,
  siteWebServerOf,
  sortPhpVersions,
  webServerCapabilities,
  webServersOrFallback
} from '@/types/site'
import { t } from '@/i18n'
import { siteActionError } from '../errors'
import {
  TLS_PROTOCOL_ORDER,
  buildTlsRequest,
  cipherPresetHint,
  cipherPresetText,
  emptyTlsFormErrors,
  hasTlsFormErrors,
  ocspPrereqText,
  orderedTlsProtocols,
  securityHeaderControl,
  securityHeaderFieldErrors,
  securityHeaderFormFromDetail,
  securityHeaderItemsOf,
  securityHeaderLabel,
  securityHeaderOptions,
  securityHeaderPayload,
  securityHeadersSaveToast,
  tlsFieldErrors,
  tlsFormFromState,
  tlsProtocolsSourceHint,
  validateSecurityHeaderRows,
  validateTlsForm,
  type SecurityHeaderFormRow,
  type TlsFormErrors,
  type TlsFormState
} from '../webServerMeta'
import RollbackDiffModal from './RollbackDiffModal.vue'

const props = defineProps<{
  /** 目标站点块（null=关闭态；即「当前块」初值——列表行=组内首块，展开块清单点击=该块） */
  siteId: string | null
  /** 打开即定位日志 Card（operList「日志」便捷入口） */
  initialLog: boolean
}>()

const emit = defineEmits<{
  /** 任一写动作成功（页面重拉列表投影，D-01 实况） */
  'list-changed': []
  /** 底部终点动作（v1.4）：宿主打开删除/移出管理弹窗（本组件不自带执行） */
  remove: [payload: { siteId: string; primaryDomain: string }]
}>()

const show = defineModel<boolean>('show', { default: false })

const router = useRouter()
const authStore = useAuthStore()
const sitesStore = useSitesStore()
const message = useMessage()
const dialog = useDialog()

const detail = ref<SiteDetail | null>(null)
const detailLoading = ref(false)

/** ---- v3.6 多 Web 服务器能力矩阵（后端探测结果以服务端下发为准；旧后端兜底 nginx） ---- */
const backendList = computed(() =>
  webServersOrFallback(sitesStore.webServers, sitesStore.nginxAvailable)
)
const webServer = computed<WebServer>(() =>
  detail.value === null ? 'nginx' : siteWebServerOf(detail.value)
)
const caps = computed(() => webServerCapabilities(backendList.value, webServer.value))
const isNginx = computed(() => webServer.value === 'nginx')
const canBasicEdit = computed(
  () => authStore.isAdmin && isNginx.value && hasCapability(caps.value, 'basic_edit')
)
const canProxyEdit = computed(
  () => authStore.isAdmin && detail.value !== null && detail.value.proxy !== null && hasCapability(caps.value, 'proxy_update')
)
/** SITE_002 站点不存在（面板外改动） */
const detailNotFound = ref(false)
/**
 * 当前块 siteId（v0.7.0 D-17 块级切换）：初值=打开抽屉时传入的 siteId（边界①）；全部
 * 按 siteId 寻址的读/写操作与块级呈现均取此值。切换块只改它并重发 detail（GET 读操作）。
 */
const currentSiteId = ref('')

const rollback = ref<SiteRollbackData | null>(null)
const toggling = ref(false)

async function loadDetail(): Promise<void> {
  const siteId = currentSiteId.value
  if (siteId === '') return
  detailLoading.value = true
  detailNotFound.value = false
  try {
    const data = await fetchSiteDetail(siteId)
    // 迟到响应按 siteId 比对丢弃（不写入已切换/关闭的 Drawer）
    if (!show.value || currentSiteId.value !== siteId) return
    detail.value = data
    selectedTargetKey.value = null
    initSecurityForms(data)
    if (authStore.isAdmin) void loadPoolOptions()
    // operList「日志」便捷入口：定位日志 Card（PageSpec 4.1）——一次性滚动锚点
    if (scrollLogOnce) {
      scrollLogOnce = false
      void nextTick(() => logAnchorRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' }))
    }
  } catch (e) {
    if (e instanceof ApiError && e.is('SITE_002')) detailNotFound.value = true
    // 其余（网络等）已由拦截器提示
  } finally {
    detailLoading.value = false
  }
}

/** ---- 顶部启停开关（admin；readonly 只读 tag）----
 *  呈现与作用对象均为「当前所选块」（边界②）：开关取 blocks[] 对应项的 enabled
 *  （非组级「任一块生效」），写请求带所选块 siteId，成功后按响应 siteId 回写该块。 */

const currentEnabledDict = computed(() =>
  currentBlock.value !== null ? dictItem(SITE_ENABLED, currentBlock.value.enabled) : null
)

async function onToggle(target: boolean): Promise<void> {
  const siteId = currentSiteId.value
  if (detail.value === null || siteId === '') return
  toggling.value = true
  try {
    const data = target ? await siteEnable(siteId) : await siteDisable(siteId)
    if (detail.value !== null) detail.value = applyToggleResult(detail.value, data)
    const multi = isMultiBlock.value
    message.success(
      data.enabled === 'enabled'
        ? multi
          ? t('已启用所选 server 块并生效')
          : t('站点已启用并生效')
        : multi
          ? t('已停用所选 server 块（配置与证书引用已保留，停用≠删除）')
          : t('站点已停用（配置与证书引用已保留，停用≠删除）')
    )
    emit('list-changed')
  } catch (e) {
    handleWriteError(e)
  } finally {
    toggling.value = false
  }
}

/** ---- 写动作错误共用分流（SITE_003/SITE_004/SITE_002 专项） ---- */

function handleWriteError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('SITE_003')) {
    if (isSiteRollbackData(e.data)) {
      rollback.value = e.data
      return
    }
  }
  const info = siteActionError(e)
  if (info === null) return
  if (info.output !== undefined) {
    dialog.error({
      title: info.text,
      content: t('{output}\n（配置已保留，请检查环境后重试）', { output: info.output })
    })
  } else {
    message.error(info.text)
  }
}

/** ---- 基本信息 Card（serverNames/listen/root；admin 编辑态 siteUpdate） ---- */

const editingInfo = ref(false)
const infoFormRef = ref<FormInst | null>(null)
const infoSaving = ref(false)
const infoForm = ref<{ serverNames: string[]; listen: string; root: string }>({
  serverNames: [],
  listen: '',
  root: ''
})

const DOMAIN_RE = /^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/

const infoRules = computed<FormRules>(() => ({
  serverNames: [
    {
      validator: (_rule, value: string[]) =>
        value.length > 0 && value.every((d) => DOMAIN_RE.test(d)),
      message: t('至少 1 个合法域名（不允许空值、空格或通配符，SITE_007）'),
      trigger: ['blur', 'change']
    }
  ],
  listen: [
    {
      validator: (_rule, value: string) =>
        value
          .split(',')
          .map((s) => s.trim())
          .filter((s) => s !== '')
          .every((p) => /^\d+$/.test(p) && Number(p) >= 1 && Number(p) <= 65535),
      message: t('监听端口非法：逗号分隔，每项 1~65535（SITE_006）'),
      trigger: ['blur', 'input']
    }
  ],
  root: [{ required: true, message: t('根目录必填'), trigger: ['blur', 'input'] }]
}))

function startEditInfo(): void {
  if (detail.value === null) return
  infoForm.value = {
    serverNames: [...detail.value.serverNames],
    listen: detail.value.listen.join(','),
    root: detail.value.root
  }
  editingInfo.value = true
}

async function submitInfoEdit(): Promise<void> {
  if (detail.value === null) return
  await infoFormRef.value?.validate()
  infoSaving.value = true
  const f = infoForm.value
  try {
    await siteUpdate({
      siteId: currentSiteId.value, // 作用于当前所选块（边界③）
      serverNames: f.serverNames,
      listen: f.listen.split(',').map((s) => s.trim()).filter((s) => s !== ''),
      root: f.root
    })
    message.success(t('站点信息已保存并生效'))
    editingInfo.value = false
    emit('list-changed')
    await loadDetail()
  } catch (e) {
    handleWriteError(e)
  } finally {
    infoSaving.value = false
  }
}

/** ---- 反向代理 Card（proxyUpdate——M3 验收主场景） ---- */

const editingProxy = ref(false)
const proxyFormRef = ref<FormInst | null>(null)
const proxySaving = ref(false)
const proxyForm = ref<{ upstream: string; hostHeader: string; websocket: boolean }>({
  upstream: '',
  hostHeader: '',
  websocket: false
})

const UPSTREAM_RE = /^https?:\/\/[^\s/]+(?::\d{1,5})?(?:[/?#]\S*)?$/

const proxyRules = computed<FormRules>(() => ({
  upstream: [
    {
      validator: (_rule, value: string) => UPSTREAM_RE.test(value),
      message: t('上游地址须为 http(s)://host[:port] 形态（SITE_008）'),
      trigger: ['blur', 'input']
    }
  ]
}))

function startEditProxy(): void {
  if (detail.value?.proxy == null) return
  proxyForm.value = {
    upstream: detail.value.proxy.upstream,
    hostHeader: detail.value.proxy.hostHeader, // string，""=无覆写（W-1 对齐）
    websocket: detail.value.proxy.websocket
  }
  editingProxy.value = true
}

async function submitProxyEdit(): Promise<void> {
  if (detail.value === null) return
  await proxyFormRef.value?.validate()
  proxySaving.value = true
  const f = proxyForm.value
  try {
    await proxyUpdate({
      siteId: currentSiteId.value, // 作用于当前所选块（边界③）
      upstream: f.upstream,
      hostHeader: f.hostHeader !== '' ? f.hostHeader : undefined,
      websocket: f.websocket
    })
    // M3 验收主场景反馈（PageSpec 第 8 节 #11：目标站点已生效、其余站点无变化 R-16）
    message.success(t('反向代理配置已保存：目标站点已生效，其他站点不受影响'))
    editingProxy.value = false
    emit('list-changed')
    await loadDetail()
  } catch (e) {
    handleWriteError(e)
  } finally {
    proxySaving.value = false
  }
}

function goCertificates(): void {
  void router.push('/certificates')
}

function goSource(): void {
  if (currentSiteId.value === '') return
  void router.push(`/sites/${encodeURIComponent(currentSiteId.value)}/source`)
}

/** ---- 安全响应头 Card（v3.6 D-33 逐项自定义；作用于当前所选 server 块，仅 nginx） ---- */

const shToggling = ref(false)
/** SITE_015：站点未启用 HTTPS（内联提示；HSTS 开关回弹） */
const shNotHttps = ref(false)
const shRows = ref<SecurityHeaderFormRow[]>([])
const shErrors = ref<Record<string, string>>({})
const shGeneralError = ref('')

/** 当前站点是否已启用 HTTPS（以 detail.tls 是否为对象判断；非 nginx 恒为 false） */
const httpsEnabled = computed(() => {
  const d = detail.value
  if (d === null || !isNginx.value) return false
  return d.tls !== null && typeof d.tls === 'object' && d.tls.https === true
})

/** 只读角色呈现当前真实状态（value=null 显示「—」，不拿默认值冒充已写入） */
const shReadonlyRows = computed<SiteSecurityHeaderItem[]>(() =>
  detail.value === null ? [] : securityHeaderItemsOf(detail.value.securityHeaders)
)

function initSecurityForms(data: SiteDetail): void {
  shRows.value = securityHeaderFormFromDetail(data.securityHeaders)
  shErrors.value = {}
  shGeneralError.value = ''
  shNotHttps.value = false
  const tls = data.tls !== null && typeof data.tls === 'object' ? data.tls : null
  tlsForm.value = tls !== null ? tlsFormFromState(tls) : null
  tlsErrors.value = emptyTlsFormErrors()
  tlsNoHttps.value = false
  ocspError.value = ''
  tlsGeneralError.value = ''
}

function shSelectOptions(name: string): SelectOption[] {
  return securityHeaderOptions(name).map((v) => ({ label: v, value: v }))
}

function onShToggle(row: SecurityHeaderFormRow, value: boolean): void {
  if (row.manual) return
  row.enabled = value
}

async function onSecurityHeaders(): Promise<void> {
  if (detail.value === null || !isNginx.value) return
  const siteId = currentSiteId.value // 作用于当前所选块（边界③：securityHeaders 本就是块级状态）
  shNotHttps.value = false
  shGeneralError.value = ''
  const checked = validateSecurityHeaderRows(shRows.value)
  shErrors.value = checked.rows
  if (Object.keys(checked.rows).length > 0) return
  shToggling.value = true
  try {
    const data = await siteSecurityHeaders(siteId, securityHeaderPayload(shRows.value))
    message.success(securityHeadersSaveToast(data))
    emit('list-changed')
    await loadDetail() // 状态读时推导（D-33）——以重读详情为准
  } catch (e) {
    if (e instanceof ApiError && e.is('SITE_015')) {
      shNotHttps.value = true
      const hsts = shRows.value.find((r) => r.name === 'Strict-Transport-Security')
      if (hsts !== undefined) hsts.enabled = false
      return
    }
    if (e instanceof ApiError && e.is('AUTH_012')) {
      const fe = securityHeaderFieldErrors(e.data, shRows.value)
      shErrors.value = fe.rows
      if (fe.general !== null) shGeneralError.value = fe.general
      return
    }
    handleWriteError(e)
  } finally {
    shToggling.value = false
  }
}

/** ---- TLS 与 OCSP Card（v3.6 D-34；仅 nginx 且已启用 HTTPS 可编辑；作用于当前所选 server 块） ---- */

const tlsForm = ref<TlsFormState | null>(null)
const tlsErrors = ref<TlsFormErrors>(emptyTlsFormErrors())
const tlsSaving = ref(false)
const tlsNoHttps = ref(false)
const ocspError = ref('')
const tlsGeneralError = ref('')

const tlsRaw = computed<TlsState | null>(() => {
  const d = detail.value
  if (d === null || !isNginx.value) return null
  return d.tls !== null && typeof d.tls === 'object' ? d.tls : null
})

const tlsCipherOptions = computed<SelectOption[]>(() => {
  const opts: SelectOption[] = (
    ['default', 'modern', 'intermediate', 'custom'] as TlsCipherPreset[]
  ).map((v) => ({
    label: dictItem(TLS_CIPHER_PRESET, v).label,
    value: v
  }))
  if (tlsRaw.value?.cipherPreset === 'config') {
    opts.unshift({ label: cipherPresetText('config'), value: 'config' })
  }
  return opts
})

const tlsSaveDisabled = computed(
  () =>
    tlsSaving.value ||
    tlsForm.value === null ||
    tlsForm.value.protocols.length === 0
)

function protocolChecked(p: TlsProtocol): boolean {
  return tlsForm.value !== null && tlsForm.value.protocols.includes(p)
}

function onProtocolToggle(p: TlsProtocol, checked: boolean): void {
  if (tlsForm.value === null || !authStore.isAdmin) return
  const set = new Set<TlsProtocol>(tlsForm.value.protocols)
  if (checked) set.add(p)
  else set.delete(p)
  tlsForm.value.protocols = TLS_PROTOCOL_ORDER.filter((x) => set.has(x))
  tlsErrors.value.protocols = null
}

function onCipherPresetChange(value: TlsCipherPreset | 'config'): void {
  if (tlsForm.value === null) return
  tlsForm.value.cipherPreset = value
  tlsErrors.value.cipherPreset = null
  if (value !== 'custom') tlsErrors.value.cipherString = null
}

function onOcspToggle(value: boolean): void {
  if (tlsForm.value === null || !authStore.isAdmin) return
  tlsForm.value.ocspStapling = value
  ocspError.value = ''
}

const ocspSummaryText = computed(() => {
  const tls = tlsRaw.value
  if (tls === null) return ''
  const o = tls.ocspStapling
  const parts: string[] = []
  parts.push(o.enabled ? t('OCSP 装订已开启') : t('OCSP 装订未开启'))
  parts.push(o.verify ? t('verify 已开启') : t('verify 未开启'))
  parts.push(
    o.trustedCertificate !== null && o.trustedCertificate !== ''
      ? t('trusted_certificate：{path}', { path: o.trustedCertificate })
      : t('trusted_certificate：未设置')
  )
  parts.push(o.resolverConfigured ? t('resolver：已配置') : t('resolver：未配置'))
  return parts.join(' · ')
})

const readonlyTlsProtocolsText = computed(() => {
  const tls = tlsRaw.value
  if (tls === null) return '—'
  const list = orderedTlsProtocols(tls.protocols)
  if (list.length === 0) return '—'
  return list.map((p) => dictItem(TLS_PROTOCOL, p).label).join(t('、'))
})

const readonlyCipherText = computed(() => {
  const tls = tlsRaw.value
  if (tls === null) return '—'
  if (tls.cipherPreset === 'custom' || tls.cipherPreset === 'config') {
    const raw = tls.cipherString !== null && tls.cipherString !== '' ? tls.cipherString : ''
    const presetLabel = cipherPresetText(tls.cipherPreset)
    return raw !== '' ? `${presetLabel}（${raw}）` : presetLabel
  }
  return cipherPresetText(tls.cipherPreset)
})

async function onSaveTls(): Promise<void> {
  if (detail.value === null || tlsForm.value === null || !isNginx.value || !authStore.isAdmin) return
  const siteId = currentSiteId.value
  tlsNoHttps.value = false
  ocspError.value = ''
  tlsGeneralError.value = ''
  const checked = validateTlsForm(tlsForm.value)
  tlsErrors.value = checked
  if (hasTlsFormErrors(checked)) return
  tlsSaving.value = true
  try {
    await siteTls(buildTlsRequest(siteId, tlsForm.value))
    message.success(t('TLS 与 OCSP 设置已保存并生效'))
    emit('list-changed')
    await loadDetail()
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('SITE_027')) {
        tlsNoHttps.value = true
        return
      }
      if (e.is('SITE_028')) {
        ocspError.value = ocspPrereqText(e.data)
        if (tlsForm.value !== null) {
          tlsForm.value.ocspStapling = tlsRaw.value?.ocspStapling.enabled ?? false
        }
        return
      }
      if (e.is('AUTH_012')) {
        const fe = tlsFieldErrors(e.data)
        const any = fe.protocols !== null || fe.cipherPreset !== null || fe.cipherString !== null
        if (any) {
          tlsErrors.value = fe
        } else {
          tlsGeneralError.value = siteActionError(e)?.text ?? t('参数校验失败')
        }
        return
      }
    }
    handleWriteError(e)
  } finally {
    tlsSaving.value = false
  }
}

/** ---- PHP 版本 Card（v3.5 4.5.1；读时推导 + 切换入口） ---- */

const poolList = ref<PhpPoolItem[]>([])
const poolVersions = ref<PhpVersionOption[]>([])
const poolVersionSourceAvailable = ref(true)
const poolsLoading = ref(false)
const poolOptionsError = ref('')
const selectedTargetKey = ref<string | null>(null)
const phpSwitching = ref(false)

/** PHP 站点判定：phpVersion / phpPool 非空或自定义 / 不一致标记（非 PHP / 非 nginx 站点不渲染 Card） */
const phpCardVisible = computed(() => {
  const d = detail.value
  if (d === null || !isNginx.value) return false
  return (
    d.phpVersion !== null ||
    d.phpPool !== null ||
    d.phpCustom === true ||
    d.phpInconsistent === true
  )
})

/** PHP 站点切换：phpCustom（非约定形态）不提供一键切换 */
const phpSwitchAvailable = computed(
  () =>
    authStore.isAdmin &&
    detail.value !== null &&
    isNginx.value &&
    detail.value.phpCustom !== true
)

const phpCurrentText = computed(() =>
  detail.value === null ? '' : sitePhpText(detail.value.phpVersion, detail.value.phpPool)
)

/** 目标 PHP 版本 · pool 选项（只列已装版本分组的 pool；默认版本置顶；label=版本 · pool（socket）） */
const phpPoolOptionItems = computed<Array<{ key: string; label: string; pool: PhpPoolItem }>>(() => {
  const ordered = sortPhpVersions(poolVersions.value)
  const out: Array<{ key: string; label: string; pool: PhpPoolItem }> = []
  for (const v of ordered) {
    const versionPools = poolList.value.filter((p) => p.phpVersion === v.version)
    for (const p of versionPools) {
      out.push({
        key: `${p.phpVersion}|${p.name}`,
        label: t('{version} · {pool}（{socket}）', {
          version: p.phpVersion ?? '',
          pool: p.name,
          socket: p.socket
        }),
        pool: p
      })
    }
  }
  return out
})

const phpPoolOptions = computed(() =>
  phpPoolOptionItems.value.map((o) => ({ label: o.label, value: o.key }))
)

const selectedTargetLabel = computed(
  () => phpPoolOptionItems.value.find((o) => o.key === selectedTargetKey.value)?.label ?? ''
)

const phpSwitchConfirmText = computed(() => {
  const d = detail.value
  if (d === null) return ''
  return t(
    '将把该站点（{site}）的 PHP 请求从 {from} 切换到 {to}，并重新加载 nginx；站点会短暂中断。',
    {
      site: d.serverNames[0] ?? currentSiteId.value,
      from: phpCurrentText.value !== '' ? phpCurrentText.value : t('当前配置'),
      to: selectedTargetLabel.value
    }
  )
})

async function loadPoolOptions(): Promise<void> {
  poolsLoading.value = true
  poolOptionsError.value = ''
  try {
    const data = await phpPoolsList()
    poolList.value = data.pools ?? []
    poolVersions.value = data.phpVersions ?? []
    poolVersionSourceAvailable.value = data.versionSourceAvailable !== false
  } catch (e) {
    poolList.value = []
    poolVersions.value = []
    poolVersionSourceAvailable.value = false
    poolOptionsError.value = e instanceof ApiError ? e.message : t('加载失败')
  } finally {
    poolsLoading.value = false
  }
}

async function onPhpSwitch(): Promise<void> {
  if (!authStore.isAdmin || detail.value === null) return
  const target = phpPoolOptionItems.value.find((o) => o.key === selectedTargetKey.value)
  if (target === undefined || phpSwitching.value) return
  const siteId = currentSiteId.value
  phpSwitching.value = true
  try {
    const data = await sitePhpSwitch({
      siteId,
      phpVersion: target.pool.phpVersion ?? undefined,
      pool: target.pool.name
    })
    message.success(
      t('已将站点切换到 PHP {version} · pool {pool}', {
        version: data.phpVersion,
        pool: data.pool
      })
    )
    if ((data.warnings ?? []).some((w) => w.kind === 'service_not_running')) {
      message.warning(
        t('目标版本 PHP-FPM 服务当前未运行，切换已保存但站点暂不可用；请到环境管理启动该版本服务')
      )
    }
    selectedTargetKey.value = null
    emit('list-changed')
    await loadDetail()
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('SITE_009') || e.is('SITE_025')) {
        const info = siteActionError(e)
        message.error(info !== null ? info.text : e.message)
        void loadPoolOptions()
        return
      }
      if (e.is('SITE_026')) {
        message.error(t('该站点没有使用 PHP-FPM，无需切换 PHP 版本'))
        return
      }
      if (e.is('SITE_004')) {
        handleWriteError(e)
        emit('list-changed')
        await loadDetail()
        return
      }
    }
    handleWriteError(e)
  } finally {
    phpSwitching.value = false
  }
}

/** ---- 底部终点动作区（v1.4；按来源一项，仅通知宿主打开弹窗）---- */
/**  传所选块 siteId（边界③）——服务端按同文件同域名全集聚合预检（api remove-preview 口径） */

function emitRemove(): void {
  if (detail.value === null || currentSiteId.value === '') return
  emit('remove', {
    siteId: currentSiteId.value,
    primaryDomain: detail.value.serverNames[0] ?? ''
  })
}

/** ---- location 清单（只读；结构化单 location 编辑不做——全量经源码编辑） ---- */

const locationColumns: DataTableColumns<{ path: string; proxyPass?: string; fastcgiPass?: string }> = [
  { title: 'path', key: 'path', width: 150 },
  { title: 'proxy_pass', key: 'proxyPass' },
  { title: 'fastcgi_pass', key: 'fastcgiPass' }
]

/** ---- 日志 Card（两角色可看；readonly Drawer 唯一可操作区=刷新，D0 口径） ---- */

const LOG_LINES_OPTIONS = [100, 500, 1000]
const logLineOptions = computed(() =>
  LOG_LINES_OPTIONS.map((n) => ({ label: t('{n} 行', { n }), value: n }))
)
const logType = ref<SiteLogType>('access')
const logLinesCount = ref(100)
const logData = ref<LogTailData | null>(null)
const logLoading = ref(false)
/** SITE_011：日志文件不存在或不可读（⚠️A15 回退链穷尽，如实呈现） */
const logMissing = ref(false)

async function loadLog(): Promise<void> {
  const siteId = currentSiteId.value // 日志路径按块解析（⚠️A15 链自所选块的 server 块指令起）
  if (siteId === '') return
  logLoading.value = true
  logMissing.value = false
  try {
    const data = await logTail(siteId, logType.value, logLinesCount.value)
    if (currentSiteId.value !== siteId) return // 迟到响应按 siteId 比对丢弃
    logData.value = data
  } catch (e) {
    if (e instanceof ApiError && e.is('SITE_011') && currentSiteId.value === siteId) {
      logMissing.value = true
      logData.value = null
    }
    // 其余（网络等）已由拦截器提示
  } finally {
    logLoading.value = false
  }
}

function onLogTypeChange(): void {
  void loadLog()
}

function onLogLinesChange(): void {
  void loadLog()
}

/** ---- server 块清单与块级切换（v0.7.0 D-17；PageSpec 4.4 代码对齐补记五条边界） ---- */

/** 当前块（边界②：开关与证书 Card 取块级字段，非组级聚合值） */
const currentBlock = computed<SiteBlock | null>(() => currentBlockOf(detail.value, currentSiteId.value))
/** 当前块序号（1 起；清单区头部的「当前显示：第 N 块」） */
const currentBlockIndex = computed(() => {
  if (detail.value === null) return 0
  return detail.value.blocks.findIndex((b) => b.siteId === currentSiteId.value) + 1
})
/** 多块聚合条目（边界④：清单区仅 blocks>1 渲染，单块条目不渲染） */
const isMultiBlock = computed(() => (detail.value?.blocks.length ?? 0) > 1)
/** 任一写请求进行中（边界⑤：清单区切换禁用；只读的 detail 重载不禁用——迟到响应按 siteId 丢弃） */
const writeBusy = computed(
  () => toggling.value || infoSaving.value || proxySaving.value || shToggling.value || phpSwitching.value || tlsSaving.value
)

/** 顶部启停确认文案：单块条目沿用「该站点」口径；多块条目明示只作用于当前选中的块 */
const toggleConfirmText = computed(() => {
  const on = currentBlock.value?.enabled === 'enabled'
  if (!isMultiBlock.value) {
    return on
      ? t('确认停用该站点？将整体注释 server 块并重载 nginx；保留配置与证书引用，停用≠删除。')
      : t('确认启用该站点？将还原 server 块并重载 nginx。')
  }
  return on
    ? t('确认停用当前选中的 server 块？将注释该块并重载 nginx；保留配置与证书引用，停用≠删除。')
    : t('确认启用当前选中的 server 块？将还原该块并重载 nginx。')
})

/** 点击清单行切换当前块：只重发 detail 与日志（GET 读操作，不写任何配置——边界①） */
function selectBlock(siteId: string): void {
  if (writeBusy.value) return // 写请求进行中禁用切换（边界⑤）
  if (siteId === currentSiteId.value || detail.value === null) return
  currentSiteId.value = siteId
  // 切换不留跨块残态：编辑态直接收起（未保存的修改随切块丢弃，避免把上一块的表单
  // 内容写到新块）、SITE_015 内联提示与上一块日志清空；块级 Card 随新 detail 自然重载
  editingInfo.value = false
  editingProxy.value = false
  shNotHttps.value = false
  shRows.value = []
  shErrors.value = {}
  shGeneralError.value = ''
  tlsForm.value = null
  tlsErrors.value = emptyTlsFormErrors()
  tlsNoHttps.value = false
  ocspError.value = ''
  tlsGeneralError.value = ''
  logData.value = null
  void loadDetail()
  void loadLog()
}

/** ---- 打开/切换装载 ---- */

/** 日志 Card 滚动锚点（operList「日志」打开即定位，一次性消费） */
const logAnchorRef = ref<HTMLElement | null>(null)
let scrollLogOnce = false

watch([show, () => props.siteId], ([open]) => {
  if (open && props.siteId !== null) {
    // 边界①：当前块初值=打开抽屉时传入的 siteId（列表行=组内首块；展开块清单点击=该块）
    currentSiteId.value = props.siteId
    // 打开/换行是全新装载：清上一份 detail（切换块则保留旧内容待新响应替换）
    detail.value = null
    detailNotFound.value = false
    shNotHttps.value = false
    shRows.value = []
    shErrors.value = {}
    shGeneralError.value = ''
    tlsForm.value = null
    tlsErrors.value = emptyTlsFormErrors()
    tlsNoHttps.value = false
    ocspError.value = ''
    tlsGeneralError.value = ''
    editingInfo.value = false
    editingProxy.value = false
    logData.value = null
    scrollLogOnce = props.initialLog
    void loadDetail()
    if (props.initialLog) logType.value = 'access'
    void loadLog()
  }
})
</script>

<template>
  <n-drawer v-model:show="show" :width="640" placement="right">
    <n-drawer-content closable>
      <template #header>
        <div class="drawer-header">
          <span class="drawer-header__title" :title="currentSiteId">
            {{ detail?.serverNames.join(', ') ?? t('站点详情') }}
          </span>
          <!-- v1.4 来源 tag（两角色；旧版建站并列标注）+ v3.6 Web 服务器 tag -->
          <template v-if="detail !== null">
            <n-tag :type="dictItem(SITE_ORIGIN, detail.origin).tag" size="small" :bordered="false">
              {{ dictItem(SITE_ORIGIN, detail.origin).label }}
            </n-tag>
            <n-tag v-if="detail.origin === 'panel' && detail.legacy" size="small" :bordered="true">
              {{ t('旧版建站') }}
            </n-tag>
            <n-tag :type="dictItem(WEB_SERVER, webServer).tag" size="small" :bordered="false">
              {{ dictItem(WEB_SERVER, webServer).label }}
            </n-tag>
          </template>
          <!-- admin：开关呈现「当前所选块」的启停（确认弹层 + 响应值回写该块）；readonly 只读 tag -->
          <n-popconfirm
            v-if="authStore.isAdmin && currentBlock !== null"
            @positive-click="onToggle(currentBlock.enabled !== 'enabled')"
          >
            <template #trigger>
              <n-switch
                size="small"
                :value="currentBlock.enabled === 'enabled'"
                :loading="toggling"
                :disabled="toggling"
              />
            </template>
            {{ toggleConfirmText }}
          </n-popconfirm>
          <n-tag
            v-else-if="currentEnabledDict !== null"
            :type="currentEnabledDict.tag"
            size="small"
            :bordered="false"
          >
            {{ currentEnabledDict.label }}
          </n-tag>
        </div>
      </template>

      <div class="cards">
        <!-- 站点不存在（SITE_002：面板外改动实况） -->
        <n-empty
          v-if="detailNotFound"
          :description="t('站点不存在（可能已被面板外改动），请刷新列表')"
          class="state-block"
        />
        <n-spin v-else-if="detailLoading && detail === null" class="state-block" />
        <template v-else-if="detail !== null">
          <!-- server 块清单区（v0.7.0 D-17；边界④：仅多块条目渲染，两角色可见可切换——查看类；
               行呈现 blocks[] 的 siteId/监听/启停/证书引用，当前块高亮；点击切换=重发 detail 读操作） -->
          <div v-if="detail.blocks.length > 1" class="block-picker">
            <div class="block-picker__head">
              {{
                t('共 {total} 个 server 块，当前显示：第 {index} 块（点击行可切换）', {
                  total: detail.blocks.length,
                  index: currentBlockIndex
                })
              }}
            </div>
            <div
              v-for="(b, i) in detail.blocks"
              :key="b.siteId"
              class="block-picker__row"
              :class="{
                'block-picker__row--current': b.siteId === currentSiteId,
                'block-picker__row--busy': writeBusy
              }"
              role="button"
              :aria-disabled="writeBusy"
              :title="writeBusy ? t('操作进行中，稍后再切换') : t('点击查看这一块')"
              @click="selectBlock(b.siteId)"
            >
              <span class="block-picker__index">{{ t('第 {n} 块', { n: i + 1 }) }}</span>
              <span class="mono">{{ b.siteId }}</span>
              <span class="block-picker__listen">{{ t('监听 {listen}', { listen: b.listen.join(' / ') }) }}</span>
              <n-tag
                :type="dictItem(SITE_ENABLED, b.enabled).tag"
                size="tiny"
                :bordered="false"
              >
                {{ dictItem(SITE_ENABLED, b.enabled).label }}
              </n-tag>
              <span class="block-picker__cert">{{ b.certRef ?? t('无证书引用') }}</span>
              <n-tag v-if="b.siteId === currentSiteId" type="primary" size="tiny" :bordered="false">
                {{ t('当前') }}
              </n-tag>
            </div>
          </div>

          <!-- Card 1：基本信息（v3.6：Apache/Caddy 能力位 basic_edit=false，不提供编辑） -->
          <n-card size="small" :title="t('基本信息')">
            <template #header-extra>
              <n-button
                v-if="canBasicEdit && !editingInfo"
                size="tiny"
                @click="startEditInfo"
              >
                {{ t('编辑') }}
              </n-button>
            </template>
            <n-descriptions v-if="!editingInfo" :column="1" label-placement="left" bordered size="small">
              <n-descriptions-item :label="t('域名')">
                {{ detail.serverNames.join(', ') }}
              </n-descriptions-item>
              <n-descriptions-item :label="t('监听')">
                {{ detail.listen.join(', ') }}
              </n-descriptions-item>
              <n-descriptions-item :label="t('根目录')">{{ detail.root }}</n-descriptions-item>
              <n-descriptions-item :label="t('Web 服务器')">
                <n-tag :type="dictItem(WEB_SERVER, webServer).tag" size="small" :bordered="false">
                  {{ dictItem(WEB_SERVER, webServer).label }}
                </n-tag>
                <span class="muted"> · {{ t('建站后不可修改') }}</span>
              </n-descriptions-item>
              <n-descriptions-item :label="t('来源文件')">
                <span class="mono">{{ detail.sourceFile }}</span>
              </n-descriptions-item>
            </n-descriptions>
            <n-form
              v-else
              ref="infoFormRef"
              :model="infoForm"
              :rules="infoRules"
              label-placement="top"
              size="small"
            >
              <n-form-item :label="t('域名（首个为主域名）')" path="serverNames">
                <n-dynamic-tags v-model:value="infoForm.serverNames" />
              </n-form-item>
              <n-form-item :label="t('监听（多值逗号分隔）')" path="listen">
                <n-input v-model:value="infoForm.listen" :placeholder="t('如 80,443 ssl')" />
              </n-form-item>
              <n-form-item :label="t('根目录')" path="root">
                <n-input v-model:value="infoForm.root" />
              </n-form-item>
              <div class="form-actions">
                <n-button size="small" @click="editingInfo = false">{{ t('取消') }}</n-button>
                <n-button size="small" type="primary" :loading="infoSaving" @click="submitInfoEdit">
                  {{ t('保存并生效') }}
                </n-button>
              </div>
            </n-form>
          </n-card>

          <!-- Card 2：反向代理（非反代站点整 Card「—」） -->
          <n-card size="small" :title="t('反向代理')">
            <template #header-extra>
              <n-button
                v-if="canProxyEdit && !editingProxy"
                size="tiny"
                @click="startEditProxy"
              >
                {{ t('编辑') }}
              </n-button>
            </template>
            <span v-if="detail.proxy === null" class="muted">{{ t('—（该站点非反向代理类型）') }}</span>
            <n-descriptions
              v-else-if="!editingProxy"
              :column="1"
              label-placement="left"
              bordered
              size="small"
            >
              <n-descriptions-item :label="t('上游地址')">
                <span class="mono">{{ detail.proxy.upstream }}</span>
              </n-descriptions-item>
              <n-descriptions-item :label="t('Host 头')">
                {{ detail.proxy.hostHeader !== '' ? detail.proxy.hostHeader : t('—（沿用原 Host）') }}
              </n-descriptions-item>
              <n-descriptions-item :label="t('WebSocket 转发')">
                {{ detail.proxy.websocket ? t('开启', undefined, 'state') : t('关闭', undefined, 'state') }}
              </n-descriptions-item>
            </n-descriptions>
            <n-form
              v-else
              ref="proxyFormRef"
              :model="proxyForm"
              :rules="proxyRules"
              label-placement="top"
              size="small"
            >
              <n-form-item :label="t('上游地址')" path="upstream">
                <n-input v-model:value="proxyForm.upstream" placeholder="http://127.0.0.1:8080" />
              </n-form-item>
              <n-form-item :label="t('Host 头（可空）')" path="hostHeader">
                <n-input v-model:value="proxyForm.hostHeader" :placeholder="t('默认沿用原 Host')" />
              </n-form-item>
              <n-form-item :label="t('WebSocket 转发')" path="websocket">
                <n-switch v-model:value="proxyForm.websocket" size="small" />
              </n-form-item>
              <div class="form-actions">
                <n-button size="small" @click="editingProxy = false">{{ t('取消') }}</n-button>
                <n-button size="small" type="primary" :loading="proxySaving" @click="submitProxyEdit">
                  {{ t('保存并生效') }}
                </n-button>
              </div>
            </n-form>
          </n-card>

          <!-- Card 3：证书（呈现当前所选块的证书引用——块级状态，非组内最优聚合值） -->
          <n-card size="small" :title="t('证书')">
            <template #header-extra>
              <n-button size="tiny" @click="goCertificates"> {{ t('去证书页部署/管理') }} </n-button>
            </template>
            <n-descriptions :column="1" label-placement="left" bordered size="small">
              <n-descriptions-item :label="t('证书引用')">
                <span
                  v-if="currentBlock !== null && currentBlock.certRef !== null"
                  class="mono"
                >
                  {{ currentBlock.certRef }}
                </span>
                <span v-else class="muted">{{ t('无引用') }}</span>
              </n-descriptions-item>
              <n-descriptions-item :label="t('托管证书')">
                <template
                  v-if="
                    currentBlock !== null &&
                    currentBlock.certId !== undefined &&
                    currentBlock.certStatus !== undefined
                  "
                >
                  #{{ currentBlock.certId }} ·
                  <n-tag
                    :type="dictItem(CERT_STATUS, currentBlock.certStatus).tag"
                    size="small"
                    :bordered="false"
                  >
                    {{ dictItem(CERT_STATUS, currentBlock.certStatus).label }}
                  </n-tag>
                </template>
                <span
                  v-else-if="currentBlock !== null && currentBlock.certRef !== null"
                  class="muted"
                >
                  {{ t('未托管') }}
                </span>
                <span v-else class="muted">—</span>
              </n-descriptions-item>
            </n-descriptions>
            <n-alert
              v-if="currentBlock !== null && currentBlock.certRef !== null && currentBlock.certId === undefined"
              type="warning"
              :show-icon="true"
              class="card-alert"
            >
              {{ t('该引用未纳入面板管理，可在证书页识别后部署。') }}
            </n-alert>
          </n-card>

          <!-- Card 4：安全响应头（v3.6 逐项自定义 D-33；仅 nginx；readonly 只读呈现无控件无保存） -->
          <n-card size="small" :title="t('安全响应头')">
            <div v-if="!isNginx" class="muted">
              {{ t('当前 Web 服务器不支持安全响应头设置') }}
            </div>
            <template v-else>
              <n-alert v-if="shNotHttps" type="warning" :show-icon="true" class="card-alert">
                {{ t('该站点未启用 HTTPS，无法开启 HSTS') }}
              </n-alert>
              <n-alert v-if="shGeneralError !== ''" type="error" :show-icon="true" class="card-alert">
                {{ shGeneralError }}
              </n-alert>
              <!-- admin：四项逐项编辑（固定顺序） -->
              <div v-if="authStore.isAdmin" class="sh-rows">
                <div v-for="row in shRows" :key="row.name" class="sh-item">
                  <div class="sh-item-head">
                    <div class="sh-name">
                      <span class="sh-cn">{{ securityHeaderLabel(row.name) }}</span>
                      <span class="sh-en">{{ row.name }}</span>
                    </div>
                    <div class="sh-controls">
                      <n-tag v-if="row.manual" size="small" :bordered="false">
                        {{ t('手工配置（保留）') }}
                      </n-tag>
                      <n-tag v-else-if="row.managed" size="small" :bordered="false" type="info">
                        {{ t('面板管理') }}
                      </n-tag>
                      <n-tooltip
                        v-if="row.name === 'Strict-Transport-Security' && !httpsEnabled"
                        placement="top"
                      >
                        <template #trigger>
                          <n-switch
                            size="small"
                            :value="row.enabled"
                            :disabled="row.manual || !httpsEnabled"
                            @update:value="(v: boolean) => onShToggle(row, v)"
                          />
                        </template>
                        {{ t('该站点未启用 HTTPS，无法开启 HSTS') }}
                      </n-tooltip>
                      <n-switch
                        v-else
                        size="small"
                        :value="row.enabled"
                        :disabled="row.manual"
                        @update:value="(v: boolean) => onShToggle(row, v)"
                      />
                    </div>
                  </div>
                  <div class="sh-value">
                    <n-input
                      v-if="securityHeaderControl(row.name) === 'text'"
                      v-model:value="row.value"
                      size="small"
                      :disabled="row.manual"
                    />
                    <n-select
                      v-else
                      v-model:value="row.value"
                      size="small"
                      :disabled="row.manual"
                      :options="shSelectOptions(row.name)"
                    />
                    <div v-if="row.manual" class="sh-manual-hint">
                      {{ t('检测到手工编写的同名响应头，面板不会修改或移除它') }}
                    </div>
                    <div v-if="shErrors[row.name] !== undefined" class="sh-error">
                      {{ shErrors[row.name] }}
                    </div>
                  </div>
                </div>
                <div class="sh-hint">
                  {{
                    t('保存后将为该站点写入所选的安全响应头并重载 nginx。仅支持这 4 项；若某路径规则（location）内自行声明了 add_header，该路径的响应不继承站点级响应头。')
                  }}
                </div>
                <div class="sh-actions">
                  <n-button size="small" type="primary" :loading="shToggling" @click="onSecurityHeaders">
                    {{ t('保存安全响应头') }}
                  </n-button>
                </div>
              </div>
              <!-- readonly：逐项只读呈现 -->
              <div v-else class="sh-rows">
                <div v-for="row in shReadonlyRows" :key="row.name" class="sh-item">
                  <div class="sh-item-head">
                    <div class="sh-name">
                      <span class="sh-cn">{{ securityHeaderLabel(row.name) }}</span>
                      <span class="sh-en">{{ row.name }}</span>
                    </div>
                    <div class="sh-controls">
                      <n-tag
                        size="small"
                        :bordered="false"
                        :type="row.enabled ? 'success' : 'default'"
                      >
                        {{ row.enabled ? t('已启用') : t('未启用') }}
                      </n-tag>
                      <n-tag
                        v-if="row.managed === false && row.value !== null && row.value !== ''"
                        size="small"
                        :bordered="false"
                      >
                        {{ t('手工配置') }}
                      </n-tag>
                    </div>
                  </div>
                  <div class="sh-value">
                    <span class="mono">{{ row.value !== null && row.value !== '' ? row.value : '—' }}</span>
                  </div>
                </div>
                <div class="sh-hint">
                  {{
                    t('保存后将为该站点写入所选的安全响应头并重载 nginx。仅支持这 4 项；若某路径规则（location）内自行声明了 add_header，该路径的响应不继承站点级响应头。')
                  }}
                </div>
              </div>
            </template>
          </n-card>

          <!-- Card 5：TLS 与 OCSP（v3.6 D-34；仅 nginx 且已启用 HTTPS 可编辑） -->
          <n-card size="small" :title="t('TLS 与 OCSP')">
            <div v-if="!isNginx" class="muted">
              {{ t('当前 Web 服务器不支持 TLS 与 OCSP 设置') }}
            </div>
            <template v-else-if="tlsRaw === null">
              <n-alert type="info" :show-icon="true">
                {{
                  t(
                    '该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订；请先在证书页部署证书并启用 443 ssl 监听'
                  )
                }}
              </n-alert>
            </template>
            <template v-else>
              <n-alert v-if="tlsNoHttps" type="warning" :show-icon="true" class="card-alert">
                {{ t('该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订') }}
              </n-alert>
              <n-alert v-if="tlsGeneralError !== ''" type="error" :show-icon="true" class="card-alert">
                {{ tlsGeneralError }}
              </n-alert>
              <!-- admin 可编辑 -->
              <template v-if="authStore.isAdmin && tlsForm !== null">
                <div class="tls-block">
                  <div class="tls-label">{{ t('TLS 版本') }}</div>
                  <div class="tls-checks">
                    <n-checkbox
                      v-for="p in TLS_PROTOCOL_ORDER"
                      :key="p"
                      :checked="protocolChecked(p)"
                      :disabled="tlsSaving"
                      @update:checked="(v: boolean) => onProtocolToggle(p, v)"
                    >
                      {{ dictItem(TLS_PROTOCOL, p).label }}
                    </n-checkbox>
                  </div>
                  <div class="tls-hint">{{ tlsProtocolsSourceHint(tlsRaw.protocolsSource) }}</div>
                  <div v-if="tlsErrors.protocols !== null" class="sh-error">
                    {{ tlsErrors.protocols }}
                  </div>
                  <div v-else-if="tlsForm.protocols.length === 0" class="sh-error">
                    {{ t('至少保留一个 TLS 版本') }}
                  </div>
                </div>
                <div class="tls-block">
                  <div class="tls-label">{{ t('加密套件') }}</div>
                  <n-select
                    :value="tlsForm.cipherPreset"
                    size="small"
                    :options="tlsCipherOptions"
                    :disabled="tlsSaving"
                    @update:value="(v: TlsCipherPreset | 'config') => onCipherPresetChange(v)"
                  />
                  <div v-if="tlsForm.cipherPreset === 'config'" class="tls-hint mono">
                    {{ tlsRaw.cipherString ?? '—' }}
                  </div>
                  <template v-if="tlsForm.cipherPreset === 'custom'">
                    <n-input
                      v-model:value="tlsForm.cipherString"
                      size="small"
                      class="tls-cipher-input"
                      placeholder="ECDHE-ECDSA-AES128-GCM-SHA256:..."
                      :disabled="tlsSaving"
                    />
                    <div v-if="tlsErrors.cipherString !== null" class="sh-error">
                      {{ tlsErrors.cipherString }}
                    </div>
                  </template>
                  <div v-else class="tls-hint">{{ cipherPresetHint(tlsForm.cipherPreset) }}</div>
                </div>
                <div class="tls-block">
                  <div class="tls-label">{{ t('OCSP 装订') }}</div>
                  <div class="sh-controls">
                    <n-switch
                      :value="tlsForm.ocspStapling"
                      size="small"
                      :disabled="tlsSaving"
                      @update:value="(v: boolean) => onOcspToggle(v)"
                    />
                    <span class="tls-hint">{{ ocspSummaryText }}</span>
                  </div>
                  <n-alert v-if="ocspError !== ''" type="error" :show-icon="true" class="card-alert">
                    {{ ocspError }}
                  </n-alert>
                  <div class="sh-hint">
                    {{
                      t(
                        '开启后 nginx 会向证书颁发机构获取吊销状态并随握手装订返回；需要已部署证书（完整证书链）且服务器可解析 DNS（已有 resolver 指令，或从 /etc/resolv.conf 读取可用 DNS 服务器）。关闭只会移除 OCSP 装订的两条指令，保留手工配置的受信任证书与 resolver。'
                      )
                    }}
                  </div>
                </div>
                <div class="sh-actions">
                  <n-button
                    size="small"
                    type="primary"
                    :loading="tlsSaving"
                    :disabled="tlsSaveDisabled"
                    @click="onSaveTls"
                  >
                    {{ t('保存 TLS 与 OCSP 设置') }}
                  </n-button>
                </div>
              </template>
              <!-- readonly 只读呈现（无控件无保存） -->
              <template v-else>
                <n-descriptions :column="1" label-placement="left" bordered size="small">
                  <n-descriptions-item :label="t('TLS 版本')">
                    {{ readonlyTlsProtocolsText }}
                    <span class="tls-hint"> · {{ tlsProtocolsSourceHint(tlsRaw.protocolsSource) }}</span>
                  </n-descriptions-item>
                  <n-descriptions-item :label="t('加密套件')">
                    {{ readonlyCipherText }}
                  </n-descriptions-item>
                  <n-descriptions-item :label="t('OCSP 装订')">
                    {{ ocspSummaryText }}
                  </n-descriptions-item>
                </n-descriptions>
                <div class="sh-hint">
                  {{
                    t(
                      '开启后 nginx 会向证书颁发机构获取吊销状态并随握手装订返回；需要已部署证书（完整证书链）且服务器可解析 DNS（已有 resolver 指令，或从 /etc/resolv.conf 读取可用 DNS 服务器）。关闭只会移除 OCSP 装订的两条指令，保留手工配置的受信任证书与 resolver。'
                    )
                  }}
                </div>
              </template>
            </template>
          </n-card>

          <!-- v1.7 Card：PHP 版本（v3.5 4.5.1；非 PHP-FPM 站点整 Card 不渲染） -->
          <n-card v-if="phpCardVisible" size="small" :title="t('PHP 版本')">
            <div class="php-current">
              <span v-if="phpCurrentText !== ''" class="mono">{{ phpCurrentText }}</span>
              <span v-else class="muted">{{ t('—（无法推导）') }}</span>
              <span v-if="phpCurrentText !== ''" class="php-hint">{{ t('由站点的 fastcgi_pass 推导') }}</span>
            </div>
            <div v-if="detail.phpInconsistent" class="php-tags">
              <n-tag type="warning" size="small" :bordered="false">
                {{ t('多处指向不一致') }}
              </n-tag>
              <span class="php-hint">{{ t('请到源码编辑统一，或直接选择目标版本重新切换') }}</span>
            </div>
            <div v-if="detail.phpCustom" class="php-tags">
              <n-tag size="small" :bordered="false">{{ t('自定义') }}</n-tag>
              <span class="php-hint">{{ t('当前 fastcgi_pass 不是面板约定的形态，不提供一键切换') }}</span>
            </div>
            <template v-if="phpSwitchAvailable">
              <div class="php-switch-row">
                <n-select
                  v-model:value="selectedTargetKey"
                  size="small"
                  class="php-switch-select"
                  :options="phpPoolOptions"
                  :loading="poolsLoading"
                  :disabled="phpSwitching || !poolVersionSourceAvailable"
                  :placeholder="t('目标 PHP 版本 · pool')"
                />
                <n-popconfirm @positive-click="onPhpSwitch">
                  <template #trigger>
                    <n-button
                      size="small"
                      type="primary"
                      :loading="phpSwitching"
                      :disabled="selectedTargetKey === null || phpSwitching || !poolVersionSourceAvailable"
                    >
                      {{ t('切换 PHP 版本') }}
                    </n-button>
                  </template>
                  {{ phpSwitchConfirmText }}
                </n-popconfirm>
              </div>
              <n-alert
                v-if="!poolVersionSourceAvailable"
                type="warning"
                :show-icon="true"
                class="card-alert"
              >
                {{ t('PHP 版本清单读取失败，请稍后刷新重试') }}
              </n-alert>
              <n-alert
                v-else-if="poolOptionsError !== ''"
                type="error"
                :show-icon="true"
                class="card-alert"
              >
                {{ poolOptionsError }}
                <n-button size="tiny" @click="loadPoolOptions">{{ t('重试') }}</n-button>
              </n-alert>
            </template>
          </n-card>

          <!-- Card 6：location 清单（只读；v3.6 仅 nginx 站点渲染） -->
          <n-card v-if="isNginx" size="small" :title="t('location 清单')">
            <n-data-table
              v-if="detail.locations.length > 0"
              :columns="locationColumns"
              :data="detail.locations"
              size="small"
              :bordered="false"
            />
            <span v-else class="muted">{{ t('—（无 location 块）') }}</span>
          </n-card>

          <!-- Card 7：Raw 块（只读原文；R-07 写回原样保留；v3.6 仅 nginx 站点渲染） -->
          <n-card v-if="isNginx" size="small" :title="t('Raw 未识别指令块')">
            <template #header-extra>
              <n-button v-if="authStore.isAdmin" size="tiny" @click="goSource">{{ t('源码编辑') }}</n-button>
            </template>
            <template v-if="detail.rawBlocks.length > 0">
              <div class="raw-hint">{{ t('以下指令块在保存时按原文本原样保留。') }}</div>
              <div v-for="block in detail.rawBlocks" :key="block.line" class="raw-block">
                <span class="raw-line-no">L{{ block.line }}</span>
                <pre class="raw-text">{{ block.text }}</pre>
              </div>
            </template>
            <span v-else class="muted">{{ t('—（无未识别指令块）') }}</span>
          </n-card>

          <!-- Card 8：日志（两角色可看；行数选择 + 刷新；v3.6 Apache/Caddy 灰态） -->
          <n-card size="small" :title="t('日志')">
            <div v-if="!isNginx" class="muted">{{ t('当前 Web 服务器不支持查看日志') }}</div>
            <template v-else>
            <!-- 滚动定位锚点（operList「日志」便捷入口；零高度不影响布局） -->
            <span ref="logAnchorRef" class="log-anchor"></span>
            <div class="log-controls">
              <n-tabs v-model:value="logType" type="segment" size="small" @update:value="onLogTypeChange">
                <n-tab name="access">{{ t('访问日志') }}</n-tab>
                <n-tab name="error">{{ t('错误日志') }}</n-tab>
              </n-tabs>
              <div class="log-actions">
                <n-select
                  v-model:value="logLinesCount"
                  size="small"
                  class="log-lines"
                  :options="logLineOptions"
                  @update:value="onLogLinesChange"
                />
                <n-button size="small" :loading="logLoading" @click="loadLog()">{{ t('刷新') }}</n-button>
              </div>
            </div>
            <n-alert v-if="logData !== null && logData.truncated" type="info" :show-icon="true" class="card-alert">
              {{ t('日志较长，仅展示最近 {n} 行。', { n: logLinesCount }) }}
            </n-alert>
            <n-empty
              v-if="logMissing"
              :description="t('日志文件不存在或不可读（该站点未配置日志路径，且 nginx 默认路径不可用）')"
              class="state-block small"
            />
            <n-spin v-else-if="logLoading && logData === null" class="state-block small" />
            <div v-else-if="logData !== null" class="log-list">
              <div v-for="(line, i) in logData.lines" :key="i" class="log-line">
                <span v-if="line.ts !== undefined" class="log-ts">{{ line.ts }}</span>
                <span class="log-text">{{ line.text }}</span>
              </div>
              <div v-if="logData.lines.length === 0" class="muted log-empty">{{ t('（空日志）') }}</div>
            </div>
            <div v-if="logData !== null && logData.logPath !== ''" class="log-path mono">
              {{ t('路径：{path}', { path: logData.logPath }) }}
            </div>
            </template>
          </n-card>
        </template>
      </div>

      <rollback-diff-modal :data="rollback" @close="rollback = null" />
      <!-- 底部终点动作区（v1.4；admin only、按来源一项；仅打开宿主弹窗，不自带执行） -->
      <template #footer>
        <div v-if="authStore.isAdmin && detail !== null" class="drawer-footer">
          <n-button v-if="detail.origin === 'panel'" type="error" ghost size="small" @click="emitRemove">
            {{ t('删除站点') }}
          </n-button>
          <n-button v-else size="small" @click="emitRemove">{{ t('移出管理') }}</n-button>
        </div>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.drawer-header {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-width: 0;
}
.drawer-header__title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cards {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.block-picker {
  border: 1px solid var(--dg-line);
  border-radius: 4px;
  padding: 8px 10px;
}
.block-picker__head {
  font-size: 12px;
  opacity: 0.6;
  margin-bottom: 6px;
}
.block-picker__row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  padding: 6px 8px;
  border-radius: 4px;
  cursor: pointer;
}
.block-picker__row:hover {
  background-color: var(--dg-surface-3);
}
.block-picker__row--current {
  background-color: color-mix(in srgb, var(--dg-primary) 12%, transparent);
}
.block-picker__row--busy {
  cursor: not-allowed;
  opacity: 0.6;
}
.block-picker__index {
  min-width: 44px;
  opacity: 0.75;
}
.block-picker__listen {
  opacity: 0.85;
}
.block-picker__cert {
  font-size: 12px;
  opacity: 0.7;
  word-break: break-all;
}
.muted {
  opacity: 0.55;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
.card-alert {
  margin-top: 10px;
}
.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
.raw-hint {
  font-size: 12px;
  opacity: 0.6;
  margin-bottom: 8px;
}
.raw-block {
  display: flex;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 4px;
  background-color: var(--dg-surface-2);
  margin-bottom: 6px;
}
.raw-line-no {
  font-size: 11px;
  opacity: 0.5;
  min-width: 36px;
  text-align: right;
}
.raw-text {
  margin: 0;
  font-family: var(--dg-font-mono);
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
}
.log-controls {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 10px;
}
.log-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
.log-lines {
  width: 100px;
}
.log-list {
  max-height: 320px;
  overflow: auto;
  border-radius: 4px;
  background-color: var(--dg-surface-2);
  padding: 8px 10px;
}
.log-line {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.7;
  word-break: break-all;
}
.log-ts {
  opacity: 0.55;
  margin-right: 8px;
}
.log-empty {
  padding: 8px 0;
}
.log-path {
  font-size: 11px;
  opacity: 0.55;
  margin-top: 8px;
}
.state-block {
  padding: 48px 0;
}
.log-anchor {
  display: block;
  height: 0;
}
.state-block.small {
  padding: 24px 0;
}
.sh-row {
  display: flex;
  align-items: center;
  gap: 12px;
}
.sh-rows {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sh-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px;
  border: 1px solid var(--dg-line);
  border-radius: 4px;
}
.sh-item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.sh-name {
  display: inline-flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
  flex-wrap: wrap;
}
.sh-cn {
  font-size: 13px;
  font-weight: 500;
}
.sh-en {
  font-size: 11px;
  opacity: 0.55;
  font-family: var(--dg-font-mono);
}
.sh-controls {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.sh-value {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.sh-manual-hint {
  font-size: 12px;
  opacity: 0.65;
}
.sh-error {
  font-size: 12px;
  color: var(--dg-stop);
}
.sh-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
.tls-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 12px;
}
.tls-label {
  font-size: 13px;
  font-weight: 500;
}
.tls-checks {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
}
.tls-hint {
  font-size: 12px;
  opacity: 0.65;
  line-height: 1.6;
}
.tls-cipher-input {
  margin-top: 4px;
}
.php-current {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 8px;
}
.php-hint {
  font-size: 12px;
  opacity: 0.6;
}
.php-tags {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}
.php-switch-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 12px;
}
.php-switch-select {
  flex: 1;
  min-width: 0;
}
.sh-hint {
  margin-top: 8px;
  font-size: 12px;
  line-height: 1.7;
  opacity: 0.6;
}
.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
