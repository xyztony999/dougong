<script setup lang="ts">
import { ref } from 'vue'
import { useMessage } from 'naive-ui'
import { appearanceUpdate } from '@/api/panel'
import { isThemeChoice, setThemeChoice, themeChoice, type ThemeChoice } from '@/appearance'

const message = useMessage()
const saving = ref(false)

const options: { label: string; value: ThemeChoice }[] = [
  { label: '跟随系统', value: 'system' },
  { label: '浅色', value: 'light' },
  { label: '深色', value: 'dark' }
]

async function onPick(value: string): Promise<void> {
  if (!isThemeChoice(value) || value === themeChoice.value) return
  setThemeChoice(value)
  saving.value = true
  try {
    await appearanceUpdate(value)
    message.success('已保存')
  } catch {
    message.warning('外观没有保存到账号，这台浏览器上仍然有效')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-card title="外观">
    <p class="hint">选择浅色、深色，或跟随这台电脑的系统设置。选择会记在你的账号上。</p>
    <n-select
      :value="themeChoice"
      :options="options"
      :loading="saving"
      style="max-width: 240px"
      @update:value="onPick"
    />
  </n-card>
</template>

<style scoped>
.hint {
  margin: 0 0 12px;
  font-size: 13px;
  opacity: 0.75;
}
</style>
