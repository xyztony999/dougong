<script setup lang="ts">
/**
 * 帮助首页（PageSpec admin/readonly 4.1，FR-13 / S-98-01；路由 /help）：
 * Hero（标题 / 说明 / 大搜索框 / 信息行）+ 9 分类入口卡片（nav.categories 按 order；
 * 点击页内展开文档行，单展开手风琴默认全折叠；分类标题取 nav 不硬编码）+
 * 错误码查询入口横幅；**首页不渲染任何错误码列表 / 表格 / 条目**。
 * 当前面板版本取既有 versionGet({ silent: true })：失败 / 无 version 静默隐藏，不阻塞页面。
 * admin / readonly / 自定义角色同一界面同一数据（无负空间、无写入口）。
 */
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { InputInst } from 'naive-ui'
import { t, currentLang } from '@/i18n'
import { versionGet } from '@/api/panel'
import { HELP_SEARCH_MAX_QUERY_LENGTH } from '@/types/help'
import type { HelpData } from '../data'
import { latestUpdated } from '../helpUtils'

const props = defineProps<{ data: HelpData }>()
const router = useRouter()

const nav = computed(() => props.data.nav[currentLang.value])
const categories = computed(() =>
  [...nav.value.categories].sort((a, b) => a.order - b.order)
)
const latestUpdatedText = computed(() => {
  const value = latestUpdated(nav.value)
  return value === '' ? '—' : value
})

const keyword = ref('')
const searchError = ref(false)
const searchInput = ref<InputInst | null>(null)

function submitSearch(): void {
  const q = keyword.value.trim().slice(0, HELP_SEARCH_MAX_QUERY_LENGTH)
  if (q === '') {
    searchError.value = true
    searchInput.value?.focus()
    return
  }
  searchError.value = false
  void router.push({ name: 'help-search', query: { q } })
}

const activeCategory = ref<string | null>(null)
const expanded = computed(() => {
  const key = activeCategory.value
  if (key === null) return null
  return categories.value.find((cat) => cat.category === key) ?? null
})

function toggleCategory(category: string, count: number): void {
  if (count === 0) return
  activeCategory.value = activeCategory.value === category ? null : category
}

function openErrorCodes(): void {
  void router.push({ name: 'help-error-codes' })
}

/** 当前面板版本（可选）：versionGet({ silent: true }) 仅在进入首页时调用一次；失败静默 */
const panelVersion = ref<string | null>(null)
onMounted(() => {
  void versionGet({ silent: true })
    .then((result) => {
      if (typeof result.version === 'string' && result.version !== '') {
        panelVersion.value = result.version
      }
    })
    .catch(() => {
      // 版本为附加信息：静默降级，不影响帮助首页
    })
})
</script>

<template>
  <div class="help-home">
    <section class="help-hero">
      <h1 class="help-hero-title">{{ t('帮助') }}</h1>
      <p class="help-hero-lead">
        {{ t('这里收着斗拱面板的功能说明、常见问题、排障步骤和全部错误码。内容随面板版本一起发布，离线也能查。') }}
      </p>
      <div class="help-big-search">
        <n-input
          ref="searchInput"
          v-model:value="keyword"
          size="large"
          :maxlength="HELP_SEARCH_MAX_QUERY_LENGTH"
          :placeholder="t('搜索帮助文档和错误码，例如 MIG_007')"
          :input-props="{ 'aria-label': t('搜索帮助文档和错误码') }"
          @keyup.enter="submitSearch"
        />
        <n-button type="primary" size="large" @click="submitSearch">{{ t('搜索') }}</n-button>
      </div>
      <div v-if="searchError" class="help-search-hint" role="status" aria-live="polite">
        {{ t('输入关键词后再搜索。') }}
      </div>
      <p class="help-info-line">
        <span>
          {{ t('共 {docCount} 篇文档 · {errorCount} 个错误码 · 最近更新 {latestUpdated}', {
            docCount: props.data.meta.docCount,
            errorCount: props.data.meta.errorCount,
            latestUpdated: latestUpdatedText
          }) }}
        </span>
        <span v-if="panelVersion !== null">
          · {{ t('当前面板版本 {version}', { version: panelVersion }) }}
        </span>
      </p>
    </section>

    <section class="help-section">
      <h2 class="help-section-title">{{ t('文档分类') }}</h2>
      <n-empty v-if="categories.length === 0" :description="t('帮助内容暂时不可用。')">
        <p class="help-empty-note">{{ t('请重新加载面板后再试。') }}</p>
      </n-empty>
      <template v-else>
        <div class="help-cat-grid">
          <button
            v-for="cat in categories"
            :key="cat.category"
            type="button"
            class="help-cat-card"
            :class="{ 'help-cat-active': activeCategory === cat.category }"
            :aria-expanded="activeCategory === cat.category"
            :disabled="cat.docs.length === 0"
            @click="toggleCategory(cat.category, cat.docs.length)"
          >
            <span class="help-cat-title">{{ cat.title }}</span>
            <span class="help-cat-count">
              {{ cat.docs.length === 0 ? t('暂无文档') : t('{n} 篇文档', { n: cat.docs.length }) }}
            </span>
          </button>
        </div>

        <div v-if="expanded !== null" class="help-cat-docs">
          <p v-if="expanded.docs.length === 0" class="help-empty-note">
            {{ t('这个分类暂时没有文档。') }}
          </p>
          <div v-for="doc in expanded.docs" :key="doc.slug" class="help-cat-doc-row">
            <div class="help-cat-doc-main">
              <router-link
                class="help-doc-link"
                :to="{ name: 'help-doc', params: { slug: doc.slug } }"
              >
                {{ doc.title }}
              </router-link>
              <p class="help-doc-summary">{{ doc.summary }}</p>
            </div>
            <span class="help-doc-updated">{{ t('更新于 {date}', { date: doc.updated }) }}</span>
          </div>
        </div>
      </template>
    </section>

    <section class="help-section">
      <n-alert type="info" :show-icon="true" class="help-error-banner">
        {{ t('遇到报错时，可以在错误码查询里按错误码、码族或关键词查全部 {n} 个错误码，看含义、触发原因和处理建议。', { n: props.data.meta.errorCount }) }}
        <n-button text type="primary" size="small" class="help-error-banner-btn" @click="openErrorCodes">
          {{ t('打开错误码查询') }}
        </n-button>
      </n-alert>
    </section>
  </div>
</template>

<style scoped>
.help-home {
  max-width: 1120px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.help-hero {
  padding: 32px 24px;
  background: var(--dg-surface-1);
  border: 1px solid var(--dg-line);
  border-radius: 12px;
}
.help-hero-title {
  margin: 0 0 8px;
  font-size: 30px;
  font-weight: 600;
}
.help-hero-lead {
  margin: 0 0 20px;
  color: var(--dg-text-2);
  line-height: 1.6;
}
.help-big-search {
  display: flex;
  gap: 8px;
}
.help-search-hint {
  margin-top: 6px;
  font-size: 12px;
  color: var(--dg-warn);
}
.help-info-line {
  margin: 16px 0 0;
  font-size: 13px;
  color: var(--dg-text-2);
}
.help-section-title {
  margin: 0 0 12px;
  font-size: 18px;
  font-weight: 600;
}
.help-empty-note {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--dg-text-3);
}
.help-cat-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 12px;
}
.help-cat-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  padding: 16px 18px;
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  background: var(--dg-surface-1);
  color: var(--dg-text-1);
  cursor: pointer;
  text-align: left;
  transition: background 0.15s ease, border-color 0.15s ease;
}
.help-cat-card:hover:not(:disabled) {
  background: var(--dg-surface-2);
  border-color: var(--dg-primary);
}
.help-cat-card.help-cat-active {
  border-color: var(--dg-primary);
  background: var(--dg-surface-2);
}
.help-cat-card:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}
.help-cat-title {
  font-size: 15px;
  font-weight: 600;
}
.help-cat-count {
  font-size: 12px;
  color: var(--dg-text-3);
}
.help-cat-docs {
  margin-top: 12px;
  padding: 12px 16px;
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  background: var(--dg-surface-1);
}
.help-cat-doc-row {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 0;
  border-bottom: 1px solid var(--dg-line);
}
.help-cat-doc-row:last-child {
  border-bottom: none;
}
.help-cat-doc-main {
  min-width: 0;
}
.help-doc-link {
  color: var(--dg-primary);
  font-weight: 600;
  text-decoration: none;
}
.help-doc-link:hover {
  text-decoration: underline;
}
.help-doc-summary {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--dg-text-2);
}
.help-doc-updated {
  flex: none;
  font-size: 12px;
  color: var(--dg-text-3);
}
.help-error-banner-btn {
  margin-left: 8px;
}
</style>
