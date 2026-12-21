/**
 * v0.7 account-auth B5/E1 增量入口可达性测试（源码断言，site-mgmt remove-entry.test.ts 先例）——
 * 每个增量交互逐环断言「触发 → 处理函数 → 前端 API 函数 → 接口地址」在代码里真实连通，
 * 缺任一环即失败：
 *
 *   ① 用户名失焦查重（B5①）：输入框 blur → onUsernameBlur（非空+格式通过+值变化才查、
 *      提交意图跳过）→ runCheck → userCheck → GET /auth/user/check；taken 禁用确定、
 *      AUTH_011 兜底内联、错误码不出现在用户面文案
 *   ② 会话来源悬浮（B5②）：userAgent 下发 → NTooltip 悬浮原值；null 不渲染悬浮
 *   ③ TOTP 绑定时间（B5③）：userList.totpConfirmedAt → 本地时区展示；null 不显示
 *   ④ 审计动作码字典：tooltip 仅字典内码渲染；筛选 NSelect filterable+tag（表外码可自由输入）
 *   ⑤ 登录页限流倒计时（E1）：RATE_LIMITED scope=auth → NAlert 倒计时、全部登录提交入口禁用
 *   ⑥ 恢复码剩余数量查询路径：GET /auth/recovery-codes/count（旧两段式路径不留）
 *
 * 确认类按钮不自带执行；一次点击只发一个写请求（查重为 GET 只读探测、不落审计）。
 */
import { describe, expect, it } from 'vitest'
import createModalSource from '../user-list/components/UserCreateModal.vue?raw'
import sessionListSource from '../session-list/index.vue?raw'
import profileSource from '../profile/index.vue?raw'
import auditListSource from '../audit-log-list/index.vue?raw'
import auditModalSource from '../audit-log-list/components/AuditDetailModal.vue?raw'
import loginSource from '../login/index.vue?raw'
import apiSource from '@/api/auth.ts?raw'
import typesSource from '@/types/auth.ts?raw'
import enumsSource from '@/types/enums.ts?raw'

/** 取源码中某函数体（从 function 定义起，到下一个顶层 function〔含 export/async 前缀〕/ 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.search(new RegExp(`(?:async )?function ${name}\\(`))
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:export )?(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

describe('① 用户名失焦查重（B5①，api D-11）', () => {
  it('接口：userCheck 为 GET /auth/user/check（无 CSRF、无 POST），query 带 username', () => {
    const api = bodyOf(apiSource, 'userCheck')
    expect(api).toContain("'/auth/user/check'")
    expect(api).toContain('query: { username: req.username }')
    expect(api).not.toContain("method: 'POST'")
  })

  it('触发环：输入框 @blur → onUsernameBlur；提交意图（mousedown）或提交期间跳过失焦查重', () => {
    expect(createModalSource).toContain('@blur="onUsernameBlur"')
    expect(createModalSource).toContain('@mousedown="markSubmitIntent"')
    const blur = bodyOf(createModalSource, 'onUsernameBlur')
    expect(blur).toContain('submitIntended.value || saving.value')
    expect(blur).toContain('usernameCheckTrigger(current, lastChecked.value)')
  })

  it('触发条件纯函数接线：值非空 + 格式预检通过 + 与上次查询值不同（输入过程不查询）', () => {
    expect(typesSource).toMatch(/export function usernameCheckTrigger\(/)
    expect(typesSource).toContain('current !== \'\' && USERNAME_PATTERN.test(current) && current !== lastChecked')
  })

  it('请求环：runCheck → userCheck → 竞态丢弃（只认与当前值一致的结论）', () => {
    const run = bodyOf(createModalSource, 'runCheck')
    expect(run).toContain('userCheck(')
    expect(run).toContain('usernameCheckConclusion(form.value.username, checked, data.available)')
    expect(run).toContain('if (conclusion === null) return')
  })

  it('反馈三态：checking 转圈后缀 / available 绿对勾 / taken 内联红字并禁用确定；失败不显示结论', () => {
    expect(createModalSource).toMatch(/<n-spin v-if="checkState === 'checking'" :size="14" \/>/)
    expect(createModalSource).toMatch(/v-else-if="checkState === 'available'"/)
    expect(createModalSource).toContain(':component="CheckmarkOutline"')
    expect(createModalSource).toContain(':color="themeVars.successColor"')
    expect(createModalSource).toContain("'用户名已被使用'")
    expect(createModalSource).toMatch(/:disabled="usernameTaken"/)
    expect(createModalSource).toContain("'用户名已存在'")
  })

  it('文案卫生：用户面提示不含错误码字样（AUTH_011 只出现在代码判断里）', () => {
    expect(createModalSource).not.toContain('已存在（AUTH')
    expect(createModalSource).not.toContain('已被使用（AUTH')
    expect(createModalSource).not.toContain('（AUTH_011）')
  })

  it('编辑清结论：修改用户名后清掉查重结论与行内提示（watch），重新失焦再查', () => {
    expect(createModalSource).toMatch(/watch\(\s*\(\) => form\.value\.username/)
    expect(createModalSource).toContain('checkState.value = \'idle\'')
    expect(createModalSource).toContain('usernameFeedback.value = null')
  })
})

describe('② 会话来源悬浮（B5②，api D-12）', () => {
  it('类型：SessionListItem +userAgent: string | null', () => {
    expect(typesSource).toMatch(/userAgent: string \| null/)
  })

  it('渲染环：来源列 NTooltip 悬浮 userAgent 原文；null/空串仅显示地址（不渲染悬浮）', () => {
    expect(sessionListSource).toContain('NTooltip')
    const render = sessionListSource.slice(sessionListSource.indexOf("title: t('来源')"), sessionListSource.indexOf("title: t('标记')"))
    expect(render).toContain("row.userAgent === null || row.userAgent === ''")
    expect(render).toContain('default: () => row.userAgent')
  })

  it('readonly 同视图：来源列在 base 列定义（admin 判断之前），两角色一致可见', () => {
    const baseIdx = sessionListSource.indexOf('const base: DataTableColumns<SessionListItem>')
    const adminIdx = sessionListSource.indexOf('if (authStore.isAdmin) {')
    const srcIdx = sessionListSource.indexOf("title: t('来源')")
    expect(baseIdx).toBeGreaterThanOrEqual(0)
    expect(srcIdx).toBeGreaterThan(baseIdx)
    expect(srcIdx).toBeLessThan(adminIdx)
  })
})

describe('③ TOTP 绑定时间（B5③，api D-12）', () => {
  it('类型：UserListItem +totpConfirmedAt: string | null', () => {
    expect(typesSource).toMatch(/totpConfirmedAt: string \| null/)
  })

  it('数据环：loadTotpStatus 经 userList 匹配自身 id，同时取 totpEnabled 与 totpConfirmedAt', () => {
    const load = bodyOf(profileSource, 'loadTotpStatus')
    expect(load).toContain('userList()')
    expect(load).toContain('data.items.find((u) => u.id === selfId)')
    expect(load).toContain('totpConfirmedAt.value = self?.totpConfirmedAt ?? null')
  })

  it('展示环：已启用时绑定时间本地时区展示；null 不显示（不虚构）', () => {
    expect(profileSource).toContain('v-if="totpConfirmedAt !== null"')
    expect(profileSource).toContain('绑定时间：')
    expect(profileSource).toContain("t('绑定时间：{time}', { time: formatDateTime(totpConfirmedAt) })")
  })

  it('联动：绑定成功后重新拉取取得绑定时间；解绑后清空', () => {
    const enabled = bodyOf(profileSource, 'onTotpEnabled')
    expect(enabled).toContain('void loadTotpStatus()')
    const disabled = bodyOf(profileSource, 'onTotpDisabled')
    expect(disabled).toContain('totpConfirmedAt.value = null')
  })
})

describe('④ 审计动作码字典（W-01：tooltip 同源 + 筛选 filterable+tag）', () => {
  it('字典：enums.ts 为唯一数据源，标注 api-account-auth.md v2.12 §3.4（v0.7.0 补发 W-06：170→173；v0.7.1 包与扩展管理：173→177；v0.8.1 B1 三模块 19 码：180→199；v0.8.1 B2 三模块 13 码：199→212；v0.8.1 B3 9 码→221；v0.8.1 B4 16 码→237，指针随字典版本）', () => {
    expect(enumsSource).toContain('api-account-auth.md v2.12 §3.4')
    expect(enumsSource).toMatch(/export const AUDIT_ACTION_TEXT: Readonly<Record<string, string>>/)
  })

  it('列 tooltip：字典内码渲染 NTooltip 释义；表外码原样显示动作码、不出 tooltip、不虚构', () => {
    const col = auditListSource.slice(auditListSource.indexOf("title: t('动作')"), auditListSource.indexOf("title: t('对象')"))
    expect(col).toContain('if (label === undefined) return h(\'span\', { class: \'mono\' }, row.action)')
    expect(col).toContain('default: () => label')
  })

  it('筛选项：字典全量作建议项（label=释义、value=码），NSelect filterable + tag', () => {
    const select = auditListSource.slice(
      auditListSource.indexOf(":label=\"t('动作')\""),
      auditListSource.indexOf(":label=\"t('对象类型')\"")
    )
    expect(select).toMatch(/:filter="matchActionOption"/)
    expect(select).toMatch(/filterable/)
    expect(select).toMatch(/\n\s+tag\b/)
    expect(auditListSource).toMatch(/Object\.entries\(AUDIT_ACTION_TEXT\)\.map\(\(\[value, label\]\) => \(\{\s*label,\s*value\s*\}\)\)/)
  })

  it('筛选匹配：输入按释义或动作码双匹配（输入往往是码、建议项是释义）', () => {
    const filter = bodyOf(auditListSource, 'matchActionOption')
    expect(filter).toContain("option.label.toLowerCase().includes(input)")
    expect(filter).toContain("option.value.toLowerCase().includes(input)")
  })

  it('详情弹窗：字典内码=释义（码）；表外码原样（不再重复显示「码（码）」）', () => {
    expect(auditModalSource).toContain('label === undefined ? props.item.action :')
    expect(auditModalSource).toContain('{{ actionText }}')
    expect(auditModalSource).not.toContain('AUDIT_ACTION_TEXT[item.action] ?? item.action')
  })
})

describe('⑤ 登录页限流倒计时（E1，PageSpec 5.2）', () => {
  it('分流：仅 RATE_LIMITED 且 scope=auth 由页面处理（scope=global 留给拦截器）', () => {
    const handler = bodyOf(loginSource, 'handleRateLimited')
    expect(handler).toContain("!e.is('RATE_LIMITED')")
    expect(handler).toContain("rateLimitedScope(e.data) !== 'auth'")
    expect(handler).toContain('extractRetryAfterSeconds(e.data)')
  })

  it('提示：页面级 NAlert warning 倒计时文案，与账户锁定文案（AUTH_004 mm:ss）可区分', () => {
    expect(loginSource).toContain('type="warning"')
    expect(loginSource).toContain('尝试次数过多，请在')
    expect(loginSource).toContain('账户已锁定（')
    expect(loginSource).not.toContain('账户已锁定，请在')
  })

  it('提交入口禁用矩阵：六个提交按钮全部 :disabled="locked || rateLimited"', () => {
    const hits = loginSource.split(':disabled="locked || rateLimited"').length - 1
    expect(hits, '密码登录×3〔tab/无passkey回退/二步动态码〕+ passkey 登录 + passkey 二因素 + 恢复码登录').toBe(6)
  })

  it('回车不提交：onKeyEnter 在访问频次等待期直接返回；各提交函数早退守卫含 rateLimited', () => {
    const enter = bodyOf(loginSource, 'onKeyEnter')
    expect(enter).toContain('if (rateLimited.value) return')
    for (const fn of ['onSubmit', 'onPasskeyLogin', 'onPasskeyVerify', 'onRecoveryLogin']) {
      expect(bodyOf(loginSource, fn), fn).toContain('rateLimited.value')
    }
  })

  it('四个提交链路均接 RATE_LIMITED 分流（login/totp-verify、login-begin/finish、passkey-verify、recovery-login）', () => {
    const hits = loginSource.split('handleRateLimited(e)) return').length - 1
    expect(hits).toBe(4)
  })

  it('到 0 自动恢复：定时器清理（onUnmounted）且不清 submitting 之外的状态；不自动重试（无定时重发）', () => {
    expect(loginSource).toContain('stopRetryCountdown()')
    expect(bodyOf(loginSource, 'startRetryCountdown')).toContain('setInterval')
    // 不自动重试：等待期结束后没有任何自动发起登录的代码（submit 只由事件触发）
    expect(loginSource).not.toMatch(/setTimeout\([^)]*onSubmit/)
    expect(loginSource).not.toMatch(/setTimeout\([^)]*onPasskey/)
  })
})

describe('⑥ 恢复码剩余数量查询路径（v2.2 订正）', () => {
  it('recoveryCount 改三段式 GET /auth/recovery-codes/count；旧两段式路径不留', () => {
    const api = bodyOf(apiSource, 'recoveryCount')
    expect(api).toContain("'/auth/recovery-codes/count'")
    expect(apiSource).not.toContain("'/auth/recovery-codes'")
    expect(apiSource).toContain("'/auth/recovery-codes/generate'")
  })

  it('调用方 RecoveryCard 无需改动：仍调 recoveryCount()、data.remaining', () => {
    expect(apiSource).toContain('Promise<RecoveryCountData>')
  })
})
