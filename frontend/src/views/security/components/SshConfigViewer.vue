<script setup lang="ts">
/**
 * SSH 配置原文查看器（PageSpec admin 4.2.4 / readonly 4.2；两角色只读）：
 * files[] 按 role 排序（main 在前，dropin 按 path）；文件切换、path + 角色 Tag + sizeBytes；
 * truncated → 提示「文件内容过长，只显示了前面一部分。」；content 用 <pre> 文本插值；
 * 展示 totalSizeBytes 与 generatedAt；右上「刷新」重拉 securitySshConfig。
 */
import { computed, onMounted, ref, watch } from 'vue'
import { t } from '@/i18n'
import { useSecurityStore } from '@/stores/security'
import type { SshConfigFile } from '@/types/security'
import { formatDateTime } from '@/utils/format'
import { formatSize } from '../securityMeta'

const store = useSecurityStore()

const sortedFiles = computed<SshConfigFile[]>(() => {
  const files = store.sshConfig?.files ?? []
  const rank = (f: SshConfigFile): number => (f.role === 'main' ? 0 : 1)
  return [...files].sort((a, b) => {
    const r = rank(a) - rank(b)
    if (r !== 0) return r
    return a.path.localeCompare(b.path)
  })
})

const selectedPath = ref<string | null>(null)

const currentFile = computed<SshConfigFile | null>(() => {
  const files = sortedFiles.value
  if (files.length === 0) return null
  return files.find((f) => f.path === selectedPath.value) ?? files[0]
})

watch(
  () => store.sshConfig,
  () => {
    const files = sortedFiles.value
    if (files.length === 0) {
      selectedPath.value = null
      return
    }
    if (selectedPath.value === null || !files.some((f) => f.path === selectedPath.value)) {
      selectedPath.value = files[0].path
    }
  }
)

function refresh(): void {
  void store.loadSshConfig()
}

onMounted(() => {
  if (store.sshConfig === null && !store.sshConfigLoading) void store.loadSshConfig()
})
</script>

<template>
  <n-card :title="t('配置原文')" size="small">
    <template #header-extra>
      <n-button size="small" :loading="store.sshConfigLoading" @click="refresh">
        {{ t('刷新') }}
      </n-button>
    </template>

    <n-alert type="info" :show-icon="true" class="sec-block-gap">
      {{ t('以下内容只读展示；修改请使用上方的 SSH 安全项表单。') }}
    </n-alert>

    <n-alert v-if="store.sshConfigError !== null" type="error" class="sec-block-gap">
      {{ store.sshConfigError.message }}
      <span class="sec-alert-action">
        <n-button size="small" @click="refresh">{{ t('重试') }}</n-button>
      </span>
    </n-alert>

    <n-spin v-else :show="store.sshConfigLoading">
      <template v-if="store.sshConfig !== null">
        <div v-if="sortedFiles.length === 0">
          <n-empty :description="t('未读取到 sshd 配置文件。')" />
        </div>
        <template v-else>
          <div class="sec-toolbar sec-block-gap">
            <n-select
              v-model:value="selectedPath"
              size="small"
              style="min-width: 280px; max-width: 520px"
              :options="sortedFiles.map((f) => ({ label: f.path, value: f.path }))"
            />
            <template v-if="currentFile !== null">
              <n-tag size="small" :type="currentFile.role === 'main' ? 'info' : 'default'">
                {{ currentFile.role === 'main' ? t('主配置') : t('drop-in') }}
              </n-tag>
              <span class="sec-muted">{{ formatSize(currentFile.sizeBytes) }}</span>
            </template>
            <span class="sec-muted">
              {{ t('共 {n} 个文件 · 合计 {size}', { n: sortedFiles.length, size: formatSize(store.sshConfig.totalSizeBytes) }) }}
            </span>
            <span class="sec-muted">{{ t('生成时间：{time}', { time: formatDateTime(store.sshConfig.generatedAt) }) }}</span>
          </div>

          <n-alert
            v-if="currentFile !== null && currentFile.truncated"
            type="warning"
            class="sec-block-gap"
          >
            {{ t('文件内容过长，只显示了前面一部分。') }}
          </n-alert>

          <div v-if="currentFile !== null" class="sec-block-gap">
            <div class="sec-mono sec-muted">{{ currentFile.path }}</div>
            <pre class="sec-pre">{{ currentFile.content }}</pre>
          </div>
        </template>
      </template>
    </n-spin>
  </n-card>
</template>

<style scoped>
.sec-block-gap {
  margin-bottom: 12px;
}
.sec-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
.sec-pre {
  margin: 8px 0 0;
  padding: 12px;
  max-height: 360px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.6;
  background: var(--dg-surface-1);
  border: 1px solid var(--dg-line);
  border-radius: 6px;
}
</style>
