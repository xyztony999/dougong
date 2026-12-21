<script setup lang="ts">
/**
 * 一键部署（/deploy，PageSpec app-mgmt v1.6 增量 v1.5 + v1.6；api-app-mgmt.md v1.8）——
 * 混合列表页：
 *   A. 应用目录：16 内置模板 + 自定义模板卡片（来源 Tag、分类筛选项、admin「新建自定义模板」/
 *      自定义模板「编辑」「删除」）；仅 admin 显示「部署」按钮。
 *   B. 已部署应用：状态 Tag / 访问入口 / 镜像 +「有新版本」/ 安装目录 / 端口 / 创建时间 /
 *      操作列（启动/停止/重启、修改配置、升级、备份、日志、备份记录、任务记录、移除；
 *      在途任务时写入口全部禁用并替换为「任务进行中」+「查看任务」）；readonly 仅保留
 *      日志 / 备份记录 / 任务记录（写入口不渲染——只读负空间）。
 * 写弹窗（部署/结果/移除/自定义模板/修改配置/升级/备份）仅 admin 挂载；
 * 日志抽屉、备份记录抽屉、任务记录抽屉两角色共用。
 * 刷新纪律：进入页面并行拉取 templateList + appList；部署/移除/启停重启/修改配置/模板保存删除后
 * 重拉对应清单；升级/备份任务终态由任务记录抽屉 emit app-changed 重拉 appList。
 */
import { computed, h, onMounted, ref, type VNode } from 'vue'
import { NButton, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import {
  deployAppList,
  deployAppRestart,
  deployAppStart,
  deployAppStop,
  deployTemplateList
} from '@/api/deploy'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import type {
  DeployAppCreateData,
  DeployedAppItem,
  DeployTemplateItem
} from '@/types/deploy'
import { formatDateTime } from '@/utils/format'
import DeployBackupModal from './components/DeployBackupModal.vue'
import DeployBackupsDrawer from './components/DeployBackupsDrawer.vue'
import DeployConfigModal from './components/DeployConfigModal.vue'
import DeployFormModal from './components/DeployFormModal.vue'
import DeployLogDrawer from './components/DeployLogDrawer.vue'
import DeployRemoveModal from './components/DeployRemoveModal.vue'
import DeployResultModal from './components/DeployResultModal.vue'
import DeployTasksDrawer from './components/DeployTasksDrawer.vue'
import DeployTemplateDeleteModal from './components/DeployTemplateDeleteModal.vue'
import DeployTemplateModal from './components/DeployTemplateModal.vue'
import DeployUpgradeModal from './components/DeployUpgradeModal.vue'
import {
  deployAccessIsLink,
  deployAccessUrl,
  deployAppLocked,
  deployCanStart,
  deployCanStopOrRestart,
  deployCategoryItem,
  deployCategoryOptions,
  deployErrorText,
  deploySourceItem,
  deployStatusItem,
  deployWriteError,
  sortDeployTemplates
} from './check'

type DeployOp = 'start' | 'stop' | 'restart'

const auth = useAuthStore()
const message = useMessage()
const currentHostname = typeof window !== 'undefined' ? window.location.hostname : ''

const templates = ref<DeployTemplateItem[]>([])
const templatesLoading = ref(false)
const templatesError = ref<string | null>(null)
const categoryFilter = ref('')

const apps = ref<DeployedAppItem[]>([])
const appsLoading = ref(false)
const appsError = ref<string | null>(null)

const formShow = ref(false)
const formTemplate = ref<DeployTemplateItem | null>(null)
const resultShow = ref(false)
const resultData = ref<DeployAppCreateData | null>(null)
const removeShow = ref(false)
const removeTarget = ref<DeployedAppItem | null>(null)
const logShow = ref(false)
const logProject = ref('')

const templateModalShow = ref(false)
const templateEditing = ref<DeployTemplateItem | null>(null)
const templateDeleteShow = ref(false)
const templateDeleting = ref<DeployTemplateItem | null>(null)

const configShow = ref(false)
const configTarget = ref<DeployedAppItem | null>(null)
const upgradeShow = ref(false)
const upgradeTarget = ref<DeployedAppItem | null>(null)
const backupShow = ref(false)
const backupTarget = ref<DeployedAppItem | null>(null)

const backupsShow = ref(false)
const backupsProject = ref('')
const backupsFocusId = ref<number | null>(null)
const tasksShow = ref(false)
const tasksProject = ref('')
const tasksFocusId = ref<number | null>(null)

/** 操作中标识（`${project}:${op}`）；非空时所有写按钮禁用（一次点击一个写请求） */
const actingKey = ref<string | null>(null)

const categoryOptions = computed(() => deployCategoryOptions())

function opKey(project: string, op: DeployOp): string {
  return `${project}:${op}`
}

async function loadTemplates(): Promise<void> {
  templatesLoading.value = true
  templatesError.value = null
  try {
    const data = await deployTemplateList(categoryFilter.value === '' ? undefined : categoryFilter.value)
    templates.value = sortDeployTemplates(data.items ?? [])
  } catch (e) {
    templatesError.value = deployErrorText(e)
  } finally {
    templatesLoading.value = false
  }
}

function onCategoryChange(value: string | null): void {
  categoryFilter.value = value ?? ''
  void loadTemplates()
}

async function loadApps(): Promise<void> {
  appsLoading.value = true
  appsError.value = null
  try {
    const data = await deployAppList()
    apps.value = data.items ?? []
  } catch (e) {
    appsError.value = deployErrorText(e)
  } finally {
    appsLoading.value = false
  }
}

function openDeploy(tpl: DeployTemplateItem): void {
  if (!auth.isAdmin) return
  formTemplate.value = tpl
  formShow.value = true
}

function onDeployed(data: DeployAppCreateData): void {
  formShow.value = false
  resultData.value = data
  resultShow.value = true
}

function onResultDone(): void {
  resultData.value = null
  void loadApps()
}

function openRemove(row: DeployedAppItem): void {
  if (!auth.isAdmin || deployAppLocked(row)) return
  removeTarget.value = row
  removeShow.value = true
}

function onRemoved(): void {
  void loadApps()
}

function openLogs(row: DeployedAppItem): void {
  logProject.value = row.project
  logShow.value = true
}

/** ---- 自定义模板管理（admin） ---- */

function openTemplateCreate(): void {
  if (!auth.isAdmin) return
  templateEditing.value = null
  templateModalShow.value = true
}

function openTemplateEdit(tpl: DeployTemplateItem): void {
  if (!auth.isAdmin || tpl.source !== 'custom') return
  templateEditing.value = tpl
  templateModalShow.value = true
}

function openTemplateDelete(tpl: DeployTemplateItem): void {
  if (!auth.isAdmin || tpl.source !== 'custom') return
  templateDeleting.value = tpl
  templateDeleteShow.value = true
}

function onTemplateSaved(): void {
  void loadTemplates()
}

function onTemplateDeleted(): void {
  templateDeleting.value = null
  void loadTemplates()
}

/** ---- 已部署应用增强操作（admin；runningTaskId 非空全部禁用并引导查看任务） ---- */

function openConfig(row: DeployedAppItem): void {
  if (!auth.isAdmin || deployAppLocked(row)) return
  configTarget.value = row
  configShow.value = true
}

function openUpgrade(row: DeployedAppItem): void {
  if (!auth.isAdmin || deployAppLocked(row)) return
  upgradeTarget.value = row
  upgradeShow.value = true
}

function openBackup(row: DeployedAppItem): void {
  if (!auth.isAdmin || deployAppLocked(row)) return
  backupTarget.value = row
  backupShow.value = true
}

function onConfigSaved(): void {
  configTarget.value = null
  void loadApps()
}

function onUpgradeBackup(): void {
  backupTarget.value = upgradeTarget.value
  backupShow.value = true
}

function onUpgraded(taskId: number): void {
  const project = upgradeTarget.value?.project ?? ''
  upgradeTarget.value = null
  void loadApps()
  openTasks(project, taskId)
}

function onBacked(payload: { taskId: number; backupId: number }): void {
  const project = backupTarget.value?.project ?? ''
  backupTarget.value = null
  void loadApps()
  openBackups(project, payload.backupId)
}

function onViewTaskFromModal(taskId: number): void {
  openTasks('', taskId)
}

function onOpenBackupsFromTask(payload: { project: string; backupId: number }): void {
  openBackups(payload.project, payload.backupId)
}

function openBackups(project = '', focusBackupId: number | null = null): void {
  backupsProject.value = project
  backupsFocusId.value = focusBackupId
  backupsShow.value = true
}

function openTasks(project = '', focusTaskId: number | null = null): void {
  tasksProject.value = project
  tasksFocusId.value = focusTaskId
  tasksShow.value = true
}

async function operate(row: DeployedAppItem, op: DeployOp): Promise<void> {
  if (!auth.isAdmin || actingKey.value !== null) return
  if (deployAppLocked(row)) return
  if (op === 'start' && !deployCanStart(row.status)) return
  if (op !== 'start' && !deployCanStopOrRestart(row.status)) return
  actingKey.value = opKey(row.project, op)
  try {
    if (op === 'start') await deployAppStart({ project: row.project })
    else if (op === 'stop') await deployAppStop({ project: row.project })
    else await deployAppRestart({ project: row.project })
    message.success(op === 'start' ? t('已启动') : op === 'stop' ? t('已停止') : t('已重启'))
    await loadApps()
  } catch (e) {
    const info = deployWriteError(e)
    message.error(info.text)
    if (info.taskId !== null) openTasks(row.project, info.taskId)
  } finally {
    actingKey.value = null
  }
}

function renderActions(row: DeployedAppItem): VNode {
  const nodes: VNode[] = []
  const busy = actingKey.value !== null
  const locked = deployAppLocked(row)
  if (locked) {
    // 在途任务：写入口全部禁用并替换为「任务进行中」+「查看任务」主入口
    nodes.push(
      h(
        NTag,
        { key: 'locked', type: 'info', size: 'small', bordered: false },
        { default: () => t('任务进行中') }
      ),
      h(
        NButton,
        {
          key: 'view-task',
          size: 'small',
          type: 'primary',
          onClick: () => openTasks(row.project, row.runningTaskId)
        },
        { default: () => t('查看任务') }
      )
    )
  }
  if (auth.isAdmin && !locked) {
    nodes.push(
      h(
        NButton,
        {
          key: 'start',
          size: 'small',
          loading: actingKey.value === opKey(row.project, 'start'),
          disabled: busy || !deployCanStart(row.status),
          onClick: () => void operate(row, 'start')
        },
        { default: () => t('启动') }
      ),
      h(
        NButton,
        {
          key: 'stop',
          size: 'small',
          loading: actingKey.value === opKey(row.project, 'stop'),
          disabled: busy || !deployCanStopOrRestart(row.status),
          onClick: () => void operate(row, 'stop')
        },
        { default: () => t('停止') }
      ),
      h(
        NButton,
        {
          key: 'restart',
          size: 'small',
          loading: actingKey.value === opKey(row.project, 'restart'),
          disabled: busy || !deployCanStopOrRestart(row.status),
          onClick: () => void operate(row, 'restart')
        },
        { default: () => t('重启') }
      ),
      h(
        NButton,
        { key: 'config', size: 'small', disabled: busy, onClick: () => openConfig(row) },
        { default: () => t('修改配置') }
      ),
      h(
        NButton,
        {
          key: 'upgrade',
          size: 'small',
          type: row.upgradeAvailable ? 'primary' : 'default',
          disabled: busy,
          onClick: () => openUpgrade(row)
        },
        { default: () => t('升级') }
      ),
      h(
        NButton,
        { key: 'backup', size: 'small', disabled: busy, onClick: () => openBackup(row) },
        { default: () => t('备份') }
      )
    )
  }
  nodes.push(
    h(
      NButton,
      { key: 'logs', size: 'small', onClick: () => openLogs(row) },
      { default: () => t('日志') }
    ),
    h(
      NButton,
      { key: 'backups', size: 'small', onClick: () => openBackups(row.project) },
      { default: () => t('备份记录') }
    ),
    h(
      NButton,
      { key: 'tasks', size: 'small', onClick: () => openTasks(row.project) },
      { default: () => t('任务记录') }
    )
  )
  if (auth.isAdmin && !locked) {
    nodes.push(
      h(
        NButton,
        {
          key: 'remove',
          size: 'small',
          type: 'error',
          ghost: true,
          disabled: busy,
          onClick: () => openRemove(row)
        },
        { default: () => t('移除') }
      )
    )
  }
  return h('div', { class: 'row-actions' }, nodes)
}

/** 表格横向滚动宽度（固定操作列需要 scroll-x） */
const tableScrollX = computed(() => (auth.isAdmin ? 2180 : 1880))

const columns = computed<DataTableColumns<DeployedAppItem>>(() => {
  const admin = auth.isAdmin
  return [
    {
      title: t('应用'),
      key: 'app',
      minWidth: 180,
      render: (row) =>
        h('div', { class: 'cell-app' }, [
          h('div', { class: 'cell-app-name' }, row.templateName !== '' ? row.templateName : row.templateId),
          h('div', { class: 'cell-app-project' }, row.project)
        ])
    },
    {
      title: t('状态'),
      key: 'status',
      width: 110,
      render: (row) => {
        const item = deployStatusItem(row.status)
        return h(
          NTag,
          { type: item.tag, size: 'small', bordered: false },
          { default: () => item.label }
        )
      }
    },
    {
      title: t('访问入口'),
      key: 'access',
      minWidth: 220,
      render: (row) => {
        const url = deployAccessUrl(row, currentHostname)
        if (deployAccessIsLink(row)) {
          return h(
            'a',
            { class: 'cell-entry', href: url, target: '_blank', rel: 'noopener noreferrer' },
            url
          )
        }
        return h('span', { class: 'cell-entry-text' }, url)
      }
    },
    {
      title: t('镜像'),
      key: 'image',
      minWidth: 220,
      render: (row) => {
        const kids: VNode[] = []
        if (row.image === '') {
          kids.push(h('span', { class: 'cell-image-empty' }, t('未知')))
        } else {
          kids.push(h('span', { class: 'cell-mono' }, row.image))
        }
        if (row.upgradeAvailable) {
          kids.push(
            h(
              NTag,
              {
                type: 'warning',
                size: 'small',
                bordered: false,
                title: t('模板镜像已更新为 {templateImage}；可点「升级」拉取并重建', {
                  templateImage: row.templateImage
                })
              },
              { default: () => t('有新版本') }
            )
          )
        }
        return h('span', { class: 'cell-image' }, kids)
      }
    },
    {
      title: t('安装目录'),
      key: 'directory',
      minWidth: 200,
      ellipsis: { tooltip: true },
      render: (row) => h('span', { class: 'cell-mono', title: row.directory }, row.directory)
    },
    {
      title: t('端口'),
      key: 'hostPort',
      width: 90
    },
    {
      title: t('创建时间'),
      key: 'createdAt',
      width: 180,
      render: (row) => formatDateTime(row.createdAt)
    },
    {
      title: t('操作'),
      key: 'actions',
      width: admin ? 560 : 220,
      fixed: 'right',
      render: (row) => renderActions(row)
    }
  ]
})

onMounted(() => {
  void Promise.all([loadTemplates(), loadApps()])
})
</script>

<template>
  <div class="page">
    <div class="page-head">
      <h1 class="page-title">{{ t('一键部署') }}</h1>
      <div class="head-actions">
        <n-button size="small" @click="openBackups()">{{ t('备份记录') }}</n-button>
        <n-button size="small" @click="openTasks()">{{ t('任务记录') }}</n-button>
      </div>
    </div>

    <n-card :title="t('应用目录')">
      <template #header-extra>
        <div class="catalog-tools">
          <n-select
            size="small"
            class="category-filter"
            :value="categoryFilter"
            :options="categoryOptions"
            @update:value="onCategoryChange"
          />
          <n-button v-if="auth.isAdmin" size="small" type="primary" @click="openTemplateCreate">
            {{ t('新建自定义模板') }}
          </n-button>
        </div>
      </template>
      <n-alert v-if="templatesError" type="error">
        {{ templatesError }}
        <n-button size="tiny" @click="loadTemplates">{{ t('重试') }}</n-button>
      </n-alert>
      <n-spin v-else :show="templatesLoading">
        <div v-if="!templatesLoading && templates.length === 0" class="empty-wrap">
          <n-empty :description="t('暂无可用模板')" />
          <n-button size="small" @click="loadTemplates">{{ t('重试') }}</n-button>
        </div>
        <div v-else class="template-grid">
          <div
            v-for="tpl in templates"
            :key="tpl.id"
            class="template-card"
            :class="{ 'template-card--custom': tpl.source === 'custom' }"
          >
            <div class="template-head">
              <span class="template-name">{{ tpl.name }}</span>
              <div class="template-tags">
                <n-tag
                  :type="deployCategoryItem(tpl.category).tag"
                  size="small"
                  :bordered="false"
                >
                  {{ deployCategoryItem(tpl.category).label }}
                </n-tag>
                <n-tag :type="deploySourceItem(tpl.source).tag" size="small" :bordered="false">
                  {{ deploySourceItem(tpl.source).label }}
                </n-tag>
              </div>
            </div>
            <p class="template-summary">{{ t(tpl.summary) }}</p>
            <p class="template-desc">{{ t(tpl.description) }}</p>
            <div class="template-meta">
              <span>{{ t('默认端口：{port}', { port: tpl.defaultHostPort }) }}</span>
              <span class="template-image">{{ t('镜像：{image}', { image: tpl.image }) }}</span>
            </div>
            <div class="template-foot">
              <n-tag v-if="tpl.requiresDatabase" type="warning" size="small">
                {{ t('需要数据库') }}
              </n-tag>
              <span v-else class="template-spacer"></span>
              <div v-if="auth.isAdmin" class="template-actions">
                <template v-if="tpl.source === 'custom'">
                  <n-button size="small" @click="openTemplateEdit(tpl)">
                    {{ t('编辑') }}
                  </n-button>
                  <n-button size="small" type="error" ghost @click="openTemplateDelete(tpl)">
                    {{ t('删除') }}
                  </n-button>
                </template>
                <n-button
                  v-if="auth.isAdmin"
                  type="primary"
                  size="small"
                  @click="openDeploy(tpl)"
                >
                  {{ t('部署') }}
                </n-button>
              </div>
            </div>
          </div>
        </div>
      </n-spin>
    </n-card>

    <n-card :title="t('已部署应用')">
      <template #header-extra>
        <n-button size="small" :loading="appsLoading" @click="loadApps">{{ t('刷新') }}</n-button>
      </template>
      <n-alert v-if="appsError" type="error">
        {{ appsError }}
        <n-button size="tiny" @click="loadApps">{{ t('重试') }}</n-button>
      </n-alert>
      <n-data-table
        v-else
        :columns="columns"
        :data="apps"
        :loading="appsLoading"
        :row-key="(row: DeployedAppItem) => row.project"
        :scroll-x="tableScrollX"
        :bordered="false"
      >
        <template #empty>
          <n-empty v-if="!appsLoading" :description="t('还没有部署应用')" />
        </template>
      </n-data-table>
    </n-card>

    <!-- 写入口仅 admin 挂载（只读负空间） -->
    <deploy-form-modal
      v-if="auth.isAdmin"
      v-model:show="formShow"
      :template="formTemplate"
      @deployed="onDeployed"
    />
    <deploy-result-modal
      v-if="auth.isAdmin"
      v-model:show="resultShow"
      :result="resultData"
      @done="onResultDone"
    />
    <deploy-remove-modal
      v-if="auth.isAdmin"
      v-model:show="removeShow"
      :app="removeTarget"
      @removed="onRemoved"
    />
    <deploy-template-modal
      v-if="auth.isAdmin"
      v-model:show="templateModalShow"
      :template="templateEditing"
      @saved="onTemplateSaved"
    />
    <deploy-template-delete-modal
      v-if="auth.isAdmin"
      v-model:show="templateDeleteShow"
      :template="templateDeleting"
      @deleted="onTemplateDeleted"
    />
    <deploy-config-modal
      v-if="auth.isAdmin"
      v-model:show="configShow"
      :app="configTarget"
      @saved="onConfigSaved"
      @view-task="onViewTaskFromModal"
    />
    <deploy-upgrade-modal
      v-if="auth.isAdmin"
      v-model:show="upgradeShow"
      :app="upgradeTarget"
      @upgraded="onUpgraded"
      @backup="onUpgradeBackup"
      @view-task="onViewTaskFromModal"
    />
    <deploy-backup-modal
      v-if="auth.isAdmin"
      v-model:show="backupShow"
      :app="backupTarget"
      @backed="onBacked"
      @view-task="onViewTaskFromModal"
    />
    <deploy-log-drawer v-model:show="logShow" :project="logProject" />
    <deploy-backups-drawer
      v-model:show="backupsShow"
      :project="backupsProject"
      :focus-backup-id="backupsFocusId"
    />
    <deploy-tasks-drawer
      v-model:show="tasksShow"
      :project="tasksProject"
      :focus-task-id="tasksFocusId"
      @app-changed="loadApps"
      @open-backups="onOpenBackupsFromTask"
    />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 650;
  color: var(--dg-text-1);
}
.head-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
.catalog-tools {
  display: flex;
  align-items: center;
  gap: 8px;
}
.category-filter {
  width: 150px;
}
.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}
.template-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 16px;
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  background: var(--dg-surface-1);
}
.template-card--custom {
  border-style: dashed;
}
.template-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.template-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--dg-text-1);
}
.template-tags {
  display: flex;
  align-items: center;
  gap: 4px;
  flex: none;
}
.template-summary {
  margin: 0;
  font-size: 13px;
  font-weight: 500;
  color: var(--dg-text-1);
}
.template-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--dg-text-2);
}
.template-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 12px;
  color: var(--dg-text-3);
}
.template-image {
  font-family: var(--dg-font-mono);
  word-break: break-all;
}
.template-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: auto;
  padding-top: 4px;
}
.template-spacer {
  flex: 1;
}
.template-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}
.empty-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 24px 0;
}
:deep(.cell-app) {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
:deep(.cell-app-name) {
  font-weight: 600;
  color: var(--dg-text-1);
}
:deep(.cell-app-project),
:deep(.cell-mono) {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  color: var(--dg-text-2);
}
:deep(.cell-image) {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
}
:deep(.cell-image-empty) {
  font-size: 12px;
  color: var(--dg-text-3);
}
:deep(.cell-entry) {
  color: var(--dg-primary);
  text-decoration: none;
  word-break: break-all;
}
:deep(.cell-entry:hover) {
  text-decoration: underline;
}
:deep(.cell-entry-text) {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
:deep(.row-actions) {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
</style>
