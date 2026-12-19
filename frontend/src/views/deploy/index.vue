<script setup lang="ts">
/**
 * 一键部署（/deploy，PageSpec app-mgmt v1.5 增量；api-app-mgmt.md v1.7）——混合列表页：
 *   A. 应用目录：内置 8 模板卡片网格（名称/分类 Tag/简介/说明/默认端口/镜像/需要数据库）；
 *      仅 admin 显示「部署」按钮。
 *   B. 已部署应用：状态 Tag（实时投影）/访问入口/安装目录/端口/创建时间/操作列；
 *      行操作启动/停止/重启/日志/移除（按状态启用，操作中 loading 防重复），
 *      只读仅「日志」；写入口不渲染（只读负空间 5 项）。
 * 部署弹窗/部署结果弹窗/移除确认弹窗仅 admin 挂载（v-if="auth.isAdmin"）；
 * 日志抽屉两角色共用（标题「应用日志 · <project>」，tail 200/500/1000 默认 500）。
 * 刷新纪律：进入页面并行拉取 templateList + appList；模板会话内不重复拉取（失败/空重试除外）；
 * 部署完成/移除/启停重启成功后重拉 appList。
 */
import { computed, h, onMounted, ref, type VNode } from 'vue'
import { NButton, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { deployAppList, deployAppRestart, deployAppStart, deployAppStop, deployTemplateList } from '@/api/deploy'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import type { DeployAppCreateData, DeployedAppItem, DeployTemplateItem } from '@/types/deploy'
import { formatDateTime } from '@/utils/format'
import DeployFormModal from './components/DeployFormModal.vue'
import DeployLogDrawer from './components/DeployLogDrawer.vue'
import DeployRemoveModal from './components/DeployRemoveModal.vue'
import DeployResultModal from './components/DeployResultModal.vue'
import {
  deployAccessIsLink,
  deployAccessUrl,
  deployCanStart,
  deployCanStopOrRestart,
  deployCategoryItem,
  deployErrorText,
  deployStatusItem,
  sortDeployTemplates
} from './check'

type DeployOp = 'start' | 'stop' | 'restart'

const auth = useAuthStore()
const message = useMessage()
const currentHostname = typeof window !== 'undefined' ? window.location.hostname : ''

const templates = ref<DeployTemplateItem[]>([])
const templatesLoading = ref(false)
const templatesError = ref<string | null>(null)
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

/** 操作中标识（`${project}:${op}`）；非空时所有写按钮禁用（一次点击一个写请求） */
const actingKey = ref<string | null>(null)

function opKey(project: string, op: DeployOp): string {
  return `${project}:${op}`
}

async function loadTemplates(): Promise<void> {
  templatesLoading.value = true
  templatesError.value = null
  try {
    const data = await deployTemplateList()
    templates.value = sortDeployTemplates(data.items ?? [])
  } catch (e) {
    templatesError.value = deployErrorText(e)
  } finally {
    templatesLoading.value = false
  }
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
  if (!auth.isAdmin) return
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

async function operate(row: DeployedAppItem, op: DeployOp): Promise<void> {
  if (!auth.isAdmin || actingKey.value !== null) return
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
    message.error(deployErrorText(e))
  } finally {
    actingKey.value = null
  }
}

function renderActions(row: DeployedAppItem): VNode {
  const nodes: VNode[] = []
  const busy = actingKey.value !== null
  if (auth.isAdmin) {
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
      )
    )
  }
  nodes.push(
    h(
      NButton,
      { key: 'logs', size: 'small', onClick: () => openLogs(row) },
      { default: () => t('日志') }
    )
  )
  if (auth.isAdmin) {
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
const tableScrollX = computed(() => (auth.isAdmin ? 1320 : 1070))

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
      width: admin ? 340 : 90,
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
    </div>

    <n-card :title="t('应用目录')">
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
          <div v-for="tpl in templates" :key="tpl.id" class="template-card">
            <div class="template-head">
              <span class="template-name">{{ tpl.name }}</span>
              <n-tag
                :type="deployCategoryItem(tpl.category).tag"
                size="small"
                :bordered="false"
              >
                {{ deployCategoryItem(tpl.category).label }}
              </n-tag>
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

    <!-- 写入口仅 admin 挂载（只读负空间：部署/结果/移除弹窗不渲染） -->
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
    <deploy-log-drawer v-model:show="logShow" :project="logProject" />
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
