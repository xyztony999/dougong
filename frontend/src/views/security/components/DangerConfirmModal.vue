<script setup lang="ts">
/**
 * 通用强确认弹层 DangerConfirmModal（PageSpec admin 4.1.1 / frontend-contract §1.5）：
 * 全部 26 个写 Action 共用——SEC_004 的 data.risks[].message 由服务端下发，前端原样逐条展示；
 * needNoKeysAck → 必选勾选「我确认当前没有可用公钥，仍要关闭密码登录」；
 * needRemoveHomeConfirm → 必选勾选「我确认同时删除该用户的家目录」；
 * 未勾选时「确认执行」禁用；取消 / 关闭不发请求；每次 SEC_004 重新生成 risks 与勾选项（不缓存）。
 */
import { computed, ref, watch } from 'vue'
import { t } from '@/i18n'
import type { SecurityConfirmFlags } from '@/types/security'
import type { DangerConfirmState } from '../useSecurityAction'

const props = defineProps<{
  state: DangerConfirmState
}>()

const emit = defineEmits<{
  confirm: [flags: SecurityConfirmFlags]
  cancel: []
  afterLeave: []
}>()

const noKeysAck = ref(false)
const removeHomeConfirm = ref(false)

// 每次打开（或风险清单变化）重置勾选
watch(
  () => [props.state.show, props.state.risks, props.state.needNoKeysAck, props.state.needRemoveHomeConfirm],
  () => {
    if (props.state.show) {
      noKeysAck.value = false
      removeHomeConfirm.value = false
    }
  }
)

const canConfirm = computed(() => {
  if (props.state.loading) return false
  if (props.state.needNoKeysAck && !noKeysAck.value) return false
  if (props.state.needRemoveHomeConfirm && !removeHomeConfirm.value) return false
  return true
})

function onConfirm(): void {
  if (!canConfirm.value) return
  const flags: SecurityConfirmFlags = {}
  if (props.state.needNoKeysAck && noKeysAck.value) flags.acknowledgeNoKeys = true
  if (props.state.needRemoveHomeConfirm && removeHomeConfirm.value) flags.confirmRemoveHome = true
  emit('confirm', flags)
}

function onCancel(): void {
  if (props.state.loading) return
  emit('cancel')
}

function onUpdateShow(value: boolean): void {
  if (!value) onCancel()
}
</script>

<template>
  <n-modal
    :show="state.show"
    preset="card"
    :title="state.title"
    style="width: 560px"
    :mask-closable="false"
    :closable="!state.loading"
    @update:show="onUpdateShow"
    @after-leave="emit('afterLeave')"
  >
    <div class="sec-confirm-body">
      <n-alert type="warning" :show-icon="true">
        <template v-if="state.risks.length > 0">
          <div v-for="(risk, idx) in state.risks" :key="`${risk.code}-${idx}`" class="sec-risk-line">
            {{ risk.message }}
          </div>
        </template>
        <template v-else>{{ t('该操作需要确认后才能执行。') }}</template>
      </n-alert>
      <div v-if="state.needNoKeysAck" class="sec-confirm-check">
        <n-checkbox v-model:checked="noKeysAck">
          {{ t('我确认当前没有可用公钥，仍要关闭密码登录') }}
        </n-checkbox>
      </div>
      <div v-if="state.needRemoveHomeConfirm" class="sec-confirm-check">
        <n-checkbox v-model:checked="removeHomeConfirm">
          {{ t('我确认同时删除该用户的家目录') }}
        </n-checkbox>
      </div>
    </div>
    <template #footer>
      <div class="sec-modal-footer">
        <n-button :disabled="state.loading" @click="onCancel">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="state.loading" :disabled="!canConfirm" @click="onConfirm">
          {{ t('确认执行') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.sec-confirm-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sec-risk-line {
  line-height: 1.7;
}
.sec-confirm-check {
  padding: 4px 2px;
}
.sec-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
