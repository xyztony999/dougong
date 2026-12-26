<script setup lang="ts">
/**
 * 重置用户密码弹窗（PageSpec admin 4.4.6，宽 520；admin 专属）：
 * 密码只存在于本组件本地响应式变量，提交后立即清空；关闭 / 取消 / onAfterLeave / 卸载均清空；
 * 不写入 Pinia / 任何浏览器存储 / URL / 控制台 / 日志；不随 risks 或错误消息回显。
 * 本地校验（8–128 字符、非全空白、不含换行、两次一致）→ 两步强确认 → 成功清空并关闭；
 * SEC_031 时弹窗保持打开、密码不回显不落存储。
 */
import { onUnmounted, reactive, ref, watch } from 'vue'
import { t } from '@/i18n'
import { securityUserResetPassword } from '@/api/security'
import type { UserResetPasswordResult } from '@/types/security'
import { validatePasswordPair } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from './DangerConfirmModal.vue'

const props = defineProps<{
  username: string
}>()

const emit = defineEmits<{
  reset: [username: string]
  refresh: []
}>()

const show = defineModel<boolean>('show', { default: false })

const action = useSecurityAction()

const newPassword = ref('')
const confirmPassword = ref('')
const errors = reactive<Record<string, string>>({})

function clearSecrets(): void {
  newPassword.value = ''
  confirmPassword.value = ''
}

function clearErrors(): void {
  for (const key of Object.keys(errors)) delete errors[key]
}

watch(show, (v) => {
  if (!v) {
    clearSecrets()
    clearErrors()
  } else {
    clearSecrets()
    clearErrors()
  }
})

watch([newPassword, confirmPassword], () => {
  errors.newPassword = ''
  errors.confirmPassword = ''
})

function onSubmit(): void {
  clearErrors()
  const local = validatePasswordPair(newPassword.value, confirmPassword.value)
  if (local.newPassword !== undefined) errors.newPassword = local.newPassword
  if (local.confirmPassword !== undefined) errors.confirmPassword = local.confirmPassword
  if (Object.keys(errors).length > 0) return
  const username = props.username
  const pwd = newPassword.value
  void action.runWrite<UserResetPasswordResult>({
    title: t('确认重置 {username} 的密码', { username }),
    submit: (confirmDanger) =>
      securityUserResetPassword({
        username,
        newPassword: pwd,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    formErrors: errors,
    onSuccess: () => {
      clearSecrets()
      show.value = false
      action.message.success(t('已重置用户 {username} 的密码', { username }))
      emit('reset', username)
    },
    refresh: () => {
      emit('refresh')
    }
  })
}

function onAfterLeave(): void {
  clearSecrets()
  clearErrors()
  action.resetConfirmState()
}

onUnmounted(() => {
  clearSecrets()
})
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('重置用户 {username} 的密码', { username })"
    style="width: 520px"
    :mask-closable="false"
    @after-leave="onAfterLeave"
  >
    <n-alert type="info" :show-icon="true" class="sec-block-gap">
      {{ t('密码不会回显，也不会被保存；提交后请通过安全渠道告知用户。重置后旧密码立即失效。') }}
    </n-alert>
    <n-form label-placement="top" :show-feedback="true">
      <n-form-item
        :label="t('新密码')"
        path="newPassword"
        :feedback="errors.newPassword ?? undefined"
        :validation-status="errors.newPassword ? 'error' : undefined"
      >
        <n-input
          v-model:value="newPassword"
          type="password"
          show-password-on="click"
          :placeholder="t('8–128 个字符')"
          autocomplete="new-password"
        />
      </n-form-item>
      <n-form-item
        :label="t('确认新密码')"
        path="confirmPassword"
        :feedback="errors.confirmPassword ?? undefined"
        :validation-status="errors.confirmPassword ? 'error' : undefined"
      >
        <n-input
          v-model:value="confirmPassword"
          type="password"
          show-password-on="click"
          :placeholder="t('再次输入新密码')"
          autocomplete="new-password"
        />
      </n-form-item>
    </n-form>
    <template #footer>
      <div class="sec-modal-footer">
        <n-button :disabled="action.submitting.value" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="action.submitting.value" @click="onSubmit">
          {{ t('确认重置') }}
        </n-button>
      </div>
    </template>

    <DangerConfirmModal
      :state="action.confirmState"
      @confirm="action.confirmExecute"
      @cancel="action.cancelConfirm"
      @after-leave="action.resetConfirmState"
    />
  </n-modal>
</template>

<style scoped>
.sec-block-gap {
  margin-bottom: 12px;
}
.sec-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
