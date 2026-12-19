<script setup lang="ts">
/**
 * 应用日志抽屉（两角色可见）：标题「应用日志 · <project>」；tail 档位 NSelect
 * 200/500/1000（默认 500）+ 刷新；展示 lines（空态「暂无日志」）；加载失败提示+
 * 重试；关闭即清理（清空 lines/错误，下次打开重置 tail=500）。
 */
import { computed, ref, watch } from 'vue'
import { deployAppLogs } from '@/api/deploy'
import { t } from '@/i18n'
import { DEPLOY_LOG_TAIL_DEFAULT, DEPLOY_LOG_TAIL_OPTIONS, deployErrorText } from '../check'

const props = defineProps<{ project: string }>()
const show = defineModel<boolean>('show', { default: false })

const tail = ref<number>(DEPLOY_LOG_TAIL_DEFAULT)
const lines = ref<string[]>([])
const loading = ref(false)
const loadError = ref<string | null>(null)
let requestSeq = 0

const tailOptions = computed(() =>
  DEPLOY_LOG_TAIL_OPTIONS.map((n) => ({ label: t('{n} 行', { n }), value: n }))
)

async function loadLogs(): Promise<void> {
  if (props.project === '') return
  const seq = ++requestSeq
  loading.value = true
  loadError.value = null
  try {
    const data = await deployAppLogs(props.project, tail.value)
    if (seq !== requestSeq) return
    lines.value = Array.isArray(data.lines) ? data.lines : []
  } catch (e) {
    if (seq !== requestSeq) return
    lines.value = []
    loadError.value = deployErrorText(e)
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

function onTailChange(value: number): void {
  tail.value = value
  void loadLogs()
}

function resetState(): void {
  requestSeq += 1
  loading.value = false
  loadError.value = null
  lines.value = []
}

watch(
  show,
  (open) => {
    if (open) {
      tail.value = DEPLOY_LOG_TAIL_DEFAULT
      resetState()
      void loadLogs()
    } else {
      resetState()
    }
  },
  { immediate: true }
)

watch(
  () => props.project,
  () => {
    if (show.value) {
      resetState()
      void loadLogs()
    }
  }
)
</script>

<template>
  <n-drawer v-model:show="show" :width="720" placement="right">
    <n-drawer-content :title="t('应用日志 · {project}', { project })" closable>
      <div class="log-toolbar">
        <n-select
          :value="tail"
          :options="tailOptions"
          style="width: 140px"
          @update:value="onTailChange"
        />
        <n-button size="small" :loading="loading" @click="loadLogs">{{ t('刷新') }}</n-button>
      </div>

      <n-alert v-if="loadError" type="error" class="log-alert">
        {{ loadError }}
        <n-button size="tiny" @click="loadLogs">{{ t('重试') }}</n-button>
      </n-alert>
      <n-spin v-else :show="loading">
        <n-empty v-if="!loading && lines.length === 0" :description="t('暂无日志')" />
        <pre v-else class="log">{{ lines.join('\n') }}</pre>
      </n-spin>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.log-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}
.log-alert {
  margin: 0;
}
.log {
  margin: 0;
  padding: 10px 12px;
  min-height: 120px;
  max-height: calc(100vh - 200px);
  overflow: auto;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-2);
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.5;
  color: var(--dg-text-1);
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
