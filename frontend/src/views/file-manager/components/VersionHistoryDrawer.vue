<script setup lang="ts">
/**
 * 文件版本历史面板（PageSpec 4.6，v1.4；admin 专属；NDrawer 宽 720，不离开当前页）。
 * 入口：files 列表行操作「版本」（仅 entryType=file）或 edit 页头部「版本历史」按钮。
 * 头部：标题「版本历史 · {文件名}」+「版本设置」+「刷新」；打开时 versionList {path}。
 * 留存说明条（不可关闭）+ retention 摘要；版本列表（版本/大小/保存时间/保存人/操作 预览·恢复）；
 * 预览 → versionContent → 只读 Monaco NModal（binary=true 提示无法在线预览；不提供下载/导出）；
 * 恢复 → 确认 NModal（fromEditor 且 dirty 追加警告）→ versionRestore：
 *   changed=true → 成功 toast + 版本面板重拉 + emit('restored')（edit 页重载内容）；
 *   changed=false → info 提示无需恢复；FILE_011/018/002/003/013 按 4.6.2 映射。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { RefreshOutline } from '@vicons/ionicons5'
import { versionRestore } from '@/api/file'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useEditorStore } from '@/stores/editor'
import {
  formatBytes,
  formatDateTime
} from '@/utils/format'
import type {
  VersionContentData,
  VersionItem,
  VersionRestoreData
} from '@/types/file'
import { scopeReason, versionRestoredText } from '@/types/file'
import { fileActionError } from '../errors'
import VersionPreviewModal from './VersionPreviewModal.vue'
import VersionSettingModal from './VersionSettingModal.vue'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  /** 目标文件真实路径（列表行 path / edit 页 store.path） */
  path: string
  /** 从 edit 页打开：恢复确认框按 dirty 追加警告、成功 emit('restored') */
  fromEditor?: boolean
  /** edit 页当前 dirty 态 */
  dirty?: boolean
}>()

const emit = defineEmits<{
  /** 恢复成功（changed=true）：edit 页重载文件内容替换编辑器 */
  restored: [data: VersionRestoreData]
  /** FILE_003 文件已不存在：宿主刷新当前目录列表 */
  'list-changed': []
}>()

const store = useEditorStore()
const authStore = useAuthStore()
const message = useMessage()

const restoreTarget = ref<VersionItem | null>(null)
const restoring = ref(false)
const rowBusyId = ref<number | null>(null)
const previewData = ref<VersionContentData | null>(null)
const settingShow = ref(false)

const fileName = computed(() => {
  const p = store.versionTargetPath !== '' ? store.versionTargetPath : props.path
  return p.split('/').filter(Boolean).pop() ?? p
})

const retention = computed(() => store.versionRetention)

const retentionText = computed(() => {
  const r = retention.value
  if (r === null) return ''
  return t('每文件保留最近 {keep} 个版本 · 全局容量 {capacity} · 已用 {used} / 共 {count} 个版本', {
    keep: r.keepPerFile,
    capacity: formatCapacityText(r.capacityBytes),
    used: formatCapacityText(r.usedBytes),
    count: r.versionCount
  })
})

function formatCapacityText(bytes: number): string {
  if (bytes >= 1024 ** 3) {
    const gib = bytes / 1024 ** 3
    return `${Number.isInteger(gib) ? gib : gib.toFixed(1)} GiB`
  }
  const mib = bytes / 1024 ** 2
  return `${Number.isInteger(mib) ? mib : mib.toFixed(1)} MiB`
}

function handleLoadError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FILE_003')) {
    message.warning(t('文件不存在（可能已被删除或移动）'))
    show.value = false
    emit('list-changed')
    return
  }
  const info = fileActionError(e)
  if (info === null) return
  if (info.level === 'warning') message.warning(info.text)
  else message.error(info.text)
}

async function loadVersions(): Promise<void> {
  try {
    await store.loadVersions()
  } catch (e) {
    handleLoadError(e)
  }
}

function onRefresh(): void {
  void loadVersions()
}

watch([show, () => props.path], ([open, path]) => {
  if (!open || path === '') return
  store.openVersionPanel(path)
  restoreTarget.value = null
  previewData.value = null
  rowBusyId.value = null
  void loadVersions()
})

watch(show, (open) => {
  if (!open) store.closeVersionPanel()
})

/** 预览：versionContent → 只读 Monaco 弹窗（FILE_018 → warning + 关闭预览 + 重拉列表） */
async function onPreview(row: VersionItem): Promise<void> {
  if (rowBusyId.value !== null) return
  rowBusyId.value = row.id
  try {
    const data = await store.loadVersionContent(row.id)
    previewData.value = data
  } catch (e) {
    if (e instanceof ApiError && e.is('FILE_018')) {
      previewData.value = null
      message.warning(t('历史版本不存在或已被清理'))
      await loadVersions()
      return
    }
    handleLoadError(e)
  } finally {
    rowBusyId.value = null
  }
}

function askRestore(row: VersionItem): void {
  restoreTarget.value = row
}

const restoreConfirmText = computed(() => {
  const row = restoreTarget.value
  if (row === null) return ''
  return t(
    '将把 {path} 的内容替换为版本 #{id}（保存于 {createdAt}）。当前内容会先自动保存为一个新历史版本，之后仍可恢复回来；若当前文件超过 1MiB 则无法恢复。',
    {
      path: store.versionTargetPath,
      id: row.id,
      createdAt: formatDateTime(row.createdAt)
    }
  )
})

async function confirmRestore(): Promise<void> {
  const row = restoreTarget.value
  if (row === null || restoring.value) return
  restoring.value = true
  try {
    const data = await versionRestore(row.id)
    restoreTarget.value = null
    if (data.changed) {
      message.success(versionRestoredText(data))
      emit('restored', data)
    } else {
      message.info(t('当前内容与该版本一致，无需恢复'))
    }
    await loadVersions()
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('FILE_011')) {
        const reason = scopeReason(e.data)
        message.error(reason ?? t('当前文件超过 1MiB，无法安全恢复历史版本'))
        restoreTarget.value = null
        return
      }
      if (e.is('FILE_018')) {
        message.warning(t('历史版本不存在或已被清理'))
        restoreTarget.value = null
        await loadVersions()
        return
      }
      if (e.is('FILE_003')) {
        message.warning(t('文件不存在（可能已被删除或移动）'))
        restoreTarget.value = null
        show.value = false
        emit('list-changed')
        return
      }
    }
    const info = e instanceof ApiError ? fileActionError(e) : null
    if (info !== null) {
      if (info.level === 'warning') message.warning(info.text)
      else message.error(info.text)
    }
  } finally {
    restoring.value = false
  }
}

function onSettingSaved(): void {
  if (show.value) void loadVersions()
}
</script>

<template>
  <n-drawer v-model:show="show" :width="720" placement="right">
    <n-drawer-content closable>
      <template #header>
        <div class="drawer-header">
          <span class="drawer-header__title">
            {{ t('版本历史 · {name}', { name: fileName }) }}
          </span>
          <n-button
            v-if="authStore.isAdmin"
            size="tiny"
            quaternary
            :title="t('刷新')"
            :loading="store.versionLoading"
            @click="onRefresh"
          >
            <template #icon>
              <n-icon :component="RefreshOutline" />
            </template>
          </n-button>
          <n-button v-if="authStore.isAdmin" size="tiny" @click="settingShow = true">
            {{ t('版本设置') }}
          </n-button>
        </div>
      </template>

      <div class="panel">
        <n-alert type="default" :bordered="false" :closable="false">
          <div>
            {{
              t(
                '这里显示文件保存前自动留存的历史内容。恢复某个版本前，当前内容会先保存为一个新版本（当前文件超过 1MiB 时无法恢复）。'
              )
            }}
          </div>
          <div v-if="retention !== null" class="retention">{{ retentionText }}</div>
        </n-alert>

        <n-spin :show="store.versionLoading" size="small">
          <div v-if="store.versions.length === 0 && !store.versionLoading" class="empty">
            <n-empty :description="t('暂无历史版本')">
              <template #extra>
                <span class="empty-hint">{{ t('保存文件内容时自动留存写前版本') }}</span>
              </template>
            </n-empty>
          </div>
          <div v-else class="version-table">
            <div class="row row--head">
              <span class="col col--id">{{ t('版本') }}</span>
              <span class="col col--size">{{ t('大小') }}</span>
              <span class="col col--time">{{ t('保存时间') }}</span>
              <span class="col col--who">{{ t('保存人') }}</span>
              <span class="col col--ops">{{ t('操作') }}</span>
            </div>
            <div v-for="row in store.versions" :key="row.id" class="row">
              <span class="col col--id mono">#{{ row.id }}</span>
              <span class="col col--size">{{ formatBytes(row.size) }}</span>
              <span class="col col--time">{{ formatDateTime(row.createdAt) }}</span>
              <span class="col col--who">{{ row.operatorName }}</span>
              <span class="col col--ops">
                <n-button
                  size="tiny"
                  secondary
                  :disabled="rowBusyId === row.id || restoring"
                  :loading="rowBusyId === row.id"
                  @click="onPreview(row)"
                >
                  {{ t('预览') }}
                </n-button>
                <n-button
                  size="tiny"
                  secondary
                  :disabled="rowBusyId === row.id || restoring"
                  @click="askRestore(row)"
                >
                  {{ t('恢复', undefined, 'version') }}
                </n-button>
              </span>
            </div>
          </div>
        </n-spin>
      </div>
    </n-drawer-content>
  </n-drawer>

  <!-- 版本只读预览（只读 Monaco；binary 提示无法预览；无下载/导出） -->
  <version-preview-modal
    :data="previewData"
    :file-path="store.versionTargetPath"
    @close="previewData = null"
  />

  <!-- 恢复确认（仅「确认恢复」调用 versionRestore；取消关闭不请求） -->
  <n-modal
    :show="restoreTarget !== null"
    preset="card"
    :title="restoreTarget !== null ? t('恢复历史版本 #{id}', { id: restoreTarget.id }) : t('恢复历史版本')"
    style="width: 540px"
    :mask-closable="false"
    @update:show="(v: boolean) => { if (!v) restoreTarget = null }"
  >
    <div class="restore-body">
      <p class="restore-text">{{ restoreConfirmText }}</p>
      <n-alert v-if="fromEditor === true && dirty === true" type="warning" :show-icon="true">
        {{ t('编辑器中还有未保存的更改，恢复后将丢弃并重新加载。') }}
      </n-alert>
    </div>
    <template #footer>
      <div class="footer">
        <n-button :disabled="restoring" @click="restoreTarget = null">{{ t('取消') }}</n-button>
        <n-button type="error" :loading="restoring" @click="confirmRestore">
          {{ t('确认恢复') }}
        </n-button>
      </div>
    </template>
  </n-modal>

  <!-- 版本设置 Dialog（4.4.10） -->
  <version-setting-modal v-model:show="settingShow" @saved="onSettingSaved" />
</template>

<style scoped>
.drawer-header {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-width: 0;
}
.drawer-header__title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.retention {
  margin-top: 6px;
  font-size: 12px;
  opacity: 0.65;
}
.empty {
  padding: 36px 0;
}
.empty-hint {
  font-size: 12px;
  opacity: 0.65;
}
.version-table {
  border: 1px solid var(--dg-line);
  border-radius: 4px;
  overflow: hidden;
}
.row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-top: 1px solid var(--dg-line);
  font-size: 12px;
}
.row--head {
  border-top: none;
  background-color: var(--dg-surface-2);
  font-weight: 500;
  opacity: 0.8;
}
.col--id {
  width: 76px;
  flex-shrink: 0;
}
.col--size {
  width: 92px;
  flex-shrink: 0;
}
.col--time {
  flex: 1;
  min-width: 0;
}
.col--who {
  width: 96px;
  flex-shrink: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.col--ops {
  display: inline-flex;
  gap: 6px;
  width: 140px;
  flex-shrink: 0;
  justify-content: flex-end;
}
.mono {
  font-family: var(--dg-font-mono);
}
.restore-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.restore-text {
  margin: 0;
  font-size: 13px;
  line-height: 1.8;
  word-break: break-all;
}
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
