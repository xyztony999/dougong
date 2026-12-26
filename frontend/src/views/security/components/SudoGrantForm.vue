<script setup lang="ts">
/**
 * 新建 / 编辑 sudo 授权弹窗（PageSpec admin 4.5.2.1，宽 600；admin 专属）：
 * 授权主体类型（user / group）、主体（可输入下拉，候选来自用户/组候选）、命令范围（ALL / 指定命令 1–16 条绝对路径）、
 * 免密执行 NOPASSWD。编辑时由 file.grants[0] 预填；写回位置提示只读（以服务端返回 fileName 为准）。
 * 提交走两步强确认；SEC_034 → principal 行内 + 重拉候选；SEC_032 由统一错误入口 toast + 刷新。
 */
import { computed, reactive, watch } from 'vue'
import { t } from '@/i18n'
import { securitySudoSave } from '@/api/security'
import { useSecurityStore } from '@/stores/security'
import type {
  SudoFileItem,
  SudoPrincipalType,
  SudoSaveRequest,
  SudoSaveResult
} from '@/types/security'
import {
  groupOptionLabel,
  isValidSudoCommand,
  userOptionLabel
} from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from './DangerConfirmModal.vue'

const props = defineProps<{
  /** 编辑目标文件；null = 新建 */
  editing: SudoFileItem | null
}>()

const emit = defineEmits<{
  saved: []
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useSecurityStore()
const action = useSecurityAction()

type CommandsMode = 'ALL' | 'commands'

const form = reactive({
  principalType: 'user' as SudoPrincipalType,
  principal: '',
  commandsMode: 'ALL' as CommandsMode,
  commands: [''] as string[],
  nopasswd: false
})
const errors = reactive<Record<string, string>>({})

function clearErrors(): void {
  for (const key of Object.keys(errors)) delete errors[key]
}

const userOptions = computed(() =>
  store.userCandidates.map((u) => ({ label: userOptionLabel(u), value: u.username }))
)

const groupOptions = computed(() =>
  store.groupCandidates.map((g) => ({ label: groupOptionLabel(g), value: g.name }))
)

const principalOptions = computed(() =>
  form.principalType === 'user' ? userOptions.value : groupOptions.value
)

const writeHint = computed(() => {
  if (props.editing !== null) return t('将写入 /etc/sudoers.d/{fileName}', { fileName: props.editing.fileName })
  const prefix = form.principalType === 'user' ? 'user' : 'group'
  const name = form.principal.trim() === '' ? '<principal>' : form.principal.trim()
  return t('将写入 /etc/sudoers.d/dougong-{type}-{principal}', { type: prefix, principal: name })
})

function resetForm(): void {
  clearErrors()
  const file = props.editing
  const grant = file?.grants != null && file.grants.length > 0 ? file.grants[0] : null
  if (grant !== null) {
    form.principalType = grant.principalType
    form.principal = grant.principal
    form.commandsMode = grant.commandsAll ? 'ALL' : 'commands'
    form.commands = grant.commandsAll ? [''] : (grant.commands.length > 0 ? [...grant.commands] : [''])
    form.nopasswd = grant.nopasswd
  } else {
    form.principalType = 'user'
    form.principal = ''
    form.commandsMode = 'ALL'
    form.commands = ['']
    form.nopasswd = false
  }
}

watch(show, (v) => {
  if (v) {
    resetForm()
    void store.loadUserCandidates()
    void store.loadGroupCandidates()
  }
})

watch(
  () => form.principalType,
  () => {
    form.principal = ''
    errors.principal = ''
  }
)

watch([() => form.principal, () => form.commandsMode, () => form.commands], () => {
  errors.principal = ''
  errors.commands = ''
})

type RadioValue = string | number | boolean

function onPrincipalTypeChange(value: RadioValue): void {
  form.principalType = value === 'group' ? 'group' : 'user'
}

function addCommand(): void {
  if (form.commands.length >= 16) return
  form.commands.push('')
}

function removeCommand(index: number): void {
  if (form.commands.length <= 1) {
    form.commands[0] = ''
    return
  }
  form.commands.splice(index, 1)
}

function onCommandsModeChange(value: RadioValue): void {
  form.commandsMode = value === 'commands' ? 'commands' : 'ALL'
}

function onSubmit(): void {
  clearErrors()
  const principal = form.principal.trim()
  if (principal === '') {
    errors.principal = t('请选择或输入授权主体')
    return
  }
  let commands: 'ALL' | string[]
  if (form.commandsMode === 'ALL') {
    commands = 'ALL'
  } else {
    const cleaned = form.commands.map((c) => c.trim()).filter((c) => c !== '')
    if (cleaned.length === 0) {
      errors.commands = t('请至少填写 1 条绝对路径命令')
      return
    }
    if (cleaned.length > 16) {
      errors.commands = t('最多填写 16 条命令')
      return
    }
    const bad = cleaned.find((c) => !isValidSudoCommand(c))
    if (bad !== undefined) {
      errors.commands = t('命令须以 / 开头且只含字母、数字与 _ . / + @ : = -：{value}', { value: bad })
      return
    }
    commands = cleaned
  }
  const body: SudoSaveRequest = {
    principalType: form.principalType,
    principal,
    commands,
    nopasswd: form.nopasswd
  }
  void action.runWrite<SudoSaveResult>({
    title: t('确认保存 sudo 授权'),
    submit: (confirmDanger) => securitySudoSave({ ...body, ...(confirmDanger ? { confirmDanger: true } : {}) }),
    formErrors: errors,
    onError: (view) => {
      if (view.code === 'SEC_034') {
        errors.principal = t('授权主体不存在或名称不符合要求')
        void store.loadUserCandidates()
        void store.loadGroupCandidates()
        return true
      }
      return false
    },
    onSuccess: async (res) => {
      if (!res.changed) {
        action.message.info(t('授权内容没有变化'))
      } else if (res.created) {
        action.message.success(t('sudo 授权已创建'))
      } else {
        action.message.success(t('sudo 授权已更新'))
      }
      show.value = false
      emit('saved')
      await store.loadSudoList()
    },
    refresh: async () => {
      await store.loadSudoList()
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
    :title="editing !== null ? t('编辑 sudo 授权') : t('新建 sudo 授权')"
    style="width: 600px"
    :mask-closable="false"
    @after-leave="onAfterLeave"
  >
    <n-form label-placement="top" :show-feedback="true">
      <n-form-item :label="t('授权主体类型')">
        <n-radio-group :value="form.principalType" @update:value="onPrincipalTypeChange">
          <n-radio-button value="user">{{ t('用户', undefined, 'field') }}</n-radio-button>
          <n-radio-button value="group">{{ t('用户组', undefined, 'field') }}</n-radio-button>
        </n-radio-group>
      </n-form-item>

      <n-form-item
        :label="t('授权主体')"
        path="principal"
        :feedback="errors.principal ?? undefined"
        :validation-status="errors.principal ? 'error' : undefined"
      >
        <n-select
          v-model:value="form.principal"
          filterable
          tag
          :options="principalOptions"
          :placeholder="form.principalType === 'user' ? t('选择或输入用户名') : t('选择或输入用户组名')"
        />
        <div class="sec-hint">
          {{ t('主体必须已存在且以小写字母开头，可含数字、下划线和短横线（最长 32 位）。') }}
        </div>
      </n-form-item>

      <n-form-item :label="t('命令范围')">
        <n-radio-group :value="form.commandsMode" @update:value="onCommandsModeChange">
          <n-radio-button value="ALL">{{ t('全部命令（ALL）') }}</n-radio-button>
          <n-radio-button value="commands">{{ t('指定命令（绝对路径）') }}</n-radio-button>
        </n-radio-group>
      </n-form-item>

      <n-form-item
        v-if="form.commandsMode === 'commands'"
        :label="t('指定命令')"
        path="commands"
        :feedback="errors.commands ?? undefined"
        :validation-status="errors.commands ? 'error' : undefined"
      >
        <div class="sec-command-list">
          <div v-for="(_, idx) in form.commands" :key="idx" class="sec-command-row">
            <n-input
              v-model:value="form.commands[idx]"
              class="sec-mono-input"
              :placeholder="t('/usr/bin/systemctl')"
            />
            <n-button size="small" @click="removeCommand(idx)">{{ t('移除') }}</n-button>
          </div>
          <n-button size="small" :disabled="form.commands.length >= 16" @click="addCommand">
            {{ t('添加命令') }}
          </n-button>
        </div>
      </n-form-item>

      <n-form-item :label="t('免密执行')">
        <n-switch v-model:value="form.nopasswd" />
        <span class="sec-switch-label">{{ t('免密码执行（NOPASSWD）') }}</span>
      </n-form-item>
    </n-form>
    <div class="sec-muted">{{ writeHint }}</div>
    <template #footer>
      <div class="sec-modal-footer">
        <n-button :disabled="action.submitting.value" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="action.submitting.value" @click="onSubmit">
          {{ t('保存') }}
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
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-command-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}
.sec-command-row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.sec-mono-input :deep(input) {
  font-family: var(--dg-font-mono);
}
.sec-switch-label {
  margin-left: 10px;
  font-size: 13px;
}
.sec-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
