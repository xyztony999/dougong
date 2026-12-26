<script setup lang="ts">
/**
 * 新建用户弹窗（PageSpec admin 4.4.3，宽 560；admin 专属）：
 * 字段：username（小写字母或下划线开头，可含数字/下划线/短横线，最长 32 位）、createHome（默认开）、
 * shell（可输入下拉：候选 = 当前用户列表中出现过的 shell 去重 + /bin/bash、/bin/sh；服务端以 /etc/shells 为准）、
 * primaryGroup（默认空=自动创建同名用户组；候选 = 非系统组）、groups（非系统组多选，最多 16 个）。
 * 提交走两步强确认；SEC_025 → username 行内；SEC_026 → shell 行内；SEC_027/028 → 组字段行内。
 */
import { computed, reactive, watch } from 'vue'
import { t } from '@/i18n'
import { securityUserCreate } from '@/api/security'
import { useSecurityStore } from '@/stores/security'
import type { UserCreateResult } from '@/types/security'
import { groupOptionLabel } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from './DangerConfirmModal.vue'

const props = defineProps<{
  /** 当前用户列表中出现过的 shell（去重后作为候选项） */
  shellCandidates: string[]
}>()

const emit = defineEmits<{
  created: [username: string]
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useSecurityStore()
const action = useSecurityAction()

const form = reactive({
  username: '',
  createHome: true,
  shell: '',
  primaryGroup: '',
  groups: [] as string[]
})
const errors = reactive<Record<string, string>>({})

function clearErrors(): void {
  for (const key of Object.keys(errors)) delete errors[key]
}

const nonSystemGroups = computed(() => store.groupCandidates.filter((g) => !g.isSystem))

const shellOptions = computed(() => {
  const set = new Set<string>(['/bin/bash', '/bin/sh', ...props.shellCandidates])
  return [...set].map((s) => ({ label: s, value: s }))
})

const primaryGroupOptions = computed(() => [
  { label: t('自动创建同名用户组'), value: '' },
  ...nonSystemGroups.value.map((g) => ({ label: groupOptionLabel(g), value: g.name }))
])

const groupOptions = computed(() =>
  nonSystemGroups.value.map((g) => ({ label: groupOptionLabel(g), value: g.name }))
)

watch(show, (v) => {
  if (v) {
    form.username = ''
    form.createHome = true
    form.shell = props.shellCandidates[0] ?? '/bin/bash'
    form.primaryGroup = ''
    form.groups = []
    clearErrors()
    void store.loadGroupCandidates()
  }
})

watch(
  () => [form.username, form.shell, form.primaryGroup, form.groups],
  () => {
    clearErrors()
  }
)

function onSubmit(): void {
  clearErrors()
  if (form.username.trim() === '') {
    errors.username = t('请输入用户名')
    return
  }
  if (form.shell.trim() === '') {
    errors.shell = t('请选择登录 Shell')
    return
  }
  if (form.groups.length > 16) {
    errors.groups = t('最多选择 16 个附加组')
    return
  }
  const username = form.username.trim()
  const primaryGroup = form.primaryGroup === '' ? null : form.primaryGroup
  const groups = [...form.groups]
  void action.runWrite<UserCreateResult>({
    title: t('确认创建用户 {username}', { username }),
    submit: (confirmDanger) =>
      securityUserCreate({
        username,
        createHome: form.createHome,
        shell: form.shell.trim(),
        primaryGroup,
        groups,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    formErrors: errors,
    onError: (view) => {
      if (view.code === 'SEC_025') {
        errors.username = t('用户名已存在')
        return true
      }
      if (view.code === 'SEC_026') {
        errors.shell = t('该 shell 不在 /etc/shells 中，请更换')
        return true
      }
      if (view.code === 'SEC_027') {
        const msg = view.message
        if (primaryGroup !== null) errors.primaryGroup = msg
        errors.groups = msg
        return true
      }
      if (view.code === 'SEC_028') {
        const msg = t('系统用户组受保护，请选择非系统组')
        if (primaryGroup !== null) errors.primaryGroup = msg
        errors.groups = msg
        return true
      }
      return false
    },
    onSuccess: (res) => {
      action.message.success(t('用户 {username} 已创建', { username: res.user.username }))
      show.value = false
      emit('created', res.user.username)
    }
  })
}

function onAfterLeave(): void {
  action.resetConfirmState()
  clearErrors()
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('新建用户')"
    style="width: 560px"
    :mask-closable="false"
    @after-leave="onAfterLeave"
  >
    <n-form label-placement="top" :show-feedback="true">
      <n-grid cols="1 s:2" :x-gap="16">
        <n-form-item-gi
          :label="t('用户名')"
          path="username"
          :feedback="errors.username ?? undefined"
          :validation-status="errors.username ? 'error' : undefined"
        >
          <n-input v-model:value="form.username" :placeholder="t('例如 alice')" />
          <div class="sec-hint">
            {{ t('小写字母或下划线开头，可含数字、下划线和短横线，最长 32 位。') }}
          </div>
        </n-form-item-gi>

        <n-form-item-gi :label="t('创建家目录')" path="createHome">
          <n-switch v-model:value="form.createHome" />
        </n-form-item-gi>

        <n-form-item-gi
          :label="t('登录 Shell')"
          path="shell"
          :feedback="errors.shell ?? undefined"
          :validation-status="errors.shell ? 'error' : undefined"
        >
          <n-select
            v-model:value="form.shell"
            filterable
            tag
            :options="shellOptions"
            :placeholder="t('/bin/bash')"
          />
          <div class="sec-hint">{{ t('服务端以 /etc/shells 为准。') }}</div>
        </n-form-item-gi>

        <n-form-item-gi
          :label="t('主组')"
          path="primaryGroup"
          :feedback="errors.primaryGroup ?? undefined"
          :validation-status="errors.primaryGroup ? 'error' : undefined"
        >
          <n-select v-model:value="form.primaryGroup" :options="primaryGroupOptions" />
          <div class="sec-hint">{{ t('不选择时会为该用户自动创建一个同名用户组。') }}</div>
        </n-form-item-gi>

        <n-form-item-gi
          :label="t('附加组')"
          path="groups"
          :feedback="errors.groups ?? undefined"
          :validation-status="errors.groups ? 'error' : undefined"
        >
          <n-select v-model:value="form.groups" multiple :options="groupOptions" />
          <div class="sec-hint">{{ t('最多 16 个非系统用户组；可留空。') }}</div>
        </n-form-item-gi>
      </n-grid>
    </n-form>
    <template #footer>
      <div class="sec-modal-footer">
        <n-button :disabled="action.submitting.value" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="action.submitting.value" @click="onSubmit">
          {{ t('确认创建') }}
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
.sec-hint {
  width: 100%;
  margin-top: 4px;
  color: var(--dg-text-3);
  font-size: 12px;
  line-height: 1.5;
}
.sec-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
