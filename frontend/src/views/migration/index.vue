<script setup lang="ts">
/**
 * 迁移页 migration-panel（PageSpec migration v1.0，hybrid；路由 /migration；admin+readonly 同路由
 * 按角色渲染子集——全部写入口 admin 专属（migration.manage），readonly 不渲染，ADR-018 负空间）。
 *
 * 页头：标题「迁移」+ 说明条 NAlert info + 在途任务横幅（store.inFlightTaskId 非空 →
 * NAlert info「有迁移任务正在进行（任务 #{id} · 动作 · 状态）…」+「查看任务」；2s 轮询由 store
 * 承载并与任务详情 Drawer 共用句柄；终态后重拉 taskList 与当前页签数据）。
 * 平台不支持 / 扫描失败（4.1）：MIG_023 → 页级 NResult error「当前环境不支持迁移」+ data.reason +
 * 「重试」（隐藏全部页签与写入口）；MIG_024 由各页签 NAlert「扫描失败」+ 重试承载。
 *
 * 四页签（NTabs；activeTab 页面局部状态，缺省 preview；支持 /migration?tab=preview|tasks|switch|cleanup
 * 直达，非法值回落 preview，写入地址栏参数）：迁移预览 / 任务台账 / 标准版切换 / 宝塔残留清理；
 * display-directive="if" 同一时刻只挂载当前页签（切走即卸载，轮询随卸载清理）。
 * 两个 Drawer：项详情（预览页签内）、任务详情（本页承载，四类任务共用）；6 个确认弹层落在各自触发页签/抽屉。
 * 终态跃迁 / 写后：store.refreshEpoch 递增，各页签 watch 后重拉当前页签数据。
 * 页面卸载：closeTask + stopPoll 清理定时器（PageSpec 第 2 节页面隐藏/卸载）。
 */
import { onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NTabPane, NTabs } from 'naive-ui'
import { t } from '@/i18n'
import { useMigrationStore } from '@/stores/migration'
import { dictItem } from '@/types/enums'
import { MIGRATION_TASK_ACTION, MIGRATION_TASK_STATUS } from '@/types/enums'
import PreviewPane from './components/PreviewPane.vue'
import TasksPane from './components/TasksPane.vue'
import SwitchPane from './components/SwitchPane.vue'
import CleanupPane from './components/CleanupPane.vue'
import TaskDetailDrawer from './components/TaskDetailDrawer.vue'

type MigrationTab = 'preview' | 'tasks' | 'switch' | 'cleanup'

/** 当前地址栏参数对应的页签（未知或缺省=迁移预览；PageSpec 第 7 节） */
function tabFromQuery(v: unknown): MigrationTab {
  if (v === 'tasks' || v === 'switch' || v === 'cleanup' || v === 'preview') return v
  return 'preview'
}

const route = useRoute()
const router = useRouter()
const store = useMigrationStore()

const activeTab = ref<MigrationTab>(tabFromQuery(route.query.tab))

// 浏览器前进/后退、页内链接改变 ?tab= 时同步页签
watch(
  () => route.query.tab,
  (v) => {
    const tab = tabFromQuery(v)
    if (tab !== activeTab.value) activeTab.value = tab
  }
)

function setTab(tab: MigrationTab): void {
  activeTab.value = tab
  if (tabFromQuery(route.query.tab) === tab) return
  void router.replace({ query: { ...route.query, tab: tab === 'preview' ? undefined : tab } })
}

function onTabChange(name: string): void {
  setTab(tabFromQuery(name))
}

/* ---------------- 任务详情 Drawer（四类任务共用） ---------------- */

const taskDrawerShow = ref(false)
const taskDrawerTaskId = ref(0)

function openTask(taskId: number): void {
  taskDrawerTaskId.value = taskId
  taskDrawerShow.value = true
  void store.openTask(taskId)
}

/** 开始迁移 / 标准版切换 / 残留清理成功：切到「任务台账」并打开新任务详情 */
function gotoTasks(taskId: number): void {
  setTab('tasks')
  openTask(taskId)
}

function gotoTab(tab: 'preview'): void {
  setTab(tab)
}

function onDrawerRefresh(): void {
  void store.refreshAfterWrite()
}

/* ---------------- 在途任务横幅（页头；四页签顶部均可见） ---------------- */

function inFlightText(): string {
  const id = store.inFlightTaskId
  if (id === null) return ''
  const action = store.inFlightAction !== null ? dictItem(MIGRATION_TASK_ACTION, store.inFlightAction).label : ''
  const status = store.inFlightStatus !== null ? dictItem(MIGRATION_TASK_STATUS, store.inFlightStatus).label : ''
  const parts = [`#${id}`, action, status].filter((p) => p !== '')
  return t('有迁移任务正在进行（任务 {detail}）。完成前不能发起新的迁移、切换或清理。', {
    detail: parts.join(' · ')
  })
}

function viewInFlightTask(): void {
  const id = store.inFlightTaskId
  if (id !== null) gotoTasks(id)
}

/** 页级 MIG_023「重试」：清平台不支持标记 → 当前页签重新挂载并按挂载拉取重试 */
function retryPlatform(): void {
  store.clearPlatform()
  if (activeTab.value === 'tasks') void store.loadInFlight()
}

/* ---------------- 生命周期 ---------------- */

onUnmounted(() => {
  // 页面卸载：清理任务详情观测与轮询定时器（stopPoll 紧随 closeTask，防止为在途任务重新起定时器）
  store.closeTask()
  store.stopPoll()
})
</script>

<template>
  <div class="page mig-page">
    <!-- 页头：标题 + 说明条 + 在途任务横幅 -->
    <n-card size="small">
      <h2 class="mig-page-title">{{ t('迁移') }}</h2>
      <n-alert type="info" :show-icon="true" class="mig-intro">
        {{ t('把宝塔面板留下的网站与证书、数据库、计划任务与防火墙、环境与容器接管到斗拱面板。扫描和预览只读，不会改动宝塔；开始迁移前会先做迁移前备份，任务结果与回滚都记在任务台账里。') }}
      </n-alert>
      <n-alert v-if="store.inFlightTaskId !== null" type="info" class="mig-inflight">
        {{ inFlightText() }}
        <n-button text type="primary" size="small" style="margin-left: 8px" @click="viewInFlightTask">
          {{ t('查看任务') }}
        </n-button>
      </n-alert>
    </n-card>

    <!-- 页级 MIG_023：当前环境不支持迁移（隐藏全部页签与写入口） -->
    <n-result
      v-if="store.platformUnsupported"
      status="error"
      :title="t('当前环境不支持迁移')"
      :description="store.platformReason ?? ''"
    >
      <template #footer>
        <n-button @click="retryPlatform">{{ t('重试') }}</n-button>
      </template>
    </n-result>

    <!-- 四页签（display-directive=if：同一时刻只挂载当前页签；key 保证切换重挂载） -->
    <NTabs
      v-else
      v-model:value="activeTab"
      type="line"
      class="mig-tabs"
      @update:value="onTabChange"
    >
      <NTabPane key="preview" name="preview" :tab="t('迁移预览')" display-directive="if">
        <PreviewPane @open-task="openTask" @goto-tasks="gotoTasks" />
      </NTabPane>
      <NTabPane key="tasks" name="tasks" :tab="t('任务台账')" display-directive="if">
        <TasksPane @open-task="openTask" @goto-tab="gotoTab" />
      </NTabPane>
      <NTabPane key="switch" name="switch" :tab="t('标准版切换')" display-directive="if">
        <SwitchPane @goto-tasks="gotoTasks" @open-task="openTask" />
      </NTabPane>
      <NTabPane key="cleanup" name="cleanup" :tab="t('宝塔残留清理')" display-directive="if">
        <CleanupPane @open-task="openTask" @goto-tasks="gotoTasks" @goto-tab="gotoTab" />
      </NTabPane>
    </NTabs>

    <!-- 任务详情 Drawer（四类任务共用；宽 720） -->
    <TaskDetailDrawer
      v-model:show="taskDrawerShow"
      :task-id="taskDrawerTaskId"
      @open-task="openTask"
      @refresh="onDrawerRefresh"
    />
  </div>
</template>

<style scoped>
.mig-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}
.mig-page-title {
  margin: 0 0 8px;
  font-size: 18px;
  font-weight: 600;
}
.mig-intro {
  margin: 0;
}
.mig-inflight {
  margin-top: 8px;
}
.mig-tabs {
  margin-top: 0;
}
</style>
