<script setup lang="ts">
/**
 * 添加 ICMP 阻断 Dialog（PageSpec 5.9，v1.2；仅 firewalld 能力面）。
 * 单字段：ICMP 类型 icmpType（NSelect filterable，选项=icmpRuleList 响应 availableTypes，
 * 常见类型附中文说明）；未选择时「添加」禁用。FW_019 经 serverError prop 回填字段错误。
 */
import { computed, ref, watch } from 'vue'
import type { SelectOption } from 'naive-ui'
import { t } from '@/i18n'
import { icmpTypeLabel } from '../firewallMeta'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  availableTypes: string[]
  submitting: boolean
  serverError: string | null
}>()

const emit = defineEmits<{
  submit: [icmpType: string]
}>()

const icmpType = ref<string | null>(null)
const fieldError = ref<string | null>(null)

watch(
  () => props.serverError,
  (err) => {
    fieldError.value = err
  }
)

watch(show, (visible) => {
  if (!visible) return
  icmpType.value = null
  fieldError.value = null
})

const options = computed<SelectOption[]>(() =>
  props.availableTypes.map((tp) => ({ label: icmpTypeLabel(tp), value: tp }))
)

const submitDisabled = computed(() => icmpType.value === null || icmpType.value === '')

function onSelect(v: string | null): void {
  icmpType.value = v
  fieldError.value = null
}

function onSubmit(): void {
  const v = icmpType.value
  if (v === null || v === '') return
  emit('submit', v)
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('添加 ICMP 阻断', undefined, 'action')"
    style="width: 520px"
    :mask-closable="false"
  >
    <n-form label-placement="top">
      <n-form-item
        :label="t('ICMP 类型')"
        :validation-status="fieldError !== null ? 'error' : undefined"
        :feedback="fieldError ?? undefined"
      >
        <n-select
          :value="icmpType"
          :options="options"
          filterable
          :placeholder="t('请选择 ICMP 类型')"
          @update:value="onSelect"
        />
      </n-form-item>
    </n-form>
    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="props.submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button
          type="primary"
          :disabled="submitDisabled"
          :loading="props.submitting"
          @click="onSubmit"
        >
          {{ t('添加') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
