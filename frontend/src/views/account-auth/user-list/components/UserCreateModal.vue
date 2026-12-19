<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMessage, useThemeVars } from 'naive-ui'
import type { FormInst, FormRules } from 'naive-ui'
import { CheckmarkOutline } from '@vicons/ionicons5'
import { userCheck, userCreate } from '@/api/auth'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { PANEL_ROLE } from '@/types/enums'
import type { PanelRole } from '@/types/enums'
import type { UserCreateReq } from '@/types/auth'
import {
  USERNAME_PATTERN,
  fieldErrorsToText,
  usernameCheckConclusion,
  usernameCheckTrigger
} from '@/types/auth'

const show = defineModel<boolean>('show', { default: false })

const emit = defineEmits<{
  created: []
}>()

const message = useMessage()
const themeVars = useThemeVars()
const formRef = ref<FormInst | null>(null)
const saving = ref(false)
/** 用户名行内提示（查重已占用 / 提交 AUTH_011 兜底；错误码不出现在提示文字里） */
const usernameFeedback = ref<string | null>(null)
const usernameStatus = ref<'error' | undefined>(undefined)

/**
 * 失焦查重状态（PageSpec 4.1「用户名查重交互」）：idle 未查 / checking 查询中（输入框后缀
 * 小转圈）/ available 可用（后缀绿对勾、不出文字）/ taken 已占用（内联红字 + 禁用确定）/
 * unknown 请求失败——不显示任何查重结论、输入不阻断，提交时仍以服务端结果为准。
 */
type CheckState = 'idle' | 'checking' | 'available' | 'taken' | 'unknown'
const checkState = ref<CheckState>('idle')
/** 上一次发起查重的用户名（同一值不重复查；请求失败不记录，再次失焦可重试） */
const lastChecked = ref<string | null>(null)
/** 提交意图：点「确定」先于输入框失焦（mousedown 置位），本次失焦不发起查重（Gate 1 I-07） */
const submitIntended = ref(false)

const usernameTaken = computed(() => checkState.value === 'taken')

interface CreateForm {
  username: string
  password: string
  role: PanelRole
}

const form = ref<CreateForm>({ username: '', password: '', role: 'readonly' })

const rules = computed<FormRules>(() => ({
  username: [
    { required: true, message: t('请输入用户名'), trigger: ['blur', 'input'] },
    { pattern: USERNAME_PATTERN, message: t('仅限字母/数字/下划线/点/连字符，长度 1-32'), trigger: ['blur', 'input'] }
  ],
  password: [
    { required: true, message: t('请输入初始密码'), trigger: 'blur' },
    { min: 8, message: t('密码长度至少 8 位（A10）'), trigger: 'blur' }
  ],
  role: { required: true, message: t('请选择角色'), trigger: 'blur' }
}))

const roleOptions = computed(() =>
  (Object.keys(PANEL_ROLE) as PanelRole[]).map((value) => ({
    label: PANEL_ROLE[value].label,
    value
  }))
)

/** 用户修改用户名后清掉查重结论与行内提示，重新失焦再查（PageSpec 4.1「反馈·已占用」） */
watch(
  () => form.value.username,
  () => {
    if (checkState.value !== 'idle' && checkState.value !== 'checking') checkState.value = 'idle'
    if (usernameFeedback.value !== null) {
      usernameFeedback.value = null
      usernameStatus.value = undefined
    }
  }
)

/** 失焦查重（B5①）：提交期间跳过；值非空且格式预检通过且与上次查询值不同才发请求 */
function onUsernameBlur(): void {
  if (submitIntended.value || saving.value) {
    submitIntended.value = false
    return
  }
  const current = form.value.username
  if (!usernameCheckTrigger(current, lastChecked.value)) return
  void runCheck(current)
}

async function runCheck(checked: string): Promise<void> {
  checkState.value = 'checking'
  try {
    const data = await userCheck({ username: checked })
    // 竞态处理：响应返回时输入框的值已变化，丢弃该次响应（只认与当前值一致的结论）
    const conclusion = usernameCheckConclusion(form.value.username, checked, data.available)
    if (conclusion === null) return
    checkState.value = conclusion
    lastChecked.value = checked
    if (conclusion === 'taken') {
      usernameFeedback.value = t('用户名已被使用')
      usernameStatus.value = 'error'
    } else {
      usernameFeedback.value = null
      usernameStatus.value = undefined
    }
  } catch {
    // 请求失败（网络/限流）：不显示查重结论（既不说可用也不说已占用），不记录本次查询值
    if (form.value.username === checked && checkState.value === 'checking') {
      checkState.value = 'unknown'
    }
  }
}

function markSubmitIntent(): void {
  submitIntended.value = true
}

function clearUsernameHint(): void {
  usernameFeedback.value = null
  usernameStatus.value = undefined
}

function resetForm(): void {
  form.value = { username: '', password: '', role: 'readonly' }
  checkState.value = 'idle'
  lastChecked.value = null
  clearUsernameHint()
  formRef.value?.restoreValidation()
}

function onClose(v: boolean): void {
  if (!v) resetForm()
}

async function onSubmit(): Promise<void> {
  await formRef.value?.validate()
  saving.value = true
  try {
    const req: UserCreateReq = { ...form.value }
    const data = await userCreate(req)
    message.success(t('用户 {username} 已创建', { username: data.username }))
    show.value = false
    resetForm()
    emit('created')
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('AUTH_011')) {
        // 提交兜底：查重通过后仍可能撞名（探测与提交之间有竞态窗口），服务端判定为权威
        usernameFeedback.value = t('用户名已存在')
        usernameStatus.value = 'error'
        checkState.value = 'idle'
      } else if (e.is('AUTH_012')) {
        const fields = fieldErrorsToText(e.data)
        message.error(fields !== null ? t('参数校验失败：{fields}', { fields }) : t('参数校验失败'))
      }
      // 其余码已由拦截器提示
    }
  } finally {
    saving.value = false
    submitIntended.value = false
  }
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    :title="t('新增用户')"
    style="width: 460px"
    :mask-closable="false"
    @update:show="onClose"
  >
    <n-form ref="formRef" :model="form" :rules="rules" label-placement="top">
      <n-form-item
        :label="t('用户名')"
        path="username"
        :feedback="usernameFeedback ?? undefined"
        :validation-status="usernameStatus"
      >
        <n-input v-model:value="form.username" :placeholder="t('登录用户名')" @blur="onUsernameBlur">
          <template #suffix>
            <n-spin v-if="checkState === 'checking'" :size="14" />
            <n-icon
              v-else-if="checkState === 'available'"
              :component="CheckmarkOutline"
              :color="themeVars.successColor"
              :size="18"
            />
          </template>
        </n-input>
      </n-form-item>
      <n-form-item :label="t('初始密码')" path="password">
        <n-input
          v-model:value="form.password"
          type="password"
          show-password-on="click"
          :placeholder="t('至少 8 位')"
        />
      </n-form-item>
      <n-form-item :label="t('角色')" path="role">
        <n-select v-model:value="form.role" :options="roleOptions" />
      </n-form-item>
    </n-form>
    <template #footer>
      <div class="footer">
        <n-button @click="show = false">{{ t('取消') }}</n-button>
        <n-button
          type="primary"
          :loading="saving"
          :disabled="usernameTaken"
          @mousedown="markSubmitIntent"
          @click="onSubmit"
        >
          {{ t('确定') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
