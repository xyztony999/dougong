<script setup lang="ts">
/**
 * 任务详情 Drawer（PageSpec migration 4.3.2，宽 720；四类任务共用；两角色同等可看，ADR-018）：
 * 头部（任务 #{id} + 动作 NTag + 状态 NTag + 「刷新」）+ 在途文案与 2s 轮询（store 承载，
 * 终态即停；失效/关闭/卸载清理定时器）+ 概要 / 失败信息 / 逐项结果表 / 任务项折叠区 /
 * 迁移前快照（仅 DTO dir/createdAt/totalBytes/fileCount，W-01）/ 清理清单（entries 9 列含
 * sha256 摘要，P2）/ 输出尾部（等宽只读，pre-wrap，最大高度 320px 内滚动）/ 后续操作区
 * （admin only：回滚到迁移前 / 回滚到宝塔版 / 恢复宝塔残留 / 查看后续任务 / followUpDone Tag；
 * 确认类按钮只打开弹层，不直接请求；readonly 整区不渲染——6 写负空间）。
 * 终态跃迁由 store 重拉任务列表并递增 refreshEpoch（页签数据由外层监听重拉）。
 */
import { computed, ref, watch } from 'vue'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useMigrationStore } from '@/stores/migration'
import type { EnvType } from '@/types/enums'
import { ENV_TYPE, MIGRATION_TASK_ACTION, MIGRATION_TASK_STATUS, dictItem } from '@/types/enums'
import {
  failedStageLabel,
  followUpDoneTag,
  isMigrationTaskInFlight,
  targetServiceLabel
} from '@/types/migration'
import { formatBytes, formatDateTime } from '@/utils/format'
import {
  cleanupManifestColumns,
  itemResultColumns,
  taskItemColumns
} from '../migrationColumns'
import TaskRollbackModal from './TaskRollbackModal.vue'
import SwitchRollbackModal from './SwitchRollbackModal.vue'
import CleanupRestoreModal from './CleanupRestoreModal.vue'

const props = defineProps<{ taskId: number }>()

const emit = defineEmits<{
  /** 打开另一个任务详情（关联任务 / 后续任务 / 新任务） */
  openTask: [taskId: number]
  /** 关联任务列表需刷新（MIG_004/MIG_005/MIG_006 等） */
  refresh: []
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useMigrationStore()
const authStore = useAuthStore()

const canManage = computed(() => authStore.can('migration.manage'))
const current = computed(() => store.currentTask)
const errorCode = computed(() => store.currentTaskError?.code ?? '')
const errorText = computed(() => {
  const err = store.currentTaskError
  if (err === null) return ''
  return err.reason !== null ? `${err.message}（${err.reason}）` : err.message
})

/* 关闭 Drawer → 清理轮询（在途任务仍由页头横幅静默观测） */
watch(show, (v) => {
  if (!v) store.closeTask()
})

/* 任务号变化（关联任务/后续任务/新任务）：若 Drawer 打开则切到新任务详情 */
watch(
  () => props.taskId,
  (id) => {
    if (show.value && id !== store.currentTaskId) void store.openTask(id)
  }
)

const resultColumns = itemResultColumns()
const taskItemCols = taskItemColumns()
const manifestCols = cleanupManifestColumns()

/* ---------------- 后续操作区（admin only） ---------------- */

const taskRollbackShow = ref(false)
const switchRollbackShow = ref(false)
const switchRollbackService = ref<EnvType>('nginx')
const switchRollbackName = ref('')
const cleanupRestoreShow = ref(false)

const inFlight = computed(() => current.value !== null && isMigrationTaskInFlight(current.value.status))

const actionAreaVisible = computed(() => {
  const c = current.value
  if (c === null) return false
  if (c.rollbackable && (c.action === 'apply' || c.action === 'switch_standard' || c.action === 'cleanup')) {
    return true
  }
  if (c.followUpTaskId !== null || c.followUpDone) return true
  return c.status === 'partial' && c.action === 'apply'
})

function openTaskRollback(): void {
  taskRollbackShow.value = true
}

function openSwitchRollback(): void {
  const c = current.value
  if (c === null || c.targetService === null) return
  switchRollbackService.value = c.targetService
  switchRollbackName.value = dictItem(ENV_TYPE, c.targetService).label
  switchRollbackShow.value = true
}

function openCleanupRestore(): void {
  cleanupRestoreShow.value = true
}

function onFollowUpCreated(taskId: number): void {
  void store.refreshAfterWrite()
  emit('openTask', taskId)
}

function onRefreshRequested(): void {
  emit('refresh')
  if (store.currentTaskId !== null) void store.refreshCurrentTask()
}

function onReloadRequested(): void {
  if (store.currentTaskId !== null) void store.refreshCurrentTask()
}

function onRetry(): void {
  if (store.currentTaskId !== null) {
    void store.refreshCurrentTask()
  } else {
    void store.openTask(props.taskId)
  }
}

function openRelated(taskId: number | null): void {
  if (taskId !== null) emit('openTask', taskId)
}

function closeAndRefreshList(): void {
  show.value = false
  emit('refresh')
  void store.loadInFlight()
}

</script>

<template>
  <n-drawer v-model:show="show" :width="720" placement="right">
    <n-drawer-content closable>
      <template #header>
        <div class="mig-drawer-head">
          <span class="mig-drawer-title">
            {{ current !== null ? t('任务 #{id}', { id: current.id }) : t('任务详情') }}
          </span>
          <n-tag
            v-if="current !== null"
            :type="dictItem(MIGRATION_TASK_ACTION, current.action).tag"
            size="small"
            :bordered="false"
          >
            {{ dictItem(MIGRATION_TASK_ACTION, current.action).label }}
          </n-tag>
          <n-tag
            v-if="current !== null"
            :type="dictItem(MIGRATION_TASK_STATUS, current.status).tag"
            size="small"
            :bordered="false"
          >
            {{ dictItem(MIGRATION_TASK_STATUS, current.status).label }}
          </n-tag>
          <span class="mig-head-spacer" />
          <n-button size="small" :loading="store.currentTaskLoading" @click="onRetry">
            {{ t('刷新') }}
          </n-button>
        </div>
      </template>

      <!-- 加载中 -->
      <n-spin
        v-if="store.currentTaskLoading && current === null"
        size="medium"
        class="mig-drawer-spin"
      />

      <!-- 加载失败 -->
      <n-result
        v-else-if="current === null && errorCode !== ''"
        status="error"
        :title="errorCode === 'MIG_005' ? t('任务不存在') : t('任务详情加载失败')"
        :description="errorText"
      >
        <template #footer>
          <n-button v-if="errorCode === 'MIG_005'" @click="closeAndRefreshList">
            {{ t('关闭并刷新任务列表') }}
          </n-button>
          <n-button v-else @click="onRetry">{{ t('重试') }}</n-button>
        </template>
      </n-result>

      <template v-else-if="current !== null">
        <!-- 进行中文案（pending / running；2s 轮询由 store 承载） -->
        <div v-if="inFlight" class="mig-running">
          <n-spin size="small" />
          <span>
            {{ current.status === 'pending' ? t('任务已排队，等待开始。') : t('任务执行中。页面每 2 秒刷新一次状态。') }}
          </span>
        </div>

        <!-- 概要（两列 NDescriptions） -->
        <n-descriptions label-placement="left" :column="2" size="small" bordered class="mig-desc">
          <n-descriptions-item :label="t('动作')">
            {{ dictItem(MIGRATION_TASK_ACTION, current.action).label }}
          </n-descriptions-item>
          <n-descriptions-item :label="t('状态')">
            {{ dictItem(MIGRATION_TASK_STATUS, current.status).label }}
          </n-descriptions-item>
          <n-descriptions-item :label="t('来源')">{{ current.source === 'cli' ? t('命令行') : t('面板') }}</n-descriptions-item>
          <n-descriptions-item :label="t('发起者')">{{ current.requestedBy }}</n-descriptions-item>
          <n-descriptions-item :label="t('创建时间')">{{ formatDateTime(current.createdAt) }}</n-descriptions-item>
          <n-descriptions-item :label="t('开始时间')">{{ formatDateTime(current.startedAt) }}</n-descriptions-item>
          <n-descriptions-item :label="t('结束时间')">{{ formatDateTime(current.finishedAt) }}</n-descriptions-item>
          <n-descriptions-item :label="t('目标服务')">{{ targetServiceLabel(current.targetService) }}</n-descriptions-item>
          <n-descriptions-item :label="t('关联任务')">
            <n-button
              v-if="current.relatedTaskId !== null"
              text
              type="primary"
              size="small"
              @click="openRelated(current.relatedTaskId)"
            >
              #{{ current.relatedTaskId }}
            </n-button>
            <template v-else>—</template>
          </n-descriptions-item>
          <n-descriptions-item :label="t('项数')">{{ current.itemCount }}</n-descriptions-item>
          <n-descriptions-item :label="t('成功')">{{ current.succeededCount }}</n-descriptions-item>
          <n-descriptions-item :label="t('失败')">{{ current.failedCount }}</n-descriptions-item>
          <n-descriptions-item :label="t('跳过')">{{ current.skippedCount }}</n-descriptions-item>
          <n-descriptions-item :label="t('需人工')">{{ current.manualCount }}</n-descriptions-item>
          <n-descriptions-item :label="t('失败阶段')">{{ failedStageLabel(current.failedStage) }}</n-descriptions-item>
          <n-descriptions-item :label="t('后续任务')">
            <n-button
              v-if="current.followUpTaskId !== null"
              text
              type="primary"
              size="small"
              @click="openRelated(current.followUpTaskId)"
            >
              #{{ current.followUpTaskId }}
            </n-button>
            <template v-else>—</template>
          </n-descriptions-item>
          <n-descriptions-item :label="t('后续已完成')">
            {{ current.followUpDone ? t('是') : t('否') }}
          </n-descriptions-item>
        </n-descriptions>

        <!-- 失败信息 -->
        <template v-if="(current.error !== null && current.error !== '') || current.failedStage !== null">
          <n-alert
            v-if="current.error !== null && current.error !== ''"
            type="error"
            :title="current.status === 'failed' ? t('任务失败') : t('部分成功，有项目未完成')"
            class="mig-block"
          >
            <div class="mig-error-text">{{ current.error }}</div>
            <div v-if="current.failedStage !== null" class="mig-hint">
              {{ t('失败阶段：{stage}', { stage: failedStageLabel(current.failedStage) }) }}
            </div>
            <div class="mig-hint">
              {{ t('详细原因见下面逐项结果与输出尾部；面板重启中断的任务会在原因里写明。') }}
            </div>
          </n-alert>
          <n-alert v-else type="error" :title="t('任务失败')" class="mig-block">
            {{ t('失败阶段：{stage}', { stage: failedStageLabel(current.failedStage) }) }}
          </n-alert>
        </template>

        <!-- 逐项结果表 -->
        <n-divider>{{ t('逐项结果') }}</n-divider>
        <div v-if="current.itemResults.length === 0" class="mig-hint">
          {{ t('尚无逐项结果（任务开始后这里会显示每个对象的处理结果）。') }}
        </div>
        <n-data-table
          v-else
          :columns="resultColumns"
          :data="current.itemResults"
          :bordered="false"
          size="small"
          :max-height="280"
          :scroll-x="1020"
        />

        <!-- 任务项折叠区 -->
        <n-collapse class="mig-block">
          <n-collapse-item :title="t('本次包含的项目（{n}）', { n: current.items.length })" name="items">
            <n-data-table
              :columns="taskItemCols"
              :data="current.items"
              :bordered="false"
              size="small"
              :max-height="260"
              :scroll-x="1020"
            />
          </n-collapse-item>
        </n-collapse>

        <!-- 迁移前快照（仅 DTO dir/createdAt/totalBytes/fileCount，W-01） -->
        <n-card v-if="current.snapshot !== null" size="small" :title="t('迁移前快照')" class="mig-block">
          <div class="mig-kv">
            <span class="mig-lbl">{{ t('快照目录') }}：</span>
            <span class="mig-mono">{{ current.snapshot.dir }}</span>
          </div>
          <div class="mig-hint">{{ t('位于面板数据目录内') }}</div>
          <div class="mig-kv">
            <span class="mig-lbl">{{ t('创建时间') }}：</span>{{ formatDateTime(current.snapshot.createdAt) }}
          </div>
          <div class="mig-kv">
            <span class="mig-lbl">{{ t('文件数') }}：</span>{{ current.snapshot.fileCount }}
          </div>
          <div class="mig-kv">
            <span class="mig-lbl">{{ t('大小') }}：</span>{{ formatBytes(current.snapshot.totalBytes) }}
          </div>
          <div class="mig-hint">{{ t('数据库数据目录不会复制，仍在原位置保留。') }}</div>
        </n-card>

        <!-- 清理清单（entries 9 列含 sha256 摘要；隔离目录不自动删除） -->
        <n-card v-if="current.cleanupManifest !== null" size="small" :title="t('清理清单')" class="mig-block">
          <div class="mig-kv">
            <span class="mig-lbl">{{ t('隔离目录') }}：</span>
            <span class="mig-mono">{{ current.cleanupManifest.quarantineDir }}</span>
          </div>
          <div class="mig-kv">
            <span class="mig-lbl">{{ t('清理时间') }}：</span>{{ formatDateTime(current.cleanupManifest.cleanedAt) }}
          </div>
          <div class="mig-kv">
            <span class="mig-lbl">{{ t('操作者') }}：</span>{{ current.cleanupManifest.operator }}
          </div>
          <n-data-table
            :columns="manifestCols"
            :data="current.cleanupManifest.entries"
            :row-key="(row) => row.itemId"
            :bordered="false"
            size="small"
            :max-height="260"
            :scroll-x="1420"
          />
          <div class="mig-hint">{{ t('隔离目录不会自动删除。') }}</div>
        </n-card>

        <!-- 输出尾部 -->
        <n-card size="small" :title="t('输出')" class="mig-block">
          <pre class="mig-output">{{ current.outputTail === '' ? t('暂无输出。') : current.outputTail }}</pre>
          <div class="mig-hint">{{ t('最多显示最后 200 行，已脱敏。') }}</div>
        </n-card>

        <!-- 后续操作区（admin only；readonly 整区不渲染——负空间） -->
        <div v-if="canManage && actionAreaVisible" class="mig-action-area">
          <n-divider>{{ t('后续操作') }}</n-divider>
          <div class="mig-actions">
            <n-button
              v-if="current.rollbackable && current.action === 'apply'"
              type="warning"
              size="small"
              @click="openTaskRollback"
            >
              {{ t('回滚到迁移前…') }}
            </n-button>
            <n-button
              v-if="current.rollbackable && current.action === 'switch_standard' && current.targetService !== null"
              type="warning"
              size="small"
              @click="openSwitchRollback"
            >
              {{ t('回滚到宝塔版…') }}
            </n-button>
            <n-button
              v-if="current.rollbackable && current.action === 'cleanup'"
              type="warning"
              size="small"
              @click="openCleanupRestore"
            >
              {{ t('恢复宝塔残留…') }}
            </n-button>
            <n-button
              v-if="current.followUpTaskId !== null"
              text
              type="primary"
              size="small"
              @click="openRelated(current.followUpTaskId)"
            >
              {{ t('查看后续任务 #{id}', { id: current.followUpTaskId }) }}
            </n-button>
            <n-tag v-if="current.followUpDone" type="info" size="small" :bordered="false">
              {{ followUpDoneTag(current.action).label }}
            </n-tag>
          </div>
          <div v-if="current.status === 'partial' && current.action === 'apply'" class="mig-hint">
            {{ t('有项目未成功，可查看逐项结果后回滚到迁移前。') }}
          </div>
        </div>

        <!-- 确认弹层（admin only；readonly 不渲染） -->
        <template v-if="canManage">
          <TaskRollbackModal
            v-model:show="taskRollbackShow"
            :task-id="current.id"
            @created="onFollowUpCreated"
            @view-task="openRelated"
            @refresh="onRefreshRequested"
            @reload="onReloadRequested"
          />
          <SwitchRollbackModal
            v-model:show="switchRollbackShow"
            :service="switchRollbackService"
            :display-name="switchRollbackName"
            @created="onFollowUpCreated"
            @view-task="openRelated"
            @refresh="onRefreshRequested"
            @reload="onReloadRequested"
          />
          <CleanupRestoreModal
            v-model:show="cleanupRestoreShow"
            :task-id="current.id"
            @created="onFollowUpCreated"
            @view-task="openRelated"
            @refresh="onRefreshRequested"
            @reload="onReloadRequested"
          />
        </template>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.mig-drawer-head {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}
.mig-head-spacer {
  flex: 1;
}
.mig-drawer-title {
  font-weight: 600;
  font-size: 16px;
}
.mig-drawer-spin {
  padding: 48px 0;
}
.mig-running {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  margin-bottom: 10px;
}
.mig-desc {
  margin-bottom: 12px;
}
.mig-block {
  margin-top: 12px;
}
.mig-error-text {
  white-space: pre-wrap;
  word-break: break-word;
}
.mig-hint {
  font-size: 12px;
  opacity: 0.75;
  margin-top: 4px;
}
.mig-kv {
  font-size: 13px;
  margin-bottom: 4px;
  word-break: break-all;
}
.mig-lbl {
  opacity: 0.75;
}
.mig-mono {
  font-family: var(--dg-font-mono);
}
.mig-output {
  margin: 0;
  padding: 8px;
  max-height: 320px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: var(--dg-font-mono);
  font-size: 12px;
  background: var(--dg-surface-2);
  border-radius: 4px;
}
.mig-action-area {
  margin-top: 8px;
}
.mig-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
</style>
