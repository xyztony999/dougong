package sitemgmt

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// TLS 配置服务（v3.6 D-34，api-site-mgmt.md §4.2.4 site/tls）：TLS 版本 /
// 加密套件与 OCSP 装订写回；状态全部读时自 server 块指令推导（无存储）。

// readTlsState 读时推导 TlsState（仅 nginx 且已启用 HTTPS 的块）。
func readTlsState(block *nginxx.Node) *TlsState {
	if block == nil {
		return nil
	}
	st := &TlsState{
		Supported:       true,
		HTTPS:           blockHasHTTPS(block),
		Protocols:       []string{TLSProtocolTLS12, TLSProtocolTLS13},
		ProtocolsSource: "default",
		CipherPreset:    TLSCipherDefault,
	}
	// protocols
	if n := findDirective(block, "ssl_protocols"); n != nil && len(n.Args) > 0 {
		known := map[string]bool{}
		canonical := true
		var seq []string
		for _, tok := range n.Args {
			var val string
			switch tok {
			case "TLSv1.2":
				val = TLSProtocolTLS12
			case "TLSv1.3":
				val = TLSProtocolTLS13
			default:
				canonical = false
				continue
			}
			if known[val] {
				canonical = false
			}
			known[val] = true
			seq = append(seq, val)
		}
		// 规范序校验：必须与 tls12 在前固定序一致（单值自然一致）。
		canonicalSeq := canonicalProtocolSeq(known)
		if len(seq) != len(canonicalSeq) || strings.Join(seq, ",") != strings.Join(canonicalSeq, ",") {
			canonical = false
		}
		if len(canonicalSeq) > 0 {
			st.Protocols = canonicalSeq
		} else {
			st.Protocols = []string{}
		}
		if canonical {
			st.ProtocolsSource = "panel"
		} else {
			st.ProtocolsSource = "config"
		}
	}
	// cipher
	if n := findDirective(block, "ssl_ciphers"); n != nil && len(n.Args) > 0 {
		val := n.Args[0]
		st.CipherString = &val
		switch val {
		case TLSCipherPresets[TLSCipherModern]:
			st.CipherPreset = TLSCipherModern
		case TLSCipherPresets[TLSCipherIntermediate]:
			st.CipherPreset = TLSCipherIntermediate
		default:
			if TLSCipherStringPattern.MatchString(val) {
				st.CipherPreset = TLSCipherCustom
			} else {
				st.CipherPreset = "config"
			}
		}
	}
	// ocsp stapling
	st.OCSPStapling = readOCSPStaplingState(block)
	return st
}

func canonicalProtocolSeq(set map[string]bool) []string {
	out := make([]string, 0, 2)
	if set[TLSProtocolTLS12] {
		out = append(out, TLSProtocolTLS12)
	}
	if set[TLSProtocolTLS13] {
		out = append(out, TLSProtocolTLS13)
	}
	return out
}

func readOCSPStaplingState(block *nginxx.Node) OCSPStaplingState {
	st := OCSPStaplingState{}
	for _, ch := range block.Children {
		if ch.Kind != nginxx.KindDirective {
			continue
		}
		switch ch.Name {
		case "ssl_stapling":
			if len(ch.Args) > 0 && ch.Args[0] == "on" {
				st.Enabled = true
			}
		case "ssl_stapling_verify":
			if len(ch.Args) > 0 && ch.Args[0] == "on" {
				st.Verify = true
			}
		case "ssl_trusted_certificate":
			if len(ch.Args) > 0 {
				v := ch.Args[0]
				st.TrustedCertificate = &v
			}
		case "resolver":
			st.ResolverConfigured = true
		}
	}
	return st
}

// sslCertificateValue 取块内 ssl_certificate 指令值。
func sslCertificateValue(block *nginxx.Node) string {
	n := findDirective(block, "ssl_certificate")
	if n == nil || len(n.Args) == 0 {
		return ""
	}
	return n.Args[0]
}

// resolvNameservers 读取 resolv.conf 的 nameserver 行（合法 IP 去重）。
func (s *Service) resolvNameservers() []string {
	raw, err := os.ReadFile(s.resolvConf)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, ln := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(strings.TrimSpace(ln))
		if len(fields) < 2 || fields[0] != "nameserver" {
			continue
		}
		ip := fields[1]
		if net.ParseIP(ip) == nil || seen[ip] {
			continue
		}
		seen[ip] = true
		out = append(out, ip)
	}
	return out
}

// parseCertChainCount 解析 PEM 证书链张数（不可解析返回错误）。
func parseCertChainCount(content string) (int, error) {
	rest := []byte(content)
	count := 0
	for {
		block, r := pem.Decode(rest)
		if block == nil {
			break
		}
		rest = r
		if block.Type != "CERTIFICATE" {
			continue
		}
		if _, err := x509.ParseCertificate(block.Bytes); err != nil {
			return 0, err
		}
		count++
	}
	if count == 0 {
		return 0, fmt.Errorf("no certificate found in PEM")
	}
	return count, nil
}

func ocspPrereqErr(reason, zh, en string) error {
	return errcode.ErrOCSPPrerequisite.WithData(map[string]any{
		"reason": reason,
		"hint":   i18n.B(zh, en),
	})
}

// SetTLS POST /sites/site/tls（admin+CSRF；v3.6 D-34）：仅 nginx HTTPS
// server 块；支持 protocols / cipherPreset / ocspStapling 任意组合；零变更
// 不写回不审计；有变更经 WritePipeline + reload。
func (s *Service) SetTLS(ctx context.Context, actor *authsvc.Identity, req TLSRequest) (*TLSData, error) {
	if req.Protocols == nil && req.CipherPreset == nil && req.OCSPStapling == nil {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"values", "至少提供 protocols/cipherPreset/ocspStapling 之一",
			"Provide at least one of protocols, cipherPreset, ocspStapling"))
	}
	entry, err := s.resolveSite(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	if webServerOf(entry) != WebServerNginx {
		capability := "tls"
		if req.Protocols == nil && req.CipherPreset == nil && req.OCSPStapling != nil {
			capability = "ocsp"
		}
		return nil, s.capabilityUnsupported(webServerOf(entry), capability)
	}
	if err := s.requireNginx(); err != nil {
		return nil, err
	}
	tgt, _, err := s.openEdit(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	if !blockHasHTTPS(tgt.block) {
		return nil, errcode.ErrTLSRequiresHTTPS.WithData(ReasonData{Reason: "no_https"})
	}
	// 字段校验。
	if req.Protocols != nil {
		if len(req.Protocols) == 0 {
			return nil, errcode.ErrValidation.WithFields(errcode.Field(
				"protocols", "protocols 不能为空", "protocols must not be empty"))
		}
		seen := map[string]bool{}
		for _, p := range req.Protocols {
			if p != TLSProtocolTLS12 && p != TLSProtocolTLS13 {
				return nil, errcode.ErrValidation.WithFields(errcode.Field(
					"protocols", "protocols 仅支持 tls12|tls13", "protocols must be tls12|tls13"))
			}
			if seen[p] {
				return nil, errcode.ErrValidation.WithFields(errcode.Field(
					"protocols", "protocols 不能重复", "protocols must not contain duplicates"))
			}
			seen[p] = true
		}
	}
	if req.CipherPreset != nil {
		switch *req.CipherPreset {
		case TLSCipherDefault, TLSCipherModern, TLSCipherIntermediate, TLSCipherCustom:
		default:
			return nil, errcode.ErrValidation.WithFields(errcode.Field(
				"cipherPreset", "cipherPreset 仅支持 default|modern|intermediate|custom",
				"cipherPreset must be default|modern|intermediate|custom"))
		}
	}
	if req.CipherPreset != nil && *req.CipherPreset == TLSCipherCustom {
		if req.CipherString == "" || !TLSCipherStringPattern.MatchString(req.CipherString) {
			return nil, errcode.ErrValidation.WithFields(errcode.Field(
				"cipherString", "custom 时 cipherString 必填且须匹配套件白名单",
				"cipherString is required for custom and must match the cipher whitelist"))
		}
	} else if req.CipherString != "" {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"cipherString", "非 custom 时不得提供 cipherString",
			"cipherString must not be provided unless cipherPreset is custom"))
	}
	// OCSP 开启前置（SITE_028）。
	var resolverNames []string
	if req.OCSPStapling != nil && *req.OCSPStapling {
		certPath := sslCertificateValue(tgt.block)
		if certPath == "" {
			return nil, ocspPrereqErr("no_certificate",
				"该站点未配置证书", "This site does not have a certificate configured")
		}
		certContent, _, rerr := s.gw.ReadFile(certPath)
		if rerr != nil {
			return nil, ocspPrereqErr("cert_unreadable",
				"证书文件不可读或无法解析", "The certificate file is unreadable or cannot be parsed")
		}
		count, perr := parseCertChainCount(certContent)
		if perr != nil {
			return nil, ocspPrereqErr("cert_unreadable",
				"证书文件不可读或无法解析", "The certificate file is unreadable or cannot be parsed")
		}
		if count < OCSPMinCertChain {
			return nil, ocspPrereqErr("chain_incomplete",
				"证书文件未包含完整证书链（至少需要证书与签发者两张）",
				"The certificate file does not contain a complete chain (at least the certificate and issuer are required)")
		}
		if findDirective(tgt.block, "resolver") == nil {
			resolverNames = s.resolvNameservers()
			if len(resolverNames) == 0 {
				return nil, ocspPrereqErr("no_resolver",
					"未找到可用的 DNS 服务器，无法开启 OCSP 装订",
					"No usable DNS resolver was found; cannot enable OCSP stapling")
			}
		}
	}

	changedTLS := false
	changedOCSP := false
	// protocols
	if req.Protocols != nil {
		set := map[string]bool{}
		for _, p := range req.Protocols {
			set[p] = true
		}
		seq := canonicalProtocolSeq(set)
		tokens := make([]string, 0, len(seq))
		for _, p := range seq {
			tokens = append(tokens, TLSProtocolTokens[p])
		}
		cur := findDirective(tgt.block, "ssl_protocols")
		same := false
		if cur != nil && len(cur.Args) == len(tokens) {
			same = true
			for i := range tokens {
				if cur.Args[i] != tokens[i] {
					same = false
					break
				}
			}
		}
		if !same {
			if err := setDirectives(tgt.tree, tgt.block, "ssl_protocols",
				[]string{renderDirective("ssl_protocols", tokens...)}); err != nil {
				return nil, fmt.Errorf("site-mgmt: edit ssl_protocols: %w", err)
			}
			changedTLS = true
		}
	}
	// cipherPreset
	if req.CipherPreset != nil {
		preset := *req.CipherPreset
		cur := findDirective(tgt.block, "ssl_ciphers")
		switch preset {
		case TLSCipherDefault:
			if cur != nil {
				if err := removeDirectives(tgt.tree, tgt.block, "ssl_ciphers"); err != nil {
					return nil, fmt.Errorf("site-mgmt: remove ssl_ciphers: %w", err)
				}
				changedTLS = true
			}
		default:
			str := req.CipherString
			if preset == TLSCipherModern {
				str = TLSCipherPresets[TLSCipherModern]
			} else if preset == TLSCipherIntermediate {
				str = TLSCipherPresets[TLSCipherIntermediate]
			}
			if cur == nil || len(cur.Args) == 0 || cur.Args[0] != str {
				if err := setDirectives(tgt.tree, tgt.block, "ssl_ciphers",
					[]string{renderDirective("ssl_ciphers", `"`+str+`"`)}); err != nil {
					return nil, fmt.Errorf("site-mgmt: edit ssl_ciphers: %w", err)
				}
				changedTLS = true
			}
		}
	}
	// ocspStapling
	if req.OCSPStapling != nil {
		if *req.OCSPStapling {
			// 确保 ssl_stapling on / verify on / trusted_certificate / resolver。
			if n := findDirective(tgt.block, "ssl_stapling"); n == nil || len(n.Args) == 0 || n.Args[0] != "on" {
				if err := setDirectives(tgt.tree, tgt.block, "ssl_stapling",
					[]string{renderDirective("ssl_stapling", "on")}); err != nil {
					return nil, fmt.Errorf("site-mgmt: edit ssl_stapling: %w", err)
				}
				changedOCSP = true
			}
			if n := findDirective(tgt.block, "ssl_stapling_verify"); n == nil || len(n.Args) == 0 || n.Args[0] != "on" {
				if err := setDirectives(tgt.tree, tgt.block, "ssl_stapling_verify",
					[]string{renderDirective("ssl_stapling_verify", "on")}); err != nil {
					return nil, fmt.Errorf("site-mgmt: edit ssl_stapling_verify: %w", err)
				}
				changedOCSP = true
			}
			certPath := sslCertificateValue(tgt.block)
			if n := findDirective(tgt.block, "ssl_trusted_certificate"); n == nil || len(n.Args) == 0 || n.Args[0] != certPath {
				if err := setDirectives(tgt.tree, tgt.block, "ssl_trusted_certificate",
					[]string{renderDirective("ssl_trusted_certificate", quoteIfNeeded(certPath))}); err != nil {
					return nil, fmt.Errorf("site-mgmt: edit ssl_trusted_certificate: %w", err)
				}
				changedOCSP = true
			}
			if findDirective(tgt.block, "resolver") == nil {
				if len(resolverNames) == 0 {
					resolverNames = s.resolvNameservers()
				}
				if len(resolverNames) > 0 {
					args := append(append([]string(nil), resolverNames...), "valid="+OCSPResolverValid)
					if err := setDirectives(tgt.tree, tgt.block, "resolver",
						[]string{renderDirective("resolver", args...)}); err != nil {
						return nil, fmt.Errorf("site-mgmt: insert resolver: %w", err)
					}
					changedOCSP = true
				}
			}
		} else {
			if findDirective(tgt.block, "ssl_stapling") != nil {
				if err := removeDirectives(tgt.tree, tgt.block, "ssl_stapling"); err != nil {
					return nil, fmt.Errorf("site-mgmt: remove ssl_stapling: %w", err)
				}
				changedOCSP = true
			}
			if findDirective(tgt.block, "ssl_stapling_verify") != nil {
				if err := removeDirectives(tgt.tree, tgt.block, "ssl_stapling_verify"); err != nil {
					return nil, fmt.Errorf("site-mgmt: remove ssl_stapling_verify: %w", err)
				}
				changedOCSP = true
			}
		}
	}
	if !changedTLS && !changedOCSP {
		cur := readTlsState(tgt.block)
		return &TLSData{SiteID: req.SiteID, Tls: *cur}, nil
	}
	content, err := tgt.serialize()
	if err != nil {
		return nil, fmt.Errorf("site-mgmt: serialize %s: %w", tgt.file, err)
	}
	if err := s.applyPipeline(ctx, tgt.file, content, false); err != nil {
		return nil, err
	}
	if req.Protocols != nil || req.CipherPreset != nil {
		detail := map[string]any{"siteId": req.SiteID, "changed": changedTLS}
		if req.Protocols != nil {
			detail["protocols"] = req.Protocols
		}
		if req.CipherPreset != nil {
			detail["cipherPreset"] = *req.CipherPreset
		}
		s.auditAction(ctx, actor, AuditActionSiteTLSUpdated, ObjectTypeSite, req.SiteID, detail, true)
	}
	if req.OCSPStapling != nil {
		s.auditAction(ctx, actor, AuditActionSiteOCSPUpdated, ObjectTypeSite, req.SiteID,
			map[string]any{"siteId": req.SiteID, "enabled": *req.OCSPStapling, "changed": changedOCSP}, true)
	}
	reloadErr := s.reloadAfterWrite(ctx)
	state := s.tlsStateForSite(ctx, req.SiteID)
	if state == nil {
		state = readTlsState(tgt.block)
	}
	return &TLSData{SiteID: req.SiteID, Tls: *state}, reloadErr
}

// tlsStateForSite 写后回读盘上状态。
func (s *Service) tlsStateForSite(ctx context.Context, siteID string) *TlsState {
	e, err := s.resolveSite(ctx, siteID)
	if err != nil || webServerOf(e) != WebServerNginx {
		return nil
	}
	return readTlsState(e.Block.Node)
}
