/**
 * v0.8.1 B3 file-manager 前端（PageSpec file-manager v1.4；api-file-manager.md v1.3）：
 * ① api 层：14 个新增 Action 路径 / 方法 / 参数（search/resolve、version 5、quota 7）
 * ② 类型与纯函数：搜索规范化、路径跳转校验、版本设置校验/文案、配额校验/展示/原因映射、FILE_018~020
 * ③ 列表页：路径输入跳转 / 目录内搜索与结果视图（截断如实提示）/ 行操作「版本」/ 工具条「版本设置」
 * ④ 编辑页：版本历史入口、保存版本留存反馈（versionRecorded）、恢复后重载内容
 * ⑤ 版本历史 Drawer / 预览 Modal / 版本设置 Dialog：retention、预览 binary、恢复确认与错误映射
 * ⑥ 磁盘配额页：说明条 / 总览 / 占用速查 / 配额表 / 告警记录区 / readonly 负空间
 * ⑦ 配额新建编辑 Dialog：路径校验 / 统计预览 / 容量与阈值 / FILE_020 / AUTH_012
 * ⑧ 文案 i18n 与源码卫生
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import apiSource from '@/api/file.ts?raw'
import typesSource from '@/types/file.ts?raw'
import storeSource from '@/stores/file.ts?raw'
import indexSource from '../index.vue?raw'
import editSource from '../edit/index.vue?raw'
import drawerSource from '../components/VersionHistoryDrawer.vue?raw'
import previewSource from '../components/VersionPreviewModal.vue?raw'
import settingSource from '../components/VersionSettingModal.vue?raw'
import quotaPageSource from '../quota/index.vue?raw'
import quotaFormSource from '../components/QuotaFormModal.vue?raw'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import {
  entryResolve,
  entrySearch,
  quotaAlertList,
  quotaCreate,
  quotaDelete,
  quotaList,
  quotaRefresh,
  quotaUpdate,
  quotaUsage,
  versionContent,
  versionList,
  versionRestore,
  versionSettingGet,
  versionSettingSave
} from '@/api/file'
import {
  FILE_ERROR_TEXT,
  formatCapacity,
  normalizeSearchQuery,
  parentDirOf,
  quotaStatusText,
  quotaUnavailableReason,
  quotaUsageText,
  resolvePathInputError,
  validateQuotaForm,
  validateVersionSetting,
  versionRestoredText,
  versionSettingSavedText
} from '@/types/file'

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

const quotaSource = quotaPageSource
const indexTemplate = templateOf(indexSource)
const drawerTemplate = templateOf(drawerSource)
const previewTemplate = templateOf(previewSource)
const quotaTemplate = templateOf(quotaPageSource)
const quotaFormTemplate = templateOf(quotaFormSource)

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('① api 层（v1.3 新增 14 接口）', () => {
  it('搜索 / 跳转 / 版本 / 配额函数路径与方法齐备', () => {
    expect(apiSource).toContain("'/files/entry/search'")
    expect(apiSource).toContain("'/files/entry/resolve'")
    expect(apiSource).toContain("'/files/version/list'")
    expect(apiSource).toContain("'/files/version/content'")
    expect(apiSource).toContain("'/files/version/restore'")
    expect(apiSource).toContain("'/files/version/setting'")
    expect(apiSource).toContain("'/files/version/setting-save'")
    expect(apiSource).toContain("'/files/quota/list'")
    expect(apiSource).toContain("'/files/quota/usage'")
    expect(apiSource).toContain("'/files/quota/alert-list'")
    expect(apiSource).toContain("'/files/quota/create'")
    expect(apiSource).toContain("'/files/quota/update'")
    expect(apiSource).toContain("'/files/quota/delete'")
    expect(apiSource).toContain("'/files/quota/refresh'")
  })

  it('运行时：query/body 形状正确（写接口 POST，读接口 GET）', async () => {
    const calls: Array<{ url: string; method: string; body: unknown }> = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        calls.push({
          url: String(url),
          method: init?.method ?? 'GET',
          body: init?.body === undefined ? undefined : JSON.parse(String(init.body))
        })
        return new Response(JSON.stringify({ code: 0, message: '', data: {} }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        })
      })
    )
    await entrySearch('/srv', 'abc', true)
    await entryResolve('/srv/a.txt')
    await versionList('/srv/a.txt')
    await versionContent(5)
    await versionRestore(5)
    await versionSettingGet()
    await versionSettingSave(20, 536870912)
    await quotaList()
    await quotaUsage('/srv')
    await quotaAlertList(100)
    await quotaCreate({ path: '/srv', limitBytes: 1048576, warnPercent: 80, enabled: true })
    await quotaUpdate({ id: 1, limitBytes: 2097152 })
    await quotaDelete(1)
    await quotaRefresh(1)
    expect(calls.map((c) => c.url)).toEqual([
      '/files/entry/search?path=%2Fsrv&q=abc&recursive=true',
      '/files/entry/resolve?path=%2Fsrv%2Fa.txt',
      '/files/version/list?path=%2Fsrv%2Fa.txt',
      '/files/version/content?id=5',
      '/files/version/restore',
      '/files/version/setting',
      '/files/version/setting-save',
      '/files/quota/list',
      '/files/quota/usage?path=%2Fsrv',
      '/files/quota/alert-list?limit=100',
      '/files/quota/create',
      '/files/quota/update',
      '/files/quota/delete',
      '/files/quota/refresh'
    ])
    expect(calls.map((c) => c.method)).toEqual([
      'GET', 'GET', 'GET', 'GET', 'POST', 'GET', 'POST',
      'GET', 'GET', 'GET', 'POST', 'POST', 'POST', 'POST'
    ])
    expect(calls[6].body).toEqual({ keepPerFile: 20, capacityBytes: 536870912 })
    expect(calls[10].body).toEqual({ path: '/srv', limitBytes: 1048576, warnPercent: 80, enabled: true })
    expect(calls[11].body).toEqual({ id: 1, limitBytes: 2097152 })
    expect(calls[12].body).toEqual({ id: 1 })
    expect(calls[13].body).toEqual({ id: 1 })
  })
})

describe('② 类型与纯函数', () => {
  it('搜索：关键词去首尾空白、超长截断并提示；路径输入仅接受绝对路径', () => {
    expect(normalizeSearchQuery('  abc  ')).toEqual({ q: 'abc', tooLong: false })
    expect(normalizeSearchQuery('x'.repeat(130)).q).toHaveLength(128)
    expect(normalizeSearchQuery('x'.repeat(130)).tooLong).toBe(true)
    expect(resolvePathInputError('')).toContain('请输入绝对路径')
    expect(resolvePathInputError('relative/path')).toContain('请输入绝对路径')
    expect(resolvePathInputError('/www/example.com')).toBeNull()
    expect(parentDirOf('/www/example.com/a.txt')).toBe('/www/example.com')
    expect(parentDirOf('/x')).toBe('/')
  })

  it('FILE_018~020 文案在册；版本设置/恢复反馈文案', () => {
    expect(FILE_ERROR_TEXT.FILE_018).toBe('历史版本不存在或已被清理')
    expect(FILE_ERROR_TEXT.FILE_019).toBe('配额不存在或已被删除')
    expect(FILE_ERROR_TEXT.FILE_020).toBe('该目录已存在配额')
    expect(versionSettingSavedText(0)).toBe('版本设置已保存')
    expect(versionSettingSavedText(3)).toContain('3')
    expect(
      versionRestoredText({
        path: '/a',
        restoredVersionId: 5,
        previousVersionId: 6,
        changed: true
      })
    ).toContain('#5')
    expect(
      versionRestoredText({
        path: '/a',
        restoredVersionId: 5,
        previousVersionId: 6,
        changed: true
      })
    ).toContain('#6')
  })

  it('版本设置校验：1~100 / 64~10240 MiB', () => {
    expect(validateVersionSetting({ keepPerFile: 20, capacityMiB: 512 })).toEqual({
      keepPerFile: null,
      capacityMiB: null
    })
    expect(validateVersionSetting({ keepPerFile: 0, capacityMiB: 512 }).keepPerFile).not.toBeNull()
    expect(validateVersionSetting({ keepPerFile: 101, capacityMiB: 512 }).keepPerFile).not.toBeNull()
    expect(validateVersionSetting({ keepPerFile: 1, capacityMiB: 63 }).capacityMiB).not.toBeNull()
    expect(validateVersionSetting({ keepPerFile: 1, capacityMiB: 10241 }).capacityMiB).not.toBeNull()
    expect(validateVersionSetting({ keepPerFile: 1, capacityMiB: 64 }).capacityMiB).toBeNull()
    expect(validateVersionSetting({ keepPerFile: 1, capacityMiB: 10240 }).capacityMiB).toBeNull()
  })

  it('配额校验 / 展示 / 原因映射 / 容量格式化', () => {
    expect(
      validateQuotaForm({ path: '', limitMiB: 1024, warnPercent: 80, isCreate: true }).path
    ).not.toBeNull()
    expect(
      validateQuotaForm({ path: 'rel', limitMiB: 1024, warnPercent: 80, isCreate: true }).path
    ).not.toBeNull()
    expect(
      validateQuotaForm({ path: '/www', limitMiB: 1024, warnPercent: 80, isCreate: true })
    ).toEqual({ path: null, limitMiB: null, warnPercent: null })
    expect(
      validateQuotaForm({ path: 'ignored', limitMiB: 0, warnPercent: 100, isCreate: false })
    ).toMatchObject({ path: null })
    expect(
      validateQuotaForm({ path: 'ignored', limitMiB: 0, warnPercent: 100, isCreate: false }).limitMiB
    ).not.toBeNull()
    expect(
      validateQuotaForm({ path: 'ignored', limitMiB: 1, warnPercent: 100, isCreate: false }).warnPercent
    ).not.toBeNull()
    expect(quotaStatusText(null)).toBe('待统计')
    expect(quotaStatusText('ok')).toBe('正常')
    expect(quotaStatusText('exceeded')).toBe('超限')
    expect(quotaUnavailableReason('timeout')).toBe('统计超时')
    expect(quotaUnavailableReason('not_found')).toBe('目录不存在')
    expect(quotaUnavailableReason('custom_reason')).toBe('custom_reason')
    expect(formatCapacity(512 * 1024 * 1024)).toBe('512 MiB')
    expect(formatCapacity(1024 ** 3)).toBe('1 GiB')
    const text = quotaUsageText({
      path: '/www',
      usedBytes: 1024,
      fileCount: 2,
      dirCount: 1,
      partial: true,
      error: null,
      generatedAt: '2026-12-21T00:00:00Z'
    })
    expect(text).toContain('/www')
    expect(text).toContain('2 个文件 / 1 个目录')
    expect(text).toContain('部分条目无法读取')
  })

  it('类型定义齐备（v1.3）', () => {
    for (const field of [
      'export interface EntrySearchData',
      'export interface EntryResolveData',
      'export interface VersionListData',
      'export interface VersionContentData',
      'export interface VersionRestoreData',
      'export interface VersionSettingSaveResult',
      'export interface QuotaItem',
      'export interface QuotaTotals',
      'export interface QuotaListData',
      'export interface QuotaUsageData',
      'export interface QuotaAlertListData',
      'versionId?: number | null',
      'versionRecorded?: boolean'
    ]) {
      expect(typesSource, field).toContain(field)
    }
  })
})

describe('③ 文件列表页：搜索 / 路径跳转 / 版本入口', () => {
  it('路径输入跳转（两角色可见）：entryResolve + applyResolve + 行高亮 5 秒清除', () => {
    expect(indexTemplate).toContain("t('输入绝对路径后回车跳转，如 /www/example.com')")
    expect(indexTemplate).toContain("t('跳转')")
    expect(indexTemplate).toContain('@click="onJump"')
    expect(indexTemplate).toContain('@keyup.enter="onJump"')
    expect(indexSource).toContain('entryResolve(pathInput.value.trim())')
    expect(indexSource).toContain('store.applyResolve(data)')
    expect(indexSource).toContain("t('已定位到文件 {name}'")
    expect(indexSource).toContain('5000')
    expect(indexSource).toContain('clearHighlight')
    expect(indexTemplate).toContain(':row-props="rowProps"')
    expect(indexSource).toContain('row-highlight')
  })

  it('目录内搜索（两角色可见）：关键词/包含子目录/搜索/清除 + 结果视图 + 截断提示', () => {
    expect(indexTemplate).toContain("t('在当前目录中搜索文件名…')")
    expect(indexTemplate).toContain("t('包含子目录')")
    expect(indexTemplate).toContain("t('搜索')")
    expect(indexTemplate).toContain("t('清除')")
    expect(indexSource).toContain('store.runSearch(searchInput.value)')
    expect(indexSource).toContain('store.clearSearch()')
    expect(indexSource).toContain("t('所在目录')")
    expect(indexSource).toContain("t('打开所在目录')")
    expect(indexSource).toContain('SEARCH_MAX_RESULTS')
    expect(indexSource).toContain('SEARCH_MAX_SCANNED')
    expect(indexSource).toContain("t('未找到匹配「{q}」的文件'")
    expect(indexSource).toContain("t('可尝试勾选『包含子目录』或更换关键词')")
    expect(indexSource).toContain("t('返回当前目录')")
    expect(indexSource).toContain("t('搜索结果')")
    expect(indexSource).toContain('r.truncated')
    // 排序/视图切换在搜索视图下隐藏
    expect(indexTemplate).toContain('<template v-if="!store.searchActive">')
    // readonly 下 file 名称点击无动作（onSearchItemOpen 内 isAdmin 判定）
    expect(indexSource).toContain("row.entryType === 'file' && authStore.isAdmin")
  })

  it('行操作「版本」仅 file 行；工具条「版本设置」；Drawer/设置 Dialog 挂载', () => {
    expect(indexSource).toContain("{ key: 'version', label: t('版本') }")
    expect(indexTemplate).toContain("t('版本设置')")
    expect(indexTemplate).toContain('<version-history-drawer')
    expect(indexTemplate).toContain('<version-setting-modal')
    expect(indexSource).toContain('versionPath.value = row.path')
  })
})

describe('④ 编辑页：版本历史入口与保存留存反馈', () => {
  it('头部「版本历史」按钮 + 恢复后重载内容替换编辑器', () => {
    expect(editSource).toContain("t('版本历史')")
    expect(editSource).toContain('<version-history-drawer')
    expect(editSource).toContain(':from-editor="true"')
    expect(editSource).toContain('@restored="onVersionRestored"')
    expect(editSource).toContain('editor.setValue(store.content)')
    expect(editSource).toContain('store.setDirty(false)')
  })

  it('保存响应 versionRecorded：true 追加版本提示 / false 如实 warning', () => {
    expect(editSource).toContain('data.versionRecorded === true')
    expect(editSource).toContain('data.versionRecorded === false')
    expect(editSource).toContain("t('已留存保存前的历史版本 #{id}'")
    expect(editSource).toContain("t('已保存；本次未能生成历史版本')")
  })
})

describe('⑤ 版本历史 Drawer / 预览 / 设置', () => {
  it('Drawer 宽 720：留存说明、retention、空态、预览/恢复、刷新与设置入口', () => {
    expect(drawerTemplate).toContain(':width="720"')
    expect(drawerSource).toContain("t('版本历史 · {name}'")
    expect(drawerSource).toContain('这里显示文件保存前自动留存的历史内容')
    expect(drawerSource).toContain('每文件保留最近 {keep} 个版本 · 全局容量 {capacity} · 已用 {used} / 共 {count} 个版本')
    expect(drawerTemplate).toContain("t('暂无历史版本')")
    expect(drawerTemplate).toContain("t('保存文件内容时自动留存写前版本')")
    expect(drawerTemplate).toContain("t('预览')")
    expect(drawerTemplate).toContain("t('恢复', undefined, 'version')")
    expect(drawerTemplate).toContain("t('版本设置')")
    expect(drawerTemplate).toContain("t('刷新')")
  })

  it('恢复确认与结果映射：FILE_011 / 018 / 003 / 013；changed=false 无需恢复；无下载导出', () => {
    expect(drawerSource).toContain('versionRestore(row.id)')
    expect(drawerSource).toContain("t('当前内容与该版本一致，无需恢复')")
    expect(drawerSource).toContain("e.is('FILE_011')")
    expect(drawerSource).toContain("t('当前文件超过 1MiB，无法安全恢复历史版本')")
    expect(drawerSource).toContain("e.is('FILE_018')")
    expect(drawerSource).toContain("e.is('FILE_003')")
    expect(drawerSource).toContain("t('文件不存在（可能已被删除或移动）')")
    expect(drawerSource).toContain('emit(\'restored\', data)')
    expect(drawerSource).toContain("emit('list-changed')")
    expect(drawerSource).toContain("t('编辑器中还有未保存的更改，恢复后将丢弃并重新加载。')")
    expect(drawerTemplate).not.toContain('下载')
    expect(previewTemplate).not.toContain('下载')
  })

  it('预览 Modal 宽 760：只读 Monaco；binary 提示无法在线预览；不提供保存', () => {
    expect(previewTemplate).toContain('style="width: 760px"')
    expect(previewSource).toContain('readOnly: true')
    expect(previewSource).toContain("t('该版本为二进制或非 UTF-8 内容，无法在线预览')")
    expect(previewSource).toContain('languageOf(props.filePath)')
    expect(previewTemplate).not.toContain('保存')
  })

  it('版本设置 Dialog：1~100 / 64~10240 MiB；容量收缩警示与「保存并清理」；AUTH_012 字段级', () => {
    expect(settingSource).toContain('store.loadVersionSettings()')
    expect(settingSource).toContain('VERSION_KEEP_MIN')
    expect(settingSource).toContain('VERSION_KEEP_MAX')
    expect(settingSource).toContain('VERSION_CAPACITY_MIN')
    expect(settingSource).toContain('VERSION_CAPACITY_MAX')
    expect(settingSource).toContain(':step="64"')
    expect(settingSource).toContain('shrinkWarning')
    expect(settingSource).toContain("t('保存并清理')")
    expect(settingSource).toContain("t('新设置低于当前已用容量，保存后将立即清理最旧的历史版本直至上限内，清理后不可恢复。')")
    expect(settingSource).toContain("t('当前历史版本 {count} 个，占用 {used}'")
    expect(settingSource).toContain("e.is('AUTH_012')")
    expect(settingSource).toContain('store.saveVersionSettings(')
  })
})

describe('⑥ 磁盘配额页（/files/quota）', () => {
  it('说明条 / 总览 / 刷新 / 占用速查 / 新建配额（admin）', () => {
    expect(quotaTemplate).toContain('面板级软配额：仅统计目录占用并在超过预警/上限时记录告警，不会阻止文件写入')
    expect(quotaSource).toContain('共 {count} 个配额：正常 {ok} · 预警 {warning} · 超限 {exceeded} · 不可用 {unavailable} · 待统计 {pending}')
    expect(quotaTemplate).toContain("t('刷新')")
    expect(quotaTemplate).toContain("t('输入受管目录绝对路径即时统计占用')")
    expect(quotaTemplate).toContain("t('统计')")
    expect(quotaSource).toContain('store.previewUsage(p)')
    expect(quotaSource).toContain('quotaUsageText')
    expect(quotaTemplate).toContain("t('新建配额')")
    expect(quotaTemplate).toMatch(/v-if="authStore\.isAdmin" size="small" type="primary" @click="openCreate"/)
  })

  it('配额表列齐全；操作列 admin 专属（编辑/刷新统计/删除）；状态/进度/partial/原因映射', () => {
    for (const col of ['目录', '状态', '已用 / 上限', '预警阈值', '已用占比', '启用', '文件数 / 目录数', '最近评估', '操作']) {
      expect(quotaSource, col).toContain(`t('${col}')`)
    }
    expect(quotaSource).toContain('if (authStore.isAdmin)')
    expect(quotaSource).toContain("t('刷新统计')")
    expect(quotaSource).toContain('quotaRefresh(row.id)')
    expect(quotaSource).toContain('quotaDelete(row.id)')
    expect(quotaSource).toContain("t('确认删除该配额？其全部告警记录将一并删除。')")
    expect(quotaSource).toContain('统计已更新：{status}')
    expect(quotaSource).toContain('新增 {n} 条告警记录')
    expect(quotaSource).toContain('已删除配额及 {count} 条告警记录')
    expect(quotaSource).toContain('部分条目无法读取：{reason}')
    expect(quotaSource).toContain('quotaUnavailableReason')
    expect(quotaSource).toContain('Math.min(100')
    expect(quotaSource).toContain("t('尚未配置磁盘配额')")
  })

  it('告警记录区：50/100/200 条数选择、级别字典、说明条、空态与重试', () => {
    expect(quotaTemplate).toContain("t('告警记录')")
    expect(quotaSource).toContain('[50, 100, 200]')
    expect(quotaSource).toContain('store.setAlertLimit(v)')
    expect(quotaSource).toContain('QUOTA_ALERT_LEVEL')
    expect(quotaTemplate).toContain("t('显示条数')")
    expect(quotaSource).toContain("t('暂无告警记录')")
    expect(quotaSource).toContain('仅在配额状态发生跃迁时追加记录')
    expect(quotaTemplate).toContain('store.alertsError')
    expect(quotaTemplate).toContain("t('重试')")
  })
})

describe('⑦ 配额新建 / 编辑 Dialog', () => {
  it('路径（新建可填 + 统计此目录 / 编辑只读）、容量与阈值、启用与软配额说明', () => {
    expect(quotaFormTemplate).toContain("t('面板级软配额：仅记录状态与告警，不会阻止任何文件写入。')")
    expect(quotaFormTemplate).toContain("t('绝对路径，如 /www/example.com')")
    expect(quotaFormTemplate).toContain("t('统计此目录')")
    expect(quotaFormTemplate).toContain("t('配额路径唯一，改路径请删除后重建')")
    expect(quotaFormTemplate).toContain(':step="128"')
    expect(quotaFormSource).toContain('QUOTA_LIMIT_MIN_MIB')
    expect(quotaFormSource).toContain('QUOTA_LIMIT_MAX_MIB')
    expect(quotaFormSource).toContain("t('预警阈值（%）')")
    expect(quotaFormSource).toContain("t('已用达到上限的该百分比时状态变为『预警』')")
    expect(quotaFormSource).toContain("t('停用后后台不评估（保留上次统计结论）')")
    expect(quotaFormSource).toContain('store.previewUsage(p)')
  })

  it('新建/编辑提交与错误映射：quotaCreate / quotaUpdate；FILE_019 / 020 / 002 / 012 / AUTH_012', () => {
    expect(quotaFormSource).toContain('quotaCreate({')
    expect(quotaFormSource).toContain('quotaUpdate({')
    expect(quotaFormSource).toContain("t('配额已创建，后台将尽快完成首次统计')")
    expect(quotaFormSource).toContain("t('配额已更新')")
    expect(quotaFormSource).toContain('unchanged')
    expect(quotaFormSource).toContain("e.is('AUTH_012')")
    expect(quotaFormSource).toContain("e.is('FILE_019')")
    expect(quotaFormSource).toContain("t('该目录已存在配额，请编辑已有配额')")
    expect(quotaFormSource).toContain("e.is('FILE_020')")
    expect(quotaFormSource).toContain('saveDisabled')
  })
})

describe('⑧ 文案 i18n 与源码卫生', () => {
  it('新增/修改源所有 t() 字面量键都在 EN_US_DICT 且英文不含中文', () => {
    const sources = [
      apiSource,
      typesSource,
      storeSource,
      indexSource,
      editSource,
      drawerSource,
      previewSource,
      settingSource,
      quotaPageSource,
      quotaFormSource
    ]
    const keys = new Set<string>()
    for (const src of sources) {
      for (const m of src.matchAll(/\bt\(\s*'([^']*)'/g)) {
        keys.add(m[1].split('\\n').join('\n').split('\\t').join('\t'))
      }
    }
    expect(keys.size).toBeGreaterThan(150)
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key]).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })

  it('新增视图无 fetch / storage / 裸 any；样式块仅使用主题变量', () => {
    const views = [indexSource, editSource, drawerSource, previewSource, settingSource, quotaPageSource, quotaFormSource]
    for (const src of views) {
      expect(src).not.toMatch(/\bfetch\s*\(/)
      expect(src).not.toMatch(/(?::\s*any\b|as\s+any\b|<any>)/)
    }
    for (const src of [editSource, drawerSource, previewSource, settingSource, quotaPageSource, quotaFormSource]) {
      expect(src).not.toMatch(/localStorage|sessionStorage/)
    }
    for (const src of [drawerSource, previewSource, settingSource, quotaPageSource, quotaFormSource]) {
      const style = src.slice(src.indexOf('<style scoped>'))
      expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
      expect(style).not.toMatch(/rgba?\(/)
    }
  })
})
