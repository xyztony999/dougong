package migration

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/sysd"
)

// ports.go 定义迁移模块的全部外部依赖契约（接口定义在消费方 —— backend-01 §1；
// 生产由 main 装配，测试注入替身；全部注入面可测试，D-03）。

// Actor 是任务发起者快照（Web 会话用户名 / CLI 本地用户名；source=web|cli）。
type Actor struct {
	Name   string
	Source string
}

// ErrProviderUnwired 表示提供方 OHS 尚未装配（main 未注入实现时返回明确错误，
// 不虚构成功；集成阶段接入提供方实现后替换）。
var ErrProviderUnwired = errors.New("migration: provider OHS not wired")

// ErrManualRequired 是提供方/适配器标记「需人工处理」的哨兵错误（回滚结果
// 记为 manual 而非 failed；不强行撤销/覆盖，I-05）。
var ErrManualRequired = errors.New("migration: manual intervention required")

// ---- 平台与 systemd ----

// Platform 是本机平台事实（非 Linux / 无 systemd 时 MIG_023 拒绝；发行版族决定
// 标准版切换支持矩阵）。
type Platform struct {
	GOOS    string
	Family  string // apt | dnf | yum | ""
	Systemd bool
	Distro  string
}

// Supported 判断平台是否满足迁移前置（Linux + systemd）。
func (p Platform) Supported() bool { return p.GOOS == "linux" && p.Systemd }

// SwitchPlatformSupported 判断标准版切换平台矩阵（首批 Debian/Ubuntu apt）。
func (p Platform) SwitchPlatformSupported() bool { return p.Supported() && p.Family == "apt" }

// DefaultPlatform 探测本机平台（Linux + systemd + 包管理器族）。
func DefaultPlatform() Platform {
	p := Platform{GOOS: runtime.GOOS}
	if _, err := os.Stat("/run/systemd/system"); err == nil {
		p.Systemd = true
	}
	p.Family, p.Distro = detectDistroFamily()
	return p
}

// detectDistroFamily 依据包管理器存在性判定发行版族（apt / dnf / yum）。
func detectDistroFamily() (family, distro string) {
	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, line := range splitLines(string(b)) {
			if v, ok := trimPrefixKV(line, "ID="); ok {
				distro = trimQuotes(v)
			}
		}
	}
	for _, cand := range []struct{ family, path string }{
		{"apt", "/usr/bin/apt-get"},
		{"dnf", "/usr/bin/dnf"},
		{"yum", "/usr/bin/yum"},
	} {
		if _, err := os.Stat(cand.path); err == nil {
			return cand.family, distro
		}
	}
	return "", distro
}

// SysdGateway 是 systemd 共享适配层（service-mgmt SysdGateway）消费契约。
type SysdGateway interface {
	GetUnit(ctx context.Context, name string) (sysd.UnitDetail, error)
	StartUnit(ctx context.Context, name string) (sysd.JobResult, error)
	StopUnit(ctx context.Context, name string) (sysd.JobResult, error)
	RestartUnit(ctx context.Context, name string) (sysd.JobResult, error)
	EnableUnit(ctx context.Context, name string) error
	DisableUnit(ctx context.Context, name string) error
}

// ---- 提供方 OHS 消费契约（api-migration.md §4.5 B.2-1~B.2-7） ----

// ExternalEnv 是外部环境登记载荷（B.2-1 env-mgmt）。
type ExternalEnv struct {
	EnvType     string `json:"envType"`
	Engine      string `json:"engine"`
	BinaryPath  string `json:"binaryPath"`
	ConfigRoot  string `json:"configRoot"`
	DataDir     string `json:"dataDir"`
	ServiceUnit string `json:"serviceUnit"`
	Version     string `json:"version"`
	InitMode    string `json:"initMode"`
	Source      string `json:"source"` // external_bt | standard
	// InstallRoot 为迁移侧扩展字段（switch/list installRoot 呈现与回滚寻址）。
	InstallRoot string `json:"installRoot"`
}

// ExternalEnvRegistry 是 env-mgmt 外部环境登记 OHS（B.2-1）。
type ExternalEnvRegistry interface {
	RegisterExternalEnv(ctx context.Context, env ExternalEnv) error
	RemoveExternalEnvRegistration(ctx context.Context, envType, installRoot string) error
	ListExternalEnvs(ctx context.Context) ([]ExternalEnv, error)
}

// StandardInstallOptions 是标准版安装选项（B.2-2：不触发安装后配置就绪引导）。
type StandardInstallOptions struct {
	SkipPostInstallBootstrap bool
}

// StandardPackageGateway 是 env-mgmt 包管理器通道复用契约（B.2-2）：
// InstallStandardEnv 安装发行版标准版包（不触发 bootstrap）；CandidateVersion
// 读取候选标准版版本（预检用）；UninstallStandardEnv 卸载标准版包（切换回滚且
// uninstallStandardPackage=true 时使用，不删业务数据）。
type StandardPackageGateway interface {
	InstallStandardEnv(ctx context.Context, envType string, opts StandardInstallOptions) error
	CandidateVersion(ctx context.Context, envType string) (string, error)
	UninstallStandardEnv(ctx context.Context, envType string) error
}

// NginxAdoptionSource 是 nginx 纳管来源登记载荷（B.2-3 site-mgmt）。
type NginxAdoptionSource struct {
	BinaryPath string `json:"binaryPath"`
	ConfRoot   string `json:"confRoot"`
	VhostDir   string `json:"vhostDir"`
	CertDir    string `json:"certDir"`
	Source     string `json:"source"`
}

// NginxAdoptionSourceRegistry 是 site-mgmt nginx 纳管来源登记 OHS（B.2-3）。
type NginxAdoptionSourceRegistry interface {
	RegisterNginxAdoptionSource(ctx context.Context, src NginxAdoptionSource) error
	RemoveNginxAdoptionSource(ctx context.Context, confRoot string) error
}

// InstanceCredentials 是外部实例凭据（仅内存态传入提供方加密落库；零回显，
// 不打日志/不序列化）。
type InstanceCredentials struct {
	Username string `json:"-"`
	Password string `json:"-"`
}

// ExternalInstanceRegistration 是外部实例登记与凭据接管载荷（B.2-4 database-mgmt）。
type ExternalInstanceRegistration struct {
	Engine      string               `json:"engine"`   // mysql | mariadb | redis | mongodb
	ConnMode    string               `json:"connMode"` // socket | tcp
	Host        string               `json:"host"`
	Port        int                  `json:"port"`
	SocketPath  string               `json:"socketPath"`
	Version     string               `json:"version"`
	DataDir     string               `json:"dataDir"`
	DisplayName string               `json:"displayName"`
	Source      string               `json:"source"` // external_bt
	Credentials *InstanceCredentials `json:"-"`
}

// 实例登记结果状态（B.2-4：registered / already_exists / credential_missing / unreachable）。
const (
	InstanceRegistered        = "registered"
	InstanceAlreadyExists     = "already_exists"
	InstanceCredentialMissing = "credential_missing"
	InstanceUnreachable       = "unreachable"
)

// InstanceRegistrationResult 是外部实例登记结果。
type InstanceRegistrationResult struct {
	Status     string `json:"status"`
	InstanceID int64  `json:"instanceId"`
	Reason     string `json:"reason"`
}

// ExternalInstanceRegistry 是 database-mgmt 外部实例登记与凭据接管 OHS（B.2-4）。
type ExternalInstanceRegistry interface {
	RegisterExternalInstance(ctx context.Context, reg ExternalInstanceRegistration) (InstanceRegistrationResult, error)
	RemoveExternalInstanceRegistration(ctx context.Context, engine, identityKey string) error
}

// BtCronImport 是计划任务接管/导入载荷（B.2-5 cron-backup）。
type BtCronImport struct {
	Mode               string `json:"mode"` // adopt_existing | import_panel_task
	Name               string `json:"name"`
	Expr               string `json:"expr"`
	Command            string `json:"command"`
	Remark             string `json:"remark"`
	Signature          string `json:"signature"`
	DependsOnPanelPath bool   `json:"dependsOnPanelPath"`
}

// CronImportResult 是计划任务导入结果（Result 取值同 migration_item_result）。
type CronImportResult struct {
	ItemID        string `json:"itemId"`
	Result        string `json:"result"`
	TaskSignature string `json:"taskSignature"`
	Reason        string `json:"reason"`
}

// BtCronImporter 是 cron-backup 计划任务接管登记/导入 OHS（B.2-5）。
type BtCronImporter interface {
	ImportBtCronJobs(ctx context.Context, jobs []BtCronImport) ([]CronImportResult, error)
	RemoveImportedCronJob(ctx context.Context, signature string) error
}

// BtFirewallRule 是防火墙规则导入载荷（B.2-6 firewall）。
type BtFirewallRule struct {
	PortRange string `json:"portRange"`
	Protocol  string `json:"protocol"`
	Source    string `json:"source"`
	Action    string `json:"action"`
}

// FirewallRuleImportResult 是防火墙规则导入结果。
type FirewallRuleImportResult struct {
	PortRange string `json:"portRange"`
	Protocol  string `json:"protocol"`
	Source    string `json:"source"`
	Result    string `json:"result"`
	Reason    string `json:"reason"`
}

// FirewallRuleRef 是移除本次导入规则的引用。
type FirewallRuleRef struct {
	PortRange string `json:"portRange"`
	Protocol  string `json:"protocol"`
	Source    string `json:"source"`
}

// BtFirewallRuleImporter 是 firewall 防火墙规则导入 OHS（B.2-6）。
type BtFirewallRuleImporter interface {
	ImportBtFirewallRules(ctx context.Context, rules []BtFirewallRule) ([]FirewallRuleImportResult, error)
	RemoveImportedFirewallRules(ctx context.Context, refs []FirewallRuleRef) error
}

// BtNodeProject 是 Node 项目接管登记载荷（B.2-7 app-mgmt）。
type BtNodeProject struct {
	Name           string   `json:"name"`
	ProjectDir     string   `json:"projectDir"`
	NodeVersion    string   `json:"nodeVersion"`
	StartCommand   string   `json:"startCommand"`
	Port           int      `json:"port"`
	Domains        []string `json:"domains"`
	PM2ProcessName string   `json:"pm2ProcessName"`
}

// NodeProjectAdoptionResult 是 Node 项目接管登记结果（Status：adopted /
// already_exists / manual）。
type NodeProjectAdoptionResult struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// NodeProjectAdopter 是 app-mgmt Node 项目接管登记 OHS（B.2-7）。
type NodeProjectAdopter interface {
	AdoptNodeProject(ctx context.Context, p BtNodeProject) (NodeProjectAdoptionResult, error)
	ReleaseNodeProjectAdoption(ctx context.Context, name string) error
}

// ---- 只读事实源（已处理推导 / 依赖检测 / 切换预检） ----

// SiteFact 是 site-mgmt 已纳管站点实况。
type SiteFact struct {
	Domains    []string
	SourceFile string
}

// CertFact 是 site-mgmt 已纳管证书实况。
type CertFact struct {
	Domains []string
}

// EnvFact 是 env-mgmt 环境实况（Installed / Standard / Running / Unit）。
type EnvFact struct {
	Installed bool
	Standard  bool
	Version   string
	Running   *bool
	Unit      string
}

// DBFact 是 database-mgmt 已纳管实例实况。
type DBFact struct {
	Engine     string
	ConnMode   string
	Host       string
	Port       int
	SocketPath string
	Version    string
	InstanceID int64
}

// CronFact 是 cron-backup 已纳管计划任务实况。
type CronFact struct {
	Signature string
	Expr      string
	Command   string
	Source    string
}

// NodeFact 是 app-mgmt 已登记 Node 项目实况。
type NodeFact struct {
	Name       string
	ProjectDir string
}

// FirewallFact 是 firewall 已存在放行规则实况。
type FirewallFact struct {
	PortRange string
	Protocol  string
}

// FactsSnapshot 是提供方既有登记/纳管实况只读快照（读时派生 processed /
// 冲突检测 / 依赖检测；读取失败保守处理，不虚构可迁）。
type FactsSnapshot struct {
	Sites        []SiteFact
	Certs        []CertFact
	Envs         map[string]EnvFact
	Databases    []DBFact
	Crons        []CronFact
	NodeProjects []NodeFact
	Firewall     []FirewallFact
}

// ProviderFacts 是既有登记/纳管实况只读读契约（各提供方既有读契约适配，main
// 装配注入；nil=未装配 → 空快照，processed=false 保守）。
type ProviderFacts interface {
	Load(ctx context.Context) (FactsSnapshot, error)
}

type emptyFacts struct{}

func (emptyFacts) Load(ctx context.Context) (FactsSnapshot, error) {
	_ = ctx
	return FactsSnapshot{Envs: map[string]EnvFact{}}, nil
}

// ---- 本机只读数据源 ----

// CrontabReader 是 root crontab 只读读取契约（S-92-04；不可读时返回 error → 该项 manual）。
type CrontabReader interface {
	Read(ctx context.Context) (string, error)
}

// FirewallBackendSource 是系统防火墙后端识别契约（ufw / firewalld / none）。
type FirewallBackendSource interface {
	Backend(ctx context.Context) (string, error)
}

// DockerContainerFact 是 docker-mgmt 既有识别的容器实况。
type DockerContainerFact struct {
	ContainerID    string
	ContainerName  string
	Image          string
	State          string
	ComposeProject string
}

// ComposeProjectFact 是 docker-mgmt 既有识别的 Compose 项目实况。
type ComposeProjectFact struct {
	ProjectName    string
	WorkDir        string
	ComposeFile    string
	ContainerNames []string
}

// DockerReader 是容器/Compose 既有识别只读契约（S-45/S-46/S-50；nil=未装配 →
// 不产出容器项，不虚构）。
type DockerReader interface {
	Containers(ctx context.Context) ([]DockerContainerFact, error)
	ComposeProjects(ctx context.Context) ([]ComposeProjectFact, error)
}

// SwitchOps 是标准版切换的服务专属操作适配面（配置映射与校验；默认实现见
// defaultSwitchOps；测试注入替身）。
type SwitchOps interface {
	// MapConfig 映射配置/数据目录（保留宝塔原配置备份）；返回可读说明。
	MapConfig(ctx context.Context, service, installRoot, backupDir string) (note string, err error)
	// VerifyStandard 校验标准版服务运行态。
	VerifyStandard(ctx context.Context, service string) (note string, err error)
	// VerifyRollback 校验回滚后的宝塔版服务运行态。
	VerifyRollback(ctx context.Context, service, serviceUnit string) (note string, err error)
}

// ---- 文件系统注入面 ----

// FileOps 是本模块文件操作注入面（快照/隔离目录/移动/复制/摘要计算经此收敛，
// 测试可注入失败分支）。
type FileOps interface {
	Stat(path string) (os.FileInfo, error)
	Lstat(path string) (os.FileInfo, error)
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte, perm fs.FileMode) error
	MkdirAll(path string, perm fs.FileMode) error
	RemoveAll(path string) error
	Remove(path string) error
	Rename(oldpath, newpath string) error
	ReadDir(path string) ([]os.DirEntry, error)
	Open(path string) (*os.File, error)
	Create(path string) (*os.File, error)
	Chmod(path string, mode fs.FileMode) error
	Readlink(path string) (string, error)
	Symlink(oldname, newname string) error
}

// OSFileOps 是 FileOps 的生产实现（os 标准库直通）。
type OSFileOps struct{}

// Stat 见 FileOps。
func (OSFileOps) Stat(path string) (os.FileInfo, error) { return os.Stat(path) }

// Lstat 见 FileOps。
func (OSFileOps) Lstat(path string) (os.FileInfo, error) { return os.Lstat(path) }

// ReadFile 见 FileOps。
func (OSFileOps) ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// WriteFile 见 FileOps。
func (OSFileOps) WriteFile(path string, data []byte, perm fs.FileMode) error {
	return os.WriteFile(path, data, perm)
}

// MkdirAll 见 FileOps。
func (OSFileOps) MkdirAll(path string, perm fs.FileMode) error { return os.MkdirAll(path, perm) }

// RemoveAll 见 FileOps。
func (OSFileOps) RemoveAll(path string) error { return os.RemoveAll(path) }

// Remove 见 FileOps。
func (OSFileOps) Remove(path string) error { return os.Remove(path) }

// Rename 见 FileOps。
func (OSFileOps) Rename(oldpath, newpath string) error { return os.Rename(oldpath, newpath) }

// ReadDir 见 FileOps。
func (OSFileOps) ReadDir(path string) ([]os.DirEntry, error) { return os.ReadDir(path) }

// Open 见 FileOps。
func (OSFileOps) Open(path string) (*os.File, error) { return os.Open(path) }

// Create 见 FileOps。
func (OSFileOps) Create(path string) (*os.File, error) { return os.Create(path) }

// Chmod 见 FileOps。
func (OSFileOps) Chmod(path string, mode fs.FileMode) error { return os.Chmod(path, mode) }

// Readlink 见 FileOps。
func (OSFileOps) Readlink(path string) (string, error) { return os.Readlink(path) }

// Symlink 见 FileOps。
func (OSFileOps) Symlink(oldname, newname string) error { return os.Symlink(oldname, newname) }

// ---- 默认只读数据源与默认 SwitchOps ----

// DefaultCrontabReader 顺序读取 root crontab 文件（只读；不调用 crontab 命令）。
type DefaultCrontabReader struct{}

// Read 实现 CrontabReader。
func (DefaultCrontabReader) Read(ctx context.Context) (string, error) {
	_ = ctx
	var lastErr error
	for _, p := range []string{"/var/spool/cron/crontabs/root", "/var/spool/cron/root"} {
		b, err := os.ReadFile(p)
		if err == nil {
			return string(b), nil
		}
		lastErr = err
	}
	return "", lastErr
}

// DefaultFirewallBackendSource 通过二进制存在性识别系统防火墙后端（ufw /
// firewalld / none；只读探测，不执行命令）。
type DefaultFirewallBackendSource struct{}

// Backend 实现 FirewallBackendSource。
func (DefaultFirewallBackendSource) Backend(ctx context.Context) (string, error) {
	_ = ctx
	for _, p := range []string{"/usr/sbin/ufw", "/sbin/ufw", "/usr/bin/ufw"} {
		if _, err := os.Stat(p); err == nil {
			return FirewallUFW, nil
		}
	}
	for _, p := range []string{"/usr/bin/firewall-cmd", "/bin/firewall-cmd", "/usr/sbin/firewalld"} {
		if _, err := os.Stat(p); err == nil {
			return FirewallFirewalld, nil
		}
	}
	return FirewallNone, nil
}

// defaultSwitchOps 是 SwitchOps 的默认实现：
//   - MapConfig：数据目录原地复用（dataDirMode=reuse），配置映射保持标准版包
//     默认配置根，宝塔原配置已在 backup 步骤备份于快照目录（不覆盖标准版配置，
//     避免误写；服务专属配置映射规则随实机补充）。
//   - VerifyStandard：标准版 systemd 单元 active（运行时型无单元按已安装通过）。
//   - VerifyRollback：宝塔版服务单元 active（无单元按已恢复通过）。
type defaultSwitchOps struct {
	sysd SysdGateway
	fs   FileOps
}

func (o defaultSwitchOps) MapConfig(ctx context.Context, service, installRoot, backupDir string) (string, error) {
	_ = ctx
	_ = service
	if installRoot == "" {
		return "", errors.New("安装根路径缺失，无法映射配置")
	}
	return "数据目录原地复用（dataDirMode=reuse）；宝塔原配置备份于 " + backupDir, nil
}

func (o defaultSwitchOps) VerifyStandard(ctx context.Context, service string) (string, error) {
	unit := standardUnit(service)
	if unit == "" {
		return "运行时型服务无 systemd 单元，按已安装校验通过", nil
	}
	if o.sysd == nil {
		return "", errors.New("systemd 通道未装配")
	}
	detail, err := o.sysd.GetUnit(ctx, unit)
	if err != nil {
		return "", err
	}
	if detail.ActiveState == "active" {
		return "标准版服务 " + unit + " 运行中", nil
	}
	return "", errors.New("标准版服务 " + unit + " 未处于运行状态（" + detail.ActiveState + "）")
}

func (o defaultSwitchOps) VerifyRollback(ctx context.Context, service, serviceUnit string) (string, error) {
	unit := serviceUnit
	if unit == "" {
		unit = standardUnit(service)
	}
	if unit == "" {
		return "运行时型服务无 systemd 单元，按已恢复校验通过", nil
	}
	if o.sysd == nil {
		return "", errors.New("systemd 通道未装配")
	}
	detail, err := o.sysd.GetUnit(ctx, unit)
	if err != nil {
		return "", err
	}
	if detail.ActiveState == "active" {
		return "宝塔版服务 " + unit + " 运行中", nil
	}
	return "", errors.New("宝塔版服务 " + unit + " 未处于运行状态（" + detail.ActiveState + "）")
}

// ---- 未装配提供方占位实现（main 在提供方 OHS 落码前注入；调用返回明确错误，
// 不虚构成功；集成阶段替换为真实适配器）----

// UnwiredEnvRegistry 是未装配的 env-mgmt 外部环境登记占位。
type UnwiredEnvRegistry struct{}

// RegisterExternalEnv 返回 ErrProviderUnwired。
func (UnwiredEnvRegistry) RegisterExternalEnv(ctx context.Context, env ExternalEnv) error {
	_ = ctx
	_ = env
	return ErrProviderUnwired
}

// RemoveExternalEnvRegistration 返回 ErrProviderUnwired。
func (UnwiredEnvRegistry) RemoveExternalEnvRegistration(ctx context.Context, envType, installRoot string) error {
	_ = ctx
	_ = envType
	_ = installRoot
	return ErrProviderUnwired
}

// ListExternalEnvs 返回 ErrProviderUnwired。
func (UnwiredEnvRegistry) ListExternalEnvs(ctx context.Context) ([]ExternalEnv, error) {
	_ = ctx
	return nil, ErrProviderUnwired
}

// UnwiredPackageGateway 是未装配的包管理器通道占位。
type UnwiredPackageGateway struct{}

// InstallStandardEnv 返回 ErrProviderUnwired。
func (UnwiredPackageGateway) InstallStandardEnv(ctx context.Context, envType string, opts StandardInstallOptions) error {
	_ = ctx
	_ = envType
	_ = opts
	return ErrProviderUnwired
}

// CandidateVersion 返回 ErrProviderUnwired。
func (UnwiredPackageGateway) CandidateVersion(ctx context.Context, envType string) (string, error) {
	_ = ctx
	_ = envType
	return "", ErrProviderUnwired
}

// UninstallStandardEnv 返回 ErrProviderUnwired。
func (UnwiredPackageGateway) UninstallStandardEnv(ctx context.Context, envType string) error {
	_ = ctx
	_ = envType
	return ErrProviderUnwired
}

// UnwiredSiteRegistry 是未装配的 site-mgmt nginx 纳管来源登记占位。
type UnwiredSiteRegistry struct{}

// RegisterNginxAdoptionSource 返回 ErrProviderUnwired。
func (UnwiredSiteRegistry) RegisterNginxAdoptionSource(ctx context.Context, src NginxAdoptionSource) error {
	_ = ctx
	_ = src
	return ErrProviderUnwired
}

// RemoveNginxAdoptionSource 返回 ErrProviderUnwired。
func (UnwiredSiteRegistry) RemoveNginxAdoptionSource(ctx context.Context, confRoot string) error {
	_ = ctx
	_ = confRoot
	return ErrProviderUnwired
}

// UnwiredDBRegistry 是未装配的 database-mgmt 外部实例登记占位。
type UnwiredDBRegistry struct{}

// RegisterExternalInstance 返回 ErrProviderUnwired。
func (UnwiredDBRegistry) RegisterExternalInstance(ctx context.Context, reg ExternalInstanceRegistration) (InstanceRegistrationResult, error) {
	_ = ctx
	_ = reg
	return InstanceRegistrationResult{}, ErrProviderUnwired
}

// RemoveExternalInstanceRegistration 返回 ErrProviderUnwired。
func (UnwiredDBRegistry) RemoveExternalInstanceRegistration(ctx context.Context, engine, identityKey string) error {
	_ = ctx
	_ = engine
	_ = identityKey
	return ErrProviderUnwired
}

// UnwiredCronImporter 是未装配的 cron-backup 计划任务导入占位。
type UnwiredCronImporter struct{}

// ImportBtCronJobs 返回 ErrProviderUnwired。
func (UnwiredCronImporter) ImportBtCronJobs(ctx context.Context, jobs []BtCronImport) ([]CronImportResult, error) {
	_ = ctx
	_ = jobs
	return nil, ErrProviderUnwired
}

// RemoveImportedCronJob 返回 ErrProviderUnwired。
func (UnwiredCronImporter) RemoveImportedCronJob(ctx context.Context, signature string) error {
	_ = ctx
	_ = signature
	return ErrProviderUnwired
}

// UnwiredFirewallImporter 是未装配的 firewall 规则导入占位。
type UnwiredFirewallImporter struct{}

// ImportBtFirewallRules 返回 ErrProviderUnwired。
func (UnwiredFirewallImporter) ImportBtFirewallRules(ctx context.Context, rules []BtFirewallRule) ([]FirewallRuleImportResult, error) {
	_ = ctx
	_ = rules
	return nil, ErrProviderUnwired
}

// RemoveImportedFirewallRules 返回 ErrProviderUnwired。
func (UnwiredFirewallImporter) RemoveImportedFirewallRules(ctx context.Context, refs []FirewallRuleRef) error {
	_ = ctx
	_ = refs
	return ErrProviderUnwired
}

// UnwiredNodeAdopter 是未装配的 app-mgmt Node 项目接管登记占位。
type UnwiredNodeAdopter struct{}

// AdoptNodeProject 返回 ErrProviderUnwired。
func (UnwiredNodeAdopter) AdoptNodeProject(ctx context.Context, p BtNodeProject) (NodeProjectAdoptionResult, error) {
	_ = ctx
	_ = p
	return NodeProjectAdoptionResult{}, ErrProviderUnwired
}

// ReleaseNodeProjectAdoption 返回 ErrProviderUnwired。
func (UnwiredNodeAdopter) ReleaseNodeProjectAdoption(ctx context.Context, name string) error {
	_ = ctx
	_ = name
	return ErrProviderUnwired
}

// ---- 小工具 ----

func splitLines(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == '\n' {
			out = append(out, cur)
			cur = ""
			continue
		}
		if r != '\r' {
			cur += string(r)
		}
	}
	out = append(out, cur)
	return out
}

func trimPrefixKV(line, prefix string) (string, bool) {
	if len(line) >= len(prefix) && line[:len(prefix)] == prefix {
		return line[len(prefix):], true
	}
	return "", false
}

func trimQuotes(s string) string {
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	return s
}

// nowUTC 返回 clock 的 UTC 时间（clock 未注入时取 time.Now）。
func (s *Service) nowUTC() time.Time { return s.clock().UTC() }

// cleanJoin 拼接并清理路径（隔离目录/快照路径统一入口）。
func cleanJoin(parts ...string) string { return filepath.Clean(filepath.Join(parts...)) }
