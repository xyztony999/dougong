<script setup lang="ts">
/**
 * 版本只读预览弹窗（PageSpec 4.6.1，宽 760；admin 专属）。
 * binary=false → 只读 Monaco（不加载编辑态、无保存按钮，language 同编辑页映射）；
 * binary=true → NAlert info「该版本为二进制或非 UTF-8 内容，无法在线预览」（content 为空，
 * 不提供下载/导出，api D-22 ⑦）；无版本下载/导出入口。
 */
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import type * as MonacoNs from 'monaco-editor'
import { t } from '@/i18n'
import { resolvedDark } from '@/appearance'
import type { VersionContentData } from '@/types/file'
import { formatBytes, formatDateTime } from '@/utils/format'
import { languageOf } from '../language'

const props = defineProps<{
  /** 版本内容（null=关闭） */
  data: VersionContentData | null
  /** 关联文件路径（Monaco 语言映射用） */
  filePath: string
}>()

const emit = defineEmits<{
  close: []
}>()

const show = computed<boolean>({
  get: () => props.data !== null,
  set: (v) => {
    if (!v) emit('close')
  }
})

const containerRef = ref<HTMLElement | null>(null)
const loading = ref(false)
/** Monaco 加载失败降级（只读文本块呈现，不丢内容） */
const fallback = ref(false)

let editor: MonacoNs.editor.IStandaloneCodeEditor | null = null
let model: MonacoNs.editor.ITextModel | null = null
let monacoNs: typeof MonacoNs | null = null
let renderSeq = 0

function disposeEditor(): void {
  editor?.dispose()
  editor = null
  model?.dispose()
  model = null
}

function editorTheme(): string {
  return resolvedDark.value ? 'vs-dark' : 'vs'
}

async function renderContent(): Promise<void> {
  const data = props.data
  const seq = ++renderSeq
  disposeEditor()
  fallback.value = false
  if (data === null || data.binary) return
  loading.value = true
  try {
    monacoNs = await import('monaco-editor')
    await nextTick()
    if (seq !== renderSeq || props.data === null || containerRef.value === null) return
    model = monacoNs.editor.createModel(props.data.content, languageOf(props.filePath))
    editor = monacoNs.editor.create(containerRef.value, {
      model,
      readOnly: true,
      theme: editorTheme(),
      automaticLayout: true,
      minimap: { enabled: false },
      scrollBeyondLastLine: false,
      fontSize: 13,
      tabSize: 4
    })
  } catch {
    fallback.value = true
  } finally {
    if (seq === renderSeq) loading.value = false
  }
}

watch(
  () => props.data,
  () => {
    void renderContent()
  }
)

watch(resolvedDark, () => {
  monacoNs?.editor.setTheme(editorTheme())
})

onUnmounted(() => {
  renderSeq += 1
  disposeEditor()
})
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="data !== null ? t('版本预览 #{id}', { id: data.id }) : t('版本预览')"
    style="width: 760px"
  >
    <template v-if="data !== null">
      <div class="meta-row">
        <span class="meta">{{ t('版本 #{id}', { id: data.id }) }}</span>
        <span class="meta">{{ formatBytes(data.size) }}</span>
        <span class="meta">{{ formatDateTime(data.createdAt) }}</span>
        <span class="meta">{{ data.operatorName }}</span>
      </div>
      <n-alert v-if="data.binary" type="info" :show-icon="true">
        {{ t('该版本为二进制或非 UTF-8 内容，无法在线预览') }}
      </n-alert>
      <template v-else>
        <n-spin :show="loading" size="small">
          <div v-if="!fallback" ref="containerRef" class="preview-editor"></div>
          <pre v-else class="preview-fallback">{{ data.content }}</pre>
        </n-spin>
      </template>
    </template>
    <template #footer>
      <div class="footer">
        <n-button @click="emit('close')">{{ t('关闭') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.meta-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  margin-bottom: 10px;
}
.meta {
  font-size: 12px;
  opacity: 0.65;
}
.preview-editor {
  height: 460px;
  min-height: 320px;
}
.preview-fallback {
  margin: 0;
  padding: 10px 12px;
  border-radius: 4px;
  background-color: var(--dg-surface-2);
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.7;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 460px;
  overflow: auto;
}
.footer {
  display: flex;
  justify-content: flex-end;
}
</style>
