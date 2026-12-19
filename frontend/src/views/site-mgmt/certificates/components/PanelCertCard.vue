<script setup lang="ts">
/**
 * 「面板访问证书」卡（PageSpec site-mgmt v1.6 4.2 页面顶部常驻；v0.7.0 补发 F5）。
 * 数据源 = panelStore 的 certStatus + configDetail（跨模块消费 panel-core 只读接口，
 * 本页只消费、不复制实现——api-site-mgmt.md v3.2 消费登记 / D0 §4）。
 * 两角色可见（查看类）；写操作（为当前域名申请 / 安装已有证书 / 从面板解除）admin 专属，
 * readonly 三按钮均不渲染（负空间）。
 */
import { computed, onMounted, ref } from 'vue'
import { NButton, NTag, NTooltip, useMessage } from 'naive-ui'
import { certDetach, certRequest } from '@/api/panel'
import { useAuthStore } from '@/stores/auth'
import { usePanelStore } from '@/stores/panel'
import { HTTPS_MODE, dictItem } from '@/types/enums'
import {
  PANEL_CERT_DETACH_TOAST,
  PANEL_CERT_SOURCE_TEXT,
  certDomainsText,
  certMismatchAlertText,
  panelCertDetachConfirmText,
  httpsRestartBannerText
} from '@/types/panel'
import { formatDateTime } from '@/utils/format'
import AppPanelCertInstallModal from '@/components/AppPanelCertInstallModal.vue'
import { t } from '@/i18n'

const emit = defineEmits<{
  /** 卡内写动作成功（宿主刷新证书清单——面板安装关系影响行级「已安装到面板」标识） */
  changed: []
}>()

const authStore = useAuthStore()
const panelStore = usePanelStore()
const message = useMessage()

const cert = computed(() => panelStore.certStatusData?.cert ?? null)
const certLoading = computed(() => panelStore.certStatusLoading)
const bindDomain = computed(() => panelStore.certStatusData?.bindDomain ?? null)
const httpsConfig = computed(() => panelStore.configDetail?.https ?? null)

/** 当前 HTTPS 模式 tag（PageSpec：关闭 gray / 自签 blue / 导入证书 green / ACME blue——HTTPS_MODE 字典同源） */
const httpsModeTag = computed(() =>
  httpsConfig.value !== null ? dictItem(HTTPS_MODE, httpsConfig.value.mode) : null
)
/** 待重启 tag（当前配置 ≠ 启动时模式；tooltip 含按启动时方式在服务的说明） */
const restartPending = computed(() => httpsConfig.value?.restartPending === true)
const restartTooltip = computed(() =>
  httpsRestartBannerText(httpsConfig.value?.bootMode)
)

/** 域名相符（domainMismatch 判定：SAN 不含绑定域名=不符；无绑定域名恒相符且不警示） */
const mismatch = computed(() => cert.value?.domainMismatch === true)
const mismatchBody = computed(() =>
  certMismatchAlertText(cert.value?.certDomains ?? [], bindDomain.value)
)

const domainsText = computed(() => certDomainsText(cert.value?.certDomains ?? []))
const validityText = computed(() => {
  const na = cert.value?.notAfter ?? null
  return na !== null ? formatDateTime(na) : '—'
})
/** 有效期 30 天内橙色提示（同证书列表口径） */
const expiringSoon = computed(() => {
  const na = cert.value?.notAfter ?? null
  if (na === null) return false
  const t = new Date(na).getTime()
  return !Number.isNaN(t) && t - Date.now() < 30 * 24 * 60 * 60 * 1000
})

/** ---- 写动作（admin；同步申请 ≤120s loading；成功后刷新本卡数据并通知宿主刷新证书清单） ---- */

const requesting = ref(false)
const requestWaitHint = computed(() =>
  bindDomain.value !== null
    ? t('正在为新域名 {domain} 签发证书（经 nginx 验证域名，最长约 2 分钟），请勿关闭页面', {
        domain: bindDomain.value
      })
    : t('正在签发（经 nginx 验证域名，最长约 2 分钟），请勿关闭页面')
)

async function onRequest(): Promise<void> {
  if (requesting.value) return
  requesting.value = true
  try {
    await certRequest()
    // 域名不符时为替换式重签（api v3.4 F2：不受「已有有效证书」拦截）
    message.success(t('证书已签发并替换，面板 HTTPS 使用新域名的证书'))
    await refreshPanel()
    emit('changed')
  } catch {
    // 拦截器已提示（PANEL_007/008/009 等）
  } finally {
    requesting.value = false
  }
}

const installShow = ref(false)

async function onInstallDone(): Promise<void> {
  await refreshPanel()
  emit('changed')
}

const detaching = ref(false)
const detachConfirm = computed(() => panelCertDetachConfirmText(t('下方证书记录不受影响。')))

async function onDetach(): Promise<void> {
  if (detaching.value) return
  detaching.value = true
  try {
    await certDetach()
    message.success(t(PANEL_CERT_DETACH_TOAST))
    await refreshPanel()
    emit('changed')
  } catch {
    // 拦截器已提示
  } finally {
    detaching.value = false
  }
}

/** 刷新卡数据源（certStatus + configDetail；GET 读，两角色安全） */
async function refreshPanel(): Promise<void> {
  await Promise.all([panelStore.loadCertStatus(), panelStore.loadConfig()])
}

onMounted(() => {
  // 卡为证书页顶部常驻数据源；store 与设置页共享，重复调用为幂等 GET
  void panelStore.loadCertStatus()
  if (panelStore.configDetail === null) void panelStore.loadConfig()
})
</script>

<template>
  <n-card size="small">
    <template #header>
      <div class="head">
        <span class="title">{{ t('面板访问证书') }}</span>
        <n-tag v-if="httpsModeTag !== null" :type="httpsModeTag.tag" size="small" :bordered="false">
          {{ httpsModeTag.label }}
        </n-tag>
        <n-tooltip v-if="restartPending" trigger="hover">
          <template #trigger>
            <n-tag type="warning" size="small" :bordered="false">{{ t('待重启') }}</n-tag>
          </template>
          {{ restartTooltip }}
        </n-tooltip>
      </div>
    </template>

    <div v-if="cert === null && !certLoading" class="empty">{{ t('面板尚未配置证书') }}</div>
    <n-descriptions v-else :column="2" label-placement="left" bordered size="small">
      <n-descriptions-item :label="t('来源')">
        {{ cert !== null ? PANEL_CERT_SOURCE_TEXT[cert.source] : '—' }}
      </n-descriptions-item>
      <n-descriptions-item :label="t('与当前绑定域名是否相符')">
        <n-tag v-if="mismatch" type="error" size="small" :bordered="false">{{ t('不符') }}</n-tag>
        <n-tag v-else type="success" size="small" :bordered="false">{{ t('相符') }}</n-tag>
      </n-descriptions-item>
      <n-descriptions-item :label="t('覆盖域名')">
        <span class="mono">{{ domainsText }}</span>
      </n-descriptions-item>
      <n-descriptions-item :label="t('有效期至')">
        <span :class="{ expiring: expiringSoon }">{{ validityText }}</span>
        <n-tag v-if="expiringSoon" type="warning" size="small" :bordered="false" class="ml">
          {{ t('30 天内到期') }}
        </n-tag>
      </n-descriptions-item>
    </n-descriptions>

    <n-alert v-if="mismatch" type="warning" :closable="false" class="mismatch-alert">
      {{ mismatchBody }}
    </n-alert>
    <p v-if="requesting" class="wait-hint">{{ requestWaitHint }}</p>

    <div v-if="authStore.isAdmin" class="actions">
      <n-button
        v-if="mismatch"
        type="primary"
        :loading="requesting"
        @click="onRequest"
      >
        {{ t('为当前域名申请') }}
      </n-button>
      <n-button :disabled="requesting || detaching" @click="installShow = true">
        {{ t('安装已有证书') }}
      </n-button>
      <n-popconfirm v-if="cert !== null" @positive-click="onDetach">
        <template #trigger>
          <n-button type="error" ghost :loading="detaching" :disabled="requesting">
            {{ t('从面板解除') }}
          </n-button>
        </template>
        {{ detachConfirm }}
      </n-popconfirm>
    </div>

    <app-panel-cert-install-modal
      v-model:show="installShow"
      :bind-domain="bindDomain"
      @done="onInstallDone"
    />
  </n-card>
</template>

<style scoped>
.head {
  display: flex;
  align-items: center;
  gap: 8px;
}
.title {
  font-weight: 600;
}
.empty {
  font-size: 13px;
  opacity: 0.7;
  padding: 6px 0;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
.expiring {
  color: var(--dg-warn);
}
.ml {
  margin-left: 8px;
}
.mismatch-alert {
  margin-top: 10px;
}
.wait-hint {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--dg-warn);
}
.actions {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-top: 12px;
  flex-wrap: wrap;
}
</style>
