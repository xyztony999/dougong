<script setup lang="ts">
/**
 * 添加名单条目 Dialog（PageSpec 5.6，v1.1；ufw / firewalld 均有；宽 520px，标题「添加名单条目」）。
 * 3 字段：listType（NRadioGroup，默认白名单——白名单=放行来源 / 黑名单=拦截来源）/ address（必填，
 * 单个 IP 或网段，支持 IPv6）/ action（随名单类型联动：白名单固定「放行」只读呈现；黑名单选
 * 「拒绝」（默认）或「丢弃」；切换名单类型时重置为对应默认值）。listType 为 UI 派生不入请求
 * （api 4.3.4：提交 {address, action, confirmDanger?}）。
 * 提交由父页编排（FW_005 来源维度两段式——取不到访问地址一律二次确认 / FW_006/007/008 分流）；
 * FW_011 服务端兜底错误经 serverErrors prop 回填地址字段。
 */
import { computed, ref, watch } from 'vue'
import type { FormInst, FormRules, SelectOption } from 'naive-ui'
import { FIREWALL_RULE_ACTION } from '@/types/enums'
import { t } from '@/i18n'
import type { FirewallRuleAction } from '@/types/enums'
import { isValidIpOrCidr } from '../cidr'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  /** 父页提交在途（提交按钮 loading，防重复提交） */
  submitting: boolean
  /** FW_011 服务端字段错误兜底（正常 UI 预校验不可达；null=无错误） */
  serverErrors: { address: string | null }
}>()

const emit = defineEmits<{
  submit: [values: { address: string; action: FirewallRuleAction }]
}>()

type ListType = 'whitelist' | 'blacklist'

interface AddAddressForm {
  listType: ListType
  address: string
  action: FirewallRuleAction | null
}

const formRef = ref<FormInst | null>(null)
const form = ref<AddAddressForm>({ listType: 'whitelist', address: '', action: 'allow' })

const fieldAddressError = ref<string | null>(null)

watch(
  () => props.serverErrors,
  (errs) => {
    fieldAddressError.value = errs.address
  }
)

/** 每次打开复位为白名单（名单默认白名单，D0 §8.1 批5 待裁决 5） */
watch(show, (visible) => {
  if (!visible) return
  form.value = { listType: 'whitelist', address: '', action: 'allow' }
  fieldAddressError.value = null
  formRef.value?.restoreValidation()
})

/** 黑名单处理方式两值：拒绝（默认）/ 丢弃（api D-15 固定三值去除白名单的 allow） */
const blacklistActionOptions = computed<SelectOption[]>(() =>
  (['reject', 'deny'] as FirewallRuleAction[]).map((v) => ({
    label: t('{action}（{value}）', { action: FIREWALL_RULE_ACTION[v].label, value: v }),
    value: v
  }))
)

/** 白名单固定放行（只读呈现；与黑名单选项共用同一动作标签格式） */
const whitelistActionOptions = computed<SelectOption[]>(() => [
  {
    label: t('{action}（{value}）', { action: FIREWALL_RULE_ACTION.allow.label, value: 'allow' }),
    value: 'allow'
  }
])

/** 切换名单类型时重置处理方式为对应默认值（白名单=放行 / 黑名单=拒绝，PageSpec 5.6） */
function onListTypeChange(v: string): void {
  form.value.listType = v === 'blacklist' ? 'blacklist' : 'whitelist'
  form.value.action = form.value.listType === 'whitelist' ? 'allow' : 'reject'
  formRef.value?.restoreValidation()
}

const rules = computed<FormRules>(() => ({
  address: [
    {
      required: true,
      validator: (_rule, value: string) => value !== '' && isValidIpOrCidr(value),
      message: t('请输入单个 IP 或网段（如 203.0.113.5 或 203.0.113.0/24，支持 IPv6）'),
      trigger: ['blur', 'input']
    }
  ]
}))

function onInputAddress(value: string): void {
  form.value.address = value
  if (fieldAddressError.value !== null) fieldAddressError.value = null
}

async function onSubmit(): Promise<void> {
  await formRef.value?.validate()
  if (form.value.action === null) return
  emit('submit', { address: form.value.address, action: form.value.action })
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('添加名单条目')"
    style="width: 520px"
    :mask-closable="false"
  >
    <n-form ref="formRef" :model="form" :rules="rules" label-placement="top">
      <n-form-item :label="t('名单类型')" path="listType">
        <n-radio-group :value="form.listType" @update:value="onListTypeChange">
          <n-radio value="whitelist">{{ t('白名单（放行来源）') }}</n-radio>
          <n-radio value="blacklist">{{ t('黑名单（拦截来源）') }}</n-radio>
        </n-radio-group>
      </n-form-item>
      <n-form-item
        :label="t('来源地址')"
        path="address"
        :validation-status="fieldAddressError !== null ? 'error' : undefined"
        :feedback="fieldAddressError ?? undefined"
      >
        <n-input
          :value="form.address"
          :placeholder="t('单个 IP 或网段，如 203.0.113.5 或 203.0.113.0/24，支持 IPv6')"
          @update:value="onInputAddress"
        />
      </n-form-item>
      <n-form-item :label="t('处理方式')" path="action">
        <!-- 白名单：固定放行，只读呈现（api D-15：白名单恒 allow）；黑名单：拒绝（默认）/ 丢弃 -->
        <n-select
          v-if="form.listType === 'whitelist'"
          :value="'allow'"
          :options="whitelistActionOptions"
          disabled
        />
        <n-select v-else v-model:value="form.action" :options="blacklistActionOptions" />
      </n-form-item>
    </n-form>
    <!-- 表单底部灰字说明（PageSpec 4.6/5.6 同款口径说明） -->
    <div class="hint">{{ t('名单作用于全部端口。只对特定端口放行或拒绝某个来源，请在端口规则中填写来源限制。') }}</div>
    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="props.submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="props.submitting" @click="onSubmit">{{ t('添加') }}</n-button>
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
