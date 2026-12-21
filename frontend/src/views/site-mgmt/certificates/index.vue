<script setup lang="ts">
/**
 * 证书管理列表页（PageSpec 4.2，config；路由 /certificates；admin+readonly 同路由按角色渲染子集）。
 * 查询条件仅 API 真实参数（source/status）；主域名 link → 行内只读详情 Modal（数据源=行数据，
 * api 无证书详情接口——不虚构请求）；expiring_soon 行整行橙色浅底；renew_failed 行状态附
 * lastError NTooltip（FR-24 排障呈现，readonly 保留）。
 * operList（admin）：安装到面板 / 从面板解除（v1.6 面板证书生命周期——跨模块调 panel-core
 * cert/deploy·cert/detach，面板解除不走按站点寻址的「解除部署」，CERT_006 面板场景订正）/
 * 部署/解除部署/更新证书/替换证书文件/删除（NPopconfirm 强确认，文案区分来源 I-04/⚠️A16）；
 * CERT_005 → NModal 引用站点清单 +「去解除部署」引导。
 * 页面顶部「面板访问证书」卡（PanelCertCard）为 v1.6 新增，数据源跨模块消费 panel-core 只读接口。
 */
import { computed, h, onMounted, onUnmounted, ref } from 'vue'
import { useDialog, useMessage } from 'naive-ui'
import { NButton, NModal, NPopconfirm, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import type { VNode } from 'vue'
import { certDelete, certExport, certRenew } from '@/api/site'
import { certDetach, certDeployToPanel } from '@/api/panel'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useCertsStore, useSitesStore } from '@/stores/site'
import { usePanelStore } from '@/stores/panel'
import { ACME_CHALLENGE, CERT_SOURCE, CERT_STATUS, WEB_SERVER, dictItem } from '@/types/enums'
import type { CertSource, CertStatus } from '@/types/enums'
import { certExportErrorText } from '../webServerMeta'
import {
  PANEL_CERT_DETACH_TOAST,
  PANEL_CERT_DEPLOY_DENIED_TEXT_MISMATCH,
  PANEL_CERT_DEPLOY_DENIED_TEXT_UNUSABLE,
  PANEL_CERT_INSTALL_TOAST,
  PANEL_INSTALL_ROW_CONFIRM_TEXT,
  certCoversDomain,
  panelInstallRowState
} from '@/types/panel'
import type { CertItem, SiteRollbackData } from '@/types/site'
import { fieldOfString, isCertSitesData, isSiteRollbackData, normalizeWebServer } from '@/types/site'
import { formatDateTime, formatTime } from '@/utils/format'
import { t } from '@/i18n'
import { siteActionError } from '../errors'
import RollbackDiffModal from '../components/RollbackDiffModal.vue'
import CertDeployModal from './components/CertDeployModal.vue'
import CertDetailModal from './components/CertDetailModal.vue'
import CertReplaceModal from './components/CertReplaceModal.vue'
import CertRequestModal from './components/CertRequestModal.vue'
import CertUndeployModal from './components/CertUndeployModal.vue'
import DnsCredentialsModal from './components/DnsCredentialsModal.vue'
import PanelCertCard from './components/PanelCertCard.vue'

const authStore = useAuthStore()
const certsStore = useCertsStore()
const sitesStore = useSitesStore()
const panelStore = usePanelStore()
const message = useMessage()
const dialog = useDialog()

/** ---- 查询条件（api cert/list 真实参数 source/status） ---- */

const sourceOptions = computed<SelectOption[]>(() =>
  (Object.keys(CERT_SOURCE) as CertSource[]).map((v) => ({
    label: CERT_SOURCE[v].label,
    value: v
  }))
)
const statusOptions = computed<SelectOption[]>(() =>
  (Object.keys(CERT_STATUS) as CertStatus[]).map((v) => ({
    label: CERT_STATUS[v].label,
    value: v
  }))
)

const sourceFilter = computed<CertSource | null>({
  get: () => certsStore.sourceFilter,
  set: (v) => certsStore.setSourceFilter(v)
})
const statusFilter = computed<CertStatus | null>({
  get: () => certsStore.statusFilter,
  set: (v) => certsStore.setStatusFilter(v)
})

/** ---- 行内只读详情 Modal（数据源=行数据） ---- */

const detailCert = ref<CertItem | null>(null)

/** ---- 申请 / 部署 / 解除部署弹窗 ---- */

const requestShow = ref(false)
const deployCert = ref<CertItem | null>(null)
const deployShow = ref(false)
const undeployCert = ref<CertItem | null>(null)
const undeployShow = ref(false)
/** v1.2：替换证书文件（imported 行）与 DNS 凭证管理（admin 专属） */
const replaceCert = ref<CertItem | null>(null)
const replaceShow = ref(false)
const credentialsShow = ref(false)

function openDeploy(cert: CertItem): void {
  deployCert.value = cert
  deployShow.value = true
}

function openUndeploy(cert: CertItem): void {
  undeployCert.value = cert
  undeployShow.value = true
}

/** v1.2：打开替换证书文件弹窗（imported 行） */
function openReplace(cert: CertItem): void {
  replaceCert.value = cert
  replaceShow.value = true
}

/** CERT_005 引用清单 Modal（不可强制删除）+「去解除部署」引导 */
const referencedCert = ref<CertItem | null>(null)

function onWriteDone(): void {
  void certsStore.loadList()
  void sitesStore.loadList() // 站点列表证书状态列联动（D-11 实时推导）
}

/** ---- v1.6 面板证书生命周期：面板安装关系变化后的刷新（证书清单 + 「面板访问证书」卡数据源） ---- */

function onPanelWriteDone(): void {
  void certsStore.loadList()
  void panelStore.loadCertStatus()
  void panelStore.loadConfig()
}

/** 面板当前绑定域名（certStatus.bindDomain——行操作「安装到面板」禁用规则的判据） */
const panelBindDomain = computed(() => panelStore.certStatusData?.bindDomain ?? null)

/** 「安装到面板」（panelCertDeploy）：确认框（panelCertDeploy 只弹确认，确认后一个写请求） */
const panelInstallingId = ref<number | null>(null)

async function onInstallToPanel(row: CertItem): Promise<void> {
  if (panelInstallingId.value !== null) return
  panelInstallingId.value = row.id
  try {
    await certDeployToPanel({ certId: row.id })
    message.success(t(PANEL_CERT_INSTALL_TOAST))
    onPanelWriteDone()
  } catch (e) {
    if (e instanceof ApiError && e.is('CERT_001')) {
      message.error(t('证书不存在，请刷新后重试'))
      onPanelWriteDone()
      return
    }
    if (e instanceof ApiError && e.is('PANEL_015')) {
      // 固定两态单句按发起行判态（Gate 1 W-07：不依赖 data 两值非空）
      message.error(
        t(
          certCoversDomain(row.domains, panelBindDomain.value)
            ? PANEL_CERT_DEPLOY_DENIED_TEXT_UNUSABLE
            : PANEL_CERT_DEPLOY_DENIED_TEXT_MISMATCH
        )
      )
      return
    }
    handleRowError(e)
  } finally {
    panelInstallingId.value = null
  }
}

/** 「从面板解除」（panelCertDetach）：仅 installedOnPanel 行渲染；不走按站点寻址的「解除部署」 */
const panelDetachingId = ref<number | null>(null)

async function onDetachFromPanel(row: CertItem): Promise<void> {
  if (panelDetachingId.value !== null) return
  panelDetachingId.value = row.id
  try {
    await certDetach()
    message.success(t(PANEL_CERT_DETACH_TOAST))
    onPanelWriteDone()
  } catch (e) {
    handleRowError(e)
  } finally {
    panelDetachingId.value = null
  }
}

/** CERT_003 查看已有证书引导（api 无证书详情接口——清单行数据源，不虚构请求）。
 *  未命中当前筛选结果时清除筛选重拉全量清单后再呈现（如实兑现「已清除筛选」文案）。 */
async function onViewCert(certId: number): Promise<void> {
  let cert = certsStore.items.find((c) => c.id === certId) ?? null
  if (cert === null) {
    certsStore.sourceFilter = null
    certsStore.statusFilter = null
    await certsStore.loadList()
    cert = certsStore.items.find((c) => c.id === certId) ?? null
    if (cert !== null) message.info(t('已有证书不在当前筛选结果中，已清除筛选'))
    else message.warning(t('未在证书清单中找到该证书（可能已被删除）'))
  }
  if (cert !== null) detailCert.value = cert
}

/** ---- 更新证书（v1.2 D-18：certRenew——acme 行 valid/expiring_soon/renew_failed；取代原「续期重试」按钮（certRetryRenewal Action 保留兼容不再渲染）；失败分流：valid 行失败提示「原证书仍有效」） ---- */

const renewingId = ref<number | null>(null)

async function onRenew(row: CertItem): Promise<void> {
  renewingId.value = row.id
  const loadingMsg = message.loading(t('正在向 ACME 服务申请，最长约 2 分钟…'), { duration: 0 })
  try {
    await certRenew(row.id)
    message.success(t('证书已更新并重新部署'))
    onWriteDone()
  } catch (e) {
    if (e instanceof ApiError && e.is('CERT_004')) {
      const reason = fieldOfString(e.data, 'reason') ?? t('（服务端未返回原因）')
      const wasValid = row.status === 'valid'
      dialog.error({
        title: t('更新失败'),
        content: wasValid
          ? t('{reason}\n（原证书仍有效，面板已记录失败原因）', { reason })
          : t('{reason}\n（证书保持「续期失败」状态，可修正后重试）', { reason })
      })
      onWriteDone() // 刷新 lastError（FR-24）
      return
    }
    handleRowError(e)
  } finally {
    loadingMsg.destroy()
    renewingId.value = null
  }
}

/** ---- v3.6 导出证书（certExport；非 pending 行 admin；ZIP 含私钥，NPopconfirm 提醒） ---- */

async function onExportCert(row: CertItem): Promise<void> {
  if (certsStore.exportingId !== null) return
  certsStore.setExportingId(row.id)
  try {
    await certExport(row.id, row.primaryDomain)
    message.success(t('已导出证书包（含私钥，请妥善保管）'))
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('CERT_011')) {
        message.error(certExportErrorText(e.data))
        return
      }
      if (e.is('CERT_001')) {
        message.warning(t('证书不存在，请刷新后重试'))
        onWriteDone()
        return
      }
    }
    handleRowError(e)
  } finally {
    certsStore.setExportingId(null)
  }
}

/** ---- 删除（NPopconfirm 强确认，文案区分来源；CERT_005 → 引用清单 Modal） ---- */

async function onDelete(row: CertItem): Promise<void> {
  try {
    await certDelete(row.id)
    message.success(
      row.source === 'acme' ? t('证书与托管文件已删除') : t('已解除面板管理（源站证书文件未动）')
    )
    onWriteDone()
  } catch (e) {
    if (e instanceof ApiError && e.is('CERT_005')) {
      if (isCertSitesData(e.data)) {
        const merged: CertItem = { ...row, referencedSites: e.data.sites }
        referencedCert.value = merged
        return
      }
    }
    handleRowError(e)
  }
}

/** 行级写动作错误兜底（SITE_003 回滚弹窗 / SITE_004 output 弹窗共用） */
const rollback = ref<SiteRollbackData | null>(null)

function handleRowError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('SITE_003')) {
    if (isSiteRollbackData(e.data)) {
      rollback.value = e.data
      return
    }
  }
  const info = siteActionError(e)
  if (info === null) return
  if (info.output !== undefined) dialog.error({ title: info.text, content: info.output })
  else message.error(info.text)
}

/** ---- 表格列（4.2 列顺序；readonly 无操作列） ---- */

const columns = computed<DataTableColumns<CertItem>>(() => {
  const base: DataTableColumns<CertItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('主域名'),
      key: 'primaryDomain',
      width: 180,
      fixed: 'left',
      render: (row) => {
        const link = h(
          NButton,
          { text: true, type: 'primary', onClick: () => (detailCert.value = row) },
          { default: () => row.primaryDomain }
        )
        // v1.6：installedOnPanel=true → blue NTag「已安装到面板」（指纹比对，两角色可见）
        if (row.installedOnPanel) {
          return h(NTooltip, null, {
            trigger: () =>
              h('span', { class: 'domain-tags' }, [
                link,
                h(
                  NTag,
                  { size: 'small', type: 'info', bordered: false },
                  { default: () => t('已安装到面板') }
                )
              ]),
            default: () => t('这张证书当前正被面板 HTTPS 使用')
          })
        }
        return link
      }
    },
    {
      title: t('域名'),
      key: 'domains',
      width: 160,
      render: (row): VNode => {
        const first = row.domains[0] ?? '—'
        const rest = row.domains.length - 1
        const full = row.domains.join(', ')
        const tags: VNode[] = [
          h(NTag, { size: 'small', bordered: false }, { default: () => first })
        ]
        if (rest > 0) {
          tags.push(
            h(NTag, { size: 'small', bordered: false, type: 'info' }, { default: () => `+${rest}` })
          )
        }
        return h(NTooltip, null, { trigger: () => h('span', { class: 'domain-tags' }, tags), default: () => full })
      }
    },
    { title: t('签发者'), key: 'issuer', width: 140, render: (row) => (row.issuer !== '' ? row.issuer : '—') },
    {
      title: t('来源'),
      key: 'source',
      width: 90,
      render: (row) =>
        h(
          NTag,
          { type: dictItem(CERT_SOURCE, row.source).tag, size: 'small', bordered: false },
          { default: () => dictItem(CERT_SOURCE, row.source).label }
        )
    },
    {
      title: t('挑战方式'),
      key: 'challenge',
      width: 110,
      render: (row) => (row.challenge != null ? dictItem(ACME_CHALLENGE, row.challenge).label : '—')
    },
    {
      title: t('状态'),
      key: 'status',
      width: 120,
      render: (row) => {
        const dict = dictItem(CERT_STATUS, row.status)
        const tag = h(
          NTag,
          { type: dict.tag, size: 'small', bordered: false },
          { default: () => dict.label }
        )
        // renew_failed 行附 lastError NTooltip（FR-24 排障呈现）
        if (row.status === 'renew_failed' && row.lastError != null && row.lastError !== '') {
          return h(NTooltip, null, { trigger: () => tag, default: () => row.lastError ?? '' })
        }
        return tag
      }
    },
    { title: t('有效期至'), key: 'notAfter', width: 180, render: (row) => formatDateTime(row.notAfter ?? null) },
    {
      title: t('引用站点'),
      key: 'referencedSites',
      width: 120,
      render: (row) => {
        if (row.referencedSites.length === 0) return '—'
        const full = row.referencedSites
          .map((s) => {
            const backend = dictItem(WEB_SERVER, normalizeWebServer(s.webServer)).label
            return t('{sites}（{siteId} · {backend}）', {
              sites: s.serverNames.join(', '),
              siteId: s.siteId,
              backend
            })
          })
          .join('\n')
        return h(NTooltip, null, {
          trigger: () => h('span', null, t('{n} 站', { n: row.referencedSites.length })),
          default: () => h('span', { class: 'ref-list' }, full)
        })
      }
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 380,
      fixed: 'right',
      render: (row) => {
        const buttons: VNode[] = []
        // v1.6「安装到面板」（panelCertDeploy）：valid/expiring_soon 行渲染；禁用规则与
        // 「安装已有证书」弹窗同款（panelInstallRowState，服务端校验为权威）；确认类按钮
        // 不自带执行——点按钮只弹确认框，确认后发一个写请求
        if (row.status === 'valid' || row.status === 'expiring_soon') {
          const state = panelInstallRowState(row, panelBindDomain.value)
          const installBtn = h(
            NButton,
            {
              size: 'small',
              type: 'primary',
              ghost: true,
              disabled: state.disabled || panelInstallingId.value !== null,
              loading: panelInstallingId.value === row.id
            },
            { default: () => t('安装到面板') }
          )
          const installTrigger =
            state.tooltip !== null
              ? h(NTooltip, null, {
                  trigger: () => h('span', { class: 'btn-holder' }, [installBtn]),
                  default: () => state.tooltip
                })
              : installBtn
          buttons.push(
            h(
              NPopconfirm,
              { onPositiveClick: () => void onInstallToPanel(row) },
              { trigger: () => installTrigger, default: () => t(PANEL_INSTALL_ROW_CONFIRM_TEXT) }
            )
          )
        }
        // v1.6「从面板解除」（panelCertDetach）：仅 installedOnPanel 行；面板解除不走「解除部署」
        if (row.installedOnPanel) {
          buttons.push(
            h(
              NPopconfirm,
              { onPositiveClick: () => void onDetachFromPanel(row) },
              {
                trigger: () =>
                  h(
                    NButton,
                    {
                      size: 'small',
                      type: 'warning',
                      ghost: true,
                      loading: panelDetachingId.value === row.id,
                      disabled: panelInstallingId.value !== null
                    },
                    { default: () => t('从面板解除') }
                  ),
                default: () =>
                  t(
                  '解除后面板 HTTPS 将关闭（不换用自签证书）；这条证书记录与文件都不受影响。重启面板服务前，面板仍按启动时的方式提供服务'
                )
              }
            )
          )
        }
        buttons.push(
          h(NButton, { size: 'small', type: 'primary', ghost: true, onClick: () => openDeploy(row) }, { default: () => t('部署') })
        )
        buttons.push(
          h(
            NButton,
            {
              size: 'small',
              disabled: row.referencedSites.length === 0,
              onClick: () => openUndeploy(row)
            },
            { default: () => t('解除部署') }
          )
        )
        // v1.2「更新证书」（acme 行、非 pending/expired；renew_failed 行同按钮承载——D-18）
        if (row.source === 'acme' && row.status !== 'pending' && row.status !== 'expired') {
          const confirmText =
            row.status === 'renew_failed'
              ? t('上次失败原因：{reason}。将重新发起 ACME 续期（同步等待 ≤2 分钟）。', {
                  reason:
                    row.lastError != null && row.lastError !== ''
                      ? row.lastError
                      : t('（无记录）')
                })
              : t('立即向 ACME 续期并替换部署，约 1~2 分钟（DNS-01 自动管理 TXT 记录）。')
          buttons.push(
            h(
              NPopconfirm,
              { onPositiveClick: () => void onRenew(row) },
              {
                trigger: () =>
                  h(
                    NButton,
                    { size: 'small', type: 'warning', ghost: true, loading: renewingId.value === row.id },
                    { default: () => t('更新证书') }
                  ),
                default: () => confirmText
              }
            )
          )
        }
        // v1.2「替换证书文件」（imported 行；D-18）。Tooltip 说明为何导入证书
        // 无续签按钮 + 指引 ACME 接管路径（用户实测反馈：找不到续签入口）。
        if (row.source === 'imported') {
          buttons.push(
            h(
              NTooltip,
              null,
              {
                trigger: () =>
                  h(
                    NButton,
                    { size: 'small', type: 'warning', ghost: true, onClick: () => openReplace(row) },
                    { default: () => t('替换证书文件') }
                  ),
                default: () =>
                  t(
                    '导入证书无自动续签（面板不持有其签发账户）：到期前上传新文件替换；或点右上「申请证书」以 ACME 重新签发，即获得自动续期能力'
                  )
              }
            )
          )
        }
        // v3.6「导出证书」（certExport）：仅非 pending 行渲染；确认框含私钥提醒，确认后 GET blob 下载
        if (row.status !== 'pending') {
          buttons.push(
            h(
              NPopconfirm,
              { onPositiveClick: () => void onExportCert(row) },
              {
                trigger: () =>
                  h(
                    NButton,
                    {
                      size: 'small',
                      secondary: true,
                      loading: certsStore.exportingId === row.id,
                      disabled: certsStore.exportingId !== null
                    },
                    { default: () => t('导出证书') }
                  ),
                default: () =>
                  t(
                    '导出包包含证书与私钥（fullchain.pem / privkey.pem / meta.json），请妥善保管，不要通过不安全的渠道传输。'
                  )
              }
            )
          )
        }
        buttons.push(
          h(
            NPopconfirm,
            { onPositiveClick: () => void onDelete(row) },
            {
              trigger: () =>
                h(NButton, { size: 'small', type: 'error', ghost: true }, { default: () => t('删除') }),
              default: () =>
                row.source === 'acme'
                  ? t('将删除证书与托管文件及其续期任务，确认删除？')
                  : row.referencedSites.length === 0
                    ? // v1.4 D-23/A2：零引用的手动导入记录（含面板自有配置历史误导入的重复记录）——只删记录
                      t('这条证书记录当前没有任何站点引用，删除只会从面板移除这条记录，不影响任何文件。确认删除？')
                    : t('仅解除面板管理关系，不删除源站证书文件，确认删除？')
            }
          )
        )
        return buttons
      }
    })
  }
  return base
})

/** readonly 视角无 fixed:right 操作列 */
const scrollX = computed(() => (authStore.isAdmin ? 1550 : 1160))

/** expiring_soon 行整行橙色浅底（PageSpec 4.2） */
function rowClassName(row: CertItem): string {
  return row.status === 'expiring_soon' ? 'cert-expiring-row' : ''
}

function rowKey(row: CertItem): number {
  return row.id
}

onMounted(() => {
  void certsStore.loadList()
  // 站点数据源：申请/部署弹窗需要（admin 专属入口；readonly 不拉取——phpPoolsList 类比不触达）
  if (authStore.isAdmin) void sitesStore.loadList()
})

onUnmounted(() => {
  renewingId.value = null
})
</script>

<template>
  <div class="page">
    <!-- 「面板访问证书」卡（v1.6 新增，页面顶部常驻；跨模块消费 panel-core 只读接口，
         两角色可见，卡内写操作 admin 专属；changed → 刷新证书清单联动「已安装到面板」标识） -->
    <panel-cert-card @changed="onPanelWriteDone" />

    <!-- 查询区（readonly 同可筛选）+ 工具栏（admin：申请证书） -->
    <n-card size="small">
      <div class="controls-row">
        <n-select
          v-model:value="sourceFilter"
          clearable
          :options="sourceOptions"
          class="ctrl"
          :placeholder="t('来源（空=全部）')"
        />
        <n-select
          v-model:value="statusFilter"
          clearable
          :options="statusOptions"
          class="ctrl"
          :placeholder="t('状态（空=全部）')"
        />
        <n-button type="primary" :loading="certsStore.listLoading" @click="certsStore.loadList()">
          {{ t('刷新') }}
        </n-button>
        <div class="spacer"></div>
        <n-button v-if="authStore.isAdmin" type="primary" @click="requestShow = true">
          {{ t('申请证书') }}
        </n-button>
        <n-button v-if="authStore.isAdmin" @click="credentialsShow = true">{{ t('DNS 凭证') }}</n-button>
      </div>
    </n-card>

    <n-card size="small" :title="t('证书列表')">
      <template #header-extra>
        <span class="meta">
          {{ t('共 {n} 张 · 生成于 {time}', { n: certsStore.items.length, time: formatTime(certsStore.generatedAt) }) }}
        </span>
      </template>
      <n-data-table
        :columns="columns"
        :data="certsStore.items"
        :loading="certsStore.listLoading"
        :scroll-x="scrollX"
        :row-key="rowKey"
        :row-class-name="rowClassName"
      >
        <template #empty>
          <n-empty :description="t('未匹配到证书')" class="empty" />
        </template>
      </n-data-table>
    </n-card>

    <!-- 行内只读详情（数据源=行数据） -->
    <cert-detail-modal :cert="detailCert" @close="detailCert = null" />

    <!-- admin 弹窗族 -->
    <template v-if="authStore.isAdmin">
      <cert-request-modal
        v-model:show="requestShow"
        @done="onWriteDone"
        @view-cert="onViewCert"
        @manage-credentials="credentialsShow = true"
      />
      <cert-replace-modal
        v-model:show="replaceShow"
        :cert="replaceCert"
        @done="onWriteDone"
      />
      <dns-credentials-modal v-model:show="credentialsShow" />
      <cert-deploy-modal
        v-model:show="deployShow"
        :cert="deployCert"
        @done="onWriteDone"
      />
      <cert-undeploy-modal
        v-model:show="undeployShow"
        :cert="undeployCert"
        @done="onWriteDone"
      />
    </template>

    <!-- CERT_005：引用站点清单 + 去解除部署引导（不可强制删除） -->
    <n-modal
      :show="referencedCert !== null"
      preset="card"
      :title="t('证书仍被站点引用')"
      style="width: 520px"
      @update:show="(v: boolean) => { if (!v) referencedCert = null }"
    >
      <template v-if="referencedCert !== null">
        <n-alert type="warning" :show-icon="true" class="ref-alert">
          {{ t('以下站点仍在引用该证书（CERT_005）。请先解除部署，再执行删除——面板不提供强制删除。') }}
        </n-alert>
        <ul class="ref-sites">
          <li v-for="site in referencedCert.referencedSites" :key="site.siteId" class="ref-site">
            <span>{{ site.serverNames.join(', ') }}</span>
            <span class="mono">{{ site.siteId }}</span>
          </li>
        </ul>
      </template>
      <template #footer>
        <div class="footer">
          <n-button @click="referencedCert = null">{{ t('关闭') }}</n-button>
          <n-button
            type="warning"
            @click="
              () => {
                if (referencedCert !== null) {
                  const target = referencedCert
                  referencedCert = null
                  openUndeploy(target)
                }
              }
            "
          >
            {{ t('去解除部署') }}
          </n-button>
        </div>
      </template>
    </n-modal>

    <!-- SITE_003 回滚 diff 弹窗（cert 行写动作共用） -->
    <rollback-diff-modal :data="rollback" @close="rollback = null" />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.controls-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.ctrl {
  width: 180px;
}
.spacer {
  flex: 1;
}
.meta {
  font-size: 12px;
  opacity: 0.6;
}
.domain-tags {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.btn-holder {
  display: inline-block;
}
:deep(.cert-expiring-row) td {
  background-color: color-mix(in srgb, var(--dg-warn) 10%, transparent);
}
.ref-list {
  white-space: pre-line;
  font-family: var(--dg-font-mono);
  font-size: 12px;
}
.ref-alert {
  margin-bottom: 10px;
}
.ref-sites {
  margin: 0;
  padding: 4px 0 4px 20px;
}
.ref-site {
  display: flex;
  flex-direction: column;
  line-height: 1.8;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 11px;
  opacity: 0.6;
  word-break: break-all;
}
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
.empty {
  padding: 24px 0;
}
</style>
