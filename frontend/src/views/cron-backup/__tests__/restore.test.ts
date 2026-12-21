/**
 * v0.8.1 B1 备份自动还原入口可达性测试（源码断言，panel-core sessionActions.test.ts 先例）——
 * PageSpec admin/readonly cron-backup v1.4 / api-cron-backup.md v2.4：
 * 新增的用户可见动作逐环断言「触发 → 确认层 → 提交函数 → 前端 API 函数 → 接口地址」在代码里真实连通：
 *
 *   ① 还原完整链路：执行详情（restorable）→「还原此备份」→ 页面关闭执行详情并打开向导 → 预览（阻断项 / 提醒项 / 选源）
 *      → 输入执行记录编号强确认 → restoreExecute → POST /cron/backup-restore/execute → 切 Tab 高亮
 *   ② 还原记录 Tab：筛选五控件 ↔ api list query；列含方式 / 源结果 / 快照
 *   ③ 还原详情 Drawer：逐源结果 + 恢复前快照；回退确认须输入还原记录编号；删除快照经 NPopconfirm 且说明「删除后无法回退」
 *   ④ readonly 负空间：无「还原此备份」入口、无向导宿主、无回退 / 删除快照入口（写入口一律不渲染而非禁用）
 *   ⑤ 用户可见文案不含内部术语（预检 / 幂等 / 聚合 / 落点 / 回显），无感叹号堆叠与 emoji
 *
 * 后端路由注册的跨层断言留待集成阶段（后端代理并行开发中，本文件只断言前端）。
 */
import { describe, expect, it } from 'vitest'
import apiSource from '@/api/cron.ts?raw'
import typesSource from '@/types/cron.ts?raw'
import pageSource from '../backup/index.vue?raw'
import runDetailSource from '../components/RunDetailDrawer.vue?raw'
import wizardSource from '../components/RestoreWizard.vue?raw'
import detailSource from '../components/RestoreDetailDrawer.vue?raw'

/** 取源码中某函数体（从 function 定义起，到下一个顶层 function / 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.search(new RegExp(`(?:async )?function ${name}\\(`))
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:export )?(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

/** 模板段（去注释，避免注释里的词被当成渲染内容） */
function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

describe('① api 层：还原六接口与 api v2.4 §4.4.4 一一对应（S7，无虚构接口）', () => {
  it('读三接口：preview（GET，admin）/ list（GET）/ detail（GET）；写三接口：execute / rollback / snapshot-delete（POST + body）', () => {
    expect(bodyOf(apiSource, 'restorePreview')).toContain("'/cron/backup-restore/preview'")
    expect(bodyOf(apiSource, 'restorePreview')).not.toContain("method: 'POST'")
    expect(bodyOf(apiSource, 'restoreList')).toContain("'/cron/backup-restore/list'")
    expect(bodyOf(apiSource, 'restoreDetail')).toContain("'/cron/backup-restore/detail'")
    for (const [fn, path] of [
      ['restoreExecute', '/cron/backup-restore/execute'],
      ['restoreRollback', '/cron/backup-restore/rollback'],
      ['restoreSnapshotDelete', '/cron/backup-restore/snapshot-delete']
    ] as const) {
      const body = bodyOf(apiSource, fn)
      expect(body, fn).toContain(`'${path}'`)
      expect(body, fn).toContain("method: 'POST'")
      expect(body, fn).toContain('body: req')
    }
  })

  it('list query 一一对应：jobId / runId / status / rollbackOnly / from / to / page / pageSize', () => {
    const body = bodyOf(apiSource, 'restoreList')
    for (const key of ['jobId', 'runId', 'status', 'rollbackOnly', 'from', 'to', 'page', 'pageSize']) {
      expect(body, key).toContain(`${key}: q.${key}`)
    }
  })

  it('run detail additive：restorable / restoreCount；错误文案 CB_010~015 入表', () => {
    expect(typesSource).toContain('restorable?: boolean')
    expect(typesSource).toContain('restoreCount?: number')
    for (const code of ['CB_010', 'CB_011', 'CB_012', 'CB_013', 'CB_014', 'CB_015']) {
      expect(typesSource, code).toContain(`${code}:`)
    }
  })
})

describe('② 执行详情 Drawer：还原入口（restorable 驱动）与「已还原 n 次」链接', () => {
  it('入口仅 admin + status=success + restorable=true；rsync 目标灰字说明；旧「面板暂不提供还原」提示已删除', () => {
    const start = runDetailSource.indexOf('const canRestore')
    expect(start).toBeGreaterThan(-1)
    const can = runDetailSource.slice(start, start + 400)
    expect(can).toContain('authStore.isAdmin')
    expect(can).toContain("detail.value.status === 'success'")
    expect(can).toContain('detail.value.restorable === true')
    const tpl = templateOf(runDetailSource)
    expect(tpl).toContain('v-if="canRestore"')
    expect(tpl).toContain("t('还原此备份')")
    expect(tpl).toContain('v-else-if="restoreUnsupported"')
    expect(tpl).toContain('远程 rsync 目标的备份不支持在面板内还原')
    expect(tpl).toContain("t('已还原 {count} 次 · 查看记录'")
    expect(runDetailSource).not.toContain('面板暂不提供还原')
    expect(runDetailSource).toContain('MongoDB 归档为 mongorestore 格式')
  })

  it('触发只发事件不带请求（页面负责关闭执行详情并打开向导）：emit restore / view-restores', () => {
    expect(bodyOf(runDetailSource, 'onRestore')).toContain("emit('restore'")
    expect(bodyOf(runDetailSource, 'onViewRestores')).toContain("emit('view-restores'")
    expect(runDetailSource).not.toContain('restoreExecute(')
  })
})

describe('③ 页面编排：关闭执行详情 → 向导；受理成功 → 切「还原记录」Tab 重拉并高亮；查看记录 → 预填筛选', () => {
  it('三事件处理函数逐环连通', () => {
    const start = bodyOf(pageSource, 'onStartRestore')
    expect(start).toContain('store.closeRunDrawer()')
    expect(start).toContain('store.openRestoreWizard(payload.runId, payload.jobName, payload.startedAt)')
    const started = bodyOf(pageSource, 'onRestoreStarted')
    expect(started).toContain("activeTab.value = 'restores'")
    expect(started).toContain('store.loadRestores()')
    expect(started).toContain('store.markRestoreHighlight(restoreRunId)')
    const view = bodyOf(pageSource, 'onViewRestores')
    expect(view).toContain("activeTab.value = 'restores'")
    expect(view).toContain('store.setRestoreFilter({ runId })')
    const tpl = templateOf(pageSource)
    expect(tpl).toContain('@restore="onStartRestore"')
    expect(tpl).toContain('@view-restores="onViewRestores"')
    expect(tpl).toContain('@started="onRestoreStarted"')
  })

  it('备份页扩为三 Tab：还原记录筛选五控件 + 分页表格；向导宿主仅 admin，详情 Drawer 两角色', () => {
    const tpl = templateOf(pageSource)
    expect(tpl).toContain('<n-tab-pane name="restores" :tab="t(\'还原记录\')">')
    for (const model of ['restoreJobIdFilter', 'restoreStatusFilter', 'restoreRunIdFilter', 'restoreRollbackOnly', 'restoreRange']) {
      expect(tpl, model).toContain(model)
    }
    expect(tpl).toContain('<n-checkbox v-model:checked="restoreRollbackOnly">{{ t(\'仅看回退\') }}</n-checkbox>')
    expect(tpl).toContain(':placeholder="t(\'来源执行记录编号\')"')
    expect(tpl).toContain(':data="store.restoreItems"')
    expect(tpl).toContain(':pagination="restorePagination"')
    expect(tpl).toContain("t('暂无还原记录')")
    expect(tpl).toMatch(/<restore-wizard v-if="authStore\.isAdmin" @started="onRestoreStarted" \/>/)
    expect(tpl).toMatch(/<restore-detail-drawer v-model:show="store\.restoreDrawerVisible" \/>/)
    // 列：方式 / 发起人 / 源结果 / 快照
    for (const title of ["t('方式')", "t('发起人')", "t('源结果')", "t('快照')", "t('来源执行')", "t('编号')"]) {
      expect(pageSource, title).toContain(`title: ${title}`)
    }
  })
})

describe('④ 还原向导：预览 → 选源 → 输入执行记录编号强确认 → restoreExecute', () => {
  it('两步 NSteps；阻断项禁用「下一步」并给「重新检查」；提醒项可继续', () => {
    const tpl = templateOf(wizardSource)
    expect(tpl).toContain('<n-steps :current="wizard.step" size="small"')
    expect(tpl).toContain("t('预览与选择')")
    expect(tpl).toContain("t('确认并开始')")
    expect(tpl).toContain('v-if="!preview.restorable" type="error"')
    expect(tpl).toContain("t('重新检查')")
    expect(tpl).toContain(':disabled="!canNext || submitting"')
    const start = wizardSource.indexOf('const canNext')
    expect(start).toBeGreaterThan(-1)
    const canNext = wizardSource.slice(start, start + 300)
    expect(canNext).toContain('preview.value.restorable')
    expect(canNext).toContain('selectedCount.value > 0')
    // 产物或原位置不可用的行勾选禁用
    expect(wizardSource).toContain('disabled: (row) => !restoreSourceSelectable(row)')
  })

  it('强确认：输入匹配才可点「开始还原」；不提供「不再询问」；提交带 confirmRunId，全选时省略 sources', () => {
    const tpl = templateOf(wizardSource)
    expect(tpl).toContain(':disabled="!confirmMatched || submitting"')
    expect(tpl).toContain("t('输入执行记录编号 #{id}'")
    // 强确认不提供「不再询问」（api D-21）——模板内不得出现
    expect(tpl).not.toContain('不再询问')
    const submit = bodyOf(wizardSource, 'onStart')
    expect(submit).toContain('confirmIdMatches(w.confirmInput, w.runId)')
    expect(submit).toContain('restoreExecute({')
    expect(submit).toContain('runId: w.runId')
    expect(submit).toContain('confirmRunId: w.runId')
    expect(submit).toContain('...(allSelected.value ? {} : { sources: w.selectedSourceIds })')
    expect(submit).toContain("emit('started', restoreRunId)")
    expect(submit).toContain("message.success(t('已开始还原（还原记录 #{id}）'")
  })

  it('错误处置：CB_012 字段错误（不关闭）；CB_013/CB_015 → 回 step 1 重拉预检；CB_007/CB_011 → 关闭向导', () => {
    const submit = bodyOf(wizardSource, 'onStart')
    expect(submit).toContain("if (e.is('CB_012'))")
    expect(submit).toContain("restoreConfirmMismatchText('execute')")
    expect(submit).toContain("e.is('CB_013') || e.is('CB_015')")
    expect(submit).toContain('onRecheck()')
    expect(submit).toContain("e.is('CB_007') || e.is('CB_011')")
    expect(submit).toContain('store.closeRestoreWizard()')
    // 向导关闭即丢弃预览（预检结论不缓存）：store 侧 openRestoreWizard 每次重建
    expect(wizardSource).toContain('store.setRestoreSelectedIds(keys)')
  })
})

describe('⑤ 还原详情 Drawer 与回退确认 Modal', () => {
  it('逐源结果表：序号 / 源 / 产物 / 状态 / 原因 + 展开快照信息与恢复去向；running 5s 轮询', () => {
    const tpl = templateOf(detailSource)
    for (const title of ["t('序号')", "t('源')", "t('产物')", "t('状态')", "t('原因')"]) {
      expect(detailSource, title).toContain(`title: ${title}`)
    }
    expect(detailSource).toContain("{ type: 'expand', renderExpand }")
    expect(bodyOf(detailSource, 'restoreTargetText')).toContain("t('恢复到原路径 {path}'")
    expect(bodyOf(detailSource, 'restoreTargetText')).toContain("t('导入到原实例原库 {target}'")
    expect(detailSource).toContain('const POLL_MS = 5_000')
    expect(tpl).toContain("t('每 5 秒自动刷新')")
    expect(tpl).toContain("t('部分源未能还原。已还原的源不会自动撤回，请逐源查看原因')")
    expect(tpl).toContain("t('还原失败：{reason}'")
  })

  it('恢复前快照：canRollback 驱动「回退到还原前」；删除快照经 NPopconfirm 且说明删除后无法回退；running 不渲染写入口', () => {
    const tpl = templateOf(detailSource)
    expect(tpl).toContain('v-if="detail.canRollback"')
    expect(tpl).toContain("t('回退到还原前')")
    expect(tpl).toContain('<n-popconfirm')
    expect(tpl).toContain('@positive-click="onDeleteSnapshot"')
    expect(tpl).toContain('删除后该记录将无法回退。确认删除？')
    expect(tpl).toContain("t('删除快照')")
    expect(tpl).toContain('v-if="availableSnapshots.length > 0"')
    expect(tpl).toContain('<div v-if="running" class="meta">')
    expect(tpl).toContain("t('没有可用的恢复前快照')")
  })

  it('回退确认：输入要回退的还原记录编号匹配才可点；提交 confirmRestoreRunId；CB_012 字段错误 / CB_014 关 Modal 重拉 / CB_013 保留', () => {
    const tpl = templateOf(detailSource)
    expect(tpl).toContain(':disabled="!rollbackMatched || rollbackBusy"')
    expect(tpl).toContain("t('输入要回退的还原记录编号 #{id}'")
    expect(tpl).toContain('不可逐源选择')
    expect(tpl).not.toContain('不再询问')
    const submit = bodyOf(detailSource, 'onConfirmRollback')
    expect(submit).toContain('restoreRollback({')
    expect(submit).toContain('restoreRunId: d.id')
    expect(submit).toContain('confirmRestoreRunId: d.id')
    expect(submit).toContain("restoreConfirmMismatchText('rollback')")
    expect(submit).toContain("e.is('CB_014')")
    expect(submit).toContain('store.closeRestoreRollback()')
    expect(submit).toContain('store.loadRestoreDetail()')
    expect(submit).toContain("e.is('CB_013') || e.is('CB_010')")
    expect(bodyOf(detailSource, 'onDeleteSnapshot')).toContain("message.info(t('没有可删除的快照'))")
  })
})

describe('⑥ readonly 负空间（readonly PageSpec v1.2）与文案卫生', () => {
  it('写入口一律按 isAdmin 分支不渲染：还原入口 / 向导宿主 / 回退与删除快照', () => {
    expect(runDetailSource).toMatch(/authStore\.isAdmin &&[\s\S]{0,200}detail\.value\.restorable === true/)
    expect(templateOf(pageSource)).toContain('<restore-wizard v-if="authStore.isAdmin"')
    const tpl = templateOf(detailSource)
    expect(tpl).toContain('<div v-if="authStore.isAdmin" class="snapshot-actions">')
    // 回退 Modal 在 Drawer 组件内，按钮不渲染即无入口
    expect(bodyOf(detailSource, 'openRollback')).not.toContain('authStore')
  })

  it('用户可见文案：无内部术语、无感叹号堆叠、无 emoji（PageSpec 第 8 节 #23）', () => {
    const templateText = [templateOf(wizardSource), templateOf(detailSource), templateOf(runDetailSource)].join('\n')
    for (const term of ['预检', '幂等', '聚合根', '落点', '回显', '暂存', '守护进程']) {
      expect(templateText, term).not.toContain(term)
    }
    for (const src of [wizardSource, detailSource]) {
      expect(src).not.toMatch(/[\u{1F300}-\u{1FAFF}]/u)
    }
    expect(templateText.match(/！/g) ?? []).toHaveLength(0)
  })
})
