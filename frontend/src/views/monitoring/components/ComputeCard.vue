<script setup lang="ts">
import { computed } from 'vue'
import { t } from '@/i18n'
import type { MetricsSnapshot } from '@/types/monitoring'
import { formatBytes, formatLoad, formatPercent } from '@/utils/format'

/**
 * Card 算力（三栏拆卡 2026-12-10，原实时快照卡的 CPU/内存/负载三节）：
 * CPU 大数字 + 分核迷你条、内存环形、负载三数字。数据随快照 3s 同源刷新。
 * D-08：失败字段 null → '—'（缺失项由页面级 degraded 横幅承担）。
 */
const props = defineProps<{ snapshot: MetricsSnapshot | null }>()

const PLACEHOLDER = '—'

const cpuTotalText = computed(() => formatPercent(props.snapshot?.cpu?.totalPercent ?? null))
/** 分核使用率（null 组 → 空数组不渲染迷你条组） */
const perCore = computed<number[]>(() => props.snapshot?.cpu?.perCore ?? [])

const memPercent = computed<number | null>(() => props.snapshot?.memory?.usedPercent ?? null)
const memUsedText = computed(() => {
  const v = props.snapshot?.memory?.usedBytes
  return v === null ? PLACEHOLDER : formatBytes(v)
})
const memTotalText = computed(() => {
  const v = props.snapshot?.memory?.totalBytes
  return v === null ? PLACEHOLDER : formatBytes(v)
})

const loadTexts = computed(() => ({
  l1: formatLoad(props.snapshot?.load?.l1 ?? null),
  l5: formatLoad(props.snapshot?.load?.l5 ?? null),
  l15: formatLoad(props.snapshot?.load?.l15 ?? null)
}))
</script>

<template>
  <n-card :title="t('算力')" size="small">
    <div class="block-stack">
      <!-- CPU：大数字 + 分核迷你条组 -->
      <section class="block">
        <h4 class="block-title">CPU</h4>
        <div class="cpu-main">
          <span class="big">{{ cpuTotalText }}</span>
        </div>
        <div v-if="perCore.length > 0" class="cores">
          <div v-for="(p, i) in perCore" :key="i" class="core-row">
            <span class="core-label">{{ t('核 {index}', { index: i }) }}</span>
            <n-progress
              type="line"
              :percentage="p"
              :height="8"
              :border-radius="4"
              :show-indicator="false"
            />
            <span class="core-value">{{ formatPercent(p) }}</span>
          </div>
        </div>
        <div v-else-if="snapshot?.cpu?.perCore === null" class="muted">{{ PLACEHOLDER }}</div>
      </section>

      <!-- 内存：环形进度 + 已用/总量 -->
      <section class="block">
        <h4 class="block-title">{{ t('内存') }}</h4>
        <div class="mem">
          <n-progress
            v-if="memPercent !== null"
            type="circle"
            :percentage="memPercent"
            :offset-degree="0"
          >
            <span class="mem-num">{{ formatPercent(memPercent) }}</span>
          </n-progress>
          <span v-else class="big">{{ PLACEHOLDER }}</span>
          <div class="mem-text">
            <div>{{ t('已用 {value}', { value: memUsedText }) }}</div>
            <div>{{ t('总量 {value}', { value: memTotalText }) }}</div>
          </div>
        </div>
      </section>

      <!-- 负载：1m/5m/15m 三数字 -->
      <section class="block">
        <h4 class="block-title">{{ t('负载') }}</h4>
        <div class="load-row">
          <div class="load-item">
            <span class="load-value">{{ loadTexts.l1 }}</span>
            <span class="load-label">1m</span>
          </div>
          <div class="load-item">
            <span class="load-value">{{ loadTexts.l5 }}</span>
            <span class="load-label">5m</span>
          </div>
          <div class="load-item">
            <span class="load-value">{{ loadTexts.l15 }}</span>
            <span class="load-label">15m</span>
          </div>
        </div>
      </section>
    </div>
  </n-card>
</template>

<style scoped>
.block-stack {
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.block-title {
  margin: 0 0 10px;
  font-size: 13px;
  font-weight: 500;
  opacity: 0.75;
}
.muted {
  opacity: 0.5;
}
.cpu-main {
  margin-bottom: 10px;
}
.big {
  font-size: 30px;
  font-weight: 600;
  line-height: 1.2;
}
.cores {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 168px;
  overflow-y: auto;
}
.core-row {
  display: grid;
  grid-template-columns: 42px 1fr 52px;
  align-items: center;
  gap: 8px;
}
.core-label,
.core-value {
  font-size: 12px;
  opacity: 0.7;
}
.core-value {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.mem {
  display: flex;
  align-items: center;
  gap: 20px;
}
.mem-num {
  font-size: 16px;
  font-weight: 600;
}
.mem-text {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  opacity: 0.8;
}
.load-row {
  display: flex;
  gap: 28px;
}
.load-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.load-value {
  font-size: 20px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.load-label {
  font-size: 12px;
  opacity: 0.6;
}
</style>
