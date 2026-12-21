/**
 * editorStore —— PageSpec 第 1 节声明：path/content/dirty/savedMeta；
 * v1.4（v0.8.1 B3）增版本历史态：versionPanelOpen/versions/versionContent/versionSettings。
 * edit 页（/files/edit?path=…，admin 专属——readonly 组件内兜底跳回，负空间）：
 * 进入 entryContent 加载（FILE_006/002/003 拒绝进入）；保存 entryContentSave 全量覆盖（I-09，
 * 响应新值直更 savedMeta；versionRecorded=false 时如实告知未留存历史版本，不阻断保存）；
 * dirty=编辑内容≠加载内容（P3 前端态，路由离开/beforeunload 拦截）。
 * 版本历史面板由版本目标文件真实路径寻址（列表行「版本」与 edit 页头部入口共用同一套状态）。
 */
import { ref } from 'vue'
import { defineStore } from 'pinia'
import { ApiError } from '@/api/http'
import {
  entryContent,
  versionContent,
  versionList,
  versionSettingGet,
  versionSettingSave
} from '@/api/file'
import type {
  ContentSaveData,
  VersionContentData,
  VersionItem,
  VersionRetention,
  VersionSettingData,
  VersionSettingSaveResult
} from '@/types/file'

/** 加载失败分类（PageSpec 第 5 节：FILE_006 warning+返回 / FILE_002、FILE_003 错误提示+返回） */
export type EditorLoadError = 'not_editable' | 'out_of_scope' | 'not_found' | 'error' | null

export const useEditorStore = defineStore('editor', () => {
  const path = ref('')
  /** 加载内容（dirty 比对基线；保存成功后更新为已保存内容） */
  const content = ref('')
  const dirty = ref(false)
  const savedMeta = ref<{ size: number; mtime: string } | null>(null)
  const loading = ref(false)
  const loadError = ref<EditorLoadError>(null)

  /** ---- v1.4 版本历史面板态（PageSpec 第 1 节声明；Drawer/设置 Dialog 共用） ---- */
  const versionPanelOpen = ref(false)
  const versionTargetPath = ref('')
  const versions = ref<VersionItem[]>([])
  const versionsTotal = ref(0)
  const versionRetention = ref<VersionRetention | null>(null)
  const versionContentData = ref<VersionContentData | null>(null)
  const versionSettings = ref<VersionSettingData | null>(null)
  const versionLoading = ref(false)

  async function load(target: string): Promise<EditorLoadError> {
    loading.value = true
    loadError.value = null
    content.value = ''
    dirty.value = false
    savedMeta.value = null
    try {
      const data = await entryContent(target)
      path.value = data.path
      content.value = data.content
      savedMeta.value = { size: data.size, mtime: data.mtime }
      return null
    } catch (e) {
      if (e instanceof ApiError) {
        if (e.is('FILE_006')) loadError.value = 'not_editable'
        else if (e.is('FILE_002')) loadError.value = 'out_of_scope'
        else if (e.is('FILE_003')) loadError.value = 'not_found'
        else loadError.value = 'error'
      } else {
        loadError.value = 'error'
      }
      return loadError.value
    } finally {
      loading.value = false
    }
  }

  function setDirty(value: boolean): void {
    dirty.value = value
  }

  /** 保存成功：savedMeta 以响应新值直更 + dirty 基线复位（content=已保存内容，api 响应 {path,size,mtime}） */
  function applySaved(data: ContentSaveData, savedContent: string): void {
    savedMeta.value = { size: data.size, mtime: data.mtime }
    content.value = savedContent
    dirty.value = false
  }

  /** 版本恢复后重载文件内容（替换编辑器内容由调用方负责；dirty 复位） */
  async function reloadContent(): Promise<EditorLoadError> {
    if (path.value === '') return 'error'
    return await load(path.value)
  }

  /** 离开页面/换文件：全量复位 */
  function reset(): void {
    path.value = ''
    content.value = ''
    dirty.value = false
    savedMeta.value = null
    loading.value = false
    loadError.value = null
    versionPanelOpen.value = false
    versionTargetPath.value = ''
    versions.value = []
    versionsTotal.value = 0
    versionRetention.value = null
    versionContentData.value = null
    versionSettings.value = null
    versionLoading.value = false
  }

  /** ---- 版本历史（PageSpec 4.6） ---- */

  function openVersionPanel(targetPath: string): void {
    versionTargetPath.value = targetPath
    versionPanelOpen.value = true
  }

  function closeVersionPanel(): void {
    versionPanelOpen.value = false
    versionContentData.value = null
  }

  /** 重拉版本列表（FILE_018/003/002 由调用方分流） */
  async function loadVersions(): Promise<void> {
    const target = versionTargetPath.value
    if (target === '') return
    versionLoading.value = true
    try {
      const data = await versionList(target)
      if (versionTargetPath.value !== target) return // 迟到响应按 path 丢弃
      versions.value = data.items
      versionsTotal.value = data.total
      versionRetention.value = data.retention
    } finally {
      versionLoading.value = false
    }
  }

  async function loadVersionContent(id: number): Promise<VersionContentData> {
    const data = await versionContent(id)
    versionContentData.value = data
    return data
  }

  async function loadVersionSettings(): Promise<VersionSettingData> {
    const data = await versionSettingGet()
    versionSettings.value = data
    return data
  }

  async function saveVersionSettings(
    keepPerFile: number,
    capacityBytes: number
  ): Promise<VersionSettingSaveResult> {
    const data = await versionSettingSave(keepPerFile, capacityBytes)
    versionSettings.value = {
      keepPerFile: data.keepPerFile,
      capacityBytes: data.capacityBytes,
      usedBytes: data.usedBytes,
      versionCount: data.versionCount
    }
    return data
  }

  /** 保存动作归 api 层（entryContentSave），此处仅暴露直更入口——页面持有 loading 态 */
  return {
    path,
    content,
    dirty,
    savedMeta,
    loading,
    loadError,
    versionPanelOpen,
    versionTargetPath,
    versions,
    versionsTotal,
    versionRetention,
    versionContentData,
    versionSettings,
    versionLoading,
    load,
    setDirty,
    applySaved,
    reloadContent,
    reset,
    openVersionPanel,
    closeVersionPanel,
    loadVersions,
    loadVersionContent,
    loadVersionSettings,
    saveVersionSettings
  }
})
