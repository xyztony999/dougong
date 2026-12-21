<script setup lang="ts">
/**
 * 添加出站规则 Dialog（PageSpec 5.10，v1.2；ufw / firewalld 均可用）。
 * 字段：目标端口 port（端口/端口段）+ 协议 protocol（tcp/udp）+ 目标地址 destination
 * （可空 CIDR，留空=任意目标地址）+ 动作 action（放行 allow / 丢弃 deny / 拒绝 reject）。
 * 说明：出站规则只约束从本机发出的连接。
 */
import { computed, ref, watch } from 'vue'
import type { FormInst, FormRules, SelectOption } from 'naive-ui'
import { FIREWALL_RULE_ACTION, FIREWALL_RULE_PROTOCOL } from '@/types/enums'
import type { FirewallRuleAction, FirewallRuleProtocol } from '@/types/enums'
import { t } from '@/i18n'
import { isValidCidr } from '../cidr'
import { isValidPortRange } from '../firewallMeta'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  submitting: boolean
  /** FW_001/FW_002 服务端字段错误兜底 */
  serverErrors: { port: string | null; destination: string | null }
}>()

const emit = defineEmits<{
  submit: [
    values: {
      port: string
      protocol: FirewallRuleProtocol
      destination?: string
      action: FirewallRuleAction
    }
  ]
}>()

interface OutboundForm {
  port: string
  protocol: FirewallRuleProtocol
  destination: string
  action: FirewallRuleAction
}

const formRef = ref<FormInst | null>(null)
const form = ref<OutboundForm>({ port: '', protocol: 'tcp', destination: '', action: 'allow' })
const fieldPortError = ref<string | null>(null)
const fieldDestinationError = ref<string | null>(null)

watch(
  () => props.serverErrors,
  (errs) => {
    fieldPortError.value = errs.port
    fieldDestinationError.value = errs.destination
  }
)

watch(show, (visible) => {
  if (!visible) return
  form.value = { port: '', protocol: 'tcp', destination: '', action: 'allow' }
  fieldPortError.value = null
  fieldDestinationError.value = null
  formRef.value?.restoreValidation()
})

const protocolOptions = computed<SelectOption[]>(() =>
  (Object.keys(FIREWALL_RULE_PROTOCOL) as FirewallRuleProtocol[]).map((v) => ({
    label: FIREWALL_RULE_PROTOCOL[v].label,
    value: v
  }))
)

/** 出站动作固定三值 allow / deny / reject（api v1.2 增量 A/B） */
const actionOptions = computed<SelectOption[]>(() =>
  (['allow', 'deny', 'reject'] as FirewallRuleAction[]).map((v) => ({
    label: t('{action}（{value}）', { action: FIREWALL_RULE_ACTION[v].label, value: v }),
    value: v
  }))
)

const rules = computed<FormRules>(() => ({
  port: [
    {
      validator: (_rule, value: string) => isValidPortRange(value),
      message: t('端口格式为 1-65535，或 N-M 且 N 不大于 M（如 53 或 8000-8100）'),
      trigger: ['blur', 'input']
    }
  ],
  destination: [
    {
      validator: (_rule, value: string) => value === '' || isValidCidr(value),
      message: t('须为合法 IPv4/IPv6 网段（如 10.0.0.0/8 或 2001:db8::/32）'),
      trigger: ['blur', 'input']
    }
  ]
}))

async function onSubmit(): Promise<void> {
  await formRef.value?.validate()
  emit('submit', {
    port: form.value.port.trim(),
    protocol: form.value.protocol,
    destination: form.value.destination.trim() === '' ? undefined : form.value.destination.trim(),
    action: form.value.action
  })
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('添加出站规则', undefined, 'action')"
    style="width: 520px"
    :mask-closable="false"
  >
    <n-form ref="formRef" :model="form" :rules="rules" label-placement="top">
      <n-form-item
        :label="t('目标端口')"
        path="port"
        :validation-status="fieldPortError !== null ? 'error' : undefined"
        :feedback="fieldPortError ?? undefined"
      >
        <n-input
          v-model:value="form.port"
          :placeholder="t('53 或 8000-8100')"
          @update:value="fieldPortError = null"
        />
      </n-form-item>
      <n-form-item :label="t('协议')" path="protocol">
        <n-select v-model:value="form.protocol" :options="protocolOptions" />
      </n-form-item>
      <n-form-item
        :label="t('目标地址')"
        path="destination"
        :validation-status="fieldDestinationError !== null ? 'error' : undefined"
        :feedback="fieldDestinationError ?? undefined"
      >
        <n-input
          v-model:value="form.destination"
          :placeholder="t('留空=任意目标地址')"
          @update:value="fieldDestinationError = null"
        />
      </n-form-item>
      <n-form-item :label="t('动作')" path="action">
        <n-select v-model:value="form.action" :options="actionOptions" />
      </n-form-item>
    </n-form>
    <div class="hint">{{ t('出站规则只约束从本机发出的连接。') }}</div>
    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="props.submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="props.submitting" @click="onSubmit">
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
