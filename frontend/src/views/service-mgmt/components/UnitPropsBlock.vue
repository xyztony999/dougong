<script setup lang="ts">
/**
 * unit 属性区块（PageSpec 6.0，v1.0 既有内容不变）：从 Drawer 抽出的局部组件，
 * 供「属性」页签与 canViewLogs=false 的单区块形态共用同一份字段定义（v1.2）。
 * - 数据为打开时刻快照（不自动刷新）；区块内无任何变更类操作按钮（操作集中在列表操作列）；
 * - description/loadState null → 「—」；subState/enabledState 原值透传
 *   （D-04，enabledState 非两态灰字原值 ⚠️A14/D-05，Drawer 内只读展示不提供开关）；
 * - readonly 与 admin 全等（属性查看为只读能力，FL 附录A）。
 */
import { computed } from 'vue'
import { t } from '@/i18n'
import { SERVICE_ACTIVE_STATE, SERVICE_ENABLED_STATE, UNIT_TYPE, dictItem } from '@/types/enums'
import type { DictItem } from '@/types/enums'
import type { ServiceUnitDetail } from '@/types/service'

const props = defineProps<{ detail: ServiceUnitDetail }>()

const typeDict = computed<DictItem>(() => dictItem(UNIT_TYPE, props.detail.unitType))
const activeDict = computed<DictItem>(() =>
  dictItem(SERVICE_ACTIVE_STATE, props.detail.activeState)
)
/** 两态走 dict 颜色，非两态（static 等）灰字原值——⚠️A14/D-05 */
const enabledDict = computed<DictItem>(() =>
  dictItem(SERVICE_ENABLED_STATE, props.detail.enabledState)
)
const descriptionText = computed(() => props.detail.description ?? '—')
const loadStateText = computed(() => props.detail.loadState ?? '—')
</script>

<template>
  <n-descriptions :column="1" label-placement="left" bordered size="small">
    <n-descriptions-item :label="t('名称')">{{ detail.name }}</n-descriptions-item>
    <n-descriptions-item :label="t('类型')">
      <n-tag :type="typeDict.tag" size="small" :bordered="false">{{ typeDict.label }}</n-tag>
    </n-descriptions-item>
    <n-descriptions-item :label="t('运行状态')">
      <n-tag :type="activeDict.tag" size="small" :bordered="false">{{ activeDict.label }}</n-tag>
    </n-descriptions-item>
    <n-descriptions-item :label="t('状态细分')">{{ detail.subState }}</n-descriptions-item>
    <n-descriptions-item :label="t('开机自启')">
      <n-tag :type="enabledDict.tag" size="small" :bordered="false">{{ enabledDict.label }}</n-tag>
    </n-descriptions-item>
    <n-descriptions-item :label="t('描述')">{{ descriptionText }}</n-descriptions-item>
    <n-descriptions-item :label="t('加载状态')">{{ loadStateText }}</n-descriptions-item>
  </n-descriptions>
</template>
