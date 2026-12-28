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
import { PALETTE_LABELS, PALETTE_PREVIEW, PALETTE_VALUES } from '@/theme'
import { t } from '@/i18n'

const message = useMessage()
const savingTheme = ref(false)
const savingPalette = ref(false)

const themeOptions = computed(() => [
  { label: t('跟随系统'), value: 'system' },
  { label: t('浅色'), value: 'light' },
  { label: t('深色'), value: 'dark' }
])

/** 2×3 色板卡片：主题名 + 4 个色点（亮底/亮主色/暗底/暗导航强调色） */
const paletteCards = computed(() =>
  PALETTE_VALUES.map((value) => ({
    value,
    label: t(PALETTE_LABELS[value]),
    swatches: PALETTE_PREVIEW[value]
  }))
)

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
  <n-card :title="t('外观')" data-testid="appearance-card">
    <div class="appearance-field">
      <span class="field-label">{{ t('明暗模式') }}</span>
      <n-select
        :value="themeChoice"
        :options="themeOptions"
        :loading="savingTheme"
        style="max-width: 240px"
        data-testid="theme-mode-select"
        @update:value="onThemePick"
      />
    </div>
    <div class="appearance-field">
      <span id="palette-group-label" class="field-label">{{ t('配色主题') }}</span>
      <div class="palette-grid" role="radiogroup" aria-labelledby="palette-group-label">
        <button
          v-for="palette in paletteCards"
          :key="palette.value"
          type="button"
          role="radio"
          class="palette-card"
          :class="{ selected: paletteChoice === palette.value }"
          :aria-checked="paletteChoice === palette.value"
          :aria-label="palette.label"
          :disabled="savingPalette"
          :data-testid="`palette-option-${palette.value}`"
          @click="onPalettePick(palette.value)"
        >
          <span class="palette-card-name">{{ palette.label }}</span>
          <span class="palette-dots" aria-hidden="true">
            <i v-for="(color, idx) in palette.swatches" :key="idx" :style="{ background: color }"></i>
          </span>
        </button>
      </div>
    </div>
  </n-card>
</template>

<style scoped>
.appearance-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.appearance-field + .appearance-field {
  margin-top: 14px;
}
.field-label {
  font-size: 12px;
  opacity: 0.7;
}
.palette-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
  max-width: 420px;
}
.palette-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 7px;
  padding: 9px 10px 8px;
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  background: var(--dg-surface-1);
  color: var(--dg-text-2);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s, background-color 0.15s;
}
.palette-card:hover:not(:disabled) {
  background: var(--dg-surface-2);
  color: var(--dg-text-1);
}
.palette-card.selected {
  border-color: var(--dg-primary);
  box-shadow: 0 0 0 1px var(--dg-primary);
  color: var(--dg-text-1);
}
.palette-card:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.palette-card-name {
  max-width: 100%;
  overflow: hidden;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.3;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.palette-dots {
  display: flex;
  gap: 4px;
}
.palette-dots i {
  display: block;
  width: 14px;
  height: 14px;
  border: 1px solid var(--dg-line);
  border-radius: 50%;
}
</style>
