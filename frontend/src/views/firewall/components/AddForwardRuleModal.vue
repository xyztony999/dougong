<script setup lang="ts">
/**
 * 添加端口转发规则 Dialog（PageSpec 5.8，v1.2；仅 firewalld 能力面；宽 520px）。
 * 字段：来源端口 port（端口/端口段）+ 协议 protocol（tcp/udp）+ 目标端口 toPort（单端口）
 * + 目标地址 toAddr（可空=转发到本机；非空须为单个 IPv4/IPv6 地址）。
 * 提交由父页编排（服务端权威顺序：FW_005 面板端口保护 → FW_016 高风险确认，确认后
 * confirmDanger=true 重提；本组件只做前端预校验并 emit submit，按钮文案「下一步」）。
 */
import { computed, ref, watch } from 'vue'
import type { FormInst, FormRules, SelectOption } from 'naive-ui'
import { FIREWALL_RULE_PROTOCOL } from '@/types/enums'
import type { FirewallRuleProtocol } from '@/types/enums'
import { t } from '@/i18n'
import { isValidPortRange, isValidSingleIp, isValidSinglePort } from '../firewallMeta'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  submitting: boolean
  /** FW_001/FW_011 服务端字段错误兜底（正常 UI 预校验不可达） */
  serverErrors: { port: string | null; toPort: string | null; toAddr: string | null }
}>()

const emit = defineEmits<{
  submit: [values: { port: string; protocol: FirewallRuleProtocol; toPort: string; toAddr?: string }]
}>()

interface ForwardForm {
  port: string
  protocol: FirewallRuleProtocol
  toPort: string
  toAddr: string
}

const formRef = ref<FormInst | null>(null)
const form = ref<ForwardForm>({ port: '', protocol: 'tcp', toPort: '', toAddr: '' })
const fieldPortError = ref<string | null>(null)
const fieldToPortError = ref<string | null>(null)
const fieldToAddrError = ref<string | null>(null)

watch(
  () => props.serverErrors,
  (errs) => {
    fieldPortError.value = errs.port
    fieldToPortError.value = errs.toPort
    fieldToAddrError.value = errs.toAddr
  }
)

watch(show, (visible) => {
  if (!visible) return
  form.value = { port: '', protocol: 'tcp', toPort: '', toAddr: '' }
  fieldPortError.value = null
  fieldToPortError.value = null
  fieldToAddrError.value = null
  formRef.value?.restoreValidation()
})

const protocolOptions = computed<SelectOption[]>(() =>
  (Object.keys(FIREWALL_RULE_PROTOCOL) as FirewallRuleProtocol[]).map((v) => ({
    label: FIREWALL_RULE_PROTOCOL[v].label,
    value: v
  }))
)

const rules = computed<FormRules>(() => ({
  port: [
    {
      validator: (_rule, value: string) => isValidPortRange(value),
      message: t('端口格式为 1-65535，或 N-M 且 N 不大于 M（如 80 或 8080-8090）'),
      trigger: ['blur', 'input']
    }
  ],
  toPort: [
    {
      validator: (_rule, value: string) => isValidSinglePort(value),
      message: t('目标端口须为 1-65535 的单个端口'),
      trigger: ['blur', 'input']
    }
  ],
  toAddr: [
    {
      validator: (_rule, value: string) => value === '' || isValidSingleIp(value),
      message: t('目标地址须为单个 IPv4/IPv6 地址，或留空'),
      trigger: ['blur', 'input']
    }
  ]
}))

function clearPort(): void {
  fieldPortError.value = null
}
function clearToPort(): void {
  fieldToPortError.value = null
}
function clearToAddr(): void {
  fieldToAddrError.value = null
}

async function onSubmit(): Promise<void> {
  await formRef.value?.validate()
  emit('submit', {
    port: form.value.port.trim(),
    protocol: form.value.protocol,
    toPort: form.value.toPort.trim(),
    toAddr: form.value.toAddr.trim() === '' ? undefined : form.value.toAddr.trim()
  })
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('添加端口转发规则', undefined, 'action')"
    style="width: 520px"
    :mask-closable="false"
  >
    <n-form ref="formRef" :model="form" :rules="rules" label-placement="top">
      <n-form-item
        :label="t('来源端口')"
        path="port"
        :validation-status="fieldPortError !== null ? 'error' : undefined"
        :feedback="fieldPortError ?? undefined"
      >
        <n-input
          v-model:value="form.port"
          :placeholder="t('80 或 8080-8090')"
          @update:value="clearPort"
        />
      </n-form-item>
      <n-form-item :label="t('协议')" path="protocol">
        <n-select v-model:value="form.protocol" :options="protocolOptions" />
      </n-form-item>
      <n-form-item
        :label="t('目标端口')"
        path="toPort"
        :validation-status="fieldToPortError !== null ? 'error' : undefined"
        :feedback="fieldToPortError ?? undefined"
      >
        <n-input
          v-model:value="form.toPort"
          :placeholder="t('如 80')"
          @update:value="clearToPort"
        />
      </n-form-item>
      <n-form-item
        :label="t('目标地址')"
        path="toAddr"
        :validation-status="fieldToAddrError !== null ? 'error' : undefined"
        :feedback="fieldToAddrError ?? undefined"
      >
        <n-input
          v-model:value="form.toAddr"
          :placeholder="t('留空=转发到本机；填写单个 IP 可转发到其他主机')"
          @update:value="clearToAddr"
        />
      </n-form-item>
    </n-form>
    <div class="hint">
      {{ t('提交前需要二次确认；来源端口命中面板端口时会先提示面板端口保护。firewalld 环境同时写入永久配置并立即生效。') }}
    </div>
    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="props.submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="props.submitting" @click="onSubmit">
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
.hint {
  font-size: 12px;
  opacity: 0.6;
  line-height: 1.5;
}
</style>
