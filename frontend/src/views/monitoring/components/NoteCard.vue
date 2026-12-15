<script setup lang="ts">
defineProps<{ title: string; body: string }>()
</script>

<template>
  <n-card :title="title" size="small">
    <p v-if="body !== ''" class="body">{{ body }}</p>
  </n-card>
</template>

<style scoped>
.body {
  margin: 0;
  font-size: 13px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
