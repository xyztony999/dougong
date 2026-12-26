<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { t } from '@/i18n'
import type { SiteLang } from '@/i18n'

const route = useRoute()
const lang = computed<SiteLang>(() => (route.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'))
const isEn = computed(() => lang.value === 'en-US')
const homeName = computed(() => (isEn.value ? 'home-en' : 'home'))
const docsName = computed(() => (isEn.value ? 'docs-en' : 'docs'))
</script>

<template>
  <div class="notfound">
    <p class="notfound-eyebrow">{{ t('notFound.eyebrow') }}</p>
    <h1 class="page-title">{{ t('notFound.title') }}</h1>
    <p class="page-lead">{{ t('notFound.desc') }}</p>
    <div class="notfound-actions">
      <RouterLink class="filled-button" :to="{ name: homeName }">
        {{ t('notFound.home') }}
      </RouterLink>
      <RouterLink class="outlined-button" :to="{ name: docsName }">
        {{ t('notFound.docs') }}
      </RouterLink>
    </div>
  </div>
</template>
