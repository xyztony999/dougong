<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ChevronDown, ChevronUp, Link2 } from 'lucide-vue-next'
import { t } from '@/i18n'
import type { SiteLang } from '@/i18n'
import { helpErrors } from '@/data/help'
import type { HelpErrorCodeEntry } from '@/types/help'
import { HELP_SEARCH_MAX_QUERY_LENGTH, helpErrorMessage, helpErrorMeaning, helpErrorSuggestion, helpErrorTrigger } from '@/types/help'
import { filterErrorCodes, groupErrorCodes, type HelpErrorGroup } from '@/utils/helpSearch'
import {
  absoluteSiteUrl,
  copyText,
  moduleOptions,
  normalizeKeywordParam,
  prefersReducedMotion,
  selectElementText,
  validFamily,
  validModule
} from '@/utils/site'
import DocsShell from '@/components/DocsShell.vue'
import SearchBar from '@/components/SearchBar.vue'

const route = useRoute()
const router = useRouter()

const lang = computed<SiteLang>(() => (route.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'))
const isEn = computed(() => lang.value === 'en-US')
const docsName = computed(() => (isEn.value ? 'docs-en' : 'docs'))
const errorCodesName = computed(() => (isEn.value ? 'error-codes-en' : 'error-codes'))
const catalog = helpErrors
const families = computed(() => catalog.families)
const modules = computed(() => moduleOptions(catalog))

const family = computed(() => validFamily(route.query.family, families.value))
const moduleName = computed(() => validModule(route.query.module, modules.value))
const keyword = computed(() => normalizeKeywordParam(route.query.keyword))

const keywordInput = ref(keyword.value)
const familyFilter = computed(() => family.value)
const moduleFilter = computed(() => moduleName.value)

let keywordTimer: number | undefined
const copyTimers = new Set<number>()

watch(keyword, (value) => {
  if (value !== keywordInput.value) keywordInput.value = value
})

function filterQuery(next: { family?: string; module?: string; keyword?: string }): Record<string, string> {
  const query: Record<string, string> = {}
  if (next.family !== undefined && next.family !== '') query.family = next.family
  if (next.module !== undefined && next.module !== '') query.module = next.module
  const kw = normalizeKeywordParam(next.keyword ?? '')
  if (kw !== '') query.keyword = kw
  return query
}

function replaceFilters(next: { family?: string; module?: string; keyword?: string }): void {
  void router.replace({
    name: errorCodesName.value,
    query: filterQuery(next),
    hash: route.hash
  })
}

function selectFamily(nextFamily: string | undefined): void {
  replaceFilters({
    family: nextFamily === family.value ? undefined : nextFamily,
    module: moduleName.value,
    keyword: keywordInput.value
  })
}

function onModuleChange(event: Event): void {
  const value = (event.target as HTMLSelectElement).value
  replaceFilters({
    family: family.value,
    module: value === '' ? undefined : value,
    keyword: keywordInput.value
  })
}

watch(keywordInput, (value) => {
  if (keywordTimer !== undefined) window.clearTimeout(keywordTimer)
  keywordTimer = window.setTimeout(() => {
    keywordTimer = undefined
    if (normalizeKeywordParam(value) === keyword.value) return
    replaceFilters({ family: family.value, module: moduleName.value, keyword: value })
  }, 200)
})

function submitKeyword(): void {
  if (keywordTimer !== undefined) {
    window.clearTimeout(keywordTimer)
    keywordTimer = undefined
  }
  replaceFilters({ family: family.value, module: moduleName.value, keyword: keywordInput.value })
}

function clearFilters(): void {
  if (keywordTimer !== undefined) {
    window.clearTimeout(keywordTimer)
    keywordTimer = undefined
  }
  keywordInput.value = ''
  void router.replace({ name: errorCodesName.value, query: {}, hash: route.hash })
}

const hasActiveFilter = computed(
  () => family.value !== undefined || moduleName.value !== undefined || keyword.value !== ''
)

const filtered = computed(() =>
  filterErrorCodes(catalog, {
    family: family.value,
    module: moduleName.value,
    keyword: keyword.value
  })
)

const groups = computed<HelpErrorGroup[]>(() =>
  groupErrorCodes({ ...catalog, entries: filtered.value })
)

function groupCount(group: HelpErrorGroup): number {
  return group.modules.reduce((sum, mod) => sum + mod.entries.length, 0)
}

/* 展开态与 hash 直达（筛选保留当前 hash；点击条目不改 hash；复制链接才生成 #code） */
const expanded = ref<Set<string>>(new Set())
const badHashCode = ref('')
const copiedCode = ref('')
const copyFailedCode = ref('')

function entryByCode(code: string): HelpErrorCodeEntry | null {
  const target = code.trim().toUpperCase()
  if (target === '') return null
  return catalog.entries.find((entry) => entry.code.toUpperCase() === target) ?? null
}

function decodeHash(raw: string): string {
  try {
    return decodeURIComponent(raw)
  } catch {
    return raw
  }
}

function applyHash(hash: string): void {
  const raw = hash.startsWith('#') ? hash.slice(1) : hash
  const code = decodeHash(raw).trim()
  if (code === '') {
    badHashCode.value = ''
    return
  }
  const entry = entryByCode(code)
  if (entry === null) {
    badHashCode.value = code
    return
  }
  badHashCode.value = ''
  if (!expanded.value.has(entry.code)) {
    const next = new Set(expanded.value)
    next.add(entry.code)
    expanded.value = next
  }
  void nextTick(() => {
    const el = document.getElementById(`error-${entry.code}`)
    el?.scrollIntoView({
      block: 'start',
      behavior: prefersReducedMotion() ? 'auto' : 'smooth'
    })
  })
}

watch(
  () => route.hash,
  (hash) => {
    applyHash(hash)
  },
  { immediate: true }
)

onMounted(() => {
  applyHash(route.hash)
})

function toggleEntry(code: string): void {
  const next = new Set(expanded.value)
  if (next.has(code)) next.delete(code)
  else next.add(code)
  expanded.value = next
}

function dismissBadHash(): void {
  badHashCode.value = ''
}

function copyEntryLink(entry: HelpErrorCodeEntry): void {
  const path = isEn.value ? '/en/docs/error-codes' : '/docs/error-codes'
  const link = `${absoluteSiteUrl(path)}#${entry.code}`
  void copyText(link).then((ok) => {
    if (ok) {
      copiedCode.value = entry.code
      copyFailedCode.value = ''
      const timer = window.setTimeout(() => {
        copiedCode.value = ''
        copyTimers.delete(timer)
      }, 1500)
      copyTimers.add(timer)
    } else {
      copyFailedCode.value = entry.code
      selectElementText(document.getElementById(`error-code-${entry.code}`))
    }
  })
}

/* 工具栏通用搜索（跳转文档站搜索） */
const siteSearchKeyword = ref('')
const siteSearchHint = ref(false)
const searchWrap = ref<HTMLElement | null>(null)

function submitSiteSearch(): void {
  const q = normalizeKeywordParam(siteSearchKeyword.value)
  if (q === '') {
    siteSearchHint.value = true
    searchWrap.value?.querySelector('input')?.focus()
    return
  }
  siteSearchHint.value = false
  void router.push({ name: docsName.value, query: { q } })
}

onUnmounted(() => {
  if (keywordTimer !== undefined) window.clearTimeout(keywordTimer)
  for (const timer of copyTimers) window.clearTimeout(timer)
  copyTimers.clear()
})
</script>

<template>
  <DocsShell>
    <template #search>
      <div ref="searchWrap" class="search-wrap">
        <SearchBar
          v-model="siteSearchKeyword"
          :placeholder="t('search.placeholder')"
          :label="t('search.label')"
          @submit="submitSiteSearch"
        />
      </div>
    </template>
    <p v-if="siteSearchHint" class="search-hint" role="status" aria-live="polite">
      {{ t('search.emptyHint') }}
    </p>

    <div class="errors-layout">
      <h1 class="page-title">{{ t('errors.title') }}</h1>
      <p class="page-lead">{{ t('errors.lead') }}</p>

      <div v-if="badHashCode !== ''" class="notice notice-warning" role="status">
        <span>{{ t('errors.badHash', { code: badHashCode }) }}</span>
        <button type="button" class="text-button" @click="dismissBadHash">
          {{ t('errors.dismiss') }}
        </button>
      </div>

      <div class="errors-filter">
        <div class="filter-row">
          <label class="sr-only" for="error-keyword">{{ t('errors.searchLabel') }}</label>
          <input
            id="error-keyword"
            v-model="keywordInput"
            class="search-bar-input filter-search-input"
            type="search"
            :maxlength="HELP_SEARCH_MAX_QUERY_LENGTH"
            :placeholder="t('errors.searchPlaceholder')"
            :aria-label="t('errors.searchLabel')"
            @keydown.enter.prevent="submitKeyword"
          />
        </div>

        <div class="family-chips" role="group" :aria-label="t('errors.familyLabel')">
          <button
            type="button"
            class="chip-button"
            :aria-pressed="familyFilter === undefined"
            @click="selectFamily(undefined)"
          >
            {{ t('errors.familyAll') }}
          </button>
          <button
            v-for="item in families"
            :key="item"
            type="button"
            class="chip-button"
            :aria-pressed="familyFilter === item"
            @click="selectFamily(item)"
          >
            {{ item }}
          </button>
        </div>

        <div class="filter-row">
          <label class="sr-only" for="error-module">{{ t('errors.moduleLabel') }}</label>
          <select
            id="error-module"
            class="select-input"
            :value="moduleFilter ?? ''"
            :aria-label="t('errors.moduleLabel')"
            @change="onModuleChange"
          >
            <option value="">{{ t('errors.moduleAll') }}</option>
            <option v-for="mod in modules" :key="mod" :value="mod">{{ mod }}</option>
          </select>

          <button v-if="hasActiveFilter" type="button" class="text-button" @click="clearFilters">
            {{ t('errors.clear') }}
          </button>
        </div>
      </div>

      <p class="muted" role="status" aria-live="polite">
        <template v-if="hasActiveFilter">
          {{ t('errors.filtered', { shown: filtered.length, total: catalog.total }) }}
        </template>
        <template v-else>
          {{ t('errors.total', { total: catalog.total, families: catalog.families.length }) }}
        </template>
      </p>

      <div v-if="filtered.length === 0" class="empty-state">
        <h2 class="empty-state-title">
          {{ catalog.entries.length === 0 ? t('errors.catalogEmpty') : t('errors.emptyTitle') }}
        </h2>
        <p class="empty-state-desc">{{ t('errors.emptyDesc') }}</p>
        <div class="empty-actions">
          <button v-if="hasActiveFilter" type="button" class="filled-button" @click="clearFilters">
            {{ t('errors.clear') }}
          </button>
        </div>
      </div>

      <div v-else class="error-groups">
        <section v-for="group in groups" :key="group.family" class="error-group">
          <h2 class="error-family-title">{{ group.family }} · {{ groupCount(group) }}</h2>
          <div v-for="mod in group.modules" :key="`${group.family}-${mod.module}`" class="error-module">
            <h3 class="error-module-title">{{ mod.module }} · {{ mod.entries.length }}</h3>
            <article
              v-for="entry in mod.entries"
              :id="`error-${entry.code}`"
              :key="entry.code"
              class="error-card"
            >
              <button
                type="button"
                class="error-card-header"
                :aria-expanded="expanded.has(entry.code)"
                :aria-controls="`error-body-${entry.code}`"
                @click="toggleEntry(entry.code)"
              >
                <span class="error-code">{{ entry.code }}</span>
                <span class="error-message">{{ helpErrorMessage(entry, lang) }}</span>
                <span class="sr-only">
                  {{ expanded.has(entry.code) ? t('errors.collapse') : t('errors.expand') }}
                </span>
                <ChevronUp v-if="expanded.has(entry.code)" :size="18" aria-hidden="true" />
                <ChevronDown v-else :size="18" aria-hidden="true" />
              </button>
              <div
                v-if="expanded.has(entry.code)"
                :id="`error-body-${entry.code}`"
                class="error-card-body"
              >
                <div class="fixed-messages">
                  <div>
                    <span class="fixed-messages-label">{{ t('errors.chineseLabel') }}：</span>
                    <span>{{ entry.messageZh }}</span>
                  </div>
                  <div>
                    <span class="fixed-messages-label">{{ t('errors.englishLabel') }}：</span>
                    <span>{{ entry.messageEn }}</span>
                  </div>
                  <p class="muted fixed-hint">{{ t('errors.fixedFrom') }}</p>
                </div>

                <dl class="detail-grid">
                  <dt>{{ t('errors.meaning') }}</dt>
                  <dd>{{ helpErrorMeaning(entry, lang) }}</dd>
                  <dt>{{ t('errors.trigger') }}</dt>
                  <dd>{{ helpErrorTrigger(entry, lang) }}</dd>
                  <dt>{{ t('errors.suggestion') }}</dt>
                  <dd>{{ helpErrorSuggestion(entry, lang) }}</dd>
                  <dt>{{ t('errors.relatedInterfaces') }}</dt>
                  <dd class="mono">
                    {{ entry.relatedInterfaces.length > 0 ? entry.relatedInterfaces.join('  ') : '—' }}
                  </dd>
                  <dt>{{ t('errors.familyTag') }}</dt>
                  <dd><span class="chip">{{ entry.family }}</span></dd>
                  <dt>{{ t('errors.moduleTag') }}</dt>
                  <dd><span class="chip">{{ entry.module }}</span></dd>
                </dl>

                <div class="error-card-actions">
                  <button
                    type="button"
                    class="text-button"
                    :aria-label="`${t('errors.copyLink')} ${entry.code}`"
                    @click="copyEntryLink(entry)"
                  >
                    <Link2 :size="14" aria-hidden="true" />
                    {{ copiedCode === entry.code ? t('errors.linkCopied') : t('errors.copyLink') }}
                  </button>
                  <span
                    v-if="copyFailedCode === entry.code"
                    class="muted"
                    role="status"
                    aria-live="polite"
                  >
                    {{ t('errors.copyFailed') }}
                  </span>
                </div>
              </div>
            </article>
          </div>
        </section>
      </div>
    </div>
  </DocsShell>
</template>
