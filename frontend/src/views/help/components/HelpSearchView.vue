<script setup lang="ts">
/**
 * 帮助搜索视图（PageSpec admin/readonly 4.3，FR-15 / S-98-03；/help/search?q=<keyword>）：
 * 大搜索框（预填 q，进入时 q 为空自动聚焦；输入 200ms 防抖 + router.replace 同步 q；
 * Enter / 点击「搜索」立即；空查询不执行 searchHelp，展示引导）；结果摘要与 50 条上限提示；
 * 分组顺序 = 先错误码组后文档组（组内保持 searchHelp 原顺序）；高亮先 escapeHtml 再包 <mark>；
 * 空查询引导 / 无结果引导（查看错误码大全 / 浏览文档分类 / 清空关键词）；不写存储、不记录关键词。
 */
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { InputInst } from 'naive-ui'
import { t, currentLang } from '@/i18n'
import {
  HELP_SEARCH_MAX_QUERY_LENGTH,
  HELP_SEARCH_RESULT_LIMIT,
  type HelpDocCategory,
  type HelpSearchResult
} from '@/types/help'
import { highlightPlainText, searchHelp } from '@/utils/helpSearch'
import type { HelpData } from '../data'
import { categoryTitle, HELP_INPUT_DEBOUNCE_MS, normalizeKeywordParam } from '../helpUtils'

const props = defineProps<{ data: HelpData }>()
const route = useRoute()
const router = useRouter()

const q = computed(() => normalizeKeywordParam(route.query.q))
const index = computed(() => props.data.search[currentLang.value])
const nav = computed(() => props.data.nav[currentLang.value])

const inputValue = ref(q.value)
const inputRef = ref<InputInst | null>(null)
let debounceTimer: number | undefined

watch(q, (value) => {
  if (value !== inputValue.value) inputValue.value = value
})

function clearTimer(): void {
  if (debounceTimer !== undefined) {
    window.clearTimeout(debounceTimer)
    debounceTimer = undefined
  }
}

function applyQuery(raw: string): void {
  const value = raw.trim().slice(0, HELP_SEARCH_MAX_QUERY_LENGTH)
  if (value === q.value) return
  void router.replace({ name: 'help-search', query: value === '' ? {} : { q: value } })
}

function onInput(value: string): void {
  inputValue.value = value
  clearTimer()
  debounceTimer = window.setTimeout(() => {
    debounceTimer = undefined
    applyQuery(inputValue.value)
  }, HELP_INPUT_DEBOUNCE_MS)
}

function submit(): void {
  clearTimer()
  applyQuery(inputValue.value)
}

function clearKeyword(): void {
  clearTimer()
  inputValue.value = ''
  applyQuery('')
}

const results = computed<HelpSearchResult[]>(() =>
  q.value === '' ? [] : searchHelp(index.value, q.value)
)
type ErrorResult = Extract<HelpSearchResult, { type: 'error' }>
type DocResult = Extract<HelpSearchResult, { type: 'doc' }>
const errorResults = computed<ErrorResult[]>(() =>
  results.value.filter((item): item is ErrorResult => item.type === 'error')
)
const docResults = computed<DocResult[]>(() =>
  results.value.filter((item): item is DocResult => item.type === 'doc')
)
const atLimit = computed(() => results.value.length === HELP_SEARCH_RESULT_LIMIT)

function categoryLabel(category: HelpDocCategory): string {
  return categoryTitle(nav.value, category)
}

function highlight(text: string): string {
  return highlightPlainText(text, q.value)
}

function openError(code: string): void {
  void router.push({ name: 'help-error-codes', query: { code } })
}

function openDoc(slug: string): void {
  void router.push({ name: 'help-doc', params: { slug } })
}

function goErrorCodes(): void {
  void router.push({ name: 'help-error-codes' })
}

function goHome(): void {
  void router.push({ name: 'help' })
}

onMounted(() => {
  if (q.value === '') {
    void nextTick(() => {
      inputRef.value?.focus()
    })
  }
})

onUnmounted(clearTimer)
</script>

<template>
  <div class="help-search-view">
    <h1 class="help-page-title">{{ t('搜索') }}</h1>
    <div class="help-big-search">
      <n-input
        ref="inputRef"
        :value="inputValue"
        size="large"
        :maxlength="HELP_SEARCH_MAX_QUERY_LENGTH"
        :placeholder="t('搜索帮助文档和错误码，例如 MIG_007')"
        :input-props="{ 'aria-label': t('搜索帮助文档和错误码') }"
        @update:value="onInput"
        @keyup.enter="submit"
      />
      <n-button type="primary" size="large" @click="submit">{{ t('搜索') }}</n-button>
    </div>

    <div v-if="q === ''" class="help-empty-guide">
      <h2 class="help-guide-title">{{ t('输入错误码或关键词开始搜索') }}</h2>
      <p class="help-guide-desc">
        {{ t('可以输入错误码（如 AUTH_001），也可以输入功能名称或问题描述，例如「备份」。') }}
      </p>
      <div class="help-guide-actions">
        <n-button type="primary" @click="goErrorCodes">{{ t('查看错误码大全') }}</n-button>
        <n-button @click="goHome">{{ t('浏览文档分类') }}</n-button>
      </div>
    </div>

    <template v-else>
      <div v-if="results.length > 0" class="help-result-summary">
        <p class="help-result-summary-text">
          {{ t('找到 {n} 条和「{q}」相关的内容。', { n: results.length, q }) }}
        </p>
        <n-alert v-if="atLimit" type="info" :show-icon="false" class="help-limit-alert">
          {{ t('最多显示 50 条结果。没有找到目标时，可以换一个更具体的关键词。') }}
        </n-alert>
      </div>

      <div v-else class="help-empty-guide">
        <h2 class="help-guide-title">{{ t('没有找到和「{q}」相关的内容。', { q }) }}</h2>
        <p class="help-guide-desc">
          {{ t('换个关键词试试，或者直接查看错误码大全、浏览文档分类。') }}
        </p>
        <div class="help-guide-actions">
          <n-button type="primary" @click="goErrorCodes">{{ t('查看错误码大全') }}</n-button>
          <n-button @click="goHome">{{ t('浏览文档分类') }}</n-button>
          <n-button @click="clearKeyword">{{ t('清空关键词') }}</n-button>
        </div>
      </div>

      <template v-if="results.length > 0">
        <section v-if="errorResults.length > 0" class="help-result-group">
          <h2 class="help-group-title">{{ t('错误码（{n}）', { n: errorResults.length }) }}</h2>
          <button
            v-for="item in errorResults"
            :key="item.code"
            type="button"
            class="help-result-row"
            @click="openError(item.code)"
          >
            <span class="help-result-head">
              <span class="help-result-code">{{ item.code }}</span>
              <span class="help-result-title" v-html="highlight(item.title)" />
              <n-tag size="small" :bordered="false">{{ item.family }}</n-tag>
              <n-tag size="small" :bordered="false">{{ item.module }}</n-tag>
            </span>
            <span class="help-result-excerpt" v-html="highlight(item.excerpt)" />
          </button>
        </section>

        <section v-if="docResults.length > 0" class="help-result-group">
          <h2 class="help-group-title">{{ t('文档（{n}）', { n: docResults.length }) }}</h2>
          <button
            v-for="item in docResults"
            :key="item.slug"
            type="button"
            class="help-result-row"
            @click="openDoc(item.slug)"
          >
            <span class="help-result-head">
              <span class="help-result-title" v-html="highlight(item.title)" />
              <n-tag size="small" :bordered="false">{{ categoryLabel(item.category) }}</n-tag>
            </span>
            <span class="help-result-excerpt" v-html="highlight(item.excerpt)" />
          </button>
        </section>
      </template>
    </template>
  </div>
</template>

<style scoped>
.help-search-view {
  max-width: 820px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.help-page-title {
  margin: 0;
  font-size: 22px;
  font-weight: 600;
}
.help-big-search {
  display: flex;
  gap: 8px;
}
.help-empty-guide {
  padding: 28px 24px;
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  background: var(--dg-surface-1);
  text-align: center;
}
.help-guide-title {
  margin: 0 0 8px;
  font-size: 17px;
  font-weight: 600;
}
.help-guide-desc {
  margin: 0 0 16px;
  color: var(--dg-text-2);
}
.help-guide-actions {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px;
}
.help-result-summary-text {
  margin: 0;
  font-size: 13px;
  color: var(--dg-text-2);
}
.help-limit-alert {
  margin-top: 8px;
}
.help-result-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 12px;
}
.help-group-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.help-result-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
  width: 100%;
  padding: 12px 14px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-1);
  color: var(--dg-text-1);
  text-align: left;
  cursor: pointer;
}
.help-result-row:hover {
  border-color: var(--dg-primary);
  background: var(--dg-surface-2);
}
.help-result-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.help-result-code {
  font-family: var(--dg-font-mono);
  font-size: 13px;
  font-weight: 600;
  color: var(--dg-primary);
}
.help-result-title {
  font-size: 14px;
  font-weight: 600;
}
.help-result-excerpt {
  font-size: 13px;
  color: var(--dg-text-2);
  line-height: 1.5;
}
.help-result-row :deep(mark) {
  background: var(--dg-surface-3);
  color: var(--dg-primary);
  border-radius: 4px;
  padding: 0 2px;
}
</style>
