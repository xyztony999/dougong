<script setup lang="ts">
/**
 * 帮助页顶部操作条（PageSpec admin/readonly 4.1.1 / 4.2.1）：面包屑 + 紧凑搜索框。
 * 文档阅读与错误码查询视图共用；首页与搜索页不显示（各自自带大搜索框）。
 * 紧凑搜索：非空提交 → /help/search?q=<kw>；空 / 全空白 → 不跳转，聚焦输入框并提示
 * 「输入关键词后再搜索。」（aria-live="polite"）。
 */
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import type { InputInst } from 'naive-ui'
import { t } from '@/i18n'
import { HELP_SEARCH_MAX_QUERY_LENGTH } from '@/types/help'
import type { HelpCrumb } from '../helpUtils'

const props = defineProps<{ crumbs: HelpCrumb[] }>()
const router = useRouter()

const keyword = ref('')
const compactError = ref(false)
const compactInput = ref<InputInst | null>(null)

function goCrumb(crumb: HelpCrumb): void {
  if (crumb.path !== undefined && crumb.path !== '') void router.push(crumb.path)
}

function submitCompact(): void {
  const q = keyword.value.trim().slice(0, HELP_SEARCH_MAX_QUERY_LENGTH)
  if (q === '') {
    compactError.value = true
    compactInput.value?.focus()
    return
  }
  compactError.value = false
  void router.push({ name: 'help-search', query: { q } })
}
</script>

<template>
  <div class="help-topbar">
    <n-breadcrumb class="help-crumbs">
      <n-breadcrumb-item
        v-for="(crumb, idx) in props.crumbs"
        :key="idx"
        :class="{ 'help-crumb-current': crumb.path === undefined }"
        @click="goCrumb(crumb)"
      >
        {{ crumb.label }}
      </n-breadcrumb-item>
    </n-breadcrumb>
    <div class="help-compact-search">
      <n-input
        ref="compactInput"
        v-model:value="keyword"
        size="small"
        clearable
        :maxlength="HELP_SEARCH_MAX_QUERY_LENGTH"
        :placeholder="t('搜索帮助文档和错误码')"
        :input-props="{ 'aria-label': t('搜索帮助文档和错误码') }"
        @keyup.enter="submitCompact"
      />
      <n-button size="small" @click="submitCompact">{{ t('搜索') }}</n-button>
    </div>
    <div v-if="compactError" class="help-search-hint" role="status" aria-live="polite">
      {{ t('输入关键词后再搜索。') }}
    </div>
  </div>
</template>

<style scoped>
.help-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 4px 0 8px;
  border-bottom: 1px solid var(--dg-line);
}
.help-crumbs {
  font-size: 13px;
}
.help-crumb-current {
  cursor: default;
}
.help-compact-search {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 280px;
}
.help-search-hint {
  width: 100%;
  font-size: 12px;
  color: var(--dg-warn);
}
</style>
