<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Activity,
  Box,
  CalendarClock,
  Database,
  Folder,
  Globe,
  Layers,
  ShieldCheck,
  Wrench
} from 'lucide-vue-next'
import { t } from '@/i18n'
import type { SiteLang } from '@/i18n'
import { helpDownloadGuide, helpMeta, helpNav, helpVersions } from '@/data/help'
import type { HelpDocCategory, HelpNavCategory } from '@/types/help'
import { normalizeKeywordParam } from '@/utils/site'
import SearchBar from '@/components/SearchBar.vue'
import CopyButton from '@/components/CopyButton.vue'
import DougongPlate from '@/components/DougongPlate.vue'

const route = useRoute()
const router = useRouter()

const lang = computed<SiteLang>(() => (route.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'))
const isEn = computed(() => lang.value === 'en-US')
const homeName = computed(() => (isEn.value ? 'home-en' : 'home'))
const docsName = computed(() => (isEn.value ? 'docs-en' : 'docs'))
const errorCodesName = computed(() => (isEn.value ? 'error-codes-en' : 'error-codes'))
const docRouteName = computed(() => (isEn.value ? 'doc-en' : 'doc'))
const downloadName = computed(() => (isEn.value ? 'download-en' : 'download'))

const nav = computed(() => helpNav[lang.value])
const categories = computed(() => [...nav.value.categories].sort((a, b) => a.order - b.order))

const features = [
  { key: 'site', icon: Globe },
  { key: 'database', icon: Database },
  { key: 'container', icon: Box },
  { key: 'file', icon: Folder },
  { key: 'service', icon: Activity },
  { key: 'cron', icon: CalendarClock },
  { key: 'firewall', icon: ShieldCheck },
  { key: 'env', icon: Wrench },
  { key: 'k8s', icon: Layers }
]

const keyword = ref('')
const emptyHint = ref(false)
const searchWrap = ref<HTMLElement | null>(null)

function submitSearch(): void {
  const q = normalizeKeywordParam(keyword.value)
  if (q === '') {
    emptyHint.value = true
    searchWrap.value?.querySelector('input')?.focus()
    return
  }
  emptyHint.value = false
  void router.push({ name: docsName.value, query: { q } })
}

function docCardTarget(category: HelpNavCategory) {
  if (category.category === 'error_codes') return { name: errorCodesName.value }
  const first = category.docs[0]
  if (first !== undefined) return { name: docRouteName.value, params: { slug: first.slug } }
  return { name: docsName.value }
}

function docCardCount(category: HelpNavCategory): { key: string; n: number } {
  if (category.category === 'error_codes') {
    return { key: 'home.docs.errorCount', n: helpMeta.errorCount }
  }
  const n = category.docs.length
  return { key: n === 1 ? 'home.docs.countOne' : 'home.docs.count', n }
}

function categoryDescKey(category: HelpDocCategory): string {
  return `home.docCards.${category}.desc`
}

const latestTag = computed(() => helpVersions.latest)
void homeName
</script>

<template>
  <div class="page-container">
    <section class="home-hero">
      <div class="hero-grid">
        <div class="hero-copy">
          <h1 class="hero-title">{{ t('home.hero.title') }}</h1>
          <p class="hero-lead">{{ t('home.hero.lead') }}</p>
          <div class="hero-actions">
            <RouterLink class="filled-button" :to="{ name: docsName }">
              {{ t('home.hero.primaryCta') }}
            </RouterLink>
            <RouterLink class="outlined-button" :to="{ name: downloadName }">
              {{ t('home.hero.secondaryCta') }}
            </RouterLink>
          </div>
        </div>
        <div class="hero-plate" aria-hidden="true">
          <DougongPlate />
        </div>
      </div>

      <div class="install-card">
        <p class="install-label">{{ t('home.hero.installLabel') }}</p>
        <div class="code-wrap">
          <pre class="code-block"><code>{{ helpDownloadGuide.installCommand }}</code></pre>
          <CopyButton :text="helpDownloadGuide.installCommand" :aria-label="t('copy.installAria')" />
        </div>
        <p class="install-note">{{ t('home.hero.installNote') }}</p>
        <div class="hero-links">
          <RouterLink v-if="latestTag !== null" :to="{ name: downloadName, hash: '#versions' }">
            {{ t('home.hero.latest', { tag: latestTag }) }}
          </RouterLink>
          <RouterLink :to="{ name: downloadName, hash: '#verify' }">
            {{ t('home.hero.verifyLink') }}
          </RouterLink>
        </div>
      </div>

      <div ref="searchWrap" class="hero-search">
        <SearchBar
          v-model="keyword"
          :placeholder="t('search.placeholder')"
          :label="t('search.label')"
          @submit="submitSearch"
        />
        <p v-if="emptyHint" class="search-hint" role="status" aria-live="polite">
          {{ t('search.emptyHint') }}
        </p>
      </div>
    </section>

    <section class="section" :aria-labelledby="'features-title'">
      <h2 id="features-title" class="section-heading">{{ t('home.features.title') }}</h2>
      <p class="section-lead">{{ t('home.features.lead') }}</p>
      <div class="feature-grid">
        <article v-for="feature in features" :key="feature.key" class="feature-card">
          <span class="feature-icon" aria-hidden="true">
            <component :is="feature.icon" :size="22" />
          </span>
          <h3 class="feature-title">{{ t(`home.features.${feature.key}.title`) }}</h3>
          <p class="feature-desc">{{ t(`home.features.${feature.key}.desc`) }}</p>
        </article>
      </div>
    </section>

    <section class="section" :aria-labelledby="'docs-title'">
      <h2 id="docs-title" class="section-heading">{{ t('home.docs.title') }}</h2>
      <p class="section-lead">{{ t('home.docs.lead') }}</p>
      <div class="doc-card-grid">
        <RouterLink
          v-for="cat in categories"
          :key="cat.category"
          class="doc-card"
          :to="docCardTarget(cat)"
        >
          <span class="doc-card-title">{{ cat.title }}</span>
          <span class="doc-card-desc">{{ t(categoryDescKey(cat.category)) }}</span>
          <span class="doc-card-count">
            {{ t(docCardCount(cat).key, { n: docCardCount(cat).n }) }}
          </span>
        </RouterLink>
      </div>
    </section>
  </div>
</template>
