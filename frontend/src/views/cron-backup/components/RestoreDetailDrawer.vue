<script setup lang="ts">
/**
 * 还原详情 Drawer（PageSpec admin v1.4 第 6 节；NDrawer 右侧宽 640px，两角色可见）+ 回退确认 Modal。
 * 三 Card：
 *   还原信息（状态 Tag，running 附 5s 轮询提示；方式 Tag=手动还原 / 回退自 #{rollbackOf}；任务名快照、
 *   来源执行记录、发起人、起止时间、耗时；failure NAlert error；partial NAlert warning——已还原的源不自动撤回）；
 *   逐源结果（序号 / 源〔类型 Tag + 引擎显示名 + 引用〕/ 产物 / 状态 Tag〔restore_item_status，running 附 loading〕/
 *   原因；行内展开快照信息：大小 + 状态〔可用 / 已删除 / 已过期〕+ 恢复去向〔站点目录原路径 / 原实例原库〕）；
 *   恢复前快照（说明灰字；canRollback → 「回退到还原前」主按钮；存在可用快照 → 「删除快照」次按钮 NPopconfirm；
 *   running 两按钮均不渲染；无可用快照 → 灰字）。
 * readonly 负空间（readonly v1.2）：可看还原记录与详情，无回退 / 删除快照入口（写按钮整列不渲染）。
 *
 * 回退确认 Modal（restoreRollback；NModal 520px）：说明 + 可回退源清单（仅 snapshot.state=available）+ 输入要回退的
 * 还原记录编号强确认（≠ restoreRunId 时「确认回退」禁用，不提供「不再询问」）。
 * 错误处置：CB_012 → 输入框字段错误（Modal 不关闭）；CB_014 → warning 并关闭 Modal、重拉详情（快照已不可用）；
 * CB_013 → warning（Modal 保留）；CB_010 → warning + 关闭 + 重拉列表。
 *
 * 轮询纪律（PageSpec 第 2 节纪律表）：Drawer 打开且 status=running → 每 5s 轮询 restoreDetail，转终态即停
 * （store 刷新一次 restoreList）；document.hidden 暂停、恢复可见且条件仍满足则恢复；关闭即停；
 * 组件卸载 onUnmounted 清理定时器与监听（frontend-rules §4.5 配对）。
 */
import { computed, h, onMounted, onUnmounted, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton, NPopconfirm, NSpin, NTag } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { restoreRollback, restoreSnapshotDelete } from '@/api/cron'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useCronStore } from '@/stores/cron'
import { BACKUP_SOURCE_TYPE, RESTORE_ITEM_STATUS, RESTORE_RUN_STATUS, dictItem } from '@/types/enums'
import type { DictItem } from '@/types/enums'
import {
  CB_ERROR_TEXT,
  confirmIdMatches,
  restoreConfirmMismatchText,
  restoreSnapshotStateText
} from '@/types/cron'
import type { BackupRestoreDetailData, RestoreDetailSource } from '@/types/cron'
import { engineDisplayLabel, sourceRefText } from '@/utils/cronback'
import { formatBytes, formatDateTime, formatDurationMs } from '@/utils/format'

/** Drawer 轮询节奏（PageSpec 第 2 节纪律表：每 5s；转终态即停/关闭即停） */
const POLL_MS = 5_000

const store = useCronStore()
const authStore = useAuthStore()
const message = useMessage()

const show = defineModel<boolean>('show', { default: false })

const detail = computed<BackupRestoreDetailData | null>(() => store.restoreDetail)
const running = computed(() => detail.value?.status === 'running')

const statusDict = computed(() =>
  detail.value === null ? null : dictItem(RESTORE_RUN_STATUS, detail.value.status)
)

/** 方式 Tag（局部常量，PageSpec 第 3 节：rollbackOf=null → 手动还原 gray；非空 → 回退自 #{rollbackOf} blue） */
const rollbackOf = computed(() => detail.value?.rollbackOf ?? null)

/** 存在可用快照的源（「删除快照」入口判定；canRollback 另要求终态） */
const availableSnapshots = computed(() =>
  (detail.value?.sources ?? []).filter((s) => s.snapshot !== null && s.snapshot.state === 'available')
)

const snapshotBusy = computed(() =>
  detail.value === null ? false : store.isInFlight(`restore-snapdel:${detail.value.id}`)
)
const rollbackBusy = computed(() =>
  detail.value === null ? false : store.isInFlight(`restore-rollback:${detail.value.id}`)
)

/** ---- 轮询（组件持有定时器；store 提供数据通道与转终态列表刷新） ---- */
let pollTimer: ReturnType<typeof setInterval> | null = null

function pollShouldRun(): boolean {
  return show.value && running.value
}

function startPolling(): void {
  if (pollTimer !== null) return
  pollTimer = setInterval(() => {
    void store.loadRestoreDetail()
  }, POLL_MS)
}

function stopPolling(): void {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

watch(show, (v) => {
  if (!v) {
    stopPolling() // Drawer 关闭立即停（无残留定时器）
    store.closeRestoreRollback()
  } else if (pollShouldRun()) {
    startPolling()
  }
})

watch(running, (isRunning) => {
  if (isRunning && pollShouldRun()) startPolling()
  else stopPolling() // 转终态即停（store 已在 loadRestoreDetail 内刷新一次 restoreList）
})

/** 页面可见性：隐藏暂停、恢复且条件仍满足则恢复（PageSpec 第 2 节纪律表） */
function onVisibility(): void {
  if (document.hidden) stopPolling()
  else if (pollShouldRun()) startPolling()
}

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibility)
  if (pollShouldRun()) startPolling()
})

onUnmounted(() => {
  stopPolling()
  document.removeEventListener('visibilitychange', onVisibility)
})

/** CB_010 文案提示（store 已关 Drawer+重拉列表；store 无 Message 上下文） */
watch(
  () => store.restoreDetailError,
  (text) => {
    if (text !== null) {
      message.warning(text)
      store.clearRestoreDetailError()
    }
  }
)

/** ---- 逐源结果表 ---- */

function sourceRef(s: RestoreDetailSource): string {
  const ref = sourceRefText(s.ref)
  return ref === '' ? '—' : ref
}

/** 恢复去向（逐源行展开）：站点目录 → 原路径；数据库 → 原实例原库（MongoDB 整实例为「·全部库」） */
function restoreTargetText(s: RestoreDetailSource): string {
  if (s.type === 'site_dir') {
    return t('恢复到原路径 {path}', { path: s.path ?? s.ref })
  }
  const instance = s.instanceName ?? (s.instanceId !== null && s.instanceId !== undefined ? t('实例 #{id}', { id: s.instanceId }) : '—')
  const db = s.database ?? null
  const target = db === null ? t('{base}·全部库', { base: instance }) : `${instance}·${db}`
  return t('导入到原实例原库 {target}', { target })
}

/** 快照状态 Tag（可用=green / 已删除·已过期=gray；未知值原样呈现） */
function snapshotTag(snapshot: NonNullable<RestoreDetailSource['snapshot']>): ReturnType<typeof h> {
  const state = snapshot.state
  return h(
    NTag,
    { type: state === 'available' ? 'success' : 'default', size: 'small', bordered: false },
    { default: () => restoreSnapshotStateText(state) }
  )
}

/** 逐源行展开内容：快照状态与大小 + 恢复去向（站点目录原路径 / 原实例原库） */
function renderExpand(row: RestoreDetailSource): ReturnType<typeof h> {
  return h('div', { class: 'expand-content' }, [
    row.snapshot === null
      ? h('span', { class: 'meta' }, t('该源没有快照信息'))
      : h('span', { class: 'snapshot-line' }, [
          snapshotTag(row.snapshot),
          h('span', { class: 'meta' }, t('快照 {size}', { size: formatBytes(row.snapshot.size) }))
        ]),
    h('span', { class: 'meta' }, restoreTargetText(row))
  ])
}

const sourceColumns = computed<DataTableColumns<RestoreDetailSource>>(() => [
  { type: 'expand', renderExpand },
  { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
  {
    title: t('源'),
    key: 'source',
    render: (row) => {
      const dict: DictItem = dictItem(BACKUP_SOURCE_TYPE, row.type)
      return h('span', { class: 'src-cell' }, [
        h(NTag, { type: dict.tag, size: 'small', bordered: false }, { default: () => dict.label }),
        row.type === 'database' && row.engine !== null
          ? h('span', { class: 'meta' }, engineDisplayLabel(row.engine) ?? '')
          : null,
        h('span', { class: 'mono' }, sourceRef(row))
      ])
    }
  },
  {
    title: t('产物'),
    key: 'artifact',
    width: 180,
    render: (row) =>
      h('span', { class: 'artifact-cell' }, [
        h('span', { class: 'mono' }, row.artifact?.name ?? '—'),
        h('span', { class: 'meta' }, formatBytes(row.artifact?.size ?? null))
      ])
  },
  {
    title: t('状态'),
    key: 'status',
    width: 100,
    render: (row) => {
      const dict: DictItem = dictItem(RESTORE_ITEM_STATUS, row.status)
      return h('div', { class: 'status-cell' }, [
        h(NTag, { type: dict.tag, size: 'small', bordered: false }, { default: () => dict.label }),
        row.status === 'running' ? h(NSpin, { size: 12 }) : null
      ])
    }
  },
  {
    title: t('原因'),
    key: 'error',
    ellipsis: { tooltip: true },
    render: (row) =>
      row.error === null || row.error === ''
        ? h('span', { class: 'muted' }, '—')
        : h('span', { class: 'failed' }, row.error)
  }
])

function sourceRowKey(row: RestoreDetailSource): number {
  return row.index
}

/** ---- 恢复前快照动作（admin 专属） ---- */

function openRollback(): void {
  if (detail.value === null || rollbackBusy.value) return
  store.openRestoreRollback()
}

const rollbackInput = computed<string>({
  get: () => store.restoreRollbackConfirm,
  set: (v) => store.setRestoreRollbackConfirm(v)
})

const rollbackModalShow = computed<boolean>({
  get: () => store.restoreRollbackOpen,
  set: (v) => {
    if (!v && !rollbackBusy.value) store.closeRestoreRollback()
  }
})

const rollbackMatched = computed(() =>
  detail.value !== null && confirmIdMatches(store.restoreRollbackConfirm, detail.value.id)
)

async function onConfirmRollback(): Promise<void> {
  const d = detail.value
  if (d === null || rollbackBusy.value) return
  const key = `restore-rollback:${d.id}`
  store.setInFlight(key)
  try {
    const { restoreRunId } = await restoreRollback({
      restoreRunId: d.id,
      confirmRestoreRunId: d.id
    })
    message.success(t('已开始回退（还原记录 #{id}）', { id: restoreRunId }))
    store.closeRestoreRollback()
    void store.loadRestores() // 新记录 rollbackOf 指向本记录
    store.markRestoreHighlight(restoreRunId)
    void store.loadRestoreDetail() // 原记录的快照状态与回退入口随之刷新
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('CB_012')) {
      store.setRestoreRollbackError(restoreConfirmMismatchText('rollback'))
      return
    }
    if (e.is('CB_014')) {
      message.warning(CB_ERROR_TEXT['CB_014'])
      store.closeRestoreRollback()
      void store.loadRestoreDetail()
      return
    }
    if (e.is('CB_013') || e.is('CB_010')) {
      // CB_013：已有还原进行中，Modal 保留；CB_010：记录不存在（store 通道已关 Drawer 时不会走到这里）
      message.warning(CB_ERROR_TEXT[e.code])
      if (e.is('CB_010')) store.closeRestoreRollback()
    }
    // 其余错误拦截器统一提示
  } finally {
    store.releaseInFlight(key)
  }
}

async function onDeleteSnapshot(): Promise<void> {
  const d = detail.value
  if (d === null) return
  const key = `restore-snapdel:${d.id}`
  store.setInFlight(key)
  try {
    const { removed } = await restoreSnapshotDelete({ restoreRunId: d.id })
    if (removed > 0) message.success(t('已删除恢复前快照（{removed} 个）', { removed }))
    else message.info(t('没有可删除的快照'))
    void store.loadRestoreDetail() // 快照状态转 deleted、回退入口随之消失
  } catch (e) {
    if (e instanceof ApiError && (e.is('CB_013') || e.is('CB_014') || e.is('CB_010'))) {
      message.warning(CB_ERROR_TEXT[e.code])
    }
    // 其余错误拦截器统一提示
  } finally {
    store.releaseInFlight(key)
  }
}
</script>

<template>
  <div>
    <n-drawer v-model:show="show" :width="640" placement="right">
      <n-drawer-content
        :title="t('还原详情 #{id}', { id: detail?.id ?? '…' })"
        closable
        :native-scrollbar="false"
      >
        <template v-if="detail !== null">
          <!-- Card 1 还原信息 -->
          <n-card size="small" :title="t('还原信息')" class="detail-card">
            <div class="info-row">
              <span class="label">{{ t('状态') }}</span>
              <n-tag v-if="statusDict !== null" :type="statusDict.tag" size="small" :bordered="false">
                {{ statusDict.label }}
              </n-tag>
              <span v-if="running" class="meta">
                <n-spin :size="12" class="inline-spin" /> {{ t('每 5 秒自动刷新') }}
              </span>
            </div>
            <div class="info-row">
              <span class="label">{{ t('方式') }}</span>
              <n-tag
                :type="rollbackOf === null ? 'default' : 'info'"
                size="small"
                :bordered="false"
              >
                {{
                  rollbackOf === null
                    ? t('手动还原')
                    : t('回退自 #{id}', { id: rollbackOf })
                }}
              </n-tag>
            </div>
            <div class="info-row">
              <span class="label">{{ t('任务') }}</span>
              <span>{{ detail.jobName }}</span>
            </div>
            <div class="info-row">
              <span class="label">{{ t('来源执行') }}</span>
              <span class="mono">#{{ detail.runId }}</span>
            </div>
            <div class="info-row">
              <span class="label">{{ t('发起人') }}</span>
              <span>{{ detail.requestedBy }}</span>
            </div>
            <div class="info-row">
              <span class="label">{{ t('开始时间') }}</span>
              <span>{{ formatDateTime(detail.startedAt) }}</span>
            </div>
            <div class="info-row">
              <span class="label">{{ t('结束时间') }}</span>
              <span>{{ formatDateTime(detail.finishedAt) }}</span>
            </div>
            <div class="info-row">
              <span class="label">{{ t('耗时') }}</span>
              <span>{{ running ? '—' : formatDurationMs(detail.durationMs) }}</span>
            </div>
            <n-alert v-if="detail.status === 'failure'" type="error" class="inline-alert">
              {{ t('还原失败：{reason}', { reason: detail.errorMessage ?? t('未知原因') }) }}
            </n-alert>
            <n-alert v-else-if="detail.status === 'partial'" type="warning" class="inline-alert">
              {{ t('部分源未能还原。已还原的源不会自动撤回，请逐源查看原因') }}
            </n-alert>
          </n-card>

          <!-- Card 2 逐源结果（行内展开快照信息与恢复去向） -->
          <n-card size="small" :title="t('逐源结果')" class="detail-card">
            <n-data-table
              size="small"
              :columns="sourceColumns"
              :data="detail.sources"
              :row-key="sourceRowKey"
            />
          </n-card>

          <!-- Card 3 恢复前快照（admin 写入口；readonly 负空间：按钮不渲染） -->
          <n-card size="small" :title="t('恢复前快照')" class="detail-card">
            <p class="meta note">
              {{ t('还原前为每个源创建的快照，保留 7 天，到期自动清理；回退=以快照为来源再还原一次（生成一条新的还原记录）') }}
            </p>
            <div v-if="running" class="meta">{{ t('还原进行中，结束后可回退或删除快照') }}</div>
            <template v-else>
              <div v-if="authStore.isAdmin" class="snapshot-actions">
                <n-button
                  v-if="detail.canRollback"
                  type="primary"
                  :loading="rollbackBusy"
                  :disabled="snapshotBusy"
                  @click="openRollback"
                >
                  {{ t('回退到还原前') }}
                </n-button>
                <n-popconfirm
                  v-if="availableSnapshots.length > 0"
                  @positive-click="onDeleteSnapshot"
                >
                  <template #trigger>
                    <n-button
                      :loading="snapshotBusy"
                      :disabled="rollbackBusy"
                    >
                      {{ t('删除快照') }}
                    </n-button>
                  </template>
                  {{ t('删除后该记录将无法回退。确认删除？') }}
                </n-popconfirm>
              </div>
              <div v-if="!detail.snapshotAvailable" class="meta">
                {{ t('没有可用的恢复前快照') }}
              </div>
            </template>
          </n-card>
        </template>
        <div v-else class="loading-block">
          <n-spin size="small" />
          <span class="meta">{{ t('加载还原详情…') }}</span>
        </div>
      </n-drawer-content>
    </n-drawer>

    <!-- 回退确认 Modal（admin 专属；输入要回退的还原记录编号强确认） -->
    <n-modal
      v-model:show="rollbackModalShow"
      preset="card"
      :title="t('回退到还原前 — 还原记录 #{id}', { id: detail?.id ?? '…' })"
      style="width: 520px"
      :mask-closable="!rollbackBusy"
      :closable="!rollbackBusy"
    >
      <n-alert type="warning" class="inline-alert">
        {{ t('将以恢复前快照覆盖各源当前位置的数据，并生成一条新的还原记录。可用快照的源都会回退，不可逐源选择。') }}
      </n-alert>
      <div class="meta list-title">{{ t('将回退的源') }}</div>
      <ul class="plain-list">
        <li v-for="s in availableSnapshots" :key="s.index">
          <span class="mono">{{ sourceRef(s) }}</span>
          <span class="meta list-meta">{{ formatBytes(s.snapshot?.size ?? null) }}</span>
        </li>
      </ul>
      <div class="confirm-field">
        <n-input
          v-model:value="rollbackInput"
          class="mono-input"
          :placeholder="t('输入要回退的还原记录编号 #{id}', { id: detail?.id ?? '' })"
          :disabled="rollbackBusy"
          :status="store.restoreRollbackError === null ? undefined : 'error'"
        />
        <div v-if="store.restoreRollbackError !== null" class="field-error">
          {{ store.restoreRollbackError }}
        </div>
      </div>
      <template #footer>
        <div class="modal-footer">
          <n-button :disabled="rollbackBusy" @click="store.closeRestoreRollback()">{{ t('取消') }}</n-button>
          <n-button
            type="primary"
            :disabled="!rollbackMatched || rollbackBusy"
            :loading="rollbackBusy"
            @click="onConfirmRollback"
          >
            {{ t('确认回退') }}
          </n-button>
        </div>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.detail-card {
  margin-bottom: 12px;
}
.info-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 2px 0;
  flex-wrap: wrap;
}
.label {
  font-size: 12px;
  opacity: 0.6;
  min-width: 64px;
}
.meta,
.muted {
  font-size: 12px;
  opacity: 0.6;
}
/* 表格列 render / 展开行里的元素由 NDataTable 渲染（不带本组件 scope 属性），样式一律经 :deep 下钻 */
:deep(.mono) {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
:deep(.src-cell),
:deep(.status-cell),
:deep(.artifact-cell) {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
:deep(.failed) {
  color: var(--dg-stop);
}
:deep(.meta) {
  font-size: 12px;
  opacity: 0.6;
}
:deep(.expand-content) {
  padding: 4px 0 4px 12px;
  font-size: 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
:deep(.snapshot-line) {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.inline-alert {
  margin-top: 10px;
}
.inline-spin {
  display: inline-flex;
  vertical-align: middle;
}
.loading-block {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 0;
}
.note {
  margin: 0 0 10px;
  line-height: 1.6;
}
.snapshot-actions {
  display: flex;
  gap: 12px;
}
.plain-list {
  margin: 0 0 12px;
  padding-left: 18px;
}
.list-title {
  margin: 12px 0 6px;
}
.list-meta {
  margin-left: 8px;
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
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
