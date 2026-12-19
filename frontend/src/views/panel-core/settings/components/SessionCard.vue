<script setup lang="ts">
/**
 * Card 7 会话时长（v1.5 由只读透传改为可编辑，PageSpec panel-core admin 5.1；api D-P23）：
 * - 数据源 detail.session：运行中生效值 + 配置文件待生效值 pending + 环境变量锁定态；
 * - 编辑 = NInputNumber（正整数）+ 单位 NSelect（分钟/小时/天），初值=当前生效值换算
 *   「整数 + 能整除的最大单位」，初值不能整分换算时以分钟显示并标注「保存后将按分钟取整」；
 * - 前端预检（正整数、1 分钟..30 天、空闲 ≤ 绝对）任一不通过时「保存」禁用——服务端
 *   AUTH_012 fields 为最终判定；PANEL_013（环境变量锁定）/ PANEL_014（文件写入失败）
 *   由本 Card 页面级 NAlert 分流（不进拦截器公共文案）；
 * - 保存 = NPopconfirm 确认（确认前零请求）→ sessionUpdate（写配置文件、重启生效）→
 *   成功 toast（响应 pending=null 即幂等「会话时长未变化」）+ re-fetch configDetail；
 * - readonly：当前生效值/待生效值/锁定态说明全可见，输入禁用、无单位选择、无保存按钮。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { sessionUpdate } from '@/api/panel'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { usePanelStore } from '@/stores/panel'
import { CONFIG_EFFECT_MODE, dictItem } from '@/types/enums'
import type { PanelConfigDetail } from '@/types/panel'
import {
  SESSION_UNIT_OPTIONS,
  checkSessionDraft,
  formatSessionTimeout,
  pickSessionUnit,
  sessionSaveErrorText,
  sessionSaveToast,
  sessionSeconds
} from '@/types/panel'

const props = defineProps<{ detail: PanelConfigDetail }>()
const message = useMessage()
const authStore = useAuthStore()
const panelStore = usePanelStore()

const effectTag = computed(() => dictItem(CONFIG_EFFECT_MODE, props.detail.session.effectMode))
const lockedByEnv = computed(() => props.detail.session.lockedByEnv === true)
const pending = computed(() => props.detail.session.pending)

const unitOptions = computed<SelectOption[]>(() =>
  SESSION_UNIT_OPTIONS.map((u) => ({
    label: u.label,
    value: u.value
  }))
)

/** ---- 编辑草稿（初值随运行值变化时重置——重启生效后对齐新值） ---- */

interface Draft {
  value: number | null
  unitSeconds: number
}

const absoluteDraft = ref<Draft>({ value: 1, unitSeconds: 3600 })
const idleDraft = ref<Draft>({ value: 1, unitSeconds: 3600 })
/** 初值不能整分换算的取整标注（pickSessionUnit 判定；用户改动该输入后即消失） */
const initialRounding = ref({ absolute: false, idle: false })
const roundingTouched = ref({ absolute: false, idle: false })

function resetDrafts(): void {
  const a = pickSessionUnit(props.detail.session.absoluteTimeout)
  const i = pickSessionUnit(props.detail.session.idleTimeout)
  absoluteDraft.value = { value: a.value, unitSeconds: a.unitSeconds }
  idleDraft.value = { value: i.value, unitSeconds: i.unitSeconds }
  initialRounding.value = { absolute: a.roundingNeeded, idle: i.roundingNeeded }
  roundingTouched.value = { absolute: false, idle: false }
}
watch(() => props.detail.session.absoluteTimeout, resetDrafts, { immediate: true })
watch(() => props.detail.session.idleTimeout, resetDrafts)

const absoluteSeconds = computed(() =>
  absoluteDraft.value.value === null
    ? null
    : sessionSeconds(absoluteDraft.value.value, absoluteDraft.value.unitSeconds)
)
const idleSeconds = computed(() =>
  idleDraft.value.value === null
    ? null
    : sessionSeconds(idleDraft.value.value, idleDraft.value.unitSeconds)
)

const check = computed(() => checkSessionDraft(absoluteSeconds.value, idleSeconds.value))

/** 「保存」初始禁用，修改任一输入后可用（PageSpec Card 7 交互流 1） */
const dirty = ref(false)

function onAbsoluteValue(v: number | null): void {
  absoluteDraft.value = { ...absoluteDraft.value, value: v }
  dirty.value = true
  roundingTouched.value = { ...roundingTouched.value, absolute: true }
}
function onAbsoluteUnit(v: number): void {
  absoluteDraft.value = { ...absoluteDraft.value, unitSeconds: v }
  dirty.value = true
  roundingTouched.value = { ...roundingTouched.value, absolute: true }
}
function onIdleValue(v: number | null): void {
  idleDraft.value = { ...idleDraft.value, value: v }
  dirty.value = true
  roundingTouched.value = { ...roundingTouched.value, idle: true }
}
function onIdleUnit(v: number): void {
  idleDraft.value = { ...idleDraft.value, unitSeconds: v }
  dirty.value = true
  roundingTouched.value = { ...roundingTouched.value, idle: true }
}

const absoluteRoundingNote = computed(
  () => initialRounding.value.absolute && !roundingTouched.value.absolute
)
const idleRoundingNote = computed(
  () => initialRounding.value.idle && !roundingTouched.value.idle
)

const saveDisabled = computed(
  () => lockedByEnv.value || !dirty.value || !check.value.canSave
)

/** ---- 保存（触发 → NPopconfirm 确认 → sessionUpdate → 反馈；确认前零请求） ---- */

const saving = ref(false)
const errorText = ref<string | null>(null)

async function onConfirmSave(): Promise<void> {
  if (saveDisabled.value || absoluteSeconds.value === null || idleSeconds.value === null) return
  saving.value = true
  errorText.value = null
  try {
    const res = await sessionUpdate({
      absoluteTimeout: absoluteSeconds.value,
      idleTimeout: idleSeconds.value
    })
    const toast = sessionSaveToast(res.session.pending)
    if (toast.kind === 'success') message.success(toast.text)
    else message.info(toast.text)
    // 统一 re-fetch：页面级「会话时长已修改」横幅与 Card 内待生效值随 detail 刷新出现
    await panelStore.loadConfig()
  } catch (err) {
    const errObj = err as { code?: unknown; data?: unknown }
    const text = sessionSaveErrorText(errObj)
    if (text !== null) {
      if (errObj.code === 'PANEL_014') {
        // 带 data.reason 时用占位符重新组装，保证英文界面也能翻译
        const data = errObj.data
        const reason =
          typeof data === 'object' && data !== null && 'reason' in data
            ? (data as { reason?: unknown }).reason
            : null
        errorText.value =
          typeof reason === 'string' && reason !== ''
            ? t('配置文件写入失败：{reason}', { reason })
            : t('配置文件写入失败，请稍后重试')
      } else {
        errorText.value = text
      }
    }
    // 其余（AUTH_012 逐字段 / 网络等）已由拦截器统一提示；输入保留可修正后重试
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-card :title="t('会话时长')">
    <template #header-extra>
      <n-tag :type="effectTag.tag" size="small" :bordered="false">{{ effectTag.label }}</n-tag>
    </template>

    <!-- 当前生效值（两角色可见；运行中生效值按人类可读单位展示） -->
    <n-descriptions label-placement="left" :column="1" bordered size="small" style="max-width: 560px">
      <n-descriptions-item :label="t('当前生效值 · 绝对过期时长')">
        {{ formatSessionTimeout(detail.session.absoluteTimeout) }}
      </n-descriptions-item>
      <n-descriptions-item :label="t('当前生效值 · 空闲超时时长')">
        {{ formatSessionTimeout(detail.session.idleTimeout) }}
      </n-descriptions-item>
    </n-descriptions>

    <!-- 待重启生效值（与当前生效值并呈；重启后随 pending=null 自动消失） -->
    <n-alert
      v-if="pending !== null"
      type="warning"
      :closable="false"
      style="margin-top: 12px"
      :title="t('会话时长已修改，重启服务后生效')"
    >
      {{ t('已保存，重启服务后生效：绝对过期 {absolute}，空闲超时 {idle}', { absolute: formatSessionTimeout(pending.absoluteTimeout), idle: formatSessionTimeout(pending.idleTimeout) }) }}
    </n-alert>

    <!-- 环境变量锁定态：输入禁用 + 说明（写入口 PANEL_013；两角色同等可见） -->
    <n-alert
      v-if="lockedByEnv"
      type="info"
      :closable="false"
      style="margin-top: 12px"
      :title="t('会话时长由服务启动环境变量指定，无法在页面修改')"
    >
      {{ t('请在服务环境中修改后重启面板') }}
    </n-alert>

    <!-- 编辑区（readonly：输入禁用、不渲染单位选择、无保存按钮） -->
    <div class="edit-grid" style="margin-top: 12px">
      <div class="edit-item">
        <div class="edit-label">{{ t('绝对过期时长') }}</div>
        <div class="edit-inputs">
          <n-input-number
            :value="absoluteDraft.value"
            :min="1"
            :precision="0"
            :disabled="!authStore.isAdmin || lockedByEnv"
            style="width: 160px"
            @update:value="onAbsoluteValue"
          />
          <n-select
            v-if="authStore.isAdmin"
            :value="absoluteDraft.unitSeconds"
            :options="unitOptions"
            :disabled="lockedByEnv"
            style="width: 110px"
            @update:value="onAbsoluteUnit"
          />
          <span v-else class="unit-text">{{ absoluteDraft.unitSeconds === 86400 ? t('天') : absoluteDraft.unitSeconds === 3600 ? t('小时') : t('分钟') }}</span>
        </div>
        <p v-if="check.absoluteHint !== null" class="field-error">{{ check.absoluteHint }}</p>
        <p v-else-if="absoluteRoundingNote" class="field-note">{{ t('保存后将按分钟取整') }}</p>
      </div>
      <div class="edit-item">
        <div class="edit-label">{{ t('空闲超时时长') }}</div>
        <div class="edit-inputs">
          <n-input-number
            :value="idleDraft.value"
            :min="1"
            :precision="0"
            :disabled="!authStore.isAdmin || lockedByEnv"
            style="width: 160px"
            @update:value="onIdleValue"
          />
          <n-select
            v-if="authStore.isAdmin"
            :value="idleDraft.unitSeconds"
            :options="unitOptions"
            :disabled="lockedByEnv"
            style="width: 110px"
            @update:value="onIdleUnit"
          />
          <span v-else class="unit-text">{{ idleDraft.unitSeconds === 86400 ? t('天') : idleDraft.unitSeconds === 3600 ? t('小时') : t('分钟') }}</span>
        </div>
        <p v-if="check.idleHint !== null" class="field-error">{{ check.idleHint }}</p>
        <p v-else-if="idleRoundingNote" class="field-note">{{ t('保存后将按分钟取整') }}</p>
      </div>
    </div>

    <!-- PANEL_013 / PANEL_014 页面级 NAlert（输入保留可修正后重试） -->
    <n-alert
      v-if="errorText !== null"
      type="error"
      :closable="false"
      style="margin-top: 12px"
      :title="t('保存失败')"
    >
      {{ errorText }}
    </n-alert>

    <!-- 保存：NPopconfirm 只做说明与确认，确认前不发起任何请求（确认类按钮不自带执行） -->
    <div v-if="authStore.isAdmin && !lockedByEnv" class="actions">
      <n-popconfirm @positive-click="onConfirmSave">
        {{ t('保存后需重启面板服务才生效。确认保存？') }}
        <template #trigger>
          <n-button type="primary" :disabled="saveDisabled" :loading="saving">{{ t('保存') }}</n-button>
        </template>
      </n-popconfirm>
    </div>

    <p class="hint">
      {{ t('登录后最长保持登录的时间与无操作多久需重新登录。修改后重启生效；调小会让已超出新时长的登录失效，调大不影响已登录的会话。也可以直接编辑面板配置文件中的会话两项后重启。') }}
    </p>
  </n-card>
</template>

<style scoped>
.edit-grid {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-width: 560px;
}
.edit-label {
  font-size: 13px;
  opacity: 0.75;
  margin-bottom: 4px;
}
.edit-inputs {
  display: flex;
  gap: 8px;
  align-items: center;
}
.unit-text {
  font-size: 12px;
  opacity: 0.65;
}
.field-error {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--dg-stop);
}
.field-note {
  margin: 4px 0 0;
  font-size: 12px;
  opacity: 0.65;
}
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 12px;
}
.hint {
  margin: 12px 0 0;
  font-size: 12px;
  opacity: 0.65;
}
</style>
