<script setup lang="ts">
/**
 * 「安装已有证书」弹窗（v0.7.0 补发 F3，api-panel-core.md v3.4 D-P26）——设置页 HTTPS 卡
 * 与网站管理证书页「面板访问证书」卡共用（D0 §4：只消费、不复制实现，故落共享组件）。
 * 数据源 = GET /sites/cert/list（网站管理证书清单跨模块消费），仅列 valid / expiring_soon 行；
 * 行级预禁与证书行「安装到面板」按钮同款规则（panelInstallRowState，Gate 1 W-07：
 * 已安装到面板 → 禁用 + tooltip；已绑定域名且证书不覆盖 → 禁用 + tooltip；
 * 未绑定域名 → 不按域名禁用，附说明）。服务端校验为权威（CERT_001 / PANEL_015 兜底分流）。
 * 「安装」按钮只弹确认框，确认后才发请求——一次点击一个写请求。
 */
import { computed, h, ref, watch } from 'vue'
import { NButton, NPopconfirm, NTag, NTooltip, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import type { VNode } from 'vue'
import { certDeployToPanel } from '@/api/panel'
import { certList } from '@/api/site'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { CERT_STATUS, dictItem } from '@/types/enums'
import {
  PANEL_CERT_INSTALL_TOAST,
  PANEL_INSTALL_NO_BIND_HINT,
  PANEL_INSTALL_ROW_CONFIRM_TEXT,
  certDomainsText,
  panelCertDeployDeniedText,
  panelInstallRowState
} from '@/types/panel'
import type { CertItem } from '@/types/site'
import { formatDateTime } from '@/utils/format'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  /** 面板当前绑定域名（certStatus.bindDomain；null/空 = 未绑定，不按域名预禁） */
  bindDomain: string | null
}>()

const emit = defineEmits<{
  /** 安装成功（调用方刷新面板证书状态 / 配置详情与证书清单） */
  done: []
}>()

const message = useMessage()
const loading = ref(false)
const rows = ref<CertItem[]>([])
/** 正在安装 / 安装失败重试时记录的行（PANEL_015 按发起行判两态文案） */
const activeRow = ref<CertItem | null>(null)
const installing = ref(false)

const unboundHint = computed(() => props.bindDomain === null || props.bindDomain === '')

async function load(): Promise<void> {
  loading.value = true
  try {
    const data = await certList()
    rows.value = data.items.filter((c) => c.status === 'valid' || c.status === 'expiring_soon')
  } catch {
    // 拦截器已提示；保留空态
    rows.value = []
  } finally {
    loading.value = false
  }
}

watch(show, (v) => {
  if (v) {
    rows.value = []
    activeRow.value = null
    void load()
  }
})

async function onInstall(row: CertItem): Promise<void> {
  if (installing.value) return
  installing.value = true
  activeRow.value = row
  try {
    await certDeployToPanel({ certId: row.id })
    message.success(t(PANEL_CERT_INSTALL_TOAST))
    show.value = false
    emit('done')
  } catch (e) {
    if (e instanceof ApiError && e.is('CERT_001')) {
      message.error(t('证书不存在，请刷新后重试'))
      await load()
      return
    }
    if (e instanceof ApiError && e.is('PANEL_015')) {
      // 两态单句按发起行判态（Gate 1 W-07：不依赖 data 两值非空；bindDomain=null 不会出现不符态）
      message.error(panelCertDeployDeniedText(row, props.bindDomain))
      return
    }
    // 其余码（AUTH_008 等）由拦截器统一提示
  } finally {
    installing.value = false
  }
}

const columns = computed<DataTableColumns<CertItem>>(() => [
  {
    title: t('证书'),
    key: 'primaryDomain',
    render: (row): VNode => {
      const text = t('{domain}（{domains}）', { domain: row.primaryDomain, domains: certDomainsText(row.domains) })
      return h(NTooltip, null, {
        trigger: () => h('span', { class: 'cert-name' }, row.primaryDomain),
        default: () => text
      })
    }
  },
  {
    title: t('状态'),
    key: 'status',
    width: 96,
    render: (row) =>
      h(
        NTag,
        { size: 'small', bordered: false, type: dictItem(CERT_STATUS, row.status).tag },
        { default: () => dictItem(CERT_STATUS, row.status).label }
      )
  },
  {
    title: t('有效期至'),
    key: 'notAfter',
    width: 150,
    render: (row) => formatDateTime(row.notAfter ?? null)
  },
  {
    title: t('操作'),
    key: 'actions',
    width: 92,
    render: (row) => {
      const state = panelInstallRowState(row, props.bindDomain)
      const btn = h(
        NButton,
        {
          size: 'small',
          type: 'primary',
          ghost: true,
          disabled: state.disabled || installing.value,
          loading: installing.value && activeRow.value?.id === row.id
        },
        { default: () => t('安装') }
      )
      const trigger =
        state.tooltip !== null
          ? h(NTooltip, null, {
              trigger: () => h('span', { class: 'btn-holder' }, [btn]),
              default: () => state.tooltip ?? ''
            })
          : btn
      // 确认类按钮不自带执行：点「安装」只弹确认框，确认后才发一个写请求
      return h(
        NPopconfirm,
        { onPositiveClick: () => void onInstall(row) },
        { trigger: () => trigger, default: () => t(PANEL_INSTALL_ROW_CONFIRM_TEXT) }
      )
    }
  }
])
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    :title="t('安装已有证书')"
    style="width: 600px"
    :mask-closable="false"
    @update:show="(v: boolean) => (show = v)"
  >
    <n-alert v-if="unboundHint" type="info" :closable="false" class="hint-alert">
      {{ t(PANEL_INSTALL_NO_BIND_HINT) }}
    </n-alert>
    <p v-else class="hint">
      {{ t('面板已绑定域名 {domain}。只有覆盖该域名且状态为有效或即将到期的证书可以安装。', { domain: bindDomain ?? '' }) }}
    </p>
    <n-data-table
      :columns="columns"
      :data="rows"
      :loading="loading"
      :row-key="(row: CertItem) => row.id"
      size="small"
    >
      <template #empty>
        <n-empty :description="t('没有可安装的证书（仅有效或即将到期的证书可安装）')" class="empty" />
      </template>
    </n-data-table>
    <template #footer>
      <div class="footer">
        <n-button :disabled="installing" @click="show = false">{{ t('关闭') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.hint-alert {
  margin-bottom: 10px;
}
.hint {
  margin: 0 0 10px;
  font-size: 12px;
  opacity: 0.65;
}
.cert-name {
  word-break: break-all;
}
.btn-holder {
  display: inline-block;
}
.empty {
  padding: 20px 0;
}
.footer {
  display: flex;
  justify-content: flex-end;
}
</style>
