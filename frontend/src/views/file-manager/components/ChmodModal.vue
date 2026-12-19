<script setup lang="ts">
/**
 * 权限 Dialog（PageSpec 4.4.4，entryChmod；v1.2 增「应用到目录内全部内容」递归选项，api D-17）。
 * 3×3 NCheckbox（所有者/组/其他 × 读/写/执行；预勾选自 mode 八进制解析）；
 * 八进制合成值随勾选联动只读展示（合成 ∈ 0~0777，FILE_015 兜底）；
 * 「应用到目录内全部内容」仅目录行渲染、每次打开重置默认不勾选；勾选后「保存」不提交，
 * 先弹 NModal 强确认（影响范围 + 无法一键撤销），仅「确认执行」发起 1 个 entryChmod recursive:true，
 * 「取消」回权限弹窗；未勾选行为与 v1.1 一致（仅作用目标自身）。
 * 全成功 message.success；部分失败（failedCount>0，code 仍 0）warning 汇总 + @partial 上抛页面级
 * NAlert 明细；递归全成功附「已应用到目录内全部内容：N 项」；行 mode 直更（不整表重拉，刷新纪律）。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { entryChmod } from '@/api/file'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import type { ChmodFailureItem, EntryChmodData, FileEntry } from '@/types/file'
import { chmodRecursiveLimitText, chmodResultSummary, scopeReason } from '@/types/file'
import { fileActionError } from '../errors'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  entry: FileEntry | null
}>()

const emit = defineEmits<{
  /** 成功（页面以响应 mode 直更该行） */
  done: [path: string, mode: string]
  /** 部分失败汇总（页面级 NAlert 呈现明细，至多 20 条） */
  partial: [appliedCount: number, skippedCount: number, failedCount: number, failures: ChmodFailureItem[]]
}>()

const message = useMessage()
const saving = ref(false)

/** 勾选矩阵 [owner, group, other] × [read, write, exec] */
type TriState = [boolean, boolean, boolean]
type Matrix = [TriState, TriState, TriState]
const matrix = ref<Matrix>([
  [false, false, false],
  [false, false, false],
  [false, false, false]
])

/** 「应用到目录内全部内容」（v1.2 recursive；仅目录渲染、每次打开重置为不勾选——默认关） */
const recursive = ref(false)

/** 勾选后的说明文字（PageSpec 4.4.4 字段行） */
const recursiveHint = computed(() => {
  if (!recursive.value || props.entry === null) return ''
  return t('将把权限 {mode} 同时应用到该目录内的全部文件和子目录（目录内的符号链接不改动）', {
    mode: octalText.value
  })
})

/** 递归强确认弹窗（勾选后「保存」先弹；仅「确认执行」发起请求） */
const confirmShow = ref(false)

const ROW_LABELS = computed(() => [t('所有者'), t('组'), t('其他')])
const COL_LABELS = computed(() => [t('读'), t('写'), t('执行')])

/** mode 八进制（如 `0644`）→ 勾选矩阵（取末三位数字逐位拆 rwx） */
function parseMode(mode: string): Matrix {
  const digits = mode.slice(-3).padStart(3, '0')
  const toTri = (ch: string): TriState => {
    const d = Number.parseInt(ch, 8)
    return [(d & 4) !== 0, (d & 2) !== 0, (d & 1) !== 0]
  }
  return [toTri(digits[0] ?? '0'), toTri(digits[1] ?? '0'), toTri(digits[2] ?? '0')]
}

/** 勾选矩阵 → 八进制字符串（`0` + 三位） */
const octalText = computed<string>(() => {
  const digits = matrix.value.map((tri) => String((tri[0] ? 4 : 0) + (tri[1] ? 2 : 0) + (tri[2] ? 1 : 0)))
  return `0${digits.join('')}`
})

watch(show, (v) => {
  if (v && props.entry !== null) {
    matrix.value = parseMode(props.entry.mode)
    recursive.value = false // 每次打开重置（默认关，PageSpec 4.4.4）
    confirmShow.value = false
  }
})

/** 「保存」：未勾选递归直接提交；勾选了先弹强确认（确认框自身不带执行） */
function onSubmit(): void {
  if (props.entry === null) return
  if (recursive.value) {
    confirmShow.value = true
    return
  }
  void submit(false)
}

/** 强确认「确认执行」：关闭两弹窗并提交 recursive:true */
function onConfirmRecursive(): void {
  confirmShow.value = false
  void submit(true)
}

async function submit(recursiveFlag: boolean): Promise<void> {
  if (props.entry === null) return
  saving.value = true
  try {
    const data: EntryChmodData = await entryChmod(props.entry.path, octalText.value, recursiveFlag)
    message.success(chmodResultSummary(data))
    if (data.failedCount > 0) {
      // 部分失败（200+code=0，api D-17 ⑤）：warning 已在汇总文案，明细经页面级 NAlert 呈现
      emit('partial', data.appliedCount, data.skippedCount, data.failedCount, data.failures ?? [])
    }
    show.value = false
    emit('done', data.path, data.mode)
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('FILE_011')) {
        // 递归清点超上限（零修改）：data.reason 优先，兜底固定文案（PageSpec 4.4.4/第 1 节）
        const reason = scopeReason(e.data)
        message.error(reason !== null ? reason : chmodRecursiveLimitText())
        return
      }
      const info = fileActionError(e)
      if (info !== null) {
        if (info.level === 'warning') message.warning(info.text)
        else message.error(info.text)
      }
    }
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    :title="t('权限')"
    style="width: 460px"
    :mask-closable="false"
    @update:show="(v: boolean) => (show = v)"
  >
    <div class="grid-head">
      <span />
      <span v-for="col in COL_LABELS" :key="col" class="col-label">{{ col }}</span>
    </div>
    <div v-for="(row, ri) in matrix" :key="ri" class="grid-row">
      <span class="row-label">{{ ROW_LABELS[ri] }}</span>
      <n-checkbox v-for="ci in 3" :key="ci" v-model:checked="row[ci - 1]" />
    </div>
    <div class="octal">{{ t('八进制值：') }}<code>{{ octalText }}</code></div>
    <!-- v1.2 递归选项：仅目录渲染（文件行不出现；每次打开重置默认不勾选） -->
    <div v-if="entry !== null && entry.entryType === 'directory'" class="recursive">
      <n-checkbox v-model:checked="recursive">{{ t('应用到目录内全部内容') }}</n-checkbox>
      <div v-if="recursiveHint !== ''" class="recursive-hint">{{ recursiveHint }}</div>
    </div>
    <template #footer>
      <div class="footer">
        <n-button @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="saving" @click="onSubmit">{{ t('保存') }}</n-button>
      </div>
    </template>
  </n-modal>

  <!-- 递归强确认（PageSpec 4.4.4：影响范围 + 无法一键撤销；仅「确认执行」发起请求） -->
  <n-modal
    :show="confirmShow"
    preset="dialog"
    type="warning"
    :title="t('应用到目录内全部内容')"
    :positive-text="t('确认执行')"
    :negative-text="t('取消')"
    :loading="saving"
    @positive-click="onConfirmRecursive"
    @negative-click="confirmShow = false"
    @update:show="(v: boolean) => (confirmShow = v)"
  >
    <div class="confirm-body">
      {{ t('将把权限 {mode} 应用到 {path} 及其内部的全部文件和子目录。此操作会影响目录下的所有内容，且无法一键撤销。确认继续？', { mode: octalText, path: entry?.path ?? '' }) }}
    </div>
  </n-modal>
</template>

<style scoped>
.grid-head,
.grid-row {
  display: grid;
  grid-template-columns: 72px repeat(3, 1fr);
  align-items: center;
  padding: 6px 0;
}
.col-label {
  font-size: 12px;
  opacity: 0.65;
  text-align: center;
}
.row-label {
  font-size: 13px;
}
.octal {
  margin-top: 12px;
  font-size: 13px;
}
.recursive {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--dg-line);
}
.recursive-hint {
  margin-top: 6px;
  font-size: 12px;
  opacity: 0.7;
}
.confirm-body {
  font-size: 13px;
  line-height: 1.6;
}
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
