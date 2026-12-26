<script setup lang="ts">
/**
 * 标准版切换页签（PageSpec migration 4.4）：
 * 说明条 NAlert info + 刷新（重拉 migrationSwitchList + migrationTaskList(action='switch_standard',
 * pageSize=100)（仅 admin 派生回滚入口）；若已选服务则重拉预检）+ 候选服务表（服务 / 当前版本 /
 * 运行状态三态 / 安装目录 / 能否切换 + unsupportedReason tooltip / 操作：查看切换计划两角色；
 * admin 且存在「最近一次成功且未回滚」的 switch_standard 任务 → 回滚到宝塔版…）+
 * 页内预检计划区（selectedService 非空：结论 NTag / reasons / 版本与平台 / 切换计划步骤表 /
 * 操作区 admin only：切换为标准版…（tooltip 说明禁用原因）+ 回滚到宝塔版…）+ 切换确认弹层 +
 * 切换回滚确认弹层。
 * 回滚入口派生仅取真实 DTO 字段（targetService/status/followUpDone），不新增接口、不虚构状态。
 * readonly 负空间：不渲染回滚/切换按钮与两弹层，不调用 taskList(action=switch_standard)。
 */
import { computed, onMounted, ref, watch } from 'vue'
import type { DataTableColumns } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'
import { useMigrationStore } from '@/stores/migration'
import type { EnvType } from '@/types/enums'
import { ENV_TYPE, dictItem } from '@/types/enums'
import type { MigrationSwitchCandidate } from '@/types/migration'
import { switchConclusionTag } from '@/types/migration'
import { formatTime } from '@/utils/format'
import { t } from '@/i18n'
import { buildSwitchColumns, switchStepColumns } from '../migrationColumns'
import SwitchApplyModal from './SwitchApplyModal.vue'
import SwitchRollbackModal from './SwitchRollbackModal.vue'

const emit = defineEmits<{
  /** 切换成功：切到任务台账并打开新任务详情 */
  gotoTasks: [taskId: number]
  openTask: [taskId: number]
}>()

const store = useMigrationStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('migration.manage'))

const selectedService = ref<EnvType | null>(null)
const applyModalShow = ref(false)
const rollbackModalShow = ref(false)
const rollbackService = ref<EnvType>('nginx')
const rollbackName = ref('')

const preview = computed(() => store.switchPreview)
const stepColumns = switchStepColumns()

const selectedCandidate = computed(() => {
  if (selectedService.value === null) return null
  return store.switchItems.find((it) => it.service === selectedService.value) ?? null
})
const selectedDisplayName = computed(() => {
  if (selectedService.value === null) return ''
  return selectedCandidate.value?.displayName ?? dictItem(ENV_TYPE, selectedService.value).label
})

const errorCode = computed(() => store.switchError?.code ?? '')
const errorText = computed(() => {
  const err = store.switchError
  if (err === null) return ''
  return err.reason !== null ? `${err.message}（${err.reason}）` : err.message
})

const previewErrorCode = computed(() => store.switchPreviewError?.code ?? '')
const previewErrorText = computed(() => {
  const err = store.switchPreviewError
  if (err === null) return ''
  return err.reason !== null ? `${err.message}：${err.reason}` : err.message
})

/* ---------------- 加载与刷新 ---------------- */

function loadList(): Promise<void> {
  return store.loadSwitchList()
}

function refreshAll(): void {
  void store.loadSwitchList()
  // readonly 不派生回滚入口、不调 taskList(action=switch_standard)（PageSpec readonly 4.4 注）
  if (canManage.value) void store.loadSwitchTasks()
  if (selectedService.value !== null) void store.loadSwitchPreview(selectedService.value)
}

onMounted(() => {
  void loadList()
  if (canManage.value) void store.loadSwitchTasks()
})

watch(
  () => store.refreshEpoch,
  () => {
    refreshAll()
  }
)

function onPreview(candidate: MigrationSwitchCandidate): void {
  selectedService.value = candidate.service
  void store.loadSwitchPreview(candidate.service)
}

function onRePreview(): void {
  if (selectedService.value !== null) void store.loadSwitchPreview(selectedService.value)
}

/* ---------------- 回滚入口派生（admin only） ---------------- */

function hasRollback(service: EnvType): boolean {
  return canManage.value && store.switchRollbackCandidate(service) !== null
}

function openRollback(service: EnvType, displayName: string): void {
  if (!canManage.value) return
  rollbackService.value = service
  rollbackName.value = displayName
  rollbackModalShow.value = true
}

function onCandidateRollback(candidate: MigrationSwitchCandidate): void {
  openRollback(candidate.service, candidate.displayName)
}

/* ---------------- 切换入口（admin only；点击只打开确认弹层） ---------------- */

const hasInFlight = computed(() => store.inFlightTaskId !== null || store.runningTaskId !== null)

/** 禁用原因（null=可点击）：manual / unsupported / plan=null / 在途 / 平台不支持 */
const applyBlockReason = computed<string | null>(() => {
  const p = preview.value
  if (p === null) return t('请先查看切换计划')
  if (p.conclusion === 'manual') return t('预检有需人工处理的项')
  if (p.conclusion === 'unsupported') return t('当前系统不支持自动切换')
  if (p.plan === null) return t('当前没有可执行的切换计划')
  if (hasInFlight.value) return t('有任务进行中')
  if (store.platformUnsupported) return t('当前环境不支持迁移')
  return null
})

function onSwitchClick(): void {
  if (applyBlockReason.value !== null) return
  applyModalShow.value = true
}

const canRollbackSelected = computed(
  () => selectedService.value !== null && hasRollback(selectedService.value)
)

function onPreviewRollback(): void {
  if (selectedService.value === null) return
  openRollback(selectedService.value, selectedDisplayName.value)
}

function onViewTask(taskId: number): void {
  emit('openTask', taskId)
}

function onApplyCreated(taskId: number): void {
  void store.refreshAfterWrite()
  emit('gotoTasks', taskId)
}

function onPreviewChanged(): void {
  onRePreview()
}

function onPreviewReload(): void {
  onRePreview()
  void store.loadInFlight()
}

function onRollbackCreated(taskId: number): void {
  void store.refreshAfterWrite()
  emit('openTask', taskId)
}

function onRollbackRefresh(): void {
  refreshAll()
}

const columns = computed<DataTableColumns<MigrationSwitchCandidate>>(() =>
  buildSwitchColumns({
    canManage: canManage.value,
    onPreview,
    hasRollback,
    onRollback: onCandidateRollback
  })
)
</script>

<template>
  <div class="mig-pane">
    <!-- 说明条 + 刷新 -->
    <n-card size="small" class="mig-card">
      <div class="mig-toolbar">
        <n-alert type="info" class="mig-intro">
          {{ t('标准版切换会把已接管的宝塔装服务换成系统发行版的标准版：先备份，再停掉宝塔版服务（保留程序和配置）、安装标准版、映射配置并校验；任何一步失败都会自动回滚到宝塔版。不会自动切换，也不会批量切换。') }}
        </n-alert>
        <n-button size="small" :loading="store.switchLoading" @click="refreshAll">
          {{ t('刷新') }}
        </n-button>
      </div>
      <div v-if="store.switchGeneratedAt !== ''" class="mig-dim">
        {{ t('更新于 {time}', { time: formatTime(store.switchGeneratedAt) }) }}
      </div>
    </n-card>

    <!-- 候选加载失败 -->
    <n-result
      v-if="errorCode !== '' && store.switchItems.length === 0"
      status="error"
      :title="t('标准版切换候选加载失败')"
      :description="errorText"
    >
      <template #footer>
        <n-button @click="loadList">{{ t('重试') }}</n-button>
      </template>
    </n-result>

    <!-- 候选服务表 -->
    <n-card v-else size="small" class="mig-card">
      <n-spin :show="store.switchLoading">
        <n-data-table
          :columns="columns"
          :data="store.switchItems"
          :row-key="(row: MigrationSwitchCandidate) => row.service"
          :bordered="false"
          size="small"
          :scroll-x="980"
        >
          <template #empty>
            <n-empty
              v-if="canManage"
              :description="t('还没有已接管的宝塔装服务。先在「迁移预览」完成迁移，再回来查看切换计划。')"
            />
            <n-empty
              v-else
              :description="t('还没有已接管的宝塔装服务。管理员在「迁移预览」完成迁移后，切换计划会显示在这里。')"
            />
          </template>
        </n-data-table>
      </n-spin>
    </n-card>

    <!-- 预检计划区（selectedService 非空时展示） -->
    <n-card v-if="selectedService !== null" size="small" class="mig-card">
      <template #header>
        <div class="mig-preview-head">
          <span class="mig-preview-title">{{ t('{name} · 切换预检', { name: selectedDisplayName }) }}</span>
          <n-tag
            v-if="preview !== null"
            :type="switchConclusionTag(preview.conclusion).tag"
            size="small"
            :bordered="false"
          >
            {{ switchConclusionTag(preview.conclusion).label }}
          </n-tag>
          <span v-if="preview !== null" class="mig-dim">
            {{ t('预检于 {time}', { time: formatTime(preview.generatedAt) }) }}
          </span>
        </div>
      </template>
      <template #header-extra>
        <n-button size="small" :loading="store.switchPreviewLoading" @click="onRePreview">
          {{ t('重新预检') }}
        </n-button>
      </template>

      <n-spin v-if="store.switchPreviewLoading" size="medium" class="mig-spin" />

      <!-- 预检失败：MIG_010 → warning + 重新预检；其余错误 -->
      <n-alert
        v-else-if="previewErrorCode !== '' && previewErrorCode !== 'MIG_023'"
        :type="previewErrorCode === 'MIG_010' ? 'warning' : 'error'"
        class="mig-alert"
      >
        <div>{{ previewErrorCode === 'MIG_010' ? t('该服务不支持标准版切换') : t('切换预检失败') }}</div>
        <div>{{ previewErrorText }}</div>
        <n-button size="small" style="margin-top: 8px" @click="onRePreview">{{ t('重新预检') }}</n-button>
      </n-alert>

      <template v-else-if="preview !== null">
        <!-- 结论与原因 -->
        <n-alert v-if="preview.conclusion !== 'switchable'" type="warning" class="mig-alert">
          <template #header>
            {{ preview.conclusion === 'manual' ? t('预检有需要人工处理的项，不能自动切换。') : t('当前不支持自动切换。') }}
          </template>
          <ul v-if="preview.reasons.length > 0" class="mig-reasons">
            <li v-for="(reason, index) in preview.reasons" :key="index">{{ reason }}</li>
          </ul>
        </n-alert>

        <!-- 版本与平台 -->
        <div class="mig-preview-meta">
          <span>{{ t('当前版本 {v}', { v: preview.currentVersion ?? '—' }) }}</span>
          <span class="mig-arrow">→</span>
          <span>{{ t('目标版本 {v}', { v: preview.targetVersion ?? '—' }) }}</span>
          <n-tag
            :type="preview.supportedPlatform ? 'success' : 'warning'"
            size="small"
            :bordered="false"
            style="margin-left: 8px"
          >
            {{ preview.supportedPlatform ? t('系统与包管理器在支持范围') : t('当前系统或包管理器不在支持范围') }}
          </n-tag>
        </div>

        <!-- 切换计划 -->
        <template v-if="preview.plan !== null">
          <div class="mig-plan-summary">
            <n-tag
              v-if="preview.plan.backupRequired"
              type="success"
              size="small"
              :bordered="false"
            >
              {{ t('执行前会备份配置与数据') }}
            </n-tag>
            <span v-if="preview.plan.downtimeHint !== ''" class="mig-hint">
              {{ t('停机提示：{hint}', { hint: preview.plan.downtimeHint }) }}
            </span>
          </div>
          <div v-if="preview.plan.rollbackPlan !== ''" class="mig-hint mig-plan-rollback">
            {{ t('回滚方案：{plan}', { plan: preview.plan.rollbackPlan }) }}
          </div>
          <n-data-table
            :columns="stepColumns"
            :data="preview.plan.steps"
            :row-key="(row) => row.step"
            :bordered="false"
            size="small"
            :max-height="280"
            :scroll-x="920"
            class="mig-steps-table"
          />
        </template>
        <template v-else>
          <div class="mig-plan-empty">{{ t('当前没有可执行的切换计划。') }}</div>
          <ul v-if="preview.conclusion === 'switchable' && preview.reasons.length > 0" class="mig-reasons">
            <li v-for="(reason, index) in preview.reasons" :key="index">{{ reason }}</li>
          </ul>
        </template>

        <!-- 操作区（admin only；readonly 不渲染本区——负空间） -->
        <template v-if="canManage">
          <n-divider>{{ t('操作') }}</n-divider>
          <div class="mig-actions">
            <n-tooltip v-if="applyBlockReason !== null" trigger="hover">
              <template #trigger>
                <span>
                  <n-button type="primary" size="small" disabled>{{ t('切换为标准版…') }}</n-button>
                </span>
              </template>
              {{ applyBlockReason }}
            </n-tooltip>
            <n-button v-else type="primary" size="small" @click="onSwitchClick">
              {{ t('切换为标准版…') }}
            </n-button>
            <n-button
              v-if="canRollbackSelected"
              type="warning"
              size="small"
              @click="onPreviewRollback"
            >
              {{ t('回滚到宝塔版…') }}
            </n-button>
          </div>
        </template>
      </template>
    </n-card>

    <!-- 切换确认弹层 + 切换回滚确认弹层（admin only） -->
    <template v-if="canManage">
      <SwitchApplyModal
        v-if="selectedService !== null && preview !== null"
        v-model:show="applyModalShow"
        :service="selectedService"
        :display-name="selectedDisplayName"
        :preview="preview"
        @created="onApplyCreated"
        @view-task="onViewTask"
        @preview-changed="onPreviewChanged"
        @refresh="loadList"
        @reload="onPreviewReload"
      />
      <SwitchRollbackModal
        v-model:show="rollbackModalShow"
        :service="rollbackService"
        :display-name="rollbackName"
        @created="onRollbackCreated"
        @view-task="onViewTask"
        @refresh="onRollbackRefresh"
        @reload="onPreviewReload"
      />
    </template>
  </div>
</template>

<style scoped>
.mig-pane {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}
.mig-card {
  margin: 0;
}
.mig-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
}
.mig-intro {
  flex: 1;
}
.mig-dim {
  font-size: 12px;
  opacity: 0.75;
}
.mig-spin {
  padding: 32px 0;
}
.mig-alert {
  margin: 0 0 10px;
}
.mig-preview-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.mig-preview-title {
  font-weight: 600;
}
.mig-reasons {
  margin: 4px 0 0;
  padding-left: 18px;
  font-size: 13px;
}
.mig-preview-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  margin-bottom: 8px;
}
.mig-arrow {
  opacity: 0.7;
}
.mig-plan-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}
.mig-plan-rollback {
  margin-bottom: 8px;
}
.mig-steps-table {
  margin-top: 6px;
}
.mig-plan-empty {
  font-size: 13px;
  opacity: 0.8;
}
.mig-hint {
  font-size: 12px;
  opacity: 0.75;
}
.mig-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
</style>
