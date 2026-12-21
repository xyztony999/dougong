<script setup lang="ts">
/**
 * 角色新建 / 编辑弹窗（PageSpec account-auth v1.10 4.4 / 4.4a / 5.5）。
 * 字段：角色名称（去空白后 2~32 字符必填）、说明（≤128 可选）、权限集合（按模块分组勾选，
 * 至少 1 项；保留权限置灰不可选；勾选管理类权限自动包含并锁定同模块查看权限）。
 * 提交由页面编排（create → roleCreate / update → roleUpdate；AUTH_022/AUTH_012 字段级内联
 * 提示经 fieldErrors 回填，AUTH_023/AUTH_020 经 bannerError 呈现；弹窗保持打开）。
 */
import { computed, ref, watch } from 'vue'
import { t } from '@/i18n'
import {
  ROLE_DESC_MAX,
  ROLE_NAME_MAX,
  ROLE_NAME_MIN,
  impliedPermissionCodes,
  localizedText,
  normalizePermissions,
  permissionCategoryLabel,
  validRoleDescription,
  validRoleName
} from '@/types/auth'
import type {
  PermissionGroup,
  PermissionItem,
  RoleItem
} from '@/types/auth'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  mode: 'create' | 'edit'
  role: RoleItem | null
  groups: PermissionGroup[]
  items: PermissionItem[]
  submitting: boolean
  fieldErrors: { name: string | null; description: string | null; permissions: string | null }
  bannerError: string | null
}>()

const emit = defineEmits<{
  submit: [values: { name: string; description: string; permissions: string[] }]
}>()

const name = ref('')
const description = ref('')
const selected = ref<string[]>([])
const touchedName = ref(false)
const touchedDesc = ref(false)
const touchedPerms = ref(false)

const selectedSet = computed(() => new Set(selected.value))
/** 被已选管理类权限自动包含的权限码（自动勾上并锁定，取消勾选不生效） */
const impliedSet = computed(() => impliedPermissionCodes(selected.value, props.items))

const nameError = computed(() => {
  if (props.fieldErrors.name !== null) return props.fieldErrors.name
  if (!touchedName.value && name.value === '') return null
  if (!validRoleName(name.value)) {
    return t('角色名称为 {min}~{max} 个字符', { min: ROLE_NAME_MIN, max: ROLE_NAME_MAX })
  }
  return null
})
const descriptionError = computed(() => {
  if (props.fieldErrors.description !== null) return props.fieldErrors.description
  if (!validRoleDescription(description.value)) {
    return t('说明不能超过 {max} 个字符', { max: ROLE_DESC_MAX })
  }
  return null
})
const permissionsError = computed(() => {
  if (props.fieldErrors.permissions !== null) return props.fieldErrors.permissions
  if (touchedPerms.value && selected.value.length === 0) return t('请至少选择一个权限')
  return null
})

const canSave = computed(
  () =>
    !props.submitting &&
    validRoleName(name.value) &&
    validRoleDescription(description.value) &&
    selected.value.length > 0
)

const title = computed(() => (props.mode === 'edit' ? t('编辑角色') : t('新建角色')))

/** 分组渲染：按 groups 顺序过滤 items（目录序） */
const grouped = computed(() =>
  props.groups.map((g) => ({
    key: g.key,
    label: localizedText(g.name) || g.key,
    items: props.items.filter((it) => it.group === g.key)
  }))
)

function isChecked(item: PermissionItem): boolean {
  return selectedSet.value.has(item.code) || impliedSet.value.has(item.code)
}

function isLocked(item: PermissionItem): boolean {
  return impliedSet.value.has(item.code)
}

function onToggle(item: PermissionItem, checked: boolean): void {
  if (item.reserved) return
  touchedPerms.value = true
  if (checked) {
    selected.value = normalizePermissions([...selected.value, item.code], props.items)
    return
  }
  const without = selected.value.filter((c) => c !== item.code)
  // 由已选管理权限自动包含的查看权限保持勾选（联动规则）
  if (impliedPermissionCodes(without, props.items).has(item.code)) return
  selected.value = without
}

function resetFromProps(): void {
  if (props.mode === 'edit' && props.role !== null) {
    name.value = props.role.name
    description.value = props.role.description ?? ''
    selected.value = normalizePermissions(
      props.role.permissions.filter((c) => !props.items.find((it) => it.code === c)?.reserved),
      props.items
    )
  } else {
    name.value = ''
    description.value = ''
    selected.value = []
  }
  touchedName.value = false
  touchedDesc.value = false
  touchedPerms.value = false
}

watch(
  () => [show.value, props.mode, props.role?.id ?? null] as const,
  ([open]) => {
    if (open) resetFromProps()
  }
)

function onSubmit(): void {
  touchedName.value = true
  touchedDesc.value = true
  touchedPerms.value = true
  if (!canSave.value) return
  emit('submit', {
    name: name.value.trim(),
    description: description.value.trim(),
    permissions: normalizePermissions(selected.value, props.items)
  })
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="title"
    style="width: 720px"
    :mask-closable="false"
  >
    <n-alert v-if="bannerError !== null" type="warning" :closable="false" class="banner">
      {{ bannerError }}
    </n-alert>
    <div class="field">
      <div class="field-label">{{ t('角色名称') }}</div>
      <n-input
        v-model:value="name"
        :maxlength="ROLE_NAME_MAX"
        :placeholder="t('{min}~{max} 个字符，如运维人员', { min: ROLE_NAME_MIN, max: ROLE_NAME_MAX })"
        :status="nameError !== null ? 'error' : undefined"
        @blur="touchedName = true"
        @update:value="touchedName = true"
      />
      <div v-if="nameError !== null" class="field-error">{{ nameError }}</div>
    </div>
    <div class="field">
      <div class="field-label">
        {{ t('说明') }}<span class="optional">{{ t('（可选）') }}</span>
      </div>
      <n-input
        v-model:value="description"
        type="textarea"
        :rows="2"
        :maxlength="ROLE_DESC_MAX"
        :placeholder="t('这个角色用来做什么（最多 {max} 个字符）', { max: ROLE_DESC_MAX })"
        :status="descriptionError !== null ? 'error' : undefined"
        @blur="touchedDesc = true"
      />
      <div v-if="descriptionError !== null" class="field-error">{{ descriptionError }}</div>
    </div>

    <div class="perm-head">
      <div class="field-label">{{ t('权限集合') }}</div>
      <div class="hint">
        {{ t('管理类权限自动包含同模块的查看权限；权限保存后对该角色的在线用户下一次操作立即生效。') }}
      </div>
    </div>
    <div v-if="permissionsError !== null" class="field-error perm-error">{{ permissionsError }}</div>
    <div class="perm-scroll">
      <div v-for="g in grouped" :key="g.key" class="perm-group">
        <div class="perm-group-title">{{ g.label }}</div>
        <div class="perm-items">
          <div v-for="item in g.items" :key="item.code" class="perm-item">
            <n-tooltip
              :disabled="!item.reserved && !isLocked(item)"
              trigger="hover"
            >
              <template #trigger>
                <span class="perm-check">
                  <n-checkbox
                    :checked="isChecked(item)"
                    :disabled="item.reserved || isLocked(item)"
                    @update:checked="(v: boolean) => onToggle(item, v)"
                  >
                    <span class="perm-name">{{ localizedText(item.name) }}</span>
                  </n-checkbox>
                </span>
              </template>
              <span v-if="item.reserved">{{ t('该权限仅内置管理员可用') }}</span>
              <span v-else>{{ t('由所选管理权限自动包含') }}</span>
            </n-tooltip>
            <n-tag size="small" :bordered="false">{{ permissionCategoryLabel(item.category) }}</n-tag>
            <n-tag v-if="item.reserved" size="small" type="warning" :bordered="false">
              {{ t('仅管理员') }}
            </n-tag>
            <span class="perm-code mono">{{ item.code }}</span>
            <span class="perm-desc">{{ localizedText(item.description) }}</span>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="props.submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button
          type="primary"
          :loading="props.submitting"
          :disabled="!canSave"
          @click="onSubmit"
        >
          {{ t('保存') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.banner {
  margin-bottom: 12px;
  border-radius: 10px;
}
.field {
  margin-bottom: 14px;
}
.field-label {
  font-size: 12.5px;
  margin-bottom: 6px;
  color: var(--dg-text-2);
}
.optional {
  color: var(--dg-text-3);
}
.field-error {
  margin-top: 6px;
  font-size: 12px;
  color: var(--dg-stop);
}
.perm-head {
  margin: 4px 0 8px;
}
.hint {
  font-size: 12px;
  line-height: 1.5;
  color: var(--dg-text-3);
}
.perm-error {
  margin-bottom: 8px;
}
.perm-scroll {
  max-height: 380px;
  overflow: auto;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  padding: 10px 12px;
  background: var(--dg-surface-1);
}
.perm-group + .perm-group {
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid var(--dg-line);
}
.perm-group-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 6px;
}
.perm-items {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.perm-item {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  line-height: 1.5;
}
.perm-name {
  font-size: 12.5px;
}
.perm-code {
  font-size: 11.5px;
  color: var(--dg-text-3);
}
.perm-desc {
  font-size: 12px;
  color: var(--dg-text-3);
}
.mono {
  font-family: var(--dg-font-mono);
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
