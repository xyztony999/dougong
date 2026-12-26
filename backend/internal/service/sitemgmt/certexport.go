package sitemgmt

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"strconv"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

// CertExportService（v3.6 D-32）：证书导出（ZIP：fullchain.pem / privkey.pem /
// meta.json；仅管理员；写响应头前记 security 审计 cert_exported）。

// CertExportBundle 是导出产物（handler 在审计后写响应头与字节）。
type CertExportBundle struct {
	FileName string
	Data     []byte
}

type certExportMeta struct {
	ID            int64    `json:"id"`
	PrimaryDomain string   `json:"primaryDomain"`
	Domains       []string `json:"domains"`
	Issuer        string   `json:"issuer"`
	Source        string   `json:"source"`
	Challenge     *string  `json:"challenge"`
	NotBefore     *string  `json:"notBefore"`
	NotAfter      *string  `json:"notAfter"`
	ExportedAt    string   `json:"exportedAt"`
}

func certExportErr(reason, zh, en string) error {
	return errcode.ErrCertExportUnavailable.WithData(map[string]any{
		"reason": reason,
		"hint":   i18n.B(zh, en),
	})
}

// CertExport GET /sites/cert/export（admin）：定位材料 → 读取两文件（各
// ≤1MiB）→ 组装 ZIP → 记 security 审计 → 返回字节。
func (s *Service) CertExport(ctx context.Context, actor *authsvc.Identity, certID int64) (*CertExportBundle, error) {
	row, err := s.certByID(ctx, certID)
	if err != nil {
		return nil, err
	}
	certPath, keyPath := s.panelInstallMaterialPaths(ctx, row)
	if row.Source == storesitemgmt.SourceAcme {
		if certPath == "" || keyPath == "" || !s.gw.Exists(certPath) || !s.gw.Exists(keyPath) {
			return nil, certExportErr("acme_material_missing",
				"面板托管证书或私钥文件缺失", "The panel-managed certificate or private key file is missing")
		}
	} else {
		if keyPath == "" || !s.gw.Exists(keyPath) {
			return nil, certExportErr("imported_key_missing",
				"未找到该证书对应的私钥文件（站点配置未声明 ssl_certificate_key）",
				"No private key file was found for this certificate (no ssl_certificate_key declared in site configuration)")
		}
		if certPath == "" || !s.gw.Exists(certPath) {
			return nil, certExportErr("read_failed",
				"证书文件不可读，无法导出", "The certificate file is unreadable and cannot be exported")
		}
	}
	certPEM, _, cerr := s.gw.ReadFile(certPath)
	if cerr != nil || len(certPEM) > CERTMaterialSizeLimit {
		return nil, certExportErr("read_failed",
			"证书文件不可读或超过 1MiB 上限", "The certificate file is unreadable or exceeds the 1MiB limit")
	}
	keyPEM, _, kerr := s.gw.ReadFile(keyPath)
	if kerr != nil || len(keyPEM) > CERTMaterialSizeLimit {
		return nil, certExportErr("read_failed",
			"私钥文件不可读或超过 1MiB 上限", "The private key file is unreadable or exceeds the 1MiB limit")
	}
	now := s.clock()
	c := s.computeCert(row, now)
	meta := certExportMeta{
		ID:            row.ID,
		PrimaryDomain: row.PrimaryDomain,
		Domains:       nonEmpty(row.Domains),
		Issuer:        c.Issuer,
		Source:        row.Source,
		Challenge:     row.Challenge,
		NotBefore:     timePtrStr(c.NotBefore),
		NotAfter:      timePtrStr(c.NotAfter),
		ExportedAt:    formatTS(now),
	}
	metaJSON, jerr := json.Marshal(meta)
	if jerr != nil {
		return nil, certExportErr("read_failed", "导出元数据组装失败", "Failed to assemble export metadata")
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	members := []struct {
		name string
		data []byte
	}{
		{"fullchain.pem", []byte(certPEM)},
		{"privkey.pem", []byte(keyPEM)},
		{"meta.json", metaJSON},
	}
	for _, m := range members {
		hdr := &zip.FileHeader{Name: m.name, Method: zip.Deflate}
		hdr.Modified = now
		w, werr := zw.CreateHeader(hdr)
		if werr != nil {
			return nil, certExportErr("read_failed", "导出包组装失败", "Failed to assemble the export archive")
		}
		if _, werr := w.Write(m.data); werr != nil {
			return nil, certExportErr("read_failed", "导出包组装失败", "Failed to assemble the export archive")
		}
	}
	if err := zw.Close(); err != nil {
		return nil, certExportErr("read_failed", "导出包组装失败", "Failed to assemble the export archive")
	}
	// 校验通过后、写响应头前记 security 审计（D-32）。
	s.auditActionCategory(ctx, actor, audit.CategorySecurity, AuditActionCertExported,
		ObjectTypeCertificate, strconv.FormatInt(certID, 10), map[string]any{
			"primaryDomain": row.PrimaryDomain,
			"source":        row.Source,
			"format":        "zip",
			"includesKey":   true,
		}, true)
	return &CertExportBundle{
		FileName: normalizeDomain(row.PrimaryDomain) + "-cert-bundle.zip",
		Data:     buf.Bytes(),
	}, nil
}
