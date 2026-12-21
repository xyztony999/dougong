<script setup lang="ts">
/**
 * 添加应用配置规则 Dialog（PageSpec 5.12，v1.2；仅 ufw 能力面）。
 * 字段：应用配置 app（NSelect filterable 必选，选项=appRuleList 响应 availableApps）+
 * 来源限制 source（可空 CIDR）+ 处理方式 action（放行 / 丢弃 / 拒绝）。
 * FW_005 端口维度由父页危险确认弹层承载；FW_020/FW_002 经 serverErrors 回填字段错误。
 */
import { computed, ref, watch } from 'vue'
import type { FormInst, FormRules, SelectOption } from 'naive-ui'
import { FIREWALL_RULE_ACTION } from '@/types/enums'
import type { FirewallRuleAction } from '@/types/enums'
import { t } from '@/i18n'
import { isValidCidr } from '../cidr'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  availableApps: string[]
  submitting: boolean
  serverErrors: { app: string | null; source: string | null }
}>()

const emit = defineEmits<{
  submit: [values: { app: string; source?: string; action: FirewallRuleAction }]
}>()

interface AppForm {
  app: string | null
  source: string
  action: FirewallRuleAction
}

const formRef = ref<FormInst | null>(null)
const form = ref<AppForm>({ app: null, source: '', action: 'allow' })
const fieldAppError = ref<string | null>(null)
const fieldSourceError = ref<string | null>(null)

watch(
  () => props.serverErrors,
  (errs) => {
    fieldAppError.value = errs.app
    fieldSourceError.value = errs.source
  }
)

watch(show, (visible) => {
  if (!visible) return
  form.value = { app: null, source: '', action: 'allow' }
  fieldAppError.value = null
  fieldSourceError.value = null
  formRef.value?.restoreValidation()
})

const appOptions = computed<SelectOption[]>(() =>
  props.availableApps.map((a) => ({ label: a, value: a }))
)

const actionOptions = computed<SelectOption[]>(() =>
  (['allow', 'deny', 'reject'] as FirewallRuleAction[]).map((v) => ({
    label: t('{action}（{value}）', { action: FIREWALL_RULE_ACTION[v].label, value: v }),
    value: v
  }))
)

const submitDisabled = computed(() => form.value.app === null || form.value.app === '')

const rules = computed<FormRules>(() => ({
  app: [{ required: true, message: t('请从列表中选择一个应用配置'), trigger: ['blur', 'change'] }],
  source: [
    {
      validator: (_rule, value: string) => value === '' || isValidCidr(value),
      message: t('须为合法 IPv4/IPv6 网段（如 10.0.0.0/8 或 2001:db8::/32）'),
      trigger: ['blur', 'input']
    }
  ]
}))

async function onSubmit(): Promise<void> {
  const app = form.value.app
  if (app === null || app === '') return
  await formRef.value?.validate()
  emit('submit', {
    app,
    source: form.value.source === '' ? undefined : form.value.source,
    action: form.value.action
  })
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('添加应用配置规则', undefined, 'action')"
    style="width: 520px"
    :mask-closable="false"
  >
    <n-form ref="formRef" :model="form" :rules="rules" label-placement="top">
      <n-form-item
        :label="t('应用配置')"
        path="app"
        :validation-status="fieldAppError !== null ? 'error' : undefined"
        :feedback="fieldAppError ?? undefined"
      >
        <n-select
          v-model:value="form.app"
          :options="appOptions"
          filterable
          :placeholder="t('请选择应用配置')"
          @update:value="fieldAppError = null"
        />
      </n-form-item>
      <n-form-item
        :label="t('来源限制')"
        path="source"
        :validation-status="fieldSourceError !== null ? 'error' : undefined"
        :feedback="fieldSourceError ?? undefined"
      >
        <n-input
          v-model:value="form.source"
          :placeholder="t('留空=任意来源')"
          @update:value="fieldSourceError = null"
        />
      </n-form-item>
      <n-form-item :label="t('处理方式')" path="action">
        <n-select v-model:value="form.action" :options="actionOptions" />
      </n-form-item>
    </n-form>
    <div class="hint">
      {{ t('规则作用于全部端口；应用配置定义覆盖面板端口且为阻断类时会触发面板端口保护。') }}
    </div>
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
.hint {
  font-size: 12px;
  opacity: 0.6;
  line-height: 1.5;
}
</style>
