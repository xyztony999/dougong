<script setup lang="ts">
/**
 * 任务 Drawer「包任务」类型（PageSpec env-mgmt v1.8 4.3.3；数据源 env_package_task）：
 * 历史区（环境/管理器/状态筛选 + 列表，进入拉取一次、手动刷新——与「环境任务」同法）
 * + 详情区（概要/失败原因/输出尾部等宽块；running/pending 态 5s 轮询终态即停，轮询由
 * envStore 承载、页面 onUnmounted 清理）。两角色可看（ADR-018），无操作按钮；
 * 无「引导」列——包任务没有引导步骤，如实不渲染。任务终态不触发环境全景重拉。
 */
import { computed } from 'vue'
import type { EnvPackageTaskItem } from '@/types/env'
import type { EnvTaskStatus, EnvType, PackageManager } from '@/types/enums'
import { useEnvStore } from '@/stores/env'
import { ENV_PACKAGE_TASK_ACTION, ENV_TASK_STATUS, ENV_TYPE, PACKAGE_MANAGER, dictItem } from '@/types/enums'
import { formatDateTime } from '@/utils/format'
import { t } from '@/i18n'
import {
  packageEnvTypeOptions,
  packageManagerOptions,
  packageNamesText,
  packageTaskColumns,
  statusOptions
} from '../taskColumns'

const store = useEnvStore()
const columns = computed(() => packageTaskColumns((id) => void store.loadPackageTaskDetail(id)))

function onFilterEnvType(v: string | null): void {
  store.setPackageTaskFilter(
    v as EnvType | null,
    store.packageTaskFilter.manager,
    store.packageTaskFilter.status
  )
}

function onFilterManager(v: string | null): void {
  store.setPackageTaskFilter(
    store.packageTaskFilter.envType,
    v as PackageManager | null,
    store.packageTaskFilter.status
  )
}

function onFilterStatus(v: string | null): void {
  store.setPackageTaskFilter(
    store.packageTaskFilter.envType,
    store.packageTaskFilter.manager,
    v as EnvTaskStatus | null
  )
}
</script>

<template>
  <div>
    <!-- 筛选区 -->
    <div class="filters">
      <n-select
        class="filter"
        clearable
        :value="store.packageTaskFilter.envType"
        :options="packageEnvTypeOptions"
        :placeholder="t('环境（空=全部）')"
        @update:value="onFilterEnvType"
      />
      <n-select
        class="filter"
        clearable
        :value="store.packageTaskFilter.manager"
        :options="packageManagerOptions"
        :placeholder="t('管理器（空=全部）')"
        @update:value="onFilterManager"
      />
      <n-select
        class="filter"
        clearable
        :value="store.packageTaskFilter.status"
        :options="statusOptions"
        :placeholder="t('状态（空=全部）')"
        @update:value="onFilterStatus"
      />
      <n-button size="small" :loading="store.packageTasksLoading" @click="store.loadPackageTasks(1)">
        {{ t('刷新') }}
      </n-button>
    </div>

    <!-- 在途提示（手动刷新口径，与「环境任务」一致） -->
    <n-alert
      v-if="store.packageTasks.some((t) => t.status === 'pending' || t.status === 'running')"
      type="info"
      :show-icon="true"
      style="margin-bottom: 10px"
    >
      {{ t('有任务进行中。点「ID」可看输出。') }}
    </n-alert>

    <n-data-table
      :columns="columns"
      :data="store.packageTasks"
      :loading="store.packageTasksLoading"
      :row-key="(r: EnvPackageTaskItem) => r.id"
      size="small"
      :max-height="240"
    >
      <template #empty>
        <n-empty :description="t('暂无包操作任务')" size="small" />
      </template>
    </n-data-table>

    <!-- 详情区 -->
    <n-divider>{{ t('任务详情') }}</n-divider>
    <template v-if="store.currentPackageTask !== null">
      <n-descriptions label-placement="left" :column="2" size="small" bordered>
        <n-descriptions-item :label="t('环境')">
          {{ dictItem(ENV_TYPE, store.currentPackageTask.envType).label }}
        </n-descriptions-item>
        <n-descriptions-item :label="t('管理器')">
          {{ dictItem(PACKAGE_MANAGER, store.currentPackageTask.manager).label }}
        </n-descriptions-item>
        <n-descriptions-item :label="t('动作')">
          {{ dictItem(ENV_PACKAGE_TASK_ACTION, store.currentPackageTask.action).label }}
        </n-descriptions-item>
        <n-descriptions-item :label="t('状态')">
          <n-tag
            :type="dictItem(ENV_TASK_STATUS, store.currentPackageTask.status).tag"
            size="small"
            :bordered="false"
          >
            {{ dictItem(ENV_TASK_STATUS, store.currentPackageTask.status).label }}
          </n-tag>
        </n-descriptions-item>
        <n-descriptions-item :label="t('包名')" :span="2">
          <span class="mono">{{ packageNamesText(store.currentPackageTask) }}</span>
        </n-descriptions-item>
        <n-descriptions-item v-if="store.currentPackageTask.version !== null" :label="t('目标版本')" :span="2">
          <span class="mono">{{ store.currentPackageTask.version }}</span>
        </n-descriptions-item>
        <n-descriptions-item :label="t('发起者')">{{ store.currentPackageTask.requestedBy }}</n-descriptions-item>
        <n-descriptions-item :label="t('发起时间')">
          {{ formatDateTime(store.currentPackageTask.createdAt) }}
        </n-descriptions-item>
        <n-descriptions-item :label="t('开始时间')">
          {{ formatDateTime(store.currentPackageTask.startedAt) }}
        </n-descriptions-item>
        <n-descriptions-item :label="t('结束时间')">
          {{ formatDateTime(store.currentPackageTask.finishedAt) }}
        </n-descriptions-item>
      </n-descriptions>
      <n-alert
        v-if="store.currentPackageTask.error !== null && store.currentPackageTask.error !== ''"
        type="error"
        style="margin-top: 10px"
      >
        {{ store.currentPackageTask.error }}
      </n-alert>
      <div class="tail-head">{{ t('运行日志（最近 200 行）') }}</div>
      <pre class="tail">{{ store.currentPackageTask.outputTail || t('（暂无输出）') }}</pre>
      <div class="detail-actions">
        <n-button
          size="small"
          :loading="store.packageDetailLoading"
          @click="store.currentPackageTask && store.loadPackageTaskDetail(store.currentPackageTask.id)"
        >
          {{ t('刷新详情') }}
        </n-button>
      </div>
    </template>
    <n-empty v-else :description="t('从上方任务列表点击「ID」查看')" size="small" />
  </div>
</template>

<style scoped>
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 10px;
}
.filter {
  width: 150px;
}
.mono,
.tail {
  font-family: var(--dg-font-mono);
}
.tail-head {
  font-size: 12px;
  opacity: 0.65;
  margin: 10px 0 4px;
}
.tail {
  background: var(--dg-surface-2);
  border-radius: 4px;
  padding: 10px;
  font-size: 12px;
  max-height: 260px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
.detail-actions {
  margin-top: 8px;
}
</style>
