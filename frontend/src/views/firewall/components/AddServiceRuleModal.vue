<script setup lang="ts">
/**
 * 添加服务规则 Dialog（PageSpec 5.5，v1.1；仅 firewalld 能力面；宽 520px，标题「添加服务规则」）。
 * 3 字段：service（NSelect filterable 必选，选项=serviceRuleList 响应 availableServices 字典序；
 * 未选择时「添加」禁用）/ source（可空，空=任意来源，非空须为合法 IPv4/IPv6 网段 FW_002）/
 * action（处理方式固定三值：放行/丢弃/拒绝，默认放行——不提供限速放行，api D-15）。
 * 提交由父页编排（FW_005 端口维度两段式 / FW_006/007/008 结果反馈在父页分流）：
 * 本组件只做前端预校验 + emit('submit')；FW_012/FW_002 服务端兜底错误经 serverErrors prop 回填字段。
 */
import { computed, ref, watch } from 'vue'
import type { FormInst, FormRules, SelectOption } from 'naive-ui'
import { FIREWALL_RULE_ACTION } from '@/types/enums'
import { t } from '@/i18n'
import type { FirewallRuleAction } from '@/types/enums'
import { isValidCidr } from '../cidr'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  /** 服务下拉候选（serviceRuleList 响应 availableServices，按字典序） */
  availableServices: string[]
  /** 规则写入的默认区域名（表单底部灰字说明用） */
  zone: string
  /** 父页提交在途（提交按钮 loading，防重复提交） */
  submitting: boolean
  /** FW_012/FW_002 服务端字段错误兜底（正常 UI 预校验不可达；null=无错误） */
  serverErrors: { service: string | null; source: string | null }
}>()

const emit = defineEmits<{
  /** 前端预校验通过（source 空串转为 undefined=任意来源） */
  submit: [values: { service: string; source?: string; action: FirewallRuleAction }]
}>()

interface AddServiceForm {
  service: string | null
  source: string
  action: FirewallRuleAction
}

const formRef = ref<FormInst | null>(null)
const form = ref<AddServiceForm>({ service: null, source: '', action: 'allow' })

const fieldServiceError = ref<string | null>(null)
const fieldSourceError = ref<string | null>(null)

watch(
  () => props.serverErrors,
  (errs) => {
    fieldServiceError.value = errs.service
    fieldSourceError.value = errs.source
  }
)

watch(show, (visible) => {
  if (!visible) return
  // 每次打开复位（confirmDanger 不记忆——api 幂等语义，涉险确认每次独立）
  form.value = { service: null, source: '', action: 'allow' }
  fieldServiceError.value = null
  fieldSourceError.value = null
  formRef.value?.restoreValidation()
})

const serviceOptions = computed<SelectOption[]>(() =>
  props.availableServices.map((s) => ({ label: s, value: s }))
)

/** 处理方式固定三值（api D-15；不提供限速放行） */
const actionOptions = computed<SelectOption[]>(() =>
  (['allow', 'deny', 'reject'] as FirewallRuleAction[]).map((v) => ({
    label: t('{action}（{value}）', { action: FIREWALL_RULE_ACTION[v].label, value: v }),
    value: v
  }))
)

/** 服务必选（未选择时「添加」禁用，PageSpec 5.5） */
const submitDisabled = computed(() => form.value.service === null)

const rules = computed<FormRules>(() => ({
  service: [{ required: true, message: t('请从列表中选择一个服务'), trigger: ['blur', 'change'] }],
  source: [
    {
      // 空=任意来源（D-14 缺省语义）；非空须为合法 IPv4/IPv6 网段（FW_002 预校验）
      validator: (_rule, value: string) => value === '' || isValidCidr(value),
      message: t('须为合法 IPv4/IPv6 网段（如 10.0.0.0/8 或 2001:db8::/32）'),
      trigger: ['blur', 'input']
    }
  ]
}))

function onInputSource(value: string): void {
  form.value.source = value
  if (fieldSourceError.value !== null) fieldSourceError.value = null
}

async function onSubmit(): Promise<void> {
  const service = form.value.service
  if (service === null) return
  await formRef.value?.validate()
  emit('submit', {
    service,
    source: form.value.source === '' ? undefined : form.value.source,
    action: form.value.action
  })
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('添加服务规则')"
    style="width: 520px"
    :mask-closable="false"
  >
    <n-form ref="formRef" :model="form" :rules="rules" label-placement="top">
      <n-form-item
        :label="t('服务')"
        path="service"
        :validation-status="fieldServiceError !== null ? 'error' : undefined"
        :feedback="fieldServiceError ?? undefined"
      >
        <n-select
          v-model:value="form.service"
          :options="serviceOptions"
          filterable
          :placeholder="t('请选择服务')"
        />
      </n-form-item>
      <n-form-item
        :label="t('来源限制')"
        path="source"
        :validation-status="fieldSourceError !== null ? 'error' : undefined"
        :feedback="fieldSourceError ?? undefined"
      >
        <n-input :value="form.source" :placeholder="t('留空=任意来源')" @update:value="onInputSource" />
      </n-form-item>
      <n-form-item :label="t('处理方式')" path="action">
        <n-select v-model:value="form.action" :options="actionOptions" />
      </n-form-item>
    </n-form>
    <!-- 表单底部灰字说明（api D-14 双写口径的用户可知会项） -->
    <div class="hint">{{ t('规则写入默认区域 {zone}，同时写入永久配置并立即生效。', { zone }) }}</div>
    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="props.submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :disabled="submitDisabled" :loading="props.submitting" @click="onSubmit">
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
.hint {
  font-size: 12px;
  opacity: 0.6;
}
</style>
