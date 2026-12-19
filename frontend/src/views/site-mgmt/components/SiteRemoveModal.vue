<script setup lang="ts">
/**
 * 站点终点动作弹窗（PageSpec 4.1 v1.4/v1.5：删除站点强确认 + 移出管理，双形态共用一个
 * 组件——operList「更多 ▾」与详情 Drawer 底部为同一弹窗的两个入口）。
 *
 * 通用流程（触发 → 弹窗 → 预检 → 确认 → 写接口）：入口只打开弹窗（不自带执行）；打开时
 * 调 siteRemovePreview（GET /sites/site/remove-preview，只读）渲染预检结论，确认按钮
 * 只在弹窗内、点击才发对应写请求（一次点击一个写请求）。
 *
 * - 删除形态（origin=panel）：两段警示 + NSwitch「同时把网站根目录移入回收站」（默认关，
 *   rootTrashable=false 或无 root 时禁用并显示服务端原因/兜底文案，预检不通过只禁开关
 *   不影响只删配置）+ NInput 输入主域名解锁；fileShared=true 不可删并列出其他站点引导
 *   拆分；SITE_004 → 弹窗保持、确认禁用、清空输入（重新输入才恢复）；SITE_016/017/018
 *   → 弹窗保持并刷新预检；成功后按 rootTrashed/warnings 呈现（移入回收站失败=删除成立，
 *   常驻提示不静默）。
 * - 移出管理形态（origin=existing）：NModal 说明 + 普通确认（可逆、不改文件，不做输入
 *   锁定）；unmanageBlocked=true 列出仍部署的面板证书并引导去证书页。
 */
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useDialog, useMessage } from 'naive-ui'
import { NSwitch } from 'naive-ui'
import { nginxReload, siteDelete, siteRemovePreview, siteUnmanage } from '@/api/site'
import { ApiError } from '@/api/http'
import type { SiteRemovePreviewData, SiteRollbackData } from '@/types/site'
import {
  SITE_ERROR_TEXT,
  fieldOfString,
  isSiteRollbackData,
  removeUnlocked,
  rootTrashFallbackText,
  siteDeleteWarningNotice
} from '@/types/site'
import { t } from '@/i18n'
import { siteActionError } from '../errors'
import RollbackDiffModal from './RollbackDiffModal.vue'

const props = defineProps<{
  /** 目标站点（null=关闭态）：siteId 取聚合组内首块（预检按同文件同域名全集聚合），primaryDomain 供解锁比对 */
  target: { siteId: string; primaryDomain: string } | null
}>()

const emit = defineEmits<{
  /** 动作成功（站点清单已变化，页面刷新投影） */
  done: []
  /** 去源码编辑拆分（fileShared 引导；组内首块 siteId） */
  'go-source': [siteId: string]
  /** 去证书页解除部署（unmanageBlocked 引导） */
  'go-certificates': []
}>()

const show = defineModel<boolean>('show', { default: false })

const router = useRouter()
const message = useMessage()
const dialog = useDialog()

const preview = ref<SiteRemovePreviewData | null>(null)
const previewLoading = ref(false)
/** 预检失败（网络等已由拦截器提示；此处提供重试入口） */
const previewFailed = ref(false)

/** 删除形态在途/输入 */
const trashRoot = ref(false)
const confirmInput = ref('')
const submitting = ref(false)
/** SITE_004：配置已删除但重载失败——弹窗保持，确认禁用（清空输入，重新输入才恢复） */
const reloadFailed = ref(false)
const reloadFailedOutput = ref('')
const reloading = ref(false)

const rollback = ref<SiteRollbackData | null>(null)

/** 当前动作形态：预检到达前未知（渲染 loading），到达后由服务端 origin 决定 */
const action = computed<'delete' | 'unmanage' | null>(() => preview.value?.action ?? null)

const primaryDomain = computed(() => preview.value?.serverNames[0] ?? props.target?.primaryDomain ?? '')

/** 删除解锁：输入与主域名一致（去首尾空白、不区分大小写）；SITE_004 后清空输入=自动禁用 */
const deleteUnlocked = computed(() =>
  action.value === 'delete' && !reloadFailed.value && removeUnlocked(confirmInput.value, primaryDomain.value)
)

/** 根目录开关禁用原因（服务端 message 优先；缺失按 reason 兜底） */
const rootTrashDisabledReason = computed(() => {
  const p = preview.value
  if (p === null || p.action !== 'delete') return ''
  if (p.root === null) return rootTrashFallbackText('no_root')
  if (!p.rootTrashable) return p.rootTrashableMessage ?? rootTrashFallbackText(p.rootTrashableReason)
  return ''
})

const goTrashDisabled = computed(() => {
  const p = preview.value
  return p !== null && p.action === 'delete' && (p.root === null || !p.rootTrashable)
})

async function loadPreview(): Promise<void> {
  const siteId = props.target?.siteId
  if (siteId === undefined || siteId === '') return
  previewLoading.value = true
  previewFailed.value = false
  try {
    const data = await siteRemovePreview(siteId)
    if (props.target?.siteId !== siteId) return // 迟到响应不写入已切换的目标
    preview.value = data
  } catch {
    previewFailed.value = true
  } finally {
    previewLoading.value = false
  }
}

function resetLocal(): void {
  preview.value = null
  previewFailed.value = false
  trashRoot.value = false
  confirmInput.value = ''
  submitting.value = false
  reloadFailed.value = false
  reloadFailedOutput.value = ''
  reloading.value = false
  rollback.value = null
}

watch(show, (open) => {
  if (open) {
    resetLocal()
    void loadPreview()
  }
})

function close(): void {
  show.value = false
}

/** ---- 删除（POST /sites/site/delete；一次点击一个写请求） ---- */

async function submitDelete(): Promise<void> {
  const p = preview.value
  const siteId = props.target?.siteId
  if (p === null || siteId === undefined || !deleteUnlocked.value || submitting.value) return
  submitting.value = true
  try {
    const data = await siteDelete({ siteId, trashRoot: trashRoot.value })
    close()
    emit('done')
    // 结果呈现（PageSpec 4.1）：toast + 常驻 warnings 提示（不静默）+ 回收站/文件管理引导
    let toast = t('站点已删除')
    if (data.releasedCerts.length > 0)
      toast += t('，已解除 {n} 张证书的部署关系', { n: data.releasedCerts.length })
    if (data.rootTrashed) {
      toast += t('，网站根目录已移入回收站')
      message.success(toast)
      dialog.success({
        title: t('网站根目录已移入回收站'),
        content: t(
          '可在文件管理的回收站中找到并还原（来源显示为「站点管理 · {domain}」）。若该目录不在文件管理的管理范围内，还原前需要先在那里调整管理范围。',
          { domain: primaryDomain.value }
        ),
        positiveText: t('前往文件管理的回收站'),
        onPositiveClick: () => {
          void router.push('/files/trash')
        }
      })
    } else {
      message.success(toast)
      for (const w of data.warnings) {
        const notice = siteDeleteWarningNotice(w.kind, w.message)
        if (notice !== null) message.warning(notice, { duration: 0, closable: true })
      }
      const trashFailed = data.warnings.some((w) => w.kind === 'root_trash_failed')
      if (trashFailed) {
        dialog.warning({
          title: t('网站根目录仍在原位置'),
          content: t('站点已删除，但网站根目录未能移入回收站。可到文件管理中手动处理该目录。'),
          positiveText: t('前往文件管理'),
          onPositiveClick: () => {
            void router.push('/files')
          }
        })
      }
    }
    message.info(t('删除前的配置文件备份在 {path}', { path: data.backupFile }), {
      duration: 8000,
      closable: true
    })
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('SITE_003')) {
      if (isSiteRollbackData(e.data)) {
        rollback.value = e.data
        return
      }
    }
    if (e.is('SITE_004')) {
      // 配置已删除且不回滚、根目录未处理：弹窗保持，确认禁用（清空输入），提供手动重载入口
      reloadFailed.value = true
      reloadFailedOutput.value = fieldOfString(e.data, 'output') ?? t('（无输出）')
      confirmInput.value = ''
      message.warning(t('配置文件已删除，但 nginx 重载失败：网站根目录未移入回收站，仍在原位置'), {
        duration: 0,
        closable: true
      })
      return
    }
    if (e.is('SITE_002')) {
      message.error(t('站点不存在（可能已被删除），请刷新列表'))
      close()
      emit('done')
      return
    }
    if (e.is('SITE_018')) {
      // 根目录未能移入回收站（配置未删除、站点仍在）：优先呈现服务端 data.message
      //（自然语言；data.reason 为内部 reason 码不直接呈现），弹窗保持并刷新预检
      message.error(fieldOfString(e.data, 'message') ?? SITE_ERROR_TEXT.SITE_018)
      void loadPreview()
      return
    }
    if (e.is('SITE_016') || e.is('SITE_017')) {
      // 站点仍在：弹窗保持并刷新预检（站点来源可能已变化，SiteSpec 第 1 节口径）
      const info = siteActionError(e)
      if (info !== null && info.output === undefined) message.error(info.text)
      void loadPreview()
      return
    }
    const info = siteActionError(e)
    if (info !== null) {
      if (info.output !== undefined) dialog.error({ title: info.text, content: info.output })
      else message.error(info.text)
    }
  } finally {
    submitting.value = false
  }
}

/** SITE_004 后手动重载 nginx（复用工具栏动作；成功后提示到文件管理处理目录） */
async function reloadNginx(): Promise<void> {
  reloading.value = true
  try {
    await nginxReload()
    reloadFailed.value = false
    message.success(t('nginx 已重载；网站根目录仍在原位置，可到文件管理中处理该目录'))
    emit('done')
  } catch (err) {
    if (err instanceof ApiError && err.is('SITE_004')) {
      reloadFailedOutput.value = fieldOfString(err.data, 'output') ?? reloadFailedOutput.value
      return
    }
    const info = siteActionError(err)
    if (info !== null && info.output === undefined) message.error(info.text)
  } finally {
    reloading.value = false
  }
}

/** ---- 移出管理（POST /sites/site/unmanage；可逆、不改文件、不 reload） ---- */

async function submitUnmanage(): Promise<void> {
  const siteId = props.target?.siteId
  if (siteId === undefined || preview.value === null || submitting.value) return
  submitting.value = true
  try {
    await siteUnmanage(siteId)
    close()
    emit('done')
    message.success(t('已移出管理，可随时在「已移出的站点」中恢复'))
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('SITE_002')) {
      message.error(t('站点不存在（可能已被删除），请刷新列表'))
      close()
      emit('done')
      return
    }
    if (e.is('SITE_016') || e.is('SITE_019')) {
      // 来源错配 / 证书守卫：弹窗保持并刷新预检（SITE_019 的证书清单经预检呈现）
      const info = siteActionError(e)
      if (info !== null && info.output === undefined) message.error(info.text)
      void loadPreview()
      return
    }
    const info = siteActionError(e)
    if (info !== null) message.error(info.text)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    :title="
      action === 'unmanage'
        ? t('移出管理 {domain}', { domain: primaryDomain })
        : t('删除站点 {domain}', { domain: primaryDomain })
    "
    style="width: 560px"
    :mask-closable="false"
    @update:show="(v: boolean) => { if (!v) show = false }"
  >
    <n-spin v-if="previewLoading && preview === null" class="preview-spin" size="small" />
    <div v-else-if="previewFailed" class="preview-failed">
      <n-alert type="warning" :show-icon="true">{{ t('获取预检信息失败，请重试。') }}</n-alert>
      <div class="actions-row">
        <n-button size="small" @click="loadPreview">{{ t('重试') }}</n-button>
      </div>
    </div>
    <template v-else-if="preview !== null && action === 'delete'">
      <!-- 警示一 -->
      <n-alert type="warning" :show-icon="true">
        {{ t('将删除配置文件') }}
        <span class="mono">{{ preview.sourceFile }}</span>
        {{
          t(
            '并重载 nginx，站点 {domain} 将立即无法访问。证书的部署关系会一并解除，证书本身保留。',
            { domain: primaryDomain }
          )
        }}
        <template v-if="preview.deployedCerts.length > 0">
          {{ t('（将解除 {n} 张面板证书的部署关系）', { n: preview.deployedCerts.length }) }}
        </template>
      </n-alert>

      <!-- 不可删除情形：配置文件内还有其他站点（预检即呈现，确认禁用） -->
      <template v-if="preview.fileShared">
        <n-alert type="error" :show-icon="true" class="section">
          {{
            t('该配置文件内还包含其他站点：{sites} ，不能整文件删除。', {
              sites: preview.otherSites.map((s) => s.serverNames.join(', ')).join(t('、'))
            })
          }}
        </n-alert>
        <div class="actions-row">
          <n-button size="small" type="warning" @click="emit('go-source', preview.siteId)">
            {{ t('去源码编辑拆分') }}
          </n-button>
        </div>
      </template>

      <template v-else>
        <!-- SITE_004 后置面板：配置已删、重载失败 -->
        <template v-if="reloadFailed">
          <n-alert type="error" :show-icon="true" class="section">
            {{ t('配置文件已删除，但 nginx 重载失败：网站根目录未移入回收站，仍在原位置。请先重载 nginx，再到文件管理中处理该目录。') }}
            <pre class="mono output">{{ reloadFailedOutput }}</pre>
          </n-alert>
          <div class="actions-row">
            <n-button size="small" type="primary" :loading="reloading" @click="reloadNginx">
              {{ t('重载 nginx') }}
            </n-button>
          </div>
        </template>

        <!-- 警示二：范围开关（默认关；预检不通过只禁用开关，仍可只删配置） -->
        <div v-if="!reloadFailed" class="root-section">
          <div class="root-switch">
            <n-switch v-model:value="trashRoot" size="small" :disabled="goTrashDisabled" />
            <span>
              {{ t('同时把网站根目录') }}
              <span class="mono">{{ preview.root ?? t('（无）') }}</span>
              {{ t('移入回收站') }}
            </span>
          </div>
          <div v-if="goTrashDisabled" class="root-reason">{{ rootTrashDisabledReason }}</div>
          <div v-else class="root-hint">
            {{ t('网站根目录（含全部内容）将移入文件管理的回收站，之后可在文件管理的回收站中还原； 若网站根目录不在文件管理的管理范围内，还原前需要先在那里调整管理范围。') }}
          </div>
        </div>
      </template>

      <!-- 操作锁定：输入主域名解锁（SITE_004 后清空输入=确认禁用直到重新输入） -->
      <n-form-item :label="t('确认操作')" class="confirm-row">
        <n-input
          v-model:value="confirmInput"
          :placeholder="t('输入 {domain} 以确认', { domain: primaryDomain })"
          @keydown.enter.prevent
        />
      </n-form-item>
    </template>

    <template v-else-if="preview !== null && action === 'unmanage'">
      <n-alert type="info" :show-icon="true">
        {{ t('移出后，这个站点不再出现在面板里，但它的配置文件、证书和运行状态都不会变化，nginx 也不会重新加载。你可以随时把它重新加回来。') }}
      </n-alert>
      <!-- 不可移出情形：仍部署着面板证书（预检即呈现，确认禁用） -->
      <template v-if="preview.unmanageBlocked">
        <n-alert type="warning" :show-icon="true" class="section">
          {{
            t(
              '该站点仍在使用面板签发的证书：{domains}。 移出后这些证书会失去引用保护，可能被误删导致站点 HTTPS 中断，请先解除部署。',
              {
                domains: preview.deployedCerts.map((c) => c.primaryDomain).join(t('、'))
              }
            )
          }}
        </n-alert>
        <div class="actions-row">
          <n-button size="small" type="warning" @click="emit('go-certificates')">{{ t('去证书页') }}</n-button>
        </div>
      </template>
      <div class="mono muted file-line">{{ preview.sourceFile }}</div>
    </template>

    <template #footer>
      <div class="footer">
        <n-button @click="close">{{ t('取消') }}</n-button>
        <n-button
          v-if="action === 'delete'"
          type="error"
          :loading="submitting"
          :disabled="!deleteUnlocked || preview?.fileShared === true || reloadFailed || submitting"
          @click="submitDelete"
        >
          {{ t('确认删除') }}
        </n-button>
        <n-button
          v-else-if="action === 'unmanage'"
          type="warning"
          :loading="submitting"
          :disabled="preview?.unmanageBlocked === true || submitting"
          @click="submitUnmanage"
        >
          {{ t('确认移出') }}
        </n-button>
        <n-button v-else :disabled="true">{{ t('确认') }}</n-button>
      </div>
    </template>

    <!-- SITE_003 回滚 diff 弹窗（删除未完成，配置已恢复到删除前；根目录未触动） -->
    <rollback-diff-modal
      :data="rollback"
      :title="t('删除未完成：nginx -t 校验未通过')"
      @close="rollback = null"
    />
  </n-modal>
</template>

<style scoped>
.preview-spin {
  display: block;
  padding: 32px 0;
}
.preview-failed {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.section {
  margin-top: 10px;
}
.root-section {
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: 4px;
  background-color: var(--dg-surface-2);
}
.root-switch {
  display: flex;
  align-items: center;
  gap: 10px;
}
.root-hint,
.root-reason {
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.7;
  opacity: 0.7;
}
.root-reason {
  opacity: 0.9;
}
.confirm-row {
  margin-top: 14px;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
.muted {
  opacity: 0.6;
}
.file-line {
  margin-top: 10px;
}
.output {
  margin: 8px 0 0;
  max-height: 120px;
  overflow: auto;
  white-space: pre-wrap;
}
.actions-row {
  margin-top: 10px;
  display: flex;
  justify-content: flex-end;
}
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
