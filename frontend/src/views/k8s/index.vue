<script setup lang="ts">
import { computed, ref } from 'vue'
import { useMessage, type DataTableColumns } from 'naive-ui'
import { ApiError } from '@/api/http'
import {
  k8sClear,
  k8sDeletePod,
  k8sDeployments,
  k8sNamespaces,
  k8sPodLogs,
  k8sPods,
  k8sRestart,
  k8sSave,
  k8sScale,
  k8sStatus
} from '@/api/k8s'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import type { K8sDeployment, K8sPod, K8sStatus } from './check'

const auth = useAuthStore()
const message = useMessage()

const status = ref<K8sStatus | null>(null)
const loading = ref(false)
const paste = ref('')
const saving = ref(false)
const namespace = ref<string | null>(null)
const namespaces = ref<string[]>([])
const deployments = ref<K8sDeployment[]>([])
const pods = ref<K8sPod[]>([])
const picked = ref<string | null>(null)
const replicas = ref(1)
const acting = ref(false)
const logShow = ref(false)
const logTitle = ref('')
const logText = ref('')

const namespaceOptions = computed(() => namespaces.value.map((name) => ({ label: name, value: name })))
const pickedDep = computed(() => deployments.value.find((item) => item.name === picked.value) ?? null)

const depColumns = computed<DataTableColumns<K8sDeployment>>(() => [
  { type: 'selection', multiple: false },
  { title: t('名称'), key: 'name' },
  { title: t('副本'), key: 'replicas', width: 80 },
  { title: t('就绪'), key: 'ready', width: 80 },
  { title: t('镜像'), key: 'image' }
])
const podColumns = computed<DataTableColumns<K8sPod>>(() => [
  { title: t('名称'), key: 'name' },
  { title: t('状态'), key: 'phase', width: 110 },
  { title: t('就绪'), key: 'ready', width: 80 },
  { title: t('节点'), key: 'node' },
  { title: t('重启次数'), key: 'restarts', width: 100 }
])

function failText(e: unknown): string {
  if (!(e instanceof ApiError)) return t('操作失败')
  const data = e.data
  if (data && typeof data === 'object' && data !== null && 'reason' in data) {
    const reason = (data as { reason?: unknown }).reason
    if (typeof reason === 'string' && reason !== '') {
      return t('{message}：{reason}', { message: e.message, reason })
    }
  }
  return e.message
}

function statusText(): string {
  if (status.value === null) return ''
  if (!status.value.configured) {
    return auth.isAdmin
      ? t('还没有 kubeconfig。可以粘贴一份，或把文件放在默认位置（当前用户的 .kube/config，或 /root/.kube/config）。')
      : t('还没有 kubeconfig。请管理员粘贴，或把文件放在默认位置。')
  }
  const from = status.value.source === 'stored' ? t('已保存的 kubeconfig') : t('本机 kubeconfig 文件')
  return t('正在使用{source}。集群 {server}，上下文 {context}。', {
    source: from,
    server: status.value.server,
    context: status.value.context || t('未命名')
  })
}

async function loadStatus(): Promise<void> {
  status.value = await k8sStatus()
}

async function loadNamespaces(): Promise<void> {
  if (!status.value?.configured) {
    namespaces.value = []
    namespace.value = null
    deployments.value = []
    pods.value = []
    return
  }
  const data = await k8sNamespaces()
  namespaces.value = (data.items ?? []).map((item) => item.name)
  if (!namespace.value || !namespaces.value.includes(namespace.value)) {
    namespace.value = namespaces.value[0] ?? null
  }
  await loadWorkloads()
}

async function loadWorkloads(): Promise<void> {
  picked.value = null
  if (!namespace.value) {
    deployments.value = []
    pods.value = []
    return
  }
  const [deps, podList] = await Promise.all([
    k8sDeployments(namespace.value),
    k8sPods(namespace.value)
  ])
  deployments.value = deps.items ?? []
  pods.value = podList.items ?? []
}

async function refresh(): Promise<void> {
  loading.value = true
  try {
    await loadStatus()
    await loadNamespaces()
  } catch (e) {
    message.error(failText(e))
  } finally {
    loading.value = false
  }
}

async function save(): Promise<void> {
  if (!paste.value.trim()) {
    message.warning(t('请先粘贴 kubeconfig'))
    return
  }
  saving.value = true
  try {
    status.value = await k8sSave(paste.value)
    paste.value = ''
    message.success(t('已保存，内容不会再显示'))
    await loadNamespaces()
  } catch (e) {
    message.error(failText(e))
  } finally {
    saving.value = false
  }
}

async function clearSaved(): Promise<void> {
  saving.value = true
  try {
    status.value = await k8sClear()
    message.success(t('已改回读取本机文件'))
    await loadNamespaces()
  } catch (e) {
    message.error(failText(e))
  } finally {
    saving.value = false
  }
}

function onPick(keys: Array<string | number>): void {
  const name = keys.length > 0 ? String(keys[0]) : null
  picked.value = name
  const row = deployments.value.find((item) => item.name === name)
  if (row) replicas.value = row.replicas
}

async function scale(): Promise<void> {
  if (!namespace.value || !picked.value) return
  acting.value = true
  try {
    await k8sScale(namespace.value, picked.value, replicas.value)
    message.success(t('已调整副本数'))
    await loadWorkloads()
  } catch (e) {
    message.error(failText(e))
  } finally {
    acting.value = false
  }
}

async function restart(): Promise<void> {
  if (!namespace.value || !picked.value) return
  acting.value = true
  try {
    await k8sRestart(namespace.value, picked.value)
    message.success(t('已触发滚动重启'))
  } catch (e) {
    message.error(failText(e))
  } finally {
    acting.value = false
  }
}

async function openLog(row: K8sPod): Promise<void> {
  if (!namespace.value) return
  logTitle.value = row.name
  logText.value = ''
  logShow.value = true
  try {
    const data = await k8sPodLogs(namespace.value, row.name, 200)
    logText.value = (data.lines ?? []).join('\n') || t('没有日志')
  } catch (e) {
    logText.value = failText(e)
  }
}

async function removePod(row: K8sPod): Promise<void> {
  if (!namespace.value) return
  acting.value = true
  try {
    await k8sDeletePod(namespace.value, row.name)
    message.success(t('已删除 Pod'))
    await loadWorkloads()
  } catch (e) {
    message.error(failText(e))
  } finally {
    acting.value = false
  }
}

void refresh()
</script>

<template>
  <div class="page">
    <n-card title="Kubernetes">
      <p class="hint">{{ t('接管这台机器上已经装好的集群。面板不安装集群，也不应用任意 YAML。') }}</p>
      <p class="hint">{{ statusText() }}</p>
      <n-button size="small" :loading="loading" @click="refresh">{{ t('刷新') }}</n-button>

      <div v-if="auth.isAdmin" class="block">
        <p class="hint">{{ t('粘贴 kubeconfig。保存后只留在这台机器上，接口和这个页面都不会再把内容显示出来。') }}</p>
        <n-input
          v-model:value="paste"
          type="textarea"
          :placeholder="t('粘贴 kubeconfig')"
          :autosize="{ minRows: 4, maxRows: 10 }"
        />
        <div class="row">
          <n-button type="primary" :loading="saving" @click="save">{{ t('保存') }}</n-button>
          <n-popconfirm v-if="status?.source === 'stored'" @positive-click="clearSaved">
            <template #trigger>
              <n-button :loading="saving">{{ t('改用本机文件') }}</n-button>
            </template>
            {{ t('删掉已保存的内容，改回读取本机 kubeconfig 文件？') }}
          </n-popconfirm>
        </div>
      </div>
    </n-card>

    <n-card :title="t('命名空间')" class="gap">
      <n-select
        v-model:value="namespace"
        :options="namespaceOptions"
        :placeholder="t('选择命名空间')"
        @update:value="loadWorkloads"
      />
    </n-card>

    <n-card :title="t('工作负载')" class="gap">
      <n-data-table
        :columns="depColumns"
        :data="deployments"
        :row-key="(row: K8sDeployment) => row.name"
        :checked-row-keys="picked ? [picked] : []"
        @update:checked-row-keys="onPick"
      />
      <div v-if="auth.isAdmin" class="row">
        <span>{{ t('副本数') }}</span>
        <n-input-number v-model:value="replicas" :min="0" :max="100" />
        <n-button :disabled="!pickedDep" :loading="acting" @click="scale">{{ t('调整副本') }}</n-button>
        <n-button :disabled="!pickedDep" :loading="acting" @click="restart">{{ t('滚动重启') }}</n-button>
      </div>
      <p v-else class="hint">{{ t('只读账号可以查看，不能调整副本或重启。') }}</p>
    </n-card>

    <n-card title="Pod" class="gap">
      <n-data-table :columns="podColumns" :data="pods" :row-key="(row: K8sPod) => row.name" />
      <div v-for="row in pods" :key="row.name" class="row">
        <span>{{ row.name }}</span>
        <n-button size="small" @click="openLog(row)">{{ t('日志') }}</n-button>
        <n-popconfirm v-if="auth.isAdmin" @positive-click="removePod(row)">
          <template #trigger>
            <n-button size="small" type="error" ghost>{{ t('删除') }}</n-button>
          </template>
          {{ t('确认删除 Pod {name}？工作负载可能会把它再拉起来。', { name: row.name }) }}
        </n-popconfirm>
      </div>
    </n-card>

    <n-drawer v-model:show="logShow" :width="560" placement="right">
      <n-drawer-content :title="t('日志 {name}', { name: logTitle })" closable>
        <pre class="log">{{ logText }}</pre>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.gap {
  margin-top: 0;
}
.hint {
  margin: 0 0 12px;
  font-size: 13px;
  opacity: 0.75;
}
.block {
  margin-top: 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  flex-wrap: wrap;
}
.log {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: var(--dg-font-mono);
  font-size: 12px;
}
</style>
