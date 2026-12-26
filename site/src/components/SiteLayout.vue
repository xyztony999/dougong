<script setup lang="ts">
import { t } from '@/i18n'
import SiteHeader from './SiteHeader.vue'
import SiteFooter from './SiteFooter.vue'
</script>

<template>
  <div class="site-shell">
    <a class="skip-link" href="#main-content">{{ t('a11y.skipToContent') }}</a>
    <SiteHeader />
    <main id="main-content" class="site-main" tabindex="-1">
      <slot />
    </main>
    <SiteFooter />
  </div>
</template>
