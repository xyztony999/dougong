<script setup lang="ts">
/**
 * sshd jail 参数表单 / 只读展示（PageSpec admin 4.3.3 / readonly 4.3；api §4.3）：
 * 5 参数：enabled（NSwitch）、maxretry（1–20）、findtime / bantime（60–31536000 秒）、ignoreip（IPv4/IPv6/CIDR；
 * ≤64 项；空数组=不写该键）。只读视角以 NDescriptions 展示（无表单控件与「保存」按钮，负空间）。
 * admin 保存：本地校验 → 仅提交与当前生效值不同的键（diff；空对象不发请求）→ 两步强确认 →
 * 成功用 result.params 重置表单并重拉 jail / status / bans；SEC_007/008/010 通用回滚提示 + 刷新。
 */
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { t } from '@/i18n'
import { securityJailUpdate } from '@/api/security'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import type { JailParams, JailUpdateResult } from '@/types/security'
import { diffJailParams, jailEnabledTag, validateJailForm } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from './DangerConfirmModal.vue'

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))

const action = useSecurityAction()

function defaultParams(): JailParams {
  return { enabled: false, maxretry: 5, findtime: 600, bantime: 600, ignoreip: [] }
}

function cloneParams(p: JailParams): JailParams {
  return { ...p, ignoreip: [...p.ignoreip] }
}

const base = ref<JailParams>(defaultParams())
const form = reactive<JailParams>(defaultParams())
const errors = reactive<Record<string, string>>({})

function clearErrors(): void {
  for (const key of Object.keys(errors)) delete errors[key]
}

function resetFromJail(): void {
  const p = store.jail?.params ?? null
  const parsed = p !== null ? cloneParams(p) : defaultParams()
  base.value = cloneParams(parsed)
  Object.assign(form, cloneParams(parsed))
  clearErrors()
}

watch(
  () => store.jail,
  (v) => {
    if (v !== null && v.installed && v.params !== null) resetFromJail()
  },
  { immediate: true }
)

const params = computed<JailParams | null>(() => store.jail?.params ?? null)
const enabledTag = computed(() => jailEnabledTag(params.value?.enabled ?? null))

function refresh(): void {
  void store.loadJail()
  void store.loadFail2banStatus()
  void store.loadBans()
}

function onSubmit(): void {
  clearErrors()
  const localErrors = validateJailForm(form)
  for (const [k, v] of Object.entries(localErrors)) errors[k] = v
  if (Object.keys(localErrors).length > 0) return
  const diff = diffJailParams(base.value, form)
  if (Object.keys(diff).length === 0) {
    action.message.info(t('未修改任何参数'))
    return
  }
  void action.runWrite<JailUpdateResult>({
    title: t('确认保存 sshd jail 参数'),
    submit: (confirmDanger) =>
      securityJailUpdate({
        params: diff,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    formErrors: errors,
    onSuccess: async (res) => {
      if (!res.changed) {
        action.message.info(t('sshd jail 参数没有变化'))
      } else {
        action.message.success(t('sshd jail 参数已保存，fail2ban 已重启'))
        if (res.backupFile !== null) {
          action.message.info(t('已备份到 {file}', { file: res.backupFile }))
        }
      }
      base.value = cloneParams(res.params)
      Object.assign(form, cloneParams(res.params))
      await store.loadJail()
      await store.loadFail2banStatus()
      await store.loadBans()
    },
    refresh: async () => {
      await store.loadJail()
      await store.loadFail2banStatus()
    }
  })
}

onMounted(() => {
  if (store.jail === null && !store.jailLoading) void store.loadJail()
})
</script>

<template>
  <n-card :title="t('sshd jail 参数')" size="small">
    <template #header-extra>
      <n-button size="small" :loading="store.jailLoading" @click="refresh">{{ t('刷新') }}</n-button>
    </template>

    <n-alert v-if="store.jailError !== null" type="error">
      {{ store.jailError.message }}
      <span class="sec-alert-action">
        <n-button size="small" @click="refresh">{{ t('重试') }}</n-button>
      </span>
    </n-alert>

    <n-spin v-else :show="store.jailLoading">
      <template v-if="store.jail !== null">
        <n-alert v-if="!store.jail.installed || params === null" type="info" :show-icon="true">
          {{ t('fail2ban 未安装，无法配置 sshd jail。') }}
        </n-alert>

        <template v-else>
          <n-alert v-if="!store.jail.managedFileExists" type="info" class="sec-block-gap">
            {{ t('受管文件还没有写入，当前显示的是默认值；保存后会写入受管文件。') }}
          </n-alert>
          <div class="sec-muted sec-block-gap sec-mono">
            {{ t('写入位置：{file}', { file: store.jail.managedFile }) }}
          </div>

          <!-- admin 编辑表单 -->
          <n-form v-if="canManage" label-placement="top" :show-feedback="true">
            <n-grid cols="1 s:2 m:3" :x-gap="16">
              <n-form-item-gi :label="t('启用 sshd jail')" path="enabled">
                <n-switch v-model:value="form.enabled" />
              </n-form-item-gi>

              <n-form-item-gi
                :label="t('最大失败次数')"
                path="maxretry"
                :feedback="errors.maxretry ?? undefined"
                :validation-status="errors.maxretry ? 'error' : undefined"
              >
                <n-input-number v-model:value="form.maxretry" :min="1" :max="20" :precision="0" />
              </n-form-item-gi>

              <n-form-item-gi
                :label="t('统计窗口（秒）')"
                path="findtime"
                :feedback="errors.findtime ?? undefined"
                :validation-status="errors.findtime ? 'error' : undefined"
              >
                <n-input-number v-model:value="form.findtime" :min="60" :max="31536000" :precision="0" />
                <div class="sec-hint">{{ t('在这段时间内失败次数达到上限即封禁该 IP。') }}</div>
              </n-form-item-gi>

              <n-form-item-gi
                :label="t('封禁时长（秒）')"
                path="bantime"
                :feedback="errors.bantime ?? undefined"
                :validation-status="errors.bantime ? 'error' : undefined"
              >
                <n-input-number v-model:value="form.bantime" :min="60" :max="31536000" :precision="0" />
                <div class="sec-hint">{{ t('不接受 -1 永久封禁。') }}</div>
              </n-form-item-gi>

              <n-form-item-gi
                :label="t('忽略的 IP / 网段')"
                path="ignoreip"
                :feedback="errors.ignoreip ?? undefined"
                :validation-status="errors.ignoreip ? 'error' : undefined"
              >
                <n-dynamic-tags v-model:value="form.ignoreip" />
                <div class="sec-hint">
                  {{ t('每项为 IPv4 / IPv6 地址或 CIDR，例如 203.0.113.10 或 203.0.113.10/32；最多 64 项；留空表示不写入 ignoreip。') }}
                </div>
              </n-form-item-gi>
            </n-grid>
          </n-form>

          <!-- readonly 只读展示 -->
          <n-descriptions v-else :column="2" label-placement="left" size="small" bordered>
            <n-descriptions-item :label="t('启用 sshd jail')">
              <n-tag v-if="enabledTag !== null" size="small" :type="enabledTag.tag">
                {{ enabledTag.label }}
              </n-tag>
              <span v-else>—</span>
            </n-descriptions-item>
            <n-descriptions-item :label="t('最大失败次数')">
              <span class="sec-mono">{{ params.maxretry }}</span>
            </n-descriptions-item>
            <n-descriptions-item :label="t('统计窗口（秒）')">
              <span class="sec-mono">{{ params.findtime }}</span>
            </n-descriptions-item>
            <n-descriptions-item :label="t('封禁时长（秒）')">
              <span class="sec-mono">{{ params.bantime }}</span>
            </n-descriptions-item>
            <n-descriptions-item :label="t('忽略的 IP / 网段')" :span="2">
              <template v-if="params.ignoreip.length > 0">
                <n-tag v-for="ip in params.ignoreip" :key="ip" size="small" class="sec-inline-tag">
                  {{ ip }}
                </n-tag>
              </template>
              <span v-else>{{ t('未设置') }}</span>
            </n-descriptions-item>
          </n-descriptions>

          <div v-if="canManage" class="sec-form-footer">
            <n-button
              type="primary"
              :loading="action.submitting.value"
              :disabled="action.submitting.value"
              @click="onSubmit"
            >
              {{ t('保存') }}
            </n-button>
          </div>
        </template>
      </template>
    </n-spin>

    <DangerConfirmModal
      :state="action.confirmState"
      @confirm="action.confirmExecute"
      @cancel="action.cancelConfirm"
      @after-leave="action.resetConfirmState"
    />
  </n-card>
</template>

<style scoped>
.sec-block-gap {
  margin-bottom: 10px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
.sec-hint {
  width: 100%;
  margin-top: 4px;
  color: var(--dg-text-3);
  font-size: 12px;
  line-height: 1.5;
}
.sec-inline-tag {
  margin-right: 6px;
}
.sec-form-footer {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
</style>
