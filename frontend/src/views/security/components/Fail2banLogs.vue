<script setup lang="ts">
/**
 * fail2ban 运行日志查看器（PageSpec admin 4.3.5 / readonly 4.3；两角色只读）：
 * 行数 50/100/200 切换（默认 200，切换即重拉）+「刷新日志」；来源 Tag（file 日志文件 / journal systemd journal）;
 * unavailable=true → NAlert warning 展示 reason（不渲染空日志正常）；行文本 <pre> 纯文本渲染；
 * 空数组 → 「暂无日志。」；无自动轮询。
 */
import { onMounted } from 'vue'
import { t } from '@/i18n'
import { useSecurityStore } from '@/stores/security'
import { formatDateTime } from '@/utils/format'
import { logLinesOptions } from '../securityMeta'

const store = useSecurityStore()

function reload(): void {
  void store.loadLogs(store.logLines)
}

function onLinesChange(value: number): void {
  void store.loadLogs(value)
}

onMounted(() => {
  if (store.logs === null && !store.logsLoading) void store.loadLogs(store.logLines)
})
</script>

<template>
  <n-card :title="t('运行日志')" size="small">
    <template #header-extra>
      <n-space align="center" :wrap="true">
        <n-select
          :value="store.logLines"
          size="small"
          style="width: 110px"
          :options="logLinesOptions"
          @update:value="onLinesChange"
        />
        <n-button size="small" :loading="store.logsLoading" @click="reload">
          {{ t('刷新日志') }}
        </n-button>
      </n-space>
    </template>

    <n-alert v-if="store.logsError !== null" type="error" class="sec-block-gap">
      {{ store.logsError.message }}
      <span class="sec-alert-action">
        <n-button size="small" @click="reload">{{ t('重试') }}</n-button>
      </span>
    </n-alert>

    <n-spin :show="store.logsLoading">
      <template v-if="store.logs !== null">
        <n-alert v-if="store.logs.unavailable" type="warning" :show-icon="true">
          {{ store.logs.reason ?? t('日志当前不可读') }}
        </n-alert>
        <template v-else>
          <div class="sec-log-meta">
            <n-tag v-if="store.logs.source === 'file'" size="small" type="info">
              {{ t('日志文件') }}
            </n-tag>
            <n-tag v-else-if="store.logs.source === 'journal'" size="small" type="info">
              {{ t('systemd journal') }}
            </n-tag>
            <span class="sec-muted">
              {{ t('生成时间：{time}', { time: formatDateTime(store.logs.generatedAt) }) }}
            </span>
          </div>
          <pre v-if="store.logs.lines.length > 0" class="sec-pre">{{ store.logs.lines.join('\n') }}</pre>
          <n-empty v-else size="small" :description="t('暂无日志。')" />
        </template>
      </template>
    </n-spin>
  </n-card>
</template>

<style scoped>
.sec-block-gap {
  margin-bottom: 10px;
}
.sec-log-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-pre {
  margin: 0;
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
