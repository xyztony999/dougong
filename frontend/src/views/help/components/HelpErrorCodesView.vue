<script setup lang="ts">
/**
 * 错误码查询视图（PageSpec admin/readonly 4.4，FR-16 / S-98-04；/help/error-codes）：
 * 筛选区（关键词 NInput 200ms 防抖 / 码族 NSelect / 模块 NSelect / 清空筛选）+ 结果摘要 +
 * 分组列表（filterErrorCodes + groupErrorCodes；码族顺序 HELP_ERROR_FAMILY_ORDER、组内 module
 * 字典序、条目 order 升序、无分页、不做虚拟滚动）+ 错误码详情 NDrawer（?code= 驱动）。
 * query 规则：family / module 非法值忽略且不生效、不写入筛选 query；筛选变化 router.replace 并
 * **保留 code 不变**（Drawer 继续显示该错误码）；关闭 Drawer 只移除 code；清空筛选只移除
 * family / module / keyword 不清 code；点击条目 router.push 带 code 与当前有效筛选。
 */
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { t, currentLang } from '@/i18n'
import { HELP_SEARCH_MAX_QUERY_LENGTH } from '@/types/help'
import type { HelpErrorCodeEntry } from '@/types/help'
import { helpErrorMessage } from '@/types/help'
import { filterErrorCodes, groupErrorCodes, type HelpErrorGroup } from '@/utils/helpSearch'
import type { HelpData } from '../data'
import {
  errorCodesQuery,
  HELP_INPUT_DEBOUNCE_MS,
  moduleOptions,
  normalizeKeywordParam,
  queryString,
  validFamily,
  validModule
} from '../helpUtils'
import HelpShell from './HelpShell.vue'
import ErrorCodeDrawer from './ErrorCodeDrawer.vue'

const props = defineProps<{ data: HelpData }>()
const route = useRoute()
const router = useRouter()

const catalog = computed(() => props.data.errors)
const families = computed(() => catalog.value.families)
const modules = computed(() => moduleOptions(catalog.value))

const codeParam = computed(() => queryString(route.query.code).trim())
const familyParam = computed(() => validFamily(route.query.family, families.value))
const moduleParam = computed(() => validModule(route.query.module, modules.value))
const keywordParam = computed(() => normalizeKeywordParam(route.query.keyword))

const activeCode = computed(() => codeParam.value)
const drawerShow = computed(() => activeCode.value !== '')

const keywordInput = ref(keywordParam.value)
watch(keywordParam, (value) => {
  if (value !== keywordInput.value) keywordInput.value = value
})

let keywordTimer: number | undefined
function clearKeywordTimer(): void {
  if (keywordTimer !== undefined) {
    window.clearTimeout(keywordTimer)
    keywordTimer = undefined
  }
}

function applyQuery(state: {
  code?: string
  family?: string
  module?: string
  keyword?: string
}): void {
  void router.replace({ name: 'help-error-codes', query: errorCodesQuery(state) })
}

function onKeywordInput(value: string): void {
  keywordInput.value = value
  clearKeywordTimer()
  keywordTimer = window.setTimeout(() => {
    keywordTimer = undefined
    applyQuery({
      family: familyParam.value,
      module: moduleParam.value,
      keyword: keywordInput.value,
      code: activeCode.value
    })
  }, HELP_INPUT_DEBOUNCE_MS)
}

function onKeywordSubmit(): void {
  clearKeywordTimer()
  applyQuery({
    family: familyParam.value,
    module: moduleParam.value,
    keyword: keywordInput.value,
    code: activeCode.value
  })
}

function onFamilyChange(value: string | null): void {
  applyQuery({
    family: validFamily(value ?? '', families.value),
    module: moduleParam.value,
    keyword: keywordParam.value,
    code: activeCode.value
  })
}

function onModuleChange(value: string | null): void {
  applyQuery({
    family: familyParam.value,
    module: validModule(value ?? '', modules.value),
    keyword: keywordParam.value,
    code: activeCode.value
  })
}

const familyValue = computed<string | null>({
  get: () => familyParam.value ?? null,
  set: (value) => onFamilyChange(value)
})
const moduleValue = computed<string | null>({
  get: () => moduleParam.value ?? null,
  set: (value) => onModuleChange(value)
})

function clearFilters(): void {
  clearKeywordTimer()
  keywordInput.value = ''
  applyQuery({ code: activeCode.value })
}

function closeDrawer(): void {
  applyQuery({
    family: familyParam.value,
    module: moduleParam.value,
    keyword: keywordParam.value
  })
}

function openEntry(entry: HelpErrorCodeEntry): void {
  clearKeywordTimer()
  void router.push({
    name: 'help-error-codes',
    query: errorCodesQuery({
      family: familyParam.value,
      module: moduleParam.value,
      keyword: keywordParam.value,
      code: entry.code
    })
  })
}

const filtered = computed(() =>
  filterErrorCodes(catalog.value, {
    family: familyParam.value,
    module: moduleParam.value,
    keyword: keywordParam.value
  })
)
const groups = computed<HelpErrorGroup[]>(() =>
  groupErrorCodes({ ...catalog.value, entries: filtered.value })
)
const hasFilter = computed(
  () =>
    familyParam.value !== undefined ||
    moduleParam.value !== undefined ||
    keywordParam.value !== ''
)

const familySelectOptions = computed(() => [
  { label: t('全部码族'), value: '' },
  ...families.value.map((family) => ({ label: family, value: family }))
])
const moduleSelectOptions = computed(() => [
  { label: t('全部模块'), value: '' },
  ...modules.value.map((module) => ({ label: module, value: module }))
])

function familyCount(group: HelpErrorGroup): number {
  return group.modules.reduce((total, mod) => total + mod.entries.length, 0)
}

function messageFor(entry: HelpErrorCodeEntry): string {
  return helpErrorMessage(entry, currentLang.value)
}

onUnmounted(clearKeywordTimer)
</script>

<template>
  <div class="help-error-codes-view">
    <help-shell :crumbs="[{ label: t('帮助'), path: '/help' }, { label: t('错误码查询') }]" />

    <h1 class="help-page-title">{{ t('错误码查询') }}</h1>
    <p class="help-page-lead">
      {{ t('按错误码、码族或关键词查面板的全部错误码。这里显示的固定文案与面板实际返回的一致。') }}
    </p>

    <div class="help-error-filters">
      <n-input
        :value="keywordInput"
        clearable
        :maxlength="HELP_SEARCH_MAX_QUERY_LENGTH"
        :placeholder="t('输入错误码或关键词，例如 AUTH_001')"
        :input-props="{ 'aria-label': t('搜索错误码') }"
        class="help-error-keyword"
        @update:value="onKeywordInput"
        @keyup.enter="onKeywordSubmit"
      />
      <n-select
        v-model:value="familyValue"
        :options="familySelectOptions"
        :aria-label="t('按码族筛选')"
        :placeholder="t('全部码族')"
        clearable
        class="help-error-select"
      />
      <n-select
        v-model:value="moduleValue"
        :options="moduleSelectOptions"
        :aria-label="t('按所属模块筛选')"
        :placeholder="t('全部模块')"
        clearable
        class="help-error-select"
      />
      <n-button v-if="hasFilter" text type="primary" @click="clearFilters">
        {{ t('清空筛选') }}
      </n-button>
    </div>

    <p class="help-result-summary-text">
      <template v-if="hasFilter">
        {{ t('当前显示 {n} 个错误码（共 {total} 个）', { n: filtered.length, total: catalog.total }) }}
      </template>
      <template v-else>
        {{ t('共 {n} 个错误码，覆盖 {f} 个码族', { n: catalog.total, f: catalog.families.length }) }}
      </template>
    </p>

    <n-empty
      v-if="filtered.length === 0"
      :description="
        catalog.entries.length === 0
          ? t('错误码目录暂时不可用。')
          : t('没有找到符合条件的错误码。')
      "
    >
      <template #extra>
        <p v-if="catalog.entries.length > 0" class="help-empty-note">
          {{ t('可以清空筛选，或换一个关键词试试。') }}
        </p>
        <n-button v-if="hasFilter" size="small" @click="clearFilters">
          {{ t('清空筛选') }}
        </n-button>
      </template>
    </n-empty>

    <div v-else class="help-error-groups">
      <section v-for="group in groups" :key="group.family" class="help-error-family">
        <h2 class="help-error-family-title">{{ group.family }} · {{ familyCount(group) }}</h2>
        <div
          v-for="mod in group.modules"
          :key="mod.module"
          class="help-error-module"
        >
          <h3 class="help-error-module-title">{{ mod.module }} · {{ mod.entries.length }}</h3>
          <button
            v-for="entry in mod.entries"
            :key="entry.code"
            type="button"
            class="help-error-row"
            @click="openEntry(entry)"
          >
            <span class="help-error-code">{{ entry.code }}</span>
            <span class="help-error-message">{{ messageFor(entry) }}</span>
            <span class="help-error-row-more">{{ t('详情') }}</span>
          </button>
        </div>
      </section>
    </div>

    <error-code-drawer
      :show="drawerShow"
      :code="activeCode"
      :catalog="catalog"
      @close="closeDrawer"
    />
  </div>
</template>

<style scoped>
.help-error-codes-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.help-page-title {
  margin: 8px 0 0;
  font-size: 22px;
  font-weight: 600;
}
.help-page-lead {
  margin: 0;
  color: var(--dg-text-2);
  font-size: 13px;
}
.help-error-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.help-error-keyword {
  width: 300px;
  max-width: 100%;
}
.help-error-select {
  width: 180px;
}
.help-result-summary-text {
  margin: 0;
  font-size: 13px;
  color: var(--dg-text-2);
}
.help-empty-note {
  margin: 0 0 8px;
  font-size: 13px;
  color: var(--dg-text-3);
}
.help-error-groups {
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.help-error-family-title {
  margin: 0 0 8px;
  font-size: 17px;
  font-weight: 600;
  color: var(--dg-primary);
}
.help-error-module {
  margin-bottom: 10px;
}
.help-error-module-title {
  margin: 0 0 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--dg-text-3);
}
.help-error-row {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 9px 12px;
  margin-bottom: 4px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-1);
  color: var(--dg-text-1);
  text-align: left;
  cursor: pointer;
}
.help-error-row:hover {
  border-color: var(--dg-primary);
  background: var(--dg-surface-2);
}
.help-error-code {
  flex: none;
  font-family: var(--dg-font-mono);
  font-size: 13px;
  font-weight: 600;
  color: var(--dg-primary);
}
.help-error-message {
  flex: 1;
  min-width: 0;
  font-size: 13px;
}
.help-error-row-more {
  flex: none;
  font-size: 12px;
  color: var(--dg-primary);
}
</style>
