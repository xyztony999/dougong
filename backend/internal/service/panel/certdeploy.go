package panel

// 面板证书安装 / 解除编排（v3.4，D-P26；api-panel-core.md §4.1.4 cert/deploy·
// cert/detach 与 §4.1.1 PanelCertDeployer）：证书表已有证书安装到面板与面板
// 证书解除。证书行与材料不经本模块仓储，统一经 site-mgmt OHS
// PanelCertRecordReader（§5.1 消费契约，main 装配注入）；材料只读取不改写
// （imported 源站文件不动，site-mgmt I-04 同口径）。域名相符判定（SAN 覆盖
// bind_domain、无绑定域名视为相符）统一 domainCovered 一处实现——cert/status
// 推算、cert/request 防重、cert/deploy 覆盖校验与续期调度四处共用。

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storepanel "github.com/dougong/dougong/backend/internal/store/panel"
)

// PanelInstallRecord 是 cert/deploy 经 site-mgmt OHS 读取的证书行实况与材料
// （§5.1 消费契约镜像；结构权威在 api-site-mgmt.md §4.1.5——source/domains/
// status/certPem/keyPem，材料路径属提供方内部实现不下发）。材料只读。
type PanelInstallRecord struct {
	Source  string // cert_source（acme|imported），panel_cert.source 随之
	Domains []string
	Status  string // cert_status 读时推算（D-08）
	CertPEM string
	KeyPEM  string
}

// PanelCertRecordReader 是 site-mgmt 证书行与材料只读读取的 OHS 消费契约
// （api-panel-core.md §5.1；sitemgmt.Service 实现，main 装配注入——进程内
// 单向 panel→site-mgmt，无 HTTP 绕行）。行不存在返回 errcode.ErrCertNotFound
// （CERT_001，跨模块码族复用）；每次调用实时读表与文件、不缓存。
type PanelCertRecordReader interface {
	GetForPanelInstall(ctx context.Context, certID int64) (PanelInstallRecord, error)
}

// SetCertRecordReader 注入证书行读取通道（main 装配期调用一次，运行期只读；
// 与 RegisterConfigChangeHook 同型装配。nil 注入被忽略——deploy fail-closed）。
func (s *Service) SetCertRecordReader(r PanelCertRecordReader) {
	if r != nil {
		s.certReader = r
	}
}

// ---- 域名相符判定（D-P26 统一口径，四处共用）----

// certDomainsOf 解析证书 PEM 的 SAN 全集（叶证书 DNSNames，原序返回）；PEM
// 不可解析返回空切片（调用方按「域名未知」处理——status 如实空数组、部署/
// 防重按不符对待，fail-closed）。
func certDomainsOf(certPEM string) []string {
	cert, err := parseCertificatePEM(certPEM)
	if err != nil {
		return nil
	}
	out := make([]string, len(cert.DNSNames))
	copy(out, cert.DNSNames)
	return out
}

// domainCovered 报告证书 SAN 是否覆盖绑定域名（大小写不敏感全等——与
// HostGuard D-P12 匹配口径一致，www 变体与泛域名不自动展开，从紧防误装）。
// bindDomain 为空（未绑定）恒 true：无绑定域名视为相符（D-P26①，不产生
// 域名不符态）；SAN 判定用经 certDomainsOf 归集的 DNS SAN 全集。
func domainCovered(certDomains []string, bindDomain string) bool {
	if bindDomain == "" {
		return true
	}
	for _, d := range certDomains {
		if strings.EqualFold(d, bindDomain) {
			return true
		}
	}
	return false
}

// ---- cert/deploy ----

// CertDeploy POST /panel/cert/deploy（admin，D-P26③）：证书表已有证书安装到
// 面板。校验链：①读取（OHS）行不存在 → CERT_001；②状态推算 ∈ {valid,
// expiring_soon}、材料可读且配对有效；③SAN 覆盖当前 bind_domain（未绑定视为
// 通过）——②③违反 → PANEL_015（data={certDomains, bindDomain}）。执行单事务：
// panel_cert 整行替换（source 随证书行）+ https_mode 联动（acme/imported）+
// 同事务审计 panel_cert_deployed。restartRequired=联动后模式 ≠ 启动时模式
// （A-P3：HTTPS 关闭状态下安装证书不立即开启 TLS 监听，重启生效）。
func (s *Service) CertDeploy(ctx context.Context, actor *authsvc.Identity, certID int64) (*CertDeployResult, error) {
	now := s.now()
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("panel: cert deploy get config: %w", err)
	}
	bindDomain := derefString(cfg.BindDomain)

	if s.certReader == nil {
		// 未装配（测试/裁配）：fail-closed 拒绝（材料通道不可用视为证书不可用）。
		return nil, errcode.ErrCertNotInstallable.WithData(InstallableCertData{
			BindDomain: bindDomainPtr(bindDomain), CertDomains: []string{}})
	}
	rec, err := s.certReader.GetForPanelInstall(ctx, certID)
	if err != nil {
		if errors.Is(err, errcode.ErrCertNotFound) {
			return nil, errcode.ErrCertNotFound // CERT_001（site-mgmt 码族复用登记）
		}
		// 材料读取失败等：证书不可用（PANEL_015；细节进日志防探测）。
		slog.WarnContext(ctx, "panel: cert deploy read record failed", "certId", certID, "err", err)
		return nil, errcode.ErrCertNotInstallable.WithData(InstallableCertData{
			BindDomain: bindDomainPtr(bindDomain), CertDomains: []string{}})
	}

	fields, verr := ValidateCertPair(rec.CertPEM, rec.KeyPEM)
	domains := certDomainsOf(rec.CertPEM)
	usableStatus := rec.Status == storepanel.CertStatusValid || rec.Status == storepanel.CertStatusExpiringSoon
	if verr != nil || !usableStatus {
		if verr != nil {
			slog.WarnContext(ctx, "panel: cert deploy pair invalid", "certId", certID, "err", verr)
		}
		return nil, errcode.ErrCertNotInstallable.WithData(InstallableCertData{
			BindDomain: bindDomainPtr(bindDomain), CertDomains: domains})
	}
	if !domainCovered(domains, bindDomain) {
		return nil, errcode.ErrCertNotInstallable.WithData(InstallableCertData{
			BindDomain: bindDomainPtr(bindDomain), CertDomains: domains})
	}

	issuer := fields.Issuer
	notBefore, notAfter := fields.NotBefore, fields.NotAfter
	modeAfter := httpsModeForSource(rec.Source)
	if modeAfter == "" { // CHECK 约束外的 source（防御）：按不可用拒绝
		return nil, errcode.ErrCertNotInstallable.WithData(InstallableCertData{
			BindDomain: bindDomainPtr(bindDomain), CertDomains: domains})
	}
	modeBefore := cfg.HTTPSMode
	detail := map[string]any{
		"certId": certID, "source": rec.Source,
		"httpsModeBefore": modeBefore, "httpsModeAfter": modeAfter,
	}
	err = s.withTx(ctx, func(tx *storepanel.TxStore) error {
		if err := tx.Cert().Upsert(ctx, storepanel.Cert{
			CertPEM: rec.CertPEM, KeyPEM: rec.KeyPEM, Source: rec.Source,
			Issuer: &issuer, NotBefore: &notBefore, NotAfter: &notAfter,
		}, now); err != nil {
			return fmt.Errorf("panel: deploy upsert cert: %w", err)
		}
		if err := tx.Config().Update(ctx, storepanel.ConfigChanges{HTTPSMode: &modeAfter}, now); err != nil {
			return fmt.Errorf("panel: deploy link https_mode: %w", err)
		}
		return tx.Audit().Append(ctx, auditEntry(actor, ActionPanelCertDeployed, ObjectTypePanelCert, detail), now)
	})
	if err != nil {
		return nil, err
	}
	return &CertDeployResult{
		Cert: CertAcmeResultCert{
			Source: rec.Source, Status: storepanel.CertStatusValid,
			Issuer: &issuer, NotBefore: &notBefore, NotAfter: &notAfter,
		},
		HTTPSMode:       modeAfter,
		RestartRequired: modeAfter != s.bootHTTPSMode,
	}, nil
}

// httpsModeForSource 证书来源 → https_mode 联动值（D-P14 安装路径）；
// self_signed 无联动（证书表不存在该来源）返回空串。
func httpsModeForSource(source string) string {
	switch source {
	case storepanel.CertSourceAcme:
		return storepanel.HTTPSModeAcme
	case storepanel.CertSourceImported:
		return storepanel.HTTPSModeImported
	}
	return ""
}

// bindDomainPtr 未绑定时返回 nil（契约 bindDomain 可 null）。
func bindDomainPtr(bindDomain string) *string {
	if bindDomain == "" {
		return nil
	}
	return &bindDomain
}

// ---- cert/detach ----

// certDetachChange 解除面板证书的共享状态迁移（三态，D-P26④；HTTP cert/detach
// 与 CLI cert-detach 同一 service 层）：有行 → 删行 + https_mode=off（一律 off
// 不降自签——用户裁定）；无行且已 off → 幂等零写零审计；无行非 off（残留态）
// → 仅置 off。审计与迁移同事务（entryFor 由调用方按通道构造——web/cli 双源
// 共用码、source 区分）。证书表（site-mgmt certificate）行不动——两张表无外键
// 关系。返回变更前 https_mode 与是否发生写入（决定 CLI 提示与重启询问）。
func (s *Service) certDetachChange(ctx context.Context, now time.Time,
	entryFor func(modeBefore string) audit.Entry) (modeBefore string, changed bool, err error) {
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		return "", false, fmt.Errorf("panel: cert detach get config: %w", err)
	}
	modeBefore = cfg.HTTPSMode
	if modeBefore == storepanel.HTTPSModeOff {
		if _, cerr := s.st.Cert().Get(ctx); errors.Is(cerr, sql.ErrNoRows) {
			return modeBefore, false, nil // 幂等：无行且已 off
		} else if cerr != nil && !errors.Is(cerr, sql.ErrNoRows) {
			return "", false, fmt.Errorf("panel: cert detach get cert: %w", cerr)
		}
	}
	off := storepanel.HTTPSModeOff
	entry := entryFor(modeBefore)
	err = s.withTx(ctx, func(tx *storepanel.TxStore) error {
		if err := tx.Cert().Delete(ctx); err != nil { // 无行时零行影响（幂等语义）
			return fmt.Errorf("panel: cert detach delete: %w", err)
		}
		if err := tx.Config().Update(ctx, storepanel.ConfigChanges{HTTPSMode: &off}, now); err != nil {
			return fmt.Errorf("panel: cert detach set off: %w", err)
		}
		return tx.Audit().Append(ctx, entry, now)
	})
	if err != nil {
		return "", false, err
	}
	return modeBefore, true, nil
}

// CertDetach POST /panel/cert/detach（admin，D-P26④）：解除面板证书（web 通道，
// 审计 panel_cert_detached source=web，同事务）。
func (s *Service) CertDetach(ctx context.Context, actor *authsvc.Identity) (*CertDetachResult, error) {
	_, _, err := s.certDetachChange(ctx, s.now(), func(modeBefore string) audit.Entry {
		return auditEntry(actor, ActionPanelCertDetached, ObjectTypePanelCert,
			map[string]any{"httpsModeBefore": modeBefore})
	})
	if err != nil {
		return nil, err
	}
	return &CertDetachResult{
		HTTPSMode:       storepanel.HTTPSModeOff,
		RestartRequired: storepanel.HTTPSModeOff != s.bootHTTPSMode,
	}, nil
}

// CertDetachViaCLI `dougong cert-detach`（写，紧急救援，D-P26/CLI 同源 service）：
// 与 HTTP cert/detach 共用迁移与审计码（source=cli，actor=终端操作者）。
// 返回变更前模式与是否发生写入；restart 提示/重启询问由 cmd 层编排。
func (s *Service) CertDetachViaCLI(ctx context.Context, operator string) (modeBefore string, changed bool, err error) {
	return s.certDetachChange(ctx, s.now(), func(before string) audit.Entry {
		return cliAuditEntry(operator, ActionPanelCertDetached, ObjectTypePanelCert,
			map[string]any{"httpsModeBefore": before})
	})
}

// HTTPSOffViaCLI `dougong https-off`（写，紧急救援，D-P26/F8）：强制关闭面板
// HTTPS——https_mode 置 off（与 config/update 的 httpsMode=off 同一配置权威，
// 证书材料保留 panel_cert 行不动）；审计 panel_https_forced_off source=cli，
// detail={httpsModeBefore}。已 off → 零写入零审计（changed=false）。
func (s *Service) HTTPSOffViaCLI(ctx context.Context, operator string) (modeBefore string, changed bool, err error) {
	now := s.now()
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		return "", false, fmt.Errorf("panel: https off get config: %w", err)
	}
	if cfg.HTTPSMode == storepanel.HTTPSModeOff {
		return cfg.HTTPSMode, false, nil
	}
	off := storepanel.HTTPSModeOff
	detail := map[string]any{"httpsModeBefore": cfg.HTTPSMode}
	err = s.withTx(ctx, func(tx *storepanel.TxStore) error {
		if err := tx.Config().Update(ctx, storepanel.ConfigChanges{HTTPSMode: &off}, now); err != nil {
			return fmt.Errorf("panel: https off update: %w", err)
		}
		return tx.Audit().Append(ctx, cliAuditEntry(operator, ActionPanelHTTPSForcedOff,
			ObjectTypePanelConfig, detail), now)
	})
	if err != nil {
		return "", false, err
	}
	return cfg.HTTPSMode, true, nil
}

// ---- 指纹供给（D-P26⑥，site-mgmt cert/list「已安装到面板」比对数据源）----

// CurrentPanelCertFingerprint 当前 panel_cert 叶证书 DER 的 SHA-256 十六进制
// 指纹（小写；§5.1 PanelCertFingerprinter OHS，sitemgmt.Service 消费，main
// 装配按接口注入——实现满足消费方契约、不引入包级循环）。无证书行或材料
// 不可解析返回空串（消费方逐行比对落「未安装」false，如实不虚构）；只读、
// 每次调用实时计算（单行读 + PEM 解析，成本可忽略）。
func (s *Service) CurrentPanelCertFingerprint(ctx context.Context) (string, error) {
	cert, err := s.st.Cert().Get(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("panel: fingerprint get cert: %w", err)
	}
	leaf, perr := parseCertificatePEM(cert.CertPEM)
	if perr != nil {
		slog.WarnContext(ctx, "panel: fingerprint parse cert pem failed", "err", perr)
		return "", nil
	}
	sum := sha256.Sum256(leaf.Raw)
	return hex.EncodeToString(sum[:]), nil
}

// SyncIfFingerprint 把网站证书的现行材料回写到 panel_cert（site-mgmt 续期/替换
// 成功后调用）。只在面板当前指纹仍等于 beforeFingerprint 时覆盖：中途已解除
// 或已换成别的证书则跳过。材料经既有 OHS 再读一遍（续期后的新文件）。
// https_mode 随来源联动，与安装路径一致；TLS 监听按连接热读 CertMaterial，
// 材料更新对之后的新连接立即生效。审计 panel_cert_updated。
func (s *Service) SyncIfFingerprint(ctx context.Context, certID int64, beforeFingerprint string, actor *authsvc.Identity, trigger string) error {
	if beforeFingerprint == "" {
		return nil
	}
	current, err := s.CurrentPanelCertFingerprint(ctx)
	if err != nil {
		return err
	}
	if !strings.EqualFold(current, beforeFingerprint) {
		return nil
	}
	if s.certReader == nil {
		return fmt.Errorf("panel: cert sync reader unavailable")
	}
	rec, err := s.certReader.GetForPanelInstall(ctx, certID)
	if err != nil {
		return fmt.Errorf("panel: cert sync read record: %w", err)
	}
	fields, verr := ValidateCertPair(rec.CertPEM, rec.KeyPEM)
	if verr != nil {
		return fmt.Errorf("panel: cert sync pair invalid: %w", verr)
	}
	modeAfter := httpsModeForSource(rec.Source)
	if modeAfter == "" {
		return fmt.Errorf("panel: cert sync unsupported source %q", rec.Source)
	}
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		return fmt.Errorf("panel: cert sync get config: %w", err)
	}
	if !domainCovered(certDomainsOf(rec.CertPEM), derefString(cfg.BindDomain)) {
		slog.WarnContext(ctx, "panel: synced site cert does not cover bind domain",
			"certId", certID, "trigger", trigger, "bindDomain", derefString(cfg.BindDomain))
	}
	now := s.now()
	issuer := fields.Issuer
	notBefore, notAfter := fields.NotBefore, fields.NotAfter
	detail := map[string]any{"certId": certID, "trigger": trigger, "source": rec.Source}
	entry := auditSystemEntry(ActionPanelCertUpdated, ObjectTypePanelCert, detail)
	if actor != nil && actor.Username != "" && actor.Username != "system" {
		entry = auditEntry(actor, ActionPanelCertUpdated, ObjectTypePanelCert, detail)
	}
	return s.withTx(ctx, func(tx *storepanel.TxStore) error {
		if err := tx.Cert().Upsert(ctx, storepanel.Cert{
			CertPEM: rec.CertPEM, KeyPEM: rec.KeyPEM, Source: rec.Source,
			Issuer: &issuer, NotBefore: &notBefore, NotAfter: &notAfter,
		}, now); err != nil {
			return fmt.Errorf("panel: cert sync upsert: %w", err)
		}
		if err := tx.Config().Update(ctx, storepanel.ConfigChanges{HTTPSMode: &modeAfter}, now); err != nil {
			return fmt.Errorf("panel: cert sync link https_mode: %w", err)
		}
		return tx.Audit().Append(ctx, entry, now)
	})
}
