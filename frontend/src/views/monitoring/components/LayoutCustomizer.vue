<script setup lang="ts">
import { ref, watch } from 'vue'
import { ReorderTwoOutline } from '@vicons/ionicons5'
import { useMonitorStore } from '@/stores/monitoring'
import {
  MONITOR_CARDS,
  MONITOR_MODULES,
  type MonitorCardID,
  type MonitorLayoutData,
  type MonitorModuleID
} from '@/types/monitoring'

/**
 * 概览自定义弹层（api v1.3，D0 用户拍板）：卡片显隐 + 拖拽排序（上移/下移按钮为
 * 键盘与触屏兜底，无障碍不欠账）+ 统计条模块入口显隐。编辑即时生效（预览），
 * 保存由 store 防抖 500ms 完成；打开时以当前布局为草稿。
 * 模块入口隐藏≠权限变更：仅隐藏概览上的统计块与直达链接（侧栏与权限不变）。
 */
const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ (e: 'update:show', v: boolean): void }>()

const store = useMonitorStore()

interface DraftCard {
  id: MonitorCardID
  hidden: boolean
}

interface DraftModule {
  id: MonitorModuleID
  hidden: boolean
}

interface DraftLayout {
  v: number
  cards: DraftCard[]
  modules: DraftModule[]
}

function defaults(): DraftLayout {
  return {
    v: 1,
    cards: MONITOR_CARDS.map((c) => ({ id: c.id, hidden: false })),
    modules: MONITOR_MODULES.map((m) => ({ id: m.id, hidden: false }))
  }
}

/** 草稿（打开时以当前布局深拷贝；编辑即时提交到 store） */
const draft = ref<DraftLayout>(defaults())

watch(
  () => props.show,
  (v) => {
    if (v) {
      draft.value =
        store.layout === null
          ? defaults()
          : (JSON.parse(JSON.stringify(store.layout)) as DraftLayout)
    }
  }
)

function commit(): void {
  store.applyLayout(JSON.parse(JSON.stringify(draft.value)) as MonitorLayoutData)
}

function cardLabel(id: MonitorCardID): string {
  return MONITOR_CARDS.find((c) => c.id === id)?.label ?? id
}

function cardHint(id: MonitorCardID): string {
  return MONITOR_CARDS.find((c) => c.id === id)?.hint ?? ''
}

function moduleLabel(id: MonitorModuleID): string {
  return MONITOR_MODULES.find((m) => m.id === id)?.label ?? id
}

/** 排序：from 位置的卡移动到 to（越界忽略）；顺序即展示顺序 */
function move(from: number, to: number): void {
  if (to < 0 || to >= draft.value.cards.length || from === to) return
  const item = draft.value.cards.splice(from, 1)[0]
  draft.value.cards.splice(to, 0, item)
  commit()
}

/** HTML5 原生拖拽（依赖免费；按钮为键盘/触屏兜底） */
const dragIndex = ref<number | null>(null)
function onDragStart(i: number, e: DragEvent): void {
  dragIndex.value = i
  if (e.dataTransfer !== null) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(i))
  }
}
function onDragOver(e: DragEvent): void {
  e.preventDefault()
  if (e.dataTransfer !== null) e.dataTransfer.dropEffect = 'move'
}
function onDrop(i: number): void {
  if (dragIndex.value !== null) move(dragIndex.value, i)
  dragIndex.value = null
}
</script>

<template>
  <n-modal
    :show="props.show"
    preset="card"
    title="概览自定义"
    class="customizer"
    @update:show="(v: boolean) => emit('update:show', v)"
  >
    <div class="section-title">卡片（顺序即展示顺序，拖拽或用箭头调整）</div>
    <ul class="card-list">
      <li
        v-for="(card, i) in draft.cards"
        :key="card.id"
        class="card-row"
        draggable="true"
        @dragstart="onDragStart(i, $event)"
        @dragover="onDragOver"
        @drop="onDrop(i)"
      >
        <n-icon :size="14" class="grip" aria-hidden="true"><ReorderTwoOutline /></n-icon>
        <span class="card-copy">
          <span class="card-label">{{ cardLabel(card.id) }}</span>
          <span class="card-hint">{{ cardHint(card.id) }}</span>
        </span>
        <span class="controls">
          <n-button
            size="tiny"
            quaternary
            :disabled="i === 0"
            aria-label="上移"
            @click="move(i, i - 1)"
          >
            ↑
          </n-button>
          <n-button
            size="tiny"
            quaternary
            :disabled="i === draft.cards.length - 1"
            aria-label="下移"
            @click="move(i, i + 1)"
          >
            ↓
          </n-button>
          <n-switch
            :value="!card.hidden"
            size="small"
            @update:value="(v: boolean) => { card.hidden = !v; commit() }"
          />
        </span>
      </li>
    </ul>
    <div class="section-title">统计条模块入口</div>
    <ul class="module-list">
      <li v-for="m in draft.modules" :key="m.id" class="module-row">
        <span class="card-label">{{ moduleLabel(m.id) }}</span>
        <n-switch
          :value="!m.hidden"
          size="small"
          @update:value="(v: boolean) => { m.hidden = !v; commit() }"
        />
      </li>
    </ul>
    <p class="note">变更即时生效并自动保存（按账号记忆，仅影响自己的视图）。</p>
    <template #footer>
      <div class="footer">
        <n-button type="primary" @click="emit('update:show', false)">完成</n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.customizer {
  width: 520px;
}
.section-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 8px;
}
.card-list,
.module-list {
  list-style: none;
  margin: 0 0 16px;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.card-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border: 1px solid var(--dg-line);
  border-radius: 6px;
  background: var(--dg-surface-2, transparent);
  cursor: grab;
}
.card-row:active {
  cursor: grabbing;
}
.grip {
  opacity: 0.45;
  font-size: 12px;
  letter-spacing: -2px;
  user-select: none;
}
.card-copy {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex: 1;
  min-width: 0;
}
.card-label {
  font-size: 13px;
  font-weight: 500;
}
.card-hint {
  font-size: 12px;
  opacity: 0.6;
}
.controls {
  display: flex;
  align-items: center;
  gap: 4px;
}
.module-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 10px;
  border: 1px solid var(--dg-line);
  border-radius: 6px;
}
.note {
  margin: 0;
  font-size: 12px;
  opacity: 0.6;
}
.footer {
  display: flex;
  justify-content: flex-end;
}
</style>
