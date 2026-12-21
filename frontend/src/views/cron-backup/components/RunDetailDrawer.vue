<script setup lang="ts">
/**
 * 备份执行详情 Drawer（PageSpec 第 6 节；NDrawer 右侧宽 640px，两角色可见）。
 * 三 Card：执行信息（状态 Tag，running 附轮询提示）/ 备份源明细（类型 Tag+引用，
 * database 项前置引擎显示名〔v0.7：engine null=实例已移除；MongoDB 整实例 ref「·全部库」〕，
 * 失败源以 errorMessage 文本命中 red 标注——契约仅给文本摘要，前端按 ref 文本匹配）/
 * 产物清单（success 表+行内下载 admin 专属；failure NAlert；running NSpin）。
 * v0.8.1（PageSpec v1.4）：产物清单 Card 底部「还原此备份」主按钮（admin；status=success 且
 * detail.restorable=true）→ emit('restore') 由页面关闭本 Drawer 并打开还原向导；restorable=false
 * 且 success 时灰字说明远程 rsync 目标不可在面板内还原；restoreCount>0 时「已还原 n 次 · 查看记录」
 * 灰字链接 → emit('view-restores') 由页面切到「还原记录」Tab 并预填来源执行记录筛选。
 * 原「MongoDB 归档需在服务器上 mongorestore」提示删除（面板已支持还原，ADR-035）。
 *
 * 轮询纪律（PageSpec 第 2 节纪律表，api D-07 留 D4 落定）：Drawer 打开且
 * status=running → 每 5s 轮询 backupRunDetail，转终态即停（store 刷新一次列表）；
 * Drawer 关闭立即停；document.hidden 暂停、恢复可见且条件仍满足则恢复；
 * 组件卸载 onUnmounted 清理定时器与监听（frontend-rules §4.5 配对）。
 */
import { computed, h, onMounted, onUnmounted, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { backupRunDownload } from '@/api/cron'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useCronStore } from '@/stores/cron'
import { BACKUP_RUN_STATUS, BACKUP_SOURCE_TYPE, BACKUP_TRIGGER, dictItem } from '@/types/enums'
import type { DictItem } from '@/types/enums'
import { CB_ERROR_TEXT } from '@/types/cron'
import type { BackupRunDetailData, BackupRunFile } from '@/types/cron'
import { engineDisplayLabel, sourceRefText } from '@/utils/cronback'
import { formatBytes, formatDateTime, formatDurationMs } from '@/utils/format'

/** Drawer 轮询节奏（PageSpec 第 2 节纪律表：每 5s；转终态即停/关闭即停） */
const POLL_MS = 5_000

const emit = defineEmits<{
  /** 「还原此备份」：页面关闭执行详情 Drawer 并打开还原向导（PageSpec 5.4 入口） */
  (e: 'restore', payload: { runId: number; jobName: string; startedAt: string | null }): void
  /** 「已还原 n 次 · 查看记录」：页面切到还原记录 Tab 并预填来源执行记录筛选 */
  (e: 'view-restores', runId: number): void
}>()

const store = useCronStore()
const authStore = useAuthStore()
const message = useMessage()

const show = defineModel<boolean>('show', { default: false })

const detail = computed<BackupRunDetailData | null>(() => store.runDetail)

const statusDict = computed(() =>
  detail.value === null ? null : dictItem(BACKUP_RUN_STATUS, detail.value.status)
)
const triggerDict = computed(() =>
  detail.value === null ? null : dictItem(BACKUP_TRIGGER, detail.value.trigger)
)

/** 「还原此备份」入口判定（admin + status=success + restorable=true；readonly 负空间：入口不渲染） */
const canRestore = computed(
  () =>
    authStore.isAdmin &&
    detail.value !== null &&
    detail.value.status === 'success' &&
    detail.value.restorable === true
)

/** restorable=false 且 success：rsync 远程目标不回读（I-15），灰字说明不渲染按钮 */
const restoreUnsupported = computed(
  () => detail.value !== null && detail.value.status === 'success' && detail.value.restorable !== true
)

/** 已还原次数（v2.4 additive；缺失按 0 不呈现链接） */
const restoreCount = computed(() => detail.value?.restoreCount ?? 0)

/**
 * 失败源标注：errorMessage 文本命中 source.ref → red（契约仅给文本摘要，无结构化失败源映射）。
 * Gate 2 E1 修复：ref 经 utils/cronback 归一恒为 string；''（不可推导）不参与文本命中
 * （includes('') 恒真会把全部源误标失败）。
 */
function sourceFailed(ref: string): boolean {
  if (ref === '') return false
  const err = detail.value?.errorMessage
  return err !== null && err !== undefined && err.includes(ref)
}

/** 源类型 dict：未知 type 走 dictItem 兜底原值灰字（⚠️A14 口径，直接索引会崩） */
function sourceDict(type: string): DictItem {
  return dictItem(BACKUP_SOURCE_TYPE, type)
}

/** 产物含 MongoDB 归档（mongo-*.archive.gz，D-17）→ 表尾格式说明呈现 */
const hasMongoArchive = computed(() =>
  (detail.value?.files ?? []).some(
    (f) => f.name.startsWith('mongo-') && f.name.endsWith('.archive.gz')
  )
)

function onRestore(): void {
  if (detail.value === null || !canRestore.value) return
  emit('restore', {
    runId: detail.value.id,
    jobName: detail.value.jobName,
    startedAt: detail.value.startedAt
  })
}

function onViewRestores(): void {
  if (detail.value === null) return
  emit('view-restores', detail.value.id)
}

/** ---- 轮询（组件持有定时器；store 提供数据通道与转终态列表刷新） ---- */
let pollTimer: ReturnType<typeof setInterval> | null = null

function pollShouldRun(): boolean {
  return show.value && detail.value?.status === 'running'
}

function startPolling(): void {
  if (pollTimer !== null) return
  pollTimer = setInterval(() => {
    void store.loadDetail()
  }, POLL_MS)
}

function stopPolling(): void {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

watch(show, (v) => {
  if (!v) stopPolling() // Drawer 关闭立即停（无残留定时器）
})

watch(
  () => detail.value?.status,
  (status) => {
    if (status === 'running' && pollShouldRun()) startPolling()
    else stopPolling() // 转终态即停（store 已在 loadDetail 内刷新一次 backupRunList）
  }
)

/** 页面可见性：隐藏暂停、恢复且条件仍满足则恢复（PageSpec 第 2 节纪律表） */
function onVisibility(): void {
  if (document.hidden) stopPolling()
  else if (pollShouldRun()) startPolling()
}

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibility)
})

onUnmounted(() => {
  stopPolling()
  document.removeEventListener('visibilitychange', onVisibility)
})

/** CB_007 文案提示（store 已关 Drawer+重拉列表；monitoring 先例——store 无 Message 上下文） */
watch(
  () => store.detailError,
  (text) => {
    if (text !== null) {
      message.warning(text)
      store.clearDetailError()
    }
  }
)

/** ---- 产物下载（admin 专属；CB_008/009 前置校验 warning，api D-10/D-16） ---- */
async function onDownload(file: BackupRunFile): Promise<void> {
  if (detail.value === null) return
  const key = `backup-download:${detail.value.id}:${file.name}`
  store.setInFlight(key)
  try {
    await backupRunDownload({ runId: detail.value.id, file: file.name })
  } catch (e) {
    if (e instanceof ApiError && (e.is('CB_008') || e.is('CB_009'))) {
      message.warning(CB_ERROR_TEXT[e.code])
    }
    // CB_007（轮转后记录消失）等其余错误拦截器统一提示
  } finally {
    store.releaseInFlight(key)
  }
}

const fileColumns = computed<DataTableColumns<BackupRunFile>>(() => {
  const cols: DataTableColumns<BackupRunFile> = [
    { title: t('文件名'), key: 'name', render: (row) => h('span', { class: 'mono' }, row.name) },
    {
      title: t('大小'),
      key: 'size',
      width: 110,
      align: 'right',
      render: (row) => formatBytes(row.size)
    }
  ]
  if (authStore.isAdmin) {
    cols.push({
      title: t('操作'),
      key: 'actions',
      width: 90,
      render: (row) =>
        h(
          NButton,
          {
            size: 'small',
            loading: store.isInFlight(`backup-download:${detail.value?.id}:${row.name}`),
            onClick: () => void onDownload(row)
          },
          { default: () => t('下载') }
        )
    })
  }
  return cols
})

function fileRowKey(row: BackupRunFile): string {
  return row.name
}
</script>

<template>
  <n-drawer v-model:show="show" :width="640" placement="right">
    <n-drawer-content :title="t('备份执行详情 #{id}', { id: detail?.id ?? '…' })" closable>
      <template v-if="detail !== null">
        <!-- Card 1 执行信息（状态/任务名/触发/起止/耗时；running 附轮询提示） -->
        <n-card size="small" :title="t('执行信息')" class="detail-card">
          <div class="info-row">
            <span class="label">{{ t('状态') }}</span>
            <n-tag v-if="statusDict !== null" :type="statusDict.tag" size="small" :bordered="false">
              {{ statusDict.label }}
            </n-tag>
            <span v-if="detail.status === 'running'" class="meta">
              <n-spin :size="12" class="inline-spin" /> {{ t('每 5 秒自动刷新') }}
            </span>
          </div>
          <div class="info-row">
            <span class="label">{{ t('任务') }}</span>
            <span>{{ detail.jobName }}</span>
            <span class="meta">{{ t('（快照）') }}</span>
          </div>
          <div class="info-row">
            <span class="label">{{ t('触发方式') }}</span>
            <n-tag
              v-if="triggerDict !== null"
              :type="triggerDict.tag"
              size="small"
              :bordered="false"
            >
              {{ triggerDict.label }}
            </n-tag>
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
            <span>{{ formatDurationMs(detail.durationMs) }}</span>
          </div>
        </n-card>

        <!-- Card 2 备份源明细（执行时源清单快照；database 项前置引擎显示名 v0.7；失败源 red 标注） -->
        <n-card size="small" :title="t('备份源明细')" class="detail-card">
          <div v-for="(s, i) in detail.sources" :key="i" class="info-row" :class="{ 'failed-source': sourceFailed(s.ref) }">
            <n-tag :type="sourceDict(s.type).tag" size="small" :bordered="false">
              {{ sourceDict(s.type).label }}
            </n-tag>
            <!-- 历史快照语义：engine=null（存量 manifest 无此字段）→ 不显示引擎前缀（非「实例已移除」） -->
            <span v-if="s.type === 'database' && s.engine !== null" class="meta">
              {{ engineDisplayLabel(s.engine) }}
            </span>
            <span v-if="s.ref !== ''" class="mono">{{ sourceRefText(s.ref) }}</span>
            <span v-if="sourceFailed(s.ref)" class="failed-mark">{{ t('失败源') }}</span>
          </div>
          <n-empty v-if="detail.sources.length === 0" :description="t('无源清单')" class="empty" />
        </n-card>

        <!-- Card 3 产物清单（success 表+下载 / failure NAlert / running NSpin，I-04） -->
        <n-card size="small" :title="t('产物清单')" class="detail-card">
          <template v-if="detail.status === 'success'">
            <n-data-table
              size="small"
              :columns="fileColumns"
              :data="detail.files ?? []"
              :row-key="fileRowKey"
            />
            <!-- v1.4：面板已支持还原（ADR-035）——MongoDB 归档为 mongorestore 格式，经「还原此备份」恢复到原位置 -->
            <div v-if="hasMongoArchive" class="meta artifact-meta">
              {{ t('可经「还原此备份」恢复到备份时的原位置；MongoDB 归档为 mongorestore 格式') }}
            </div>
            <div class="meta artifact-meta">
              {{ t('产物总大小 {size} · 产物路径', { size: formatBytes(detail.artifactSize) }) }}
              <span class="mono">{{ detail.artifactPath ?? '—' }}</span>
            </div>
            <!-- 已还原次数（v1.4）：灰字链接 → 切到「还原记录」Tab 并预填来源执行记录筛选 -->
            <button
              v-if="restoreCount > 0"
              type="button"
              class="link-btn"
              @click="onViewRestores"
            >
              {{ t('已还原 {count} 次 · 查看记录', { count: restoreCount }) }}
            </button>
            <!-- v1.4 还原入口：status=success 且 restorable=true（本机目录 / 对象存储目标）——admin 专属；
                 readonly 负空间：入口不渲染 -->
            <div v-if="canRestore" class="restore-actions">
              <n-button type="primary" @click="onRestore">{{ t('还原此备份') }}</n-button>
            </div>
            <div v-else-if="restoreUnsupported" class="meta">
              {{ t('远程 rsync 目标的备份不支持在面板内还原') }}
            </div>
            <!-- readonly 负空间：下载按钮不渲染（ADR-018 禁上传下载），指引文案不虚构操作路径 -->
            <div v-if="!authStore.isAdmin" class="meta">{{ t('产物下载需管理员权限') }}</div>
          </template>
          <n-alert v-else-if="detail.status === 'failure'" type="error">
            {{ t('执行失败：{reason}', { reason: detail.errorMessage ?? t('未知原因') }) }}
          </n-alert>
          <div v-else class="running-block">
            <n-spin size="small" />
            <span class="meta">{{ t('备份执行中，每 5 秒自动刷新') }}</span>
          </div>
        </n-card>
      </template>
      <div v-else class="loading-block">
        <n-spin size="small" />
        <span class="meta">{{ t('加载执行详情…') }}</span>
      </div>
    </n-drawer-content>
  </n-drawer>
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
.meta {
  font-size: 12px;
  opacity: 0.6;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
.failed-source .mono {
  color: var(--dg-stop);
}
.failed-mark {
  font-size: 12px;
  color: var(--dg-stop);
}
.artifact-meta {
  margin-top: 8px;
}
.restore-actions {
  margin-top: 12px;
}
/* 灰字链接（已还原 n 次 · 查看记录）：原生 button 复位外观，颜色跟随主题主色 */
.link-btn {
  display: inline-block;
  margin-top: 8px;
  padding: 0;
  border: 0;
  background: none;
  font: inherit;
  font-size: 12px;
  color: var(--dg-primary);
  cursor: pointer;
}
.link-btn:hover {
  text-decoration: underline;
}
.running-block,
.loading-block {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 0;
}
.inline-spin {
  display: inline-flex;
  vertical-align: middle;
}
.empty {
  padding: 12px 0;
}
</style>
