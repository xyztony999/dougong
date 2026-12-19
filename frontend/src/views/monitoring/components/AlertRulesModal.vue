<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { ApiError } from '@/api/http'
import { createAlertRule, deleteAlertRule, listAlertRules, updateAlertRule } from '@/api/monitoring'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import {
  ALERT_METRICS,
  alertMetricLabel,
  type AlertEvent,
  type AlertMetric,
  type AlertRule,
  type ActiveAlert
} from '@/types/monitoring'
import { formatDateTime } from '@/utils/format'

/**
 * 告警规则弹层。两角色都能看规则、当前告警和内存记录。
 * 增删改只给管理员。磁盘按使用率最高的挂载点判断；负载用 1 分钟负载原值。
 */
const props = defineProps<{
  show: boolean
  active: ActiveAlert[]
  events: AlertEvent[]
}>()
const emit = defineEmits<{
  (e: 'update:show', v: boolean): void
  (e: 'changed'): void
}>()

const authStore = useAuthStore()
const message = useMessage()
const visible = computed({
  get: () => props.show,
  set: (v: boolean) => emit('update:show', v)
})

const rules = ref<AlertRule[]>([])
const loading = ref(false)
const saving = ref(false)
const formError = ref('')
const editingId = ref<number | null>(null)
const metric = ref<AlertMetric>('cpu')
const threshold = ref<number | null>(90)
const duration = ref<number | null>(5)
const enabled = ref(true)

const metricOptions = computed(() =>
  ALERT_METRICS.map((item) => ({ label: item.label, value: item.value }))
)
const percentMetric = computed(() => ALERT_METRICS.find((item) => item.value === metric.value)?.percent === true)

watch(
  () => props.show,
  (open) => {
    if (open) void loadRules()
  }
)

async function loadRules(): Promise<void> {
  loading.value = true
  try {
    const data = await listAlertRules()
    rules.value = data.rules ?? []
  } catch (err) {
    message.error(err instanceof ApiError ? err.message : t('读取告警规则失败'))
  } finally {
    loading.value = false
  }
}

function resetForm(): void {
  editingId.value = null
  metric.value = 'cpu'
  threshold.value = 90
  duration.value = 5
  enabled.value = true
  formError.value = ''
}

function editRule(row: AlertRule): void {
  editingId.value = row.id
  metric.value = row.metric
  threshold.value = row.threshold
  duration.value = row.durationMinutes
  enabled.value = row.enabled
  formError.value = ''
}

function thresholdText(row: AlertRule): string {
  const meta = ALERT_METRICS.find((item) => item.value === row.metric)
  return meta?.percent ? `${row.threshold}%` : String(row.threshold)
}

function validateForm(): string | null {
  if (threshold.value === null || Number.isNaN(threshold.value)) return t('请填写阈值')
  if (percentMetric.value) {
    if (threshold.value <= 0 || threshold.value > 100) return t('百分比阈值须大于 0 且不超过 100')
  } else if (threshold.value <= 0 || threshold.value > 10000) {
    return t('负载阈值须大于 0 且不超过 10000')
  }
  if (duration.value === null || !Number.isInteger(duration.value) || duration.value < 1 || duration.value > 1440) {
    return t('持续分钟数须为 1 到 1440 的整数')
  }
  return null
}

async function saveRule(): Promise<void> {
  const problem = validateForm()
  if (problem !== null || threshold.value === null || duration.value === null) {
    formError.value = problem ?? t('请填写完整')
    return
  }
  formError.value = ''
  saving.value = true
  const body = {
    metric: metric.value,
    threshold: threshold.value,
    durationMinutes: duration.value,
    enabled: enabled.value
  }
  try {
    if (editingId.value === null) {
      await createAlertRule(body)
      message.success(t('已添加告警规则'))
    } else {
      await updateAlertRule({ ...body, id: editingId.value })
      message.success(t('已保存告警规则'))
    }
    resetForm()
    await loadRules()
    emit('changed')
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : t('保存失败')
  } finally {
    saving.value = false
  }
}

async function removeRule(row: AlertRule): Promise<void> {
  try {
    await deleteAlertRule(row.id)
    if (editingId.value === row.id) resetForm()
    message.success(t('已删除告警规则'))
    await loadRules()
    emit('changed')
  } catch (err) {
    message.error(err instanceof ApiError ? err.message : t('删除失败'))
  }
}

function kindText(kind: AlertEvent['kind']): string {
  return kind === 'open' ? t('触发') : t('恢复', undefined, 'event')
}
</script>

<template>
  <n-modal v-model:show="visible" preset="card" :title="t('告警规则')" style="width: 680px">
    <p class="note">
      {{ t('CPU、内存、磁盘填百分比。磁盘按使用率最高的挂载点判断。负载填 1 分钟负载的原值，不是百分比。') }}
      {{ t('条件要连续达到持续分钟数才会提示。触发和恢复只留在内存里，最多 200 条，面板重启后清空。') }}
      {{ t('本轮只在这个页面提示。') }}
    </p>

    <div v-if="active.length > 0" class="block">
      <div class="block-title">{{ t('当前告警') }}</div>
      <div v-for="item in active" :key="item.ruleId" class="line">{{ item.message }}</div>
    </div>
    <p v-else class="empty">{{ t('当前没有告警') }}</p>

    <div class="block-title">{{ t('规则') }}</div>
    <n-spin :show="loading">
      <div v-if="rules.length === 0" class="empty">{{ t('没有告警规则') }}</div>
      <div v-for="row in rules" :key="row.id" class="rule">
        <div>
          <div>{{ alertMetricLabel(row.metric) }} · {{ thresholdText(row) }} · {{ t('{minutes} 分钟', { minutes: row.durationMinutes }) }}</div>
          <div class="sub">{{ row.enabled ? t('启用') : t('停用') }}</div>
        </div>
        <div v-if="authStore.isAdmin" class="row-actions">
          <n-button size="tiny" @click="editRule(row)">{{ t('编辑') }}</n-button>
          <n-popconfirm @positive-click="removeRule(row)">
            <template #trigger>
              <n-button size="tiny" type="error" quaternary>{{ t('删除') }}</n-button>
            </template>
            {{ t('删除这条告警规则？') }}
          </n-popconfirm>
        </div>
      </div>
    </n-spin>

    <template v-if="authStore.isAdmin">
      <div class="block-title">{{ editingId === null ? t('添加规则') : t('编辑规则') }}</div>
      <div class="form">
        <n-select v-model:value="metric" :options="metricOptions" />
        <n-input-number
          v-model:value="threshold"
          :min="0"
          :max="percentMetric ? 100 : 10000"
          :placeholder="t('阈值')"
          class="num"
        />
        <n-input-number
          v-model:value="duration"
          :min="1"
          :max="1440"
          :precision="0"
          :placeholder="t('持续分钟')"
          class="num"
        />
        <n-switch v-model:value="enabled">
          <template #checked>{{ t('启用') }}</template>
          <template #unchecked>{{ t('停用') }}</template>
        </n-switch>
      </div>
      <p class="hint">{{ t('阈值在前，持续分钟数在后。百分比不超过 100，负载不超过 10000。') }}</p>
      <p v-if="formError" class="error">{{ formError }}</p>
      <div class="row-actions">
        <n-button type="primary" size="small" :loading="saving" @click="saveRule">{{ t('保存') }}</n-button>
        <n-button size="small" :disabled="saving" @click="resetForm">{{ t('清空') }}</n-button>
      </div>
    </template>
    <p v-else class="note">{{ t('当前是只读账号，可以查看规则和告警，不能修改。') }}</p>

    <div class="block-title">{{ t('最近记录') }}</div>
    <div v-if="events.length === 0" class="empty">{{ t('还没有触发或恢复记录') }}</div>
    <div v-for="item in events" :key="item.id" class="line">
      {{ formatDateTime(item.at) }} · {{ kindText(item.kind) }} · {{ item.message }}
    </div>
  </n-modal>
</template>

<style scoped>
.note,
.hint,
.empty,
.sub {
  margin: 0 0 8px;
  color: var(--n-text-color-3, #666);
  font-size: 13px;
  line-height: 1.5;
}
.block {
  margin-bottom: 12px;
}
.block-title {
  margin: 12px 0 8px;
  font-weight: 600;
}
.rule {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 0;
  border-bottom: 1px solid var(--dg-line);
}
.row-actions {
  display: flex;
  gap: 8px;
}
.form {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.num {
  width: 140px;
}
.line {
  margin: 0 0 6px;
  line-height: 1.5;
}
.error {
  color: var(--dg-stop);
  margin: 8px 0;
}
</style>
