<script setup lang="ts">
/**
 * 配置历史版本抽屉（PageSpec env-mgmt v1.10 4.2.6a；api v1.12 D-40）：
 * 只读回看——版本清单（时间倒序最多 20 条，含保存时间/操作者/来源/大小）+ 点击查看只读内容
 * + 「与当前对比」开关（仅前端按行对比当前文件内容，不另调接口；差异行着色）。
 * 两角色同等可看（readonly 只读视图）。无「恢复」「导出」「下载」按钮（后端亦不提供，
 * 需要恢复时复制历史内容到编辑框后重新保存——会生成一份新的历史版本）。
 * 错误：ENV_019（historyId 不存在/不匹配）→ 抽屉内 NAlert warning + 重拉清单；
 * ENV_004（环境未装，按版本寻址）/ ENV_007 → 抽屉内 NAlert warning。
 */
import { computed, ref, watch } from 'vue'
import { envConfigHistoryContent, envConfigHistoryList } from '@/api/env'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import type { EnvType } from '@/types/enums'
import type {
  EnvConfigHistoryContentData,
  EnvConfigHistoryItem
} from '@/types/env'
import { formatBytes, formatDateTime } from '@/utils/format'
import { diffLines, historySourceLabel } from '../configHistoryMeta'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  envType: EnvType
  fileId: string
  fileLabel: string
  /** php_fpm 多版本寻址（缺省=默认版本） */
  phpVersion?: string | null
  /** 当前文件内容（来自 envConfigFile 已加载正文；仅作「与当前对比」数据源，不另发请求） */
  currentContent: string
  /** 保存成功后递增：抽屉打开时重拉清单 */
  reloadTick?: number
}>()

function phpVersionParam(): string | undefined {
  return props.phpVersion != null && props.phpVersion !== '' ? props.phpVersion : undefined
}

function reasonOf(data: unknown, fallback: string): string {
  const r = (data as Record<string, unknown> | null)?.reason
  return typeof r === 'string' && r !== '' ? r : fallback
}

const items = ref<EnvConfigHistoryItem[]>([])
const total = ref(0)
const listLoading = ref(false)
const listError = ref<string | null>(null)

const selectedId = ref<number | null>(null)
const contentData = ref<EnvConfigHistoryContentData | null>(null)
const contentLoading = ref(false)
const contentError = ref<string | null>(null)
const compare = ref(false)
/** 同一版本不重复请求（按 historyId 缓存已取内容） */
const contentCache = new Map<number, EnvConfigHistoryContentData>()

const diff = computed(() =>
  contentData.value === null ? [] : diffLines(contentData.value.content, props.currentContent)
)

async function loadList(): Promise<void> {
  if (props.fileId === '') return
  listLoading.value = true
  listError.value = null
  try {
    const data = await envConfigHistoryList(props.envType, props.fileId, phpVersionParam())
    items.value = data.items
    total.value = data.total
  } catch (e) {
    items.value = []
    total.value = 0
    if (e instanceof ApiError) {
      if (e.is('ENV_004')) listError.value = t('环境未安装')
      else if (e.is('ENV_007')) listError.value = reasonOf(e.data, t('配置文件不存在或不可用'))
      else if (e.is('ENV_019')) listError.value = t('历史版本不存在或已被移除')
      else listError.value = reasonOf(e.data, t('历史版本加载失败'))
    } else {
      listError.value = t('历史版本加载失败')
    }
  } finally {
    listLoading.value = false
  }
}

async function openItem(item: EnvConfigHistoryItem): Promise<void> {
  selectedId.value = item.id
  contentError.value = null
  const cached = contentCache.get(item.id)
  if (cached !== undefined) {
    contentData.value = cached
    return
  }
  contentLoading.value = true
  contentData.value = null
  try {
    const data = await envConfigHistoryContent(
      props.envType,
      props.fileId,
      item.id,
      phpVersionParam()
    )
    contentCache.set(item.id, data)
    if (selectedId.value === item.id) contentData.value = data
  } catch (e) {
    if (selectedId.value !== item.id) return
    contentData.value = null
    if (e instanceof ApiError && e.is('ENV_019')) {
      contentError.value = t('历史版本不存在或已被移除')
      await loadList() // 实况同步：版本可能已被清理
      return
    }
    if (e instanceof ApiError) {
      contentError.value = reasonOf(e.data, t('历史版本内容读取失败'))
    } else {
      contentError.value = t('历史版本内容读取失败')
    }
  } finally {
    contentLoading.value = false
  }
}

function resetContent(): void {
  selectedId.value = null
  contentData.value = null
  contentError.value = null
  contentLoading.value = false
  compare.value = false
  contentCache.clear()
}

function resetAndLoad(): void {
  resetContent()
  void loadList()
}

watch(
  () => [show.value, props.fileId, props.phpVersion ?? null, props.envType] as const,
  ([open]) => {
    if (!open) return
    resetAndLoad()
  }
)

watch(
  () => props.reloadTick,
  () => {
    if (show.value) void loadList()
  }
)
</script>

<template>
  <n-drawer v-model:show="show" :width="560" placement="right">
    <n-drawer-content closable :title="t('历史版本 · {label}', { label: fileLabel })">
      <n-alert v-if="listError !== null" type="warning" :closable="false" class="list-error">
        <div class="alert-line">
          <span>{{ listError }}</span>
          <n-button text type="primary" size="small" @click="loadList">{{ t('重试') }}</n-button>
        </div>
      </n-alert>
      <n-spin :show="listLoading" size="small">
        <n-empty
          v-if="items.length === 0 && !listLoading && listError === null"
          :description="t('暂无历史版本——每次在面板中保存成功后，这里会保留一份当时的文件内容')"
        />
        <ul v-else class="hist-list">
          <li
            v-for="it in items"
            :key="it.id"
            class="hist-row"
            :class="{ active: it.id === selectedId }"
            @click="openItem(it)"
          >
            <div class="hist-main">
              <span class="hist-time">{{ formatDateTime(it.savedAt) }}</span>
              <n-tag size="small" :bordered="false">{{ historySourceLabel(it.source) }}</n-tag>
            </div>
            <div class="hist-meta">
              <span>{{ t('操作者：{name}', { name: it.savedBy }) }}</span>
              <span class="mono">{{ formatBytes(it.sizeBytes) }}</span>
            </div>
          </li>
        </ul>
        <div v-if="total > 0" class="hint total-note">{{ t('共 {n} 份历史版本', { n: total }) }}</div>
      </n-spin>

      <template v-if="selectedId !== null">
        <n-divider>{{ t('版本内容') }}</n-divider>
        <n-alert v-if="contentError !== null" type="warning" :closable="false">
          {{ contentError }}
        </n-alert>
        <n-spin v-else :show="contentLoading" size="small">
          <div class="compare-bar">
            <label class="compare-toggle">
              <n-switch v-model:value="compare" size="small" />
              <span>{{ t('与当前对比') }}</span>
            </label>
            <span v-if="compare" class="legend">
              <span class="legend-add">{{ t('+ 当前新增') }}</span>
              <span class="legend-del">{{ t('- 历史版本') }}</span>
            </span>
          </div>
          <div v-if="compare && contentData !== null" class="diff mono">
            <div v-for="(line, idx) in diff" :key="idx" class="diff-line" :class="line.kind">
              <span class="ln">{{ line.oldNo ?? '' }}</span>
              <span class="ln">{{ line.newNo ?? '' }}</span>
              <span class="sign">{{ line.kind === 'add' ? '+' : line.kind === 'del' ? '-' : ' ' }}</span>
              <span class="text">{{ line.text }}</span>
            </div>
          </div>
          <n-input
            v-else-if="contentData !== null"
            type="textarea"
            :rows="14"
            :value="contentData.content"
            disabled
            class="mono hist-content"
          />
        </n-spin>
      </template>
      <div v-else-if="items.length > 0" class="hint select-hint">
        {{ t('点击上方任一版本查看内容') }}
      </div>

      <div class="hint foot-note">
        {{ t('保留最近 20 份保存后的内容。需要恢复时，可复制历史内容到编辑框后重新保存（会生成一份新的历史版本）。') }}
      </div>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.list-error {
  margin-bottom: 10px;
}
.alert-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.hist-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.hist-row {
  padding: 8px 10px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  cursor: pointer;
  background: var(--dg-surface-1);
}
.hist-row:hover {
  background: var(--dg-surface-2);
}
.hist-row.active {
  border-color: var(--dg-primary);
  background: var(--dg-surface-2);
}
.hist-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.hist-time {
  font-family: var(--dg-font-mono);
  font-size: 12.5px;
}
.hist-meta {
  margin-top: 4px;
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--dg-text-3);
}
.total-note {
  margin-top: 6px;
}
.compare-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 8px;
}
.compare-toggle {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
  cursor: pointer;
}
.legend {
  display: inline-flex;
  gap: 10px;
  font-size: 12px;
}
.legend-add {
  color: var(--dg-run);
}
.legend-del {
  color: var(--dg-stop);
}
.diff {
  max-height: 360px;
  overflow: auto;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  padding: 6px 0;
  font-size: 12px;
  line-height: 1.55;
}
.diff-line {
  display: flex;
  white-space: pre;
  padding: 0 8px;
}
.diff-line.add {
  background: color-mix(in srgb, var(--dg-run) 14%, transparent);
  color: var(--dg-run);
}
.diff-line.del {
  background: color-mix(in srgb, var(--dg-stop) 14%, transparent);
  color: var(--dg-stop);
}
.ln {
  width: 32px;
  flex-shrink: 0;
  text-align: right;
  padding-right: 8px;
  color: var(--dg-text-3);
  user-select: none;
}
.sign {
  width: 14px;
  flex-shrink: 0;
}
.text {
  white-space: pre-wrap;
  word-break: break-all;
}
.mono {
  font-family: var(--dg-font-mono);
}
.hist-content {
  font-size: 12px;
}
.select-hint {
  margin-top: 12px;
}
.foot-note {
  margin-top: 14px;
  line-height: 1.5;
}
</style>
