<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Menu, X } from 'lucide-vue-next'
import { t } from '@/i18n'
import type { SiteLang } from '@/i18n'
import { switchLanguagePath, withBase } from '@/utils/site'
import ThemeToggle from './ThemeToggle.vue'

const route = useRoute()
const router = useRouter()

const currentLang = computed<SiteLang>(() =>
  route.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'
)
const isEn = computed(() => currentLang.value === 'en-US')
const homeName = computed(() => (isEn.value ? 'home-en' : 'home'))
const docsName = computed(() => (isEn.value ? 'docs-en' : 'docs'))
const downloadName = computed(() => (isEn.value ? 'download-en' : 'download'))

const isHome = computed(() => route.name === homeName.value)
const isDocs = computed(() =>
  ['docs', 'docs-en', 'doc', 'doc-en', 'error-codes', 'error-codes-en'].includes(String(route.name))
)
const isDownload = computed(() => route.name === downloadName.value)

const mobileOpen = ref(false)
const logoUrl = withBase('/favicon.svg')

watch(
  () => route.fullPath,
  () => {
    mobileOpen.value = false
  }
)

function onKeyDown(event: KeyboardEvent): void {
  if (event.key === 'Escape') mobileOpen.value = false
}

if (typeof document !== 'undefined') {
  document.addEventListener('keydown', onKeyDown)
}

onUnmounted(() => {
  if (typeof document !== 'undefined') document.removeEventListener('keydown', onKeyDown)
})

function switchLanguage(): void {
  const isNotFound = route.name === 'not-found' || route.name === 'not-found-en'
  if (isNotFound) {
    void router.push(currentLang.value === 'zh-CN' ? '/en' : '/')
    return
  }
  const target = switchLanguagePath(route.path, currentLang.value)
  void router.push({ path: target, query: route.query, hash: route.hash })
}
</script>

<template>
  <header class="site-header">
    <div class="site-header-inner">
      <RouterLink class="brand" :to="{ name: homeName }">
        <span class="site-logo">
          <img :src="logoUrl" :alt="t('brand.name')" width="32" height="32" />
        </span>
        <span>{{ t('brand.name') }}</span>
      </RouterLink>

      <nav class="site-nav" :aria-label="t('a11y.menuLabel')">
        <RouterLink class="site-nav-link" :to="{ name: homeName }" :aria-current="isHome ? 'page' : undefined">
          {{ t('nav.home') }}
        </RouterLink>
        <RouterLink class="site-nav-link" :to="{ name: docsName }" :aria-current="isDocs ? 'page' : undefined">
          {{ t('nav.docs') }}
        </RouterLink>
        <RouterLink
          class="site-nav-link"
          :to="{ name: downloadName }"
          :aria-current="isDownload ? 'page' : undefined"
        >
          {{ t('nav.download') }}
        </RouterLink>
      </nav>

      <div class="site-actions">
        <button
          type="button"
          class="text-button"
          :aria-label="t('lang.switchLabel')"
          @click="switchLanguage"
        >
          {{ t('lang.toggle') }}
        </button>
        <ThemeToggle />
        <button
          type="button"
          class="icon-button nav-menu-button"
          :aria-label="mobileOpen ? t('a11y.closeNav') : t('a11y.openNav')"
          :aria-expanded="mobileOpen"
          aria-controls="mobile-nav-drawer"
          @click="mobileOpen = !mobileOpen"
        >
          <X v-if="mobileOpen" :size="20" aria-hidden="true" />
          <Menu v-else :size="20" aria-hidden="true" />
        </button>
      </div>
    </div>

    <template v-if="mobileOpen">
      <div class="drawer-scrim" @click="mobileOpen = false"></div>
      <div
        id="mobile-nav-drawer"
        class="mobile-drawer"
        role="dialog"
        aria-modal="true"
        :aria-label="t('a11y.menuLabel')"
      >
        <div class="mobile-drawer-head">
          <span>{{ t('brand.name') }}</span>
          <button type="button" class="icon-button" :aria-label="t('a11y.closeNav')" @click="mobileOpen = false">
            <X :size="20" aria-hidden="true" />
          </button>
        </div>
        <RouterLink
          class="mobile-nav-link"
          :to="{ name: homeName }"
          :aria-current="isHome ? 'page' : undefined"
        >
          {{ t('nav.home') }}
        </RouterLink>
        <RouterLink
          class="mobile-nav-link"
          :to="{ name: docsName }"
          :aria-current="isDocs ? 'page' : undefined"
        >
          {{ t('nav.docs') }}
        </RouterLink>
        <RouterLink
          class="mobile-nav-link"
          :to="{ name: downloadName }"
          :aria-current="isDownload ? 'page' : undefined"
        >
          {{ t('nav.download') }}
        </RouterLink>
      </div>
    </template>
  </header>
</template>
