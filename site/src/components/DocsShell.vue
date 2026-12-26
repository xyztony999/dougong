<script setup lang="ts">
import { onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Menu, X } from 'lucide-vue-next'
import { t } from '@/i18n'
import DocsSidebar from './DocsSidebar.vue'

const route = useRoute()
const drawerOpen = ref(false)

watch(
  () => route.fullPath,
  () => {
    drawerOpen.value = false
  }
)

watch(drawerOpen, (open) => {
  if (typeof document !== 'undefined') {
    document.body.style.overflow = open ? 'hidden' : ''
  }
})

function onKeyDown(event: KeyboardEvent): void {
  if (event.key === 'Escape') drawerOpen.value = false
}

if (typeof document !== 'undefined') document.addEventListener('keydown', onKeyDown)

onUnmounted(() => {
  if (typeof document !== 'undefined') {
    document.removeEventListener('keydown', onKeyDown)
    document.body.style.overflow = ''
  }
})
</script>

<template>
  <div class="docs-layout">
    <aside class="docs-sidebar">
      <DocsSidebar />
    </aside>
    <div class="docs-main">
      <div class="docs-toolbar">
        <button
          type="button"
          class="icon-button docs-sidebar-toggle"
          :aria-label="drawerOpen ? t('a11y.closeDocsSidebar') : t('a11y.openDocsSidebar')"
          :aria-expanded="drawerOpen"
          @click="drawerOpen = !drawerOpen"
        >
          <X v-if="drawerOpen" :size="20" aria-hidden="true" />
          <Menu v-else :size="20" aria-hidden="true" />
        </button>
        <slot name="search" />
      </div>
      <slot />
    </div>
    <template v-if="drawerOpen">
      <div class="drawer-scrim" @click="drawerOpen = false"></div>
      <div
        class="mobile-drawer docs-drawer-wrap"
        role="dialog"
        aria-modal="true"
        :aria-label="t('docs.sidebarTitle')"
      >
        <div class="mobile-drawer-head">
          <span>{{ t('docs.sidebarTitle') }}</span>
          <button
            type="button"
            class="icon-button"
            :aria-label="t('a11y.closeDocsSidebar')"
            @click="drawerOpen = false"
          >
            <X :size="20" aria-hidden="true" />
          </button>
        </div>
        <DocsSidebar />
      </div>
    </template>
  </div>
</template>
