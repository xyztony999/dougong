<script setup lang="ts">
/**
 * 备份任务详情只读抽屉（readonly PageSpec 第 6 节 v1.1，backupJobDetail）：
 * 完整链路「触发（任务表操作列「详情」）→ 抽屉 → backupJobDetail → 只读呈现」。
 * NDescriptions/NTag 只读呈现：基本信息（名称/启用状态/保留份数/调度+下次执行/
 * 最近一次执行）/ 备份源明细（类型 Tag+引擎显示名+引用）/ 目标（类型+配置）/
 * 其他（创建/更新时间）。抽屉不渲染任何操作按钮——仅右上角关闭（负空间：
 * 无保存、无启用开关、无立即备份/编辑/删除；ADR-018 启停与变更为 admin 专属）。
 * CB_004（任务已被删除）→ warning + 关闭抽屉 + 重拉清单（store.backupDetailError 通道）。
 * 实例显示名跨域不可得——引用以「实例 #id」如实呈现不虚构（D-12 同判）。
 */
import { computed, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { t } from '@/i18n'
import { useCronStore } from '@/stores/cron'
import { BACKUP_RUN_STATUS, BACKUP_TARGET_TYPE, dictItem } from '@/types/enums'
import type { DictItem } from '@/types/enums'
import { detailSourceRefText, engineDisplayLabel } from '@/utils/cronback'
import { formatDateTime, formatRelative } from '@/utils/format'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  /** 目标任务 id（null=未选定，抽屉不拉取） */
  jobId: number | null
}>()

const store = useCronStore()
const message = useMessage()

const detail = computed(() => store.backupJobDetail)

const targetTypeDict = computed<DictItem | null>(() =>
  detail.value === null ? null : dictItem(BACKUP_TARGET_TYPE, detail.value.targetType)
)
const lastRunDict = computed<DictItem | null>(() =>
  detail.value?.lastRun === null || detail.value === null
    ? null
    : dictItem(BACKUP_RUN_STATUS, detail.value.lastRun.status)
)

/** 目标配置呈现。对象存储只显示地址和桶，不显示密钥。 */
const targetText = computed<string | null>(() => {
  const d = detail.value
  if (d === null) return null
  const c = d.targetConfig
  if (d.targetType === 's3' && 'bucket' in c) {
    const secret = c.secretSet ? t('密钥已保存') : t('未保存密钥')
    return t('{bucket} @ {endpoint}（{region}，{secret}）', {
      bucket: c.bucket,
      endpoint: c.endpoint,
      region: c.region,
      secret
    })
  }
  if (d.targetType === 'rsync' && 'host' in c) return `${c.user}@${c.host}:${c.port}/${c.path}`
  if ('path' in c) return c.path
  return null
})

/** 打开即拉取（抽屉 loading 态防闪烁；重复打开同一/其他任务均重拉——实况投影口径） */
watch(show, (v) => {
  if (!v) {
    store.clearBackupDetail()
    return
  }
  if (props.jobId !== null) void store.loadBackupJobDetail(props.jobId)
})

/** CB_004 文案提示（store 已重拉清单；关闭抽屉由本组件承担——monitoring/runDrawer 先例） */
watch(
  () => store.backupDetailError,
  (text) => {
    if (text !== null) {
      message.warning(text)
      store.clearBackupDetailError()
      show.value = false
    }
  }
)
</script>

<template>
  <n-drawer v-model:show="show" :width="640" placement="right">
    <n-drawer-content :title="t('备份任务详情')" closable>
      <template v-if="detail !== null">
        <!-- 基本信息（readonly PageSpec 第 6 节区块 1） -->
        <n-descriptions label-placement="left" :column="1" size="small" bordered class="desc">
          <n-descriptions-item :label="t('名称')">{{ detail.name }}</n-descriptions-item>
          <n-descriptions-item :label="t('启用状态')">
            <n-tag :type="detail.enabled ? 'success' : 'default'" size="small" :bordered="false">
              {{ detail.enabled ? t('已启用') : t('已停用') }}
            </n-tag>
          </n-descriptions-item>
          <n-descriptions-item :label="t('保留份数')">{{ t('{count} 份', { count: detail.retentionCount }) }}</n-descriptions-item>
          <n-descriptions-item :label="t('调度表达式')">
            <span class="mono">{{ detail.scheduleCron }}</span>
            <span v-if="detail.enabled && detail.nextFireAt !== null" class="meta">
              {{ t('下次执行：{time}', { time: formatDateTime(detail.nextFireAt) }) }}
            </span>
            <span v-else-if="!detail.enabled" class="meta">{{ t('已停用，不调度') }}</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t('最近一次执行')">
            <template v-if="detail.lastRun !== null && lastRunDict !== null">
              <n-tag :type="lastRunDict.tag" size="small" :bordered="false">
                {{ lastRunDict.label }}
              </n-tag>
              <span class="meta">{{ formatRelative(detail.lastRun.finishedAt) }}</span>
            </template>
            <span v-else class="meta">{{ t('从未执行') }}</span>
          </n-descriptions-item>
        </n-descriptions>

        <!-- 备份源明细（区块 2：类型 Tag + 引擎显示名 + 引用；MongoDB 整实例「·全部库」） -->
        <div class="block-title">{{ t('备份源明细') }}</div>
        <div v-for="(s, i) in detail.sourceItems" :key="i" class="info-row">
          <n-tag size="small" :bordered="false" :type="s.type === 'site_dir' ? 'success' : 'info'">
            {{ s.type === 'site_dir' ? t('站点目录') : t('数据库') }}
          </n-tag>
          <template v-if="s.type === 'database'">
            <span v-if="engineDisplayLabel(s.engine) !== null" class="meta">
              {{ engineDisplayLabel(s.engine) }}
            </span>
            <span v-else class="meta">{{ t('实例已移除') }}</span>
          </template>
          <span class="mono">{{ detailSourceRefText(s) }}</span>
        </div>

        <!-- 目标（区块 3：类型 Tag + 配置；rsync 形态不含任何登录信息） -->
        <div class="block-title">{{ t('目标') }}</div>
        <div class="info-row">
          <n-tag
            v-if="targetTypeDict !== null"
            :type="targetTypeDict.tag"
            size="small"
            :bordered="false"
          >
            {{ targetTypeDict.label }}
          </n-tag>
          <span class="mono">{{ targetText ?? '—' }}</span>
        </div>

        <!-- 其他（区块 4：创建/更新时间） -->
        <div class="block-title">{{ t('其他') }}</div>
        <n-descriptions label-placement="left" :column="1" size="small" class="desc">
          <n-descriptions-item :label="t('创建时间')">{{ formatDateTime(detail.createdAt) }}</n-descriptions-item>
          <n-descriptions-item :label="t('更新时间')">{{ formatDateTime(detail.updatedAt) }}</n-descriptions-item>
        </n-descriptions>
      </template>
      <div v-else class="loading-block">
        <n-spin size="small" />
        <span class="meta">{{ t('加载任务详情…') }}</span>
      </div>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.desc {
  margin-bottom: 12px;
}
.block-title {
  font-size: 13px;
  font-weight: 600;
  margin: 12px 0 6px;
}
.info-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 2px 0;
  flex-wrap: wrap;
}
.meta {
  font-size: 12px;
  opacity: 0.6;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
.loading-block {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 0;
}
</style>
