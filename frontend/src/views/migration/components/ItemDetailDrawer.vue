<script setup lang="ts">
/**
 * 项详情 Drawer（PageSpec migration 4.2.4，宽 640；两角色同等可看，ADR-018）：
 * 打开时按 itemId 拉一次 migrationPreviewDetail（不缓存、不轮询，每次打开重查）；
 * 头部（name + 判定 NTag + 类别 NTag + 等宽 itemId）+ 概要 + detail 按 kind 键值表
 * （itemDetailRows 纯函数，只渲染 detail 中存在的字段；未知 kind 原样键值展示）+
 * 底部「关闭」与 admin 提示小字（不设执行按钮——写入口统一在列表工具栏「开始迁移…」）。
 * 凭据零回显（I-06/I-14）：cert 仅 keyPathPresent 存在性；db_instance 仅 users 用户名与 credentialReady。
 * 错误：MIG_002 → 关闭 Drawer + 提示「迁移项已变化，已重新扫描」+ 通知父级重拉预览；
 * 其他 → Drawer 内展示 message + data.reason + 「重试」。
 */
import { computed, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useMigrationStore } from '@/stores/migration'
import { MIGRATION_ITEM_CATEGORY, MIGRATION_ITEM_FEASIBILITY, dictItem } from '@/types/enums'
import { credentialOverviewText, itemDetailRows } from '@/types/migration'

const props = defineProps<{ itemId: string }>()

const emit = defineEmits<{
  /** MIG_002 / 重试后需重拉 migrationPreviewList */
  reloadPreview: []
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useMigrationStore()
const authStore = useAuthStore()
const message = useMessage()

const canManage = computed(() => authStore.can('migration.manage'))
const item = computed(() => store.itemDetail)
const rows = computed(() =>
  item.value === null ? [] : itemDetailRows(item.value.kind, item.value.detail)
)
const errorCode = computed(() => store.itemDetailError?.code ?? '')
const errorText = computed(() => {
  const err = store.itemDetailError
  if (err === null) return ''
  return err.reason !== null ? `${err.message}（${err.reason}）` : err.message
})

function load(): void {
  void store.loadPreviewDetail(props.itemId)
}

watch(show, (v) => {
  if (v) {
    load()
  } else {
    store.clearItemDetail()
  }
})

watch(
  () => props.itemId,
  () => {
    if (show.value && props.itemId !== '') load()
  }
)

// MIG_002：实况已变化 → 关闭 Drawer + 重拉预览（PageSpec 第 1 节 / 4.2.4）
watch(
  () => store.itemDetailError,
  (err) => {
    if (err !== null && err.code === 'MIG_002') {
      message.warning(t('迁移项已变化，已重新扫描'))
      show.value = false
      emit('reloadPreview')
    }
  }
)
</script>

<template>
  <n-drawer v-model:show="show" :width="640" placement="right">
    <n-drawer-content closable :title="item?.name ?? t('迁移项详情')">
      <n-spin v-if="store.itemDetailLoading" size="medium" class="mig-drawer-spin" />

      <n-alert
        v-else-if="errorCode !== '' && errorCode !== 'MIG_002'"
        type="error"
        :title="t('迁移项详情加载失败')"
        class="mig-drawer-alert"
      >
        <div>{{ errorText }}</div>
        <n-button size="small" style="margin-top: 8px" @click="load">{{ t('重试') }}</n-button>
      </n-alert>

      <template v-else-if="item !== null">
        <!-- 头部：判定 / 类别 NTag + itemId 等宽可选中 -->
        <div class="mig-item-head">
          <n-tag
            :type="dictItem(MIGRATION_ITEM_FEASIBILITY, item.feasibility).tag"
            size="small"
            :bordered="false"
          >
            {{ dictItem(MIGRATION_ITEM_FEASIBILITY, item.feasibility).label }}
          </n-tag>
          <n-tag
            :type="dictItem(MIGRATION_ITEM_CATEGORY, item.category).tag"
            size="small"
            :bordered="false"
          >
            {{ dictItem(MIGRATION_ITEM_CATEGORY, item.category).label }}
          </n-tag>
          <span class="mig-item-id">{{ item.itemId }}</span>
        </div>

        <!-- 概要 -->
        <n-descriptions label-placement="left" :column="1" size="small" bordered class="mig-desc">
          <n-descriptions-item :label="t('摘要')">{{ item.summary || '—' }}</n-descriptions-item>
          <n-descriptions-item :label="t('来源路径')">
            <span class="mig-mono">{{ item.sourcePath ?? '—' }}</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t('版本')">{{ item.version ?? '—' }}</n-descriptions-item>
          <n-descriptions-item :label="t('建议迁移顺序')">{{ item.suggestedOrder }}</n-descriptions-item>
          <n-descriptions-item :label="t('已处理')">
            {{ item.processed ? t('是') : t('否') }}
          </n-descriptions-item>
          <n-descriptions-item v-if="item.category === 'database'" :label="t('凭据就绪')">
            {{ credentialOverviewText(item.credentialReady) }}
          </n-descriptions-item>
          <n-descriptions-item :label="t('风险')">{{ item.risk ?? '—' }}</n-descriptions-item>
          <n-descriptions-item :label="t('需人工/不可迁原因')">
            {{ item.reason ?? '—' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t('处理指引')">
            {{ item.guidance ?? '—' }}
          </n-descriptions-item>
        </n-descriptions>

        <!-- 类别详情（detail 按 kind 键值表；只渲染 detail 中存在的字段） -->
        <n-divider>{{ t('类别详情') }}</n-divider>
        <div v-if="rows.length === 0" class="mig-detail-empty">{{ t('暂无更多详情。') }}</div>
        <div v-else class="mig-detail-list">
          <div v-for="row in rows" :key="row.key" class="mig-detail-row">
            <div class="mig-detail-label">{{ row.label }}</div>
            <div class="mig-detail-value" :class="{ 'mig-mono': row.mono === true }">
              {{ row.value }}
              <div v-if="row.note !== undefined" class="mig-detail-note">{{ row.note }}</div>
            </div>
          </div>
        </div>
      </template>

      <template #footer>
        <div class="mig-drawer-footer">
          <span v-if="canManage" class="mig-footer-hint">
            {{ t('要迁移这一项，请在清单里勾选（可迁移且未处理）后点「开始迁移…」。') }}
          </span>
          <n-button size="small" @click="show = false">{{ t('关闭') }}</n-button>
        </div>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.mig-drawer-spin {
  padding: 48px 0;
}
.mig-drawer-alert {
  margin: 0 0 12px;
}
.mig-item-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 12px;
}
.mig-item-id {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  opacity: 0.75;
  user-select: all;
  word-break: break-all;
}
.mig-desc {
  margin-bottom: 8px;
}
.mig-mono {
  font-family: var(--dg-font-mono);
}
.mig-detail-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.mig-detail-row {
  display: flex;
  gap: 12px;
  font-size: 13px;
  padding: 4px 0;
  border-bottom: 1px solid var(--dg-line);
}
.mig-detail-label {
  width: 140px;
  flex: none;
  opacity: 0.75;
}
.mig-detail-value {
  flex: 1;
  word-break: break-all;
}
.mig-detail-note {
  font-size: 12px;
  opacity: 0.7;
  margin-top: 2px;
}
.mig-detail-empty {
  font-size: 13px;
  opacity: 0.75;
}
.mig-drawer-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.mig-footer-hint {
  font-size: 12px;
  opacity: 0.75;
}
</style>
