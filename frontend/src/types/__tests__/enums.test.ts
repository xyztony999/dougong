/**
 * 审计动作码中文释义字典测试（v0.7 Gate 1 W-01 落实；v0.7.0 补发 Gate 1 W-06 同值钉死基线
 * 随 api-account-auth.md v2.5 字典 170→173；v0.7.1 随 api v2.6 包与扩展管理四码 173→177；
 * v0.8 一键部署应用目录随 api v2.8 三码 177→180）：
 * 唯一数据源 = api-account-auth.md v2.8 §3.4「审计动作码中文释义」180 码全量——
 * 计数（180）、模块分组前缀计数、锚点释义逐字对齐字典（含面板证书生命周期三码、包与扩展管理四码、一键部署三码）、
 * 既有各轮登记码全部仍在（合并不丢失）、释义文案卫生（非空、无错误码字样、无感叹号/emoji）。
 */
import { describe, expect, it } from 'vitest'
import { AUDIT_ACTION_CODES, AUDIT_ACTION_TEXT } from '../enums'

/** 各模块码数（按 api v2.6 §3.4 字典表分组；app_site_linked 为 app-mgmt/docker-mgmt 双模块单行） */
const MODULE_TOTALS: ReadonlyArray<{ prefix: string; count: number; note: string }> = [
  { prefix: 'panel_', count: 10, note: 'panel-core 10（v0.7.0 补发 +3）' },
  { prefix: 'dbt_', count: 7, note: 'db-tools 7' },
  { prefix: 'mongo_', count: 10, note: 'database-mgmt mongo 侧 10' },
  { prefix: 'firewall_', count: 8, note: 'firewall 8' },
  { prefix: 'terminal_', count: 2, note: 'terminal 2' },
  { prefix: 'env_', count: 16, note: 'env-mgmt 16（v0.7.1 包与扩展管理 +4）' },
  { prefix: 'file_', count: 11, note: 'file-manager file_ 前缀 11' },
  { prefix: 'quick_deploy_', count: 3, note: 'app-mgmt 一键部署应用目录 3（v0.8.x 增量）' }
]

/** account-auth 本模块 20 码（字典前 20 行） */
const ACCOUNT_AUTH_CODES: readonly string[] = [
  'account_locked', 'account_unlocked', 'audit_exported', 'audit_purged', 'force_logout',
  'init_completed', 'login_failed', 'login_success', 'logout', 'password_changed',
  'password_reset', 'recovery_codes_generated', 'second_factor_disabled', 'totp_disabled',
  'totp_enabled', 'user_created', 'user_deleted', 'username_changed', 'webauthn_deleted',
  'webauthn_registered'
]

describe('审计动作码字典（api-account-auth.md v2.8 §3.4，180 码）', () => {
  it('全量 180 码：键数与 AUDIT_ACTION_CODES 一致且无重复', () => {
    const keys = Object.keys(AUDIT_ACTION_TEXT)
    expect(keys.length).toBe(180)
    expect(new Set(keys).size).toBe(keys.length)
    expect(AUDIT_ACTION_CODES.length).toBe(180)
  })

  it('模块分组前缀计数与字典表一致', () => {
    const keys = Object.keys(AUDIT_ACTION_TEXT)
    for (const m of MODULE_TOTALS) {
      const hit = keys.filter((k) => k.startsWith(m.prefix)).length
      expect(hit, m.note).toBe(m.count)
    }
  })

  it('account-auth 本模块 20 码全部在册', () => {
    for (const code of ACCOUNT_AUTH_CODES) {
      expect(AUDIT_ACTION_TEXT[code], code).toBeDefined()
    }
  })

  it('锚点释义逐字对齐字典（含 v2.4 改写与主会话裁定条目）', () => {
    expect(AUDIT_ACTION_TEXT.account_locked).toBe('锁定账户')
    expect(AUDIT_ACTION_TEXT.account_unlocked).toBe('解除账户锁定')
    expect(AUDIT_ACTION_TEXT.logout).toBe('退出登录')
    expect(AUDIT_ACTION_TEXT.audit_exported).toBe('导出审计日志')
    expect(AUDIT_ACTION_TEXT.totp_enabled).toBe('开启动态码验证')
    expect(AUDIT_ACTION_TEXT.totp_disabled).toBe('关闭动态码验证')
    expect(AUDIT_ACTION_TEXT.second_factor_disabled).toBe('关闭两步验证')
    expect(AUDIT_ACTION_TEXT.recovery_codes_generated).toBe('生成恢复码')
    expect(AUDIT_ACTION_TEXT.dbt_credential_refreshed).toBe('同步数据库连接信息')
    expect(AUDIT_ACTION_TEXT.dbt_credential_rotated).toBe('更换工具访问密码')
    expect(AUDIT_ACTION_TEXT.dns_credential_created).toBe('新增 DNS 凭证')
    expect(AUDIT_ACTION_TEXT.dns_credential_deleted).toBe('删除 DNS 凭证')
    expect(AUDIT_ACTION_TEXT.file_deleted).toBe('删除文件')
    expect(AUDIT_ACTION_TEXT.app_service_op).toBe('操作面板应用服务')
    expect(AUDIT_ACTION_TEXT.env_bootstrap).toBe('完成环境安装后配置')
    expect(AUDIT_ACTION_TEXT.instance_bootstrapped).toBe('创建数据库管理账号')
    expect(AUDIT_ACTION_TEXT.site_unmanaged).toBe('移出站点管理')
    expect(AUDIT_ACTION_TEXT.site_managed).toBe('重新管理站点')
    expect(AUDIT_ACTION_TEXT.panel_session_timeout_changed).toBe('修改会话时长')
    // v0.7.0 补发三码（api-panel-core.md v3.4 / api-account-auth.md v2.5 W-06，释义逐字）
    expect(AUDIT_ACTION_TEXT.panel_cert_deployed).toBe('安装证书到面板')
    expect(AUDIT_ACTION_TEXT.panel_cert_detached).toBe('解除面板证书')
    expect(AUDIT_ACTION_TEXT.panel_https_forced_off).toBe('强制关闭面板 HTTPS')
    expect(AUDIT_ACTION_TEXT.backup_run_interrupted).toBe('标记备份任务中断')
    expect(AUDIT_ACTION_TEXT.container_terminal_opened).toBe('打开容器终端')
    expect(AUDIT_ACTION_TEXT.firewall_zone_interface_changed).toBe('调整网卡所属区域')
    expect(AUDIT_ACTION_TEXT.service_restarted).toBe('重启服务')
    expect(AUDIT_ACTION_TEXT.terminal_session_opened).toBe('打开终端会话')
    expect(AUDIT_ACTION_TEXT.row_deleted).toBe('删除数据行')
    expect(AUDIT_ACTION_TEXT.trash_restored).toBe('还原回收站文件')
    expect(AUDIT_ACTION_TEXT.app_site_linked).toBe('创建应用站点')
    // v0.7.1 包与扩展管理四码（api-env-mgmt.md v1.9 动作码映射 / api-account-auth.md v2.6，释义逐字）
    expect(AUDIT_ACTION_TEXT.env_package_install_started).toBe('开始安装包')
    expect(AUDIT_ACTION_TEXT.env_package_upgrade_started).toBe('开始升级包')
    expect(AUDIT_ACTION_TEXT.env_package_uninstall_started).toBe('开始卸载包')
    expect(AUDIT_ACTION_TEXT.env_package_task_finished).toBe('结束包操作任务')
    // v0.8 一键部署应用目录三码（api-app-mgmt.md v1.7 / api-account-auth.md v2.8，释义逐字）
    expect(AUDIT_ACTION_TEXT.quick_deploy_app_created).toBe('部署应用')
    expect(AUDIT_ACTION_TEXT.quick_deploy_app_operated).toBe('操作已部署应用')
    expect(AUDIT_ACTION_TEXT.quick_deploy_app_removed).toBe('移除已部署应用')
  })

  it('其它轮次已登记的既有码全部仍在（合并不丢失）', () => {
    const legacy = [
      // account-auth 既有
      'login_success', 'login_failed', 'force_logout', 'user_created', 'user_deleted',
      'password_reset', 'password_changed', 'username_changed', 'init_completed',
      'audit_purged', 'webauthn_registered', 'webauthn_deleted',
      // panel-core / db-tools 既有
      'panel_config_changed', 'panel_cert_updated', 'panel_entry_path_regenerated',
      'dbt_install_started', 'dbt_upgrade_started', 'dbt_uninstall_started',
      'dbt_task_finished', 'dbt_tool_accessed',
      // site-mgmt 既有
      'site_created', 'site_updated', 'proxy_updated', 'site_source_saved', 'site_enabled',
      'site_disabled', 'nginx_reloaded', 'site_deleted', 'site_security_headers_updated',
      'cert_requested', 'cert_deployed', 'cert_undeployed', 'cert_renewal_retried',
      'cert_deleted', 'cert_renewed',
      // database-mgmt 既有
      'instance_rescanned', 'instance_credentials_set', 'instance_removed', 'database_created',
      'database_dropped', 'dbuser_created', 'dbuser_deleted', 'dbuser_granted', 'dbuser_revoked',
      'instance_root_password_changed', 'database_exported', 'database_imported',
      'redis_password_set',
      // terminal / firewall / docker 既有
      'terminal_session_closed', 'firewall_rule_created', 'firewall_rule_deleted',
      'container_started', 'container_stopped', 'container_restarted', 'container_paused',
      'container_unpaused', 'container_deleted', 'image_pulled', 'image_deleted',
      'volume_deleted', 'network_deleted', 'compose_up', 'compose_down', 'compose_restarted',
      // cron-backup 既有
      'cron_job_created', 'cron_job_updated', 'cron_job_deleted', 'cron_job_triggered',
      'backup_job_created', 'backup_job_updated', 'backup_job_deleted', 'backup_run_triggered',
      'backup_artifact_downloaded', 'backup_rotated'
    ]
    for (const code of legacy) {
      expect(AUDIT_ACTION_TEXT[code], code).toBeDefined()
    }
  })

  it('释义文案卫生：非空、无错误码字样、无感叹号与 emoji 装饰', () => {
    for (const [code, label] of Object.entries(AUDIT_ACTION_TEXT)) {
      expect(label.trim().length, code).toBeGreaterThan(0)
      expect(label, code).not.toMatch(/AUTH_|PANEL_|SITE_|FW_|SVC_|DBT_\d|APP_\d/)
      expect(label, code).not.toMatch(/[！!]/)
      expect(label, code).not.toMatch(/[\u{1F300}-\u{1FAFF}\u{2700}-\u{27BF}]/u)
    }
  })
})
