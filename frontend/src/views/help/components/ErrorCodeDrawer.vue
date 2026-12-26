<script setup lang="ts">
/**
 * 错误码详情 Drawer（PageSpec admin/readonly 4.4.2；?code=<CODE> 驱动，宽 560px / 窄屏 100%）：
 * 打开条件 = 父级 query.code 非空；按 code 大小写不敏感精确查找，未命中显示未找到态（不关 Drawer、
 * 不报错）。头部 code（等宽）+ 当前语言固定文案 + family / module 标签；固定文案区块同时展示
 * messageZh 与 messageEn（FR-16 中英固定文案）；含义 / 触发原因 / 处理建议按 currentLang；
 * 相关接口空数组显示「—」；操作「复制错误码」（成功 1.5s「已复制」；失败选中文本并提示手动复制）、
 * 「关闭」；关闭按钮 / Esc / 遮罩 → 父级只移除 code query（保留筛选）。不展示 order / schemaVersion。
 */
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { CloseOutline } from '@vicons/ionicons5'
import { t, currentLang } from '@/i18n'
import {
  findHelpErrorCode,
  helpErrorMessage,
  helpErrorMeaning,
  helpErrorSuggestion,
  helpErrorTrigger
} from '@/types/help'
import type { HelpErrorCodeCatalog, HelpErrorCodeEntry } from '@/types/help'
import {
  HELP_COPY_FEEDBACK_MS,
  HELP_DRAWER_NARROW_BREAKPOINT,
  HELP_DRAWER_WIDTH,
  selectElementText,
  writeHelpClipboard
} from '../helpUtils'

const props = defineProps<{
  show: boolean
  code: string
  catalog: HelpErrorCodeCatalog
}>()
const emit = defineEmits<{ close: [] }>()

const showModel = computed({
  get: () => props.show,
  set: (value: boolean) => {
    if (!value) emit('close')
  }
})

const entry = computed(() => findHelpErrorCode(props.catalog, props.code))
const displayCode = computed(() => entry.value?.code ?? props.code)

function messageFor(item: HelpErrorCodeEntry): string {
  return helpErrorMessage(item, currentLang.value)
}
function meaningFor(item: HelpErrorCodeEntry): string {
  return helpErrorMeaning(item, currentLang.value)
}
function triggerFor(item: HelpErrorCodeEntry): string {
  return helpErrorTrigger(item, currentLang.value)
}
function suggestionFor(item: HelpErrorCodeEntry): string {
  return helpErrorSuggestion(item, currentLang.value)
}

const codeEl = ref<HTMLElement | null>(null)
const copied = ref(false)
const copyFailed = ref(false)
let copyTimer: number | undefined

function clearCopyTimer(): void {
  if (copyTimer !== undefined) {
    window.clearTimeout(copyTimer)
    copyTimer = undefined
  }
}

watch(
  () => props.code,
  () => {
    clearCopyTimer()
    copied.value = false
    copyFailed.value = false
  }
)

async function onCopy(): Promise<void> {
  const ok = await writeHelpClipboard(displayCode.value)
  if (ok) {
    copyFailed.value = false
    copied.value = true
    clearCopyTimer()
    copyTimer = window.setTimeout(() => {
      copyTimer = undefined
      copied.value = false
    }, HELP_COPY_FEEDBACK_MS)
  } else {
    copied.value = false
    selectElementText(codeEl.value)
    copyFailed.value = true
  }
}

function close(): void {
  emit('close')
}

const drawerWidth = ref<number | string>(HELP_DRAWER_WIDTH)
function syncWidth(): void {
  if (typeof window === 'undefined') return
  drawerWidth.value =
    window.innerWidth <= HELP_DRAWER_NARROW_BREAKPOINT ? '100%' : HELP_DRAWER_WIDTH
}

onMounted(() => {
  syncWidth()
  if (typeof window !== 'undefined') window.addEventListener('resize', syncWidth)
})

onUnmounted(() => {
  clearCopyTimer()
  if (typeof window !== 'undefined') window.removeEventListener('resize', syncWidth)
})
</script>

<template>
  <n-drawer v-model:show="showModel" placement="right" :width="drawerWidth">
    <n-drawer-content :native-scrollbar="false">
      <template #header>
        <div class="help-err-drawer-head">
          <span ref="codeEl" class="help-err-drawer-code">{{ displayCode }}</span>
          <n-button
            quaternary
            circle
            size="small"
            class="help-err-drawer-close"
            :aria-label="t('关闭错误码详情')"
            @click="close"
          >
            <template #icon>
              <n-icon :component="CloseOutline" />
            </template>
          </n-button>
        </div>
      </template>

      <template v-if="entry !== null">
        <div class="help-err-drawer-tags">
          <n-tag size="small" :bordered="false">{{ entry.family }}</n-tag>
          <n-tag size="small" :bordered="false">{{ entry.module }}</n-tag>
        </div>
        <p class="help-err-drawer-message">{{ messageFor(entry) }}</p>

        <section class="help-err-section">
          <h3 class="help-err-section-title">{{ t('固定文案') }}</h3>
          <div class="help-err-fixed-row">{{ t('中文：{text}', { text: entry.messageZh }) }}</div>
          <div class="help-err-fixed-row">{{ t('English：{text}', { text: entry.messageEn }) }}</div>
          <p class="help-err-note">{{ t('固定文案取自错误码注册表，与面板返回一致。') }}</p>
        </section>

        <section class="help-err-section">
          <h3 class="help-err-section-title">{{ t('含义') }}</h3>
          <p class="help-err-text">{{ meaningFor(entry) }}</p>
        </section>

        <section class="help-err-section">
          <h3 class="help-err-section-title">{{ t('触发原因') }}</h3>
          <p class="help-err-text">{{ triggerFor(entry) }}</p>
        </section>

        <section class="help-err-section">
          <h3 class="help-err-section-title">{{ t('处理建议') }}</h3>
          <p class="help-err-text">{{ suggestionFor(entry) }}</p>
        </section>

        <section class="help-err-section">
          <h3 class="help-err-section-title">{{ t('相关接口') }}</h3>
          <div v-if="entry.relatedInterfaces.length === 0" class="help-err-note">—</div>
          <div v-for="iface in entry.relatedInterfaces" :key="iface" class="help-err-iface">
            {{ iface }}
          </div>
        </section>

        <div class="help-err-actions">
          <n-button size="small" @click="onCopy">
            {{ copied ? t('已复制') : t('复制错误码') }}
          </n-button>
          <n-button size="small" @click="close">{{ t('关闭') }}</n-button>
          <span class="help-copy-status" role="status" aria-live="polite">
            {{ copyFailed ? t('复制失败，已选中内容，请手动复制。') : '' }}
          </span>
        </div>
      </template>

      <n-result
        v-else
        status="404"
        :title="t('没有找到错误码「{code}」', { code: props.code })"
        :description="t('请检查错误码是否完整，或者关闭后在列表里按关键词查找。')"
      >
        <template #footer>
          <n-button size="small" @click="close">{{ t('关闭') }}</n-button>
        </template>
      </n-result>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.help-err-drawer-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
}
.help-err-drawer-code {
  font-family: var(--dg-font-mono);
  font-size: 18px;
  font-weight: 600;
  color: var(--dg-primary);
  user-select: all;
  word-break: break-all;
}
.help-err-drawer-close {
  flex: none;
}
.help-err-drawer-tags {
  display: flex;
  gap: 6px;
  margin-bottom: 8px;
}
.help-err-drawer-message {
  margin: 0 0 16px;
  font-size: 15px;
  font-weight: 600;
}
.help-err-section {
  margin-bottom: 16px;
}
.help-err-section-title {
  margin: 0 0 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--dg-text-3);
}
.help-err-text {
  margin: 0;
  font-size: 14px;
  line-height: 1.6;
}
.help-err-fixed-row {
  font-size: 13px;
  padding: 4px 0;
  border-bottom: 1px solid var(--dg-line);
  word-break: break-word;
}
.help-err-note {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--dg-text-3);
}
.help-err-iface {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  padding: 2px 0;
  word-break: break-all;
}
.help-err-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding-top: 12px;
  border-top: 1px solid var(--dg-line);
}
.help-copy-status {
  font-size: 12px;
  color: var(--dg-warn);
}
</style>
