<script setup lang="ts">
/**
 * 文档阅读视图（PageSpec admin/readonly 4.2，FR-14 / S-98-02；/help/docs/:slug(.*)）：
 * 顶部操作条（面包屑 + 紧凑搜索）→ 三栏（侧栏 240px / 正文 ≤820px / 页内目录 200px ≥1280px）；
 * 文章头 H1 + 摘要 + 分类 NTag + 更新日期；相关错误码 chips（精确码 → ?code=；码族 → ?family=；
 * 否则 ?keyword=）；受控安全 HTML 正文（v-html 仅 doc.html；渲染后 DOM 注入代码块复制与站内链接委托）；
 * 上一篇 / 下一篇；未找到态 / 目标语言缺失回退中文提示 / 渲染异常错误边界；
 * 卸载断开 IntersectionObserver 并清理增强（定时器 / 事件监听）。
 */
import { computed, nextTick, onErrorCaptured, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { t, currentLang } from '@/i18n'
import type { HelpCrumb } from '../helpUtils'
import {
  categoryTitle,
  docTitleForSlug,
  errorCodesQuery,
  prefersReducedMotion,
  relatedErrorTarget,
  selectElementText,
  writeHelpClipboard
} from '../helpUtils'
import type { HelpData } from '../data'
import type { HelpDoc } from '@/types/help'
import { enhanceDocBody } from '../helpDocEnhance'
import HelpShell from './HelpShell.vue'
import HelpDocSidebar from './HelpDocSidebar.vue'
import HelpDocToc from './HelpDocToc.vue'

const props = defineProps<{ data: HelpData; slug: string }>()
const router = useRouter()

const nav = computed(() => props.data.nav[currentLang.value])
const docs = computed(() => props.data.docs[currentLang.value])
const zhDocs = computed(() => props.data.docs['zh-CN'])

const primaryDoc = computed(() => docs.value.docs[props.slug])
const zhDoc = computed(() => zhDocs.value.docs[props.slug])
const fallbackZh = computed(
  () => primaryDoc.value === undefined && currentLang.value !== 'zh-CN' && zhDoc.value !== undefined
)
const doc = computed<HelpDoc | null>(
  () => primaryDoc.value ?? (fallbackZh.value ? zhDoc.value ?? null : null)
)

const crumbs = computed<HelpCrumb[]>(() => {
  const out: HelpCrumb[] = [{ label: t('帮助'), path: '/help' }]
  const current = doc.value
  if (current !== null) {
    out.push({ label: categoryTitle(nav.value, current.category) })
    out.push({ label: current.title })
  } else if (props.slug !== '') {
    out.push({ label: props.slug })
  }
  return out
})

function openRelated(value: string): void {
  const target = relatedErrorTarget(value, props.data.errors)
  void router.push({ name: target.name, query: errorCodesQuery(target.query) })
}

function goHome(): void {
  void router.push({ name: 'help' })
}

function goSearch(): void {
  void router.push({ name: 'help-search' })
}

/* ---------------- 正文增强 / 页内目录 / 滚动 ---------------- */

const bodyRef = ref<HTMLElement | null>(null)
const activeHeadingId = ref('')
const tocExpanded = ref(false)
const sidebarDrawerShow = ref(false)
const docRenderError = ref(false)

let observer: IntersectionObserver | undefined
let disposeEnhance: (() => void) | undefined

function clearEnhance(): void {
  disposeEnhance?.()
  disposeEnhance = undefined
}

function disconnectObserver(): void {
  observer?.disconnect()
  observer = undefined
}

function scrollToHeading(id: string, smooth = true): void {
  if (typeof document === 'undefined' || id === '') return
  const el = document.getElementById(id)
  if (el === null) return
  el.scrollIntoView({
    behavior: smooth && !prefersReducedMotion() ? 'smooth' : 'auto',
    block: 'start'
  })
}

function onTocSelect(id: string): void {
  activeHeadingId.value = id
  scrollToHeading(id)
  if (typeof window !== 'undefined' && window.history !== undefined) {
    window.history.replaceState(window.history.state, '', `#${id}`)
  }
}

function setupObserver(): void {
  disconnectObserver()
  if (typeof IntersectionObserver === 'undefined' || typeof document === 'undefined') return
  const current = doc.value
  if (current === null) return
  const targets = current.headings
    .map((heading) => document.getElementById(heading.id))
    .filter((el): el is HTMLElement => el !== null)
  if (targets.length === 0) return
  observer = new IntersectionObserver(
    (entries) => {
      const visible = entries
        .filter((entry) => entry.isIntersecting)
        .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top)
      const first = visible[0]
      if (first !== undefined && first.target.id !== '') activeHeadingId.value = first.target.id
    },
    { rootMargin: '-80px 0px -70% 0px', threshold: 0 }
  )
  for (const el of targets) observer.observe(el)
}

function reEnhance(): void {
  clearEnhance()
  if (typeof document === 'undefined') return
  const root = bodyRef.value
  if (root === null || doc.value === null) return
  disposeEnhance = enhanceDocBody(root, {
    onInternalLink: (path, hash) => {
      void router.push(`${path}${hash}`)
    },
    copy: writeHelpClipboard,
    copyLabel: () => t('复制'),
    copiedLabel: () => t('已复制'),
    copyFailedLabel: () => t('复制失败，已选中内容，请手动复制。'),
    selectText: selectElementText
  })
  setupObserver()
  if (typeof window !== 'undefined' && window.location.hash.startsWith('#h-')) {
    scrollToHeading(window.location.hash.slice(1), false)
  }
}

async function refreshBody(): Promise<void> {
  await nextTick()
  if (docRenderError.value) return
  reEnhance()
}

function onRetryRender(): void {
  // 置回 false 后由下方 watcher 统一触发一次正文增强 / 目录观察重建
  docRenderError.value = false
}

watch(
  () => [props.slug, doc.value?.html ?? '', currentLang.value, docRenderError.value],
  () => {
    if (docRenderError.value) return
    void refreshBody()
  }
)

watch(
  () => props.slug,
  () => {
    activeHeadingId.value = ''
    tocExpanded.value = false
    if (typeof window !== 'undefined') window.scrollTo(0, 0)
  }
)

onMounted(() => {
  void refreshBody()
})

onErrorCaptured(() => {
  docRenderError.value = true
  clearEnhance()
  disconnectObserver()
  return false
})

onUnmounted(() => {
  clearEnhance()
  disconnectObserver()
})
</script>

<template>
  <div class="help-doc-view">
    <help-shell :crumbs="crumbs" />

    <n-result
      v-if="doc === null"
      status="404"
      :title="t('没有找到这篇帮助文档')"
      :description="t('链接可能已经失效，或者这篇文档调整了位置。可以回到帮助首页重新查找。')"
    >
      <template #footer>
        <n-button type="primary" @click="goHome">{{ t('返回帮助首页') }}</n-button>
        <n-button @click="goSearch">{{ t('去搜索') }}</n-button>
      </template>
    </n-result>

    <n-result
      v-else-if="docRenderError"
      status="error"
      :title="t('文档内容显示失败')"
      :description="t('请重试或返回帮助首页。')"
    >
      <template #footer>
        <n-button type="primary" @click="onRetryRender">{{ t('重试') }}</n-button>
        <n-button @click="goHome">{{ t('返回帮助首页') }}</n-button>
      </template>
    </n-result>

    <template v-else-if="doc !== null">
      <n-alert
        v-if="fallbackZh"
        type="warning"
        class="help-lang-alert"
        :title="t('这篇文档暂时没有当前语言版本。')"
      >
        {{ t('下面显示的是中文内容。') }}
      </n-alert>

      <div class="help-doc-layout">
        <aside class="help-doc-side">
          <help-doc-sidebar
            :nav="nav"
            :current-slug="props.slug"
            :current-category="doc.category"
          />
        </aside>

        <div class="help-doc-main">
          <div class="help-doc-mobile-bar">
            <n-button
              size="small"
              :aria-label="t('打开文档目录')"
              @click="sidebarDrawerShow = true"
            >
              {{ t('文档目录') }}
            </n-button>
          </div>

          <div v-if="doc.headings.length > 0" class="help-toc-inline">
            <n-button
              text
              size="small"
              :aria-expanded="tocExpanded"
              @click="tocExpanded = !tocExpanded"
            >
              {{ t('本页目录（{n}）', { n: doc.headings.length }) }}
            </n-button>
            <help-doc-toc
              v-if="tocExpanded"
              :headings="doc.headings"
              :active-id="activeHeadingId"
              :hide-title="true"
              @select="onTocSelect"
            />
          </div>

          <article class="help-doc-article">
            <h1 class="help-doc-title">{{ doc.title }}</h1>
            <p class="help-doc-summary">{{ doc.summary }}</p>
            <div class="help-doc-meta">
              <n-tag size="small" :bordered="false">{{ categoryTitle(nav, doc.category) }}</n-tag>
              <span class="help-doc-updated">{{ t('更新于 {date}', { date: doc.updated }) }}</span>
            </div>

            <div v-if="doc.relatedErrorCodes.length > 0" class="help-related">
              <span class="help-related-label">{{ t('相关错误码') }}</span>
              <n-tag
                v-for="value in doc.relatedErrorCodes"
                :key="value"
                size="small"
                type="info"
                class="help-related-chip"
                role="button"
                tabindex="0"
                @click="openRelated(value)"
                @keyup.enter="openRelated(value)"
              >
                {{ value }}
              </n-tag>
            </div>

            <div ref="bodyRef" class="help-doc-body" v-html="doc.html" />

            <nav class="help-prevnext" :aria-label="t('文档导航')">
              <router-link
                v-if="doc.prev !== null"
                class="help-prevnext-card"
                :to="{ name: 'help-doc', params: { slug: doc.prev } }"
              >
                <span class="help-prevnext-label">{{ t('上一篇') }}</span>
                <span class="help-prevnext-title">{{ docTitleForSlug(docs.docs, nav, doc.prev) }}</span>
              </router-link>
              <span v-else class="help-prevnext-spacer" />
              <router-link
                v-if="doc.next !== null"
                class="help-prevnext-card help-prevnext-next"
                :to="{ name: 'help-doc', params: { slug: doc.next } }"
              >
                <span class="help-prevnext-label">{{ t('下一篇') }}</span>
                <span class="help-prevnext-title">{{ docTitleForSlug(docs.docs, nav, doc.next) }}</span>
              </router-link>
            </nav>

            <div class="help-doc-back">
              <router-link :to="{ name: 'help' }">{{ t('返回帮助首页') }}</router-link>
            </div>
          </article>
        </div>

        <aside v-if="doc.headings.length > 0" class="help-doc-toc">
          <help-doc-toc
            :headings="doc.headings"
            :active-id="activeHeadingId"
            @select="onTocSelect"
          />
        </aside>
      </div>

      <n-drawer v-model:show="sidebarDrawerShow" placement="left" :width="300">
        <n-drawer-content :title="t('文档目录')" closable>
          <help-doc-sidebar
            :nav="nav"
            :current-slug="props.slug"
            :current-category="doc.category"
            @navigate="sidebarDrawerShow = false"
          />
        </n-drawer-content>
      </n-drawer>
    </template>
  </div>
</template>

<style scoped>
.help-doc-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.help-lang-alert {
  margin: 0;
}
.help-doc-layout {
  display: grid;
  grid-template-columns: 240px minmax(0, 1fr) 200px;
  gap: 24px;
  align-items: start;
}
.help-doc-side {
  position: sticky;
  top: 0;
  max-height: calc(100vh - 120px);
  overflow-y: auto;
  padding: 4px 4px 12px 0;
}
.help-doc-main {
  min-width: 0;
  max-width: 820px;
  width: 100%;
}
.help-doc-mobile-bar {
  display: none;
  margin-bottom: 8px;
}
.help-toc-inline {
  display: none;
  margin-bottom: 12px;
  padding: 8px 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-1);
}
.help-doc-article {
  padding: 20px 24px;
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  background: var(--dg-surface-1);
}
.help-doc-title {
  margin: 0 0 8px;
  font-size: 26px;
  font-weight: 600;
}
.help-doc-summary {
  margin: 0 0 12px;
  color: var(--dg-text-2);
  line-height: 1.6;
}
.help-doc-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
}
.help-doc-updated {
  font-size: 12px;
  color: var(--dg-text-3);
}
.help-related {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
}
.help-related-label {
  font-size: 12px;
  color: var(--dg-text-3);
}
.help-related-chip {
  cursor: pointer;
}
.help-doc-body {
  line-height: 1.7;
  font-size: 14px;
  word-break: break-word;
}
.help-doc-body :deep(h2) {
  margin: 24px 0 10px;
  font-size: 20px;
  font-weight: 600;
  scroll-margin-top: 80px;
}
.help-doc-body :deep(h3) {
  margin: 20px 0 8px;
  font-size: 17px;
  font-weight: 600;
  scroll-margin-top: 80px;
}
.help-doc-body :deep(h4) {
  margin: 16px 0 6px;
  font-size: 15px;
  font-weight: 600;
  scroll-margin-top: 80px;
}
.help-doc-body :deep(p) {
  margin: 10px 0;
}
.help-doc-body :deep(a) {
  color: var(--dg-primary);
}
.help-doc-body :deep(hr) {
  border: none;
  border-top: 1px solid var(--dg-line);
  margin: 20px 0;
}
.help-doc-body :deep(code) {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  background: var(--dg-surface-3);
  border-radius: 4px;
  padding: 1px 4px;
}
.help-doc-body :deep(.help-code-block) {
  margin: 14px 0;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-2);
  overflow: hidden;
}
.help-doc-body :deep(.help-code-toolbar) {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  padding: 6px 10px;
  border-bottom: 1px solid var(--dg-line);
}
.help-doc-body :deep(.help-code-lang) {
  margin-right: auto;
  font-family: var(--dg-font-mono);
  font-size: 12px;
  color: var(--dg-text-3);
}
.help-doc-body :deep(.help-code-status) {
  font-size: 12px;
  color: var(--dg-warn);
}
.help-doc-body :deep(.help-copy-btn) {
  padding: 2px 10px;
  border: 1px solid var(--dg-line);
  border-radius: 6px;
  background: var(--dg-surface-1);
  color: var(--dg-text-1);
  font-size: 12px;
  cursor: pointer;
}
.help-doc-body :deep(.help-copy-btn:hover) {
  border-color: var(--dg-primary);
  color: var(--dg-primary);
}
.help-doc-body :deep(pre) {
  margin: 0;
  padding: 12px 14px;
  overflow-x: auto;
  font-family: var(--dg-font-mono);
  font-size: 13px;
  line-height: 1.6;
  white-space: pre;
  background: transparent;
}
.help-doc-body :deep(pre code) {
  background: transparent;
  padding: 0;
  font-size: 13px;
}
.help-doc-body :deep(.help-table-scroll) {
  margin: 14px 0;
  overflow-x: auto;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
}
.help-doc-body :deep(table) {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}
.help-doc-body :deep(th),
.help-doc-body :deep(td) {
  padding: 8px 12px;
  border-bottom: 1px solid var(--dg-line);
  text-align: left;
  vertical-align: top;
}
.help-doc-body :deep(th) {
  background: var(--dg-surface-2);
  font-weight: 600;
}
.help-doc-body :deep(blockquote) {
  margin: 14px 0;
  padding: 10px 14px;
  border-left: 3px solid var(--dg-primary);
  border-radius: 8px;
  background: var(--dg-surface-2);
}
.help-doc-body :deep(ul),
.help-doc-body :deep(ol) {
  padding-left: 22px;
  margin: 10px 0;
}
.help-prevnext {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-top: 24px;
}
.help-prevnext-card {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 12px 14px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  text-decoration: none;
  color: var(--dg-text-1);
  background: var(--dg-surface-2);
}
.help-prevnext-card:hover {
  border-color: var(--dg-primary);
}
.help-prevnext-next {
  align-items: flex-end;
  text-align: right;
}
.help-prevnext-label {
  font-size: 12px;
  color: var(--dg-text-3);
}
.help-prevnext-title {
  font-size: 13px;
  font-weight: 600;
}
.help-doc-back {
  margin-top: 16px;
  font-size: 13px;
}
.help-doc-back a {
  color: var(--dg-primary);
  text-decoration: none;
}
.help-doc-toc {
  position: sticky;
  top: 0;
  max-height: calc(100vh - 120px);
  overflow-y: auto;
}
@media (max-width: 1279px) {
  .help-doc-layout {
    grid-template-columns: 240px minmax(0, 1fr);
  }
  .help-doc-toc {
    display: none;
  }
  .help-toc-inline {
    display: block;
  }
}
@media (max-width: 960px) {
  .help-doc-layout {
    grid-template-columns: minmax(0, 1fr);
  }
  .help-doc-side {
    display: none;
  }
  .help-doc-mobile-bar {
    display: block;
  }
  .help-doc-article {
    padding: 16px;
  }
  .help-prevnext {
    grid-template-columns: 1fr;
  }
  .help-prevnext-next {
    align-items: flex-start;
    text-align: left;
  }
}
</style>
