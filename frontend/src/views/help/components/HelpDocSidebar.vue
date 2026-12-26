<script setup lang="ts">
/**
 * 文档侧栏（PageSpec admin/readonly 4.2.1）：按 nav.categories[].order 渲染 9 个分类分组；
 * 分类标题为可折叠按钮（aria-expanded）；**当前文档所在分类默认展开**并列出 docs[]（title），
 * 当前文档项主色高亮（Naive UI 主题主色浅底 + 主色字）并标注 aria-current="page"；
 * 其余分类默认折叠，点击标题展开 / 收起；≤960px 由父级收进 NDrawer 复用本组件。
 */
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { t } from '@/i18n'
import type { HelpNav } from '@/types/help'

const props = defineProps<{
  nav: HelpNav
  currentSlug: string
  currentCategory: string
}>()

const emit = defineEmits<{ navigate: [] }>()
const router = useRouter()

const expanded = ref<Record<string, boolean>>({})

function ensureCurrent(): void {
  if (props.currentCategory !== '') expanded.value[props.currentCategory] = true
}
ensureCurrent()
watch(
  () => props.currentCategory,
  () => ensureCurrent()
)

function toggle(category: string): void {
  expanded.value[category] = !(expanded.value[category] === true)
}

function openDoc(slug: string): void {
  emit('navigate')
  void router.push({ name: 'help-doc', params: { slug } })
}
</script>

<template>
  <nav class="help-sidebar" :aria-label="t('文档目录')">
    <div class="help-sidebar-title">{{ t('文档目录') }}</div>
    <div
      v-for="cat in props.nav.categories"
      :key="cat.category"
      class="help-side-cat"
    >
      <button
        type="button"
        class="help-side-cat-head"
        :aria-expanded="expanded[cat.category] === true"
        @click="toggle(cat.category)"
      >
        {{ cat.title }}
      </button>
      <ul v-if="expanded[cat.category] === true" class="help-side-docs">
        <li v-for="doc in cat.docs" :key="doc.slug">
          <button
            type="button"
            class="help-side-doc"
            :class="{ 'help-side-doc-active': doc.slug === props.currentSlug }"
            :aria-current="doc.slug === props.currentSlug ? 'page' : undefined"
            @click="openDoc(doc.slug)"
          >
            {{ doc.title }}
          </button>
        </li>
      </ul>
    </div>
  </nav>
</template>

<style scoped>
.help-sidebar {
  font-size: 13px;
}
.help-sidebar-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--dg-text-3);
  margin-bottom: 8px;
}
.help-side-cat {
  margin-bottom: 4px;
}
.help-side-cat-head {
  display: block;
  width: 100%;
  padding: 6px 8px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--dg-text-2);
  font-size: 12px;
  font-weight: 600;
  text-align: left;
  cursor: pointer;
}
.help-side-cat-head:hover {
  background: var(--dg-surface-2);
}
.help-side-docs {
  list-style: none;
  margin: 2px 0 6px;
  padding: 0;
}
.help-side-doc {
  display: block;
  width: 100%;
  padding: 6px 8px 6px 16px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--dg-text-1);
  font-size: 13px;
  text-align: left;
  cursor: pointer;
  line-height: 1.4;
}
.help-side-doc:hover {
  background: var(--dg-surface-2);
}
.help-side-doc-active {
  background: var(--dg-surface-3);
  color: var(--dg-primary);
  font-weight: 600;
}
</style>
