<script setup lang="ts">
/**
 * 安全巡检页签（PageSpec admin 4.6 / readonly 4.6；api §4.5）：
 * 首次进入且本会话尚无扫描结果 → 自动 securityCheckScan() 一次；切回显示上次结果与 scannedAt（不自动重扫）；
 * 「重新扫描」两角色可用；汇总卡片（风险/提示/通过/无法判定 + scannedAt + unknown 提示）；
 * 巡检项表格（CheckItemTable，admin 可勾选 fixable 项）；admin「一键修复所选（n）」两步强确认
 * （可含 acknowledgeNoKeys）→ 响应 scan 整体替换 + 修复结果弹层（SECURITY_CHECK_FIX_RESULT 四态 + rolledBack）。
 * readonly 负空间：无选择列、无「一键修复所选（n）」按钮、无修复结果弹层。
 */
import { computed, h, onMounted, ref, watch } from 'vue'
import { NTag } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { securityCheckFix } from '@/api/security'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import { SECURITY_CHECK_FIX_RESULT, dictItem } from '@/types/enums'
import type {
  CheckFixItemResult,
  CheckFixResult,
  SecurityCheckId,
  SecurityCheckItem
} from '@/types/security'
import { formatDateTime } from '@/utils/format'
import { checkItemName } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from '../components/DangerConfirmModal.vue'
import CheckItemTable from '../components/CheckItemTable.vue'

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))
const action = useSecurityAction()

const unsupported = computed(
  () => store.platformUnsupported || store.scanError?.code === 'SEC_002'
)

const selected = ref<SecurityCheckId[]>([])

const items = computed<SecurityCheckItem[]>(() => store.scan?.items ?? [])
const summary = computed(() => store.scan?.summary ?? null)
const countMismatch = computed(() => store.scan !== null && items.value.length !== 12)

const SUMMARY_CARDS = [
  { key: 'risk', label: '风险', tag: 'error' },
  { key: 'info', label: '提示', tag: 'info' },
  { key: 'pass', label: '通过', tag: 'success' },
  { key: 'unknown', label: '无法判定', tag: 'default' }
] as const

function summaryCount(key: (typeof SUMMARY_CARDS)[number]['key']): number {
  const s = summary.value
  if (s === null) return 0
  return s[key]
}

function summaryUi(key: (typeof SUMMARY_CARDS)[number]['key']): {
  label: string
  tag: 'error' | 'info' | 'success' | 'default'
} {
  const card = SUMMARY_CARDS.find((c) => c.key === key)
  if (card === undefined) return { label: key, tag: 'default' }
  return { label: t(card.label), tag: card.tag }
}

watch(
  () => store.scan,
  (scan) => {
    if (scan === null) return
    const fixable = new Set<string>(scan.items.filter((it) => it.fixable).map((it) => it.id))
    selected.value = selected.value.filter((id) => fixable.has(id))
  }
)

function rescan(): void {
  void store.loadScan()
}

/* ---------------- 一键修复（admin） ---------------- */

const fixResultShow = ref(false)
const fixResults = ref<CheckFixItemResult[]>([])
const fixing = computed(() => action.submitting.value)

function onFix(): void {
  if (selected.value.length === 0 || store.scanLoading || action.submitting.value) return
  const ids = [...selected.value]
  void action.runWrite<CheckFixResult>({
    title: t('确认修复所选巡检项（{n} 项）', { n: ids.length }),
    submit: (confirmDanger, flags) =>
      securityCheckFix({
        items: ids,
        ...(confirmDanger ? { confirmDanger: true } : {}),
        ...(confirmDanger && flags.acknowledgeNoKeys === true ? { acknowledgeNoKeys: true } : {})
      }),
    scan: store.scan,
    onSuccess: (res) => {
      store.applyScan(res.scan)
      selected.value = []
      fixResults.value = res.results
      fixResultShow.value = true
      const succeeded = res.results.filter((r) => r.result === 'succeeded').length
      const skipped = res.results.filter((r) => r.result === 'skipped').length
      action.message.success(
        t('修复完成：成功 {succeeded} 项，跳过 {skipped} 项', { succeeded, skipped })
      )
    },
    refresh: async () => {
      await store.loadScan()
      selected.value = []
    }
  })
}

const fixColumns = computed<DataTableColumns<CheckFixItemResult>>(() => [
  {
    title: t('检查项'),
    key: 'id',
    width: 160,
    render: (row) => h('div', { class: 'sec-cell-wrap' }, checkItemName(store.scan, row.id))
  },
  {
    title: t('结果'),
    key: 'result',
    width: 110,
    render: (row) => {
      const item = dictItem(SECURITY_CHECK_FIX_RESULT, row.result)
      return h(NTag, { size: 'small', type: item.tag }, { default: () => item.label })
    }
  },
  {
    title: t('说明'),
    key: 'message',
    render: (row) => h('div', { class: 'sec-cell-wrap' }, row.message || '—')
  },
  {
    title: t('已回滚'),
    key: 'rolledBack',
    width: 90,
    render: (row) =>
      row.rolledBack
        ? h(NTag, { size: 'small', type: 'warning' }, { default: () => t('已回滚') })
        : '—'
  }
])

const unknownText = computed(() => {
  const n = summary.value?.unknown ?? 0
  return n > 0
    ? t('有 {n} 项无法判定，通常是依赖缺失或当前环境不支持，详见每项的「原因」列。', { n })
    : ''
})

onMounted(() => {
  if (!store.scanAttempted && !store.scanLoading) void store.loadScan()
})
</script>

<template>
  <div class="sec-tab-body">
    <n-result
      v-if="unsupported"
      status="error"
      :title="t('当前环境不支持安全巡检')"
      :description="store.platformReason ?? t('仅支持 Linux + systemd 环境')"
    />

    <template v-else>
      <!-- 加载失败 -->
      <n-alert v-if="store.scanError !== null" type="error" :title="t('安全巡检失败')">
        {{ store.scanError.message }}
        <span class="sec-alert-action">
          <n-button size="small" @click="rescan">{{ t('重试') }}</n-button>
        </span>
      </n-alert>

      <!-- 汇总卡片 -->
      <n-card size="small">
        <div class="sec-toolbar">
          <span class="sec-card-title">{{ t('安全基线巡检') }}</span>
          <span v-if="store.scan !== null" class="sec-muted">
            {{ t('扫描时间：{time}', { time: formatDateTime(store.scan.scannedAt) }) }}
          </span>
          <div class="sec-toolbar-spacer" />
          <n-button size="small" :loading="store.scanLoading" @click="rescan">
            {{ t('重新扫描') }}
          </n-button>
          <n-button
            v-if="canManage"
            type="primary"
            size="small"
            :loading="fixing"
            :disabled="selected.length === 0 || store.scanLoading || fixing || store.scan === null"
            @click="onFix"
          >
            {{ t('一键修复所选（{n}）', { n: selected.length }) }}
          </n-button>
        </div>

        <n-alert v-if="store.scanLoading" type="info" :show-icon="true" class="sec-block-top">
          <n-spin size="small" class="sec-inline-spin" />
          {{ t('正在检查 12 项安全基线…（可能需要几十秒）') }}
        </n-alert>

        <n-alert v-if="countMismatch && !store.scanLoading" type="warning" class="sec-block-top">
          {{ t('本次返回的巡检项数量与预期不同（{n}/12），可重新扫描。', { n: items.length }) }}
        </n-alert>

        <div v-if="store.scan !== null && !store.scanLoading" class="sec-summary-grid sec-block-top">
          <div v-for="card in SUMMARY_CARDS" :key="card.key" class="sec-summary-item">
            <div class="sec-summary-count">{{ summaryCount(card.key) }}</div>
            <n-tag size="small" :type="summaryUi(card.key).tag">{{ summaryUi(card.key).label }}</n-tag>
          </div>
        </div>

        <n-alert v-if="unknownText !== '' && !store.scanLoading" type="info" class="sec-block-top">
          {{ unknownText }}
        </n-alert>
      </n-card>

      <!-- 巡检项表格 -->
      <n-card :title="t('巡检项')" size="small">
        <n-alert v-if="store.scanError === null && store.scan === null && !store.scanLoading" type="info">
          {{ t('尚未扫描，请点击「重新扫描」。') }}
        </n-alert>
        <n-spin v-else-if="store.scan === null" :show="store.scanLoading" />
        <template v-else>
          <CheckItemTable
            v-if="items.length > 0"
            v-model:selected="selected"
            :items="items"
            :can-manage="canManage"
            :loading="store.scanLoading"
          />
          <n-empty v-else :description="t('没有返回巡检项，请重新扫描。')" />
        </template>
      </n-card>
    </template>

    <!-- 修复结果弹层 -->
    <n-modal v-model:show="fixResultShow" preset="card" :title="t('修复结果')" style="width: 600px">
      <n-data-table
        size="small"
        :columns="fixColumns"
        :data="fixResults"
        :scroll-x="560"
      />
      <div class="sec-muted sec-block-top">{{ t('以上为逐项结果，最新巡检状态已同步刷新。') }}</div>
      <template #footer>
        <div class="sec-modal-footer">
          <n-button type="primary" @click="fixResultShow = false">{{ t('知道了') }}</n-button>
        </div>
      </template>
    </n-modal>

    <DangerConfirmModal
      :state="action.confirmState"
      @confirm="action.confirmExecute"
      @cancel="action.cancelConfirm"
      @after-leave="action.resetConfirmState"
    />
  </div>
</template>

<style scoped>
.sec-tab-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sec-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.sec-toolbar-spacer {
  flex: 1;
}
.sec-card-title {
  font-size: 14px;
  font-weight: 600;
}
.sec-block-top {
  margin-top: 10px;
}
.sec-block-gap {
  margin-bottom: 10px;
}
.sec-inline-spin {
  margin-right: 8px;
}
.sec-summary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 12px;
}
.sec-summary-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-1);
}
.sec-summary-count {
  font-size: 22px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-cell-wrap {
  white-space: pre-wrap;
  word-break: break-word;
  line-height: 1.5;
}
.sec-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
