<script setup lang="ts">
/**
 * 添加地区封禁 Modal（PageSpec 5.11，v1.2；仅 firewalld 能力面；宽 480px）。
 * 字段：国家/地区 countryCode（NSelect filterable 单选，选项=geoRuleList 响应 availableCountries）；
 * 未选择时「下一步」禁用。说明 NAlert info 明示联网获取地址段与面板端口保护提示。
 * 提交由父页编排（服务端权威顺序：FW_005 来源维度 → FW_016 高风险确认；确认后
 * confirmDanger=true 重提）：本组件只做前端预校验 + emit submit。
 * FW_017 → 字段错误（保持打开）；FW_018 → 弹窗内 NAlert error +「重试」（不写后端）。
 */
import { computed, ref, watch } from 'vue'
import type { SelectOption } from 'naive-ui'
import { t } from '@/i18n'
import type { FirewallGeoCountry } from '@/types/firewall'
import { countryLabel } from '../firewallMeta'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  availableCountries: FirewallGeoCountry[]
  submitting: boolean
  /** FW_017 字段错误（国家不合法；正常 UI 预校验不可达） */
  fieldError: string | null
  /** FW_018 获取地址段失败说明（含原因；null=无错误） */
  sourceError: string | null
}>()

const emit = defineEmits<{
  submit: [countryCode: string]
  retry: []
}>()

const countryCode = ref<string | null>(null)
const localFieldError = ref<string | null>(null)
const localSourceError = ref<string | null>(null)

watch(
  () => props.fieldError,
  (v) => {
    localFieldError.value = v
  }
)
watch(
  () => props.sourceError,
  (v) => {
    localSourceError.value = v
  }
)

watch(show, (visible) => {
  if (!visible) return
  countryCode.value = null
  localFieldError.value = null
  localSourceError.value = null
})

const options = computed<SelectOption[]>(() =>
  props.availableCountries.map((c) => ({ label: countryLabel(c), value: c.code }))
)

const submitDisabled = computed(() => countryCode.value === null || countryCode.value === '')

function onSelect(v: string | null): void {
  countryCode.value = v
  localFieldError.value = null
}

function onSubmit(): void {
  const code = countryCode.value
  if (code === null || code === '') return
  emit('submit', code)
}

function onRetry(): void {
  emit('retry')
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('添加地区封禁', undefined, 'action')"
    style="width: 480px"
    :mask-closable="false"
  >
    <n-form label-placement="top">
      <n-form-item
        :label="t('国家/地区')"
        :validation-status="localFieldError !== null ? 'error' : undefined"
        :feedback="localFieldError ?? undefined"
      >
        <n-select
          :value="countryCode"
          :options="options"
          filterable
          :placeholder="t('请选择国家/地区')"
          @update:value="onSelect"
        />
      </n-form-item>
    </n-form>
    <n-alert type="info" :closable="false" class="geo-note">
      {{ t('封禁后将丢弃来自该国家/地区公开地址段的访问。面板会在联网获取该国地址段后写入规则，同时写入永久配置并立即生效；如果该地址段包含你当前的访问地址，会先给出面板端口保护提示。') }}
    </n-alert>
    <n-alert v-if="localSourceError !== null" type="error" :closable="false" class="geo-error">
      <div class="alert-line">
        <span>{{ localSourceError }}</span>
        <n-button text type="primary" size="small" :disabled="props.submitting" @click="onRetry">
          {{ t('重试') }}
        </n-button>
      </div>
    </n-alert>
    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="props.submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button
          type="primary"
          :disabled="submitDisabled"
          :loading="props.submitting"
          @click="onSubmit"
        >
          {{ t('下一步') }}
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
.geo-note {
  margin-bottom: 10px;
}
.geo-error {
  margin-bottom: 10px;
}
.alert-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
</style>
