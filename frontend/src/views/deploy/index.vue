<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { ApiError } from '@/api/http'
import { deployTemplates, deployUp } from '@/api/deploy'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { hostPortOk, projectNameOk, type DeployTemplate } from './check'

const auth = useAuthStore()
const message = useMessage()

const items = ref<DeployTemplate[]>([])
const loading = ref(false)
const starting = ref(false)
const templateId = ref<string | null>(null)
const directory = ref('')
const hostPort = ref<number | null>(8080)
const result = ref('')

const current = computed(() => items.value.find((item) => item.id === templateId.value) ?? null)
const canStart = computed(
  () =>
    auth.isAdmin &&
    templateId.value !== null &&
    projectNameOk(directory.value) &&
    hostPortOk(hostPort.value) &&
    !starting.value
)

const options = computed(() => items.value.map((item) => ({ label: item.name, value: item.id })))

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

async function load(): Promise<void> {
  loading.value = true
  try {
    const data = await deployTemplates()
    items.value = data.items ?? []
    if (templateId.value === null && items.value.length > 0) templateId.value = items.value[0].id
  } catch (e) {
    message.error(failText(e))
  } finally {
    loading.value = false
  }
}

async function start(): Promise<void> {
  if (!canStart.value || templateId.value === null || hostPort.value === null) return
  starting.value = true
  result.value = ''
  try {
    const data = await deployUp({
      templateId: templateId.value,
      directory: directory.value.trim(),
      hostPort: hostPort.value
    })
    result.value = t(
      '已启动。项目名 {projectName}，宿主机端口 {hostPort}。编排文件在 {configFile}。',
      { projectName: data.projectName, hostPort: data.hostPort, configFile: data.configFile }
    )
    message.success(t('已启动'))
  } catch (e) {
    message.error(failText(e))
  } finally {
    starting.value = false
  }
}

onMounted(() => {
  void load()
})
</script>

<template>
  <div class="page">
    <n-card :title="t('一键部署')">
      <p class="hint">
        {{ t('从面板自带的编排里选一个，填写目录和宿主机端口，用本机 docker compose 拉起。这里没有应用商店，也不会去网上拉清单。模板里不含数据库。第一次启动时，镜像由本机 docker 拉取。') }}
      </p>
      <n-spin :show="loading">
        <div class="form">
          <label>
            <span>{{ t('模板') }}</span>
            <n-select v-model:value="templateId" :options="options" :placeholder="t('选择模板')" />
          </label>
          <p v-if="current" class="hint">
            {{ t('{summary} 镜像 {image}，容器端口 {port}。', { summary: current.summary, image: current.image, port: current.containerPort }) }}
          </p>
          <label>
            <span>{{ t('目录') }}</span>
            <n-input v-model:value="directory" :placeholder="t('例如 /opt/whoami')" />
          </label>
          <p class="hint">{{ t('目录必须已经存在。目录名会作为项目名，只能用小写字母、数字和连字符。') }}</p>
          <label>
            <span>{{ t('宿主机端口') }}</span>
            <n-input-number v-model:value="hostPort" :min="1" :max="65535" :show-button="false" />
          </label>
          <div v-if="auth.isAdmin">
            <n-button type="primary" :disabled="!canStart" :loading="starting" @click="start">{{ t('启动') }}</n-button>
          </div>
          <p v-else class="hint">{{ t('当前是只读账号，可以查看模板，不能启动。') }}</p>
          <p v-if="result" class="result">{{ result }}</p>
        </div>
      </n-spin>
    </n-card>
  </div>
</template>

<style scoped>
.page {
  max-width: 720px;
}
.hint {
  margin: 0 0 12px;
  font-size: 13px;
  opacity: 0.75;
}
.form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.form label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
}
.result {
  margin: 8px 0 0;
  font-size: 13px;
}
</style>
