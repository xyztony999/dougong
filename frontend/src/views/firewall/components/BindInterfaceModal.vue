<script setup lang="ts">
/**
 * 调整网卡所属区域 Modal（PageSpec 5.7，v1.1；仅 firewalld 能力面；宽 480px）。
 * 2 字段：interface（只读文本=发起调整的网卡名）/ zone（NSelect filterable 必选，选项=区域表
 * 全部区域名；默认值=该网卡当前所属区域，未指定时为默认区域；未选择时「调整」禁用）。
 * 提交由父页编排（FW_005 区域维度两段式 / FW_007/008 结果反馈在父页分流；changed=false 由父页
 * info 提示并关窗——目标状态已达成，未执行）；FW_014/015 经 serverError prop 回填 Modal 内错误。
 */
import { computed, ref, watch } from 'vue'
import type { SelectOption } from 'naive-ui'
import { t } from '@/i18n'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  /** 调整目标（网卡名 + 当前所属区域，null=跟随默认区域） */
  target: { name: string; zone: string | null }
  /** 区域下拉候选（zoneList 响应 items[].name） */
  zoneOptions: string[]
  /** 默认区域名（网卡未指定区域时的缺省值） */
  defaultZone: string
  /** 父页提交在途（「调整」按钮 loading，防重复提交） */
  submitting: boolean
  /** FW_014/015 Modal 内错误（null=无错误） */
  serverError: string | null
}>()

const emit = defineEmits<{
  submit: [zone: string]
}>()

const zone = ref<string | null>(null)

watch(show, (visible) => {
  if (!visible) return
  // 默认值=该网卡当前所属区域，未指定时为默认区域（PageSpec 5.7）；confirmDanger 不记忆
  zone.value = props.target.zone ?? (props.defaultZone !== '' ? props.defaultZone : null)
})

/** 区域下拉候选（zoneList 响应 items[].name，随父页区域清单刷新） */
const options = computed<SelectOption[]>(() =>
  props.zoneOptions.map((n) => ({ label: n, value: n }))
)

/** 未选择时「调整」禁用（PageSpec 5.7） */
const submitDisabled = computed(() => zone.value === null || zone.value === '')

function onSubmit(): void {
  const z = zone.value
  if (z === null || z === '') return
  emit('submit', z)
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('调整网卡所属区域')"
    style="width: 480px"
    :mask-closable="false"
  >
    <n-alert v-if="serverError !== null" type="error" :bordered="false" class="bind-error">
      {{ serverError }}
    </n-alert>
    <n-form label-placement="top">
      <n-form-item :label="t('网卡')">
        <span class="iface-name">{{ target.name }}</span>
      </n-form-item>
      <n-form-item :label="t('目标区域')">
        <n-select v-model:value="zone" :options="options" filterable :placeholder="t('请选择区域')" />
      </n-form-item>
    </n-form>
    <!-- 表单底部灰字说明（api D-18 双写口径的用户可知会项） -->
    <div class="hint">{{ t('调整后该网卡的连接按目标区域的规则处理，同时写入永久配置并立即生效。') }}</div>
    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="props.submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :disabled="submitDisabled" :loading="props.submitting" @click="onSubmit">
          {{ t('调整') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
.hint {
  font-size: 12px;
  opacity: 0.6;
}
.iface-name {
  font-family: var(--dg-font-mono);
  font-size: 13px;
}
.bind-error {
  margin-bottom: 12px;
}
</style>
