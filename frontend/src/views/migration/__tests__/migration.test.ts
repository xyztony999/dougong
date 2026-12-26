/**
 * migration 页面交付断言（PageSpec admin/readonly v1.0）：
 * - 路由 /migration + permission migration.view 与 ?tab= 直达四页签（非法回落 preview）；
 * - readonly 负空间：写入口（勾选列 / 开始迁移 / 回滚 / 切换 / 清理 / 恢复 / 6 弹层 / 后续操作区）
 *   全部 admin 门控（canManage = authStore.can('migration.manage')），readonly 不渲染；
 * - 6 个确认弹层与两 Drawer 组件落地、菜单图标 swap 映射、Vite proxy `^/migration/`；
 * - api/migration.ts 13 函数与 13 接口一一对应；views 无直接 fetch/axios/原弹窗/裸 any；
 * - 关键文案与错误分流锚点（MIG_002/003/016/017/018/020/021/023/026 等）。
 */
import { readFileSync, readdirSync, existsSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import indexSource from '../index.vue?raw'
import previewSource from '../components/PreviewPane.vue?raw'
import itemDrawerSource from '../components/ItemDetailDrawer.vue?raw'
import startModalSource from '../components/StartApplyModal.vue?raw'
import tasksSource from '../components/TasksPane.vue?raw'
import taskDrawerSource from '../components/TaskDetailDrawer.vue?raw'
import taskRollbackSource from '../components/TaskRollbackModal.vue?raw'
import switchSource from '../components/SwitchPane.vue?raw'
import switchApplySource from '../components/SwitchApplyModal.vue?raw'
import switchRollbackSource from '../components/SwitchRollbackModal.vue?raw'
import cleanupSource from '../components/CleanupPane.vue?raw'
import cleanupApplySource from '../components/CleanupApplyModal.vue?raw'
import cleanupRestoreSource from '../components/CleanupRestoreModal.vue?raw'
import columnsSource from '../migrationColumns.ts?raw'
import metaSource from '../migrationMeta.ts?raw'
import apiSource from '@/api/migration.ts?raw'
import storeSource from '@/stores/migration.ts?raw'
import typesSource from '@/types/migration.ts?raw'
import { categoryOptions, feasibilityOptions, processedFromFilter, processedOptions, taskActionOptions, taskStatusOptions, textOrDash } from '../migrationMeta'

const FRONTEND_ROOT = path.resolve(__dirname, '../../../..')
const VIEWS_DIR = path.resolve(__dirname, '..')
const COMPONENTS_DIR = path.join(VIEWS_DIR, 'components')

function readFrontend(rel: string): string {
  return readFileSync(path.join(FRONTEND_ROOT, rel), 'utf8')
}

/** 取模板段（剔除 HTML 注释——注释可引用设计术语，非用户可见） */
function templateOf(source: string): string {
  return source.slice(source.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

describe('路由 / 菜单 / 代理（PageSpec 第 7 节 + api D-01 / B.2-9）', () => {
  const routerSource = readFrontend('src/router/index.ts')
  const viteSource = readFrontend('vite.config.ts')
  const layoutSource = readFrontend('src/layouts/MainLayout.vue')

  it('路由 /migration：单路由 name=migration，meta title 迁移 + permission migration.view', () => {
    expect(routerSource).toContain("path: 'migration'")
    expect(routerSource).toContain("name: 'migration'")
    expect(routerSource).toContain("import('@/views/migration/index.vue')")
    expect(routerSource).toContain("meta: { title: '迁移', permission: 'migration.view' }")
  })

  it('侧边菜单图标 swap 映射（api-panel-core v3.9 B.2-9 Icon=swap）', () => {
    expect(layoutSource).toContain('SwapHorizontalOutline')
    expect(layoutSource).toContain('swap: SwapHorizontalOutline')
    expect(layoutSource).toContain('MENU_ICONS[name] ?? AppsOutline')
  })

  it('Vite proxy：/migration 键 + bypass 仅代理 /migration/… 接口请求（直达页面 /migration 交回 Vite）', () => {
    expect(viteSource).toContain("'/migration': {")
    expect(viteSource).toContain("if (!url.startsWith('/migration/')) return url")
    expect(viteSource).toContain('changeOrigin: true')
  })
})

describe('api 层：13 个 Action 与 api-migration.md v1.0 的 13 接口一一对应（S7）', () => {
  const actions = [
    'migrationPreviewList',
    'migrationPreviewDetail',
    'migrationTaskApply',
    'migrationTaskList',
    'migrationTaskDetail',
    'migrationTaskRollback',
    'migrationSwitchList',
    'migrationSwitchPreview',
    'migrationSwitchApply',
    'migrationSwitchRollback',
    'migrationCleanupPreview',
    'migrationCleanupApply',
    'migrationCleanupRestore'
  ]
  const paths = [
    '/migration/preview/list',
    '/migration/preview/detail',
    '/migration/task/apply',
    '/migration/task/list',
    '/migration/task/detail',
    '/migration/task/rollback',
    '/migration/switch/list',
    '/migration/switch/preview',
    '/migration/switch/apply',
    '/migration/switch/rollback',
    '/migration/cleanup/preview',
    '/migration/cleanup/apply',
    '/migration/cleanup/restore'
  ]

  it('13 个函数名（= PageSpec 第 2 节 Action 名）全部导出', () => {
    for (const name of actions) {
      expect(apiSource, name).toContain(`export function ${name}(`)
    }
  })

  it('13 个接口路径全部在 api 层调用（无虚构接口、无遗漏接口）', () => {
    for (const p of paths) {
      expect(apiSource, p).toContain(`'${p}'`)
    }
    const found = apiSource.match(/'\/migration\/[a-z]+\/[a-z]+'/g) ?? []
    expect(new Set(found).size).toBe(13)
  })

  it('POST 写接口经 http.ts request 注入 CSRF（method: POST）', () => {
    const posts = (apiSource.match(/method: 'POST'/g) ?? []).length
    expect(posts).toBe(6)
    expect(apiSource).not.toContain('fetch(')
    expect(apiSource).not.toContain('axios')
  })
})

describe('页面壳（index.vue）：?tab= 直达 + 四页签 + 页头在途横幅 + 页级 MIG_023', () => {
  it('activeTab 从 route.query.tab 读取，非法值回落 preview；切页签写回地址栏', () => {
    expect(indexSource).toContain('route.query.tab')
    expect(indexSource).toContain('function tabFromQuery')
    expect(indexSource).toContain("return 'preview'")
    expect(indexSource).toContain('router.replace')
  })

  it('四页签齐全且 display-directive=if（切走卸载，轮询清理）', () => {
    for (const tab of ['迁移预览', '任务台账', '标准版切换', '宝塔残留清理']) {
      expect(indexSource).toContain(`t('${tab}')`)
    }
    expect((templateOf(indexSource).match(/display-directive="if"/g) ?? []).length).toBe(4)
    expect(indexSource).toContain('PreviewPane')
    expect(indexSource).toContain('TasksPane')
    expect(indexSource).toContain('SwitchPane')
    expect(indexSource).toContain('CleanupPane')
    expect(indexSource).toContain('TaskDetailDrawer')
  })

  it('页头说明条 + 在途任务横幅（inFlightTaskId）+ 查看任务', () => {
    expect(indexSource).toContain(
      '把宝塔面板留下的网站与证书、数据库、计划任务与防火墙、环境与容器接管到斗拱面板。扫描和预览只读，不会改动宝塔；开始迁移前会先做迁移前备份，任务结果与回滚都记在任务台账里。'
    )
    expect(indexSource).toContain('store.inFlightTaskId')
    expect(indexSource).toContain('有迁移任务正在进行（任务 {detail}）。完成前不能发起新的迁移、切换或清理。')
    expect(indexSource).toContain("t('查看任务')")
  })

  it('页级 MIG_023：NResult「当前环境不支持迁移」+ reason + 重试（隐藏页签与写入口）', () => {
    expect(indexSource).toContain('store.platformUnsupported')
    expect(indexSource).toContain("t('当前环境不支持迁移')")
    expect(indexSource).toContain('store.platformReason')
    expect(indexSource).toContain('retryPlatform')
  })

  it('页面卸载清理轮询：closeTask + stopPoll（onUnmounted）', () => {
    expect(indexSource).toContain('onUnmounted')
    expect(indexSource).toContain('store.closeTask()')
    expect(indexSource).toContain('store.stopPoll()')
  })
})

describe('迁移预览页签（PreviewPane + ItemDetailDrawer + StartApplyModal）', () => {
  it('来源状态三态 + 概览统计 + 快照统计（pruneNeeded 提示）+ 扫描于 + 在途提示', () => {
    expect(previewSource).toContain("data.sourceState === 'present'")
    expect(previewSource).toContain("data.sourceState === 'uninstalled'")
    expect(previewSource).toContain("t('没有发现宝塔面板的残留。')")
    expect(previewSource).toContain('共 {total} 项：可迁移 {migratable} · 需人工 {manual} · 不可迁移 {unmigratable} · 已处理 {processed}')
    expect(previewSource).toContain('迁移前快照 {count} 份（保留最近 {keep} 份）')
    expect(previewSource).toContain("t('已达保留上限')")
    expect(previewSource).toContain('下一次迁移时可在确认框里勾选清理最旧的快照；不勾选不会删除任何快照')
    expect(previewSource).toContain('扫描于 {time}')
    expect(previewSource).toContain('已有迁移任务 #{id} 在执行，期间不能开始新的迁移。')
    expect(previewSource).toContain('data.source.metadataNote')
  })

  it('筛选三项（真实 query 参数）+ 重新扫描清勾选 + 开始迁移按钮只打开弹层', () => {
    expect(previewSource).toContain('categoryOptions')
    expect(previewSource).toContain('feasibilityOptions')
    expect(previewSource).toContain('processedOptions')
    expect(previewSource).toContain('processedFromFilter')
    expect(previewSource).toContain("t('重新扫描')")
    expect(previewSource).toContain('selectedIds.value = []')
    expect(previewSource).toContain('startModalShow.value = true')
    expect(previewSource).toContain('StartApplyModal')
  })

  it('空态三分流 + 加载失败/扫描失败重试 + 不合规项高亮提示', () => {
    expect(previewSource).toContain('当前筛选条件下没有迁移项。清空筛选再看一次。')
    expect(previewSource).toContain('这台机器上没有发现宝塔面板的残留。可以点「重新扫描」再看一次。')
    expect(previewSource).toContain('没有扫描到可接管的项目。')
    expect(previewSource).toContain("t('迁移预览加载失败')")
    expect(previewSource).toContain("t('扫描失败')")
    expect(previewSource).toContain('有 {k} 项已不符合迁移条件，已刷新预览')
    expect(previewSource).toContain('mig-invalid-row')
  })

  it('readonly 负空间：勾选列与「开始迁移…」/「已选 n 项」仅 canManage 渲染', () => {
    expect(previewSource).toContain("authStore.can('migration.manage')")
    expect(templateOf(previewSource)).toContain('<template v-if="canManage">')
    expect(previewSource).toContain("t('开始迁移…')")
    expect(previewSource).toContain("t('已选 {n} 项', { n: selectedIds.length })")
    // 勾选列只由 admin 构建
    expect(columnsSource).toContain('if (deps.canManage)')
    expect(columnsSource).toContain('selectDisabledReason')
  })

  it('项详情 Drawer：MIG_002 关闭并重拉；detail 按 kind 行渲染；无执行按钮', () => {
    expect(itemDrawerSource).toContain('loadPreviewDetail')
    expect(itemDrawerSource).toContain("err.code === 'MIG_002'")
    expect(itemDrawerSource).toContain('迁移项已变化，已重新扫描')
    expect(itemDrawerSource).toContain('itemDetailRows')
    expect(itemDrawerSource).toContain('row.note')
    expect(itemDrawerSource).toContain('要迁移这一项，请在清单里勾选（可迁移且未处理）后点「开始迁移…」。')
    expect(itemDrawerSource).toContain("t('关闭')")
    expect(typesSource).toContain("note: () => t('凭据不会在页面显示')")
  })

  it('开始迁移确认弹层：类别汇总 / 风险行 / 保留快照选项（pruneNeeded 条件）/ MIG_003·004 分流（P1 Prune 缺省不传）', () => {
    expect(startModalSource).toContain("t('开始迁移')")
    expect(startModalSource).toContain('将按依赖顺序把这 {n} 个对象接管到斗拱面板：先做迁移前备份，再逐个登记或导入。迁移不会卸载宝塔，也不会删除宝塔的文件和数据。')
    expect(startModalSource).toContain('如果中途有项目失败，已经成功的项目不会自动撤销，任务会记为「部分成功」。可以在任务详情里逐项查看结果，再决定是否回滚。')
    expect(startModalSource).toContain('同时清理最旧的迁移前快照（只保留最近 {keep} 份）')
    expect(startModalSource).toContain('不勾选不会删除任何快照。清理后，更早的任务在回滚时如果需要还原已缺失的文件会被拒绝。')
    expect(startModalSource).toContain("t('风险：{risk}', { risk: item.risk })")
    expect(startModalSource).toContain('v-if="pruneNeeded"')
    expect(startModalSource).toContain("if (e.is('MIG_003'))")
    expect(startModalSource).toContain("if (e.is('MIG_004'))")
    expect(startModalSource).toContain("t('确认开始迁移')")
  })
})

describe('任务台账页签（TasksPane + TaskDetailDrawer + TaskRollbackModal）', () => {
  it('筛选/分页/刷新 + 在途提示 + 空态（admin 带按钮 / readonly 只读文案）', () => {
    expect(tasksSource).toContain('taskActionOptions')
    expect(tasksSource).toContain('taskStatusOptions')
    expect(tasksSource).toContain('MIGRATION_TASK_PAGE_SIZES')
    expect(tasksSource).toContain('共 {total} 条')
    expect(tasksSource).toContain("t('任务 #{id} 正在进行', { id: store.inFlightTaskId })")
    expect(tasksSource).toContain("t('任务列表加载失败')")
    expect(tasksSource).toContain('还没有迁移任务。到「迁移预览」勾选可迁移的项目后开始迁移。')
    expect(tasksSource).toContain('管理员在「迁移预览」勾选可迁移的项目并开始迁移后，任务会显示在这里。')
    expect(tasksSource).toContain("t('去迁移预览')")
    expect(tasksSource).toContain('当前筛选条件下没有任务。')
  })

  it('readonly 负空间：三个确认弹层仅 canManage 渲染；任务表回滚按钮列内门控', () => {
    expect(tasksSource).toContain('<template v-if="canManage">')
    expect(tasksSource).toContain('TaskRollbackModal')
    expect(tasksSource).toContain('SwitchRollbackModal')
    expect(tasksSource).toContain('CleanupRestoreModal')
    expect(columnsSource).toContain('if (deps.canManage && row.rollbackable)')
    expect(columnsSource).toContain("t('回滚…')")
    expect(columnsSource).toContain("fixed: 'left'")
    expect(columnsSource).toContain("fixed: 'right'")
  })

  it('任务详情 Drawer：八区块锚点 + 2s 轮询文案 + 清理清单 sha256 列 + W-01 快照口径', () => {
    expect(taskDrawerSource).toContain("current.status === 'pending' ? t('任务已排队，等待开始。') : t('任务执行中。页面每 2 秒刷新一次状态。')")
    expect(taskDrawerSource).toContain('尚无逐项结果（任务开始后这里会显示每个对象的处理结果）。')
    expect(taskDrawerSource).toContain('本次包含的项目（{n}）')
    expect(taskDrawerSource).toContain('位于面板数据目录内')
    expect(taskDrawerSource).toContain('数据库数据目录不会复制，仍在原位置保留。')
    expect(taskDrawerSource).toContain('隔离目录不会自动删除。')
    expect(taskDrawerSource).toContain('最多显示最后 200 行，已脱敏。')
    expect(taskDrawerSource).toContain('暂无输出。')
    expect(taskDrawerSource).toContain('有项目未成功，可查看逐项结果后回滚到迁移前。')
    expect(taskDrawerSource).toContain('查看后续任务 #{id}')
    expect(columnsSource).toContain("key: 'sha256'")
    expect(columnsSource).toContain("title: t('摘要')")
    expect(taskDrawerSource).toContain('current.snapshot.dir')
    expect(taskDrawerSource).toContain('current.snapshot.fileCount')
    expect(taskDrawerSource).toContain('current.snapshot.totalBytes')
    expect(taskDrawerSource).not.toContain('snapshot.files')
  })

  it('readonly 负空间：后续操作区整区 v-if canManage && actionAreaVisible', () => {
    expect(taskDrawerSource).toContain('v-if="canManage && actionAreaVisible"')
    expect(taskDrawerSource).toContain("current.action === 'apply'")
    expect(taskDrawerSource).toContain("current.action === 'switch_standard'")
    expect(taskDrawerSource).toContain("current.action === 'cleanup'")
  })

  it('迁移回滚确认弹层：三段说明 + 确认回滚 warning + MIG_004/005/006/026 分流', () => {
    expect(taskRollbackSource).toContain("t('回滚到迁移前')")
    expect(taskRollbackSource).toContain('将撤销这次迁移在斗拱面板里的登记和导入')
    expect(taskRollbackSource).toContain('宝塔原来的文件和数据不会被删除。')
    expect(taskRollbackSource).toContain('如果迁移前快照的文件缺失，回滚会被拒绝，不会虚构还原。')
    expect(taskRollbackSource).toContain("t('确认回滚')")
    expect(taskRollbackSource).toContain('type="warning"')
    for (const code of ['MIG_004', 'MIG_005', 'MIG_006', 'MIG_026', 'MIG_023']) {
      expect(taskRollbackSource, code).toContain(`e.is('${code}')`)
    }
    expect(taskRollbackSource).toContain('migMissingFilesOf')
    expect(taskRollbackSource).toContain('查看已成功的回滚任务 #{id}')
  })
})

describe('标准版切换页签（SwitchPane + SwitchApplyModal + SwitchRollbackModal）', () => {
  it('候选表 + 预检计划区 + 刷新 + 派生回滚入口（仅真实字段）', () => {
    expect(switchSource).toContain('标准版切换会把已接管的宝塔装服务换成系统发行版的标准版')
    expect(switchSource).toContain('switchRollbackCandidate')
    expect(switchSource).toContain('loadSwitchTasks')
    expect(switchSource).toContain('{name} · 切换预检')
    expect(switchSource).toContain('预检于 {time}')
    expect(switchSource).toContain('预检有需要人工处理的项，不能自动切换。')
    expect(switchSource).toContain('当前不支持自动切换。')
    expect(switchSource).toContain('当前没有可执行的切换计划。')
    expect(switchSource).toContain("t('标准版切换候选加载失败')")
    expect(switchSource).toContain('还没有已接管的宝塔装服务。先在「迁移预览」完成迁移，再回来查看切换计划。')
    expect(switchSource).toContain('还没有已接管的宝塔装服务。管理员在「迁移预览」完成迁移后，切换计划会显示在这里。')
    expect(switchSource).toContain("t('重新预检')")
  })

  it('readonly 负空间：切换/回滚按钮与弹层仅 canManage；readonly 不调 taskList(action=switch_standard)', () => {
    expect(switchSource).toContain('if (canManage.value) void store.loadSwitchTasks()')
    expect(templateOf(switchSource)).toContain('<template v-if="canManage">')
    expect(switchSource).toContain('v-if="applyBlockReason !== null"')
    expect(columnsSource).toContain('if (deps.canManage && deps.hasRollback(row.service))')
    expect(columnsSource).toContain("t('回滚到宝塔版…')")
    expect(columnsSource).toContain("t('查看切换计划')")
  })

  it('切换确认弹层：计划摘要 + 不做的事 + 失败自动回滚 + MIG_010/011 分流', () => {
    expect(switchApplySource).toContain("t('切换为标准版：{name}', { name: displayName })")
    expect(switchApplySource).toContain('将把 {name} 从宝塔版切换到系统标准版 {target}。切换期间服务会中断（{hint}）。')
    expect(switchApplySource).toContain('不会卸载宝塔，不删除业务数据，不触发环境管理里的「安装后配置就绪」引导，也不批量切换其他服务。')
    expect(switchApplySource).toContain('任一步失败会自动回滚到宝塔版；如果自动回滚也失败，任务会标出失败阶段并提示人工介入。')
    expect(switchApplySource).toContain('执行前会先备份配置与数据（备份失败会中止，不做任何改动）。')
    expect(switchApplySource).toContain("t('确认切换')")
    expect(switchApplySource).toContain("if (e.is('MIG_004'))")
    expect(switchApplySource).toContain("if (e.is('MIG_010') || e.is('MIG_011'))")
    expect(switchApplySource).toContain("emit('previewChanged')")
  })

  it('切换回滚确认弹层：请求体 {service, uninstallStandardPackage?} 缺省不传；MIG_013/014 分流（P1）', () => {
    expect(switchRollbackSource).toContain("t('回滚到宝塔版：{name}', { name: displayName })")
    expect(switchRollbackSource).toContain('同时卸载标准版软件包')
    expect(switchRollbackSource).toContain('不勾选时只停用并解除标准版登记，保留软件包和配置；业务数据不会删除。')
    expect(switchRollbackSource).toContain("t('确认回滚')")
    expect(switchRollbackSource).toContain('...(uninstallStandardPackage.value ? { uninstallStandardPackage: true } : {})')
    expect(switchRollbackSource).toContain("if (e.is('MIG_013'))")
    expect(switchRollbackSource).toContain("if (e.is('MIG_014') || e.is('MIG_006'))")
    expect(switchRollbackSource).toContain("if (e.is('MIG_004'))")
  })
})

describe('宝塔残留清理页签（CleanupPane + CleanupApplyModal + CleanupRestoreModal）', () => {
  it('状态横幅（依赖阻断 / 隔离目录 / 默认保留）+ 受保护对象 + 清理记录', () => {
    expect(cleanupSource).toContain('有未迁移的依赖还在引用宝塔，暂时不能清理')
    expect(cleanupSource).toContain('处理完这些依赖后回到本页点「刷新」。')
    expect(cleanupSource).toContain("t('去迁移预览')")
    expect(cleanupSource).toContain("t('隔离目录不可用，不能清理')")
    expect(cleanupSource).toContain('默认保留宝塔残留：只有勾选项目并输入确认短语后才会执行清理。')
    expect(cleanupSource).toContain('扫描于 {time}')
    expect(cleanupSource).toContain('不会被清理的对象（{n}）')
    expect(cleanupSource).toContain('这些目录可能还被已接管的环境、站点或业务数据使用，清理不会触碰。')
    expect(cleanupSource).toContain('清理记录')
    expect(cleanupSource).toContain('还没有清理任务。')
    expect(cleanupSource).toContain('清理任务成功或部分成功后，只要隔离目录和清理清单还在，就可以在这里发起恢复。')
    expect(cleanupSource).toContain('confirm-phrase="data.confirmPhrase"')
  })

  it('readonly 负空间：无勾选列、无「清理所选…」、无恢复入口与两弹层', () => {
    expect(cleanupSource).toContain('<template v-if="canManage">')
    expect(cleanupSource).toContain('v-if="canManage && data !== null"')
    expect(cleanupSource).toContain("t('清理所选…')")
    expect(columnsSource).toContain("if (deps.canManage && row.rollbackable)")
    expect(columnsSource).toContain("t('恢复宝塔残留…')")
    expect(columnsSource).toContain("t('查看')")
  })

  it('清理强确认弹层：确认短语输入严格比对 confirmPhrase（不预填）+ MIG_016/017/018/025 分流', () => {
    expect(cleanupApplySource).toContain("t('清理宝塔残留')")
    expect(cleanupApplySource).toContain('将停用宝塔面板服务并移除开机自启，然后把下面这些残留移动到隔离目录，不会删除。清理后可以在「清理记录」里恢复。')
    expect(cleanupApplySource).toContain('请输入确认短语「{phrase}」以确认清理')
    expect(cleanupApplySource).toContain("t('在此输入确认短语')")
    expect(cleanupApplySource).toContain('confirmText.value === props.confirmPhrase')
    expect(cleanupApplySource).toContain(':disabled="!canSubmit"')
    expect(cleanupApplySource).toContain("t('确认短语不一致，请重新输入')")
    expect(cleanupApplySource).toContain('focusInput')
    expect(cleanupApplySource).toContain("t('确认清理')")
    for (const code of ['MIG_016', 'MIG_017', 'MIG_018', 'MIG_025', 'MIG_004']) {
      expect(cleanupApplySource, code).toContain(`e.is('${code}')`)
    }
  })

  it('恢复确认弹层：打开前取 cleanupManifest（null/失败 → MIG_020 + 刷新）；全选不传 itemIds；MIG_021 高亮', () => {
    expect(cleanupRestoreSource).toContain("t('恢复宝塔残留')")
    expect(cleanupRestoreSource).toContain('fetchTaskDetailOnce')
    expect(cleanupRestoreSource).toContain("detail.cleanupManifest === null")
    expect(cleanupRestoreSource).toContain('隔离目录或清理清单不可用，无法恢复')
    expect(cleanupRestoreSource).toContain('如果原路径已经被占用或空间不足，恢复会被拒绝并说明，不会覆盖原有文件。')
    expect(cleanupRestoreSource).toContain('allSelected ? {} : { itemIds: [...selectedIds.value] }')
    expect(cleanupRestoreSource).toContain('migItemIdOf')
    expect(cleanupRestoreSource).toContain("t('确认恢复')")
    expect(cleanupRestoreSource).toContain("if (e.is('MIG_020'))")
    expect(cleanupRestoreSource).toContain("if (e.is('MIG_021'))")
    expect(cleanupRestoreSource).toContain('mig-conflict-row')
  })
})

describe('合规扫描（frontend-rules §6 F-01~F-07 增量面）', () => {
  const viewFiles: string[] = []
  for (const file of readdirSync(VIEWS_DIR)) {
    if (file.endsWith('.vue')) viewFiles.push(path.join(VIEWS_DIR, file))
  }
  for (const file of readdirSync(COMPONENTS_DIR)) {
    if (file.endsWith('.vue')) viewFiles.push(path.join(COMPONENTS_DIR, file))
  }

  it('组件清单：index.vue + 12 个局部组件（2 Drawer + 6 确认弹层 + 4 页签）', () => {
    expect(existsSync(path.join(VIEWS_DIR, 'index.vue'))).toBe(true)
    const expected = [
      'PreviewPane.vue',
      'TasksPane.vue',
      'SwitchPane.vue',
      'CleanupPane.vue',
      'ItemDetailDrawer.vue',
      'TaskDetailDrawer.vue',
      'StartApplyModal.vue',
      'TaskRollbackModal.vue',
      'SwitchApplyModal.vue',
      'SwitchRollbackModal.vue',
      'CleanupApplyModal.vue',
      'CleanupRestoreModal.vue'
    ]
    for (const name of expected) {
      expect(existsSync(path.join(COMPONENTS_DIR, name)), name).toBe(true)
    }
    expect(viewFiles).toHaveLength(13)
  })

  it('F-01：所有 .vue 均为 <script setup lang="ts">', () => {
    for (const file of viewFiles) {
      const src = readFileSync(file, 'utf8')
      expect(src, file).toContain('<script setup lang="ts">')
    }
  })

  it('F-02：views/migration 与新增 ts 文件无裸 any', () => {
    const tsFiles = [
      path.join(VIEWS_DIR, 'migrationColumns.ts'),
      path.join(VIEWS_DIR, 'migrationMeta.ts'),
      path.join(FRONTEND_ROOT, 'src/types/migration.ts'),
      path.join(FRONTEND_ROOT, 'src/api/migration.ts'),
      path.join(FRONTEND_ROOT, 'src/stores/migration.ts')
    ]
    // 用拼接构造关键词，避免本测试源码本身被 F-02 grep 命中
    const anyColon = new RegExp(':' + '\\s*' + 'any' + '\\b')
    const anyCast = new RegExp('\\b' + 'as' + '\\s+' + 'any' + '\\b')
    for (const file of [...viewFiles, ...tsFiles]) {
      const src = readFileSync(file, 'utf8')
      expect(src, file).not.toMatch(anyColon)
      expect(src, file).not.toMatch(anyCast)
    }
  })

  it('F-03：views/migration 内无直接 fetch/axios（一切请求走 api 层）', () => {
    for (const file of viewFiles) {
      const src = readFileSync(file, 'utf8')
      expect(src, file).not.toMatch(/\bfetch\(/)
      expect(src, file).not.toMatch(/axios/)
    }
    // 写接口只在弹层调用（api/migration.ts 导出），页面读取只经 store
    expect(apiSource).toContain('export function migrationTaskApply')
    expect(storeSource).not.toContain("from './migration'")
  })

  it('F-04：无其他组件库混入（只用 Naive UI）', () => {
    for (const file of viewFiles) {
      const src = readFileSync(file, 'utf8')
      expect(src, file).not.toMatch(/from '(antd|element-ui|element-plus|ant-design-vue)'/)
    }
  })

  it('F-05：无原生 alert/confirm 弹窗（用 useMessage/useDialog）', () => {
    for (const file of viewFiles) {
      const src = readFileSync(file, 'utf8')
      expect(src, file).not.toMatch(/(^|\W)(alert|confirm)\(/)
    }
  })

  it('ts 常量/助手：选项表与空值呈现（migrationMeta）', () => {
    expect(categoryOptions).toHaveLength(5)
    expect(categoryOptions[0].value).toBe('')
    expect(feasibilityOptions).toHaveLength(4)
    expect(processedOptions).toHaveLength(3)
    expect(taskActionOptions).toHaveLength(7)
    expect(taskStatusOptions).toHaveLength(6)
    expect(processedFromFilter('true')).toBe(true)
    expect(processedFromFilter('false')).toBe(false)
    expect(processedFromFilter('')).toBeUndefined()
    expect(textOrDash(null)).toBe('—')
    expect(textOrDash('')).toBe('—')
    expect(textOrDash('x')).toBe('x')
    expect(metaSource).toContain("'全部类别'")
    expect(metaSource).toContain("'全部判定'")
    expect(metaSource).toContain("'全部动作'")
    expect(metaSource).toContain("'全部状态'")
  })

  it('轮询纪律：store 使用 MIGRATION_POLL_INTERVAL_MS（2s）常量且 onUnmounted 由页面清理', () => {
    expect(storeSource).toContain('MIGRATION_POLL_INTERVAL_MS')
    expect(storeSource).toContain('setInterval')
    expect(storeSource).toContain('clearInterval')
    expect(typesSource).toContain('export const MIGRATION_POLL_INTERVAL_MS = 2000')
  })
})
