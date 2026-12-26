/**
 * server-security api 层 —— 41 个接口与 server-security-api.md v1.0 / server-security-frontend-contract.md §5
 * 一一对应（S7：读 15 GET 两角色 `security.view` + 写 26 POST admin `security.manage`；无虚构接口）。
 *
 * 约定：
 * - 唯一请求出口 = http.ts 的 request（页面 views/security 不直接 fetch）；POST 的 X-CSRF-Token 由 http.ts 统一注入。
 * - 路径为三段式 `/security/{resource}/{action}`（D-01，项目级裁剪无 /api/v1 前缀）。
 * - 函数名与 PageSpec 第 2 节 Action 名 / api §3.5 函数名逐字一致。
 * - securityTaskDetail 的第二参 opts.silent 仅用于 2s 轮询静默（不改变 HTTP query）。
 */
import { request } from './http'
import type {
  BanUnbanRequest,
  BanUnbanResult,
  CheckFixRequest,
  CheckFixResult,
  Fail2banBanListData,
  Fail2banInstallResult,
  Fail2banLogData,
  Fail2banServiceResult,
  Fail2banStatusData,
  GroupCreateRequest,
  GroupCreateResult,
  GroupDeleteRequest,
  GroupDeleteResult,
  GroupMemberRequest,
  GroupMemberResult,
  JailGetData,
  JailUpdateRequest,
  JailUpdateResult,
  SecurityCheckScanData,
  SecurityConfirmFields,
  SecurityGroupListData,
  SecurityTaskDetail,
  SecurityTaskListData,
  SecurityTaskListQuery,
  SecurityUpdateListData,
  SecurityUserDetail,
  SecurityUserListData,
  SecurityUserListQuery,
  SshConfigData,
  SshKeyAddRequest,
  SshKeyAddResult,
  SshKeyDeleteRequest,
  SshKeyDeleteResult,
  SshKeyFixRequest,
  SshKeyFixResult,
  SshKeyListData,
  SshStatusData,
  SshUpdateRequest,
  SshUpdateResult,
  SudoDeleteRequest,
  SudoDeleteResult,
  SudoListData,
  SudoSaveRequest,
  SudoSaveResult,
  UpdateInstallRequest,
  UpdateInstallResult,
  UserCreateRequest,
  UserCreateResult,
  UserDeleteRequest,
  UserDeleteResult,
  UserLockResult,
  UserNameConfirmRequest,
  UserResetPasswordRequest,
  UserResetPasswordResult
} from '@/types/security'

/* ---------- 读 15 GET（admin + readonly） ---------- */

/** 1. securityTaskList：安全任务列表（action/status 筛选 + 分页 + inFlightTaskId） */
export function securityTaskList(q?: SecurityTaskListQuery): Promise<SecurityTaskListData> {
  return request<SecurityTaskListData>('/security/task/list', { query: q })
}

/** 2. securityTaskDetail：安全任务详情（轮询可传 { silent: true } 静默） */
export function securityTaskDetail(
  taskId: number,
  opts?: { silent?: boolean }
): Promise<SecurityTaskDetail> {
  return request<SecurityTaskDetail>('/security/task/detail', {
    query: { taskId },
    silent: opts?.silent
  })
}

/** 3. securitySshStatus：sshd 安装/运行态 + 12 项受管项生效值 */
export function securitySshStatus(): Promise<SshStatusData> {
  return request<SshStatusData>('/security/ssh/status')
}

/** 4. securitySshConfig：sshd 配置原文只读（白名单文件） */
export function securitySshConfig(): Promise<SshConfigData> {
  return request<SshConfigData>('/security/ssh/config')
}

/** 6. securitySshKeyList：可管理用户的 authorized_keys 摘要（仅类型/指纹/注释/权限状态） */
export function securitySshKeyList(user?: string): Promise<SshKeyListData> {
  return request<SshKeyListData>('/security/ssh-key/list', { query: { user } })
}

/** 10. securityFail2banStatus：fail2ban 安装态 / 服务态 / jail 概览 */
export function securityFail2banStatus(): Promise<Fail2banStatusData> {
  return request<Fail2banStatusData>('/security/fail2ban/status')
}

/** 11. securityFail2banLogs：日志尾部（file/journal/unavailable 三态） */
export function securityFail2banLogs(lines?: number): Promise<Fail2banLogData> {
  return request<Fail2banLogData>('/security/fail2ban/logs', { query: { lines } })
}

/** 18. securityJailGet：sshd jail 5 参数读取（未安装返回 installed:false, params:null） */
export function securityJailGet(): Promise<JailGetData> {
  return request<JailGetData>('/security/jail/get')
}

/** 20. securityBanList：sshd 封禁 IP + 其他 jail 概览 */
export function securityBanList(): Promise<Fail2banBanListData> {
  return request<Fail2banBanListData>('/security/ban/list')
}

/** 22. securityUserList：系统用户列表（keyword/filter/page/pageSize） */
export function securityUserList(q?: SecurityUserListQuery): Promise<SecurityUserListData> {
  return request<SecurityUserListData>('/security/user/list', { query: q })
}

/** 23. securityUserDetail：系统用户详情（用户名或数字 UID） */
export function securityUserDetail(user: string): Promise<SecurityUserDetail> {
  return request<SecurityUserDetail>('/security/user/detail', { query: { user } })
}

/** 29. securityGroupList：系统用户组列表 */
export function securityGroupList(keyword?: string): Promise<SecurityGroupListData> {
  return request<SecurityGroupListData>('/security/group/list', { query: { keyword } })
}

/** 34. securitySudoList：/etc/sudoers.d 文件清单与授权摘要 */
export function securitySudoList(): Promise<SudoListData> {
  return request<SudoListData>('/security/sudo/list')
}

/** 37. securityCheckScan：12 项安全基线实时只读扫描（无审计） */
export function securityCheckScan(): Promise<SecurityCheckScanData> {
  return request<SecurityCheckScanData>('/security/check/scan')
}

/** 39. securityUpdateList：待安装安全更新（只读本机索引，不联网） */
export function securityUpdateList(): Promise<SecurityUpdateListData> {
  return request<SecurityUpdateListData>('/security/update/list')
}

/* ---------- 写 26 POST（admin + CSRF） ---------- */

/** 5. securitySshUpdate：SSH 安全项保存（changes 仅含改动键；两步强确认） */
export function securitySshUpdate(body: SshUpdateRequest): Promise<SshUpdateResult> {
  return request<SshUpdateResult>('/security/ssh/update', { method: 'POST', body })
}

/** 7. securitySshKeyAdd：粘贴添加单行公钥 */
export function securitySshKeyAdd(body: SshKeyAddRequest): Promise<SshKeyAddResult> {
  return request<SshKeyAddResult>('/security/ssh-key/add', { method: 'POST', body })
}

/** 8. securitySshKeyDelete：按 SHA256 指纹删除公钥 */
export function securitySshKeyDelete(body: SshKeyDeleteRequest): Promise<SshKeyDeleteResult> {
  return request<SshKeyDeleteResult>('/security/ssh-key/delete', { method: 'POST', body })
}

/** 9. securitySshKeyFixPermissions：修正公钥目录/文件权限（缺省 user = 全部可管理用户） */
export function securitySshKeyFixPermissions(body: SshKeyFixRequest): Promise<SshKeyFixResult> {
  return request<SshKeyFixResult>('/security/ssh-key/fix-permissions', { method: 'POST', body })
}

/** 12. securityFail2banInstall：安装 fail2ban（异步任务；已安装返回 alreadyInstalled:true） */
export function securityFail2banInstall(
  body: SecurityConfirmFields
): Promise<Fail2banInstallResult> {
  return request<Fail2banInstallResult>('/security/fail2ban/install', { method: 'POST', body })
}

/** 13. securityFail2banStart：启动 fail2ban 服务 */
export function securityFail2banStart(body: SecurityConfirmFields): Promise<Fail2banServiceResult> {
  return request<Fail2banServiceResult>('/security/fail2ban/start', { method: 'POST', body })
}

/** 14. securityFail2banStop：停止 fail2ban 服务 */
export function securityFail2banStop(body: SecurityConfirmFields): Promise<Fail2banServiceResult> {
  return request<Fail2banServiceResult>('/security/fail2ban/stop', { method: 'POST', body })
}

/** 15. securityFail2banRestart：重启 fail2ban 服务 */
export function securityFail2banRestart(
  body: SecurityConfirmFields
): Promise<Fail2banServiceResult> {
  return request<Fail2banServiceResult>('/security/fail2ban/restart', { method: 'POST', body })
}

/** 16. securityFail2banEnable：开启 fail2ban 开机自启 */
export function securityFail2banEnable(body: SecurityConfirmFields): Promise<Fail2banServiceResult> {
  return request<Fail2banServiceResult>('/security/fail2ban/enable', { method: 'POST', body })
}

/** 17. securityFail2banDisable：关闭 fail2ban 开机自启 */
export function securityFail2banDisable(body: SecurityConfirmFields): Promise<Fail2banServiceResult> {
  return request<Fail2banServiceResult>('/security/fail2ban/disable', { method: 'POST', body })
}

/** 19. securityJailUpdate：sshd jail 参数保存（params 仅含改动键） */
export function securityJailUpdate(body: JailUpdateRequest): Promise<JailUpdateResult> {
  return request<JailUpdateResult>('/security/jail/update', { method: 'POST', body })
}

/** 21. securityBanUnban：解封 sshd jail 中的 IP */
export function securityBanUnban(body: BanUnbanRequest): Promise<BanUnbanResult> {
  return request<BanUnbanResult>('/security/ban/unban', { method: 'POST', body })
}

/** 24. securityUserCreate：创建普通登录用户 */
export function securityUserCreate(body: UserCreateRequest): Promise<UserCreateResult> {
  return request<UserCreateResult>('/security/user/create', { method: 'POST', body })
}

/** 25. securityUserDelete：删除普通登录用户（removeHome 须 confirmRemoveHome） */
export function securityUserDelete(body: UserDeleteRequest): Promise<UserDeleteResult> {
  return request<UserDeleteResult>('/security/user/delete', { method: 'POST', body })
}

/** 26. securityUserLock：锁定用户（幂等 changed:false） */
export function securityUserLock(body: UserNameConfirmRequest): Promise<UserLockResult> {
  return request<UserLockResult>('/security/user/lock', { method: 'POST', body })
}

/** 27. securityUserUnlock：解锁用户（幂等 changed:false） */
export function securityUserUnlock(body: UserNameConfirmRequest): Promise<UserLockResult> {
  return request<UserLockResult>('/security/user/unlock', { method: 'POST', body })
}

/** 28. securityUserResetPassword：重置用户密码（密码不回显不落存储） */
export function securityUserResetPassword(
  body: UserResetPasswordRequest
): Promise<UserResetPasswordResult> {
  return request<UserResetPasswordResult>('/security/user/reset-password', { method: 'POST', body })
}

/** 30. securityGroupCreate：新建非系统用户组 */
export function securityGroupCreate(body: GroupCreateRequest): Promise<GroupCreateResult> {
  return request<GroupCreateResult>('/security/group/create', { method: 'POST', body })
}

/** 31. securityGroupDelete：删除非系统用户组（非空/主组 → SEC_030） */
export function securityGroupDelete(body: GroupDeleteRequest): Promise<GroupDeleteResult> {
  return request<GroupDeleteResult>('/security/group/delete', { method: 'POST', body })
}

/** 32. securityGroupAddMember：向用户组添加成员（幂等 changed:false） */
export function securityGroupAddMember(body: GroupMemberRequest): Promise<GroupMemberResult> {
  return request<GroupMemberResult>('/security/group/add-member', { method: 'POST', body })
}

/** 33. securityGroupRemoveMember：从用户组移除成员（主组成员 → SEC_030） */
export function securityGroupRemoveMember(body: GroupMemberRequest): Promise<GroupMemberResult> {
  return request<GroupMemberResult>('/security/group/remove-member', { method: 'POST', body })
}

/** 35. securitySudoSave：保存 sudo 授权（仅面板管理文件） */
export function securitySudoSave(body: SudoSaveRequest): Promise<SudoSaveResult> {
  return request<SudoSaveResult>('/security/sudo/save', { method: 'POST', body })
}

/** 36. securitySudoDelete：删除面板管理 sudo 授权文件 */
export function securitySudoDelete(body: SudoDeleteRequest): Promise<SudoDeleteResult> {
  return request<SudoDeleteResult>('/security/sudo/delete', { method: 'POST', body })
}

/** 38. securityCheckFix：一键修复所选巡检项（响应含复扫 scan） */
export function securityCheckFix(body: CheckFixRequest): Promise<CheckFixResult> {
  return request<CheckFixResult>('/security/check/fix', { method: 'POST', body })
}

/** 40. securityUpdateRefresh：刷新软件源索引（联网；成功返回最新列表） */
export function securityUpdateRefresh(
  body: SecurityConfirmFields
): Promise<SecurityUpdateListData> {
  return request<SecurityUpdateListData>('/security/update/refresh', { method: 'POST', body })
}

/** 41. securityUpdateInstall：安装安全更新（packageNames 与 all:true 二选一，创建异步任务） */
export function securityUpdateInstall(body: UpdateInstallRequest): Promise<UpdateInstallResult> {
  return request<UpdateInstallResult>('/security/update/install', { method: 'POST', body })
}
