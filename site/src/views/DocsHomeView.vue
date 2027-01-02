<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { t } from '@/i18n'
import type { SiteLang } from '@/i18n'
import { helpMeta, helpNav, helpSearch } from '@/data/help'
import { highlightPlainText, searchHelp } from '@/utils/helpSearch'
import { normalizeKeywordParam } from '@/utils/site'
import DocsShell from '@/components/DocsShell.vue'
import SearchBar from '@/components/SearchBar.vue'

const route = useRoute()
const router = useRouter()

const lang = computed<SiteLang>(() => (route.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'))
const isEn = computed(() => lang.value === 'en-US')
const docsName = computed(() => (isEn.value ? 'docs-en' : 'docs'))
const errorCodesName = computed(() => (isEn.value ? 'error-codes-en' : 'error-codes'))
const docRouteName = computed(() => (isEn.value ? 'doc-en' : 'doc'))
const nav = computed(() => helpNav[lang.value])
const categories = computed(() => [...nav.value.categories].sort((a, b) => a.order - b.order))
const searchIndex = computed(() => helpSearch[lang.value])

const q = computed(() => normalizeKeywordParam(route.query.q))
const results = computed(() => (q.value === '' ? [] : searchHelp(searchIndex.value, q.value)))
const errorResults = computed(() => results.value.filter((item) => item.type === 'error'))
const docResults = computed(() => results.value.filter((item) => item.type === 'doc'))

const keyword = ref(q.value)
const emptyHint = ref(false)
const searchWrap = ref<HTMLElement | null>(null)
let debounceTimer: number | undefined

watch(q, (value) => {
  if (value !== keyword.value) keyword.value = value
})

function commitQuery(raw: string): void {
  const next = normalizeKeywordParam(raw)
  if (next === q.value) return
  void router.replace({ name: docsName.value, query: next === '' ? {} : { q: next } })
}

watch(keyword, (value) => {
  if (debounceTimer !== undefined) window.clearTimeout(debounceTimer)
  debounceTimer = window.setTimeout(() => {
    debounceTimer = undefined
    commitQuery(value)
  }, 200)
})

function submitSearch(): void {
  if (debounceTimer !== undefined) {
    window.clearTimeout(debounceTimer)
    debounceTimer = undefined
  }
  const next = normalizeKeywordParam(keyword.value)
  if (next === '') {
    emptyHint.value = true
    searchWrap.value?.querySelector('input')?.focus()
    commitQuery('')
    return
  }
  emptyHint.value = false
  commitQuery(next)
}

function clearKeyword(): void {
  if (debounceTimer !== undefined) {
    window.clearTimeout(debounceTimer)
    debounceTimer = undefined
  }
  keyword.value = ''
  emptyHint.value = false
  void router.replace({ name: docsName.value, query: {} })
}

function categoryTitle(category: string): string {
  return categories.value.find((item) => item.category === category)?.title ?? category
}

onUnmounted(() => {
  if (debounceTimer !== undefined) window.clearTimeout(debounceTimer)
})
</script>

<template>
  <DocsShell>
    <template #search>
      <div ref="searchWrap" class="search-wrap">
        <SearchBar
          v-model="keyword"
          :placeholder="t('search.placeholder')"
          :label="t('search.label')"
          @submit="submitSearch"
        />
      </div>
    </template>

    <p v-if="emptyHint" class="search-hint" role="status" aria-live="polite">
      {{ t('search.emptyHint') }}
    </p>

    <template v-if="q !== ''">
      <div class="search-results" aria-live="polite">
        <p class="search-summary" role="status">
          {{ t('search.summary', { n: results.length, q }) }}
        </p>
        <p v-if="results.length >= 50" class="muted">{{ t('search.limit') }}</p>

        <div v-if="results.length === 0" class="empty-state">
          <h1 class="empty-state-title">{{ t('search.noResultTitle', { q }) }}</h1>
          <p class="empty-state-desc">{{ t('search.noResultDesc') }}</p>
          <div class="empty-actions">
            <RouterLink class="filled-button" :to="{ name: errorCodesName }">
              {{ t('search.viewErrorCodes') }}
            </RouterLink>
            <RouterLink class="outlined-button" :to="{ name: docsName }">
              {{ t('search.browseDocs') }}
            </RouterLink>
            <button type="button" class="text-button" @click="clearKeyword">
              {{ t('search.clearKeyword') }}
            </button>
          </div>
        </div>

        <template v-else>
          <section v-if="errorResults.length > 0" :aria-label="t('search.groupErrors', { n: errorResults.length })">
            <h1 class="search-group-title">{{ t('search.groupErrors', { n: errorResults.length }) }}</h1>
            <ul class="result-list">
              <li v-for="item in errorResults" :key="item.type === 'error' ? item.code : ''">
                <RouterLink
                  v-if="item.type === 'error'"
                  class="result-row"
                  :to="{ name: errorCodesName, hash: `#${item.code}` }"
                >
                  <span class="result-title" v-html="highlightPlainText(item.title, q)"></span>
                  <span class="result-meta">
                    <span class="chip">{{ item.family }}</span>
                    <span class="chip">{{ item.module }}</span>
                  </span>
                  <span class="result-excerpt" v-html="highlightPlainText(item.excerpt, q)"></span>
                </RouterLink>
              </li>
            </ul>
          </section>

          <section v-if="docResults.length > 0" :aria-label="t('search.groupDocs', { n: docResults.length })">
            <h2 class="search-group-title">{{ t('search.groupDocs', { n: docResults.length }) }}</h2>
            <ul class="result-list">
              <li v-for="item in docResults" :key="item.type === 'doc' ? item.slug : ''">
                <RouterLink
                  v-if="item.type === 'doc'"
                  class="result-row"
                  :to="{ name: docRouteName, params: { slug: item.slug } }"
                >
                  <span class="result-title" v-html="highlightPlainText(item.title, q)"></span>
                  <span class="result-meta">
                    <span class="chip">{{ categoryTitle(item.category) }}</span>
                  </span>
                  <span class="result-excerpt" v-html="highlightPlainText(item.excerpt, q)"></span>
                </RouterLink>
              </li>
            </ul>
          </section>
        </template>
      </div>
    </template>

    <template v-else>
      <h1 class="page-title">{{ t('docs.title') }}</h1>
      <p class="page-lead">{{ t('docs.lead') }}</p>
      <p class="muted">{{ t('docs.stats', { docCount: helpMeta.docCount, errorCount: helpMeta.errorCount }) }}</p>

      <div v-if="categories.length === 0" class="empty-state">
        <p class="empty-state-title">{{ t('docs.empty') }}</p>
        <div class="empty-actions">
          <RouterLink class="outlined-button" :to="{ name: isEn ? 'home-en' : 'home' }">
            {{ t('nav.home') }}
          </RouterLink>
        </div>
      </div>

      <div v-else class="search-results docs-index">
        <section v-for="cat in categories" :key="cat.category">
          <h2 class="section-heading section-subheading">{{ cat.title }}</h2>
          <ul class="result-list">
            <li v-for="doc in cat.docs" :key="doc.slug">
              <RouterLink
                class="result-row"
                :to="{ name: docRouteName, params: { slug: doc.slug } }"
              >
                <span class="result-title">{{ doc.title }}</span>
                <span class="result-excerpt">{{ doc.summary }}</span>
                <span class="result-meta">{{ t('docs.updated', { date: doc.updated }) }}</span>
              </RouterLink>
            </li>
          </ul>
        </section>
      </div>
    </template>
  </DocsShell>
</template>
