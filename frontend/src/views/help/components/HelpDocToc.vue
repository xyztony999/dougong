<script setup lang="ts">
/**
 * 页内目录（PageSpec admin/readonly 4.2.1）：doc.headings[]（h2/h3/h4 三级缩进 0 / 12px / 24px），
 * 当前阅读标题主色指示；点击由父级滚动到对应 h-<n> 锚点并更新地址栏 hash。
 * ≥1280px 右侧 sticky 展示；<1280px 由父级折叠为正文上方「本页目录（n）」展开后复用本组件。
 */
import { t } from '@/i18n'
import type { HelpDocHeading } from '@/types/help'

const props = defineProps<{
  headings: HelpDocHeading[]
  activeId: string
  hideTitle?: boolean
}>()
const emit = defineEmits<{ select: [id: string] }>()
</script>

<template>
  <nav class="help-toc" :aria-label="t('本页目录')">
    <div v-if="props.hideTitle !== true" class="help-toc-title">{{ t('本页目录') }}</div>
    <ul class="help-toc-list">
      <li v-for="heading in props.headings" :key="heading.id">
        <button
          type="button"
          class="help-toc-item"
          :class="[
            'help-toc-level-' + heading.level,
            { 'help-toc-active': heading.id === props.activeId }
          ]"
          @click="emit('select', heading.id)"
        >
          {{ heading.text }}
        </button>
      </li>
    </ul>
  </nav>
</template>

<style scoped>
.help-toc {
  font-size: 12px;
}
.help-toc-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--dg-text-3);
  margin-bottom: 8px;
}
.help-toc-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.help-toc-item {
  display: block;
  width: 100%;
  padding: 4px 6px;
  border: none;
  border-left: 2px solid transparent;
  background: transparent;
  color: var(--dg-text-2);
  font-size: 12px;
  text-align: left;
  cursor: pointer;
  line-height: 1.4;
}
.help-toc-item:hover {
  color: var(--dg-text-1);
}
.help-toc-level-3 {
  padding-left: 18px;
}
.help-toc-level-4 {
  padding-left: 30px;
}
.help-toc-active {
  color: var(--dg-primary);
  border-left-color: var(--dg-primary);
  font-weight: 600;
}
</style>
