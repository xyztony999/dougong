<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import type { FormInst, FormRules } from 'naive-ui'
import { ApiError } from '@/api/http'
import { certDetach, certRequest, certRetryRenewal, certUpload, configUpdate } from '@/api/panel'
import { dnsCredList } from '@/api/site'
import { useAuthStore } from '@/stores/auth'
import { usePanelStore } from '@/stores/panel'
import AppPanelCertInstallModal from '@/components/AppPanelCertInstallModal.vue'
import {
  CONFIG_EFFECT_MODE,
  HTTPS_MODE,
  PANEL_CERT_SOURCE,
  PANEL_CERT_STATUS,
  dictItem
} from '@/types/enums'
import type { HttpsMode } from '@/types/enums'
import type { PanelConfigDetail } from '@/types/panel'
import type { DnsCredentialItem } from '@/types/site'
import {
  PANEL_CERT_DETACH_TOAST,
  PANEL_ERROR_TEXT,
  certIssuerText,
  certMismatchAlertText,
  certMismatchTagText,
  httpsRestartBannerText,
  panelCertDetachConfirmText
} from '@/types/panel'
import { t } from '@/i18n'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{ detail: PanelConfigDetail }>()
const message = useMessage()
const authStore = useAuthStore()
const panelStore = usePanelStore()

interface ModeOption {
  value: HttpsMode
  title: string
  desc: string
}

const MODE_TILES = computed<ModeOption[]>(() => [
  { value: 'off', title: t('关闭', undefined, 'state'), desc: t('面板走明文 HTTP') },
  { value: 'self_signed', title: t('自签证书'), desc: t('浏览器会提示不安全') },
  { value: 'imported', title: t('上传证书'), desc: t('粘贴 PEM 证书和私钥') },
  { value: 'acme', title: "Let's Encrypt", desc: t('自动签发，需已绑域名') }
])

const selected = ref<HttpsMode>('off')

watch(
  () => props.detail.https.mode,
  (m) => {
    selected.value = m
  },
  { immediate: true }
)

const effectTag = computed(() => dictItem(CONFIG_EFFECT_MODE, props.detail.https.effectMode))
const cert = computed(() => props.detail.https.cert)
const certStatus = computed(() => panelStore.certStatusData)
const certLoading = computed(() => panelStore.certStatusLoading)
const statusCert = computed(() => certStatus.value?.cert ?? null)

const acmeDomain = computed(
  () => certStatus.value?.acme.domain ?? props.detail.bindDomain.value
)
const domainBound = computed(() => acmeDomain.value !== null && acmeDomain.value !== '')

const certSourceTag = computed(() => {
  const c = cert.value
  return c === null ? null : dictItem(PANEL_CERT_SOURCE, c.source)
})

const certStatusTag = computed(() => {
  const c = statusCert.value
  if (c === null || c.source !== 'acme' || c.status === null) return null
  return dictItem(PANEL_CERT_STATUS, c.status)
})

const validityText = computed(() => {
  const c = cert.value
  if (c === null) return '—'
  return `${formatDateTime(c.notBefore)} ~ ${formatDateTime(c.notAfter)}`
})

const expiringSoon = computed(() => {
  const na = cert.value?.notAfter ?? null
  if (na === null) return false
  const t = new Date(na).getTime()
  return !Number.isNaN(t) && t - Date.now() < 30 * 24 * 60 * 60 * 1000
})

const lastError = computed(() => {
  const c = statusCert.value
  if (c === null || c.status !== 'renew_failed') return null
  return c.lastError !== null && c.lastError !== '' ? c.lastError : null
})

const issuerText = computed(() => certIssuerText(cert.value?.issuer ?? statusCert.value?.issuer))

/** ---- v3.4 面板证书生命周期（api D-P26；数据源 cert/status——domainMismatch/certDomains 只在该接口下发，Gate 1 W-08） ---- */

/** certStatus.bindDomain（与 detail.bindDomain.value 同值，恒下发便于单次取全） */
const statusBindDomain = computed(() => panelStore.certStatusData?.bindDomain ?? null)

/** 域名不符（证书 SAN 不含当前绑定域名；无绑定域名视为相符——cert.domainMismatch 判定口径） */
const mismatchActive = computed(() => statusCert.value?.domainMismatch === true)

/** Card 4 域名不符警示：domainMismatch=true 且绑定域名非空时渲染（无绑定域名恒相符不警示） */
const mismatchAlertVisible = computed(
  () => mismatchActive.value && statusBindDomain.value !== null && statusBindDomain.value !== ''
)
const mismatchAlertBody = computed(() =>
  certMismatchAlertText(statusCert.value?.certDomains ?? [], statusBindDomain.value)
)

/** 证书摘要旁「域名不符」tag（readonly 同样可见）与 tooltip */
const mismatchTagTooltip = computed(() =>
  certMismatchTagText(statusCert.value?.certDomains ?? [], statusBindDomain.value)
)

/** HTTPS 待重启派生态（A-P3：配置即时保存、监听随重启生效；detail.https.restartPending 驱动） */
const httpsRestartPending = computed(() => props.detail.https.restartPending === true)
const restartBanner = computed(() => httpsRestartBannerText(props.detail.https.bootMode))
const bootModeLabel = computed(() => dictItem(HTTPS_MODE, props.detail.https.bootMode).label)
const bootModeHint = computed(() =>
  t('启动时模式：{mode}（重启面板服务后按上方所选模式监听）', { mode: bootModeLabel.value })
)

/** 「安装已有证书」入口：面板已有证书时文案「更换面板证书」 */
const installButtonLabel = computed(() => (cert.value !== null ? t('更换面板证书') : t('安装已有证书')))
const installShow = ref(false)
const detaching = ref(false)
/** 解除面板证书强确认（证书表证书记录不受影响的口径按本页 PageSpec） */
const detachConfirm = computed(() =>
  panelCertDetachConfirmText(t('网站管理中的证书记录不受影响。'))
)

function hasUsableAcmeCert(): boolean {
  const c = cert.value
  if (c === null || c.source !== 'acme' || c.notAfter === null) return false
  const t = new Date(c.notAfter).getTime()
  return !Number.isNaN(t) && t > Date.now()
}

const savingMode = ref(false)

const hasImportedCert = computed(() => cert.value !== null && cert.value.source === 'imported')
const canEnableImported = computed(
  () => hasImportedCert.value && props.detail.https.mode !== 'imported'
)
const canEnableAcme = computed(
  () => hasUsableAcmeCert() && props.detail.https.mode !== 'acme'
)
// 域名不符时同样可申请（v1.8：替换式为新域名重新签发并替换旧证书，不受「已有有效证书」拦截）
const showAcmeRequest = computed(() => !hasUsableAcmeCert() || mismatchActive.value)
const replacingImport = ref(false)

watch(selected, () => {
  replacingImport.value = false
})

async function applyMode(target: HttpsMode): Promise<void> {
  if (target === 'imported' && !hasImportedCert.value) {
    message.error(PANEL_ERROR_TEXT['PANEL_003'] ?? t('请先导入证书与私钥'))
    return
  }
  if (target === 'acme' && !hasUsableAcmeCert()) {
    message.error(t('请先申请 Let\'s Encrypt 证书'))
    return
  }
  savingMode.value = true
  try {
    await configUpdate({ httpsMode: target })
    // A-P3（v3.4 订正）：模式切换=配置即时保存、监听随重启生效——to off 的关闭与
    // 「明文→TLS」的开启都待重启；是否待重启由 detail.https.restartPending 横幅如实呈现
    if (target === 'self_signed') message.success(t('已保存，自签证书已生成'))
    else if (target === 'off') message.success(t('已保存。HTTPS 将在重启面板服务后关闭'))
    else if (target === 'imported') message.success(t('已保存，已启用导入的证书'))
    else message.success(t("已保存，已启用 Let's Encrypt"))
    await panelStore.loadConfig()
  } catch {
    // 拦截器已提示
  } finally {
    savingMode.value = false
  }
}

const importFormRef = ref<FormInst | null>(null)
interface ImportFormData {
  certPem: string
  keyPem: string
}
const importForm = ref<ImportFormData>({ certPem: '', keyPem: '' })
const importing = ref(false)
const keyRevealed = ref(false)

const importRules = computed<FormRules>(() => ({
  certPem: { required: true, message: t('请粘贴证书 PEM 内容'), trigger: 'blur' },
  keyPem: { required: true, message: t('请粘贴私钥 PEM 内容'), trigger: 'blur' }
}))

async function onImport(): Promise<void> {
  try {
    await importFormRef.value?.validate()
  } catch {
    return
  }
  importing.value = true
  try {
    await certUpload({ certPem: importForm.value.certPem, keyPem: importForm.value.keyPem })
    await configUpdate({ httpsMode: 'imported' })
    message.success(t('证书已导入并启用'))
    importForm.value = { certPem: '', keyPem: '' }
    importFormRef.value?.restoreValidation()
    await Promise.all([panelStore.loadConfig(), panelStore.loadCertStatus()])
  } catch {
    // PANEL_002 由拦截器提示
  } finally {
    importing.value = false
  }
}

function dataString(err: ApiError, key: string): string | null {
  if (typeof err.data !== 'object' || err.data === null) return null
  const v = (err.data as Record<string, unknown>)[key]
  return typeof v === 'string' && v !== '' ? v : null
}

function onActionError(err: unknown): void {
  if (err instanceof ApiError) {
    if (err.is('PANEL_009')) {
      const reason = dataString(err, 'reason')
      message.error(reason !== null ? t('签发失败：{reason}', { reason }) : t('签发失败'))
      return
    }
    if (err.is('PANEL_010')) {
      message.error(t('当前状态无需重试'))
      return
    }
    if (err.is('PANEL_011')) {
      const notAfter = dataString(err, 'notAfter')
      message.error(
        t('已有有效证书（{notAfter} 到期），续期请点重试', {
          notAfter: notAfter !== null ? formatDateTime(notAfter) : ''
        })
      )
      return
    }
    return
  }
  message.error(t('操作失败，请稍后重试'))
}

const requesting = ref(false)
const challenge = ref<'http_01' | 'dns_01'>('http_01')
const dnsCredentialId = ref<number | null>(null)
const dnsItems = ref<DnsCredentialItem[]>([])
const wildcardDomain = computed(() => (acmeDomain.value ?? '').startsWith('*.'))
const dnsOptions = computed(() =>
  dnsItems.value.map((item) => ({
    label: `${item.name}（${item.provider}）`,
    value: item.id
  }))
)

watch(
  () => certStatus.value?.acme,
  (acme) => {
    if (acme?.challenge === 'dns_01' || acme?.challenge === 'http_01') {
      challenge.value = wildcardDomain.value ? 'dns_01' : acme.challenge
    }
    dnsCredentialId.value = typeof acme?.dnsCredentialId === 'number' ? acme.dnsCredentialId : null
  },
  { immediate: true }
)
watch(wildcardDomain, (yes) => {
  if (yes) challenge.value = 'dns_01'
})
watch(
  () => authStore.isAdmin,
  (admin) => {
    if (!admin) return
    void dnsCredList()
      .then((data) => {
        dnsItems.value = data.items
      })
      .catch(() => {
        dnsItems.value = []
      })
  },
  { immediate: true }
)

/** 域名不符替换式签发的同步等待文案（v1.8 Card 4/5：明示为新域名签发） */
const waitHint = computed(() => {
  const how = challenge.value === 'dns_01' ? t('通过 DNS 验证域名') : t('经 nginx 验证域名')
  if (requesting.value && mismatchAlertVisible.value && acmeDomain.value !== null) {
    return t('正在为新域名 {domain} 签发证书（{how}，最长约 2 分钟），请勿关闭页面', {
      domain: acmeDomain.value,
      how
    })
  }
  return t('正在签发（{how}，最长约 2 分钟），请勿关闭页面', { how })
})

async function onRequest(): Promise<void> {
  if (requesting.value) return
  if (challenge.value === 'dns_01' && dnsCredentialId.value === null) {
    message.warning(t('请选择 DNS 凭据'))
    return
  }
  requesting.value = true
  try {
    await certRequest({
      challenge: challenge.value,
      dnsCredentialId: challenge.value === 'dns_01' ? (dnsCredentialId.value ?? undefined) : undefined
    })
    // 域名不符时为替换式重签（api v3.4 D-P26/F2：PANEL_011 防重只拦域名相符场景）
    if (mismatchActive.value) message.success(t('证书已签发并替换，HTTPS 使用新域名的证书'))
    else message.success(t('证书已签发，HTTPS 已切换为 ACME 证书（记入审计）'))
    await Promise.all([panelStore.loadCertStatus(), panelStore.loadConfig()])
  } catch (err) {
    onActionError(err)
  } finally {
    requesting.value = false
  }
}

/** 解除面板证书（v3.4 D-P26/F4：NPopconfirm 强确认 → certDetach；证书表证书记录不受影响） */
async function onDetach(): Promise<void> {
  if (detaching.value) return
  detaching.value = true
  try {
    await certDetach()
    message.success(t(PANEL_CERT_DETACH_TOAST))
    await Promise.all([panelStore.loadCertStatus(), panelStore.loadConfig()])
  } catch {
    // 拦截器已提示
  } finally {
    detaching.value = false
  }
}

/** 「安装已有证书」弹窗成功回调（弹窗只发一个写请求；刷新副作用归调用方持有） */
async function onInstallDone(): Promise<void> {
  await Promise.all([panelStore.loadCertStatus(), panelStore.loadConfig()])
}

const retrying = ref(false)
const retryVisible = computed(
  () =>
    authStore.isAdmin &&
    statusCert.value !== null &&
    statusCert.value.source === 'acme' &&
    statusCert.value.status === 'renew_failed'
)

async function onRetry(): Promise<void> {
  if (retrying.value) return
  retrying.value = true
  try {
    await certRetryRenewal()
    message.success(t('续期成功'))
    await Promise.all([panelStore.loadCertStatus(), panelStore.loadConfig()])
  } catch (err) {
    onActionError(err)
  } finally {
    retrying.value = false
  }
}

function gotoBindCard(): void {
  document.getElementById('panel-bind-domain-card')?.scrollIntoView({ behavior: 'smooth' })
}

function onSelectTile(mode: HttpsMode): void {
  if (!authStore.isAdmin) return
  selected.value = mode
}
</script>

<template>
  <n-card title="HTTPS">
    <template #header-extra>
      <n-tag
        v-if="httpsRestartPending"
        type="warning"
        size="small"
        :bordered="false"
        class="ml"
      >
        {{ t('监听待重启') }}
      </n-tag>
      <n-tag :type="effectTag.tag" size="small" :bordered="false">{{ effectTag.label }}</n-tag>
    </template>

    <!-- A-P3（v3.4）：HTTPS 模式的修改配置即时保存、监听随重启生效——待重启期间常驻警示
         （与页面级横幅同源，两处呈现；重启后随 restartPending=false 自动消失） -->
    <n-alert v-if="httpsRestartPending" type="warning" :closable="false" class="block-alert">
      {{ restartBanner }}
    </n-alert>

    <div class="status-band">
      <div class="status-kicker">{{ t('当前证书') }}</div>
      <div v-if="cert === null && !certLoading" class="status-empty">{{ t('未配置') }}</div>
      <div v-else class="status-grid">
        <div>
          <span class="k">{{ t('来源') }}</span>
          <n-tag v-if="certSourceTag !== null" :type="certSourceTag.tag" size="small" :bordered="false">
            {{ certSourceTag.label }}
          </n-tag>
          <span v-else>—</span>
          <n-tag
            v-if="certStatusTag !== null"
            :type="certStatusTag.tag"
            size="small"
            :bordered="false"
            class="ml"
          >
            {{ certStatusTag.label }}
          </n-tag>
          <n-tooltip v-if="mismatchActive" trigger="hover">
            <template #trigger>
              <n-tag type="error" size="small" :bordered="false" class="ml">{{ t('域名不符') }}</n-tag>
            </template>
            {{ mismatchTagTooltip }}
          </n-tooltip>
        </div>
        <div>
          <span class="k">{{ t('颁发者') }}</span>
          <span>{{ issuerText }}</span>
        </div>
        <div>
          <span class="k">{{ t('有效期') }}</span>
          <span>{{ validityText }}</span>
          <n-tag v-if="expiringSoon" type="warning" size="small" :bordered="false" class="ml">
            {{ t('30 天内到期') }}
          </n-tag>
        </div>
      </div>
    </div>

    <!-- 域名不符警示（v1.8 Card 4：certStatus.cert.domainMismatch 驱动，readonly 同样可见；
         「为当前域名申请」替换式重签，与 Card 5 同一动作与 loading 语义） -->
    <n-alert
      v-if="mismatchAlertVisible"
      type="warning"
      :title="t('证书域名与绑定域名不符')"
      :closable="false"
      class="block-alert"
    >
      {{ mismatchAlertBody }}
      <n-button
        v-if="authStore.isAdmin"
        size="small"
        type="primary"
        :loading="requesting"
        class="goto-bind"
        @click="onRequest"
      >
        {{ t('为当前域名申请') }}
      </n-button>
    </n-alert>

    <!-- 面板证书安装 / 解除入口（v1.8；admin 专属，readonly 无操作入口） -->
    <div v-if="authStore.isAdmin" class="panel-cert-actions">
      <n-button size="small" :disabled="detaching" @click="installShow = true">
        {{ installButtonLabel }}
      </n-button>
      <n-popconfirm v-if="cert !== null" @positive-click="onDetach">
        <template #trigger>
          <n-button size="small" type="error" ghost :loading="detaching" :disabled="requesting">
            {{ t('解除面板证书') }}
          </n-button>
        </template>
        {{ detachConfirm }}
      </n-popconfirm>
    </div>

    <div v-if="httpsRestartPending" class="hint">{{ bootModeHint }}</div>

    <div class="tiles" role="listbox" :aria-disabled="!authStore.isAdmin">
      <button
        v-for="tile in MODE_TILES"
        :key="tile.value"
        type="button"
        class="tile"
        :class="{ active: selected === tile.value, current: detail.https.mode === tile.value }"
        :disabled="!authStore.isAdmin"
        @click="onSelectTile(tile.value)"
      >
        <span class="tile-title">{{ tile.title }}</span>
        <span class="tile-desc">{{ tile.desc }}</span>
        <span v-if="detail.https.mode === tile.value" class="tile-now">{{ t('正在使用') }}</span>
      </button>
    </div>

    <div v-if="selected === 'off'" class="panel">
      <p class="hint">{{ t('关闭后面板以 HTTP 明文提供服务。') }}</p>
      <n-button
        v-if="authStore.isAdmin"
        :loading="savingMode"
        :disabled="detail.https.mode === 'off'"
        @click="applyMode('off')"
      >
        {{ t('关闭 HTTPS') }}
      </n-button>
    </div>

    <div v-else-if="selected === 'self_signed'" class="panel">
      <p class="hint">{{ t('保存后立即生成自签证书。浏览器会提示不安全，适合内网或临时使用。') }}</p>
      <n-button
        v-if="authStore.isAdmin"
        type="primary"
        :loading="savingMode"
        @click="applyMode('self_signed')"
      >
        {{ detail.https.mode === 'self_signed' ? t('重新生成自签证书') : t('启用自签证书') }}
      </n-button>
    </div>

    <div v-else-if="selected === 'imported'" class="panel">
      <template v-if="hasImportedCert">
        <p class="hint">{{ issuerText !== '—' ? t('已有导入的证书（{issuer}）。', { issuer: issuerText }) : t('已有导入的证书。') }}</p>
        <div class="import-actions">
          <n-button
            v-if="authStore.isAdmin && canEnableImported"
            type="primary"
            :loading="savingMode"
            @click="applyMode('imported')"
          >
            {{ t('使用这张证书') }}
          </n-button>
          <n-button
            v-if="authStore.isAdmin && !replacingImport"
            size="small"
            @click="replacingImport = true"
          >
            {{ t('更换证书') }}
          </n-button>
        </div>
      </template>
      <n-form
        v-if="authStore.isAdmin && (!hasImportedCert || replacingImport)"
        ref="importFormRef"
        :model="importForm"
        :rules="importRules"
        label-placement="top"
      >
        <n-form-item :label="t('证书 PEM')" path="certPem">
          <n-input
            v-model:value="importForm.certPem"
            type="textarea"
            :rows="5"
            placeholder="-----BEGIN CERTIFICATE-----&#10;…"
            class="mono"
          />
        </n-form-item>
        <n-form-item :label="t('私钥 PEM')" path="keyPem">
          <n-input
            v-model:value="importForm.keyPem"
            type="textarea"
            :rows="5"
            placeholder="-----BEGIN PRIVATE KEY-----&#10;…"
            :class="['mono', { 'key-masked': !keyRevealed }]"
          />
          <n-button text size="tiny" class="key-toggle" @click="keyRevealed = !keyRevealed">
            {{ keyRevealed ? t('隐藏私钥') : t('显示私钥') }}
          </n-button>
        </n-form-item>
        <n-button type="primary" :loading="importing" @click="onImport">{{ t('导入并启用') }}</n-button>
      </n-form>
      <p v-if="!hasImportedCert || replacingImport" class="hint">{{ t('私钥导入后不会再显示。成功后输入框会清空。') }}</p>
    </div>

    <div v-else class="panel">
      <n-alert v-if="!domainBound" type="info" :closable="false">
        {{ t('申请证书前先绑定访问域名') }}
        <n-button text type="primary" size="small" class="goto-bind" @click="gotoBindCard">
          {{ t('前往绑定') }}
        </n-button>
      </n-alert>
      <div v-else class="acme-meta">
        <div><span class="k">{{ t('域名') }}</span><span class="mono">{{ acmeDomain }}</span></div>
        <div v-if="authStore.isAdmin && showAcmeRequest" class="challenge-pick">
          <span class="k">{{ t('验证') }}</span>
          <n-radio-group v-model:value="challenge">
            <n-radio value="http_01" :disabled="wildcardDomain">{{ t('HTTP-01（走本机 nginx 80 端口）') }}</n-radio>
            <n-radio value="dns_01">{{ t('DNS-01（使用已有 DNS 凭据）') }}</n-radio>
          </n-radio-group>
          <p v-if="wildcardDomain" class="hint">{{ t('通配符域名只能使用 DNS-01') }}</p>
          <n-select
            v-if="challenge === 'dns_01'"
            v-model:value="dnsCredentialId"
            :options="dnsOptions"
            :placeholder="t('选择 DNS 凭据')"
            class="dns-select"
          />
        </div>
        <div v-else>
          <span class="k">{{ t('验证') }}</span>{{ challenge === 'dns_01' ? t('DNS-01（使用已有 DNS 凭据）') : t('HTTP-01（走本机 nginx 80 端口）') }}
        </div>
        <div>
          <span class="k">{{ t('续期') }}</span>{{ t('到期前 30 天自动续，失败后可手动重试') }}<template
            v-if="mismatchActive"
          >{{ t('；证书与绑定域名不符时不自动续期（不为旧域名续期），请为新域名重新申请') }}</template>
        </div>
      </div>
      <p
        v-if="mismatchActive && authStore.isAdmin && domainBound"
        class="hint"
      >
        {{ t('将为当前绑定的 {domain} 重新签发并替换旧证书', { domain: acmeDomain ?? '' }) }}
      </p>
      <n-alert v-if="lastError !== null" type="error" :title="t('上次续期失败')" :closable="false">
        {{ lastError }}
      </n-alert>
      <div v-if="authStore.isAdmin" class="acme-actions">
        <n-button
          v-if="retryVisible"
          type="warning"
          ghost
          :loading="retrying"
          :disabled="requesting"
          @click="onRetry"
        >
          {{ t('重试续期') }}
        </n-button>
        <n-button
          v-if="canEnableAcme"
          type="primary"
          :loading="savingMode"
          :disabled="requesting || retrying"
          @click="applyMode('acme')"
        >
          {{ t("启用 Let's Encrypt") }}
        </n-button>
        <n-button
          v-if="showAcmeRequest"
          type="primary"
          :loading="requesting"
          :disabled="!domainBound || retrying || (challenge === 'dns_01' && dnsCredentialId === null)"
          @click="onRequest"
        >
          {{ t('申请证书') }}
        </n-button>
      </div>
      <p v-if="requesting || retrying" class="wait-hint">{{ waitHint }}</p>
    </div>

    <!-- 「安装已有证书」弹窗（v1.8；共享组件，数据源 GET /sites/cert/list——网站管理证书清单跨模块消费） -->
    <app-panel-cert-install-modal
      v-model:show="installShow"
      :bind-domain="statusBindDomain"
      @done="onInstallDone"
    />
  </n-card>
</template>

<style scoped>
.challenge-pick {
  display: flex;
  flex-direction: column;
  gap: 8px;
  align-items: flex-start;
}
.dns-select {
  width: 320px;
  max-width: 100%;
}
.status-band {
  padding: 14px 16px;
  margin-bottom: 16px;
  border-radius: 8px;
  border: 1px solid var(--dg-line);
  background: var(--dg-surface-2);
}
.block-alert {
  margin-bottom: 12px;
}
.panel-cert-actions {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-bottom: 12px;
}
.status-kicker {
  font-size: 12px;
  opacity: 0.55;
  margin-bottom: 8px;
}
.status-empty {
  font-size: 13px;
  opacity: 0.7;
}
.status-grid {
  display: grid;
  gap: 8px;
  font-size: 13px;
}
.k {
  display: inline-block;
  width: 52px;
  opacity: 0.55;
  font-size: 12px;
}
.ml {
  margin-left: 8px;
}
.tiles {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
  margin-bottom: 16px;
}
.tile {
  text-align: left;
  padding: 12px 14px;
  border-radius: 8px;
  border: 1px solid var(--dg-line);
  background: transparent;
  color: inherit;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-height: 76px;
}
.tile:disabled {
  cursor: default;
  opacity: 0.7;
}
.tile.active {
  border-color: var(--dg-primary);
  box-shadow: inset 0 0 0 1px var(--dg-primary);
}
.tile-title {
  font-weight: 600;
  font-size: 14px;
}
.tile-desc {
  font-size: 12px;
  opacity: 0.65;
  line-height: 1.4;
}
.tile-now {
  font-size: 11px;
  opacity: 0.55;
}
.panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.hint {
  margin: 0;
  font-size: 12px;
  opacity: 0.65;
}
.mono :deep(textarea),
.mono :deep(input),
span.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
}
.key-masked :deep(textarea) {
  -webkit-text-security: disc;
}
.key-toggle {
  margin-top: 4px;
}
.acme-meta {
  display: grid;
  gap: 8px;
  font-size: 13px;
}
.import-actions,
.acme-actions {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.acme-actions {
  justify-content: flex-end;
}
.goto-bind {
  margin-left: 8px;
}
.wait-hint {
  margin: 0;
  font-size: 12px;
  color: var(--dg-warn);
}
</style>
