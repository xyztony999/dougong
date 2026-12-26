<script setup lang="ts">
import { Search } from 'lucide-vue-next'
import { t } from '@/i18n'
import { HELP_SEARCH_MAX_QUERY_LENGTH } from '@/types/help'

const props = defineProps<{
  modelValue: string
  placeholder: string
  label: string
  submitLabel?: string
}>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: string): void
  (event: 'submit'): void
}>()

function onInput(event: Event): void {
  const target = event.target as HTMLInputElement
  emit('update:modelValue', target.value)
}

function onSubmit(): void {
  emit('submit')
}
</script>

<template>
  <form class="search-bar" role="search" @submit.prevent="onSubmit">
    <span class="icon-container" aria-hidden="true">
      <Search :size="20" />
    </span>
    <input
      class="search-bar-input"
      type="search"
      :value="props.modelValue"
      :maxlength="HELP_SEARCH_MAX_QUERY_LENGTH"
      :placeholder="props.placeholder"
      :aria-label="props.label"
      @input="onInput"
    />
    <button
      type="submit"
      class="search-bar-submit"
      :aria-label="props.submitLabel ?? t('search.button')"
    >
      <Search :size="18" aria-hidden="true" />
    </button>
  </form>
</template>
