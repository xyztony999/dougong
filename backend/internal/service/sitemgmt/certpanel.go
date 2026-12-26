package sitemgmt

// 面板证书生命周期跨模块契约（v3.2；api-site-mgmt.md §4.1.5/§5.1 与
// api-panel-core.md v3.4 D-P26 互消费登记）：
//   - GetForPanelInstall：证书行实况与 cert/key 材料只读读取（panel-core
//     cert/deploy 消费的 OHS 提供方；接口定义在本模块、经 main 装配注入，
//     panel 侧为消费方镜像契约）。材料只读不改写——acme=托管文件、imported=
//     源站原文件（I-04 不变）；行不存在 → CERT_001（消费方 3.4 复用登记）。
//   - CertPanelInstalledResolver：cert/list 逐行指纹（证书 DER SHA-256）与
//     panel-core 当前证书指纹比对得 installedOnPanel；文件不可读如实 false。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

// PanelInstallRecord 是 GetForPanelInstall 返回的证书行实况与材料（结构权威
// api-site-mgmt.md §4.1.5；材料路径属内部实现不下发，与 cert/list 不下发
// storage_path 同口径）。材料为 PEM 文本，只读。
type PanelInstallRecord struct {
	Source  string   // cert_source（acme|imported）
	Domains []string // SAN 全集
	Status  string   // cert_status 读时推算（D-08，imported 元数据读时刷新）
	CertPEM string
	KeyPEM  string
}

// GetForPanelInstall 证书行与材料只读读取（每次调用实时读表与文件、不缓存；
// 最小暴露——仅此一个方法，不暴露列表/写语义）。
func (s *Service) GetForPanelInstall(ctx context.Context, certID int64) (PanelInstallRecord, error) {
	row, err := s.certByID(ctx, certID) // 行不存在 → CERT_001（ErrCertNotFound）
	if err != nil {
		return PanelInstallRecord{}, err
	}
	certPath, keyPath := s.panelInstallMaterialPaths(ctx, row)
	if certPath == "" || keyPath == "" {
		return PanelInstallRecord{}, fmt.Errorf("证书 %d 的材料文件不可定位（source=%s）", certID, row.Source)
	}
	certPEM, _, rerr := s.gw.ReadFile(certPath)
	if rerr != nil {
		return PanelInstallRecord{}, fmt.Errorf("读取证书文件失败: %w", rerr)
	}
	keyPEM, _, kerr := s.gw.ReadFile(keyPath)
	if kerr != nil {
		return PanelInstallRecord{}, fmt.Errorf("读取私钥文件失败: %w", kerr)
	}
	return PanelInstallRecord{
		Source:  row.Source,
		Domains: nonEmpty(row.Domains),
		Status:  s.computeCert(row, s.clock()).Status,
		CertPEM: certPEM,
		KeyPEM:  keyPEM,
	}, nil
}

// panelInstallMaterialPaths 证书/私钥材料定位（只读不改写，I-04）：
// acme=托管目录成对文件（storage_path 与其 -key.pem 成对命名约定）；
// imported=origin_path 与扫描到的站点配置 ssl_certificate_key（源站原文件
// ——key 路径取自引用该证书的站点配置实况，配置中未指明视为不可定位）。
func (s *Service) panelInstallMaterialPaths(ctx context.Context, row storesitemgmt.Certificate) (certPath, keyPath string) {
	switch row.Source {
	case storesitemgmt.SourceAcme:
		if row.StoragePath == nil || *row.StoragePath == "" {
			return "", ""
		}
		return *row.StoragePath, certKeyPathOf(*row.StoragePath)
	case storesitemgmt.SourceImported:
		if row.OriginPath == nil || *row.OriginPath == "" {
			return "", ""
		}
		scan, err := s.scanSites(ctx)
		if err != nil {
			return *row.OriginPath, "" // 扫描不可得：证书可定位、私钥不可（如实报不可用）
		}
		for i := range scan.Entries {
			if filepath.Clean(scan.Entries[i].Block.SSLCert) == filepath.Clean(*row.OriginPath) &&
				scan.Entries[i].Block.SSLCertKey != "" {
				return *row.OriginPath, scan.Entries[i].Block.SSLCertKey
			}
		}
		return *row.OriginPath, ""
	}
	return "", ""
}

// ---- CertPanelInstalledResolver（§4.1.1 领域服务，v3.2）----

// certFileFingerprint 行证书材料（叶证书 DER）的 SHA-256 十六进制指纹；
// 文件不可读/不可解析返回空串（消费方按「未安装」false 如实处理）。
// acme=托管文件、imported=源站文件，读时解析（与 D-08 元数据刷新同法）。
func (s *Service) certFileFingerprint(row storesitemgmt.Certificate) string {
	var path string
	switch row.Source {
	case storesitemgmt.SourceAcme:
		if row.StoragePath != nil {
			path = *row.StoragePath
		}
	case storesitemgmt.SourceImported:
		if row.OriginPath != nil {
			path = *row.OriginPath
		}
	}
	if path == "" {
		return ""
	}
	leaf, err := parseCertFile(s.gw, path)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(leaf.Raw)
	return hex.EncodeToString(sum[:])
}

// panelCertFingerprint 取 panel-core 当前证书指纹（OHS 消费；供给不可用或
// 返回空 → 逐行比对落 false——「已安装到面板」无依据时不虚构）。
func (s *Service) panelCertFingerprint(ctx context.Context) string {
	if s.panelFP == nil {
		return ""
	}
	fp, err := s.panelFP.CurrentPanelCertFingerprint(ctx)
	if err != nil {
		return ""
	}
	return fp
}

// installedOnPanel 逐行判定（指纹一致 → true；行材料不可读 → 如实 false）。
func (s *Service) installedOnPanel(panelFP string, row storesitemgmt.Certificate) bool {
	if panelFP == "" {
		return false
	}
	fp := s.certFileFingerprint(row)
	return fp != "" && strings.EqualFold(fp, panelFP)
}

// installedPanelFingerprint 变更前指纹：该行当前材料与面板证书一致时返回指纹，
// 否则返回空（调用方据此决定要不要回写）。
func (s *Service) installedPanelFingerprint(ctx context.Context, row storesitemgmt.Certificate) string {
	fp := s.panelCertFingerprint(ctx)
	if !s.installedOnPanel(fp, row) {
		return ""
	}
	return fp
}

// syncPanelCert 续期/替换成功后回写面板证书。回写失败只记日志：网站证书已经落盘，
// 不因面板副本失败而把这次续期或替换判失败。
func (s *Service) syncPanelCert(ctx context.Context, certID int64, beforeFP string, actor *authsvc.Identity, trigger string) {
	if s.panelSync == nil || beforeFP == "" {
		return
	}
	if err := s.panelSync.SyncIfFingerprint(ctx, certID, beforeFP, actor, trigger); err != nil {
		slog.WarnContext(ctx, "site-mgmt: sync panel cert", "cert", certID, "trigger", trigger, "err", err)
	}
}
