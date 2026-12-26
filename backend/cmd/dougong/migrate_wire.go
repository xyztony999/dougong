package main

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/acme"
	"github.com/dougong/dougong/backend/internal/adapter/appx"
	"github.com/dougong/dougong/backend/internal/adapter/cronx"
	"github.com/dougong/dougong/backend/internal/adapter/dbmongo"
	"github.com/dougong/dougong/backend/internal/adapter/dbmysql"
	"github.com/dougong/dougong/backend/internal/adapter/dbredis"
	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/adapter/netlisten"
	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/adapter/phpfpm"
	"github.com/dougong/dougong/backend/internal/adapter/pmx"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/config"
	appsvc "github.com/dougong/dougong/backend/internal/service/appmgmt"
	auditsvc "github.com/dougong/dougong/backend/internal/service/audit"
	cronbacksvc "github.com/dougong/dougong/backend/internal/service/cronback"
	dbmgmtsvc "github.com/dougong/dougong/backend/internal/service/dbmgmt"
	envsvc "github.com/dougong/dougong/backend/internal/service/envmgmt"
	firewallsvc "github.com/dougong/dougong/backend/internal/service/firewall"
	migsvc "github.com/dougong/dougong/backend/internal/service/migration"
	svcsvc "github.com/dougong/dougong/backend/internal/service/servicemgmt"
	sitesvc "github.com/dougong/dougong/backend/internal/service/sitemgmt"
	storeapp "github.com/dougong/dougong/backend/internal/store/appmgmt"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storedbmgmt "github.com/dougong/dougong/backend/internal/store/dbmgmt"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

// migrate_wire.go 是 migration 模块在 cmd 层的装配适配器：
//   - migrateFactsAdapter：ProviderFacts 只读事实源（各提供方既有读契约）；
//   - migrateEnvAdapter / migratePackageAdapter：env-mgmt OHS（B.2-1 外部环境
//     登记 + 环境来源维度；B.2-2 标准版包通道复用，不触发 bootstrap）；
//   - migrateSiteAdapter：site-mgmt nginx 纳管来源登记 OHS（B.2-3）；
//   - migrateDBAdapter：database-mgmt 外部实例登记与凭据接管 OHS（B.2-4）；
//   - migrateCronAdapter：cron-backup 计划任务接管/导入 OHS（B.2-5）；
//   - migrateFirewallAdapter：firewall 防火墙规则导入 OHS（B.2-6）；
//   - migrateNodeAdapter：app-mgmt Node 项目接管登记 OHS（B.2-7）；
//   - newMigrationCLIService：CLI `migrate-bt` 的进程内 service 装配（同样
//     注入真实提供方 OHS；复用 service 层与任务台账/互斥/审计；同步 worker）。
//
// 提供方 OHS 均在其模块内落码并接入既有读路径/呈现口径（env-mgmt EnvList /
// site-mgmt 站点扫描 / database-mgmt 实例档案 / cron-backup crontab / firewall
// 后端规则 / app-mgmt 应用档案）；本文件只做跨包类型转换与注入，不虚构成功。

// migrateFactsAdapter 使用既有提供方读契约组装 FactsSnapshot（读取失败按项跳过
// 并记日志，保守 processed=false）。
type migrateFactsAdapter struct {
	sites *sitesvc.Service
	envs  *envsvc.Service
	dbs   *dbmgmtsvc.Service
	crons *cronbacksvc.Service
	apps  *appsvc.Service
}

// Load 实现 migsvc.ProviderFacts。
func (a *migrateFactsAdapter) Load(ctx context.Context) (migsvc.FactsSnapshot, error) {
	snap := migsvc.FactsSnapshot{Envs: map[string]migsvc.EnvFact{}}
	if a == nil {
		return snap, nil
	}
	if a.sites != nil {
		if res, err := a.sites.ListSites(ctx, ""); err != nil {
			slog.WarnContext(ctx, "migration facts: list sites", "err", err)
		} else {
			for _, it := range res.Items {
				snap.Sites = append(snap.Sites, migsvc.SiteFact{
					Domains: it.ServerNames, SourceFile: it.SourceFile,
				})
			}
		}
		if cres, err := a.sites.CertList(ctx, "", ""); err != nil {
			slog.WarnContext(ctx, "migration facts: list certs", "err", err)
		} else {
			for _, c := range cres.Items {
				snap.Certs = append(snap.Certs, migsvc.CertFact{Domains: c.Domains})
			}
		}
	}
	if a.envs != nil {
		if res, err := a.envs.EnvList(ctx); err != nil {
			slog.WarnContext(ctx, "migration facts: env list", "err", err)
		} else {
			for _, it := range res.Items {
				installed := it.Installed != nil && *it.Installed
				if !installed {
					continue
				}
				// B.2-1 落码后按环境来源维度区分：external_bt=外部（宝塔装），
				// 其余（standard / 未标注）=系统包管理器标准版。
				standard := true
				if it.Source != nil && *it.Source == envsvc.ExternalEnvSourceBT {
					standard = false
				}
				f := migsvc.EnvFact{
					Installed: true,
					Standard:  standard,
					Running:   it.ServiceRunning,
					Unit:      it.UnitName,
				}
				if it.Version != nil {
					f.Version = *it.Version
				}
				snap.Envs[it.EnvType] = f
			}
		}
	}
	if a.dbs != nil {
		if res, err := a.dbs.ListInstances(ctx, ""); err != nil {
			slog.WarnContext(ctx, "migration facts: list instances", "err", err)
		} else {
			for _, it := range res.Items {
				f := migsvc.DBFact{
					Engine: it.Engine, ConnMode: it.ConnMode, InstanceID: it.ID,
				}
				if it.Host != nil {
					f.Host = *it.Host
				}
				if it.Port != nil {
					f.Port = *it.Port
				}
				if it.SocketPath != nil {
					f.SocketPath = *it.SocketPath
				}
				if it.Version != nil {
					f.Version = *it.Version
				}
				snap.Databases = append(snap.Databases, f)
			}
		}
	}
	if a.crons != nil {
		if res, err := a.crons.ListCronJobs(ctx); err != nil {
			slog.WarnContext(ctx, "migration facts: list cron jobs", "err", err)
		} else {
			for _, it := range res.Items {
				snap.Crons = append(snap.Crons, migsvc.CronFact{
					Expr: it.Expr, Command: it.Command, Source: it.Source,
				})
			}
		}
	}
	if a.apps != nil {
		if res, err := a.apps.AppList(ctx, ""); err != nil {
			slog.WarnContext(ctx, "migration facts: app list", "err", err)
		} else {
			for _, it := range res.Items {
				if it.Runtime != storeapp.RuntimeNode {
					continue
				}
				snap.NodeProjects = append(snap.NodeProjects, migsvc.NodeFact{Name: it.Name, ProjectDir: it.Dir})
			}
		}
	}
	return snap, nil
}

// ---- B.2-1 env-mgmt 外部环境登记适配器 ----

type envRegistryProvider interface {
	RegisterExternalEnv(ctx context.Context, env envsvc.ExternalEnv) error
	RemoveExternalEnvRegistration(ctx context.Context, envType, installRoot string) error
	ListExternalEnvs(ctx context.Context) ([]envsvc.ExternalEnv, error)
}

type migrateEnvAdapter struct{ svc envRegistryProvider }

func toProviderExternalEnv(env migsvc.ExternalEnv) envsvc.ExternalEnv {
	return envsvc.ExternalEnv{
		EnvType:     env.EnvType,
		Engine:      env.Engine,
		BinaryPath:  env.BinaryPath,
		ConfigRoot:  env.ConfigRoot,
		DataDir:     env.DataDir,
		ServiceUnit: env.ServiceUnit,
		Version:     env.Version,
		InitMode:    env.InitMode,
		Source:      env.Source,
		InstallRoot: env.InstallRoot,
	}
}

func fromProviderExternalEnv(env envsvc.ExternalEnv) migsvc.ExternalEnv {
	return migsvc.ExternalEnv{
		EnvType:     env.EnvType,
		Engine:      env.Engine,
		BinaryPath:  env.BinaryPath,
		ConfigRoot:  env.ConfigRoot,
		DataDir:     env.DataDir,
		ServiceUnit: env.ServiceUnit,
		Version:     env.Version,
		InitMode:    env.InitMode,
		Source:      env.Source,
		InstallRoot: env.InstallRoot,
	}
}

// RegisterExternalEnv 实现 migsvc.ExternalEnvRegistry（B.2-1）。
func (a migrateEnvAdapter) RegisterExternalEnv(ctx context.Context, env migsvc.ExternalEnv) error {
	if a.svc == nil {
		return migsvc.ErrProviderUnwired
	}
	return a.svc.RegisterExternalEnv(ctx, toProviderExternalEnv(env))
}

// RemoveExternalEnvRegistration 实现 migsvc.ExternalEnvRegistry（B.2-1）。
func (a migrateEnvAdapter) RemoveExternalEnvRegistration(ctx context.Context, envType, installRoot string) error {
	if a.svc == nil {
		return migsvc.ErrProviderUnwired
	}
	return a.svc.RemoveExternalEnvRegistration(ctx, envType, installRoot)
}

// ListExternalEnvs 实现 migsvc.ExternalEnvRegistry（B.2-1）。
func (a migrateEnvAdapter) ListExternalEnvs(ctx context.Context) ([]migsvc.ExternalEnv, error) {
	if a.svc == nil {
		return nil, migsvc.ErrProviderUnwired
	}
	envs, err := a.svc.ListExternalEnvs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]migsvc.ExternalEnv, 0, len(envs))
	for _, e := range envs {
		out = append(out, fromProviderExternalEnv(e))
	}
	return out, nil
}

// ---- B.2-2 env-mgmt 标准版包通道适配器 ----

type standardPackageProvider interface {
	InstallStandardEnv(ctx context.Context, envType string, opts envsvc.StandardInstallOptions) error
	CandidateVersion(ctx context.Context, envType string) (string, error)
	UninstallStandardEnv(ctx context.Context, envType string) error
}

type migratePackageAdapter struct{ svc standardPackageProvider }

// CandidateVersion 读取候选标准版版本（B.2-2）。
func (a migratePackageAdapter) CandidateVersion(ctx context.Context, envType string) (string, error) {
	if a.svc == nil {
		return "", migsvc.ErrProviderUnwired
	}
	return a.svc.CandidateVersion(ctx, envType)
}

// InstallStandardEnv 安装发行版标准版包（不触发安装后配置就绪引导，B.2-2）。
func (a migratePackageAdapter) InstallStandardEnv(ctx context.Context, envType string, opts migsvc.StandardInstallOptions) error {
	if a.svc == nil {
		return migsvc.ErrProviderUnwired
	}
	return a.svc.InstallStandardEnv(ctx, envType, envsvc.StandardInstallOptions{
		SkipPostInstallBootstrap: opts.SkipPostInstallBootstrap,
	})
}

// UninstallStandardEnv 卸载标准版包（不删业务数据，B.2-2）。
func (a migratePackageAdapter) UninstallStandardEnv(ctx context.Context, envType string) error {
	if a.svc == nil {
		return migsvc.ErrProviderUnwired
	}
	return a.svc.UninstallStandardEnv(ctx, envType)
}

// ---- B.2-3 site-mgmt nginx 纳管来源登记适配器 ----

type nginxAdoptionProvider interface {
	RegisterNginxAdoptionSource(ctx context.Context, src sitesvc.NginxAdoptionSource) error
	RemoveNginxAdoptionSource(ctx context.Context, confRoot string) error
}

type migrateSiteAdapter struct{ reg nginxAdoptionProvider }

// RegisterNginxAdoptionSource 实现 migsvc.NginxAdoptionSourceRegistry（B.2-3）。
func (a migrateSiteAdapter) RegisterNginxAdoptionSource(ctx context.Context, src migsvc.NginxAdoptionSource) error {
	if a.reg == nil {
		return migsvc.ErrProviderUnwired
	}
	return a.reg.RegisterNginxAdoptionSource(ctx, sitesvc.NginxAdoptionSource{
		BinaryPath: src.BinaryPath,
		ConfRoot:   src.ConfRoot,
		VhostDir:   src.VhostDir,
		CertDir:    src.CertDir,
		Source:     src.Source,
	})
}

// RemoveNginxAdoptionSource 实现 migsvc.NginxAdoptionSourceRegistry（B.2-3）。
func (a migrateSiteAdapter) RemoveNginxAdoptionSource(ctx context.Context, confRoot string) error {
	if a.reg == nil {
		return migsvc.ErrProviderUnwired
	}
	return a.reg.RemoveNginxAdoptionSource(ctx, confRoot)
}

// ---- B.2-4 database-mgmt 外部实例登记适配器 ----

type externalInstanceProvider interface {
	RegisterExternalInstance(ctx context.Context, reg dbmgmtsvc.ExternalInstanceRegistration) (dbmgmtsvc.InstanceRegistrationResult, error)
	RemoveExternalInstanceRegistration(ctx context.Context, engine, identityKey string) error
}

type migrateDBAdapter struct{ svc externalInstanceProvider }

// RegisterExternalInstance 实现 migsvc.ExternalInstanceRegistry（B.2-4）。
func (a migrateDBAdapter) RegisterExternalInstance(ctx context.Context, reg migsvc.ExternalInstanceRegistration) (migsvc.InstanceRegistrationResult, error) {
	if a.svc == nil {
		return migsvc.InstanceRegistrationResult{}, migsvc.ErrProviderUnwired
	}
	preg := dbmgmtsvc.ExternalInstanceRegistration{
		Engine:      reg.Engine,
		ConnMode:    reg.ConnMode,
		Host:        reg.Host,
		Port:        reg.Port,
		SocketPath:  reg.SocketPath,
		Version:     reg.Version,
		DataDir:     reg.DataDir,
		DisplayName: reg.DisplayName,
		Source:      reg.Source,
	}
	if reg.Credentials != nil {
		preg.Credentials = &dbmgmtsvc.ExternalInstanceCredentials{
			Username: reg.Credentials.Username,
			Password: reg.Credentials.Password,
		}
	}
	res, err := a.svc.RegisterExternalInstance(ctx, preg)
	if err != nil {
		return migsvc.InstanceRegistrationResult{}, err
	}
	return migsvc.InstanceRegistrationResult{
		Status:     res.Status,
		InstanceID: res.InstanceID,
		Reason:     res.Reason,
	}, nil
}

// RemoveExternalInstanceRegistration 实现 migsvc.ExternalInstanceRegistry（B.2-4）。
func (a migrateDBAdapter) RemoveExternalInstanceRegistration(ctx context.Context, engine, identityKey string) error {
	if a.svc == nil {
		return migsvc.ErrProviderUnwired
	}
	return a.svc.RemoveExternalInstanceRegistration(ctx, engine, identityKey)
}

// ---- B.2-5 cron-backup 计划任务接管/导入适配器 ----

type btCronProvider interface {
	ImportBtCronJobs(ctx context.Context, jobs []cronbacksvc.BtCronImport) ([]cronbacksvc.CronImportResult, error)
	RemoveImportedCronJob(ctx context.Context, signature string) error
}

type migrateCronAdapter struct{ svc btCronProvider }

// ImportBtCronJobs 实现 migsvc.BtCronImporter（B.2-5）。
func (a migrateCronAdapter) ImportBtCronJobs(ctx context.Context, jobs []migsvc.BtCronImport) ([]migsvc.CronImportResult, error) {
	if a.svc == nil {
		return nil, migsvc.ErrProviderUnwired
	}
	pjobs := make([]cronbacksvc.BtCronImport, 0, len(jobs))
	for _, j := range jobs {
		pjobs = append(pjobs, cronbacksvc.BtCronImport{
			Mode:               j.Mode,
			Name:               j.Name,
			Expr:               j.Expr,
			Command:            j.Command,
			Remark:             j.Remark,
			Signature:          j.Signature,
			DependsOnPanelPath: j.DependsOnPanelPath,
		})
	}
	res, err := a.svc.ImportBtCronJobs(ctx, pjobs)
	if err != nil {
		return nil, err
	}
	out := make([]migsvc.CronImportResult, 0, len(res))
	for _, r := range res {
		out = append(out, migsvc.CronImportResult{
			ItemID:        r.ItemID,
			Result:        r.Result,
			TaskSignature: r.TaskSignature,
			Reason:        r.Reason,
		})
	}
	return out, nil
}

// RemoveImportedCronJob 实现 migsvc.BtCronImporter（B.2-5）。
func (a migrateCronAdapter) RemoveImportedCronJob(ctx context.Context, signature string) error {
	if a.svc == nil {
		return migsvc.ErrProviderUnwired
	}
	return a.svc.RemoveImportedCronJob(ctx, signature)
}

// ---- B.2-6 firewall 规则导入适配器 ----

type btFirewallProvider interface {
	ImportBtFirewallRules(ctx context.Context, rules []firewallsvc.BtFirewallRule) ([]firewallsvc.FirewallRuleImportResult, error)
	RemoveImportedFirewallRules(ctx context.Context, refs []firewallsvc.FirewallRuleRef) error
}

type migrateFirewallAdapter struct{ svc btFirewallProvider }

// ImportBtFirewallRules 实现 migsvc.BtFirewallRuleImporter（B.2-6）。
func (a migrateFirewallAdapter) ImportBtFirewallRules(ctx context.Context, rules []migsvc.BtFirewallRule) ([]migsvc.FirewallRuleImportResult, error) {
	if a.svc == nil {
		return nil, migsvc.ErrProviderUnwired
	}
	prules := make([]firewallsvc.BtFirewallRule, 0, len(rules))
	for _, r := range rules {
		prules = append(prules, firewallsvc.BtFirewallRule{
			PortRange: r.PortRange, Protocol: r.Protocol, Source: r.Source, Action: r.Action,
		})
	}
	res, err := a.svc.ImportBtFirewallRules(ctx, prules)
	if err != nil {
		return nil, err
	}
	out := make([]migsvc.FirewallRuleImportResult, 0, len(res))
	for _, r := range res {
		out = append(out, migsvc.FirewallRuleImportResult{
			PortRange: r.PortRange, Protocol: r.Protocol, Source: r.Source,
			Result: r.Result, Reason: r.Reason,
		})
	}
	return out, nil
}

// RemoveImportedFirewallRules 实现 migsvc.BtFirewallRuleImporter（B.2-6）。
func (a migrateFirewallAdapter) RemoveImportedFirewallRules(ctx context.Context, refs []migsvc.FirewallRuleRef) error {
	if a.svc == nil {
		return migsvc.ErrProviderUnwired
	}
	prefs := make([]firewallsvc.FirewallRuleRef, 0, len(refs))
	for _, r := range refs {
		prefs = append(prefs, firewallsvc.FirewallRuleRef{
			PortRange: r.PortRange, Protocol: r.Protocol, Source: r.Source,
		})
	}
	return a.svc.RemoveImportedFirewallRules(ctx, prefs)
}

// ---- B.2-7 app-mgmt Node 项目接管适配器 ----

type nodeProjectProvider interface {
	AdoptNodeProject(ctx context.Context, p appsvc.BtNodeProject) (appsvc.NodeProjectAdoptionResult, error)
	ReleaseNodeProjectAdoption(ctx context.Context, name string) error
}

type migrateNodeAdapter struct{ svc nodeProjectProvider }

// AdoptNodeProject 实现 migsvc.NodeProjectAdopter（B.2-7）。
func (a migrateNodeAdapter) AdoptNodeProject(ctx context.Context, p migsvc.BtNodeProject) (migsvc.NodeProjectAdoptionResult, error) {
	if a.svc == nil {
		return migsvc.NodeProjectAdoptionResult{}, migsvc.ErrProviderUnwired
	}
	res, err := a.svc.AdoptNodeProject(ctx, appsvc.BtNodeProject{
		Name:           p.Name,
		ProjectDir:     p.ProjectDir,
		NodeVersion:    p.NodeVersion,
		StartCommand:   p.StartCommand,
		Port:           p.Port,
		Domains:        p.Domains,
		PM2ProcessName: p.PM2ProcessName,
	})
	if err != nil {
		return migsvc.NodeProjectAdoptionResult{}, err
	}
	return migsvc.NodeProjectAdoptionResult{Status: res.Status, Reason: res.Reason}, nil
}

// ReleaseNodeProjectAdoption 实现 migsvc.NodeProjectAdopter（B.2-7）。
func (a migrateNodeAdapter) ReleaseNodeProjectAdoption(ctx context.Context, name string) error {
	if a.svc == nil {
		return migsvc.ErrProviderUnwired
	}
	return a.svc.ReleaseNodeProjectAdoption(ctx, name)
}

// ---- CLI 进程内装配 ----

// newMigrationCLIService 构造 CLI `migrate-bt` 使用的进程内迁移 service：
// 复用同一 service 层/任务台账/全机互斥/审计（source=cli）；worker 同步执行至
// 终态；注入与 main 同源的真实提供方 OHS（不再回落 Unwired 占位）。
func newMigrationCLIService(cfg *config.Config, db *sql.DB, panelDataDir string) *migsvc.Service {
	p := migsvc.DefaultPlatform()
	sysdGw := sysd.NewGateway(svcsvc.ActionWaitLimit)
	envPackGw := envpack.NewGateway()
	nginxBin, sitesConfRoot := "nginx", "/etc/nginx"
	acmeDir := "https://acme-v02.api.letsencrypt.org/directory"
	if cfg != nil {
		envPackGw.SetNpmRegistry(cfg.Tools.NpmRegistry)
		nginxBin, sitesConfRoot = cfg.Sites.NginxBin, cfg.Sites.ConfRoot
		if cfg.ACME.DirectoryURL != "" {
			acmeDir = cfg.ACME.DirectoryURL
		}
	}
	envSvc := envsvc.New(envPackGw, sysdGw, storeenv.New(db), envsvc.Options{DataDir: panelDataDir})
	siteReg := sitesvc.NewNginxAdoptionRegistry(panelDataDir)
	auditSvc := auditsvc.New(storeauth.New(db).Audit(), time.Now)
	siteSvc := sitesvc.New(nginxx.NewGateway(nginxBin, sitesConfRoot, sitesvc.ScanDirNames),
		phpfpm.NewGateway(), acme.NewGateway(acmeDir, panelDataDir),
		storesitemgmt.New(db), auditSvc, sitesvc.Options{DataDir: panelDataDir})

	var dbRegistry migsvc.ExternalInstanceRegistry = migsvc.UnwiredDBRegistry{}
	var dbSvc *dbmgmtsvc.Service
	var fwSvc *firewallsvc.Service
	var cronSvc *cronbacksvc.Service
	if cfg != nil {
		if vault, err := dbmgmtsvc.OpenVault(panelDataDir); err == nil {
			dbSvc = dbmgmtsvc.New(dbmgmtsvc.AdaptStore(storedbmgmt.New(db)),
				dbmysql.NewGateway(cfg.DB.MySQLBin, cfg.DB.MysqldumpBin),
				dbredis.NewGateway(cfg.DB.RedisCliBin),
				dbmongo.NewGateway(), vault, nil)
			dbSvc.SetDataDir(panelDataDir)
			dbRegistry = migrateDBAdapter{svc: dbSvc}
		} else {
			slog.Warn("migrate-bt: open credential vault failed; database OHS degraded", "err", err)
		}
		cronSvc = cronbacksvc.New(cronx.New(cfg.Cron.CrontabBin),
			cronx.NewLogSource(cfg.Cron.JournalctlBin), cronx.NewRunner(cfg.Cron.ShellBin),
			nil, nil, nil, nil, panelDataDir)
		panelPort := uint16(0)
		if port, perr := panelListenPort(cfg.Addr); perr == nil {
			panelPort = port
		}
		fwSvc = firewallsvc.New(firewallx.New(), netlisten.New(), firewallsvc.StaticPanelListen(panelPort),
			nil, firewallsvc.WithDataDir(panelDataDir))
	} else {
		cronSvc = cronbacksvc.New(cronx.New(""), nil, nil, nil, nil, nil, nil, panelDataDir)
		fwSvc = firewallsvc.New(firewallx.New(), netlisten.New(), firewallsvc.StaticPanelListen(0), nil)
	}
	appSvc := appsvc.New(appx.New(), sysdGw, storeapp.New(db), appsvc.Options{
		EnvReady: envSvc, Node: appx.New(), PM2: pmx.New(), DataDir: panelDataDir,
	})
	return migsvc.New(storemig.New(db), migsvc.Options{
		DataDir:          panelDataDir,
		Platform:         &p,
		Sysd:             sysdGw,
		EnvRegistry:      migrateEnvAdapter{svc: envSvc},
		Packages:         migratePackageAdapter{svc: envSvc},
		SiteRegistry:     migrateSiteAdapter{reg: siteReg},
		DBRegistry:       dbRegistry,
		CronImporter:     migrateCronAdapter{svc: cronSvc},
		FirewallImporter: migrateFirewallAdapter{svc: fwSvc},
		NodeAdopter:      migrateNodeAdapter{svc: appSvc},
		Facts: &migrateFactsAdapter{
			sites: siteSvc, envs: envSvc, dbs: dbSvc, crons: cronSvc, apps: appSvc,
		},
		Spawn: func(f func()) { f() }, // CLI 写命令同步执行至终态（D-19）
	})
}

// 编译期断言：各适配器实现迁移侧消费契约。
var (
	_ migsvc.ExternalEnvRegistry         = migrateEnvAdapter{}
	_ migsvc.StandardPackageGateway      = migratePackageAdapter{}
	_ migsvc.NginxAdoptionSourceRegistry = migrateSiteAdapter{}
	_ migsvc.ExternalInstanceRegistry    = migrateDBAdapter{}
	_ migsvc.BtCronImporter              = migrateCronAdapter{}
	_ migsvc.BtFirewallRuleImporter      = migrateFirewallAdapter{}
	_ migsvc.NodeProjectAdopter          = migrateNodeAdapter{}
)
