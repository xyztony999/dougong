<script setup lang="ts">
/**
 * 服务器安全页 security-panel（PageSpec admin/readonly v1.0，hybrid；路由 /security）：
 * 页头：标题「服务器安全」+ 说明条 NAlert info + 在途任务横幅（inFlightTaskId 非空 → 安全任务 #id 正在执行 +
 * 「查看任务」切到任务记录页签并打开详情；2s 轮询由 store 承载并与任务详情 Drawer / 安装进度区共用句柄）。
 * 七页签（NTabs；?tab=ssh|fail2ban|users|sudo|check|updates|tasks，缺省 / 非法回落 ssh；
 * display-directive="show"：进入页签才挂载懒加载，切走不清已加载数据）：
 * SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录。
 * 两角色同路由（security.view）；写入口全部由各页签按 authStore.can('security.manage') 门控（readonly 负空间）。
 * 页面卸载：store.closeTask() + store.dispose() 清理轮询定时器。
 */
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NTabPane, NTabs, useMessage } from 'naive-ui'
import { t } from '@/i18n'
import { useSecurityStore } from '@/stores/security'
import { dictItem } from '@/types/enums'
import { SECURITY_TASK_ACTION, SECURITY_TASK_STATUS } from '@/types/enums'
import SshTab from './tabs/SshTab.vue'
import Fail2banTab from './tabs/Fail2banTab.vue'
import UsersTab from './tabs/UsersTab.vue'
import SudoTab from './tabs/SudoTab.vue'
import CheckTab from './tabs/CheckTab.vue'
import UpdatesTab from './tabs/UpdatesTab.vue'
import TasksTab from './tabs/TasksTab.vue'
import TaskDetailDrawer from './components/TaskDetailDrawer.vue'

type SecurityTab = 'ssh' | 'fail2ban' | 'users' | 'sudo' | 'check' | 'updates' | 'tasks'

const TABS: readonly { key: SecurityTab; label: string }[] = [
  { key: 'ssh', label: 'SSH 防护' },
  { key: 'fail2ban', label: '登录防护' },
  { key: 'users', label: '系统用户' },
  { key: 'sudo', label: '用户组与 sudo' },
  { key: 'check', label: '安全巡检' },
  { key: 'updates', label: '安全更新' },
  { key: 'tasks', label: '任务记录' }
]

/** 当前地址栏参数对应的页签（未知或缺省=ssh；PageSpec §7） */
function tabFromQuery(v: unknown): SecurityTab {
  if (
    v === 'ssh' ||
    v === 'fail2ban' ||
    v === 'users' ||
    v === 'sudo' ||
    v === 'check' ||
    v === 'updates' ||
    v === 'tasks'
  ) {
    return v
  }
  return 'ssh'
}

const route = useRoute()
const router = useRouter()
const store = useSecurityStore()
const message = useMessage()

const activeTab = ref<SecurityTab>(tabFromQuery(route.query.tab))

watch(
  () => route.query.tab,
  (v) => {
    const tab = tabFromQuery(v)
    if (tab !== activeTab.value) activeTab.value = tab
  }
)

function setTab(tab: SecurityTab): void {
  activeTab.value = tab
  if (tabFromQuery(route.query.tab) === tab) return
  void router.replace({ query: { ...route.query, tab: tab === 'ssh' ? undefined : tab } })
}

function onTabChange(name: string): void {
  setTab(tabFromQuery(name))
}

function tabLabel(tab: SecurityTab): string {
  const hit = TABS.find((x) => x.key === tab)
  return hit === undefined ? tab : t(hit.label)
}

/* ---------------- 任务详情 Drawer（页头横幅 / 安装任务 / 任务页签共用） ---------------- */

const taskDrawerShow = ref(false)
const taskDrawerId = ref<number | null>(null)

function openTaskDrawer(taskId: number | null): void {
  if (taskId === null) return
  taskDrawerId.value = taskId
  taskDrawerShow.value = true
}

function gotoTasks(taskId: number | null): void {
  if (taskId === null) return
  setTab('tasks')
  openTaskDrawer(taskId)
}

function viewInFlightTask(): void {
  gotoTasks(store.inFlightTaskId)
}

/* ---------------- 在途任务横幅 ---------------- */

function inFlightText(): string {
  const id = store.inFlightTaskId
  if (id === null) return ''
  const action =
    store.inFlightAction !== null ? dictItem(SECURITY_TASK_ACTION, store.inFlightAction).label : ''
  const status =
    store.inFlightStatus !== null ? dictItem(SECURITY_TASK_STATUS, store.inFlightStatus).label : ''
  const parts = [`#${id}`, action, status].filter((p) => p !== '')
  return t('安全任务 {detail} 正在执行。任务结束前不能发起新的安装任务。', {
    detail: parts.join(' · ')
  })
}

watch(
  () => store.lastTerminal,
  (ev) => {
    if (ev === null) return
    if (ev.status === 'succeeded') {
      message.success(t('任务完成'))
    } else {
      message.error(t('任务失败：{error}', { error: ev.error ?? t('未知错误') }))
    }
  }
)

onMounted(() => {
  void store.loadInFlight()
})

onUnmounted(() => {
  store.closeTask()
  store.dispose()
})
</script>

<template>
  <div class="sec-page">
    <!-- 页头：标题 + 说明条 + 在途任务横幅 -->
    <n-card size="small">
      <h2 class="sec-page-title">{{ t('服务器安全') }}</h2>
      <n-alert type="info" :show-icon="true">
        {{ t('管理 SSH 登录、fail2ban 登录防护、Linux 系统用户与 sudo 授权、安全基线巡检和系统安全更新。修改配置前会先自动备份，校验失败会自动回滚；所有变更都会记入审计日志。') }}
      </n-alert>
      <n-alert v-if="store.inFlightTaskId !== null" type="info" class="sec-inflight">
        {{ inFlightText() }}
        <span class="sec-alert-action">
          <n-button text type="primary" size="small" @click="viewInFlightTask">
            {{ t('查看任务') }}
          </n-button>
        </span>
      </n-alert>
    </n-card>

    <!-- 七页签（show：进入才挂载懒加载，切走保留已加载数据） -->
    <NTabs v-model:value="activeTab" type="line" @update:value="onTabChange">
      <NTabPane
        v-for="tab in TABS"
        :key="tab.key"
        :name="tab.key"
        :tab="tabLabel(tab.key)"
        display-directive="show"
      >
        <SshTab v-if="tab.key === 'ssh'" />
        <Fail2banTab v-else-if="tab.key === 'fail2ban'" @goto-tasks="gotoTasks" />
        <UsersTab v-else-if="tab.key === 'users'" />
        <SudoTab v-else-if="tab.key === 'sudo'" />
        <CheckTab v-else-if="tab.key === 'check'" />
        <UpdatesTab v-else-if="tab.key === 'updates'" @goto-task="gotoTasks" />
        <TasksTab v-else-if="tab.key === 'tasks'" @open-task="openTaskDrawer" />
      </NTabPane>
    </NTabs>

    <!-- 任务详情 Drawer（两角色可看；在途 2s 轮询由 store 承载） -->
    <TaskDetailDrawer v-model:show="taskDrawerShow" :task-id="taskDrawerId" />
  </div>
</template>

<style scoped>
.sec-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}
.sec-page-title {
  margin: 0 0 8px;
  font-size: 18px;
  font-weight: 600;
}
.sec-inflight {
  margin-top: 8px;
}
</style>
