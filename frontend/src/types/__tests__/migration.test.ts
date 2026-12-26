/**
 * migration 字典 S8 锚点（枚举池 04-business-enum.md 定稿同值 + PageSpec 第 3 节颜色方案）+
 * 错误码全覆盖（api-migration.md v1.0 §3.4 MIG_001~026）+ data 收窄助手 +
 * PageSpec 4.2.4 detail 按 kind 键值表（含凭据零回显断言）+
 * 4.4 回滚入口派生纯函数 + 4.2.3 稳定排序 + 呈现助手锚点。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  ENV_TYPE,
  MIGRATION_CLEANUP_KIND,
  MIGRATION_ITEM_CATEGORY,
  MIGRATION_ITEM_FEASIBILITY,
  MIGRATION_ITEM_RESULT,
  MIGRATION_SOURCE_STATE,
  MIGRATION_SWITCH_CONCLUSION,
  MIGRATION_TASK_ACTION,
  MIGRATION_TASK_STATUS
} from '../enums'
import type { MigrationItem, MigrationTaskSummary } from '../migration'
import {
  MIGRATION_POLL_INTERVAL_MS,
  MIGRATION_TASK_PAGE_SIZES,
  MIGRATION_TASK_PAGE_SIZE_DEFAULT,
  MIGRATION_TASK_PAGE_SIZE_MAX,
  MIG_ERROR_TEXT,
  MIGRATION_ERROR_CODES,
  cleanableTag,
  cleanupPathText,
  credentialOverviewText,
  credentialReadyTag,
  failedStageLabel,
  feasibilityTag,
  findingKindLabel,
  followUpDoneTag,
  formatMigrationBytes,
  invalidReasonLabel,
  isMigrationTaskInFlight,
  itemDetailRows,
  itemKindLabel,
  itemResultTag,
  latestSwitchRollbackTask,
  migErrorText,
  migFindingsOf,
  migItemIdOf,
  migItemsOf,
  migMissingFilesOf,
  migReasonOf,
  migRollbackTaskIdOf,
  migServiceOf,
  migTaskIdOf,
  processedTag,
  protectedKindLabel,
  relatedTaskTitle,
  resultSummaryText,
  reversibleTag,
  runningStateTag,
  sortBySuggestedOrder,
  sourceStateAlertType,
  supportedTag,
  switchConclusionTag,
  switchStepLabel,
  targetServiceLabel,
  taskErrorText,
  taskSourceLabel,
  taskStatusTag
} from '../migration'

afterEach(() => {
  resetLang()
})

function summary(over: Partial<MigrationTaskSummary> = {}): MigrationTaskSummary {
  return {
    id: 1,
    action: 'apply',
    status: 'succeeded',
    source: 'web',
    requestedBy: 'admin',
    createdAt: '2026-12-25T08:00:00Z',
    startedAt: '2026-12-25T08:00:01Z',
    finishedAt: '2026-12-25T08:00:10Z',
    itemCount: 2,
    succeededCount: 2,
    failedCount: 0,
    skippedCount: 0,
    manualCount: 0,
    relatedTaskId: null,
    targetService: null,
    error: null,
    followUpTaskId: null,
    followUpDone: false,
    rollbackable: false,
    ...over
  }
}

function item(over: Partial<MigrationItem> = {}): MigrationItem {
  return {
    itemId: 'site_cert:site:/www/server/panel/vhost/nginx/example.com.conf#0',
    category: 'site_cert',
    kind: 'site',
    name: 'example.com',
    sourcePath: '/www/server/panel/vhost/nginx/example.com.conf',
    version: null,
    summary: '宝塔站点 example.com',
    feasibility: 'migratable',
    risk: null,
    reason: null,
    guidance: null,
    processed: false,
    suggestedOrder: 20,
    credentialReady: null,
    detail: {},
    ...over
  }
}

describe('migration 字典 S8 锚点（04-business-enum.md 定稿同值；PageSpec 第 3 节）', () => {
  it('migration_item_category 四值与显示名', () => {
    expect(Object.keys(MIGRATION_ITEM_CATEGORY)).toEqual([
      'site_cert',
      'database',
      'cron_firewall',
      'env_container'
    ])
    expect(MIGRATION_ITEM_CATEGORY.site_cert.label).toBe('网站与证书')
    expect(MIGRATION_ITEM_CATEGORY.database.label).toBe('数据库')
    expect(MIGRATION_ITEM_CATEGORY.cron_firewall.label).toBe('计划任务与防火墙')
    expect(MIGRATION_ITEM_CATEGORY.env_container.label).toBe('环境与容器')
  })

  it('migration_item_feasibility 三值与语义色（migratable green / manual orange / unmigratable red）', () => {
    expect(Object.keys(MIGRATION_ITEM_FEASIBILITY)).toEqual(['migratable', 'manual', 'unmigratable'])
    expect(feasibilityTag('migratable')).toMatchObject({ label: '可迁移', tag: 'success' })
    expect(feasibilityTag('manual')).toMatchObject({ label: '需人工', tag: 'warning' })
    expect(feasibilityTag('unmigratable')).toMatchObject({ label: '不可迁移', tag: 'error' })
  })

  it('migration_source_state 三值与分流（present success / uninstalled warning / absent default）', () => {
    expect(Object.keys(MIGRATION_SOURCE_STATE)).toEqual(['present', 'uninstalled', 'absent'])
    expect(sourceStateAlertType('present')).toBe('success')
    expect(sourceStateAlertType('uninstalled')).toBe('warning')
    expect(sourceStateAlertType('absent')).toBe('default')
  })

  it('migration_task_action 六值与显示名', () => {
    expect(Object.keys(MIGRATION_TASK_ACTION)).toEqual([
      'apply',
      'rollback',
      'switch_standard',
      'switch_standard_rollback',
      'cleanup',
      'cleanup_restore'
    ])
    expect(MIGRATION_TASK_ACTION.apply.label).toBe('迁移执行')
    expect(MIGRATION_TASK_ACTION.rollback.label).toBe('迁移回滚')
    expect(MIGRATION_TASK_ACTION.switch_standard.label).toBe('标准版切换')
    expect(MIGRATION_TASK_ACTION.switch_standard_rollback.label).toBe('标准版切换回滚')
    expect(MIGRATION_TASK_ACTION.cleanup.label).toBe('残留清理')
    expect(MIGRATION_TASK_ACTION.cleanup_restore.label).toBe('残留清理恢复')
  })

  it('migration_task_status 五值与颜色方案（pending gray / running blue / succeeded green / partial orange / failed red）', () => {
    expect(Object.keys(MIGRATION_TASK_STATUS)).toEqual([
      'pending',
      'running',
      'succeeded',
      'partial',
      'failed'
    ])
    expect(taskStatusTag('pending')).toMatchObject({ label: '等待执行', tag: 'default' })
    expect(taskStatusTag('running')).toMatchObject({ label: '执行中', tag: 'info' })
    expect(taskStatusTag('succeeded')).toMatchObject({ label: '成功', tag: 'success' })
    expect(taskStatusTag('partial')).toMatchObject({ label: '部分成功', tag: 'warning' })
    expect(taskStatusTag('failed')).toMatchObject({ label: '失败', tag: 'error' })
  })

  it('migration_item_result 四值与颜色方案（succeeded green / failed red / skipped gray / manual orange）', () => {
    expect(Object.keys(MIGRATION_ITEM_RESULT)).toEqual([
      'succeeded',
      'failed',
      'skipped',
      'manual'
    ])
    expect(itemResultTag('succeeded')).toMatchObject({ label: '成功', tag: 'success' })
    expect(itemResultTag('failed')).toMatchObject({ label: '失败', tag: 'error' })
    expect(itemResultTag('skipped')).toMatchObject({ label: '跳过', tag: 'default' })
    expect(itemResultTag('manual')).toMatchObject({ label: '需人工', tag: 'warning' })
  })

  it('migration_switch_conclusion 三值与颜色方案（switchable green / manual orange / unsupported red）', () => {
    expect(Object.keys(MIGRATION_SWITCH_CONCLUSION)).toEqual([
      'switchable',
      'manual',
      'unsupported'
    ])
    expect(switchConclusionTag('switchable')).toMatchObject({ label: '可以切换', tag: 'success' })
    expect(switchConclusionTag('manual')).toMatchObject({ label: '需要人工评估', tag: 'warning' })
    expect(switchConclusionTag('unsupported')).toMatchObject({ label: '不支持自动切换', tag: 'error' })
  })

  it('migration_cleanup_kind 四值与显示名（无状态色约定 → default）', () => {
    expect(Object.keys(MIGRATION_CLEANUP_KIND)).toEqual([
      'service',
      'autostart',
      'directory',
      'cron'
    ])
    expect(MIGRATION_CLEANUP_KIND.service.label).toBe('面板服务')
    expect(MIGRATION_CLEANUP_KIND.autostart.label).toBe('开机自启')
    expect(MIGRATION_CLEANUP_KIND.directory.label).toBe('程序与数据目录')
    expect(MIGRATION_CLEANUP_KIND.cron.label).toBe('面板计划任务')
    expect(MIGRATION_CLEANUP_KIND.cron.tag).toBe('default')
  })

  it('既有复用字典 env_type 十值可查（标准版切换目标服务与目标版本显示）', () => {
    expect(Object.keys(ENV_TYPE)).toHaveLength(10)
    expect(targetServiceLabel('nginx')).toBe('nginx')
    expect(targetServiceLabel('php_fpm')).toBe('PHP-FPM')
    expect(targetServiceLabel(null)).toBe('—')
    expect(targetServiceLabel('postgresql')).toBe('PostgreSQL')
  })

  it('英文切换：字典 label 经 getter 随语言切换（W-01 起 migration 字典与文案均已有 en-US 译文）', () => {
    setLang('en-US')
    expect(MIGRATION_TASK_STATUS.failed.label).toBe('Failed')
    expect(MIGRATION_TASK_STATUS.running.label).toBe('Running')
    expect(MIGRATION_ITEM_CATEGORY.site_cert.label).toBe('Sites and certificates')
    expect(MIGRATION_ITEM_FEASIBILITY.migratable.label).toBe('Migratable')
    resetLang()
    expect(MIGRATION_TASK_STATUS.failed.label).toBe('失败')
  })
})

describe('错误码（api-migration.md v1.0 §3.4 MIG_001~026）', () => {
  it('26 码全覆盖且无缺码/无多码', () => {
    expect(MIGRATION_ERROR_CODES).toHaveLength(26)
    for (let i = 1; i <= 26; i += 1) {
      const code = `MIG_${String(i).padStart(3, '0')}`
      expect(MIG_ERROR_TEXT[code], code).toBeTruthy()
    }
  })

  it('文案卫生：非空、无感叹号/emoji（ER-04 去 AI 味）', () => {
    for (const [code, text] of Object.entries(MIG_ERROR_TEXT)) {
      expect(text.trim(), code).not.toBe('')
      expect(text, code).not.toMatch(/[!！🎉✨]/)
    }
  })

  it('migErrorText：附 data.reason；未知码（AUTH 族/网络错误）返回 null 不提示', () => {
    expect(migErrorText('MIG_019', null)).toBe('清理宝塔残留失败')
    expect(migErrorText('MIG_001', { reason: '字段 items 不能为空' })).toBe(
      '参数不正确：字段 items 不能为空'
    )
    expect(migErrorText('MIG_026', {})).toBe('迁移前快照缺失或不完整，无法回滚')
    expect(migErrorText('AUTH_008', { reason: 'x' })).toBeNull()
    expect(migErrorText('NETWORK_ERROR', null)).toBeNull()
  })
})

describe('ApiError.data 收窄助手（unknown → 明确形状，不信任前端）', () => {
  it('migReasonOf / migTaskIdOf / migRollbackTaskIdOf / migItemIdOf / migServiceOf', () => {
    expect(migReasonOf({ reason: '端口被占用' })).toBe('端口被占用')
    expect(migReasonOf({ reason: '' })).toBeNull()
    expect(migReasonOf(null)).toBeNull()
    expect(migTaskIdOf({ taskId: 12 })).toBe(12)
    expect(migTaskIdOf({ taskId: '12' })).toBeNull()
    expect(migTaskIdOf({ taskId: 1.5 })).toBeNull()
    expect(migRollbackTaskIdOf({ rollbackTaskId: 15 })).toBe(15)
    expect(migItemIdOf({ itemId: 'database:db_instance:mysql' })).toBe('database:db_instance:mysql')
    expect(migServiceOf({ service: 'nginx' })).toBe('nginx')
    expect(migServiceOf({ service: 'not_a_service' })).toBeNull()
  })

  it('migMissingFilesOf：只保留字符串项', () => {
    expect(migMissingFilesOf({ missingFiles: ['a.conf', 3, null] })).toEqual(['a.conf'])
    expect(migMissingFilesOf({})).toEqual([])
    expect(migMissingFilesOf(null)).toEqual([])
  })

  it('migItemsOf：MIG_003 不合规项（itemId/reason/可选 feasibility）与 MIG_018 失效清理项', () => {
    const items = migItemsOf({
      items: [
        { itemId: 'a', reason: 'not_found' },
        { itemId: 'b', reason: 'manual', feasibility: 'manual' },
        { itemId: 'c', reason: 'processed', feasibility: 'not_valid' },
        { itemId: 1, reason: 'not_found' },
        null
      ]
    })
    expect(items).toEqual([
      { itemId: 'a', reason: 'not_found' },
      { itemId: 'b', reason: 'manual', feasibility: 'manual' },
      { itemId: 'c', reason: 'processed' }
    ])
    expect(migItemsOf({ items: [] })).toEqual([])
    expect(migItemsOf({})).toEqual([])
  })

  it('migFindingsOf：MIG_016 依赖阻断清单', () => {
    const findings = migFindingsOf({
      findings: [
        { kind: 'cron_ref', name: '备份任务', reason: '引用宝塔脚本' },
        { kind: 'cron_ref', name: 1, reason: 'x' }
      ]
    })
    expect(findings).toEqual([{ kind: 'cron_ref', name: '备份任务', reason: '引用宝塔脚本' }])
    expect(migFindingsOf(null)).toEqual([])
  })
})

describe('呈现助手（PageSpec 第 3 节颜色方案 + 4.x 文案）', () => {
  it('常量：轮询 2s / 分页默认 20 上限 100 选项 10/20/50/100', () => {
    expect(MIGRATION_POLL_INTERVAL_MS).toBe(2000)
    expect(MIGRATION_TASK_PAGE_SIZE_DEFAULT).toBe(20)
    expect(MIGRATION_TASK_PAGE_SIZE_MAX).toBe(100)
    expect(MIGRATION_TASK_PAGE_SIZES).toEqual([10, 20, 50, 100])
  })

  it('isMigrationTaskInFlight：仅 pending/running 在途', () => {
    expect(isMigrationTaskInFlight('pending')).toBe(true)
    expect(isMigrationTaskInFlight('running')).toBe(true)
    expect(isMigrationTaskInFlight('succeeded')).toBe(false)
    expect(isMigrationTaskInFlight('partial')).toBe(false)
    expect(isMigrationTaskInFlight('failed')).toBe(false)
  })

  it('credentialReadyTag 可空三态（null 不渲染；true green；false orange）', () => {
    expect(credentialReadyTag(null)).toBeNull()
    expect(credentialReadyTag(true)).toMatchObject({ label: '凭据可用', tag: 'success' })
    expect(credentialReadyTag(false)).toMatchObject({
      label: '凭据缺失或校验失败',
      tag: 'warning'
    })
    expect(credentialOverviewText(null)).toBe('—')
    expect(credentialOverviewText(true)).toBe('可用')
    expect(credentialOverviewText(false)).toBe('缺失或校验失败')
  })

  it('processedTag：true 蓝「已处理」/ false 不渲染', () => {
    expect(processedTag(true)).toMatchObject({ label: '已处理', tag: 'info' })
    expect(processedTag(false)).toBeNull()
  })

  it('runningStateTag 三态不虚构（null → 状态未知 orange）', () => {
    expect(runningStateTag(true)).toMatchObject({ label: '运行中', tag: 'success' })
    expect(runningStateTag(false)).toMatchObject({ label: '已停止', tag: 'default' })
    expect(runningStateTag(null)).toMatchObject({ label: '状态未知', tag: 'warning' })
  })

  it('supportedTag / reversibleTag / cleanableTag 颜色语义', () => {
    expect(supportedTag(true)).toMatchObject({ label: '支持', tag: 'success' })
    expect(supportedTag(false)).toMatchObject({ label: '不支持', tag: 'default' })
    expect(reversibleTag(true)).toMatchObject({ label: '可回滚', tag: 'success' })
    expect(reversibleTag(false)).toMatchObject({ label: '不可回滚', tag: 'warning' })
    expect(cleanableTag(true)).toMatchObject({ label: '可清理', tag: 'success' })
    expect(cleanableTag(false)).toMatchObject({ label: '暂不可清理', tag: 'warning' })
  })

  it('followUpDoneTag / relatedTaskTitle：apply·switch_standard → 已回滚；cleanup → 已恢复', () => {
    expect(followUpDoneTag('apply')).toMatchObject({ label: '已回滚', tag: 'info' })
    expect(followUpDoneTag('switch_standard')).toMatchObject({ label: '已回滚', tag: 'info' })
    expect(followUpDoneTag('cleanup')).toMatchObject({ label: '已恢复', tag: 'info' })
    expect(relatedTaskTitle('rollback')).toBe('原迁移任务')
    expect(relatedTaskTitle('switch_standard_rollback')).toBe('原切换任务')
    expect(relatedTaskTitle('cleanup_restore')).toBe('原清理任务')
    expect(relatedTaskTitle('apply')).toBe('')
  })

  it('resultSummaryText 组合文案', () => {
    expect(resultSummaryText({ succeededCount: 3, failedCount: 1, skippedCount: 2, manualCount: 4 })).toBe(
      '成功 3 · 失败 1 · 跳过 2 · 需人工 4'
    )
  })

  it('cleanupPathText：path 优先 / service 次之 / 都空 —', () => {
    expect(cleanupPathText({ path: '/www/server/panel', service: null })).toBe('/www/server/panel')
    expect(cleanupPathText({ path: null, service: 'bt-panel' })).toBe('服务：bt-panel')
    expect(cleanupPathText({ path: null, service: null })).toBe('—')
  })

  it('非字典取值集合中文名（未知值原样显示）', () => {
    expect(itemKindLabel('db_instance')).toBe('数据库实例')
    expect(itemKindLabel('unknown_kind')).toBe('unknown_kind')
    expect(failedStageLabel('auto_rollback')).toBe('自动回滚失败（需人工介入）')
    expect(failedStageLabel('interrupted')).toBe('面板重启中断')
    expect(failedStageLabel(null)).toBe('—')
    expect(switchStepLabel('install_standard')).toBe('安装标准版')
    expect(switchStepLabel(null)).toBe('—')
    expect(taskSourceLabel('web')).toBe('面板')
    expect(taskSourceLabel('cli')).toBe('命令行')
    expect(findingKindLabel('cert_renewal_ref')).toBe('证书续期脚本')
    expect(protectedKindLabel('site_root')).toBe('站点根目录')
    expect(invalidReasonLabel('not_found')).toBe('已不存在')
    expect(invalidReasonLabel('processed')).toBe('已处理')
  })

  it('sortBySuggestedOrder 稳定排序（同序保持接口原序）', () => {
    const list = [
      item({ itemId: 'c', suggestedOrder: 30 }),
      item({ itemId: 'a', suggestedOrder: 10 }),
      item({ itemId: 'b1', suggestedOrder: 20 }),
      item({ itemId: 'b2', suggestedOrder: 20 })
    ]
    expect(sortBySuggestedOrder(list).map((it) => it.itemId)).toEqual(['a', 'b1', 'b2', 'c'])
  })

  it('taskErrorText：仅 failed/partial 且 error 非空返回 error', () => {
    expect(taskErrorText({ status: 'failed', error: 'MIG_019: 清理宝塔残留失败' })).toBe(
      'MIG_019: 清理宝塔残留失败'
    )
    expect(taskErrorText({ status: 'partial', error: '概要有失败项' })).toBe('概要有失败项')
    expect(taskErrorText({ status: 'succeeded', error: 'x' })).toBeNull()
    expect(taskErrorText({ status: 'failed', error: null })).toBeNull()
    expect(taskErrorText({ status: 'failed', error: '' })).toBeNull()
  })

  it('formatMigrationBytes：1024 进制 1 位小数；null → —', () => {
    expect(formatMigrationBytes(null)).toBe('—')
    expect(formatMigrationBytes(undefined)).toBe('—')
    expect(formatMigrationBytes(2048)).toBe('2.0 KiB')
    expect(formatMigrationBytes(0)).toBe('0.0 B')
  })
})

describe('标准版切换回滚入口派生（PageSpec 4.4 / D4-6，不新增接口）', () => {
  it('按 targetService 取 id 最大且 succeeded 的任务；followUpDone=false 才显示', () => {
    const tasks = [
      summary({ id: 5, action: 'switch_standard', targetService: 'nginx', status: 'succeeded' }),
      summary({ id: 3, action: 'switch_standard', targetService: 'nginx', status: 'succeeded' }),
      summary({ id: 6, action: 'switch_standard', targetService: 'redis', status: 'succeeded' })
    ]
    expect(latestSwitchRollbackTask(tasks, 'nginx')?.id).toBe(5)
    expect(latestSwitchRollbackTask(tasks, 'redis')?.id).toBe(6)
    expect(latestSwitchRollbackTask(tasks, 'mysql')).toBeNull()
  })

  it('最新成功任务 followUpDone=true → 不显示（已回滚）；未成功任务被忽略', () => {
    const tasks = [
      summary({
        id: 5,
        action: 'switch_standard',
        targetService: 'nginx',
        status: 'succeeded',
        followUpDone: true
      }),
      summary({
        id: 7,
        action: 'switch_standard',
        targetService: 'nginx',
        status: 'failed'
      }),
      summary({ id: 8, action: 'apply', targetService: 'nginx', status: 'succeeded' })
    ]
    expect(latestSwitchRollbackTask(tasks, 'nginx')).toBeNull()
  })

  it('更新成功的任务（即使更早任务已回滚）→ 返回最新成功且未回滚的任务', () => {
    const tasks = [
      summary({
        id: 5,
        action: 'switch_standard',
        targetService: 'nginx',
        status: 'succeeded',
        followUpDone: true
      }),
      summary({
        id: 9,
        action: 'switch_standard',
        targetService: 'nginx',
        status: 'succeeded',
        followUpDone: false
      })
    ]
    expect(latestSwitchRollbackTask(tasks, 'nginx')?.id).toBe(9)
  })

  it('失败的新任务不遮蔽较早的成功任务', () => {
    const tasks = [
      summary({ id: 4, action: 'switch_standard', targetService: 'php_fpm', status: 'succeeded' }),
      summary({ id: 10, action: 'switch_standard', targetService: 'php_fpm', status: 'failed' })
    ]
    expect(latestSwitchRollbackTask(tasks, 'php_fpm')?.id).toBe(4)
  })
})

describe('迁移项 detail 按 kind 键值表（PageSpec 4.2.4；凭据零回显）', () => {
  it('site：按表顺序渲染存在字段；null → —；数组逗号连接；空数组 —', () => {
    const rows = itemDetailRows('site', {
      configFile: '/www/server/panel/vhost/nginx/a.conf',
      domains: ['a.example.com', 'b.example.com'],
      listen: [],
      rootPath: null,
      proxyUpstreams: ['http://127.0.0.1:3000'],
      certPath: null,
      certExpiresAt: null,
      renewalScriptPath: '/www/server/panel/script/renew.py'
    })
    expect(rows.map((r) => r.key)).toEqual([
      'configFile',
      'domains',
      'listen',
      'rootPath',
      'proxyUpstreams',
      'certPath',
      'certExpiresAt',
      'renewalScriptPath'
    ])
    expect(rows[0].label).toBe('配置文件')
    expect(rows[1].value).toBe('a.example.com, b.example.com')
    expect(rows[2].value).toBe('—')
    expect(rows[3].value).toBe('—')
    expect(rows[5].value).toBe('—')
    expect(rows[0].mono).toBe(true)
  })

  it('cert：keyPathPresent 仅存在性（存在/未发现）；source 映射；绝不输出私钥内容', () => {
    const rows = itemDetailRows('cert', {
      domains: ['a.example.com'],
      certPath: '/www/server/panel/vhost/cert/a/fullchain.pem',
      keyPathPresent: true,
      issuer: "Let's Encrypt",
      notAfter: '2027-01-01T00:00:00Z',
      source: 'letsencrypt',
      referencedBy: ['a.example.com'],
      renewalScriptPath: null,
      privateKey: '-----BEGIN PRIVATE KEY-----'
    })
    expect(rows.map((r) => r.key)).not.toContain('privateKey')
    expect(rows.find((r) => r.key === 'keyPathPresent')?.value).toBe('存在')
    expect(rows.find((r) => r.key === 'source')?.value).toBe("Let's Encrypt")
    expect(rows.find((r) => r.key === 'notAfter')?.value).not.toBe('—')
    const missing = itemDetailRows('cert', { keyPathPresent: false, source: 'imported' })
    expect(missing.find((r) => r.key === 'keyPathPresent')?.value).toBe('未发现')
    expect(missing.find((r) => r.key === 'source')?.value).toBe('导入证书')
    // 未出现在 detail 的键不渲染（只渲染 detail 中存在的字段）
    expect(missing.map((r) => r.key)).toEqual(['keyPathPresent', 'source'])
  })

  it('db_instance：字典映射 + credentialReady 文案 + 不渲染凭据字段（含额外 password 键）', () => {
    const rows = itemDetailRows('db_instance', {
      engine: 'mariadb',
      connMode: 'socket',
      host: null,
      port: 3306,
      socketPath: '/tmp/mysql.sock',
      dataDir: '/www/server/data',
      serviceUnit: 'mysqld',
      databases: ['shop'],
      users: ['root', 'shop'],
      credentialReady: false,
      password: 'secret-value',
      panelCredential: 'bt-secret'
    })
    expect(rows.map((r) => r.key)).toEqual([
      'engine',
      'connMode',
      'host',
      'port',
      'socketPath',
      'dataDir',
      'serviceUnit',
      'databases',
      'users',
      'credentialReady'
    ])
    expect(rows.find((r) => r.key === 'engine')?.value).toBe('MariaDB')
    expect(rows.find((r) => r.key === 'connMode')?.value).toBe('Socket')
    expect(rows.find((r) => r.key === 'host')?.value).toBe('—')
    expect(rows.find((r) => r.key === 'port')?.value).toBe('3306')
    expect(rows.find((r) => r.key === 'users')?.value).toBe('root, shop')
    const cred = rows.find((r) => r.key === 'credentialReady')
    expect(cred?.value).toBe('缺失或校验失败')
    expect(cred?.note).toBe('凭据不会在页面显示')
  })

  it('cron_job / firewall_rule / env_service 字段与映射', () => {
    const cron = itemDetailRows('cron_job', {
      cronExpr: '0 3 * * *',
      command: '/www/server/panel/script/backup.sh',
      origin: 'panel_data',
      dependsOnPanelPath: true,
      scriptPath: null
    })
    expect(cron.map((r) => r.key)).toEqual([
      'cronExpr',
      'command',
      'origin',
      'dependsOnPanelPath',
      'scriptPath'
    ])
    expect(cron.find((r) => r.key === 'origin')?.value).toBe('面板任务')
    expect(cron.find((r) => r.key === 'dependsOnPanelPath')?.value).toBe('是')

    const fw = itemDetailRows('firewall_rule', {
      portRange: '8080',
      protocol: 'tcp',
      source: '0.0.0.0/0',
      action: 'allow',
      backend: 'ufw',
      mappable: false,
      mappedNote: '需人工确认'
    })
    expect(fw.find((r) => r.key === 'backend')?.value).toBe('UFW')
    expect(fw.find((r) => r.key === 'mappable')?.value).toBe('需人工')

    const env = itemDetailRows('env_service', {
      envType: 'php_fpm',
      binaryPath: '/www/server/php/82/sbin/php-fpm',
      configRoot: '/www/server/php/82/etc',
      dataDir: null,
      serviceUnit: 'php-fpm-82',
      running: null,
      conflictsWithStandard: false
    })
    expect(env.find((r) => r.key === 'envType')?.value).toBe('PHP-FPM')
    expect(env.find((r) => r.key === 'running')?.value).toBe('状态未知')
    expect(env.find((r) => r.key === 'conflictsWithStandard')?.value).toBe('否')
  })

  it('node_project / docker_container / compose_project 字段与映射', () => {
    const node = itemDetailRows('node_project', {
      projectDir: '/www/wwwroot/api',
      nodeVersion: '20.11.0',
      startMode: 'pm2',
      pm2ProcessName: 'api',
      pm2Detected: true,
      port: 3000,
      domains: ['api.example.com']
    })
    expect(node.map((r) => r.key)).toEqual([
      'projectDir',
      'nodeVersion',
      'startMode',
      'pm2ProcessName',
      'pm2Detected',
      'port',
      'domains'
    ])
    expect(node.find((r) => r.key === 'pm2Detected')?.value).toBe('是')

    const container = itemDetailRows('docker_container', {
      containerId: 'abc123',
      containerName: 'redis',
      image: 'redis:7',
      state: 'paused',
      composeProject: null
    })
    expect(container.find((r) => r.key === 'state')?.value).toBe('已暂停')
    expect(container.find((r) => r.key === 'composeProject')?.value).toBe('—')

    const compose = itemDetailRows('compose_project', {
      projectName: 'shop',
      workDir: '/opt/shop',
      composeFile: '/opt/shop/docker-compose.yml',
      containerNames: ['shop-web', 'shop-db']
    })
    expect(compose.map((r) => r.key)).toEqual([
      'projectName',
      'workDir',
      'composeFile',
      'containerNames'
    ])
    expect(compose.find((r) => r.key === 'containerNames')?.value).toBe('shop-web, shop-db')
  })

  it('未知 kind：原样键值展示；空 detail → 空行列表', () => {
    const rows = itemDetailRows('future_kind', {
      foo: 'bar',
      count: 2,
      enabled: true,
      list: ['a', 'b'],
      none: null
    })
    expect(rows).toEqual([
      { key: 'foo', label: 'foo', value: 'bar' },
      { key: 'count', label: 'count', value: '2' },
      { key: 'enabled', label: 'enabled', value: '是' },
      { key: 'list', label: 'list', value: 'a, b' },
      { key: 'none', label: 'none', value: '—' }
    ])
    expect(itemDetailRows('site', {})).toEqual([])
  })
})
