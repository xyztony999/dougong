<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { t } from '@/i18n'
import type { SiteLang } from '@/i18n'
import { helpNav } from '@/data/help'

const route = useRoute()
const lang = computed<SiteLang>(() => (route.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'))
const nav = computed(() => helpNav[lang.value])
const categories = computed(() => [...nav.value.categories].sort((a, b) => a.order - b.order))
const docRouteName = computed(() => (lang.value === 'en-US' ? 'doc-en' : 'doc'))
const currentSlug = computed(() => {
  if (route.name !== 'doc' && route.name !== 'doc-en') return ''
  const raw = route.params.slug
  if (typeof raw === 'string') return raw
  if (Array.isArray(raw)) return raw.join('/')
  return ''
})
</script>

<template>
  <nav :aria-label="t('docs.sidebarTitle')">
    <p class="sidebar-title">{{ t('docs.sidebarTitle') }}</p>
    <div v-for="cat in categories" :key="cat.category" class="sidebar-category">
      <p class="sidebar-category-title">{{ cat.title }}</p>
      <ul class="sidebar-docs">
        <li v-for="doc in cat.docs" :key="doc.slug">
          <RouterLink
            class="sidebar-doc"
            :to="{ name: docRouteName, params: { slug: doc.slug } }"
            :aria-current="currentSlug === doc.slug ? 'page' : undefined"
          >
            {{ doc.title }}
          </RouterLink>
        </li>
      </ul>
    </div>
  </nav>
</template>
