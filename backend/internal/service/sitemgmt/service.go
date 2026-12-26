package sitemgmt

import (
	"context"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/acme"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

// Service 是网站管理门面（v0.7 起 28 接口的业务承载；handler 薄壳，不感知
// HTTP）。site 实时投影零持久化（I-07）；certificate 与 site_exclusion 持久化
// 经 store/sitemgmt。
type Service struct {
	gw         NginxGateway
	phpfpm     PhpFpmGateway
	acme       AcmeGateway
	store      *storesitemgmt.Store
	audit      AuditRecorder
	trash      TrashIntake         // v0.7（D-25）：file-manager 回收站入站（nil=trashRoot 能力不可用，防御）
	dnsVault   *DnsCredentialVault // v2.0（⚠️A20）：dns-cred.key 凭据保险库（可空=凭证功能不可用）
	dataDir    string              // 面板数据目录（备份/托管证书/acme 账户与 webroot 派生基点）
	backupRoot string              // {dataDir}/conf.backup（R-06）
	certsDir   string              // {dataDir}/certs（A-SM11）
	webrootDir string              // {dataDir}/acme-webroot（A-SM10）
	// defaultAccessLog/defaultErrorLog：nginx 默认日志路径回退（D-07 ⚠️A15），
	// 可经 Options 覆写——测试环境无关性（CI runner 可能装有 nginx）。
	defaultAccessLog string
	defaultErrorLog  string
	// panelFP v3.2（D0 §4）：panel-core 当前面板证书指纹供给（cert/list
	// installedOnPanel 指纹比对数据源；nil=能力不可用，全部行如实 false）。
	panelFP PanelCertFingerprinter
	// panelSync：已安装到面板的网站证书在续期/替换成功后回写 panel_cert。
	// nil=不回写（测试与未装配）。
	panelSync PanelCertMaterialSync
	clock     func() time.Time
	// v3.5（D-30）：PHP 版本清单读契约（env-mgmt 提供）+ systemd 通道（pool
	// 变更后重启版本服务）+ pool 快照目录 + 用户/组存在性查询（测试可注入）。
	phpVersionSrc   PhpVersionSource
	sysd            SysdGateway
	poolBackupRoot  string
	poolUserExists  func(string) bool
	poolGroupExists func(string) bool
	// v3.6（D-35）：Web 服务器注册表（nginx 封装既有 gw；Apache/Caddy 适配器）
	// 与 OCSP resolver 配置文件路径（测试可注入）＋迁移进程内锁。
	webServers *webServerRegistry
	resolvConf string
	migrateMu  sync.Mutex
	// adoption 是 nginx 纳管来源登记表（v3.7 B.2-3：宝塔装 nginx 配置根为存量
	// 导入扫描来源；JSON 侧车落 {dataDir}/nginx-adoption-sources.json）。
	adoption *NginxAdoptionRegistry
}

// SetPanelCertSync 注入面板证书回写通道（main 装配期调用一次）。
func (s *Service) SetPanelCertSync(sync PanelCertMaterialSync) {
	if sync != nil {
		s.panelSync = sync
	}
}

// SetPhpVersionSource 注入 env-mgmt PHP 版本清单读契约（main 装配期调用）。
func (s *Service) SetPhpVersionSource(src PhpVersionSource) {
	if src != nil {
		s.phpVersionSrc = src
	}
}

// SetSysdGateway 注入 systemd 通道（main 装配期调用）。
func (s *Service) SetSysdGateway(gw SysdGateway) {
	if gw != nil {
		s.sysd = gw
	}
}

// Options 是路径派生覆盖项（缺省由 DataDir 派生；测试注入用）。
type Options struct {
	DataDir          string
	BackupRoot       string
	CertsDir         string
	WebrootDir       string
	DefaultAccessLog string
	DefaultErrorLog  string
	DnsVault         *DnsCredentialVault // v2.0：nil 时 DNS 凭证功能返回错误（防御）
	// TrashIntake v0.7（D-25）：file-manager 回收站入站 OHS（main 装配注入
	// fileSvc）；nil 时 site/delete 的 trashRoot 路径按 SITE_018 保护性拒绝
	//（fail-closed——面板自身不直接删除网站根目录，I-18）。
	TrashIntake TrashIntake
	// PanelCertFingerprinter v3.2：panel-core 当前面板证书指纹供给（cert/list
	// installedOnPanel 比对数据源；nil 时全部行如实 false——fail-closed 不虚构）。
	PanelCertFingerprinter PanelCertFingerprinter
	// v3.5（D-30）：env-mgmt PHP 版本清单读契约（main 装配注入）。
	PhpVersionSource PhpVersionSource
	// v3.5：systemd 通道（pool 变更后重启该版本 PHP-FPM 服务）。
	SysdGateway SysdGateway
	// 测试注入：运行用户/组存在性查询（nil=os/user 查询系统口令库）。
	PoolUserExists  func(string) bool
	PoolGroupExists func(string) bool
	// v3.6（D-35）：Apache/Caddy 适配器配置与探测命令注入。
	ApacheBin        string
	ApacheConfRoot   string
	CaddyBin         string
	CaddyConfRoot    string
	WebServerCommand func(ctx context.Context, bin string, args []string) (stdout string, exitCode int, err error)
	LookPath         func(file string) (string, error)
	// ResolvConfPath OCSP resolver 读取路径（默认 /etc/resolv.conf）。
	ResolvConfPath string
}

// New 构造服务；clock 为 nil 用 time.Now（白盒测试可覆写）。
func New(gw NginxGateway, phpfpmGw PhpFpmGateway, acmeGw AcmeGateway,
	store *storesitemgmt.Store, auditRec AuditRecorder, opts Options) *Service {
	dataDir := opts.DataDir
	if dataDir == "" {
		dataDir = "."
	}
	s := &Service{
		gw: gw, phpfpm: phpfpmGw, acme: acmeGw, store: store, audit: auditRec,
		trash: opts.TrashIntake, dataDir: dataDir, clock: time.Now, dnsVault: opts.DnsVault,
		panelFP:       opts.PanelCertFingerprinter,
		phpVersionSrc: opts.PhpVersionSource, sysd: opts.SysdGateway,
		poolUserExists: opts.PoolUserExists, poolGroupExists: opts.PoolGroupExists,
	}
	if s.poolUserExists == nil {
		s.poolUserExists = systemUserExists
	}
	if s.poolGroupExists == nil {
		s.poolGroupExists = systemGroupExists
	}
	s.poolBackupRoot = filepath.Join(dataDir, PoolBackupDirName)
	s.backupRoot = orDefault(opts.BackupRoot, filepath.Join(dataDir, BackupDirName))
	s.defaultAccessLog = orDefault(opts.DefaultAccessLog, NginxDefaultAccessLog)
	s.defaultErrorLog = orDefault(opts.DefaultErrorLog, NginxDefaultErrorLog)
	s.certsDir = orDefault(opts.CertsDir, filepath.Join(dataDir, "certs"))
	s.webrootDir = orDefault(opts.WebrootDir, acme.DefaultWebrootDir) // v2.4 公共可读
	s.resolvConf = orDefault(opts.ResolvConfPath, OCSPResolvConf)
	s.webServers = newWebServerRegistry(s, opts)
	// v3.7 B.2-3：纳管来源登记表（显式 Opts.DataDir 可能为空 -> 默认 "." 时
	// 仅进程内；main/CLI 传入真实面板数据目录以跨进程共享）。
	s.adoption = NewNginxAdoptionRegistry(opts.DataDir)
	return s
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// panelWebroot 面板 http-01 webroot（A-SM10 ②注入 location 的 root 值）。
func (s *Service) panelWebroot() string { return s.webrootDir }

// auditAction 记录一条操作审计（R-03；文件系统侧动作成功记一条——A-SM7；
// D-12 写入失败重试一次，仍失败记面板运行日志兜底，不影响操作结果返回）。
func (s *Service) auditAction(ctx context.Context, actor *authsvc.Identity,
	action, objectType, objectID string, detail any, success bool) {
	s.auditActionCategory(ctx, actor, audit.CategoryChange, action, objectType, objectID, detail, success)
}

// auditActionCategory 按指定 category 记审计（v3.6 cert_exported 为 security）。
func (s *Service) auditActionCategory(ctx context.Context, actor *authsvc.Identity,
	category, action, objectType, objectID string, detail any, success bool) {
	result := audit.ResultSuccess
	if !success {
		result = audit.ResultFailure
	}
	entry := audit.Entry{
		Category:   category,
		Action:     action,
		ObjectType: objectType,
		ObjectID:   objectID,
		Detail:     detail,
		Result:     result,
		Source:     audit.SourceWeb,
	}
	if actor != nil {
		uid := actor.UserID
		entry.ActorID = &uid
		entry.ActorName = actor.Username
	} else { // 防御：AuthRequired 链路下不可达
		entry.ActorName = "unknown"
	}
	if err := s.audit.Record(ctx, entry); err != nil {
		if err := s.audit.Record(ctx, entry); err != nil { // 重试一次（D-12）
			slog.WarnContext(ctx, "site-mgmt: audit record degraded to runtime log",
				"action", action, "object", objectID, "result", result, "err", err)
		}
	}
}
