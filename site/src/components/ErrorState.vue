<script setup lang="ts">
import { RotateCcw } from 'lucide-vue-next'
import { t } from '@/i18n'

withDefaults(defineProps<{ title?: string; desc?: string }>(), {
  title: undefined,
  desc: undefined
})

const emit = defineEmits<{
  (event: 'retry'): void
}>()
</script>

<template>
  <div class="error-state" role="alert">
    <h1 class="page-title">{{ title ?? t('common.errorTitle') }}</h1>
    <p class="page-lead">{{ desc ?? t('common.errorDesc') }}</p>
    <div class="error-state-actions">
      <button type="button" class="filled-button" @click="emit('retry')">
        <RotateCcw :size="16" aria-hidden="true" />
        {{ t('common.retry') }}
      </button>
    </div>
  </div>
</template>
