<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import { Check, Monitor, Moon, Sun } from 'lucide-vue-next'
import { t } from '@/i18n'
import type { HelpSiteTheme } from '@/types/help'
import { useTheme } from '@/composables/useTheme'
import { THEME_VALUES, themeLabelKey } from '@/utils/theme'

const { preference, setPreference } = useTheme()
const open = ref(false)
const rootRef = ref<HTMLElement | null>(null)
const buttonRef = ref<HTMLButtonElement | null>(null)
const menuRef = ref<HTMLElement | null>(null)

const currentLabel = computed(() => t(themeLabelKey(preference.value)))
const buttonAriaLabel = computed(() => t('theme.current', { name: currentLabel.value }))

function iconFor(pref: HelpSiteTheme) {
  if (pref === 'light') return Sun
  if (pref === 'dark') return Moon
  return Monitor
}

function toggle(): void {
  open.value = !open.value
  if (open.value) {
    void nextTick(() => {
      const current = menuRef.value?.querySelector<HTMLElement>('[aria-checked="true"]')
      current?.focus()
    })
  }
}

function select(pref: HelpSiteTheme): void {
  setPreference(pref)
  open.value = false
  buttonRef.value?.focus()
}

function onDocumentPointerDown(event: MouseEvent): void {
  if (!open.value) return
  const target = event.target as Node | null
  if (rootRef.value && target && !rootRef.value.contains(target)) {
    open.value = false
  }
}

function onMenuKeyDown(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    event.preventDefault()
    open.value = false
    buttonRef.value?.focus()
    return
  }
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
  event.preventDefault()
  const items = [...(menuRef.value?.querySelectorAll<HTMLElement>('[role="menuitemradio"]') ?? [])]
  if (items.length === 0) return
  const currentIndex = items.indexOf(document.activeElement as HTMLElement)
  const delta = event.key === 'ArrowDown' ? 1 : -1
  const nextIndex = (currentIndex + delta + items.length) % items.length
  items[nextIndex]?.focus()
}

onMounted(() => {
  document.addEventListener('mousedown', onDocumentPointerDown)
})

onUnmounted(() => {
  document.removeEventListener('mousedown', onDocumentPointerDown)
})
</script>

<template>
  <div ref="rootRef" class="theme-menu-wrap">
    <button
      ref="buttonRef"
      type="button"
      class="icon-button"
      :aria-label="buttonAriaLabel"
      :title="buttonAriaLabel"
      aria-haspopup="menu"
      :aria-expanded="open"
      @click="toggle"
    >
      <component :is="iconFor(preference)" :size="18" aria-hidden="true" />
    </button>
    <div
      v-if="open"
      ref="menuRef"
      class="theme-menu"
      role="menu"
      :aria-label="t('theme.menuLabel')"
      @keydown="onMenuKeyDown"
    >
      <button
        v-for="opt in THEME_VALUES"
        :key="opt"
        type="button"
        class="theme-menu-item"
        role="menuitemradio"
        :aria-checked="preference === opt"
        @click="select(opt)"
      >
        <component :is="iconFor(opt)" :size="16" aria-hidden="true" />
        <span>{{ t(themeLabelKey(opt)) }}</span>
        <Check v-if="preference === opt" :size="16" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>
