<script setup lang="ts">
import { useRouter } from 'vue-router'
import { t } from '@/i18n'

const router = useRouter()

function goHome(): void {
  void router.replace('/')
}
</script>

<template>
  <div class="forbidden">
    <n-result
      status="403"
      :title="t('无权限访问')"
      :description="t('当前角色为只读，无权执行变更操作。')"
    >
      <template #footer>
        <n-button type="primary" @click="goHome">{{ t('返回首页') }}</n-button>
      </template>
    </n-result>
  </div>
</template>

<style scoped>
.forbidden {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
}
</style>
