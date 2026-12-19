<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useMessage, useThemeVars } from 'naive-ui'
import type { FormInst, FormRules, InputInst } from 'naive-ui'
import { FingerPrintOutline } from '@vicons/ionicons5'
import { login, passkeyVerify, recoveryLogin, totpVerify, webauthnLoginBegin, webauthnLoginFinish } from '@/api/auth'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { extractLoginTicket, extractRemainingSeconds, extractRetryAfterSeconds } from '@/types/auth'
import { rateLimitedScope } from '@/types/panel'
import { t } from '@/i18n'
import { withBase } from '@/utils/base'
import { formatCountdown } from '@/utils/format'
import { passkeySupported, prepareGetOptions, serializeAssertion } from '@/utils/webauthn'

const router = useRouter()
const message = useMessage()
const authStore = useAuthStore()

/** 面板图标：public/ 下的文件不参与打包，地址要自己带上应用基址（utils/base） */
const logoSrc = withBase('/favicon.svg')

/** 说明文字颜色随主题（dark 适配修复轮）：textColor2 在暗色下为 0.82 白，保证小字号可读 */
const themeVars = useThemeVars()
const hintColor = computed(() => themeVars.value.textColor2)

const formRef = ref<FormInst | null>(null)
const usernameInput = ref<InputInst | null>(null)
const username = ref('')
const password = ref('')
const code = ref('')
const submitting = ref(false)

/** 二步式（D-02）：AUTH_007 后持有 loginTicket（仅内存，R-02），展开动态码输入 */
const loginTicket = ref<string | null>(null)

/** AUTH_004 锁定倒计时（remainingSeconds；期满自动恢复提交） */
const remainingLabel = ref<string | null>(null)
let lockTimer: ReturnType<typeof setInterval> | null = null

/** 登录方式（分段切换；用户名为三种方式共用，放最上面） */
type LoginMode = 'password' | 'passkey' | 'recovery'
const mode = ref<LoginMode>('password')

const inTotpStage = computed(() => loginTicket.value !== null)
const inPasskeyStage = computed(() => passkeyTicket.value !== null)
const locked = computed(() => remainingLabel.value !== null)
const submitText = computed(() => {
  if (locked.value) return t('账户已锁定（{time}）', { time: remainingLabel.value ?? '' })
  return inTotpStage.value ? t('验证动态码') : t('登录')
})

const rules = computed<FormRules>(() => ({
  username: { required: true, message: t('请输入用户名'), trigger: 'blur' },
  password:
    !inTotpStage.value && mode.value === 'password'
      ? { required: true, message: t('请输入密码'), trigger: 'blur' }
      : {},
  code: inTotpStage.value
    ? {
        required: true,
        message: t('请输入 6 位动态码'),
        trigger: ['blur', 'input'],
        pattern: /^\d{6}$/
      }
    : {},
  recovery:
    mode.value === 'recovery'
      ? { required: true, message: t('请输入恢复码'), trigger: 'blur' }
      : {}
}))

function updateRemaining(deadline: number): boolean {
  const left = Math.ceil((deadline - Date.now()) / 1000)
  if (left <= 0) {
    remainingLabel.value = null
    return false
  }
  remainingLabel.value = formatCountdown(left)
  return true
}

function startLockCountdown(seconds: number): void {
  stopLockCountdown()
  const deadline = Date.now() + seconds * 1000
  updateRemaining(deadline)
  lockTimer = setInterval(() => {
    if (!updateRemaining(deadline)) stopLockCountdown()
  }, 1000)
}

function stopLockCountdown(): void {
  if (lockTimer !== null) {
    clearInterval(lockTimer)
    lockTimer = null
  }
}

/**
 * 访问频次超限等待（v0.7 E1，PageSpec 5.2）：认证接口返回 RATE_LIMITED 且 scope=auth 时由
 * 本页做页面级倒计时（拦截器对该 scope 不提示，scope=global 仍走拦截器）。等待期全部登录
 * 提交入口禁用、回车不提交，到 0 自动恢复、不自动重试（由用户再次操作）；超限请求未到达
 * 登录业务，不计入账户锁定、不消耗恢复码——文案与 AUTH_004「账户已锁定，剩余 mm:ss」可区分。
 */
const retrySeconds = ref<number | null>(null)
/** retryAfterSeconds 缺失（契约外形态）时的静态提示；不锁定提交，再次提交由服务端继续拦 */
const retryHintFallback = ref(false)
let retryTimer: ReturnType<typeof setInterval> | null = null

const rateLimited = computed(() => retrySeconds.value !== null)
const rateLimitAlert = computed(() => {
  if (retrySeconds.value !== null) {
    return t('尝试次数过多，请在 {seconds} 秒后重试', { seconds: retrySeconds.value })
  }
  if (retryHintFallback.value) return t('尝试次数过多，请稍后再试')
  return null
})

function stopRetryCountdown(): void {
  if (retryTimer !== null) {
    clearInterval(retryTimer)
    retryTimer = null
  }
  retrySeconds.value = null
}

function startRetryCountdown(seconds: number): void {
  stopRetryCountdown()
  retryHintFallback.value = false
  if (seconds <= 0) {
    retryHintFallback.value = true
    return
  }
  retrySeconds.value = seconds
  retryTimer = setInterval(() => {
    if (retrySeconds.value === null) {
      stopRetryCountdown()
      return
    }
    retrySeconds.value -= 1
    if (retrySeconds.value <= 0) stopRetryCountdown()
  }, 1000)
}

/** RATE_LIMITED 分流：scope=auth 启动页面倒计时并吞掉（返回 true）；scope=global 交拦截器提示 */
function handleRateLimited(e: ApiError): boolean {
  if (!e.is('RATE_LIMITED') || rateLimitedScope(e.data) !== 'auth') return false
  const seconds = extractRetryAfterSeconds(e.data)
  if (seconds !== null) startRetryCountdown(seconds)
  else {
    stopRetryCountdown()
    retryHintFallback.value = true
  }
  return true
}

onUnmounted(() => {
  stopLockCountdown()
  stopRetryCountdown()
})

function switchMode(next: string): void {
  mode.value = next as LoginMode
  // 清掉上一个方式残留的校验提示，避免切回来时旧报错还挂着
  formRef.value?.restoreValidation()
}

/** 回车提交：按当前所处步骤/方式分派（访问频次等待期内回车不提交——v0.7 E1） */
function onKeyEnter(): void {
  if (rateLimited.value) return
  if (passkeyTicket.value !== null) {
    void onPasskeyVerify()
    return
  }
  if (inTotpStage.value) {
    void onSubmit()
    return
  }
  if (mode.value === 'passkey') {
    void onPasskeyLogin()
    return
  }
  if (mode.value === 'recovery') {
    void onRecoveryLogin()
    return
  }
  void onSubmit()
}

/** 二因素中途放弃：回到密码方式重新登录（ticket 仅内存，丢弃即失效） */
function resetSecondStage(): void {
  loginTicket.value = null
  passkeyTicket.value = null
  code.value = ''
}

async function onSubmit(): Promise<void> {
  if (locked.value || rateLimited.value || submitting.value) return
  await formRef.value?.validate()
  submitting.value = true
  try {
    if (loginTicket.value === null) {
      const data = await login({ username: username.value, password: password.value })
      authStore.applySession(data)
      message.success(t('欢迎，{username}', { username: data.user.username }))
      void router.replace('/')
    } else {
      const data = await totpVerify({ loginTicket: loginTicket.value, code: code.value })
      authStore.applySession(data)
      message.success(t('欢迎，{username}', { username: data.user.username }))
      void router.replace('/')
    }
  } catch (e) {
    if (e instanceof ApiError) {
      if (handleRateLimited(e)) return
      if (e.is('AUTH_007')) {
        const ticket = extractLoginTicket(e.data)
        const needPasskey = (e.data as { requiresPasskey?: boolean } | null)?.requiresPasskey === true
        if (ticket !== null) {
          if (needPasskey) {
            passkeyTicket.value = ticket
            message.info(t('请用 passkey 完成验证'))
          } else {
            loginTicket.value = ticket
            message.info(t('请输入 TOTP 动态码'))
          }
        }
      } else if (e.is('AUTH_004')) {
        const seconds = extractRemainingSeconds(e.data)
        if (seconds !== null && seconds > 0) startLockCountdown(seconds)
        message.error(t('账户已锁定，禁止登录'))
      } else if (e.is('AUTH_005')) {
        message.error(t('用户名或密码错误'))
      } else if (e.is('AUTH_006')) {
        message.error(t('动态码错误，请重输'))
      } else if (e.is('AUTH_013')) {
        loginTicket.value = null
        code.value = ''
        message.error(t('验证已失效，请重新登录'))
      }
      // 其余错误码已由拦截器统一提示
    }
  } finally {
    submitting.value = false
  }
}

// ---- passkey / 恢复码（登录安全增量）----
const supportsPasskey = passkeySupported()
/** 密码后 passkey 二因素的 ticket（requiresPasskey） */
const passkeyTicket = ref<string | null>(null)
const recoveryCode = ref('')

/** 取断言凭据（login-begin → navigator.credentials.get）。 */
async function getAssertion(user: string): Promise<{ token: string; credential: unknown }> {
  const begin = await webauthnLoginBegin({ username: user })
  const cred = (await navigator.credentials.get({
    publicKey: prepareGetOptions(begin.options)
  })) as PublicKeyCredential | null
  if (cred === null) throw new ApiError('AUTH_015', t('未获取到 passkey'), null)
  return { token: begin.token, credential: serializeAssertion(cred) }
}

/** 无密码登录：用户名 + passkey。用户名是三种方式共用的第一格，没填就先提示并聚焦。 */
async function onPasskeyLogin(): Promise<void> {
  if (locked.value || rateLimited.value || submitting.value) return
  if (username.value === '') {
    message.info(t('请先输入用户名'))
    usernameInput.value?.focus()
    return
  }
  submitting.value = true
  try {
    const { token, credential } = await getAssertion(username.value)
    const data = await webauthnLoginFinish({ username: username.value, token, credential })
    authStore.applySession(data)
    message.success(t('欢迎，{username}', { username: data.user.username }))
    void router.replace('/')
  } catch (e) {
    if (e instanceof ApiError && handleRateLimited(e)) return
    if (e instanceof ApiError && e.is('AUTH_015')) message.error(t('passkey 验证失败，请重试或用密码登录'))
    else if (e instanceof ApiError && e.is('AUTH_017')) message.error(t('该账户还没有注册 passkey，可改用密码登录'))
  } finally {
    submitting.value = false
  }
}

/** 密码后 passkey 二因素验证。 */
async function onPasskeyVerify(): Promise<void> {
  if (locked.value || rateLimited.value || submitting.value || passkeyTicket.value === null) return
  submitting.value = true
  try {
    const { token, credential } = await getAssertion(username.value)
    const data = await passkeyVerify({ loginTicket: passkeyTicket.value, token, credential })
    authStore.applySession(data)
    message.success(t('欢迎，{username}', { username: data.user.username }))
    void router.replace('/')
  } catch (e) {
    if (e instanceof ApiError && handleRateLimited(e)) return
    if (e instanceof ApiError && e.is('AUTH_015')) message.error(t('passkey 验证失败，请重试'))
  } finally {
    submitting.value = false
  }
}

/** 恢复码登录。 */
async function onRecoveryLogin(): Promise<void> {
  if (locked.value || rateLimited.value || submitting.value) return
  if (username.value === '') {
    message.info(t('请先输入用户名'))
    usernameInput.value?.focus()
    return
  }
  if (recoveryCode.value === '') {
    message.info(t('请输入恢复码'))
    return
  }
  submitting.value = true
  try {
    const data = await recoveryLogin({ username: username.value, code: recoveryCode.value })
    authStore.applySession(data)
    message.success(t('欢迎，{username}', { username: data.user.username }))
    void router.replace('/')
  } catch (e) {
    if (e instanceof ApiError && handleRateLimited(e)) return
    if (e instanceof ApiError && e.is('AUTH_016')) message.error(t('恢复码无效或已使用'))
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="page">
    <img class="login-logo" :src="logoSrc" :alt="t('斗拱 Dougong')" />
    <n-card class="card" :title="t('登录斗拱面板')">
      <!-- 访问频次超限（RATE_LIMITED scope=auth）：页面级倒计时，与账户锁定文案可区分（PageSpec 5.2） -->
      <n-alert v-if="rateLimitAlert !== null" type="warning" class="rate-alert">{{ rateLimitAlert }}</n-alert>
      <n-form
        ref="formRef"
        :model="{ username, password, code, recoveryCode }"
        :rules="rules"
        label-placement="top"
        @keyup.enter="onKeyEnter"
      >
        <n-form-item :label="t('用户名')" path="username">
          <n-input
            ref="usernameInput"
            v-model:value="username"
            :disabled="inTotpStage || inPasskeyStage"
            :placeholder="t('用户名')"
          />
        </n-form-item>

        <!-- 二因素步骤（选定方式后的第二步）：只保留当前步骤的动作与「返回重新登录」 -->
        <template v-if="inTotpStage">
          <n-form-item :label="t('TOTP 动态码')" path="code">
            <n-input
              v-model:value="code"
              :placeholder="t('6 位数字动态码')"
              maxlength="6"
              inputmode="numeric"
            />
          </n-form-item>
          <n-button
            type="primary"
            block
            attr-type="submit"
            :loading="submitting"
            :disabled="locked || rateLimited"
            @click="onSubmit"
          >
            {{ submitText }}
          </n-button>
          <div class="alt-actions">
            <n-button text @click="resetSecondStage">{{ t('返回重新登录') }}</n-button>
          </div>
        </template>
        <template v-else-if="inPasskeyStage">
          <n-button
            type="primary"
            block
            :loading="submitting"
            :disabled="locked || rateLimited"
            @click="onPasskeyVerify"
          >
            <n-icon :component="FingerPrintOutline" class="btn-icon" />
            {{ t('用 passkey 验证') }}
          </n-button>
          <p class="method-hint">{{ t('验证本机的指纹、面部或安全密钥') }}</p>
          <div class="alt-actions">
            <n-button text @click="resetSecondStage">{{ t('返回重新登录') }}</n-button>
          </div>
        </template>

        <!-- 登录方式（密码 / passkey 分段切换）；恢复码是恢复手段，不与登录方式并列 -->
        <template v-else-if="mode !== 'recovery'">
          <n-tabs
            v-if="supportsPasskey"
            :value="mode"
            type="segment"
            size="small"
            class="mode-tabs"
            @update:value="switchMode"
          >
            <n-tab-pane name="password" :tab="t('密码')">
              <n-form-item :label="t('密码')" path="password" class="pane-first">
                <n-input
                  v-model:value="password"
                  type="password"
                  show-password-on="click"
                  :placeholder="t('密码')"
                />
              </n-form-item>
              <n-button
                type="primary"
                block
                attr-type="submit"
                :loading="submitting"
                :disabled="locked || rateLimited"
                @click="onSubmit"
              >
                {{ submitText }}
              </n-button>
            </n-tab-pane>
            <n-tab-pane name="passkey" tab="passkey">
              <n-button
                type="primary"
                block
                :loading="submitting"
                :disabled="locked || rateLimited"
                class="pane-first"
                @click="onPasskeyLogin"
              >
                <n-icon :component="FingerPrintOutline" class="btn-icon" />
                {{ t('使用 passkey 登录') }}
              </n-button>
              <p class="method-hint">{{ t('验证本机的指纹、面部或安全密钥') }}</p>
            </n-tab-pane>
          </n-tabs>
          <template v-else>
            <n-form-item :label="t('密码')" path="password">
              <n-input
                v-model:value="password"
                type="password"
                show-password-on="click"
                :placeholder="t('密码')"
              />
            </n-form-item>
            <n-button
              type="primary"
              block
              attr-type="submit"
              :loading="submitting"
              :disabled="locked || rateLimited"
              @click="onSubmit"
            >
              {{ submitText }}
            </n-button>
          </template>
          <div class="recovery-entry">
            <n-button text @click="switchMode('recovery')">{{ t('登录遇到问题？用恢复码登录') }}</n-button>
          </div>
        </template>
        <!-- 恢复码登录（恢复手段）：passkey/动态码不可用时的兜底 -->
        <template v-else>
          <n-form-item :label="t('恢复码')" path="recovery">
            <n-input v-model:value="recoveryCode" :placeholder="t('如 1A2B-3C4D-5E6F-7G8H')" />
          </n-form-item>
          <n-button
            type="primary"
            block
            :loading="submitting"
            :disabled="locked || rateLimited"
            @click="onRecoveryLogin"
          >
            {{ t('登录') }}
          </n-button>
          <div class="recovery-entry">
            <n-button text @click="switchMode('password')">{{ t('返回密码登录') }}</n-button>
          </div>
        </template>
      </n-form>
      <p class="hint">{{ t('本面板不提供注册与找回密码；重置请使用命令行或联系其他管理员。') }}</p>
    </n-card>
  </div>
</template>

<style scoped>
.page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 18px;
}
.login-logo {
  width: 64px;
  height: 64px;
}
.card {
  width: 380px;
}
.rate-alert {
  margin-bottom: 12px;
}
.hint {
  margin: 12px 0 0;
  font-size: 12px;
  color: v-bind(hintColor);
}
.method-hint {
  margin: 8px 0 0;
  font-size: 12px;
  color: v-bind(hintColor);
}
/* 分段条与首格之间留呼吸，窗格自带的上内边距收掉 */
.mode-tabs {
  margin-top: 4px;
}
.mode-tabs :deep(.n-tab-pane) {
  padding-top: 12px;
}
.pane-first {
  margin-bottom: 12px;
}
.btn-icon {
  margin-right: 6px;
  font-size: 18px;
}
.alt-actions {
  margin-top: 10px;
}
/* 恢复码入口：安静的一行，与登录方式区分层级 */
.recovery-entry {
  margin-top: 10px;
}
</style>
