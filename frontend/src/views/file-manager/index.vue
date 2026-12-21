<script setup lang="ts">
/**
 * 文件管理列表页（PageSpec 第 4 节，路由 /files）。
 * admin 全功能；readonly 子集（ADR-018 负空间：无工具栏写按钮/无打包下载/无选择列/无操作列/
 * 无拖拽监听/名称列 file 点击无动作——20 个 ✗ 接口无入口）。
 * 刷新纪律（D-03）：手动 + 操作驱动无轮询；内容类操作成功重拉、元数据类（chmod/chown）行直更。
 * 上传管线（4.5，D-04/D-10）：≤5MiB 直传、>5MiB 逐文件分块（chunk-init→chunk×n→chunk-complete）。
 * 刷新后续传：同一个 uploadId 先查 chunk-status，跳过已收到的块。
 * 冲突 ask→FILE_005 统一决策 Modal（4.4.8）；分块同名冲突无覆盖通道（如实承接 api 契约）。
 * v1.4（v0.8.1 B3）：路径输入跳转（entryResolve，限受管根/两角色）、目录内搜索与搜索结果视图
 * （entrySearch，两角色；截断如实提示）、行操作「版本」→ 版本历史 Drawer（4.6，admin）、
 * 工具条「版本设置」Dialog（4.4.10）。
 */
import { computed, h, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import type { HTMLAttributes } from 'vue'
import { useRouter } from 'vue-router'
import { useDialog, useMessage } from 'naive-ui'
import { NButton, NCheckbox, NIcon, NPopconfirm } from 'naive-ui'
import type { DataTableColumns, DropdownOption, SelectOption } from 'naive-ui'
import {
  AddOutline,
  ArchiveOutline,
  ArrowDownOutline,
  ArrowUpOutline,
  CloudUploadOutline,
  GridOutline,
  ListOutline,
  SettingsOutline,
  TimeOutline
} from '@vicons/ionicons5'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import {
  chunkComplete,
  chunkInit,
  chunkStatus,
  chunkUpload,
  entryArchiveDownload,
  entryDelete,
  entryDownload,
  entryResolve,
  entryUpload
} from '@/api/file'
import { useAuthStore } from '@/stores/auth'
import { useEditorStore } from '@/stores/editor'
import { useFileStore } from '@/stores/file'
import {
  DIRECT_UPLOAD_LIMIT,
  ENTRY_SORT_FIELD,
  FILE_ERROR_TEXT,
  SEARCH_MAX_RESULTS,
  SEARCH_MAX_SCANNED,
  UPLOAD_CHUNK_SIZE,
  chmodFailureLines,
  firstFieldMessageOf,
  isConflictList,
  parentDirOf,
  resolvePathInputError,
  scopeReason
} from '@/types/file'
import type { ChmodFailureItem, EntrySortField, FileEntry } from '@/types/file'
import { formatBytes, formatDateTime } from '@/utils/format'
import {
  findChunkSession,
  receivedIndexSet,
  removeChunkSession,
  saveChunkSession,
  sessionsInDir,
  type KeyValueStorage
} from './chunk-resume'
import { fileActionError } from './errors'
import { entryIcon, isArchiveName } from './icons'
import type { ConflictPayload } from './components/ConflictModal.vue'
import ArchiveModal from './components/ArchiveModal.vue'
import ChmodModal from './components/ChmodModal.vue'
import ChownModal from './components/ChownModal.vue'
import ConflictModal from './components/ConflictModal.vue'
import CreateEntryModal from './components/CreateEntryModal.vue'
import MoveModal from './components/MoveModal.vue'
import PathScopeModal from './components/PathScopeModal.vue'
import RenameModal from './components/RenameModal.vue'
import UnarchiveModal from './components/UnarchiveModal.vue'
import VersionHistoryDrawer from './components/VersionHistoryDrawer.vue'
import VersionSettingModal from './components/VersionSettingModal.vue'

const store = useFileStore()
const editorStore = useEditorStore()
const authStore = useAuthStore()
const message = useMessage()
const dialog = useDialog()
const router = useRouter()

/** ---- 面包屑（4.1：currentPath 逐段拆分，受管根为根段；逐级点击=切换目录重拉） ---- */

interface Crumb {
  label: string
  path: string
}

const displayPath = computed(() => store.resolvedPath ?? store.currentPath)

const crumbs = computed<Crumb[]>(() => {
  const segs = displayPath.value.split('/').filter(Boolean)
  const list: Crumb[] = [{ label: t('受管根'), path: '' }]
  segs.forEach((seg, i) => {
    list.push({ label: seg, path: `/${segs.slice(0, i + 1).join('/')}` })
  })
  return list
})

const atRoot = computed(() => displayPath.value.split('/').filter(Boolean).length === 0)

function goUp(): void {
  const segs = displayPath.value.split('/').filter(Boolean)
  segs.pop()
  void store.navigate(segs.length === 0 ? '' : `/${segs.join('/')}`)
}

const generatedAtText = computed(() => formatDateTime(store.generatedAt))

/** ---- 排序（服务端排序 D-03；变更即重拉） ---- */

const sortFieldLabels = computed<Record<EntrySortField, string>>(() => ({
  name: t('名称'),
  size: t('大小'),
  mtime: t('修改时间')
}))

const sortFieldOptions = computed<SelectOption[]>(() =>
  (Object.keys(ENTRY_SORT_FIELD) as EntrySortField[]).map((v) => ({
    label: sortFieldLabels.value[v],
    value: v
  }))
)

function onSortFieldChange(v: EntrySortField): void {
  store.setSort(v, store.sortParams.order)
}

function toggleOrder(): void {
  store.setSort(store.sortParams.sort, store.sortParams.order === 'asc' ? 'desc' : 'asc')
}

const orderAscending = computed(() => store.sortParams.order === 'asc')

/** 卡片标题（当前浏览目录；root 显示「受管根」） */
const currentTitle = computed(() => (store.currentPath === '' ? t('受管根') : store.currentPath))

/** 写操作寻址目录（受管根下=rootPath 具体路径；E1 修复——新建/移动起始用） */
const writeDir = computed(() => store.writeDir())

/** 图标视图卡片点击：与名称列同语义（directory→进入；file→admin 打开编辑；symlink→无动作） */
function onCardOpen(row: FileEntry): void {
  if (row.entryType === 'directory') void store.navigate(row.path)
  else if (row.entryType === 'file' && authStore.isAdmin) openEditor(row)
}

/** ---- 编辑页跳转（4.2 名称列 file 点击 / 4.3 编辑按钮；readonly 无动作） ---- */

function openEditor(row: FileEntry): void {
  void router.push({ path: '/files/edit', query: { path: row.path } })
}

/** ---- 行操作集（4.3：可见性由 entryType + 归档扩展名识别控制，R-14 职责分离） ---- */

interface RowAction {
  key: string
  label: string
}

function rowActions(row: FileEntry): RowAction[] {
  const list: RowAction[] = []
  if (row.entryType === 'file') {
    list.push(
      { key: 'download', label: t('下载') },
      { key: 'edit', label: t('编辑') },
      { key: 'version', label: t('版本') }
    )
  }
  list.push({ key: 'rename', label: t('重命名') }, { key: 'move', label: t('移动') })
  if (isArchiveName(row.name)) list.push({ key: 'unarchive', label: t('解压') })
  list.push({ key: 'chmod', label: t('权限') }, { key: 'chown', label: t('属主') }, { key: 'delete', label: t('删除') })
  return list
}

/** ---- Dialog 状态（4.4 集合） ---- */

const createShow = ref(false)
const renameShow = ref(false)
const renameTarget = ref<FileEntry | null>(null)
const moveShow = ref(false)
const moveTarget = ref<FileEntry | null>(null)
const chmodShow = ref(false)
const chmodTarget = ref<FileEntry | null>(null)
/** 递归 chmod 部分失败汇总（v1.2 D-17 ⑤：页面级 NAlert 呈现明细，warning 可关闭；行 mode 仍直更） */
const chmodPartial = ref<{
  appliedCount: number
  skippedCount: number
  failedCount: number
  lines: string[]
} | null>(null)
const chownShow = ref(false)
const chownTarget = ref<FileEntry | null>(null)
const archiveShow = ref(false)
const unarchiveShow = ref(false)
const unarchiveTarget = ref<FileEntry | null>(null)
const pathScopeShow = ref(false)
/** v1.4：版本历史 Drawer（行操作「版本」）与版本设置 Dialog（4.4.10） */
const versionShow = ref(false)
const versionPath = ref('')
const versionSettingShow = ref(false)

/** ---- v1.4 路径输入跳转（4.7.2；两角色可用；仅绝对路径） ---- */
const pathInput = ref('')
const jumpBusy = ref(false)
const jumpError = ref<{ level: 'warning' | 'error'; text: string } | null>(null)
let highlightTimer: ReturnType<typeof setTimeout> | null = null

function clearHighlightTimer(): void {
  if (highlightTimer !== null) {
    clearTimeout(highlightTimer)
    highlightTimer = null
  }
}

function onPathInputFocus(e: FocusEvent): void {
  const el = e.target as HTMLInputElement | null
  el?.select?.()
}

/** 工具条「版本设置」保存后：版本面板若打开则重拉版本列表（retention 更新） */
function onVersionSettingSaved(): void {
  if (editorStore.versionPanelOpen && editorStore.versionTargetPath !== '') {
    void editorStore.loadVersions()
  }
}

async function onJump(): Promise<void> {
  if (jumpBusy.value) return
  jumpError.value = null
  const invalid = resolvePathInputError(pathInput.value)
  if (invalid !== null) {
    jumpError.value = { level: 'warning', text: invalid }
    return
  }
  clearHighlightTimer()
  jumpBusy.value = true
  try {
    const data = await entryResolve(pathInput.value.trim())
    await store.applyResolve(data)
    if (data.entryType === 'file') {
      pathInput.value = data.requestedPath
      message.success(t('已定位到文件 {name}', { name: data.name }))
      clearHighlightTimer()
      highlightTimer = setTimeout(() => {
        store.clearHighlight()
        highlightTimer = null
      }, 5000)
      await nextTick()
      const row = document.querySelector('.row-highlight')
      if (row !== null) row.scrollIntoView({ block: 'center' })
    } else {
      pathInput.value = data.path
      store.clearHighlight()
    }
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('FILE_001')) {
        jumpError.value = {
          level: 'warning',
          text: firstFieldMessageOf(e.data) ?? t('请输入绝对路径（如 /www/example.com）')
        }
      } else if (e.is('FILE_002')) {
        const reason = scopeReason(e.data)
        jumpError.value = {
          level: 'error',
          text:
            reason !== null
              ? t('该路径不受管理（{reason}）', { reason })
              : t('该路径不受管理（越界或命中排除目录）')
        }
      } else if (e.is('FILE_003')) {
        jumpError.value = { level: 'warning', text: t('路径不存在，请检查后重试') }
      } else {
        const info = fileActionError(e)
        if (info !== null) jumpError.value = { level: info.level, text: info.text }
      }
    }
  } finally {
    jumpBusy.value = false
  }
}

watch(
  () => store.resolvedPath,
  (p) => {
    if (p !== null) {
      pathInput.value = p
      jumpError.value = null
    }
  },
  { immediate: true }
)

/** ---- v1.4 目录内搜索（4.7.1；两角色可用；结果按 path 升序固定） ---- */
const searchInput = ref('')

// 搜索态由 store 统一驱动（外部刷新/导航/写操作成功退出搜索时同步清空输入框）
watch(
  () => store.searchQuery,
  (q) => {
    if (searchInput.value !== q) searchInput.value = q
  },
  { immediate: true }
)

async function onSearch(): Promise<void> {
  if (store.searchLoading) return
  await store.runSearch(searchInput.value)
  searchInput.value = store.searchQuery
}

function onClearSearch(): void {
  searchInput.value = ''
  store.clearSearch()
}

/** 搜索结果：打开所在目录（目录名称点击 / 所在目录「打开所在目录」共用；退出搜索并重拉） */
async function openSearchDir(dirPath: string): Promise<void> {
  await store.navigate(dirPath)
}

function onSearchItemOpen(row: FileEntry): void {
  if (row.entryType === 'directory') void store.navigate(row.path)
  else if (row.entryType === 'file' && authStore.isAdmin) openEditor(row)
}

const searchInfoText = computed(() => {
  const r = store.searchResult
  if (r === null) return ''
  return t('在 {path} 中搜索「{q}」：扫描 {scanned} 项，命中 {total} 项（{scope}）', {
    path: r.path,
    q: r.q,
    scanned: r.scannedCount,
    total: r.total,
    scope: r.recursive ? t('含子目录') : t('仅当前目录')
  })
})

const searchTruncatedText = computed(() => {
  const r = store.searchResult
  if (r === null || !r.truncated) return ''
  return t(
    '搜索结果已达上限（最多 {maxResults} 条 / 最多扫描 {maxScanned} 项），仅显示前 {shown} 条；请缩小关键词或目录范围后重试。',
    {
      maxResults: SEARCH_MAX_RESULTS,
      maxScanned: SEARCH_MAX_SCANNED,
      shown: r.items.length
    }
  )
})

const searchEmptyText = computed(() =>
  t('未找到匹配「{q}」的文件', { q: store.searchResult?.q ?? store.searchQuery })
)

function renderSearchName(row: FileEntry): ReturnType<typeof h> {
  const icon = entryIcon(row.name, row.entryType)
  const iconNode = h(NIcon, { component: icon.icon, color: icon.color, size: 16 })
  const clickable =
    row.entryType === 'directory' || (row.entryType === 'file' && authStore.isAdmin)
  const nameNode = clickable
    ? h(
        NButton,
        { text: true, type: 'primary', onClick: () => onSearchItemOpen(row) },
        { default: () => row.name }
      )
    : h('span', { style: { overflow: 'hidden', textOverflow: 'ellipsis' } }, row.name)
  return h(
    'span',
    { style: { display: 'inline-flex', alignItems: 'center', gap: '6px', minWidth: 0 } },
    [iconNode, nameNode]
  )
}

function renderSearchParent(row: FileEntry): ReturnType<typeof h> {
  const parent = parentDirOf(row.path)
  return h(
    'span',
    { style: { display: 'inline-flex', alignItems: 'center', gap: '8px', minWidth: 0 } },
    [
      h('span', { style: { overflow: 'hidden', textOverflow: 'ellipsis' } }, parent),
      h(
        NButton,
        { text: true, type: 'primary', size: 'tiny', onClick: () => void openSearchDir(parent) },
        { default: () => t('打开所在目录') }
      )
    ]
  )
}

const searchColumns = computed<DataTableColumns<FileEntry>>(() => [
  { title: t('名称'), key: 'name', width: 260, render: renderSearchName },
  { title: t('所在目录'), key: 'parent', width: 300, render: renderSearchParent },
  {
    title: t('类型'),
    key: 'entryType',
    width: 100,
    render: (row) => {
      const icon = entryIcon(row.name, row.entryType)
      return h('span', { style: { display: 'inline-flex', alignItems: 'center', gap: '4px' } }, [
        h(NIcon, { component: icon.icon, color: icon.color, size: 14 }),
        row.entryType === 'file' ? t('文件') : row.entryType === 'directory' ? t('目录') : t('符号链接')
      ])
    }
  },
  {
    title: t('大小'),
    key: 'size',
    width: 120,
    align: 'right',
    render: (row) => formatBytes(row.size)
  },
  {
    title: t('修改时间'),
    key: 'mtime',
    width: 180,
    render: (row) => formatDateTime(row.mtime)
  }
])

/** 路径跳转定位行高亮（4.2 名称列：5 秒或下一次操作清除） */
function rowProps(row: FileEntry): HTMLAttributes {
  return store.highlightPath !== null && row.path === store.highlightPath
    ? { class: 'row-highlight' }
    : {}
}

/** FILE_005 统一冲突决策（4.4.8；上传/移动/解压共用） */
const pendingConflict = ref<ConflictPayload | null>(null)

/** 递归 chmod 部分失败明细行（页面级 NAlert 数据源；v1.2 D-17 ⑤） */
function onChmodPartial(
  appliedCount: number,
  skippedCount: number,
  failedCount: number,
  failures: ChmodFailureItem[]
): void {
  chmodPartial.value = {
    appliedCount,
    skippedCount,
    failedCount,
    lines: chmodFailureLines(failures)
  }
}

function onAction(key: string, row: FileEntry): void {
  store.clearHighlight()
  switch (key) {
    case 'download':
      void onDownload(row)
      break
    case 'edit':
      openEditor(row)
      break
    case 'version':
      versionPath.value = row.path
      versionShow.value = true
      break
    case 'rename':
      renameTarget.value = row
      renameShow.value = true
      break
    case 'move':
      moveTarget.value = row
      moveShow.value = true
      break
    case 'unarchive':
      unarchiveTarget.value = row
      unarchiveShow.value = true
      break
    case 'chmod':
      chmodTarget.value = row
      chmodShow.value = true
      break
    case 'chown':
      chownTarget.value = row
      chownShow.value = true
      break
    case 'delete':
      // 图标视图菜单承载（列表视图按钮层为 NPopconfirm 直触发，不经此分支）——同文案轻确认（R-17）
      dialog.warning({
        title: t('删除'),
        content: t('确认删除？条目将移入回收站，可在回收站还原。'),
        positiveText: t('删除'),
        negativeText: t('取消'),
        onPositiveClick: () => void onDelete(row)
      })
      break
  }
}

/** ---- 错误分流（第 1 节：FILE_001~015 逐码分流；FILE_005 冲突流在调用方处理） ---- */

function handleActionError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FILE_005')) return // 冲突流由调用方承接（此处兜底静默，避免双提示）
  const info = fileActionError(e)
  if (info === null) return
  if (info.level === 'warning') message.warning(info.text)
  else message.error(info.text)
  if (info.refreshAfter) void store.loadList()
}

/** ---- 删除（4.3：R-17 可逆删除轻确认；批量=逐行循环+单一确认+失败汇总不回滚） ---- */

async function onDelete(row: FileEntry): Promise<void> {
  store.setInFlight(row.path)
  try {
    await entryDelete(row.path)
    await store.loadList() // 改变目录内容类 → 重拉
  } catch (e) {
    handleActionError(e)
  } finally {
    store.releaseInFlight(row.path)
  }
}

async function onBatchDelete(): Promise<void> {
  const targets = [...store.selectedEntries]
  if (targets.length === 0) return
  const failures: string[] = []
  for (const t of targets) {
    store.setInFlight(t.path)
    try {
      await entryDelete(t.path)
    } catch {
      failures.push(t.name) // 部分失败汇总呈现；成功项不回滚（各自已入回收站）
    } finally {
      store.releaseInFlight(t.path)
    }
  }
  store.clearSelection()
  if (failures.length > 0) {
    message.warning(
      t('部分删除失败（成功项已入回收站不回滚）：{names}', { names: failures.join(t('、')) })
    )
  }
  await store.loadList()
}

/** ---- 下载（4.3：entryType=file；window 触发流下载，审计 security D-08 前端无感知） ---- */

async function onDownload(row: FileEntry): Promise<void> {
  store.setInFlight(row.path)
  try {
    await entryDownload(row.path)
  } catch (e) {
    handleActionError(e)
  } finally {
    store.releaseInFlight(row.path)
  }
}

/** ---- 上传管线（4.5：直传 ≤5MiB；任一 >5MiB 整组走分块逐文件三段式） ---- */

const canUpload = computed(() => authStore.isAdmin)
const fileInputRef = ref<HTMLInputElement | null>(null)
const uploading = ref(false)
const dragActive = ref(false)
const uploadProgress = ref<{ fileName: string; percent: number } | null>(null)

function pickFiles(): void {
  fileInputRef.value?.click()
}

function onInputChange(e: Event): void {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  input.value = '' // 允许再次选择同一文件
  if (files.length > 0) void handleUpload(files)
}

function onDragOver(e: DragEvent): void {
  if (!canUpload.value) return
  e.preventDefault() // dragover preventDefault 后 drop 才触发
  dragActive.value = true
}

function onDragLeave(): void {
  dragActive.value = false
}

function onDrop(e: DragEvent): void {
  dragActive.value = false
  if (!canUpload.value) return
  e.preventDefault()
  const files = Array.from(e.dataTransfer?.files ?? [])
  if (files.length > 0) void handleUpload(files)
}

async function handleUpload(files: File[]): Promise<void> {
  if (uploading.value || files.length === 0) return
  uploading.value = true
  const dir = store.writeDir() // 受管根下用 rootPath 具体路径（upload dir 空串 FILE_001，E1 修复）
  try {
    if (files.every((f) => f.size <= DIRECT_UPLOAD_LIMIT)) {
      await directUpload(dir, files)
    } else {
      await chunkedUpload(dir, files)
    }
  } finally {
    uploading.value = false
    uploadProgress.value = null
  }
}

/** 直传（≤5MiB/文件）：entryUpload onConflict=ask → FILE_005 → 4.4.8 决策重发 */
async function directUpload(dir: string, files: File[]): Promise<void> {
  try {
    const data = await entryUpload(dir, files, 'ask')
    message.success(t('已上传 {count} 个文件', { count: data.uploadedCount }))
    await store.loadList()
  } catch (e) {
    if (e instanceof ApiError && e.is('FILE_005') && isConflictList(e.data)) {
      pendingConflict.value = {
        conflicts: e.data,
        allowSkip: true,
        retry: async (strategy) => {
          const data = await entryUpload(dir, files, strategy)
          message.success(t('已上传 {count} 个文件', { count: data.uploadedCount }))
          await store.loadList()
        }
      }
      return
    }
    handleActionError(e)
  }
}

function uploadStorage(): KeyValueStorage | null {
  try {
    return sessionStorage
  } catch {
    return null
  }
}

const resumeHint = ref('')

function refreshResumeHint(): void {
  const dir = store.resolvedPath ?? ''
  const rows = sessionsInDir(uploadStorage(), dir)
  if (rows.length === 0) {
    resumeHint.value = ''
    return
  }
  const names = rows.map((s) => s.fileName).join(t('、'))
  resumeHint.value = t('有未完成的上传：{names}。重新选择同一个文件即可继续，已经传到服务器的块会跳过。', {
    names
  })
}

/** 分块（>5MiB 触发；逐文件：已有 uploadId 则跳过已收到的块，否则 chunk-init） */
async function chunkedUpload(dir: string, files: File[]): Promise<void> {
  let successCount = 0
  const storage = uploadStorage()
  for (const f of files) {
    const totalChunks = Math.max(1, Math.ceil(f.size / UPLOAD_CHUNK_SIZE))
    uploadProgress.value = { fileName: f.name, percent: 0 }
    try {
      let uploadId = ''
      let skip = new Set<number>()
      const saved = findChunkSession(storage, dir, f.name, f.size, totalChunks)
      if (saved !== null) {
        try {
          const st = await chunkStatus(saved.uploadId)
          if (st.fileName === f.name && st.totalSize === f.size && st.totalChunks === totalChunks) {
            uploadId = st.uploadId
            skip = receivedIndexSet(st.received)
          }
        } catch (e) {
          if (!(e instanceof ApiError && e.is('FILE_010'))) throw e
          removeChunkSession(storage, saved.uploadId)
        }
      }
      if (uploadId === '') {
        const init = await chunkInit(dir, f.name, f.size, totalChunks)
        uploadId = init.uploadId
        saveChunkSession(storage, {
          uploadId,
          dir,
          fileName: f.name,
          totalSize: f.size,
          totalChunks
        })
      } else if (skip.size > 0) {
        message.info(
          t('继续上传「{name}」，已跳过 {count} 个已收到的块', { name: f.name, count: skip.size })
        )
      }
      let done = 0
      for (let i = 0; i < totalChunks; i++) {
        if (skip.has(i)) {
          done += 1
          uploadProgress.value = { fileName: f.name, percent: Math.round((done / totalChunks) * 100) }
          continue
        }
        const blob = f.slice(i * UPLOAD_CHUNK_SIZE, Math.min((i + 1) * UPLOAD_CHUNK_SIZE, f.size))
        await chunkUpload(uploadId, i, blob)
        done += 1
        uploadProgress.value = { fileName: f.name, percent: Math.round((done / totalChunks) * 100) }
      }
      await chunkComplete(uploadId)
      removeChunkSession(storage, uploadId)
      successCount += 1
    } catch (e) {
      // chunk-init 同名预检 FILE_005：api 无 onConflict 参数——提示改名/取消，不虚构覆盖通道（4.5 修正声明）
      if (e instanceof ApiError && e.is('FILE_005')) {
        message.warning(t('目标已存在同名文件：{name}（请本地重命名后重传或取消）', { name: f.name }))
        continue
      }
      if (e instanceof ApiError && e.is('FILE_004')) {
        removeChunkSession(storage, findChunkSession(storage, dir, f.name, f.size, totalChunks)?.uploadId ?? '')
        message.warning(t('目标已存在同名文件：{name}', { name: f.name }))
        continue
      }
      if (e instanceof ApiError && (e.is('FILE_010') || e.is('FILE_013'))) {
        message.error(
          t('「{name}」这一块没有传完。重新选择该文件可继续，已经传到服务器的块会跳过。', {
            name: f.name
          })
        )
        continue
      }
      handleActionError(e)
    }
  }
  refreshResumeHint()
  if (successCount > 0) {
    message.success(t('已上传 {count} 个文件', { count: successCount }))
    await store.loadList()
  }
}

const archiveDownloading = ref(false)

async function onArchiveDownload(path: string): Promise<void> {
  if (archiveDownloading.value || path === '') return
  archiveDownloading.value = true
  try {
    await entryArchiveDownload(path)
  } catch (e) {
    handleActionError(e)
  } finally {
    archiveDownloading.value = false
  }
}

function onArchiveDownloadCurrent(): void {
  const path = store.resolvedPath ?? store.writeDir()
  void onArchiveDownload(path)
}

/** ---- 冲突决策（4.4.8：覆盖/跳过=携带决策重发；取消=放弃不重发） ---- */

async function onConflictDecide(strategy: 'overwrite' | 'skip'): Promise<void> {
  const payload = pendingConflict.value
  pendingConflict.value = null
  if (payload === undefined || payload === null) return
  try {
    await payload.retry(strategy)
  } catch (e) {
    handleActionError(e)
  }
}

function onConflictCancel(): void {
  pendingConflict.value = null
}

/** ---- 表格列（4.2；readonly 无选择列/无操作列，名称列仍 fixed:left） ---- */

function renderName(row: FileEntry): ReturnType<typeof h> {
  const icon = entryIcon(row.name, row.entryType)
  const iconNode = h(NIcon, { component: icon.icon, color: icon.color, size: 18 })
  const wrap = (children: ReturnType<typeof h>[]): ReturnType<typeof h> =>
    h('span', { style: { display: 'inline-flex', alignItems: 'center', gap: '6px', minWidth: 0 } }, children)
  if (row.entryType === 'directory') {
    const children: ReturnType<typeof h>[] = [
      iconNode,
      h(
        NButton,
        { text: true, type: 'primary', onClick: () => void store.navigate(row.path) },
        { default: () => row.name }
      )
    ]
    // 打包下载是数据取出，和单文件下载一样只给 admin（ADR-018）
    if (authStore.isAdmin) {
      children.push(
        h(
          NButton,
          { text: true, size: 'tiny', onClick: () => void onArchiveDownload(row.path) },
          { default: () => t('打包下载') }
        )
      )
    }
    return wrap(children)
  }
  if (row.entryType === 'symlink') {
    // 链接图标（紫）+ 名称尾注「→ 目标」；不展开目标（api 4.2.4）
    return wrap([
      iconNode,
      h('span', { style: { overflow: 'hidden', textOverflow: 'ellipsis' } }, row.name),
      h('span', { style: { fontSize: '12px', opacity: 0.55, flexShrink: 0 } }, t('→ 目标'))
    ])
  }
  if (authStore.isAdmin) {
    return wrap([
      iconNode,
      h(NButton, { text: true, type: 'primary', onClick: () => openEditor(row) }, { default: () => row.name })
    ])
  }
  // readonly：file 点击无动作（编辑为负空间，readonly 文档第 2 节）
  return wrap([iconNode, h('span', { style: { overflow: 'hidden', textOverflow: 'ellipsis' } }, row.name)])
}

const columns = computed<DataTableColumns<FileEntry>>(() => {
  const base: DataTableColumns<FileEntry> = []
  if (authStore.isAdmin) {
    base.push({ type: 'selection', width: 50 }) // 多选（压缩 4.4.9 + 批量删除 4.3）
  }
  base.push(
    { title: t('名称'), key: 'name', width: 260, fixed: 'left', render: renderName },
    {
      title: t('类型'),
      key: 'entryType',
      width: 100,
      render: (row) => {
        const icon = entryIcon(row.name, row.entryType)
        return h('span', { style: { display: 'inline-flex', alignItems: 'center', gap: '4px' } }, [
          h(NIcon, { component: icon.icon, color: icon.color, size: 14 }),
          row.entryType === 'file' ? t('文件') : row.entryType === 'directory' ? t('目录') : t('符号链接')
        ])
      }
    },
    {
      title: t('大小'),
      key: 'size',
      width: 120,
      align: 'right',
      render: (row) => formatBytes(row.size) // 目录恒 0（api 4.2.1）；B/KB/MB 前端格式化
    },
    { title: t('权限'), key: 'mode', width: 110, render: (row) => row.mode }, // 八进制原值（PageSpec 4.2 从简）
    {
      title: t('属主'),
      key: 'owner',
      width: 160,
      render: (row) => `${row.ownerUser} / ${row.ownerGroup}`
    },
    { title: t('修改时间'), key: 'mtime', width: 180, render: (row) => formatDateTime(row.mtime) }
  )
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 320,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(row.path)
        return h(
          'div',
          { style: { display: 'flex', flexWrap: 'wrap', gap: '4px' } },
          rowActions(row).map((a) => {
            if (a.key === 'delete') {
              return h(
                NPopconfirm,
                { onPositiveClick: () => void onDelete(row) },
                {
                  trigger: () =>
                    h(
                      NButton,
                      { size: 'small', type: 'error', ghost: true, disabled: inFlight },
                      { default: () => a.label }
                    ),
                  default: () => t('确认删除？条目将移入回收站，可在回收站还原。')
                }
              )
            }
            return h(
              NButton,
              { size: 'small', secondary: true, disabled: inFlight, onClick: () => onAction(a.key, row) },
              { default: () => a.label }
            )
          })
        )
      }
    })
  }
  return base
})

/** readonly 视角无 fixed:right 操作列（负空间；名称列仍 fixed:left） */
const scrollX = computed(() => (authStore.isAdmin ? 1300 : 930))

function rowKey(row: FileEntry): string {
  return row.path
}

function onCheckedChange(keys: (string | number)[]): void {
  store.setSelection(keys.map(String))
}

/** ---- 图标视图（4.2：NGrid 卡片=图标+名称；操作经选中/卡片菜单，同一 Action 集） ---- */

function dropdownOptions(row: FileEntry): DropdownOption[] {
  return rowActions(row).map((a) => ({ key: a.key, label: a.label }))
}

/** ---- 兜底提示（store 无 Message 上下文，页面 watch——service-mgmt 先例） ---- */

watch(
  () => store.listBizError,
  (msg) => {
    if (msg !== null) message.warning(msg)
  }
)

watch(
  () => store.resolvedPath,
  () => refreshResumeHint()
)

/** FILE_002 返回受管根（4.2：重置到受管根重拉） */
function backToRoot(): void {
  void store.navigate('')
}

/** 进入页面拉取（D-03）；离开清理（选择/inFlight/picker 态，PageSpec 第 2 节刷新纪律末行） */
onMounted(() => {
  refreshResumeHint()
  void store.loadList()
})

onUnmounted(() => {
  clearHighlightTimer()
  store.resetView()
})
</script>

<template>
  <div class="page">
    <n-card size="small">
      <div class="toolbar">
        <div class="nav">
          <n-button size="small" :disabled="atRoot" @click="goUp">
            <template #icon>
              <n-icon :component="ArrowUpOutline" />
            </template>
            {{ t('上级') }}
          </n-button>
          <n-breadcrumb>
            <n-breadcrumb-item v-for="c in crumbs" :key="c.path" @click="store.navigate(c.path)">
              {{ c.label }}
            </n-breadcrumb-item>
          </n-breadcrumb>
        </div>
        <div class="ctrl">
          <template v-if="!store.searchActive">
            <n-select
              :value="store.sortParams.sort"
              :options="sortFieldOptions"
              size="small"
              class="ctrl-sort"
              @update:value="(v: EntrySortField) => onSortFieldChange(v)"
            />
            <n-button size="small" @click="toggleOrder">
              <template #icon>
                <n-icon :component="orderAscending ? ArrowUpOutline : ArrowDownOutline" />
              </template>
              {{ orderAscending ? t('升序') : t('降序') }}
            </n-button>
            <n-button-group size="small">
              <n-button :type="store.viewMode === 'list' ? 'primary' : 'default'" @click="store.setViewMode('list')">
                <template #icon>
                  <n-icon :component="ListOutline" />
                </template>
                {{ t('列表') }}
              </n-button>
              <n-button :type="store.viewMode === 'grid' ? 'primary' : 'default'" @click="store.setViewMode('grid')">
                <template #icon>
                  <n-icon :component="GridOutline" />
                </template>
                {{ t('图标') }}
              </n-button>
            </n-button-group>
          </template>
          <template v-if="authStore.isAdmin">
            <input
              ref="fileInputRef"
              type="file"
              multiple
              class="upload-input"
              @change="onInputChange"
            />
            <n-button size="small" type="primary" :loading="uploading" @click="pickFiles">
              <template #icon>
                <n-icon :component="CloudUploadOutline" />
              </template>
              {{ t('上传') }}
            </n-button>
            <n-button size="small" @click="createShow = true">
              <template #icon>
                <n-icon :component="AddOutline" />
              </template>
              {{ t('新建') }}
            </n-button>
            <n-button size="small" :disabled="store.selection.length === 0" @click="archiveShow = true">
              <template #icon>
                <n-icon :component="ArchiveOutline" />
              </template>
              {{ t('压缩') }}
            </n-button>
            <n-button size="small" quaternary @click="pathScopeShow = true">
              <template #icon>
                <n-icon :component="SettingsOutline" />
              </template>
              {{ t('路径边界设置') }}
            </n-button>
            <n-button size="small" quaternary @click="versionSettingShow = true">
              <template #icon>
                <n-icon :component="TimeOutline" />
              </template>
              {{ t('版本设置') }}
            </n-button>
          </template>
          <n-button
            v-if="authStore.isAdmin"
            size="small"
            :loading="archiveDownloading"
            :disabled="store.resolvedPath === null"
            @click="onArchiveDownloadCurrent"
          >
            {{ t('打包下载') }}
          </n-button>
          <n-button size="small" :loading="store.listLoading" @click="store.loadList()">{{ t('刷新') }}</n-button>
        </div>
      </div>
      <!-- v1.4 路径输入跳转（4.7.2；限受管根；两角色可用） -->
      <div class="path-row">
        <n-input
          v-model:value="pathInput"
          size="small"
          class="path-input"
          :placeholder="t('输入绝对路径后回车跳转，如 /www/example.com')"
          @focus="onPathInputFocus"
          @keyup.enter="onJump"
        />
        <n-button size="small" :loading="jumpBusy" @click="onJump">{{ t('跳转') }}</n-button>
      </div>
      <n-alert
        v-if="jumpError !== null"
        :type="jumpError.level"
        :show-icon="true"
        :bordered="false"
        class="inline-alert"
      >
        {{ jumpError.text }}
      </n-alert>
      <!-- v1.4 目录内文件搜索（4.7.1；两角色可用） -->
      <div class="search-row">
        <n-input
          v-model:value="searchInput"
          size="small"
          class="search-input"
          :placeholder="t('在当前目录中搜索文件名…')"
          @keyup.enter="onSearch"
        />
        <n-checkbox
          :checked="store.searchRecursive"
          @update:checked="(v: boolean) => (store.searchRecursive = v)"
        >
          {{ t('包含子目录') }}
        </n-checkbox>
        <n-button size="small" type="primary" :loading="store.searchLoading" @click="onSearch">
          {{ t('搜索') }}
        </n-button>
        <n-button size="small" @click="onClearSearch">{{ t('清除') }}</n-button>
      </div>
      <div v-if="store.searchTooLong" class="search-hint">{{ t('关键词最长 128 个字符') }}</div>
      <div v-if="store.searchError !== null" class="search-hint search-error">
        {{ store.searchError }}
      </div>
      <div class="meta-row">
        <span class="meta">
          {{ t('共 {total} 项', { total: store.total }) }}<template v-if="store.generatedAt !== null"> · {{ t('数据生成于 {time}', { time: generatedAtText }) }}</template>
        </span>
        <span v-if="authStore.isAdmin && store.selection.length > 0" class="meta">
          {{ t('已选 {count} 项', { count: store.selection.length }) }}
          <n-popconfirm @positive-click="onBatchDelete">
            <template #trigger>
              <n-button size="tiny" type="error" ghost>{{ t('删除所选') }}</n-button>
            </template>
            {{ t('确认删除所选 {count} 项？将移入回收站。', { count: store.selection.length }) }}
          </n-popconfirm>
        </span>
      </div>
      <div v-if="authStore.isAdmin && resumeHint !== ''" class="upload-progress">
        <span class="meta">{{ resumeHint }}</span>
      </div>
      <div v-if="uploadProgress !== null" class="upload-progress">
        <span class="meta">{{ t('{name}（分块上传中）', { name: uploadProgress.fileName }) }}</span>
        <n-progress type="line" :percentage="uploadProgress.percent" :height="8" :show-indicator="false" />
      </div>
    </n-card>

    <!-- FILE_002 页面级横幅（正常导航不可达，符号链接外指等兜底） -->
    <n-card v-if="store.scopeError !== null" size="small">
      <n-alert type="error" :title="FILE_ERROR_TEXT['FILE_002']">
        <n-button size="small" @click="backToRoot">{{ t('返回受管根') }}</n-button>
      </n-alert>
    </n-card>

    <!-- 递归 chmod 部分失败汇总（v1.2 D-17 ⑤：生效/跳过/失败计数 + 明细至多 20 条；warning 可关闭） -->
    <n-card v-if="authStore.isAdmin && chmodPartial !== null" size="small">
      <n-alert
        type="warning"
        :bordered="false"
        closable
        :title="
          t('已生效 {applied} 项，跳过 {skipped} 项（符号链接），失败 {failed} 项', {
            applied: chmodPartial.appliedCount,
            skipped: chmodPartial.skippedCount,
            failed: chmodPartial.failedCount
          })
        "
        @close="chmodPartial = null"
      >
        <ul class="chmod-partial-list">
          <li v-for="(line, i) in chmodPartial.lines" :key="i">{{ line }}</li>
        </ul>
      </n-alert>
    </n-card>

    <n-card
      v-if="store.scopeError === null"
      size="small"
      :title="store.searchActive ? t('搜索结果') : currentTitle"
    >
      <!-- v1.4 搜索结果视图（4.7.1：搜索态主表格区切换；无选择列/无操作列/无分页；结果按 path 升序固定） -->
      <template v-if="store.searchActive && store.searchResult !== null">
        <n-alert type="info" :show-icon="true" :bordered="false" class="search-alert">
          {{ searchInfoText }}
        </n-alert>
        <n-alert
          v-if="searchTruncatedText !== ''"
          type="warning"
          :show-icon="true"
          :bordered="false"
          class="search-alert"
        >
          {{ searchTruncatedText }}
        </n-alert>
        <n-data-table
          :columns="searchColumns"
          :data="store.searchResult.items"
          :loading="store.searchLoading"
          :row-key="rowKey"
          :scroll-x="980"
        >
          <template #empty>
            <n-empty :description="searchEmptyText" class="empty">
              <template #extra>
                <div class="search-empty-extra">
                  <span class="meta">{{ t('可尝试勾选『包含子目录』或更换关键词') }}</span>
                  <n-button size="small" @click="onClearSearch">{{ t('返回当前目录') }}</n-button>
                </div>
              </template>
            </n-empty>
          </template>
        </n-data-table>
      </template>
      <template v-else>
        <!-- 拖拽放置（admin；readonly 监听不注册——负空间，PageSpec readonly 第 2 节） -->
        <div
          class="dropzone"
          :class="{ dragging: dragActive }"
          v-on="authStore.isAdmin ? { dragover: onDragOver, dragleave: onDragLeave, drop: onDrop } : {}"
        >
          <n-data-table
            v-if="store.viewMode === 'list'"
            :columns="columns"
            :data="store.entries"
            :loading="store.listLoading"
            :scroll-x="scrollX"
            :row-key="rowKey"
            :row-props="rowProps"
            :checked-row-keys="store.selection"
            @update:checked-row-keys="onCheckedChange"
          >
            <template #empty>
              <n-empty :description="t('此目录为空')" class="empty" />
            </template>
          </n-data-table>

          <template v-else>
            <n-spin :show="store.listLoading" size="small">
              <n-empty v-if="store.entries.length === 0" :description="t('此目录为空')" class="empty" />
              <n-grid v-else cols="2 s:3 m:4 l:5" responsive="screen" :x-gap="10" :y-gap="10">
                <n-gi v-for="row in store.entries" :key="row.path">
                  <div class="entry-card" :class="{ selected: store.selection.includes(row.path) }">
                    <div class="card-head">
                      <n-checkbox
                        v-if="authStore.isAdmin"
                        :checked="store.selection.includes(row.path)"
                        @update:checked="(v: boolean) => store.toggleSelection(row.path, v)"
                      />
                      <n-button
                        v-if="authStore.isAdmin && row.entryType === 'directory'"
                        size="tiny"
                        quaternary
                        @click="onArchiveDownload(row.path)"
                      >
                        {{ t('打包下载') }}
                      </n-button>
                      <n-dropdown
                        v-if="authStore.isAdmin"
                        trigger="click"
                        :options="dropdownOptions(row)"
                        @select="(key: string) => onAction(key, row)"
                      >
                        <n-button size="tiny" quaternary>{{ t('操作') }}</n-button>
                      </n-dropdown>
                    </div>
                    <div class="card-body" @click="onCardOpen(row)">
                      <n-icon
                        :component="entryIcon(row.name, row.entryType).icon"
                        :color="entryIcon(row.name, row.entryType).color"
                        :size="34"
                      />
                      <span class="card-name" :title="row.name">{{ row.name }}</span>
                    </div>
                  </div>
                </n-gi>
              </n-grid>
            </n-spin>
          </template>
        </div>
      </template>
    </n-card>

    <!-- Dialog 集合（4.4；readonly 触发入口均不渲染，整组不挂载不触发） -->
    <template v-if="authStore.isAdmin">
      <create-entry-modal v-model:show="createShow" :dir="writeDir" @created="store.loadList()" />
      <rename-modal v-model:show="renameShow" :entry="renameTarget" @renamed="store.loadList()" />
      <move-modal
        v-model:show="moveShow"
        :entry="moveTarget"
        :start-dir="writeDir"
        @moved="store.loadList()"
        @conflict="(p: ConflictPayload) => (pendingConflict = p)"
      />
      <chmod-modal
        v-model:show="chmodShow"
        :entry="chmodTarget"
        @done="(path: string, mode: string) => store.applyMetaPatch(path, { mode })"
        @partial="onChmodPartial"
      />
      <chown-modal
        v-model:show="chownShow"
        :entry="chownTarget"
        @done="(path: string, u: string, g: string) => store.applyMetaPatch(path, { ownerUser: u, ownerGroup: g })"
      />
      <archive-modal v-model:show="archiveShow" :selected="store.selectedEntries" @done="store.loadList()" />
      <unarchive-modal
        v-model:show="unarchiveShow"
        :entry="unarchiveTarget"
        @done="store.loadList()"
        @conflict="(p: ConflictPayload) => (pendingConflict = p)"
      />
      <path-scope-modal
        v-model:show="pathScopeShow"
        @updated="
          () => {
            store.invalidateRoot() // 受管根可能已变：失效 rootPath，由本次 root-default 重解（E1 修复）
            void store.loadList()
          }
        "
      />
      <version-history-drawer
        v-model:show="versionShow"
        :path="versionPath"
        @list-changed="store.loadList()"
      />
      <version-setting-modal v-model:show="versionSettingShow" @saved="onVersionSettingSaved" />
    </template>

    <!-- FILE_005 冲突决策（4.4.8；上传/移动/解压共用） -->
    <conflict-modal :payload="pendingConflict" @decide="onConflictDecide" @cancel="onConflictCancel" />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.toolbar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}
.nav {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  min-width: 0;
}
.ctrl {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.ctrl-sort {
  width: 120px;
}
.path-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
  flex-wrap: wrap;
}
.path-input {
  width: 420px;
  max-width: 100%;
}
.search-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 10px;
  flex-wrap: wrap;
}
.search-input {
  width: 320px;
  max-width: 100%;
}
.search-hint {
  margin-top: 6px;
  font-size: 12px;
  opacity: 0.7;
}
.search-error {
  color: var(--dg-stop);
  opacity: 1;
}
.inline-alert {
  margin-top: 8px;
}
.search-alert {
  margin-bottom: 10px;
}
.search-empty-extra {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  justify-content: center;
}
:deep(.row-highlight) td {
  background-color: color-mix(in srgb, var(--dg-run) 14%, transparent);
}
.meta-row {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 10px;
}
.meta {
  font-size: 12px;
  opacity: 0.6;
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.upload-progress {
  margin-top: 8px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-width: 420px;
}
.upload-input {
  display: none;
}
.dropzone {
  border: 1px dashed transparent;
  border-radius: 4px;
  padding: 2px;
  min-height: 120px;
}
.dropzone.dragging {
  border-color: color-mix(in srgb, var(--dg-run) 60%, transparent);
}
.empty {
  padding: 32px 0;
}
.entry-card {
  border: 1px solid var(--dg-line);
  border-radius: 6px;
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.entry-card.selected {
  border-color: color-mix(in srgb, var(--dg-run) 55%, transparent);
}
.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 22px;
}
.card-body {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 8px 4px;
  cursor: pointer;
  min-width: 0;
}
.card-name {
  font-size: 12px;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  word-break: break-all;
}
/* 递归 chmod 部分失败明细（v1.2：路径 + 原因逐行） */
.chmod-partial-list {
  margin: 4px 0 0;
  padding-left: 18px;
  font-size: 12px;
  line-height: 1.8;
  word-break: break-all;
}
</style>
