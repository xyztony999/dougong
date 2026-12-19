<script setup lang="ts">
import { t } from '@/i18n'
import { shortcutLabel } from '@/types/monitoring'

const props = defineProps<{ target: string }>()
</script>

<template>
  <n-card :title="shortcutLabel(props.target)" size="small">
    <router-link class="open" :to="props.target">{{ t('打开') }}</router-link>
  </n-card>
</template>

<style scoped>
.open {
  font-size: 13px;
  color: var(--dg-text-1);
  text-decoration: underline;
}
</style>
