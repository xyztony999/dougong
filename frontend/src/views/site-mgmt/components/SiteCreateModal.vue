<script setup lang="ts">
/**
 * 新建站点弹窗（PageSpec 4.1；siteCreate）。
 * 字段按 type 条件显隐（主字段 ≤4 + 高级选项折叠 ≤2）；三模板：
 * static=根目录必填 / php_fpm=pool 必填（候选实时读取 D-14，空清单禁用提交并如实提示）/
 * reverse_proxy=上游必填 + 高级选项（Host 头/WS 透传）。
 * SITE_007/006/008 前端预校验（n-form rules）；
 * SITE_005（v1.5 W-06）：data.unmanaged=true → 「这个站点之前被移出管理」+「查看已移出的
 * 站点」入口（不做自动重新纳入，弹窗保持供修改域名或取消）；false → 维持「同域名+端口
 * 站点已存在」+ existingSiteId 查看引导。
 * SITE_020 → 提示并关闭弹窗、刷新列表以更新加载提示条（v1.4）。
 * 成功 toast 在 coverage.fallback=true 时追加「配置已写入 {sourceDir}」核对提示（v1.4）。
 * SITE_003 → 共用回滚 diff 弹窗。
 */
import { computed, ref, watch } from 'vue'
import { useDialog, useMessage } from 'naive-ui'
import type { FormInst, FormRules, SelectOption } from 'naive-ui'
import { phpPoolsList, siteCreate } from '@/api/site'
import { ApiError } from '@/api/http'
import { useSitesStore } from '@/stores/site'
import { SITE_TYPE } from '@/types/enums'
import type { SiteType } from '@/types/enums'
import type { PhpPool, SiteRollbackData } from '@/types/site'
import { isSiteRollbackData, normalizeSiteDuplicateData } from '@/types/site'
import { t } from '@/i18n'
import { siteActionError } from '../errors'
import RollbackDiffModal from './RollbackDiffModal.vue'

const show = defineModel<boolean>('show', { default: false })

const emit = defineEmits<{
  /** 创建成功（页面刷新列表） */
  created: []
  /** SITE_005 查看已有站点引导 */
  'view-site': [siteId: string]
  /** SITE_005 unmanaged=true：查看已移出的站点（不自动重新纳入） */
  'view-unmanaged': []
  /** SITE_020：关闭弹窗并刷新列表（更新加载提示条） */
  'refresh-list': []
}>()

const message = useMessage()
const dialog = useDialog()
const sitesStore = useSitesStore()
const formRef = ref<FormInst | null>(null)
const saving = ref(false)
const rollback = ref<SiteRollbackData | null>(null)

interface CreateForm {
  type: SiteType
  serverNames: string[]
  listen: string
  root: string
  poolName: string | null
  upstream: string
  hostHeader: string
  websocket: boolean
}

const form = ref<CreateForm>({
  type: 'static',
  serverNames: [],
  listen: '80',
  root: '',
  poolName: null,
  upstream: '',
  hostHeader: '',
  websocket: false
})

const typeOptions = computed<SelectOption[]>(() =>
  (Object.keys(SITE_TYPE) as SiteType[]).map((v) => ({
    label: SITE_TYPE[v].label,
    value: v
  }))
)

/** ---- php-fpm pool 候选（D-14 每次请求实时读取：切到 php_fpm 即重拉，无缓存） ---- */
const pools = ref<PhpPool[]>([])
const poolsLoading = ref(false)

async function loadPools(): Promise<void> {
  poolsLoading.value = true
  try {
    const data = await phpPoolsList()
    pools.value = data.pools
  } catch {
    // 网络等错误已由拦截器提示；清单保持空（提交按钮禁用 + 如实提示）
  } finally {
    poolsLoading.value = false
  }
}

const poolOptions = computed<SelectOption[]>(() =>
  pools.value.map((p) => ({
    label: t('{name}（{socket}）', { name: p.name, socket: p.socket }),
    value: p.name
  }))
)

/** ---- 校验（SITE_006/007/008 前端预校验） ---- */

const DOMAIN_RE = /^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/
const UPSTREAM_RE = /^https?:\/\/[^\s/]+(?::\d{1,5})?(?:[/?#]\S*)?$/

function listenError(value: string): string | null {
  const parts = value.split(',').map((s) => s.trim()).filter((s) => s !== '')
  if (parts.length === 0) return t('请输入监听端口')
  for (const p of parts) {
    if (!/^\d+$/.test(p)) return t('端口须为数字（多值用逗号分隔）')
    const n = Number(p)
    if (n < 1 || n > 65535) return t('端口范围 1~65535（SITE_006）')
  }
  return null
}

const rules = computed<FormRules>(() => ({
  serverNames: [
    {
      validator: (_rule, value: string[]) =>
        value.length > 0 && value.every((d) => DOMAIN_RE.test(d)),
      message: t('至少 1 个合法域名（不允许空值、空格或通配符，SITE_007）'),
      trigger: ['blur', 'change']
    }
  ],
  listen: [
    {
      validator: (_rule, value: string) => listenError(value) === null,
      message: t('监听端口非法：逗号分隔，每项 1~65535（SITE_006）'),
      trigger: ['blur', 'input']
    }
  ],
  root:
    form.value.type === 'static'
      ? [{ required: true, message: t('静态站点须填写根目录'), trigger: ['blur', 'input'] }]
      : [],
  poolName:
    form.value.type === 'php_fpm'
      ? [{ required: true, message: t('PHP 站点须选择 php-fpm pool'), trigger: ['blur', 'change'] }]
      : [],
  upstream:
    form.value.type === 'reverse_proxy'
      ? [
          {
            validator: (_rule, value: string) => UPSTREAM_RE.test(value),
            message: t('上游地址须为 http(s)://host[:port] 形态（SITE_008）'),
            trigger: ['blur', 'input']
          }
        ]
      : []
}))

/** php_fpm 候选为空 → 禁用提交 + 如实提示（FR-15/D-14） */
const poolsEmptyBlocked = computed(() => form.value.type === 'php_fpm' && pools.value.length === 0)
const submitDisabled = computed(() => poolsEmptyBlocked.value || saving.value)

watch(
  () => form.value.type,
  (t) => {
    if (t === 'php_fpm') void loadPools()
  }
)

watch(show, (open) => {
  // 右上角关闭与「取消」都把 show 置 false；在这里清表单，两条路径一致。
  if (!open) {
    resetForm()
    return
  }
  if (form.value.type === 'php_fpm') void loadPools()
})

function resetForm(): void {
  form.value = {
    type: 'static',
    serverNames: [],
    listen: '80',
    root: '',
    poolName: null,
    upstream: '',
    hostHeader: '',
    websocket: false
  }
  pools.value = []
  formRef.value?.restoreValidation()
}

function onClose(v: boolean): void {
  // n-modal 受控：右上角关闭只发 update:show，不写 show 则弹窗保持打开。
  show.value = v
}

async function onSubmit(): Promise<void> {
  await formRef.value?.validate()
  saving.value = true
  try {
    const f = form.value
    const data = await siteCreate({
      type: f.type,
      serverNames: f.serverNames,
      listen: f.listen,
      root: f.type === 'static' ? f.root : undefined,
      poolName: f.type === 'php_fpm' ? (f.poolName ?? undefined) : undefined,
      upstream: f.type === 'reverse_proxy' ? f.upstream : undefined,
      hostHeader: f.type === 'reverse_proxy' && f.hostHeader !== '' ? f.hostHeader : undefined,
      websocket: f.type === 'reverse_proxy' ? f.websocket : undefined
    })
    let toast = t('站点已创建并生效')
    // v1.4：未能按加载结论择定目录（coverage.fallback=true）时追加落点核对提示
    if (sitesStore.coverage?.fallback === true && data.sourceDir !== undefined) {
      toast += t('；配置已写入 {dir}（未能确认该目录是否被 nginx 加载，请核对页面提示）', {
        dir: data.sourceDir
      })
    }
    message.success(toast, { duration: 8000, closable: true })
    show.value = false
    resetForm()
    emit('created')
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('SITE_005')) {
        const dup = normalizeSiteDuplicateData(e.data)
        if (dup.unmanaged) {
          // v1.5 W-06：命中「已移出管理」的站点——提示并提供入口，不自动重新纳入；
          // 建站弹窗保持打开供修改域名或取消
          dialog.warning({
            title: t('站点已存在'),
            content: t(
              '这个站点之前被移出管理，同域名+监听端口已被它占用。可在「已移出的站点」中查看；是否重新加入管理由你在那里确认。'
            ),
            positiveText: t('查看已移出的站点'),
            negativeText: t('留在本页修改'),
            onPositiveClick: () => {
              emit('view-unmanaged')
            }
          })
          return
        }
        dialog.error({
          title: t('站点已存在'),
          content: t('同域名+监听端口的站点已存在，可直接查看已有站点。'),
          positiveText: dup.existingSiteId !== null ? t('查看已有站点') : t('关闭'),
          negativeText: t('关闭'),
          onPositiveClick: () => {
            if (dup.existingSiteId !== null) {
              show.value = false
              emit('view-site', dup.existingSiteId)
            }
          }
        })
        return
      }
      if (e.is('SITE_020')) {
        // nginx 没有已加载且可写的站点目录：关闭弹窗、刷新列表以更新加载提示条
        message.error(t('nginx 没有加载任何可用于写入站点配置的目录，暂时无法新建站点'))
        show.value = false
        resetForm()
        emit('refresh-list')
        return
      }
      if (e.is('SITE_003')) {
        if (isSiteRollbackData(e.data)) {
          rollback.value = e.data
          return
        }
      }
      const info = siteActionError(e)
      if (info !== null) {
        if (info.output !== undefined) {
          dialog.error({ title: info.text, content: info.output })
        } else message.error(info.text)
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
    :title="t('新建站点')"
    style="width: 520px"
    :mask-closable="false"
    @update:show="onClose"
  >
    <n-form ref="formRef" :model="form" :rules="rules" label-placement="top">
      <n-form-item :label="t('站点类型')" path="type">
        <n-select v-model:value="form.type" :options="typeOptions" />
      </n-form-item>
      <n-form-item :label="t('域名（首个为主域名）')" path="serverNames">
        <n-dynamic-tags v-model:value="form.serverNames" />
      </n-form-item>
      <n-form-item :label="t('监听端口（多值逗号分隔）')" path="listen">
        <n-input v-model:value="form.listen" :placeholder="t('如 80 或 80,443 ssl')" @keydown.enter.prevent />
      </n-form-item>
      <n-form-item v-if="form.type === 'static'" :label="t('根目录')" path="root">
        <n-input v-model:value="form.root" placeholder="/var/www/example" @keydown.enter.prevent />
      </n-form-item>
      <n-form-item v-if="form.type === 'php_fpm'" label="PHP-FPM Pool" path="poolName">
        <n-select
          v-model:value="form.poolName"
          :options="poolOptions"
          :loading="poolsLoading"
          :placeholder="t('选择本机 pool（实时读取）')"
        />
      </n-form-item>
      <n-alert v-if="poolsEmptyBlocked" type="warning" :show-icon="true" class="pool-empty">
        {{ t('未检出 php-fpm pool。面板只使用已有 pool，不创建 pool。请先在本机配置 pool 后重试。') }}
      </n-alert>
      <template v-if="form.type === 'reverse_proxy'">
        <n-form-item :label="t('上游地址')" path="upstream">
          <n-input v-model:value="form.upstream" placeholder="http://127.0.0.1:8080" @keydown.enter.prevent />
        </n-form-item>
        <n-collapse class="advanced">
          <n-collapse-item :title="t('高级选项')" name="advanced">
            <n-form-item :label="t('Host 头（可空）')" path="hostHeader">
              <n-input v-model:value="form.hostHeader" :placeholder="t('默认沿用原 Host')" @keydown.enter.prevent />
            </n-form-item>
            <n-form-item :label="t('WebSocket 转发')" path="websocket">
              <n-switch v-model:value="form.websocket" />
            </n-form-item>
          </n-collapse-item>
        </n-collapse>
      </template>
    </n-form>
    <template #footer>
      <div class="footer">
        <n-button @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="saving" :disabled="submitDisabled" @click="onSubmit">
          {{ t('创建并生效') }}
        </n-button>
      </div>
    </template>
    <rollback-diff-modal :data="rollback" @close="rollback = null" />
  </n-modal>
</template>

<style scoped>
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
.pool-empty {
  margin-bottom: 12px;
}
.advanced {
  margin-bottom: 4px;
}
</style>
