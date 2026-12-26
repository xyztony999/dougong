/**
 * server-security api 层契约断言（server-security-frontend-contract.md §5 / server-security-api.md §3.5）：
 * - 41 个函数与 41 个接口（读 15 GET + 写 26 POST）逐一对应，路径为三段式 /security/{resource}/{action}；
 * - 所有函数经 http.ts request 发出（无直接 fetch / axios），POST 由 request 统一注入 CSRF；
 * - securityTaskDetail 第二参 opts.silent 透传 request 的 silent 选项。
 */
import { describe, expect, it } from 'vitest'
import apiSource from '@/api/security.ts?raw'

interface Endpoint {
  fn: string
  method: 'GET' | 'POST'
  path: string
}

const ENDPOINTS: Endpoint[] = [
  // 读 15 GET
  { fn: 'securityTaskList', method: 'GET', path: '/security/task/list' },
  { fn: 'securityTaskDetail', method: 'GET', path: '/security/task/detail' },
  { fn: 'securitySshStatus', method: 'GET', path: '/security/ssh/status' },
  { fn: 'securitySshConfig', method: 'GET', path: '/security/ssh/config' },
  { fn: 'securitySshKeyList', method: 'GET', path: '/security/ssh-key/list' },
  { fn: 'securityFail2banStatus', method: 'GET', path: '/security/fail2ban/status' },
  { fn: 'securityFail2banLogs', method: 'GET', path: '/security/fail2ban/logs' },
  { fn: 'securityJailGet', method: 'GET', path: '/security/jail/get' },
  { fn: 'securityBanList', method: 'GET', path: '/security/ban/list' },
  { fn: 'securityUserList', method: 'GET', path: '/security/user/list' },
  { fn: 'securityUserDetail', method: 'GET', path: '/security/user/detail' },
  { fn: 'securityGroupList', method: 'GET', path: '/security/group/list' },
  { fn: 'securitySudoList', method: 'GET', path: '/security/sudo/list' },
  { fn: 'securityCheckScan', method: 'GET', path: '/security/check/scan' },
  { fn: 'securityUpdateList', method: 'GET', path: '/security/update/list' },
  // 写 26 POST
  { fn: 'securitySshUpdate', method: 'POST', path: '/security/ssh/update' },
  { fn: 'securitySshKeyAdd', method: 'POST', path: '/security/ssh-key/add' },
  { fn: 'securitySshKeyDelete', method: 'POST', path: '/security/ssh-key/delete' },
  { fn: 'securitySshKeyFixPermissions', method: 'POST', path: '/security/ssh-key/fix-permissions' },
  { fn: 'securityFail2banInstall', method: 'POST', path: '/security/fail2ban/install' },
  { fn: 'securityFail2banStart', method: 'POST', path: '/security/fail2ban/start' },
  { fn: 'securityFail2banStop', method: 'POST', path: '/security/fail2ban/stop' },
  { fn: 'securityFail2banRestart', method: 'POST', path: '/security/fail2ban/restart' },
  { fn: 'securityFail2banEnable', method: 'POST', path: '/security/fail2ban/enable' },
  { fn: 'securityFail2banDisable', method: 'POST', path: '/security/fail2ban/disable' },
  { fn: 'securityJailUpdate', method: 'POST', path: '/security/jail/update' },
  { fn: 'securityBanUnban', method: 'POST', path: '/security/ban/unban' },
  { fn: 'securityUserCreate', method: 'POST', path: '/security/user/create' },
  { fn: 'securityUserDelete', method: 'POST', path: '/security/user/delete' },
  { fn: 'securityUserLock', method: 'POST', path: '/security/user/lock' },
  { fn: 'securityUserUnlock', method: 'POST', path: '/security/user/unlock' },
  { fn: 'securityUserResetPassword', method: 'POST', path: '/security/user/reset-password' },
  { fn: 'securityGroupCreate', method: 'POST', path: '/security/group/create' },
  { fn: 'securityGroupDelete', method: 'POST', path: '/security/group/delete' },
  { fn: 'securityGroupAddMember', method: 'POST', path: '/security/group/add-member' },
  { fn: 'securityGroupRemoveMember', method: 'POST', path: '/security/group/remove-member' },
  { fn: 'securitySudoSave', method: 'POST', path: '/security/sudo/save' },
  { fn: 'securitySudoDelete', method: 'POST', path: '/security/sudo/delete' },
  { fn: 'securityCheckFix', method: 'POST', path: '/security/check/fix' },
  { fn: 'securityUpdateRefresh', method: 'POST', path: '/security/update/refresh' },
  { fn: 'securityUpdateInstall', method: 'POST', path: '/security/update/install' }
]

describe('api/security.ts：41 个函数与 41 个接口一一对应（S7）', () => {
  it('恰好 41 个端点：读 15 GET + 写 26 POST', () => {
    expect(ENDPOINTS).toHaveLength(41)
    expect(ENDPOINTS.filter((e) => e.method === 'GET')).toHaveLength(15)
    expect(ENDPOINTS.filter((e) => e.method === 'POST')).toHaveLength(26)
  })

  it('41 个函数名全部导出（与 PageSpec 第 2 节 Action 名逐字一致）', () => {
    for (const ep of ENDPOINTS) {
      expect(apiSource, ep.fn).toContain(`export function ${ep.fn}(`)
    }
    const exported = apiSource.match(/export function ([A-Za-z0-9_]+)\(/g) ?? []
    expect(exported).toHaveLength(41)
  })

  it('41 个路径全部在 api 层出现且恰好 41 个 /security/ 路径', () => {
    for (const ep of ENDPOINTS) {
      expect(apiSource, ep.path).toContain(`'${ep.path}'`)
    }
    const found = apiSource.match(/'\/security\/[a-z0-9-]+\/[a-z0-9-]+'/g) ?? []
    expect(found).toHaveLength(41)
    expect(new Set(found).size).toBe(41)
  })

  it('写接口全部显式 method POST；读接口无 method', () => {
    const posts = apiSource.match(/method: 'POST'/g) ?? []
    expect(posts).toHaveLength(26)
    expect(apiSource.match(/method: 'GET'/g) ?? []).toHaveLength(0)
  })

  it('统一经 request 发出，不直接 fetch / 不自定义 headers', () => {
    expect(apiSource).toContain("import { request } from './http'")
    expect(apiSource).not.toContain('fetch(')
    expect(apiSource).not.toContain('axios')
    expect(apiSource).not.toContain('headers')
  })

  it('securityTaskDetail：taskId 走 query + opts.silent 透传（2s 轮询静默）', () => {
    expect(apiSource).toContain("request<SecurityTaskDetail>('/security/task/detail', {")
    expect(apiSource).toContain('query: { taskId }')
    expect(apiSource).toContain('silent: opts?.silent')
  })
})
