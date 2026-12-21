<script setup lang="ts">
/**
 * 还原向导（PageSpec admin v1.4 5.4；NDrawer 右侧宽 640px，admin 专属——readonly 不渲染宿主）。
 * 入口=执行详情 Drawer「还原此备份」（页面关闭执行详情后 store.openRestoreWizard 打开本向导）。
 * 两步（NSteps）：
 *   ① 预览与选择：打开即 restorePreview（骨架 loading）；restorable=false → 阻断项 NAlert error
 *      逐条列出 +「重新检查」重拉、「下一步」禁用；提醒项 NAlert warning 可继续；源清单勾选列
 *      默认全选（产物或原位置不可用的行禁用并 tooltip 说明）；还原说明与空间/耗时灰字。
 *   ② 确认并开始：NDescriptions 汇总 + NAlert warning + 输入执行记录编号强确认（去首尾空白、
 *      可带前导 #；不匹配则「开始还原」禁用；不提供「不再询问」，api D-21）→ restoreExecute
 *      `{runId, confirmRunId, sources?}`（全选时省略 sources）→ message「已开始还原（还原记录 #id）」
 *      + 关闭向导 + emit('started')（页面切到「还原记录」Tab 重拉并高亮新行）。
 * 错误处置（PageSpec 第 1 节 / 第 2 节纪律表）：CB_012 → 确认输入框字段错误（向导不关闭）；
 * CB_013 / CB_015 → message.warning + 回到 step 1 重拉预览（预检结论不缓存，实况可能已变）；
 * CB_001（sources 越界）→ warning；CB_007 / CB_011 → warning + 关闭向导。
 * 预检失败（CB_007 / CB_011）经 store.restoreWizardError 通道在此提示（store 无 Message 上下文）。
 * 在途互斥：提交期间向导内全部按钮禁用（inFlight 前缀键 restore-execute:{runId}）。
 */
import { computed, h, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { restoreExecute } from '@/api/cron'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useCronStore } from '@/stores/cron'
import { BACKUP_SOURCE_TYPE, dictItem } from '@/types/enums'
import type { DictItem } from '@/types/enums'
import {
  CB_ERROR_TEXT,
  confirmIdMatches,
  formatSecondsHuman,
  restoreConfirmMismatchText,
  restoreSourceDisabledReason,
  restoreSourceSelectable
} from '@/types/cron'
import type { BackupRestorePreviewData, RestorePreviewSource } from '@/types/cron'
import { engineDisplayLabel, sourceRefText } from '@/utils/cronback'
import { formatBytes, formatDateTime } from '@/utils/format'

const emit = defineEmits<{
  /** 受理成功：页面切到「还原记录」Tab 重拉并高亮新记录（第 2 节纪律表） */
  (e: 'started', restoreRunId: number): void
}>()

const store = useCronStore()
const message = useMessage()

const wizard = computed(() => store.restoreWizard)
const preview = computed<BackupRestorePreviewData | null>(() => wizard.value?.preview ?? null)
const show = computed(() => wizard.value !== null)
const submitting = computed(() =>
  wizard.value === null ? false : store.isInFlight(`restore-execute:${wizard.value.runId}`)
)

const title = computed(() =>
  wizard.value === null
    ? t('还原备份')
    : t('还原备份 — {name} · 执行记录 #{id}', { name: wizard.value.jobName, id: wizard.value.runId })
)

/** 阻断项全量列出（一次看全，不逐项试探） */
const blockers = computed(() => preview.value?.blockers ?? [])
const warnings = computed(() => preview.value?.warnings ?? [])
const sources = computed<RestorePreviewSource[]>(() => preview.value?.sources ?? [])

/** 可选源数（产物与原位置均可用）；已选至少 1 项才可继续 */
const selectableCount = computed(() => sources.value.filter((s) => restoreSourceSelectable(s)).length)
const selectedCount = computed(() => wizard.value?.selectedSourceIds.length ?? 0)

/** step 1「下一步」可用：预检通过 + 已选至少 1 项 */
const canNext = computed(() => preview.value !== null && preview.value.restorable && selectedCount.value > 0)

/** step 2 强确认：输入值（去首尾空白、可带前导 #）与执行记录编号一致 */
const confirmInput = computed<string>({
  get: () => wizard.value?.confirmInput ?? '',
  set: (v) => store.setRestoreConfirmInput(v)
})
const confirmMatched = computed(() =>
  wizard.value !== null && confirmIdMatches(wizard.value.confirmInput, wizard.value.runId)
)

/** 是否全选（全选时提交省略 sources 数组，api 4.4.4） */
const allSelected = computed(() => selectedCount.value > 0 && selectedCount.value === selectableCount.value)

/** 已选源清单（step 2 汇总逐项一行） */
const selectedSources = computed(() =>
  sources.value.filter((s) => wizard.value?.selectedSourceIds.includes(s.index) ?? false)
)

/** 备份开始时间（打开向导时自执行详情快照——预检响应不含该字段，不另行请求） */
const startedAtText = computed(() => formatDateTime(wizard.value?.startedAt ?? null))

/** 预检失败（CB_007 来源记录消失 / CB_011 不可还原）：store 已关向导，此处提示 */
watch(
  () => store.restoreWizardError,
  (text) => {
    if (text !== null) {
      message.warning(text)
      store.clearRestoreWizardError()
    }
  }
)

function sourceRef(source: RestorePreviewSource): string {
  const ref = sourceRefText(source.ref)
  return ref === '' ? '—' : ref
}

/** 可用性 Tag：可用（green）/ 不可用（error） */
function availabilityTag(ok: boolean): ReturnType<typeof h> {
  return h(
    NTag,
    { type: ok ? 'success' : 'error', size: 'small', bordered: false },
    { default: () => (ok ? t('可用') : t('不可用')) }
  )
}

/** 可用性单元格：不可用时 tooltip 说明原因（产物缺失 / 原位置不可用） */
function availabilityCell(row: RestorePreviewSource, kind: 'artifact' | 'target'): ReturnType<typeof h> {
  const ok = kind === 'artifact' ? row.artifactAvailable !== false : row.targetAvailable !== false
  if (ok) return availabilityTag(true)
  return h(NTooltip, null, {
    trigger: () => availabilityTag(false),
    default: () => restoreSourceDisabledReason(row) ?? t('不可用')
  })
}

const sourceColumns = computed<DataTableColumns<RestorePreviewSource>>(() => [
  {
    type: 'selection',
    disabled: (row) => !restoreSourceSelectable(row)
  },
  {
    title: t('类型'),
    key: 'type',
    width: 90,
    render: (row) => {
      const dict: DictItem = dictItem(BACKUP_SOURCE_TYPE, row.type)
      return h(NTag, { type: dict.tag, size: 'small', bordered: false }, { default: () => dict.label })
    }
  },
  {
    title: t('源'),
    key: 'ref',
    render: (row) =>
      h('span', { class: 'src-cell' }, [
        row.type === 'database' && row.engine !== null
          ? h('span', { class: 'meta' }, engineDisplayLabel(row.engine) ?? '')
          : null,
        h('span', { class: 'mono' }, sourceRef(row))
      ])
  },
  {
    title: t('产物可用'),
    key: 'artifactAvailable',
    width: 92,
    render: (row) => availabilityCell(row, 'artifact')
  },
  {
    title: t('原位置可用'),
    key: 'targetAvailable',
    width: 100,
    render: (row) => availabilityCell(row, 'target')
  }
])

function rowKey(row: RestorePreviewSource): number {
  return row.index
}

function rowClass(row: RestorePreviewSource): string {
  return restoreSourceSelectable(row) ? '' : 'row-disabled'
}

function onCancel(): void {
  if (submitting.value) return
  store.closeRestoreWizard()
}

function onRecheck(): void {
  if (submitting.value) return
  store.setRestoreWizardStep(1)
  void store.loadRestorePreview()
}

function onNext(): void {
  if (!canNext.value || submitting.value) return
  store.setRestoreWizardStep(2)
}

function onPrev(): void {
  if (submitting.value) return
  store.setRestoreWizardStep(1)
}

async function onStart(): Promise<void> {
  const w = wizard.value
  if (w === null || submitting.value) return
  if (!confirmIdMatches(w.confirmInput, w.runId)) {
    store.setRestoreConfirmError(restoreConfirmMismatchText('execute'))
    return
  }
  const key = `restore-execute:${w.runId}`
  store.setInFlight(key)
  try {
    const { restoreRunId } = await restoreExecute({
      runId: w.runId,
      confirmRunId: w.runId,
      // 全选时省略 sources（缺省=全部源）
      ...(allSelected.value ? {} : { sources: w.selectedSourceIds })
    })
    message.success(t('已开始还原（还原记录 #{id}）', { id: restoreRunId }))
    store.closeRestoreWizard()
    emit('started', restoreRunId)
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('CB_012')) {
      store.setRestoreConfirmError(restoreConfirmMismatchText('execute'))
      return
    }
    if (e.is('CB_013') || e.is('CB_015')) {
      // 实况可能已变（互斥 / 落点与空间按执行时刻再校验）：回到 step 1 重拉预检
      message.warning(CB_ERROR_TEXT[e.code])
      onRecheck()
      return
    }
    if (e.is('CB_007') || e.is('CB_011')) {
      message.warning(CB_ERROR_TEXT[e.code])
      store.closeRestoreWizard()
      return
    }
    if (e.is('CB_001')) message.warning(CB_ERROR_TEXT['CB_001'])
    // 其余错误拦截器统一提示
  } finally {
    store.releaseInFlight(key)
  }
}

/** 空间与耗时灰字（估算值；缺失显示「—」） */
const spaceText = computed(() =>
  t('预计快照占用 {snapshot} · 数据目录可用 {free} · 预计耗时约 {duration}', {
    snapshot: formatBytes(preview.value?.snapshotSpaceBytes ?? null),
    free: formatBytes(preview.value?.freeSpaceBytes ?? null),
    duration: formatSecondsHuman(preview.value?.estimatedDurationSec ?? null)
  })
)
</script>

<template>
  <n-drawer
    :show="show"
    :width="640"
    placement="right"
    :mask-closable="!submitting"
    :close-on-esc="!submitting"
    @update:show="(v: boolean) => { if (!v) onCancel() }"
  >
    <n-drawer-content :title="title" :closable="!submitting" :native-scrollbar="false">
      <template v-if="wizard !== null">
        <n-steps :current="wizard.step" size="small" class="steps">
          <n-step :title="t('预览与选择')" />
          <n-step :title="t('确认并开始')" />
        </n-steps>

        <!-- step 1 预览与选择（打开即 restorePreview；骨架 loading） -->
        <template v-if="wizard.step === 1">
          <div v-if="wizard.previewLoading && preview === null" class="loading-block">
            <n-spin size="small" />
            <span class="meta">{{ t('正在检查还原条件…') }}</span>
          </div>
          <template v-else-if="preview !== null">
            <!-- 阻断项：restorable=false → 逐条列出，「下一步」禁用，「重新检查」重拉 -->
            <n-alert v-if="!preview.restorable" type="error" :title="t('当前不能还原')" class="block">
              <ul class="plain-list">
                <li v-for="(b, i) in blockers" :key="i">{{ b.message }}</li>
              </ul>
              <div class="alert-actions">
                <n-button size="small" :loading="wizard.previewLoading" :disabled="submitting" @click="onRecheck">
                  {{ t('重新检查') }}
                </n-button>
              </div>
            </n-alert>
            <!-- 提醒项：可继续 -->
            <n-alert v-if="warnings.length > 0" type="warning" class="block">
              <ul class="plain-list">
                <li v-for="(w, i) in warnings" :key="i">{{ w.message }}</li>
              </ul>
            </n-alert>

            <!-- 源清单：默认全选；产物或原位置不可用的行勾选禁用 -->
            <div class="section-title">{{ t('选择要还原的源') }}</div>
            <n-data-table
              size="small"
              :columns="sourceColumns"
              :data="sources"
              :row-key="rowKey"
              :row-class-name="rowClass"
              :checked-row-keys="wizard.selectedSourceIds"
              @update:checked-row-keys="(keys) => store.setRestoreSelectedIds(keys)"
            />

            <!-- 还原说明（灰字常驻） -->
            <p class="meta note">
              {{ t('将把所选源恢复到备份时的原位置（站点目录原路径、数据库原库）。还原前面板会先为每个源创建恢复前快照，保留 7 天，期间可回退；数据库还原会中断该库的当前连接；单个源最长执行 6 小时。') }}
            </p>
            <!-- 空间与耗时 -->
            <p class="meta note">{{ spaceText }}</p>
          </template>
          <div v-else class="loading-block">
            <n-button size="small" :disabled="submitting" @click="onRecheck">{{ t('重新检查') }}</n-button>
          </div>
        </template>

        <!-- step 2 确认并开始 -->
        <template v-else>
          <n-descriptions label-placement="left" :column="1" bordered size="small" class="block">
            <n-descriptions-item :label="t('任务')">{{ wizard.jobName }}</n-descriptions-item>
            <n-descriptions-item :label="t('执行记录')">{{ t('#{id}', { id: wizard.runId }) }}</n-descriptions-item>
            <n-descriptions-item :label="t('备份开始时间')">{{ startedAtText }}</n-descriptions-item>
            <n-descriptions-item :label="t('已选源')">
              <div v-for="s in selectedSources" :key="s.index" class="selected-row">{{ sourceRef(s) }}</div>
              <div class="meta">{{ t('共 {count} 项', { count: selectedCount }) }}</div>
            </n-descriptions-item>
          </n-descriptions>
          <n-alert type="warning" class="block">
            {{ t('还原将覆盖所选源当前位置的数据。请核对后输入执行记录编号继续。') }}
          </n-alert>
          <div class="confirm-field">
            <n-input
              v-model:value="confirmInput"
              class="mono-input"
              :placeholder="t('输入执行记录编号 #{id}', { id: wizard.runId })"
              :disabled="submitting"
              :status="wizard.confirmError === null ? undefined : 'error'"
            />
            <div v-if="wizard.confirmError !== null" class="field-error">{{ wizard.confirmError }}</div>
          </div>
        </template>
      </template>

      <template #footer>
        <div v-if="wizard !== null" class="footer">
          <template v-if="wizard.step === 1">
            <n-button :disabled="submitting" @click="onCancel">{{ t('取消') }}</n-button>
            <n-button type="primary" :disabled="!canNext || submitting" @click="onNext">
              {{ t('下一步') }}
            </n-button>
          </template>
          <template v-else>
            <n-button :disabled="submitting" @click="onPrev">{{ t('上一步') }}</n-button>
            <n-button :disabled="submitting" @click="onCancel">{{ t('取消') }}</n-button>
            <n-button type="primary" :disabled="!confirmMatched || submitting" :loading="submitting" @click="onStart">
              {{ t('开始还原') }}
            </n-button>
          </template>
        </div>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.steps {
  margin-bottom: 16px;
}
.block {
  margin-bottom: 12px;
}
.section-title {
  font-size: 13px;
  font-weight: 600;
  margin: 12px 0 8px;
}
.plain-list {
  margin: 0;
  padding-left: 18px;
}
.alert-actions {
  margin-top: 8px;
}
.note {
  margin: 12px 0 0;
  line-height: 1.6;
}
.meta {
  font-size: 12px;
  opacity: 0.65;
}
/* 表格列 render 里的元素由 NDataTable 渲染（不带本组件 scope 属性），样式一律经 :deep 下钻 */
:deep(.mono) {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
:deep(.src-cell) {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
:deep(.src-cell .meta) {
  font-size: 12px;
  opacity: 0.65;
}
.loading-block {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 0;
}
.confirm-field {
  margin-top: 12px;
}
.mono-input :deep(input) {
  font-family: var(--dg-font-mono);
}
.field-error {
  margin-top: 6px;
  font-size: 12px;
  color: var(--dg-stop);
}
.selected-row {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
:deep(.row-disabled td) {
  opacity: 0.55;
}
</style>
