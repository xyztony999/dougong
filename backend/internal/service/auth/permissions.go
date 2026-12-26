package auth

import (
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// v2.14 权限目录（api-account-auth.md v2.14 §A 增量：40→42 键；编译期常量，服务端
// 权威下发）：17 view / 16 manage / 9 sensitive（其中 7 保留仅内置 admin）；管理类
// 权限自动蕴含同模块查看权限（implies 递归补齐）；保留权限不可授予自定义角色。

// 权限类别（编译期结果值，非枚举池条目）。
const (
	PermCategoryView      = "view"
	PermCategoryManage    = "manage"
	PermCategorySensitive = "sensitive"
)

// 常用权限键（跨模块守卫引用单一事实源）。
const (
	PermPanelView          = "panel.view"
	PermPanelSettings      = "panel.settings"
	PermPanelCert          = "panel.cert"
	PermPanelUpdate        = "panel.update"
	PermAccountUserView    = "account.user.view"
	PermAccountUserManage  = "account.user.manage"
	PermAccountRoleManage  = "account.role.manage"
	PermAccountAuditView   = "account.audit.view"
	PermAccountAuditExport = "account.audit.export"
	PermMonitoringView     = "monitoring.view"
	PermMonitoringManage   = "monitoring.manage"
	PermServiceView        = "service.view"
	PermServiceManage      = "service.manage"
	PermFileView           = "file.view"
	PermFileManage         = "file.manage"
	PermFileDownload       = "file.download"
	PermSiteView           = "site.view"
	PermSiteManage         = "site.manage"
	PermSiteCertExport     = "site.cert_export"
	PermDatabaseView       = "database.view"
	PermDatabaseManage     = "database.manage"
	PermTerminalUse        = "terminal.use"
	PermFirewallView       = "firewall.view"
	PermFirewallManage     = "firewall.manage"
	PermDockerView         = "docker.view"
	PermDockerManage       = "docker.manage"
	PermBackupView         = "backup.view"
	PermBackupManage       = "backup.manage"
	PermBackupRestore      = "backup.restore"
	PermEnvView            = "env.view"
	PermEnvManage          = "env.manage"
	PermAppView            = "app.view"
	PermAppManage          = "app.manage"
	PermDbToolsView        = "dbtools.view"
	PermDbToolsManage      = "dbtools.manage"
	PermDbToolsAccess      = "dbtools.access"
	PermK8sView            = "k8s.view"
	PermK8sManage          = "k8s.manage"
	// v2.13（B.2-8）：迁移模块权限键。
	PermMigrationView   = "migration.view"
	PermMigrationManage = "migration.manage"
	// v2.14（B.1）：服务器安全模块权限键（目录 40→42 键；readonly 16→17 查看键）。
	PermSecurityView   = "security.view"
	PermSecurityManage = "security.manage"
)

// PermissionGroup 权限分组（key + 双语名）。
type PermissionGroup struct {
	Key    string
	NameZh string
	NameEn string
}

// PermissionDef 权限目录项。
type PermissionDef struct {
	Code     string
	Group    string
	NameZh   string
	NameEn   string
	DescZh   string
	DescEn   string
	Category string
	Reserved bool
	Implies  []string
}

var permissionGroups = []PermissionGroup{
	{"panel", "面板基座", "Panel Core"},
	{"account", "账户与安全", "Accounts & Security"},
	{"monitoring", "系统监控", "System Monitoring"},
	{"service", "服务管理", "Service Management"},
	{"file", "文件管理", "File Management"},
	{"site", "网站管理", "Site Management"},
	{"database", "数据库管理", "Database Management"},
	{"terminal", "Web 终端", "Web Terminal"},
	{"firewall", "防火墙", "Firewall"},
	{"docker", "容器管理", "Container Management"},
	{"backup", "计划任务与备份", "Scheduled Tasks & Backup"},
	{"env", "环境管理", "Environment Management"},
	{"app", "应用管理", "Application Management"},
	{"dbtools", "数据库工具", "Database Tools"},
	{"k8s", "K8s 管理", "Kubernetes"},
	{"migration", "迁移", "Migration"},
	{"security", "服务器安全", "Server Security"},
}

var permissionCatalog = []PermissionDef{
	{PermPanelView, "panel", "查看面板信息与系统状态", "View panel info and system status", "查看面板基本信息、系统状态、版本与菜单", "View basic panel information, system status, version and menus", PermCategoryView, false, nil},
	{PermPanelSettings, "panel", "修改面板设置", "Modify panel settings", "修改监听地址、会话时长、访问频次、域名绑定与安全入口等面板设置", "Modify listener address, session timeouts, rate limits, domain binding and entry path", PermCategoryManage, false, []string{PermPanelView}},
	{PermPanelCert, "panel", "管理面板证书", "Manage panel certificate", "申请、上传、部署与解除面板 HTTPS 证书", "Request, upload, deploy and detach the panel HTTPS certificate", PermCategoryManage, false, []string{PermPanelView}},
	{PermPanelUpdate, "panel", "面板在线更新", "Panel online update", "下载并校验面板新版本、安装重启与回退到上一版", "Download and verify new panel versions, install with restart, and roll back", PermCategorySensitive, true, []string{PermPanelView}},

	{PermAccountUserView, "account", "查看用户与在线会话", "View users and online sessions", "查看用户列表与在线会话", "View the user list and online sessions", PermCategoryView, false, nil},
	{PermAccountUserManage, "account", "管理用户", "Manage users", "创建/删除/重置密码/强制下线/用户名查重", "Create/delete users, reset passwords, force logout and check usernames", PermCategorySensitive, true, []string{PermAccountUserView}},
	{PermAccountRoleManage, "account", "管理角色与权限", "Manage roles and permissions", "创建、编辑、删除自定义角色并分配权限集合", "Create, edit and delete custom roles and assign permission sets", PermCategorySensitive, true, nil},
	{PermAccountAuditView, "account", "查看审计日志", "View audit logs", "查看全部操作审计记录", "View all operation audit records", PermCategoryView, false, nil},
	{PermAccountAuditExport, "account", "导出审计日志", "Export audit logs", "将审计日志导出为 CSV 文件", "Export audit logs as a CSV file", PermCategorySensitive, true, []string{PermAccountAuditView}},

	{PermMonitoringView, "monitoring", "查看监控与告警", "View monitoring and alerts", "查看监控指标、历史趋势、告警规则与通知记录", "View monitoring metrics, history trends, alert rules and notification logs", PermCategoryView, false, nil},
	{PermMonitoringManage, "monitoring", "管理告警规则/通知渠道/进程操作/保留天数", "Manage alert rules, notification channels, processes and retention", "管理告警规则、通知渠道、进程操作与历史保留天数", "Manage alert rules, notification channels, process actions and history retention", PermCategoryManage, false, []string{PermMonitoringView}},

	{PermServiceView, "service", "查看 systemd 服务", "View systemd services", "查看服务清单、详情与服务日志", "View service list, details and logs", PermCategoryView, false, nil},
	{PermServiceManage, "service", "管理 systemd 服务（启停/重启/自启）", "Manage systemd services (start/stop/restart/autostart)", "启动、停止、重启服务与管理开机自启", "Start, stop, restart services and manage autostart", PermCategoryManage, false, []string{PermServiceView}},

	{PermFileView, "file", "浏览文件与回收站", "Browse files and trash", "浏览目录、搜索文件、查看回收站与配额状态", "Browse directories, search files, view trash and quota status", PermCategoryView, false, nil},
	{PermFileManage, "file", "文件变更（上传/编辑/移动/删除/权限/压缩解压/回收站/版本恢复/配额配置与刷新）", "Manage files (upload/edit/move/delete/permissions/archive/trash/version restore/quota)", "上传、编辑、移动、删除文件，修改权限，压缩解压，回收站与版本恢复，配额配置与刷新", "Upload, edit, move and delete files, change permissions, archive/extract, restore trash and versions, configure and refresh quotas", PermCategoryManage, false, []string{PermFileView}},
	{PermFileDownload, "file", "下载文件与打包下载", "Download files and archives", "下载单个文件、打包下载目录与版本内容下载", "Download single files, directory archives and file version contents", PermCategorySensitive, false, []string{PermFileView}},

	{PermSiteView, "site", "查看站点、证书与配置", "View sites, certificates and configuration", "查看站点清单、详情、日志、证书与 PHP-FPM pool", "View site list, details, logs, certificates and PHP-FPM pools", PermCategoryView, false, nil},
	{PermSiteManage, "site", "管理站点、证书、配置、安全头/TLS/OCSP、配置迁移", "Manage sites, certificates, configuration, security headers/TLS/OCSP and migration", "创建、修改、启停、删除站点，管理证书、代理、安全头、TLS、OCSP 与配置迁移", "Create, edit, enable/disable and delete sites; manage certificates, proxies, security headers, TLS, OCSP and config migration", PermCategoryManage, false, []string{PermSiteView}},
	{PermSiteCertExport, "site", "导出站点证书（含私钥 ZIP）", "Export site certificate (ZIP including private key)", "导出站点证书与私钥压缩包（敏感，仅内置管理员）", "Export the site certificate and private key archive (sensitive, built-in admin only)", PermCategorySensitive, true, []string{PermSiteView}},

	{PermDatabaseView, "database", "查看数据库实例、库表与用户", "View database instances, tables and users", "查看数据库实例、库、表、用户、慢日志与 Redis 信息", "View database instances, databases, tables, users, slow logs and Redis info", PermCategoryView, false, nil},
	{PermDatabaseManage, "database", "管理数据库实例、库、用户、数据与导入导出", "Manage database instances, databases, users, data and import/export", "管理实例凭据、库表用户、行数据、SQL 执行、Redis 键与备份导入导出", "Manage instance credentials, databases, tables, users, rows, SQL execution, Redis keys and backup import/export", PermCategoryManage, false, []string{PermDatabaseView}},

	{PermTerminalUse, "terminal", "使用 Web 终端（主机与容器终端）", "Use the web terminal (host and container terminals)", "打开主机终端与容器内终端（敏感，仅内置管理员）", "Open host and container terminals (sensitive, built-in admin only)", PermCategorySensitive, true, nil},

	{PermFirewallView, "firewall", "查看防火墙后端、规则、对照与状态", "View firewall backend, rules, comparison and status", "查看防火墙后端状态、规则清单、监听对照与各类规则", "View firewall backend status, rule lists, port comparison and rule groups", PermCategoryView, false, nil},
	{PermFirewallManage, "firewall", "管理全部防火墙规则与设置（含高风险动作）", "Manage all firewall rules and settings (including high-risk actions)", "增删端口/服务/地址/转发/ICMP/出站/地区/应用规则，切换区域与地址伪装", "Add/delete port, service, address, forward, ICMP, outbound, geo and app rules; switch zones and masquerading", PermCategoryManage, false, []string{PermFirewallView}},

	{PermDockerView, "docker", "查看容器、镜像、卷、网络、Compose 与面板应用", "View containers, images, volumes, networks, Compose and panel apps", "查看容器、镜像、卷、网络、Compose 项目、面板应用与日志", "View containers, images, volumes, networks, Compose projects, panel apps and logs", PermCategoryView, false, nil},
	{PermDockerManage, "docker", "管理容器、镜像、卷、网络、Compose 与面板应用", "Manage containers, images, volumes, networks, Compose and panel apps", "启停删除容器、拉取构建镜像、管理卷/网络/Compose 与面板应用", "Start/stop/delete containers; pull/build images; manage volumes, networks, Compose projects and panel apps", PermCategoryManage, false, []string{PermDockerView}},

	{PermBackupView, "backup", "查看计划任务、备份任务与还原记录", "View cron jobs, backup jobs and restore records", "查看计划任务、备份任务、执行记录、还原记录与日志", "View cron jobs, backup jobs, runs, restore records and logs", PermCategoryView, false, nil},
	{PermBackupManage, "backup", "管理计划任务与备份任务、手动执行、下载备份产物", "Manage cron/backup jobs, manual runs and download backup artifacts", "创建/编辑/删除/启停计划任务与备份任务，手动执行并下载备份产物", "Create/edit/delete/enable/disable cron and backup jobs, trigger runs and download backup artifacts", PermCategoryManage, false, []string{PermBackupView}},
	{PermBackupRestore, "backup", "备份还原、回退与恢复前快照管理", "Backup restore, rollback and pre-restore snapshot management", "执行还原预检、还原、回退与恢复前快照删除", "Preview and execute restores, roll back and delete pre-restore snapshots", PermCategorySensitive, false, []string{PermBackupView}},

	{PermEnvView, "env", "查看环境目录、实况、任务与包清单", "View environment catalog, status, tasks and package lists", "查看环境全景、配置、任务、包清单与 PHP 版本", "View environment overview, configuration, tasks, package lists and PHP versions", PermCategoryView, false, nil},
	{PermEnvManage, "env", "管理环境安装/升级/卸载/服务/配置/包与扩展（含包清单导出）", "Manage environment install/upgrade/uninstall/service/config/packages and extensions (including package export)", "安装升级卸载环境、启停服务、保存配置、管理包与扩展并导出包清单", "Install/upgrade/uninstall environments, manage services, save configuration, manage packages/extensions and export package lists", PermCategoryManage, false, []string{PermEnvView}},

	{PermAppView, "app", "查看应用、部署模板与任务", "View apps, deployment templates and tasks", "查看应用列表、任务详情与部署模板", "View app lists, task details and deployment templates", PermCategoryView, false, nil},
	{PermAppManage, "app", "管理应用、自定义模板、已部署应用与备份", "Manage apps, custom templates, deployed apps and backups", "创建删除应用、修改参数健康检查、启停服务、管理自定义模板与已部署应用备份", "Create/delete apps, edit parameters and health checks, manage services, custom templates and deployed app backups", PermCategoryManage, false, []string{PermAppView}},

	{PermDbToolsView, "dbtools", "查看数据库工具清单与就绪度", "View DB tools list and readiness", "查看工具部署状态、任务与依赖就绪度", "View tool deployment status, tasks and dependency readiness", PermCategoryView, false, nil},
	{PermDbToolsManage, "dbtools", "管理工具安装/升级/卸载与凭据轮换", "Manage tool install/upgrade/uninstall and credential rotation", "安装、升级、卸载工具并轮换工具凭据", "Install, upgrade and uninstall tools and rotate tool credentials", PermCategoryManage, false, []string{PermDbToolsView}},
	{PermDbToolsAccess, "dbtools", "打开/访问数据库工具", "Open and access DB tools", "打开数据库工具管理界面（敏感，仅内置管理员）", "Open the DB tool management interface (sensitive, built-in admin only)", PermCategorySensitive, true, []string{PermDbToolsView}},

	{PermK8sView, "k8s", "查看集群、工作负载与资源", "View clusters, workloads and resources", "查看集群状态、命名空间、Deployment、Pod 与日志", "View cluster status, namespaces, deployments, pods and logs", PermCategoryView, false, nil},
	{PermK8sManage, "k8s", "管理 K8s 资源", "Manage Kubernetes resources", "保存/清除 kubeconfig，扩缩容、重启 Deployment 与删除 Pod", "Save/clear kubeconfig, scale and restart deployments, delete pods", PermCategoryManage, false, []string{PermK8sView}},

	// v2.13（B.2-8）：迁移模块两键（非保留；manage 蕴含 view）。
	{PermMigrationView, "migration", "查看迁移预览、任务、标准版切换计划与残留清理预览", "View migration preview, tasks, standard-version switch plans and cleanup preview", "查看迁移预览清单、迁移任务与结果、标准版切换预检计划与残留清理预览", "View migration preview lists, migration tasks and results, standard-version switch prechecks and cleanup previews", PermCategoryView, false, nil},
	{PermMigrationManage, "migration", "管理迁移：开始迁移 / 回滚 / 标准版切换 / 切换回滚 / 清理与恢复", "Manage migration: apply / rollback / standard-version switch / switch rollback / cleanup and restore", "发起迁移与回滚、执行标准版切换与切换回滚、执行残留清理与恢复", "Start migration and rollback, execute standard-version switch and switch rollback, run cleanup and restore", PermCategoryManage, false, []string{PermMigrationView}},

	// v2.14（B.1）：服务器安全两键（非保留；manage 蕴含 view）。
	{PermSecurityView, "security", "查看 SSH 配置、登录防护、系统用户与授权、安全巡检与安全更新", "View SSH configuration, login protection, system users/grants, security checks and updates", "查看 SSH 配置与公钥、fail2ban 状态与日志、系统用户与用户组、sudo 授权摘要、安全巡检与安全更新", "View SSH configuration and keys, fail2ban status and logs, system users and groups, sudo grant summaries, security checks and updates", PermCategoryView, false, nil},
	{PermSecurityManage, "security", "管理服务器安全：SSH 配置、公钥、fail2ban、系统用户与授权、巡检修复、安全更新", "Manage server security: SSH configuration, keys, fail2ban, system users/grants, check fixes and updates", "修改 SSH 安全项、管理访问公钥、安装与启停 fail2ban、管理 sshd jail 与封禁、维护系统用户与用户组、管理 sudo 授权、执行巡检修复与安全更新安装", "Modify SSH security items, manage authorized keys, install and control fail2ban, manage the sshd jail and bans, maintain system users and groups, manage sudo grants, fix check items and install security updates", PermCategoryManage, false, []string{PermSecurityView}},
}

var (
	permissionIndex = func() map[string]PermissionDef {
		m := make(map[string]PermissionDef, len(permissionCatalog))
		for _, p := range permissionCatalog {
			m[p.Code] = p
		}
		return m
	}()
	readonlyPermissionCodes = func() []string {
		var out []string
		for _, p := range permissionCatalog {
			if p.Category == PermCategoryView {
				out = append(out, p.Code)
			}
		}
		return out
	}()
	allPermissionCodes = func() []string {
		out := make([]string, 0, len(permissionCatalog))
		for _, p := range permissionCatalog {
			out = append(out, p.Code)
		}
		return out
	}()
)

// PermissionCatalog 返回权限目录（按 groups 顺序与组内目录序排列）。
func PermissionCatalog() []PermissionDef { return permissionCatalog }

// PermissionGroupList 返回权限分组（顺序与目录一致）。
func PermissionGroupList() []PermissionGroup { return permissionGroups }

// AllPermissionCodes 全部 42 个权限键（目录序；v2.14 起 40→42）。
func AllPermissionCodes() []string { return append([]string(nil), allPermissionCodes...) }

// ReadonlyPermissions 内置 readonly 的 17 个查看键（v2.14 起 16→17）。
func ReadonlyPermissions() []string { return append([]string(nil), readonlyPermissionCodes...) }

// BuiltinPermissions 内置角色有效权限集（admin=42 键全集；readonly=17 查看键）。
func BuiltinPermissions(role string) []string {
	switch role {
	case "admin":
		return AllPermissionCodes()
	case "readonly":
		return ReadonlyPermissions()
	}
	return []string{}
}

// BuiltinRoleName 内置角色展示名（按语言；自定义角色直接返回角色名）。
func BuiltinRoleName(role, lang string) string {
	en := strings.HasPrefix(strings.ToLower(lang), "en")
	switch role {
	case "admin":
		if en {
			return "Administrator"
		}
		return "管理员"
	case "readonly":
		if en {
			return "Read-only"
		}
		return "只读用户"
	}
	return role
}

// BuiltinRoleDisplayNames 内置角色展示名（唯一性校验须含内置角色名）。
func BuiltinRoleDisplayNames() []string {
	return []string{"管理员", "Administrator", "只读用户", "Read-only", "admin", "readonly"}
}

// PermissionDefOf 按权限键查目录项。
func PermissionDefOf(code string) (PermissionDef, bool) {
	p, ok := permissionIndex[code]
	return p, ok
}

// NormalizePermissionSet 校验并规范化权限集合（v2.12 §B role/create 规则）：
// 非空 → 逐项 ∈ 目录 → 不含保留权限 → 自动补齐 implies（递归）→ 按目录顺序去重。
func NormalizePermissionSet(input []string) ([]string, *errcode.FieldError) {
	if len(input) == 0 {
		fe := errcode.Field("permissions", "至少选择一个权限", "Select at least one permission")
		return nil, &fe
	}
	want := make(map[string]bool, len(input))
	for _, raw := range input {
		code := strings.TrimSpace(raw)
		def, ok := permissionIndex[code]
		if !ok {
			fe := errcode.Field("permissions", "未知权限："+raw, "Unknown permission: "+raw)
			return nil, &fe
		}
		if def.Reserved {
			fe := errcode.Field("permissions", "该权限仅管理员可用", "This permission is for administrators only")
			return nil, &fe
		}
		want[code] = true
	}
	// 递归补齐蕴含。
	stack := make([]string, 0, len(want))
	for code := range want {
		stack = append(stack, code)
	}
	for len(stack) > 0 {
		code := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		def := permissionIndex[code]
		for _, imp := range def.Implies {
			if !want[imp] {
				want[imp] = true
				stack = append(stack, imp)
			}
		}
	}
	out := make([]string, 0, len(want))
	for _, def := range permissionCatalog {
		if want[def.Code] {
			out = append(out, def.Code)
		}
	}
	return out, nil
}

// NormalizeRolePermissions 读取侧规范化（角色表已保存规范化集合；防御异常数据
// 时自动补齐蕴含并按目录序去重，不报错）。
func NormalizeRolePermissions(input []string) []string {
	set := make(map[string]bool, len(input))
	var stack []string
	for _, code := range input {
		if def, ok := permissionIndex[code]; ok {
			if !set[code] {
				set[code] = true
				stack = append(stack, code)
			}
			_ = def
		}
	}
	for len(stack) > 0 {
		code := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, imp := range permissionIndex[code].Implies {
			if !set[imp] {
				set[imp] = true
				stack = append(stack, imp)
			}
		}
	}
	out := make([]string, 0, len(set))
	for _, def := range permissionCatalog {
		if set[def.Code] {
			out = append(out, def.Code)
		}
	}
	return out
}
