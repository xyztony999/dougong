<script setup lang="ts">
/**
 * Card 9 访问频次（v1.5 新增，PageSpec panel-core admin 5.1；api D-P24/D-P25）：
 * 只读展示——全部接口上限 / 认证入口上限 / 可信代理列表 / 本次识别的来源地址，
 * 配置文件项页面不可修改（prd OUT-9），无任何写入口（两角色一致，readonly 无差异）。
 * 可信代理默认值（本机回环地址）如实展示；列表来自启动环境变量时标注
 * 「由启动环境变量指定」（v1.7/v3.2：改配置文件不生效）。
 */
import { computed } from 'vue'
import { t } from '@/i18n'
import { CONFIG_EFFECT_MODE, dictItem } from '@/types/enums'
import type { PanelConfigDetail } from '@/types/panel'
import { trustedProxyTags } from '@/types/panel'

const props = defineProps<{ detail: PanelConfigDetail }>()

const effectTag = computed(() => dictItem(CONFIG_EFFECT_MODE, props.detail.rateLimit.effectMode))
const LOOPBACK_TAG = '本机回环地址（默认）'
const proxyTags = computed(() =>
  trustedProxyTags(props.detail.rateLimit.trustedProxies).map((tag) =>
    tag === LOOPBACK_TAG ? t(LOOPBACK_TAG) : tag
  )
)
const fromEnv = computed(() => props.detail.rateLimit.trustedProxiesFromEnv === true)
</script>

<template>
  <n-card :title="t('访问频次')">
    <template #header-extra>
      <n-tag :type="effectTag.tag" size="small" :bordered="false">{{ effectTag.label }}</n-tag>
    </template>

    <n-descriptions label-placement="left" :column="1" bordered size="small" style="max-width: 640px">
      <n-descriptions-item :label="t('全部接口上限')">
        {{ t('{n} 次 / 分钟（每个来源地址）', { n: detail.rateLimit.globalPerMinute }) }}
      </n-descriptions-item>
      <n-descriptions-item :label="t('认证入口上限')">
        {{ t('{n} 次 / 分钟（每个来源地址；登录、passkey、恢复码登录）', { n: detail.rateLimit.authPerMinute }) }}
      </n-descriptions-item>
      <n-descriptions-item :label="t('可信代理')">
        <span v-if="proxyTags.length === 0">{{ t('未登记（不信任任何转发地址）') }}</span>
        <template v-else>
          <n-tag
            v-for="tag in proxyTags"
            :key="tag"
            size="small"
            :bordered="false"
            style="margin-right: 6px; margin-bottom: 2px"
          >
            {{ tag }}
          </n-tag>
        </template>
        <n-tooltip v-if="fromEnv" trigger="hover">
          <template #trigger>
            <n-tag size="small" type="info" :bordered="false" style="margin-left: 2px">
              {{ t('由启动环境变量指定') }}
            </n-tag>
          </template>
          {{ t('修改配置文件不生效，需调整环境变量后重启面板') }}
        </n-tooltip>
      </n-descriptions-item>
      <n-descriptions-item :label="t('本次识别的来源地址')">
        <n-code :code="detail.rateLimit.clientIp" />
      </n-descriptions-item>
    </n-descriptions>

  </n-card>
</template>

<style scoped>
.hint {
  margin: 4px 0 0;
  font-size: 12px;
  opacity: 0.65;
  max-width: 640px;
}
</style>
