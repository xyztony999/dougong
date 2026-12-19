<script setup lang="ts">
import { computed, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { appearanceUpdate } from '@/api/panel'
import {
  isPalette,
  isThemeChoice,
  paletteChoice,
  setPaletteChoice,
  setThemeChoice,
  themeChoice
} from '@/appearance'
import { t } from '@/i18n'

const message = useMessage()
const savingTheme = ref(false)
const savingPalette = ref(false)

const themeOptions = computed(() => [
  { label: t('跟随系统'), value: 'system' },
  { label: t('浅色'), value: 'light' },
  { label: t('深色'), value: 'dark' }
])

const paletteOptions = computed(() => [
  { label: t('木构 · 暖调'), value: 'wood' },
  { label: t('靛蓝 · 冷调'), value: 'indigo' },
  { label: t('明亮 · 青绿'), value: 'bright' }
])

async function onThemePick(value: string): Promise<void> {
  if (!isThemeChoice(value) || value === themeChoice.value) return
  setThemeChoice(value)
  savingTheme.value = true
  try {
    await appearanceUpdate({ theme: value })
    message.success(t('已保存'))
  } catch {
    message.warning(t('外观没有保存到账号，这台浏览器上仍然有效'))
  } finally {
    savingTheme.value = false
  }
}

async function onPalettePick(value: string): Promise<void> {
  if (!isPalette(value) || value === paletteChoice.value) return
  setPaletteChoice(value)
  savingPalette.value = true
  try {
    await appearanceUpdate({ palette: value })
    message.success(t('已保存'))
  } catch {
    message.warning(t('外观没有保存到账号，这台浏览器上仍然有效'))
  } finally {
    savingPalette.value = false
  }
}
</script>

<template>
  <n-card :title="t('外观')">
    <p class="hint">{{ t('主题与明暗互不影响；选择会记在你的账号上。') }}</p>
    <div class="fields">
      <div class="field">
        <span class="field-label">{{ t('明暗模式') }}</span>
        <n-select
          :value="themeChoice"
          :options="themeOptions"
          :loading="savingTheme"
          style="max-width: 240px"
          @update:value="onThemePick"
        />
      </div>
      <div class="field">
        <span class="field-label">{{ t('配色主题') }}</span>
        <n-select
          :value="paletteChoice"
          :options="paletteOptions"
          :loading="savingPalette"
          style="max-width: 240px"
          @update:value="onPalettePick"
        />
      </div>
    </div>
  </n-card>
</template>

<style scoped>
.hint {
  margin: 0 0 12px;
  font-size: 13px;
  opacity: 0.75;
}
.fields {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 220px;
}
.field-label {
  font-size: 12px;
  opacity: 0.7;
}
</style>
