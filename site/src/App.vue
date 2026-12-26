<script setup lang="ts">
import { onErrorCaptured, ref } from 'vue'
import SiteLayout from '@/components/SiteLayout.vue'
import ErrorState from '@/components/ErrorState.vue'

const hasError = ref(false)

onErrorCaptured(() => {
  hasError.value = true
  return false
})

function retry(): void {
  hasError.value = false
  window.location.reload()
}
</script>

<template>
  <SiteLayout>
    <ErrorState v-if="hasError" @retry="retry" />
    <RouterView v-else />
  </SiteLayout>
</template>
