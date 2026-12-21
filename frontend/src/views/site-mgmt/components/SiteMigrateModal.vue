<script setup lang="ts">
/**
 * 迁移配置到已加载目录确认弹窗（PageSpec site-mgmt v1.8 4.1；api v3.6 D-36，admin）。
 * 入口：operList「更多 ▾ › 迁移到已加载目录」（仅 nginx 且 loaded=false 的行）。
 * 触发 → 弹窗 →「确认迁移」→ siteMigrateConfig({siteId}) → 成功 toast + warnings 常驻 + 刷新 siteList。
 * 无输入锁定（可逆：迁移前自动快照、校验失败移回原位）。
 * 错误分流：SITE_031 八 reason 弹窗内联；SITE_032 move_failed 保持打开 / rollback_failed 关闭并强提示；
 * SITE_003 共用回滚 diff 弹窗（标题「迁移未完成，配置已恢复原位」）；SITE_004 保留新位置 + 重载 nginx 按钮；
 * SITE_013 快照失败未做修改；SITE_002 站点已不存在关闭并刷新。
 */
import { ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { nginxReload, siteMigrateConfig } from '@/api/site'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useSitesStore } from '@/stores/site'
import type { SiteRollbackData } from '@/types/site'
import { fieldOfString, isSiteRollbackData } from '@/types/site'
import { siteActionError } from '../errors'
import {
  migrationFailedView,
  migrationRejectText,
  migrationWarningText
} from '../webServerMeta'
import RollbackDiffModal from './RollbackDiffModal.vue'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  siteId: string | null
  primaryDomain: string
  sourceFile: string
}>()

const emit = defineEmits<{
  /** 迁移成功 / SITE_004 后成功重载 / 站点已不存在：宿主刷新列表 */
  done: []
  /** file_shared 引导：去源码编辑拆分 */
  'go-source': [siteId: string]
  /** rollback_failed：关闭弹窗并常驻强提示（宿主以 NAlert error 呈现） */
  'fatal-error': [text: string]
}>()

const sitesStore = useSitesStore()
const message = useMessage()

const submitting = ref(false)
const rejectError = ref('')
const failError = ref('')
const reloadOutput = ref<string | null>(null)
const reloading = ref(false)
const rollback = ref<SiteRollbackData | null>(null)
const goSourceVisible = ref(false)

function resetState(): void {
  rejectError.value = ''
  failError.value = ''
  reloadOutput.value = null
  rollback.value = null
  goSourceVisible.value = false
}

watch(show, (open) => {
  if (open) resetState()
})

function clearErrors(): void {
  rejectError.value = ''
  failError.value = ''
  reloadOutput.value = null
}

async function onConfirm(): Promise<void> {
  const siteId = props.siteId
  if (siteId === null || siteId === '' || submitting.value) return
  clearErrors()
  submitting.value = true
  sitesStore.setMigratingSiteId(siteId)
  try {
    const data = await siteMigrateConfig(siteId)
    message.success(t('已迁移到 {dir}，配置已生效', { dir: data.targetDir }))
    if (data.oldSiteId !== data.newSiteId) {
      message.info(t('站点标识已更新，列表将按新标识管理'))
    }
    for (const w of data.warnings ?? []) {
      const text = migrationWarningText(w.kind, w.message)
      if (text !== null) {
        message.warning(text, { duration: 0, closable: true })
      }
    }
    show.value = false
    emit('done')
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('SITE_031')) {
        rejectError.value = migrationRejectText(e.data)
        goSourceVisible.value = fieldOfString(e.data, 'reason') === 'file_shared'
        return
      }
      if (e.is('SITE_032')) {
        const view = migrationFailedView(e.data)
        if (view.rollbackFailed) {
          show.value = false
          emit('fatal-error', view.text)
        } else {
          failError.value = view.text
        }
        return
      }
      if (e.is('SITE_003')) {
        if (isSiteRollbackData(e.data)) {
          rollback.value = e.data
          return
        }
      }
      if (e.is('SITE_004')) {
        // 配置文件已迁移到新位置，但 nginx 重载失败：保留新位置 + 提供重载入口
        reloadOutput.value = fieldOfString(e.data, 'output') ?? ''
        return
      }
      if (e.is('SITE_013')) {
        message.error(t('写前快照失败，本次写入未执行（配置未动）'))
        return
      }
      if (e.is('SITE_002')) {
        message.error(t('站点不存在（可能已被面板外改动），请刷新列表'))
        show.value = false
        emit('done')
        return
      }
      const info = siteActionError(e)
      if (info !== null) {
        if (info.output !== undefined) reloadOutput.value = info.output
        else rejectError.value = info.text
      }
    }
  } finally {
    submitting.value = false
    sitesStore.setMigratingSiteId(null)
  }
}

async function onReloadNginx(): Promise<void> {
  if (reloading.value) return
  reloading.value = true
  try {
    await nginxReload()
    message.success(t('nginx 已平滑重载'))
    show.value = false
    emit('done')
  } catch (e) {
    if (e instanceof ApiError && e.is('SITE_004')) {
      reloadOutput.value = fieldOfString(e.data, 'output') ?? ''
      return
    }
    const info = siteActionError(e)
    if (info !== null) message.error(info.text)
  } finally {
    reloading.value = false
  }
}

function goSource(): void {
  if (props.siteId === null) return
  show.value = false
  emit('go-source', props.siteId)
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    :title="t('迁移配置到已加载目录 · {domain}', { domain: primaryDomain })"
    style="width: 580px"
    :mask-closable="false"
    @update:show="(v: boolean) => { show = v }"
  >
    <div class="body">
      <n-alert type="warning" :show-icon="true">
        {{
          t(
            '该站点的配置文件当前所在目录没有被 nginx 加载，修改后不会生效。迁移会把配置文件 {file} 移到 nginx 实际加载的目录，随后校验配置并重载 nginx。迁移后这个站点的标识会变化（证书部署关系记录会自动同步）。',
            { file: sourceFile }
          )
        }}
      </n-alert>
      <div class="hint">
        {{
          t(
            '仅支持独占一个配置文件的站点；如果配置文件里还有其他站点、或目标位置已有同名文件，会提示原因并中止，不会改动任何内容。'
          )
        }}
      </div>

      <n-alert v-if="rejectError !== ''" type="error" :show-icon="true">
        {{ rejectError }}
        <div v-if="goSourceVisible" class="alert-action">
          <n-button size="tiny" type="primary" @click="goSource">
            {{ t('去源码编辑拆分') }}
          </n-button>
        </div>
      </n-alert>

      <n-alert v-if="failError !== ''" type="error" :show-icon="true">
        {{ failError }}
      </n-alert>

      <n-alert v-if="reloadOutput !== null" type="error" :show-icon="true">
        <div>{{ t('配置文件已迁移到新位置，但 nginx 重载失败') }}</div>
        <pre class="output">{{ reloadOutput !== '' ? reloadOutput : t('（无输出）') }}</pre>
        <n-button size="small" :loading="reloading" class="reload-btn" @click="onReloadNginx">
          {{ t('重载 nginx') }}
        </n-button>
      </n-alert>
    </div>
    <template #footer>
      <div class="footer">
        <n-button :disabled="submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="submitting" :disabled="submitting" @click="onConfirm">
          {{ t('确认迁移') }}
        </n-button>
      </div>
    </template>
    <rollback-diff-modal
      :data="rollback"
      :title="t('迁移未完成，配置已恢复原位')"
      @close="rollback = null"
    />
  </n-modal>
</template>

<style scoped>
.body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.hint {
  font-size: 12px;
  line-height: 1.7;
  opacity: 0.65;
}
.alert-action {
  margin-top: 8px;
}
.output {
  margin: 8px 0;
  padding: 8px 10px;
  border-radius: 4px;
  background-color: var(--dg-surface-2);
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.6;
  max-height: 200px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
.reload-btn {
  margin-top: 4px;
}
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
