/**
 * 审计动作码中文释义字典测试（v0.7 Gate 1 W-01 落实；v0.7.0 补发 Gate 1 W-06 同值钉死基线
 * 随 api-account-auth.md v2.5 字典 170→173；v0.7.1 随 api v2.6 包与扩展管理四码 173→177；
 * v0.8 一键部署应用目录随 api v2.8 三码 177→180；v0.8.1 B1 三模块 19 码随 api v2.9 180→199；
 * v2.10 B2 13 码 →212；v2.11 B3 9 码 →221；v2.12 B4 16 码 →237；v2.12 Gate 1 B5 补登 9 码 →246；
 * v2.13 随 migration B.2-8 增量 13 码 →259；v2.14 随 server-security B.1 增量 23 码 →282）：
 * 唯一数据源 = api-account-auth.md v2.14 §3.4「审计动作码中文释义」282 码全量——
 * 计数（282）、模块分组前缀计数、锚点释义逐字对齐字典、既有各轮登记码全部仍在（合并不丢失）、
 * 释义文案卫生（非空、无错误码字样、无感叹号/emoji）。
 */
import { describe, expect, it } from 'vitest'
import { AUDIT_ACTION_CODES, AUDIT_ACTION_TEXT } from '../enums'

/** 各模块码数（按 api v2.9 §3.4 字典表分组；app_site_linked 为 app-mgmt/docker-mgmt 双模块单行） */
const MODULE_TOTALS: ReadonlyArray<{ prefix: string; count: number; note: string }> = [
  { prefix: 'panel_', count: 14, note: 'panel-core 14（v0.7.0 补发 +3；v0.8.1 B1 在线更新 +4）' },
  { prefix: 'dbt_', count: 7, note: 'db-tools 7' },
  { prefix: 'mongo_', count: 10, note: 'database-mgmt mongo 侧 10' },
  { prefix: 'firewall_', count: 20, note: 'firewall 20（v0.8.1 B4 防火墙增强 +12）' },
  { prefix: 'terminal_', count: 2, note: 'terminal 2' },
  { prefix: 'env_', count: 21, note: 'env-mgmt 21（v0.7.1 包与扩展管理 +4；v0.8.1 B2 PHP 版本 +2；v0.8.1 B4 导出 +1；v0.8.1 B5 大版本升级与卸载清理 +2）' },
  { prefix: 'file_', count: 13, note: 'file-manager file_ 前缀 13（v0.8.1 B3 版本历史 +2）' },
  { prefix: 'quota_', count: 3, note: 'file-manager 磁盘配额 3（v0.8.1 B3）' },
  { prefix: 'quick_deploy_', count: 7, note: 'app-mgmt 一键部署 7（v0.8 三码 + v0.8.1 B2 四码）' },
  { prefix: 'deploy_template_', count: 3, note: 'app-mgmt 自定义模板 3（v0.8.1 B2）' },
  { prefix: 'php_pool_', count: 3, note: 'site-mgmt PHP-FPM pool 3（v0.8.1 B2）' },
  { prefix: 'monitoring_', count: 1, note: 'monitoring 前缀 1（monitoring_retention_changed，v0.8.1 B1）' },
  { prefix: 'migration_', count: 13, note: 'migration 13（api-account-auth.md v2.13 增量 v2.13，B.2-8 246→259）' },
  { prefix: 'sshd_', count: 1, note: 'server-security sshd_config_updated 1（v2.14 B.1 259→282）' },
  { prefix: 'ssh_key_', count: 3, note: 'server-security SSH 公钥 3（v2.14 B.1）' },
  { prefix: 'fail2ban_', count: 3, note: 'server-security fail2ban 3（v2.14 B.1）' },
  { prefix: 'system_user_', count: 5, note: 'server-security 系统用户 5（v2.14 B.1）' },
  { prefix: 'system_group_', count: 4, note: 'server-security 系统用户组 4（v2.14 B.1）' },
  { prefix: 'sudo_grant_', count: 3, note: 'server-security sudo 授权 3（v2.14 B.1）' },
  { prefix: 'security_', count: 4, note: 'server-security 巡检修复/索引刷新/任务 4（v2.14 B.1）' }
]

/** v2.13 migration 13 码（api-account-auth.md v2.13 §3.4 主表，逐条抄录 api-migration.md v1.0 §3.4） */
const MIGRATION_CODES: readonly string[] = [
  'migration_apply_started', 'migration_apply_finished',
  'migration_rollback_started', 'migration_rollback_finished',
  'migration_switch_started', 'migration_switch_finished',
  'migration_switch_rollback_started', 'migration_switch_rollback_finished',
  'migration_cleanup_started', 'migration_cleanup_finished',
  'migration_cleanup_restore_started', 'migration_cleanup_restore_finished',
  'migration_snapshots_pruned'
]

/** v2.14 server-security 23 码（api-account-auth.md v2.14 §3.4 主表，逐条抄录 server-security-api.md v1.0 §3.4） */
const SERVER_SECURITY_CODES: readonly string[] = [
  'sshd_config_updated', 'ssh_key_added', 'ssh_key_deleted', 'ssh_key_permission_fixed',
  'fail2ban_jail_updated', 'fail2ban_service_changed', 'fail2ban_ban_removed',
  'system_user_created', 'system_user_deleted', 'system_user_locked',
  'system_user_unlocked', 'system_user_password_reset',
  'system_group_created', 'system_group_deleted',
  'system_group_member_added', 'system_group_member_removed',
  'sudo_grant_created', 'sudo_grant_updated', 'sudo_grant_deleted',
  'security_check_fixed', 'security_update_index_refreshed',
  'security_task_created', 'security_task_finished'
]

/** v0.8.1 B2 新增 13 码（api-account-auth.md v2.10 §3.4：env 2 / site 4 / app 7） */
const B2_CODES: Readonly<Record<string, readonly string[]>> = {
  'env-mgmt': ['env_php_version_install_started', 'env_php_version_uninstall_started'],
  'site-mgmt': ['php_pool_created', 'php_pool_updated', 'php_pool_deleted', 'site_php_switched'],
  'app-mgmt': [
    'deploy_template_created', 'deploy_template_updated', 'deploy_template_deleted',
    'quick_deploy_app_updated', 'quick_deploy_app_upgraded', 'quick_deploy_app_backed_up',
    'quick_deploy_app_backup_deleted'
  ]
}

/** v0.8.1 B1 新增 19 码（api-account-auth.md v2.9 §3.4 增量节；Gate 1 订正 W-03 归 B1 前端同步） */
const B1_CODES: Readonly<Record<string, readonly string[]>> = {
  'cron-backup': [
    'backup_restore_started', 'backup_restore_finished', 'backup_restore_rolled_back',
    'backup_snapshot_removed', 'backup_snapshots_expired'
  ],
  monitoring: [
    'process_priority_changed', 'monitoring_retention_changed',
    'notify_channel_create', 'notify_channel_update', 'notify_channel_delete', 'notify_channel_test',
    'process_signal', 'alert_rule_create', 'alert_rule_update', 'alert_rule_delete'
  ],
  'panel-core': [
    'panel_update_downloaded', 'panel_update_installed', 'panel_update_rolled_back',
    'panel_update_auto_rolled_back'
  ]
}

/** v0.8.1 B4 新增 16 码（api-account-auth.md v2.12 §3.4：account-auth 3 / env-mgmt 1 / firewall 12） */
const B4_CODES: Readonly<Record<string, readonly string[]>> = {
  'account-auth': ['role_created', 'role_updated', 'role_deleted'],
  'env-mgmt': ['env_package_exported'],
  firewall: [
    'firewall_forward_rule_created', 'firewall_forward_rule_deleted',
    'firewall_masquerade_enabled', 'firewall_masquerade_disabled',
    'firewall_icmp_rule_created', 'firewall_icmp_rule_deleted',
    'firewall_outbound_rule_created', 'firewall_outbound_rule_deleted',
    'firewall_geo_rule_created', 'firewall_geo_rule_deleted',
    'firewall_app_rule_created', 'firewall_app_rule_deleted'
  ]
}

/** account-auth 本模块 20 码（字典前 20 行） */
const ACCOUNT_AUTH_CODES: readonly string[] = [
  'account_locked', 'account_unlocked', 'audit_exported', 'audit_purged', 'force_logout',
  'init_completed', 'login_failed', 'login_success', 'logout', 'password_changed',
  'password_reset', 'recovery_codes_generated', 'second_factor_disabled', 'totp_disabled',
  'totp_enabled', 'user_created', 'user_deleted', 'username_changed', 'webauthn_deleted',
  'webauthn_registered'
]

describe('审计动作码字典（api-account-auth.md v2.14 §3.4，282 码）', () => {
  it('全量 282 码：键数与 AUDIT_ACTION_CODES 一致且无重复', () => {
    const keys = Object.keys(AUDIT_ACTION_TEXT)
    expect(keys.length).toBe(282)
    expect(new Set(keys).size).toBe(keys.length)
    expect(AUDIT_ACTION_CODES.length).toBe(282)
  })

  it('migration 13 码全部在册且释义逐字对齐字典（v2.13）', () => {
    for (const code of MIGRATION_CODES) {
      expect(AUDIT_ACTION_TEXT[code], code).toBeDefined()
    }
    expect(AUDIT_ACTION_TEXT.migration_apply_started).toBe('开始迁移')
    expect(AUDIT_ACTION_TEXT.migration_apply_finished).toBe('迁移任务结束')
    expect(AUDIT_ACTION_TEXT.migration_rollback_started).toBe('开始迁移回滚')
    expect(AUDIT_ACTION_TEXT.migration_rollback_finished).toBe('迁移回滚结束')
    expect(AUDIT_ACTION_TEXT.migration_switch_started).toBe('开始标准版切换')
    expect(AUDIT_ACTION_TEXT.migration_switch_finished).toBe('标准版切换结束')
    expect(AUDIT_ACTION_TEXT.migration_switch_rollback_started).toBe('开始标准版切换回滚')
    expect(AUDIT_ACTION_TEXT.migration_switch_rollback_finished).toBe('标准版切换回滚结束')
    expect(AUDIT_ACTION_TEXT.migration_cleanup_started).toBe('开始清理宝塔残留')
    expect(AUDIT_ACTION_TEXT.migration_cleanup_finished).toBe('清理宝塔残留结束')
    expect(AUDIT_ACTION_TEXT.migration_cleanup_restore_started).toBe('开始恢复宝塔残留')
    expect(AUDIT_ACTION_TEXT.migration_cleanup_restore_finished).toBe('恢复宝塔残留结束')
    expect(AUDIT_ACTION_TEXT.migration_snapshots_pruned).toBe('清理旧迁移快照')
  })

  it('server-security 23 码全部在册且释义逐字对齐字典（v2.14，259→282）', () => {
    expect(SERVER_SECURITY_CODES.length).toBe(23)
    expect(new Set(SERVER_SECURITY_CODES).size).toBe(23)
    for (const code of SERVER_SECURITY_CODES) {
      expect(AUDIT_ACTION_TEXT[code], code).toBeDefined()
    }
    expect(AUDIT_ACTION_TEXT.sshd_config_updated).toBe('保存 SSH 配置')
    expect(AUDIT_ACTION_TEXT.ssh_key_added).toBe('添加 SSH 公钥')
    expect(AUDIT_ACTION_TEXT.ssh_key_deleted).toBe('删除 SSH 公钥')
    expect(AUDIT_ACTION_TEXT.ssh_key_permission_fixed).toBe('修正 SSH 公钥权限')
    expect(AUDIT_ACTION_TEXT.fail2ban_jail_updated).toBe('保存 fail2ban sshd jail 参数')
    expect(AUDIT_ACTION_TEXT.fail2ban_service_changed).toBe('fail2ban 服务操作')
    expect(AUDIT_ACTION_TEXT.fail2ban_ban_removed).toBe('解封 fail2ban 封禁 IP')
    expect(AUDIT_ACTION_TEXT.system_user_created).toBe('创建系统用户')
    expect(AUDIT_ACTION_TEXT.system_user_deleted).toBe('删除系统用户')
    expect(AUDIT_ACTION_TEXT.system_user_locked).toBe('锁定系统用户')
    expect(AUDIT_ACTION_TEXT.system_user_unlocked).toBe('解锁系统用户')
    expect(AUDIT_ACTION_TEXT.system_user_password_reset).toBe('重置系统用户密码')
    expect(AUDIT_ACTION_TEXT.system_group_created).toBe('创建系统用户组')
    expect(AUDIT_ACTION_TEXT.system_group_deleted).toBe('删除系统用户组')
    expect(AUDIT_ACTION_TEXT.system_group_member_added).toBe('添加系统用户组成员')
    expect(AUDIT_ACTION_TEXT.system_group_member_removed).toBe('移除系统用户组成员')
    expect(AUDIT_ACTION_TEXT.sudo_grant_created).toBe('新建 sudo 授权')
    expect(AUDIT_ACTION_TEXT.sudo_grant_updated).toBe('更新 sudo 授权')
    expect(AUDIT_ACTION_TEXT.sudo_grant_deleted).toBe('删除 sudo 授权')
    expect(AUDIT_ACTION_TEXT.security_check_fixed).toBe('一键修复安全巡检项')
    expect(AUDIT_ACTION_TEXT.security_update_index_refreshed).toBe('刷新软件源索引')
    expect(AUDIT_ACTION_TEXT.security_task_created).toBe('创建安全变更任务')
    expect(AUDIT_ACTION_TEXT.security_task_finished).toBe('安全变更任务结束')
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
    // v0.8.1 B1 十九码（api-account-auth.md v2.9 增量节，释义逐字）
    expect(AUDIT_ACTION_TEXT.backup_restore_started).toBe('发起备份还原')
    expect(AUDIT_ACTION_TEXT.backup_restore_finished).toBe('结束备份还原')
    expect(AUDIT_ACTION_TEXT.backup_restore_rolled_back).toBe('回退到还原前')
    expect(AUDIT_ACTION_TEXT.backup_snapshot_removed).toBe('删除恢复前快照')
    expect(AUDIT_ACTION_TEXT.backup_snapshots_expired).toBe('清理到期的恢复前快照')
    expect(AUDIT_ACTION_TEXT.process_priority_changed).toBe('调整进程优先级')
    expect(AUDIT_ACTION_TEXT.monitoring_retention_changed).toBe('修改监控历史保留天数')
    expect(AUDIT_ACTION_TEXT.notify_channel_create).toBe('新建通知渠道')
    expect(AUDIT_ACTION_TEXT.notify_channel_update).toBe('修改通知渠道')
    expect(AUDIT_ACTION_TEXT.notify_channel_delete).toBe('删除通知渠道')
    expect(AUDIT_ACTION_TEXT.notify_channel_test).toBe('测试通知渠道')
    expect(AUDIT_ACTION_TEXT.process_signal).toBe('结束进程')
    expect(AUDIT_ACTION_TEXT.alert_rule_create).toBe('新建告警规则')
    expect(AUDIT_ACTION_TEXT.alert_rule_update).toBe('修改告警规则')
    expect(AUDIT_ACTION_TEXT.alert_rule_delete).toBe('删除告警规则')
    expect(AUDIT_ACTION_TEXT.panel_update_downloaded).toBe('下载面板更新包')
    expect(AUDIT_ACTION_TEXT.panel_update_installed).toBe('安装面板更新')
    expect(AUDIT_ACTION_TEXT.panel_update_rolled_back).toBe('回退面板版本')
    expect(AUDIT_ACTION_TEXT.panel_update_auto_rolled_back).toBe('自动回滚面板更新')
  })

  it('v0.8.1 B1 新增 19 码全部在册（cron-backup 5 / monitoring 10 / panel-core 4），合计 180→199', () => {
    const added = Object.values(B1_CODES).flat()
    expect(added.length).toBe(19)
    expect(new Set(added).size).toBe(19)
    for (const code of added) {
      expect(AUDIT_ACTION_TEXT[code], code).toBeDefined()
    }
    // 既有 180 码不丢失：B1 19 码 + B2 13 码 + B3 9 码 + B4 16 码 + B5 补登 9 码 + migration 13 码 + server-security 23 码 → 282
    expect(Object.keys(AUDIT_ACTION_TEXT).length).toBe(180 + added.length + 13 + 9 + 16 + 9 + MIGRATION_CODES.length + SERVER_SECURITY_CODES.length)
  })

  it('v0.8.1 B2 新增 13 码全部在册（env 2 / site 4 / app 7），合计 199→212', () => {
    const added = Object.values(B2_CODES).flat()
    expect(added.length).toBe(13)
    expect(new Set(added).size).toBe(13)
    for (const code of added) {
      expect(AUDIT_ACTION_TEXT[code], code).toBeDefined()
    }
    expect(AUDIT_ACTION_TEXT.php_pool_created).toBe('新建 PHP-FPM pool')
    expect(AUDIT_ACTION_TEXT.php_pool_updated).toBe('修改 PHP-FPM pool')
    expect(AUDIT_ACTION_TEXT.php_pool_deleted).toBe('删除 PHP-FPM pool')
    expect(AUDIT_ACTION_TEXT.site_php_switched).toBe('切换站点 PHP 版本')
    expect(AUDIT_ACTION_TEXT.env_php_version_install_started).toBe('开始安装 PHP 版本')
    expect(AUDIT_ACTION_TEXT.env_php_version_uninstall_started).toBe('开始卸载 PHP 版本')
    expect(AUDIT_ACTION_TEXT.deploy_template_created).toBe('新建自定义部署模板')
    expect(AUDIT_ACTION_TEXT.deploy_template_updated).toBe('修改自定义部署模板')
    expect(AUDIT_ACTION_TEXT.deploy_template_deleted).toBe('删除自定义部署模板')
    expect(AUDIT_ACTION_TEXT.quick_deploy_app_updated).toBe('修改已部署应用配置')
    expect(AUDIT_ACTION_TEXT.quick_deploy_app_upgraded).toBe('升级已部署应用')
    expect(AUDIT_ACTION_TEXT.quick_deploy_app_backed_up).toBe('备份已部署应用')
    expect(AUDIT_ACTION_TEXT.quick_deploy_app_backup_deleted).toBe('删除应用备份')
    expect(Object.keys(AUDIT_ACTION_TEXT).length).toBe(199 + added.length + 9 + 16 + 9 + MIGRATION_CODES.length + SERVER_SECURITY_CODES.length)
  })

  it('v0.8.1 B3 新增 9 码全部在册（file-manager 5 / site-mgmt 4），合计 212→221', () => {
    const codes = [
      'file_version_restored', 'file_version_setting_updated',
      'quota_created', 'quota_updated', 'quota_deleted',
      'cert_exported', 'site_config_migrated', 'site_ocsp_updated', 'site_tls_updated'
    ]
    expect(new Set(codes).size).toBe(9)
    for (const code of codes) {
      expect(AUDIT_ACTION_TEXT[code], code).toBeDefined()
    }
    expect(AUDIT_ACTION_TEXT.file_version_restored).toBe('恢复文件历史版本')
    expect(AUDIT_ACTION_TEXT.file_version_setting_updated).toBe('修改文件版本设置')
    expect(AUDIT_ACTION_TEXT.quota_created).toBe('新建磁盘配额')
    expect(AUDIT_ACTION_TEXT.quota_updated).toBe('修改磁盘配额')
    expect(AUDIT_ACTION_TEXT.quota_deleted).toBe('删除磁盘配额')
    expect(AUDIT_ACTION_TEXT.cert_exported).toBe('导出站点证书')
    expect(AUDIT_ACTION_TEXT.site_config_migrated).toBe('迁移站点配置到已加载目录')
    expect(AUDIT_ACTION_TEXT.site_ocsp_updated).toBe('修改 OCSP 装订设置')
    expect(AUDIT_ACTION_TEXT.site_tls_updated).toBe('修改站点 TLS 设置')
  })

  it('v0.8.1 B4 新增 16 码全部在册（account-auth 3 / env-mgmt 1 / firewall 12），合计 221→237', () => {
    const added = Object.values(B4_CODES).flat()
    expect(added.length).toBe(16)
    expect(new Set(added).size).toBe(16)
    for (const code of added) {
      expect(AUDIT_ACTION_TEXT[code], code).toBeDefined()
    }
    expect(AUDIT_ACTION_TEXT.role_created).toBe('新建自定义角色')
    expect(AUDIT_ACTION_TEXT.role_updated).toBe('修改自定义角色')
    expect(AUDIT_ACTION_TEXT.role_deleted).toBe('删除自定义角色')
    expect(AUDIT_ACTION_TEXT.env_package_exported).toBe('导出包清单')
    expect(AUDIT_ACTION_TEXT.firewall_forward_rule_created).toBe('添加端口转发规则')
    expect(AUDIT_ACTION_TEXT.firewall_forward_rule_deleted).toBe('删除端口转发规则')
    expect(AUDIT_ACTION_TEXT.firewall_masquerade_enabled).toBe('开启地址伪装')
    expect(AUDIT_ACTION_TEXT.firewall_masquerade_disabled).toBe('关闭地址伪装')
    expect(AUDIT_ACTION_TEXT.firewall_icmp_rule_created).toBe('添加 ICMP 阻断')
    expect(AUDIT_ACTION_TEXT.firewall_icmp_rule_deleted).toBe('删除 ICMP 阻断')
    expect(AUDIT_ACTION_TEXT.firewall_outbound_rule_created).toBe('添加出站规则')
    expect(AUDIT_ACTION_TEXT.firewall_outbound_rule_deleted).toBe('删除出站规则')
    expect(AUDIT_ACTION_TEXT.firewall_geo_rule_created).toBe('添加地区封禁')
    expect(AUDIT_ACTION_TEXT.firewall_geo_rule_deleted).toBe('删除地区封禁')
    expect(AUDIT_ACTION_TEXT.firewall_app_rule_created).toBe('添加应用配置规则')
    expect(AUDIT_ACTION_TEXT.firewall_app_rule_deleted).toBe('删除应用配置规则')
    expect(Object.keys(AUDIT_ACTION_TEXT).length).toBe(221 + added.length + 9 + MIGRATION_CODES.length + SERVER_SECURITY_CODES.length)
  })

  it('v0.8.1 B5 补登 9 码全部在册（file-manager 1 / docker-mgmt 1 / env-mgmt 2 / k8s-mgmt 5），合计 237→246', () => {
    const codes = [
      'trash_cleanup_updated', 'image_built',
      'env_major_upgrade_started', 'env_purge_uninstall_started',
      'k8s_config_save', 'k8s_config_clear', 'k8s_scale', 'k8s_restart', 'k8s_pod_delete'
    ]
    expect(new Set(codes).size).toBe(9)
    for (const code of codes) {
      expect(AUDIT_ACTION_TEXT[code], code).toBeDefined()
    }
    expect(AUDIT_ACTION_TEXT.trash_cleanup_updated).toBe('修改回收站清理设置')
    expect(AUDIT_ACTION_TEXT.image_built).toBe('构建镜像')
    expect(AUDIT_ACTION_TEXT.env_major_upgrade_started).toBe('开始环境大版本升级')
    expect(AUDIT_ACTION_TEXT.env_purge_uninstall_started).toBe('开始卸载并删除环境数据')
    expect(AUDIT_ACTION_TEXT.k8s_config_save).toBe('保存 Kubernetes 配置')
    expect(AUDIT_ACTION_TEXT.k8s_config_clear).toBe('清除 Kubernetes 配置')
    expect(AUDIT_ACTION_TEXT.k8s_scale).toBe('调整副本数')
    expect(AUDIT_ACTION_TEXT.k8s_restart).toBe('重启工作负载')
    expect(AUDIT_ACTION_TEXT.k8s_pod_delete).toBe('删除 Pod')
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
