<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { RouteLocationRaw } from 'vue-router'
import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp, ExternalLink } from 'lucide-vue-next'
import { t, translate } from '@/i18n'
import type { SiteLang } from '@/i18n'
import { helpDocs, helpErrors, helpNav, helpVersions } from '@/data/help'
import type { HelpDoc, HelpReleaseEntry } from '@/types/help'
import {
  copyText,
  normalizeKeywordParam,
  prefersReducedMotion,
  relatedErrorTarget,
  selectElementText,
  withBase
} from '@/utils/site'
import DocsShell from '@/components/DocsShell.vue'
import SearchBar from '@/components/SearchBar.vue'
import NotFoundView from './NotFoundView.vue'

const route = useRoute()
const router = useRouter()

const lang = computed<SiteLang>(() => (route.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'))
const isEn = computed(() => lang.value === 'en-US')
const docsName = computed(() => (isEn.value ? 'docs-en' : 'docs'))
const errorCodesName = computed(() => (isEn.value ? 'error-codes-en' : 'error-codes'))
const docRouteName = computed(() => (isEn.value ? 'doc-en' : 'doc'))
const nav = computed(() => helpNav[lang.value])
const categories = computed(() => [...nav.value.categories].sort((a, b) => a.order - b.order))

const slug = computed(() => {
  const raw = route.params.slug
  if (typeof raw === 'string') return raw
  if (Array.isArray(raw)) return raw.join('/')
  return ''
})

const primaryDoc = computed(() => helpDocs[lang.value].docs[slug.value])
const zhDoc = computed(() => helpDocs['zh-CN'].docs[slug.value])
const usedFallback = computed(
  () => primaryDoc.value === undefined && isEn.value && zhDoc.value !== undefined
)
const doc = computed<HelpDoc | null>(() => primaryDoc.value ?? (usedFallback.value ? zhDoc.value ?? null : null))

const categoryTitle = computed(() => {
  const current = doc.value
  if (!current) return ''
  return categories.value.find((item) => item.category === current.category)?.title ?? current.category
})

const tocOpen = ref(false)

function relatedLink(value: string): RouteLocationRaw {
  const target = relatedErrorTarget(value, helpErrors)
  if (target.code !== undefined) {
    return { name: errorCodesName.value, hash: `#${target.code}` }
  }
  if (target.family !== undefined) {
    return { name: errorCodesName.value, query: { family: target.family } }
  }
  return { name: errorCodesName.value, query: { keyword: target.keyword ?? value } }
}

function titleForSlug(target: string | null): string {
  if (target === null) return ''
  const direct = helpDocs[lang.value].docs[target]?.title
  if (direct !== undefined) return direct
  for (const cat of nav.value.categories) {
    const hit = cat.docs.find((item) => item.slug === target)
    if (hit !== undefined) return hit.title
  }
  return target
}

const prevTitle = computed(() => titleForSlug(doc.value?.prev ?? null))
const nextTitle = computed(() => titleForSlug(doc.value?.next ?? null))

/* 工具栏搜索（跳到文档站搜索） */
const searchKeyword = ref('')
const searchHint = ref(false)
const searchWrap = ref<HTMLElement | null>(null)

function submitSearch(): void {
  const q = normalizeKeywordParam(searchKeyword.value)
  if (q === '') {
    searchHint.value = true
    searchWrap.value?.querySelector('input')?.focus()
    return
  }
  searchHint.value = false
  void router.push({ name: docsName.value, query: { q } })
}

/* 文档正文增强：代码块复制按钮、站内链接补 base 与 SPA 委托 */
const contentRef = ref<HTMLElement | null>(null)
const timers = new Set<number>()

function unwrapCodeWraps(container: HTMLElement): void {
  container.querySelectorAll('.code-wrap').forEach((wrap) => {
    const pre = wrap.querySelector('pre')
    if (pre !== null && wrap.parentNode !== null) {
      wrap.parentNode.insertBefore(pre, wrap)
    }
    wrap.remove()
  })
}

function enhanceContent(): void {
  const container = contentRef.value
  if (container === null) return
  unwrapCodeWraps(container)
  container.querySelectorAll('pre').forEach((pre) => {
    const wrap = document.createElement('div')
    wrap.className = 'code-wrap'
    pre.parentNode?.insertBefore(wrap, pre)
    wrap.appendChild(pre)
    const codeEl = pre.querySelector('code')
    const langMatch = codeEl?.className.match(/language-([A-Za-z0-9_+-]+)/)
    if (langMatch) {
      const langLabel = document.createElement('span')
      langLabel.className = 'code-lang'
      langLabel.textContent = langMatch[1]
      wrap.appendChild(langLabel)
    }
    const btn = document.createElement('button')
    btn.type = 'button'
    btn.className = 'code-copy dg-code-copy'
    btn.textContent = t('copy.button')
    btn.setAttribute('aria-label', t('copy.codeAria'))
    wrap.appendChild(btn)
  })
  container.querySelectorAll('a[href]').forEach((node) => {
    const anchor = node as HTMLAnchorElement
    const raw = anchor.getAttribute('href') ?? ''
    if (raw.startsWith('/docs') || raw.startsWith('/en/docs')) {
      anchor.dataset.route = raw
      anchor.setAttribute('href', withBase(raw))
    }
  })
}

function onContentClick(event: MouseEvent): void {
  const target = event.target as HTMLElement | null
  if (target === null) return
  const copyBtn = target.closest('button.dg-code-copy') as HTMLButtonElement | null
  if (copyBtn !== null) {
    const codeEl = copyBtn.closest('.code-wrap')?.querySelector('code') ?? null
    const text = codeEl?.textContent ?? ''
    void copyText(text).then((ok) => {
      copyBtn.textContent = ok ? t('copy.copied') : t('copy.failed')
      if (!ok) selectElementText(codeEl)
      const timer = window.setTimeout(() => {
        copyBtn.textContent = t('copy.button')
        timers.delete(timer)
      }, 1500)
      timers.add(timer)
    })
    return
  }
  const anchor = target.closest('a') as HTMLAnchorElement | null
  if (anchor === null) return
  const routeHref = anchor.dataset.route
  if (
    routeHref !== undefined &&
    event.button === 0 &&
    !event.metaKey &&
    !event.ctrlKey &&
    !event.shiftKey &&
    !event.altKey
  ) {
    event.preventDefault()
    void router.push(routeHref)
  }
}

function jumpToHeading(id: string): void {
  const el = document.getElementById(id)
  if (el === null) return
  el.scrollIntoView({ block: 'start', behavior: prefersReducedMotion() ? 'auto' : 'smooth' })
  if (typeof history !== 'undefined' && typeof history.replaceState === 'function') {
    history.replaceState(null, '', `#${id}`)
  }
}

const releases = computed<HelpReleaseEntry[]>(() => [...helpVersions.releases])

function releaseNotes(release: HelpReleaseEntry): string {
  if (isEn.value) return release.notesEn !== '' ? release.notesEn : release.notes
  return release.notes !== '' ? release.notes : release.notesEn
}

watch(
  () => [doc.value?.title, lang.value],
  () => {
    if (typeof document === 'undefined') return
    const current = doc.value
    document.title =
      current !== null
        ? `${current.title} · ${translate(lang.value, 'brand.title')}`
        : `${translate(lang.value, 'page.doc.title')} · ${translate(lang.value, 'brand.title')}`
  },
  { immediate: true }
)

watch(
  () => doc.value?.html,
  async () => {
    await nextTick()
    enhanceContent()
  }
)

watch(lang, async () => {
  await nextTick()
  enhanceContent()
})

watch(slug, () => {
  tocOpen.value = false
  if (typeof window !== 'undefined') window.scrollTo({ top: 0 })
})

onMounted(() => {
  void nextTick().then(() => enhanceContent())
})

onUnmounted(() => {
  for (const timer of timers) window.clearTimeout(timer)
  timers.clear()
})
</script>

<template>
  <NotFoundView v-if="doc === null" />
  <DocsShell v-else>
    <template #search>
      <div ref="searchWrap" class="search-wrap">
        <SearchBar
          v-model="searchKeyword"
          :placeholder="t('search.placeholder')"
          :label="t('search.label')"
          @submit="submitSearch"
        />
      </div>
    </template>
    <p v-if="searchHint" class="search-hint" role="status" aria-live="polite">
      {{ t('search.emptyHint') }}
    </p>

    <nav class="breadcrumb" :aria-label="t('a11y.breadcrumb')">
      <RouterLink :to="{ name: docsName }">{{ t('docs.breadcrumbDocs') }}</RouterLink>
      <span class="breadcrumb-sep" aria-hidden="true">/</span>
      <span>{{ categoryTitle }}</span>
      <span class="breadcrumb-sep" aria-hidden="true">/</span>
      <span>{{ doc.title }}</span>
    </nav>

    <div v-if="usedFallback" class="notice notice-warning" role="status">
      {{ t('common.onlyZhFallback') }}
    </div>

    <div class="doc-layout" :class="{ 'no-toc': doc.headings.length === 0 }">
      <article>
        <header class="doc-header">
          <h1 class="doc-title">{{ doc.title }}</h1>
          <p class="doc-summary">{{ doc.summary }}</p>
          <div class="doc-meta">
            <span class="chip chip-primary">{{ categoryTitle }}</span>
            <span>{{ t('docs.updated', { date: doc.updated }) }}</span>
          </div>
        </header>

        <div v-if="doc.relatedErrorCodes.length > 0" class="related-block">
          <p class="chip-row-label">{{ t('docs.relatedErrorCodes') }}</p>
          <div class="chip-row">
            <RouterLink
              v-for="code in doc.relatedErrorCodes"
              :key="code"
              class="chip chip-primary"
              :to="relatedLink(code)"
            >
              {{ code }}
            </RouterLink>
          </div>
        </div>

        <div v-if="doc.headings.length > 0" class="doc-toc-mobile">
          <button
            type="button"
            class="text-button toc-toggle"
            :aria-expanded="tocOpen"
            aria-controls="doc-toc-mobile-list"
            @click="tocOpen = !tocOpen"
          >
            {{ t('docs.tocCount', { n: doc.headings.length }) }}
            <ChevronUp v-if="tocOpen" :size="16" aria-hidden="true" />
            <ChevronDown v-else :size="16" aria-hidden="true" />
          </button>
          <ul v-if="tocOpen" id="doc-toc-mobile-list" class="toc-list">
            <li v-for="heading in doc.headings" :key="heading.id">
              <a class="toc-link" :class="`level-${heading.level}`" href="#" @click.prevent="jumpToHeading(heading.id)">
                {{ heading.text }}
              </a>
            </li>
          </ul>
        </div>

        <div
          ref="contentRef"
          class="m3-doc"
          v-html="doc.html"
          @click="onContentClick"
        ></div>

        <template v-if="doc.category === 'changelog'">
          <section class="section" aria-labelledby="changelog-history-title">
            <h2 id="changelog-history-title" class="section-heading">{{ t('changelog.history') }}</h2>
            <div class="release-list">
              <article
                v-for="release in releases"
                :key="release.tag"
                class="release-card"
                :class="{ latest: release.latest }"
              >
                <div class="release-header">
                  <h3 class="release-tag">{{ release.tag }}</h3>
                  <span v-if="release.latest" class="badge">{{ t('download.versions.latestBadge') }}</span>
                  <span class="release-date">{{ release.date }}</span>
                </div>
                <div class="release-notes m3-doc" v-html="releaseNotes(release)"></div>
                <a :href="release.releaseUrl" target="_blank" rel="noopener noreferrer" class="doc-back-link">
                  {{ t('download.versions.releaseLink') }}
                  <span class="sr-only">{{ t('a11y.external') }}</span>
                  <ExternalLink :size="14" aria-hidden="true" />
                </a>
              </article>
            </div>
          </section>
        </template>

        <nav class="doc-nav" aria-label="prev-next">
          <RouterLink
            v-if="doc.prev !== null"
            class="doc-nav-card"
            :to="{ name: docRouteName, params: { slug: doc.prev } }"
          >
            <span class="doc-nav-label">
              <ChevronLeft :size="14" aria-hidden="true" />
              {{ t('docs.prev') }}
            </span>
            <span class="doc-nav-title">{{ prevTitle }}</span>
          </RouterLink>
          <span v-else></span>
          <RouterLink
            v-if="doc.next !== null"
            class="doc-nav-card"
            :to="{ name: docRouteName, params: { slug: doc.next } }"
          >
            <span class="doc-nav-label">
              {{ t('docs.next') }}
              <ChevronRight :size="14" aria-hidden="true" />
            </span>
            <span class="doc-nav-title">{{ nextTitle }}</span>
          </RouterLink>
        </nav>

        <RouterLink class="doc-back-link" :to="{ name: docsName }">
          {{ t('docs.backToDocs') }}
        </RouterLink>
      </article>

      <aside v-if="doc.headings.length > 0" class="doc-toc" :aria-label="t('docs.tocTitle')">
        <p class="doc-toc-title">{{ t('docs.tocTitle') }}</p>
        <ul class="toc-list">
          <li v-for="heading in doc.headings" :key="heading.id">
            <a class="toc-link" :class="`level-${heading.level}`" href="#" @click.prevent="jumpToHeading(heading.id)">
              {{ heading.text }}
            </a>
          </li>
        </ul>
      </aside>
    </div>
  </DocsShell>
</template>
