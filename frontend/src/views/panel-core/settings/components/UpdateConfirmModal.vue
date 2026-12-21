<script setup lang="ts">
/**
 * 安装 / 回退强确认框（PageSpec panel-core v1.14 Card 8「按钮与交互流」；api D-P32 / D-P34）。
 * NModal 宽 520px：汇总说明 + NInput 输入目标版本号（去首尾空白、可带前导 v；与目标不一致时确认按钮禁用；
 * 不提供「不再询问」）→ updateInstall / updateRollback {version} → 成功：关闭 + emit('submitted')，
 * 页面进入重启等待遮罩。
 * 错误处置（PageSpec「安装 / 回滚确认框的错误处置」）：PANEL_022 → 输入框字段错误（不关闭）；
 * PANEL_018 / PANEL_023 → warning 并关闭、刷新 Card；PANEL_025 → 不可回滚提示 + 变更清单，确认框保留供查看；
 * PANEL_021 → 逐项展示不满足的环境条件，保留；PANEL_024 →「…面板继续以当前版本运行：{reason}」并关闭；
 * PANEL_017 → warning + 关闭 + 重拉状态；PANEL_016 → warning + 关闭 + 重拉配置。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { ApiError } from '@/api/http'
import { updateInstall, updateRollback } from '@/api/panel'
import { t } from '@/i18n'
import { usePanelStore } from '@/stores/panel'
import {
  PANEL_UPDATE_ERROR_TEXT,
  panelDataEnvProblems,
  panelDataMigrations,
  panelDataReason,
  updateEnvProblems,
  updateMigrationsText,
  versionInputMatches,
  type PanelUpdateStatusData
} from '@/types/panel'

const props = defineProps<{
  mode: 'install' | 'rollback'
  status: PanelUpdateStatusData | null
}>()

const emit = defineEmits<{
  /** 已提交成功（页面进入重启等待） */
  (e: 'submitted'): void
  /** 需要刷新 Card（状态 / 配置） */
  (e: 'refresh'): void
}>()

const show = defineModel<boolean>('show', { default: false })

const panelStore = usePanelStore()
const message = useMessage()

const versionInput = ref('')
const submitting = ref(false)
/** 输入框字段错误（PANEL_022） */
const fieldError = ref<string | null>(null)
/** 确认框内联提示（PANEL_021 环境条件 / PANEL_025 不可回滚——确认框保留供查看） */
const inlineError = ref<{ text: string; lines: string[] } | null>(null)

watch(show, (open) => {
  if (open) {
    versionInput.value = ''
    fieldError.value = null
    inlineError.value = null
    submitting.value = false
  }
})

const isInstall = computed(() => props.mode === 'install')
const target = computed<string | null>(() =>
  isInstall.value ? (props.status?.staged?.version ?? null) : (props.status?.previous?.version ?? null)
)
const currentVersion = computed(() => props.status?.currentVersion ?? '')

const title = computed(() =>
  isInstall.value
    ? t('安装并重启 — {version}', { version: target.value ?? '' })
    : t('回退到上一版 — {version}', { version: target.value ?? '' })
)

const summary = computed(() =>
  isInstall.value
    ? t(
        '当前版本 {from} → 目标版本 {to}。提交后约 5 秒内面板自动重启，页面会短暂无法访问；新版本未能启动时自动回退到当前版本。',
        { from: currentVersion.value, to: target.value ?? '' }
      )
    : t('回退后数据保持现状、不降级。提交后约 5 秒内面板自动重启；未能启动时自动换回当前版本。')
)

const matched = computed(() => versionInputMatches(versionInput.value, target.value))
const confirmLabel = computed(() => (isInstall.value ? t('安装') : t('回退')))
const placeholder = computed(() => t('输入版本号 {version}', { version: target.value ?? '' }))

/** 环境预检不满足项（PANEL_021 前端预判：进入确认框即逐项说明，确认按钮同时禁用） */
const envProblems = computed(() => updateEnvProblems(props.status?.envCheck))

function onInput(v: string): void {
  versionInput.value = v
  fieldError.value = null
}

function close(): void {
  show.value = false
}

function onCloseWithRefresh(): void {
  close()
  emit('refresh')
}

async function onSubmit(): Promise<void> {
  if (!matched.value || submitting.value || target.value === null) return
  submitting.value = true
  fieldError.value = null
  inlineError.value = null
  try {
    const res = isInstall.value
      ? await updateInstall({ version: versionInput.value.trim() })
      : await updateRollback({ version: versionInput.value.trim() })
    close()
    panelStore.beginRestartWait(res.toVersion, props.mode)
    emit('submitted')
  } catch (err) {
    if (!(err instanceof ApiError)) return
    switch (err.code) {
      case 'PANEL_022':
        // 字段错误，确认框不关闭
        fieldError.value = PANEL_UPDATE_ERROR_TEXT.PANEL_022
        return
      case 'PANEL_021':
        inlineError.value = {
          text: PANEL_UPDATE_ERROR_TEXT.PANEL_021,
          lines: panelDataEnvProblems(err.data).map((p) => (p.reason === null ? p.label : `${p.label}：${p.reason}`))
        }
        return
      case 'PANEL_025':
        inlineError.value = {
          text: PANEL_UPDATE_ERROR_TEXT.PANEL_025,
          lines: updateMigrationsText(panelDataMigrations(err.data))
        }
        return
      case 'PANEL_018':
      case 'PANEL_023':
      case 'PANEL_017':
        message.warning(PANEL_UPDATE_ERROR_TEXT[err.code])
        onCloseWithRefresh()
        return
      case 'PANEL_024': {
        const reason = panelDataReason(err.data)
        message.warning(
          reason === null
            ? PANEL_UPDATE_ERROR_TEXT.PANEL_024
            : t('面板程序替换失败，已恢复原状，面板继续以当前版本运行：{reason}', { reason })
        )
        onCloseWithRefresh()
        return
      }
      case 'PANEL_016':
        message.warning(PANEL_UPDATE_ERROR_TEXT.PANEL_016)
        onCloseWithRefresh()
        return
      default:
        // AUTH_012 等由拦截器统一提示
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="title"
    style="width: 520px"
    :mask-closable="!submitting"
    :closable="!submitting"
  >
    <p class="summary">{{ summary }}</p>

    <!-- 环境预检不满足项（前端预判；服务端 PANEL_021 为权威） -->
    <n-alert v-if="envProblems.length > 0" type="error" class="inline">
      {{ PANEL_UPDATE_ERROR_TEXT.PANEL_021 }}
      <ul class="lines">
        <li v-for="p in envProblems" :key="p.key">
          {{ p.reason === null ? p.label : `${p.label}：${p.reason}` }}
        </li>
      </ul>
    </n-alert>

    <n-form label-placement="top" @submit.prevent>
      <n-form-item
        :label="t('目标版本号')"
        :validation-status="fieldError !== null ? 'error' : undefined"
        :feedback="fieldError ?? undefined"
      >
        <n-input
          :value="versionInput"
          :placeholder="placeholder"
          :disabled="submitting"
          class="mono"
          @update:value="onInput"
        />
      </n-form-item>
    </n-form>

    <n-alert v-if="inlineError !== null" :type="inlineError.lines.length > 0 ? 'error' : 'warning'" class="inline">
      {{ inlineError.text }}
      <ul v-if="inlineError.lines.length > 0" class="lines">
        <li v-for="(line, i) in inlineError.lines" :key="i">{{ line }}</li>
      </ul>
    </n-alert>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="submitting" @click="close">{{ t('取消') }}</n-button>
        <n-button
          type="primary"
          :disabled="!matched || envProblems.length > 0"
          :loading="submitting"
          @click="onSubmit"
        >
          {{ confirmLabel }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.summary {
  margin: 0 0 14px;
  line-height: 1.6;
}
.inline {
  margin-bottom: 12px;
}
.lines {
  margin: 6px 0 0;
  padding-left: 18px;
}
.mono {
  font-family: var(--dg-font-mono);
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
