<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { ExternalLink } from 'lucide-vue-next'
import { t } from '@/i18n'
import type { SiteLang } from '@/i18n'

const route = useRoute()
const lang = computed<SiteLang>(() => (route.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'))
const isEn = computed(() => lang.value === 'en-US')
const docsName = computed(() => (isEn.value ? 'docs-en' : 'docs'))
const errorCodesName = computed(() => (isEn.value ? 'error-codes-en' : 'error-codes'))
const downloadName = computed(() => (isEn.value ? 'download-en' : 'download'))

const repoUrl = 'https://github.com/xyztony999/dougong'
const licenseUrl = 'https://github.com/xyztony999/dougong/blob/main/LICENSE'
// 作者的网站：中文版指向 tonyxyz.cn，英文版指向 www.tonyxyz.com
const authorUrl = computed(() => (isEn.value ? 'https://www.tonyxyz.com' : 'https://tonyxyz.cn'))
</script>

<template>
  <footer class="site-footer">
    <div class="footer-inner">
      <div class="footer-grid">
        <div>
          <h2 class="footer-group-title">{{ t('footer.docs') }}</h2>
          <ul class="footer-links">
            <li>
              <RouterLink :to="{ name: docsName }">{{ t('footer.docsHome') }}</RouterLink>
            </li>
            <li>
              <RouterLink :to="{ name: errorCodesName }">{{ t('footer.errorCodes') }}</RouterLink>
            </li>
          </ul>
        </div>
        <div>
          <h2 class="footer-group-title">{{ t('footer.download') }}</h2>
          <ul class="footer-links">
            <li>
              <RouterLink :to="{ name: downloadName }">{{ t('footer.downloadPage') }}</RouterLink>
            </li>
          </ul>
        </div>
        <div>
          <h2 class="footer-group-title">{{ t('footer.project') }}</h2>
          <ul class="footer-links">
            <li>
              <a :href="repoUrl" target="_blank" rel="noopener noreferrer">
                {{ t('footer.github') }}
                <span class="footer-external-hint">{{ t('a11y.external') }}</span>
                <ExternalLink :size="12" aria-hidden="true" />
              </a>
            </li>
            <li>
              <a :href="licenseUrl" target="_blank" rel="noopener noreferrer">
                {{ t('footer.license') }}
                <span class="footer-external-hint">{{ t('a11y.external') }}</span>
                <ExternalLink :size="12" aria-hidden="true" />
              </a>
            </li>
            <li>
              <a :href="authorUrl" target="_blank" rel="noopener noreferrer">
                {{ t('footer.author') }}
                <span class="footer-external-hint">{{ t('a11y.external') }}</span>
                <ExternalLink :size="12" aria-hidden="true" />
              </a>
            </li>
          </ul>
        </div>
      </div>
      <p class="footer-note">{{ t('footer.note') }}</p>
    </div>
  </footer>
</template>
