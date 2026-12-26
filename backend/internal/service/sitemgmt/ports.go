package sitemgmt

import (
	"context"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/acme"
	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/adapter/phpfpm"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	envsvc "github.com/dougong/dougong/backend/internal/service/envmgmt"
	"github.com/dougong/dougong/backend/internal/service/fileman"
)

// NginxGateway 是 nginx 通道与受管配置域文件系统原语的网关契约（api §4.2.5；
// 消费方接口定义，adapter/nginxx.Gateway 实现，main 装配注入）。
type NginxGateway interface {
	// Available 返回 nginx 二进制通道可用性（SITE_012 判据；错误携带 reason）。
	Available() error
	// PriorityDirs 惯例目录绝对路径（优先级降序，D-03）。
	PriorityDirs() []string
	// ConfRoot nginx 配置根目录（v0.7 D-22：主配置路径 = {conf_root}/nginx.conf）。
	ConfRoot() string
	// ScanConfDirs 读取全部惯例目录 .conf 文件（D-01；纯文件读取不经二进制）。
	ScanConfDirs() ([]nginxx.FileSnapshot, error)
	// ReadFile 读文件内容与 mtime（D-06 乐观锁基线）。
	ReadFile(path string) (string, time.Time, error)
	// WriteFileAtomic 原子写回（临时文件+rename）。
	WriteFileAtomic(path string, content []byte) error
	// WriteSecretFileAtomic 原子写敏感文件（0600，D-09 密钥纪律）。
	WriteSecretFileAtomic(path string, content []byte) error
	// CopyFile 复制文件（快照备份，R-06 第一步）。
	CopyFile(src, dst string) error
	// MkdirAll 递归建目录。
	MkdirAll(dir string) error
	// Exists 路径存在性。
	Exists(path string) bool
	// FirstWritableDir 首个存在且可写的惯例目录（D-03 新建落点；v0.7 为
	// D-22 partial/unknown 回退路径）。
	FirstWritableDir() (string, error)
	// DirWritable 目录存在且可写（v0.7 D-22 ManagedWriteDir 候选判定）。
	DirWritable(dir string) bool
	// TestConfig `nginx -t`（R-06 第三步；ok=false=配置错误，err=通道不可用）。
	TestConfig(ctx context.Context) (nginxx.TestResult, error)
	// Reload 平滑重载（D-05；输出与错误分离呈现）。
	Reload(ctx context.Context) (string, error)
	// RemoveFile 删除文件（幂等；acme 托管文件清理 I-04）。
	RemoveFile(path string) error
}

// TrashIntake 是 file-manager 回收站入站契约的消费方视角（v0.7 D-25，
// 2026-11-30 用户裁决：删除站点时可选把网站根目录移入文件管理的回收站；
// 接口与请求/结果类型定义在提供方 service/fileman，main 装配期注入其
// Service 实现——单向依赖 site-mgmt → file-manager）。本模块只负责业务
// 守卫（路径取自站点配置 root、共用目录与面板自身目录判定），结构性校验、
// 入站登记与入站审计归提供方。
type TrashIntake = fileman.TrashIntake

// PhpFpmGateway 是 php-fpm pool 实况读写契约（D-14；v3.5 扩展 D-28；
// adapter/phpfpm 实现）。legacy ListPools 视图形状保留。
type PhpFpmGateway interface {
	ListPools(ctx context.Context) ([]phpfpm.Pool, error)
	// v3.5 PHP-FPM pool 管理（D-28；文件 IO / 命令均经注入面；R-08 参数数组）。
	ListPoolsByVersion(ctx context.Context) ([]phpfpm.PoolDetail, error)
	ReadPoolFile(ctx context.Context, file string) (content string, size int64, err error)
	WritePoolFile(ctx context.Context, file, content string) error
	RemovePoolFile(ctx context.Context, file string) error
	TestPoolConfig(ctx context.Context, phpVersion string) (ok bool, output string, err error)
	PoolDir(phpVersion string) (dir string, exists bool)
}

// PhpVersionFacts 是 env-mgmt PHP 版本清单读契约的返回结构（提供方定义在
// env-mgmt，消费方此处别名复用——Go 包依赖方向 site-mgmt → env-mgmt）。
type PhpVersionFacts = envsvc.PhpVersionFacts

// PhpVersionSource 是 env-mgmt PHP 版本清单读契约（v3.5 D-30：env-mgmt 提供，
// main 装配注入；读取失败 → SITE_025 data.reason=version_source_unavailable，
// 不虚构已装版本）。
type PhpVersionSource interface {
	InstalledPhpVersions(ctx context.Context) (PhpVersionFacts, error)
}

// SysdGateway 是 systemd 通道（service-mgmt 共享适配层，v3.5 pool 变更后重启
// 该版本 PHP-FPM 服务消费；服务未运行不启动）。
type SysdGateway interface {
	GetUnit(ctx context.Context, name string) (sysd.UnitDetail, error)
	RestartUnit(ctx context.Context, name string) (sysd.JobResult, error)
}

// AcmeGateway 是 ACME 防腐层出站契约（api §4.1.5；R-09 唯一外呼通道，
// adapter/acme 实现——外部 ACME 概念止步于适配器，出参仅证书产物与元数据）。
// webroot 为 http-01 挑战落点（空=面板默认 webroot；复用站点既有
// acme-challenge location 时传其 root，A-SM10）。
type AcmeGateway interface {
	Issue(ctx context.Context, domains []string, challenge, webroot string) (*acme.IssueResult, error)
	// IssueDNS v2.0（D-20，⚠️A20）：dns_01 经 DNS 服务商 API 自动 TXT——
	// provider ∈ cloudflare/aliyun/dnspod（lego 官方内置 provider）；cred 为
	// 内存态解密凭据（明文止步于适配器，R-09 例外语义与 Issue 同判）。
	IssueDNS(ctx context.Context, domains []string, provider string, cred acme.DnsCredential) (*acme.IssueResult, error)
}

// AuditRecorder 是审计 OHS 契约（R-03；service/audit.Service 实现）。
type AuditRecorder interface {
	Record(ctx context.Context, e audit.Entry) error
}

// PanelCertFingerprinter 是 panel-core 当前面板证书指纹供给的消费方契约
// （v3.2 面板证书生命周期增量，D0 §4 跨模块约束：证书表行「已安装到面板」
// 由指纹比对得出——本模块 cert/list 逐行计算行证书指纹〔叶证书 DER 的
// SHA-256 十六进制〕与其比对；不新增持久化列。实现为 panelsvc.Service，
// main 装配期注入；无证书行/材料不可解返回空串，逐行比对如实落 false）。
type PanelCertFingerprinter interface {
	CurrentPanelCertFingerprint(ctx context.Context) (string, error)
}

// PanelCertMaterialSync 在网站证书材料变更后，把新材料回写到面板证书。
// beforeFingerprint 是变更前、且已确认与面板证书一致的指纹；面板侧只在
// 当前指纹仍等于它时覆盖（中途已解除或已换成别的证书则跳过）。
// 实现为 panelsvc.Service，main 装配期注入；失败由调用方记日志，不回滚网站证书操作。
type PanelCertMaterialSync interface {
	SyncIfFingerprint(ctx context.Context, certID int64, beforeFingerprint string, actor *authsvc.Identity, trigger string) error
}
