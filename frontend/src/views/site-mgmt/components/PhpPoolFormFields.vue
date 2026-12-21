<script setup lang="ts">
/**
 * PHP-FPM pool 表单字段（新建 / 编辑 / 建站弹窗内嵌新建共用；PageSpec site-mgmt v1.7 4.5.2）。
 * 分组：① 归属（PHP 版本 / pool 名，编辑时只读）② 运行身份（user / group，默认 www-data）
 * ③ 进程管理（pm + 条件进程数 / pidle timeout / max_requests）④ 限额（四项）。
 * 表单内固定提示「保存后将重启 PHP {X.Y}-FPM 服务，该版本上正在处理的请求会中断」。
 */
import { computed } from 'vue'
import type { SelectOption } from 'naive-ui'
import { t } from '@/i18n'
import type { PhpPoolFormErrors, PhpPoolFormState } from '../phpPoolMeta'

const props = defineProps<{
  form: PhpPoolFormState
  errors: PhpPoolFormErrors
  /** true=新建（pool 名可编辑）；false=编辑（pool 名只读） */
  isCreate: boolean
  /** PHP 版本下拉选项（已装版本；默认版本带标注） */
  versionOptions: SelectOption[]
  /** 编辑时版本只读 / 建站内嵌时版本锁定只读 */
  versionLocked?: boolean
  disabled?: boolean
}>()

const pmOptions = computed(() => [
  { label: 'static', value: 'static' },
  { label: 'dynamic', value: 'dynamic' },
  { label: 'ondemand', value: 'ondemand' }
])

const versionText = computed(() => props.form.phpVersion || '…')
</script>

<template>
  <div class="pool-form">
    <n-alert type="info" :bordered="false" :closable="false" class="restart-hint">
      {{ t('保存后将重启 PHP {version}-FPM 服务，该版本上正在处理的请求会中断', { version: versionText }) }}
    </n-alert>

    <section class="group">
      <div class="group-title">{{ t('归属') }}</div>
      <div class="field-row">
        <div class="field">
          <label class="field-label">{{ t('PHP 版本') }}</label>
          <n-select
            v-model:value="form.phpVersion"
            :options="versionOptions"
            :disabled="disabled || versionLocked || !isCreate"
            :placeholder="t('选择已安装的 PHP 版本')"
          />
          <p v-if="errors.values" class="field-err">{{ errors.values }}</p>
        </div>
        <div class="field">
          <label class="field-label">{{ t('pool 名') }}</label>
          <n-input
            v-model:value="form.name"
            :disabled="disabled || !isCreate"
            placeholder="my-pool"
          />
          <p class="hint">{{ t('小写字母、数字、下划线或连字符，最长 32 个字符；www 为各版本默认 pool，不可占用') }}</p>
          <p v-if="errors.name" class="field-err">{{ errors.name }}</p>
        </div>
      </div>
    </section>

    <section class="group">
      <div class="group-title">{{ t('运行身份') }}</div>
      <div class="field-row">
        <div class="field">
          <label class="field-label">{{ t('运行用户') }}</label>
          <n-input v-model:value="form.user" :disabled="disabled" placeholder="www-data" />
          <p v-if="errors.user" class="field-err">{{ errors.user }}</p>
        </div>
        <div class="field">
          <label class="field-label">{{ t('运行组') }}</label>
          <n-input v-model:value="form.group" :disabled="disabled" placeholder="www-data" />
          <p v-if="errors.group" class="field-err">{{ errors.group }}</p>
        </div>
      </div>
    </section>

    <section class="group">
      <div class="group-title">{{ t('进程管理') }}</div>
      <div class="field-row">
        <div class="field">
          <label class="field-label">{{ t('进程管理模式') }}</label>
          <n-select v-model:value="form.pm" :options="pmOptions" :disabled="disabled" />
          <p v-if="errors.pm" class="field-err">{{ errors.pm }}</p>
        </div>
        <div v-if="form.pm === 'ondemand'" class="field">
          <label class="field-label">{{ t('空闲超时（如 10s）') }}</label>
          <n-input
            v-model:value="form.pmProcessIdleTimeout"
            placeholder="10s"
            :disabled="disabled"
          />
          <p v-if="errors.pmProcessIdleTimeout" class="field-err">{{ errors.pmProcessIdleTimeout }}</p>
        </div>
      </div>

      <div v-if="form.pm === 'static' || form.pm === 'dynamic'" class="field-row">
        <div class="field">
          <label class="field-label">pm.max_children</label>
          <n-input-number
            v-model:value="form.pmMaxChildren"
            :min="1"
            :max="10000"
            :show-button="false"
            :disabled="disabled"
            style="width: 100%"
          />
          <p v-if="errors.pmMaxChildren" class="field-err">{{ errors.pmMaxChildren }}</p>
        </div>
        <template v-if="form.pm === 'dynamic'">
          <div class="field">
            <label class="field-label">pm.start_servers</label>
            <n-input-number
              v-model:value="form.pmStartServers"
              :min="1"
              :max="10000"
              :show-button="false"
              :disabled="disabled"
              style="width: 100%"
            />
            <p v-if="errors.pmStartServers" class="field-err">{{ errors.pmStartServers }}</p>
          </div>
        </template>
      </div>

      <div v-if="form.pm === 'dynamic'" class="field-row">
        <div class="field">
          <label class="field-label">pm.min_spare_servers</label>
          <n-input-number
            v-model:value="form.pmMinSpare"
            :min="1"
            :max="10000"
            :show-button="false"
            :disabled="disabled"
            style="width: 100%"
          />
          <p v-if="errors.pmMinSpare" class="field-err">{{ errors.pmMinSpare }}</p>
        </div>
        <div class="field">
          <label class="field-label">pm.max_spare_servers</label>
          <n-input-number
            v-model:value="form.pmMaxSpare"
            :min="1"
            :max="10000"
            :show-button="false"
            :disabled="disabled"
            style="width: 100%"
          />
          <p v-if="errors.pmMaxSpare" class="field-err">{{ errors.pmMaxSpare }}</p>
        </div>
      </div>

      <div class="field">
        <label class="field-label">{{ t('最大请求数（可选）') }}</label>
        <n-input-number
          v-model:value="form.pmMaxRequests"
          :min="0"
          :show-button="false"
          :placeholder="t('不限')"
          :disabled="disabled"
          style="width: 200px"
        />
        <p v-if="errors.pmMaxRequests" class="field-err">{{ errors.pmMaxRequests }}</p>
      </div>
    </section>

    <section class="group">
      <div class="group-title">{{ t('限额') }}</div>
      <div class="field-row">
        <div class="field">
          <label class="field-label">upload_max_filesize</label>
          <n-input v-model:value="form.uploadMaxFilesize" :disabled="disabled" placeholder="64M" />
          <p v-if="errors.uploadMaxFilesize" class="field-err">{{ errors.uploadMaxFilesize }}</p>
        </div>
        <div class="field">
          <label class="field-label">post_max_size</label>
          <n-input v-model:value="form.postMaxSize" :disabled="disabled" placeholder="64M" />
          <p v-if="errors.postMaxSize" class="field-err">{{ errors.postMaxSize }}</p>
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label class="field-label">memory_limit</label>
          <n-input v-model:value="form.memoryLimit" :disabled="disabled" placeholder="256M" />
          <p v-if="errors.memoryLimit" class="field-err">{{ errors.memoryLimit }}</p>
        </div>
        <div class="field">
          <label class="field-label">max_execution_time</label>
          <n-input-number
            v-model:value="form.maxExecutionTime"
            :min="0"
            :max="86400"
            :show-button="false"
            :disabled="disabled"
            style="width: 100%"
          />
          <p v-if="errors.maxExecutionTime" class="field-err">{{ errors.maxExecutionTime }}</p>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.pool-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.restart-hint {
  border-radius: 8px;
}
.group {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
}
.group-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--dg-text-1);
}
.field-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}
.field-label {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--dg-text-1);
  font-family: var(--dg-font-mono);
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
</style>
