<script setup lang="ts">
/**
 * 登录后新版本提醒弹窗（PageSpec panel-core admin v1.16 第 7 节「登录后新版本提醒」；
 * 前端契约 panel-core-frontend-contract.md v1.1 §11.7；api-panel-core.md v3.12 D-P37/D-P38）。
 * 单实例挂在 MainLayout 根级：显示由 panelStore.loginUpdateNotice !== null 驱动（仅管理员登录后
 * 自动检查发现新版本时置值；只读与自定义角色不触发、不弹窗）。
 * - 标题「发现新版本」+ 新版本号；当前版本 → 新版本对照；
 * - 发布说明按不可信输入纯文本渲染（{{ }} + white-space: pre-wrap，禁止 v-html / 不解析 Markdown），
 *   可滚动区域（max-height 240px）+ tabindex 键盘可滚动；截断提示 / 空发布说明兜底；
 * - 「在 GitHub 查看」仅 releaseUrl 为 https 合法地址时渲染（新窗口 + rel="noopener noreferrer"，不关闭弹窗）；
 * - 「开始更新」仅 canDownload=true 可用：关闭弹窗 → 置自动下载标记 → 跳 /settings?tab=update；
 *   canDownload=false 时禁用 + 提示「需先在设置页开启在线更新」+「前往设置页」仅跳转不置标记；
 * - 「稍后」/ ESC / 遮罩 / 关闭按钮等价：仅关闭本次（不写偏好与本地存储，不做「跳过此版本」）；
 * - 无障碍：n-modal preset=card 自带 role="dialog" aria-modal="true" + 焦点移入 / 循环 / 还原
 *   （Naive FocusTrap），aria-labelledby 指向标题元素；三主题 × 暗 / 亮沿用 var(--dg-*) 令牌。
 */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { t } from '@/i18n'
import { usePanelStore } from '@/stores/panel'
import { releaseLinkAvailable } from '@/types/panel'

const router = useRouter()
const panelStore = usePanelStore()

const notice = computed(() => panelStore.loginUpdateNotice)

/** v-model:show 桥接：external 置 false（ESC / 遮罩 / 关闭按钮）与「稍后」等价，仅关闭本次 */
const visible = computed<boolean>({
  get: () => notice.value !== null,
  set: (value: boolean) => {
    if (!value) panelStore.dismissLoginUpdateNotice()
  }
})

const currentVersion = computed(() => notice.value?.currentVersion ?? '')
const latestVersion = computed(() => notice.value?.latestVersion ?? '')
const notes = computed(() => {
  const raw = notice.value?.releaseNotes
  return typeof raw === 'string' ? raw : ''
})
const hasNotes = computed(() => notes.value.trim() !== '')
const truncated = computed(() => notice.value?.releaseNotesTruncated === true)
const releaseUrl = computed(() => releaseLinkAvailable(notice.value?.releaseUrl))
const canDownload = computed(() => notice.value?.canDownload === true)

/** 主按钮「开始更新」：关闭弹窗 → 置自动下载标记 → 跳转设置页「更新与升级」标签 */
function onStartUpdate(): void {
  if (!canDownload.value) return
  panelStore.dismissLoginUpdateNotice()
  panelStore.requestUpdateAutoDownload()
  void router.push({ path: '/settings', query: { tab: 'update' } })
}

/** 「前往设置页」（canDownload=false 时）：仅跳转，不置自动下载标记 */
function onGoSettings(): void {
  panelStore.dismissLoginUpdateNotice()
  void router.push({ path: '/settings', query: { tab: 'update' } })
}

/** 「稍后」：仅关闭本次（不写任何存储） */
function onLater(): void {
  panelStore.dismissLoginUpdateNotice()
}
</script>

<template>
  <n-modal
    v-model:show="visible"
    preset="card"
    class="new-version-dialog"
    aria-labelledby="new-version-dialog-title"
    style="width: 520px; max-width: calc(100vw - 32px)"
    :mask-closable="true"
    :auto-focus="true"
    :trap-focus="true"
  >
    <template #header>
      <div class="dialog-header">
        <span id="new-version-dialog-title" class="dialog-title">{{ t('发现新版本') }}</span>
        <n-tag type="info" size="small" :bordered="false">v{{ latestVersion }}</n-tag>
      </div>
    </template>

    <div class="version-row">
      <span class="version-label">{{ t('当前版本') }}</span>
      <span class="version-value">v{{ currentVersion }}</span>
      <span class="arrow" aria-hidden="true">→</span>
      <span class="version-label">{{ t('新版本') }}</span>
      <span class="version-value version-new">v{{ latestVersion }}</span>
    </div>

    <div class="notes-block">
      <div class="notes-title">{{ t('更新说明') }}</div>
      <div class="notes-scroll" role="region" tabindex="0" :aria-label="t('更新说明')">
        <template v-if="hasNotes">
          <div class="notes-text">{{ notes }}</div>
          <span v-if="truncated" class="notes-truncated">{{ t('内容过长，已截断') }}</span>
        </template>
        <span v-else class="notes-empty">{{ t('本次发布未提供更新说明') }}</span>
      </div>
    </div>

    <a
      v-if="releaseUrl !== null"
      class="release-link"
      :href="releaseUrl"
      target="_blank"
      rel="noopener noreferrer"
    >
      {{ t('在 GitHub 查看') }}
    </a>

    <n-alert v-if="!canDownload" type="info" :show-icon="false" class="online-hint">
      {{ t('需先在设置页开启在线更新') }}
    </n-alert>

    <template #footer>
      <div class="dialog-footer">
        <n-button v-if="!canDownload" class="go-settings" @click="onGoSettings">
          {{ t('前往设置页') }}
        </n-button>
        <n-button class="later" @click="onLater">{{ t('稍后') }}</n-button>
        <n-button type="primary" class="start-update" :disabled="!canDownload" @click="onStartUpdate">
          {{ t('开始更新') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.dialog-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.dialog-title {
  font-weight: 600;
  font-size: 16px;
}
.version-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  font-size: 13px;
}
.version-label {
  color: var(--dg-text-2);
}
.version-value {
  font-family: var(--dg-font-mono);
}
.version-new {
  font-weight: 600;
  color: var(--dg-text-1);
}
.arrow {
  color: var(--dg-text-2);
}
.notes-block {
  margin-bottom: 12px;
}
.notes-title {
  margin-bottom: 6px;
  font-size: 13px;
  color: var(--dg-text-2);
}
.notes-scroll {
  max-height: 240px;
  overflow-y: auto;
  padding: 10px 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-0);
  outline: none;
}
.notes-scroll:focus-visible {
  border-color: var(--dg-accent-nav);
}
.notes-text {
  white-space: pre-wrap;
  word-break: break-word;
  line-height: 1.6;
  font-size: 13px;
}
.notes-truncated {
  display: block;
  margin-top: 8px;
  font-size: 12px;
  color: var(--dg-text-2);
}
.notes-empty {
  display: block;
  font-size: 13px;
  color: var(--dg-text-2);
}
.release-link {
  display: inline-block;
  margin-bottom: 12px;
  font-size: 13px;
  color: var(--dg-accent-nav);
  text-decoration: underline;
  text-underline-offset: 2px;
}
.online-hint {
  margin-bottom: 0;
}
.dialog-footer {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 12px;
}
</style>
