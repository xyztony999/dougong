<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import { Check, Copy } from 'lucide-vue-next'
import { t } from '@/i18n'
import { copyText, selectElementText } from '@/utils/site'

const props = defineProps<{
  text: string
  ariaLabel?: string
}>()

const state = ref<'idle' | 'copied' | 'failed'>('idle')
let timer: number | undefined

async function handleCopy(event: MouseEvent): Promise<void> {
  const ok = await copyText(props.text)
  state.value = ok ? 'copied' : 'failed'
  if (!ok) {
    const target = event.currentTarget as HTMLElement | null
    const wrapper = target?.closest('.code-wrap')
    selectElementText(wrapper?.querySelector('code, pre') ?? null)
  }
  if (timer !== undefined) window.clearTimeout(timer)
  timer = window.setTimeout(() => {
    state.value = 'idle'
    timer = undefined
  }, 1500)
}

onUnmounted(() => {
  if (timer !== undefined) window.clearTimeout(timer)
})
</script>

<template>
  <button
    type="button"
    class="code-copy"
    :aria-label="ariaLabel ?? t('copy.codeAria')"
    @click="handleCopy"
  >
    <Check v-if="state === 'copied'" :size="14" aria-hidden="true" />
    <Copy v-else :size="14" aria-hidden="true" />
    <span>{{ state === 'copied' ? t('copy.copied') : t('copy.button') }}</span>
  </button>
  <span class="copy-status sr-only" role="status" aria-live="polite">
    {{ state === 'failed' ? t('copy.failed') : state === 'copied' ? t('copy.copied') : '' }}
  </span>
</template>
