<script setup lang="ts">
/**
 * 部署应用弹窗（admin only；/deploy v1.5 增量）：模板只读摘要 + 安装目录（默认
 * /opt/dougong-apps/<id>）+ 访问端口 + 域名 + HTTPS（域名空时禁用并保持关）+
 * 数据库实例（仅 requiresDatabase 模板显示；options 来自 /db/instance/list 过滤
 * mysql/mariadb，无可用实例给 /env 链接并禁用提交）+ 内存/CPU 上限（可选）。
 * 前端预校验失败不发请求；提交中 loading 且防重复；成功后 emit deployed 交父级
 * 关闭表单并打开部署结果弹窗（凭证只在结果里显示一次，本弹窗不展示密码）。
 */
import { computed, reactive, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { instanceList } from '@/api/database'
import { deployAppCreate } from '@/api/deploy'
import { t } from '@/i18n'
import type { DbInstanceItem } from '@/types/database'
import type { DeployAppCreateData, DeployAppCreateRequest, DeployTemplateItem } from '@/types/deploy'
import {
  DEPLOY_CPU_MAX,
  DEPLOY_CPU_MIN,
  DEPLOY_DEFAULT_DIR_PREFIX,
  DEPLOY_MEMORY_MAX,
  DEPLOY_MEMORY_MIN,
  dbInstanceOptionLabel,
  deployCategoryItem,
  deployErrorText,
  hasDeployFormErrors,
  isDeployableDbEngine,
  validateDeployForm,
  type DeployFormErrors
} from '../check'

const props = defineProps<{ template: DeployTemplateItem | null }>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{ deployed: [data: DeployAppCreateData] }>()
const message = useMessage()

interface FormState {
  directory: string
  hostPort: number | null
  domain: string
  https: boolean
  dbInstanceId: number | null
  memoryLimitMb: number | null
  cpuLimit: number | null
}

const form = reactive<FormState>({
  directory: '',
  hostPort: null,
  domain: '',
  https: false,
  dbInstanceId: null,
  memoryLimitMb: null,
  cpuLimit: null
})

const errors = ref<DeployFormErrors>({
  directory: null,
  hostPort: null,
  https: null,
  dbInstanceId: null
})
const submitting = ref(false)
const dbInstances = ref<DbInstanceItem[]>([])
const dbLoading = ref(false)
const dbError = ref<string | null>(null)
let dbRequestSeq = 0

const category = computed(() =>
  props.template === null ? null : deployCategoryItem(props.template.category)
)
const defaultDirectory = computed(() =>
  props.template === null ? DEPLOY_DEFAULT_DIR_PREFIX : `${DEPLOY_DEFAULT_DIR_PREFIX}/${props.template.id}`
)
const dbOptions = computed(() =>
  dbInstances.value.map((item) => ({ label: dbInstanceOptionLabel(item), value: item.id }))
)
const domainFilled = computed(() => form.domain.trim() !== '')
const requiresDatabase = computed(() => props.template?.requiresDatabase === true)
const dbUnavailable = computed(
  () =>
    requiresDatabase.value &&
    (dbLoading.value || dbError.value !== null || dbOptions.value.length === 0)
)
const submitDisabled = computed(
  () => submitting.value || props.template === null || dbUnavailable.value
)

async function loadDbInstances(): Promise<void> {
  const seq = ++dbRequestSeq
  dbLoading.value = true
  dbError.value = null
  try {
    const data = await instanceList()
    if (seq !== dbRequestSeq) return
    dbInstances.value = (data.items ?? []).filter((item) => isDeployableDbEngine(item.engine))
  } catch (e) {
    if (seq !== dbRequestSeq) return
    dbInstances.value = []
    dbError.value = deployErrorText(e)
  } finally {
    if (seq === dbRequestSeq) dbLoading.value = false
  }
}

function resetFor(tpl: DeployTemplateItem): void {
  dbRequestSeq += 1
  form.directory = `${DEPLOY_DEFAULT_DIR_PREFIX}/${tpl.id}`
  form.hostPort = tpl.defaultHostPort
  form.domain = ''
  form.https = false
  form.dbInstanceId = null
  form.memoryLimitMb = null
  form.cpuLimit = null
  errors.value = { directory: null, hostPort: null, https: null, dbInstanceId: null }
  dbInstances.value = []
  dbError.value = null
  dbLoading.value = false
  if (tpl.requiresDatabase) void loadDbInstances()
}

watch(
  () => [show.value, props.template] as const,
  ([open, tpl]) => {
    if (open && tpl !== null) resetFor(tpl)
  },
  { immediate: true }
)

// 域名清空时 HTTPS 自动回到关（开关同时禁用）
watch(
  () => form.domain,
  (value) => {
    if (value.trim() === '') form.https = false
  }
)

function cancel(): void {
  if (submitting.value) return
  show.value = false
}

async function submit(): Promise<void> {
  const tpl = props.template
  if (tpl === null || submitting.value || dbUnavailable.value) return
  const checked = validateDeployForm({
    requiresDatabase: tpl.requiresDatabase,
    directory: form.directory,
    hostPort: form.hostPort,
    domain: form.domain,
    https: form.https,
    dbInstanceId: form.dbInstanceId
  })
  errors.value = checked
  if (hasDeployFormErrors(checked)) return
  const hostPort = form.hostPort
  if (hostPort === null) return
  const domain = form.domain.trim()
  const payload: DeployAppCreateRequest = {
    templateId: tpl.id,
    directory: form.directory.trim(),
    hostPort,
    domain: domain === '' ? undefined : domain,
    https: form.https,
    dbInstanceId: tpl.requiresDatabase && form.dbInstanceId !== null ? form.dbInstanceId : undefined,
    memoryLimitMb: form.memoryLimitMb ?? undefined,
    cpuLimit: form.cpuLimit ?? undefined
  }
  submitting.value = true
  try {
    const data = await deployAppCreate(payload)
    emit('deployed', data)
  } catch (e) {
    message.error(deployErrorText(e))
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('部署 {name}', { name: template?.name ?? '' })"
    style="width: 640px"
    :mask-closable="false"
    :closable="!submitting"
    :close-on-esc="!submitting"
  >
    <div v-if="template" class="form-body">
      <div class="tpl-summary">
        <div class="tpl-title">
          <span class="tpl-name">{{ template.name }}</span>
          <n-tag v-if="category" :type="category.tag" size="small" :bordered="false">
            {{ category.label }}
          </n-tag>
          <n-tag v-if="template.requiresDatabase" type="warning" size="small" :bordered="false">
            {{ t('需要数据库') }}
          </n-tag>
        </div>
        <p class="tpl-summary-text">{{ t(template.summary) }}</p>
        <p class="tpl-desc">{{ t(template.description) }}</p>
        <div class="tpl-meta">
          <span>{{ t('镜像：{image}', { image: template.image }) }}</span>
          <span>{{ t('容器端口：{port}', { port: template.containerPort }) }}</span>
          <span>{{ t('默认访问端口：{port}', { port: template.defaultHostPort }) }}</span>
          <span>{{ template.requiresDatabase ? t('需要数据库') : t('不需要数据库') }}</span>
        </div>
      </div>

      <div class="field">
        <label class="field-label">{{ t('安装目录') }}</label>
        <n-input v-model:value="form.directory" :placeholder="defaultDirectory" />
        <p class="hint">
          {{ t('安装目录须为绝对路径，目录名作为项目名（小写字母、数字、连字符）；目录不存在会自动创建。') }}
        </p>
        <p v-if="errors.directory" class="field-err">{{ errors.directory }}</p>
      </div>

      <div class="field">
        <label class="field-label">{{ t('访问端口') }}</label>
        <n-input-number
          v-model:value="form.hostPort"
          :min="1"
          :max="65535"
          :show-button="false"
          style="width: 100%"
        />
        <p class="hint">{{ t('宿主机访问端口，1~65535。') }}</p>
        <p v-if="errors.hostPort" class="field-err">{{ errors.hostPort }}</p>
      </div>

      <div class="field">
        <label class="field-label">{{ t('域名（可选）') }}</label>
        <n-input v-model:value="form.domain" placeholder="blog.example.com" />
        <p class="hint">{{ t('填写后自动在网站管理创建反向代理站点，反代到本机端口。') }}</p>
      </div>

      <div class="field switch-row">
        <div class="switch-text">
          <div class="field-label">{{ t('HTTPS') }}</div>
          <p class="hint">
            {{ t('自动复用覆盖该域名的已有有效证书；没有可用证书会保持 HTTP 并提示到 SSL 证书页申请。') }}
          </p>
        </div>
        <n-switch v-model:value="form.https" :disabled="!domainFilled || submitting" />
      </div>
      <p v-if="errors.https" class="field-err field-err-block">{{ errors.https }}</p>

      <div v-if="requiresDatabase" class="field">
        <label class="field-label">{{ t('数据库实例') }}</label>
        <n-select
          v-model:value="form.dbInstanceId"
          :options="dbOptions"
          :loading="dbLoading"
          :placeholder="t('请选择数据库实例')"
          :disabled="submitting || dbLoading"
        />
        <p class="hint">
          {{ t('自动建库建用户并写入应用配置，随机密码只在结果里显示一次。') }}
        </p>
        <n-alert v-if="dbError" type="error" class="db-alert" :bordered="false">
          {{ dbError }}
          <n-button size="tiny" :loading="dbLoading" @click="loadDbInstances">{{ t('重试') }}</n-button>
        </n-alert>
        <n-alert v-else-if="!dbLoading && dbOptions.length === 0" type="warning" class="db-alert" :bordered="false">
          {{ t('没有可用的 MySQL / MariaDB 实例，请先到环境管理安装。') }}
          <router-link to="/env">{{ t('去环境管理安装') }}</router-link>
        </n-alert>
        <p v-if="errors.dbInstanceId" class="field-err">{{ errors.dbInstanceId }}</p>
      </div>

      <div class="field-row">
        <div class="field">
          <label class="field-label">{{ t('内存上限（MB）') }}</label>
          <n-input-number
            v-model:value="form.memoryLimitMb"
            :min="DEPLOY_MEMORY_MIN"
            :max="DEPLOY_MEMORY_MAX"
            :show-button="false"
            :placeholder="t('不限')"
            style="width: 100%"
          />
          <p class="hint">{{ t('可选，留空表示不限制。') }}</p>
        </div>
        <div class="field">
          <label class="field-label">{{ t('CPU 上限') }}</label>
          <n-input-number
            v-model:value="form.cpuLimit"
            :min="DEPLOY_CPU_MIN"
            :max="DEPLOY_CPU_MAX"
            :step="0.1"
            :show-button="false"
            :placeholder="t('不限')"
            style="width: 100%"
          />
          <p class="hint">{{ t('可选，0.1~64，留空表示不限制。') }}</p>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="submitting" @click="cancel">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="submitting" :disabled="submitDisabled" @click="submit">
          {{ t('部署') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.form-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.tpl-summary {
  padding: 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-2);
}
.tpl-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.tpl-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--dg-text-1);
}
.tpl-summary-text {
  margin: 8px 0 0;
  font-size: 13px;
  font-weight: 500;
  color: var(--dg-text-1);
}
.tpl-desc {
  margin: 4px 0 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--dg-text-2);
}
.tpl-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-top: 8px;
  font-size: 12px;
  color: var(--dg-text-3);
  word-break: break-all;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.field-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}
.field-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--dg-text-1);
}
.switch-row {
  flex-direction: row;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
.switch-text {
  flex: 1;
  min-width: 0;
}
.hint {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--dg-text-3);
}
.field-err {
  margin: 0;
  font-size: 12px;
  color: var(--dg-stop);
}
.field-err-block {
  margin-top: -8px;
}
.db-alert {
  margin-top: 2px;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
