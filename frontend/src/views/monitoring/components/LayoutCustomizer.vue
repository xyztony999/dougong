<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ReorderTwoOutline } from '@vicons/ionicons5'
import { t } from '@/i18n'
import { useMonitorStore } from '@/stores/monitoring'
import {
  MONITOR_CARDS,
  MONITOR_MODULES,
  MONITOR_NOTE_BODY_MAX,
  MONITOR_NOTE_MAX,
  MONITOR_NOTE_TITLE_MAX,
  MONITOR_SHORTCUTS,
  shortcutLabel,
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
  id: string
  hidden: boolean
  kind?: 'note' | 'shortcut'
  title?: string
  body?: string
  target?: string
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

function cardLabel(card: DraftCard): string {
  if (card.kind === 'note') return card.title?.trim() || t('说明卡')
  if (card.kind === 'shortcut') return shortcutLabel(card.target)
  const label = MONITOR_CARDS.find((c) => c.id === card.id)?.label
  return label !== undefined ? label : card.id
}

function cardHint(card: DraftCard): string {
  if (card.kind === 'note') return t('说明卡')
  if (card.kind === 'shortcut') return t('快捷入口')
  const hint = MONITOR_CARDS.find((c) => c.id === card.id)?.hint
  return hint !== undefined ? hint : ''
}

const noteTitle = ref('')
const noteBody = ref('')
const noteError = ref('')
const shortcutTarget = ref<string | null>(null)

const noteCount = computed(() => draft.value.cards.filter((c) => c.kind === 'note').length)
const usedShortcutTargets = computed(
  () => new Set(draft.value.cards.filter((c) => c.kind === 'shortcut').map((c) => c.target))
)
const shortcutOptions = computed(() =>
  MONITOR_SHORTCUTS.filter((s) => !usedShortcutTargets.value.has(s.target)).map((s) => ({
    label: s.label,
    value: s.target
  }))
)

function runeCount(value: string): number {
  return [...value].length
}

function newNoteID(): string {
  const bytes = new Uint8Array(8)
  crypto.getRandomValues(bytes)
  return `n${Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')}`
}

function addNote(): void {
  const title = noteTitle.value.trim()
  const body = noteBody.value.trim()
  if (title === '') {
    noteError.value = t('请填写标题')
    return
  }
  if (runeCount(title) > MONITOR_NOTE_TITLE_MAX) {
    noteError.value = t('标题最多 {max} 个字', { max: MONITOR_NOTE_TITLE_MAX })
    return
  }
  if (runeCount(body) > MONITOR_NOTE_BODY_MAX) {
    noteError.value = t('正文最多 {max} 个字', { max: MONITOR_NOTE_BODY_MAX })
    return
  }
  if (noteCount.value >= MONITOR_NOTE_MAX) {
    noteError.value = t('说明卡最多 {max} 张', { max: MONITOR_NOTE_MAX })
    return
  }
  draft.value.cards.push({
    id: newNoteID(),
    hidden: false,
    kind: 'note',
    title,
    body
  })
  noteTitle.value = ''
  noteBody.value = ''
  noteError.value = ''
  commit()
}

function addShortcut(): void {
  const target = shortcutTarget.value
  const page = MONITOR_SHORTCUTS.find((s) => s.target === target)
  if (page === undefined || usedShortcutTargets.value.has(page.target)) return
  draft.value.cards.push({
    id: page.id,
    hidden: false,
    kind: 'shortcut',
    target: page.target
  })
  shortcutTarget.value = null
  commit()
}

function removeCard(index: number): void {
  const card = draft.value.cards[index]
  if (card === undefined || (card.kind !== 'note' && card.kind !== 'shortcut')) return
  draft.value.cards.splice(index, 1)
  commit()
}

function moduleLabel(id: MonitorModuleID): string {
  const label = MONITOR_MODULES.find((m) => m.id === id)?.label
  return label !== undefined ? label : id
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
    :title="t('概览自定义')"
    class="customizer"
    style="width: 480px; max-width: calc(100vw - 48px)"
    :content-style="{ maxHeight: 'calc(100vh - 180px)', overflow: 'auto' }"
    @update:show="(v: boolean) => emit('update:show', v)"
  >
    <div class="section-title">{{ t('卡片（顺序即展示顺序，拖拽或用箭头调整）') }}</div>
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
          <span class="card-label">{{ cardLabel(card) }}</span>
          <span class="card-hint">{{ cardHint(card) }}</span>
        </span>
        <span class="controls">
          <n-button
            size="tiny"
            quaternary
            :disabled="i === 0"
            :aria-label="t('上移')"
            @click="move(i, i - 1)"
          >
            ↑
          </n-button>
          <n-button
            size="tiny"
            quaternary
            :disabled="i === draft.cards.length - 1"
            :aria-label="t('下移')"
            @click="move(i, i + 1)"
          >
            ↓
          </n-button>
          <n-button
            v-if="card.kind === 'note' || card.kind === 'shortcut'"
            size="tiny"
            quaternary
            @click="removeCard(i)"
          >
            {{ t('删除') }}
          </n-button>
          <n-switch
            :value="!card.hidden"
            size="small"
            @update:value="(v: boolean) => { card.hidden = !v; commit() }"
          />
        </span>
      </li>
    </ul>
    <div class="add-block">
      <div class="section-title">{{ t('添加说明卡') }}</div>
      <n-input
        v-model:value="noteTitle"
        size="small"
        :maxlength="MONITOR_NOTE_TITLE_MAX"
        :placeholder="t('标题')"
      />
      <n-input
        v-model:value="noteBody"
        class="note-body"
        type="textarea"
        size="small"
        :rows="3"
        :maxlength="MONITOR_NOTE_BODY_MAX"
        :placeholder="t('正文，可空')"
      />
      <div class="add-row">
        <span v-if="noteError !== ''" class="form-error">{{ noteError }}</span>
        <n-button size="small" :disabled="noteCount >= MONITOR_NOTE_MAX" @click="addNote">
          {{ t('添加说明卡') }}
        </n-button>
      </div>
    </div>
    <div class="add-block">
      <div class="section-title">{{ t('添加快捷入口') }}</div>
      <div class="add-row">
        <n-select
          v-model:value="shortcutTarget"
          size="small"
          class="shortcut-select"
          :options="shortcutOptions"
          :placeholder="t('选择页面')"
        />
        <n-button size="small" :disabled="shortcutTarget === null" @click="addShortcut">
          {{ t('添加') }}
        </n-button>
      </div>
    </div>
    <div class="section-title">{{ t('统计条模块入口') }}</div>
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
    <template #footer>
      <div class="footer">
        <n-button type="primary" @click="emit('update:show', false)">{{ t('完成') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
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
.add-block {
  margin-bottom: 16px;
}
.note-body {
  margin-top: 8px;
}
.add-row {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 8px;
}
.shortcut-select {
  flex: 1;
}
.form-error {
  margin-right: auto;
  font-size: 12px;
  color: var(--dg-stop);
}
.footer {
  display: flex;
  justify-content: flex-end;
}
</style>
