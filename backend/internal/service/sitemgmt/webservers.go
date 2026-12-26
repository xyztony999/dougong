package sitemgmt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
)

// v3.6（D-35）多 Web 服务器适配：WebServerAdapter + WebServerRegistry。
// nginx 适配器封装既有 NginxGateway（行为零变化）；Apache/Caddy 适配器仅
// 扫描/管理其面板片段目录内带 `# dougong: site` 标记的站点文件（单站点
// 独占，不解析存量配置），配置校验/重启经命令参数数组与既有 SysdGateway。

type webServerRegistry struct {
	svc      *Service
	apache   *externalBackend
	caddy    *externalBackend
	command  func(ctx context.Context, bin string, args []string) (stdout string, exitCode int, err error)
	lookPath func(file string) (string, error)
}

type externalBackend struct {
	reg      *webServerRegistry
	wsType   string
	binCfg   string
	rootCfg  string
	ext      string
	autoBins []string
	autoRoot []string
	unitType string // apache2 | httpd | caddy
}

func defaultWebServerCommand(ctx context.Context, bin string, args []string) (string, int, error) {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, bin, args...) // 字面量参数数组（R-08）
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && cctx.Err() == nil {
			return buf.String(), ee.ExitCode(), nil
		}
		return buf.String(), -1, err
	}
	return buf.String(), 0, nil
}

func newWebServerRegistry(s *Service, opts Options) *webServerRegistry {
	reg := &webServerRegistry{
		svc:      s,
		command:  opts.WebServerCommand,
		lookPath: opts.LookPath,
	}
	if reg.command == nil {
		reg.command = defaultWebServerCommand
	}
	if reg.lookPath == nil {
		reg.lookPath = exec.LookPath
	}
	reg.apache = &externalBackend{
		reg: reg, wsType: WebServerApache, binCfg: opts.ApacheBin, rootCfg: opts.ApacheConfRoot,
		ext:      ApacheSiteFileSuffix,
		autoBins: []string{"apache2ctl", "apachectl", "httpd"},
		autoRoot: []string{"/etc/apache2", "/etc/httpd"},
	}
	reg.caddy = &externalBackend{
		reg: reg, wsType: WebServerCaddy, binCfg: orDefault(opts.CaddyBin, "caddy"),
		rootCfg: orDefault(opts.CaddyConfRoot, "/etc/caddy"),
		ext:     CaddySiteFileSuffix,
	}
	return reg
}

func (r *webServerRegistry) adapters() []*externalBackend {
	return []*externalBackend{r.apache, r.caddy}
}

func (r *webServerRegistry) byType(ws string) *externalBackend {
	switch ws {
	case WebServerApache:
		return r.apache
	case WebServerCaddy:
		return r.caddy
	}
	return nil
}

// probeAll 固定 nginx/apache/caddy 顺序实时探测（不缓存）。
func (r *webServerRegistry) probeAll(ctx context.Context) []WebServerStatus {
	out := make([]WebServerStatus, 0, len(WebServerTypes))
	// nginx
	st := WebServerStatus{
		Type:         WebServerNginx,
		Available:    r.svc.gw.Available() == nil,
		Capabilities: WebServerCapabilities(WebServerNginx),
	}
	if root := r.svc.gw.ConfRoot(); root != "" {
		v := root
		st.ConfigRoot = &v
	}
	if !st.Available {
		reason := "binary_missing"
		st.Reason = &reason
	}
	out = append(out, st)
	for _, b := range r.adapters() {
		out = append(out, b.probe(ctx))
	}
	return out
}

func (b *externalBackend) probe(ctx context.Context) WebServerStatus {
	st := WebServerStatus{Type: b.wsType, Capabilities: WebServerCapabilities(b.wsType)}
	bin, binErr := b.resolveBin()
	root := b.resolveRoot()
	if root != "" {
		if fi, err := os.Stat(root); err == nil && fi.IsDir() {
			v := root
			st.ConfigRoot = &v
		}
	}
	if binErr != nil {
		reason := "binary_missing"
		st.Reason = &reason
		return st
	}
	if root == "" {
		reason := "config_root_missing"
		st.Reason = &reason
		return st
	}
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		reason := "config_root_missing"
		st.Reason = &reason
		return st
	}
	_, frag := b.fragmentDir(root)
	if !b.mainConfigIncludes(root, filepath.Base(frag)) {
		reason := "fragment_dir_not_included"
		st.Reason = &reason
		return st
	}
	st.Available = true
	if out, exit, err := b.reg.command(ctx, bin, b.versionArgs()); err == nil && exit == 0 {
		if v := firstNonEmptyLine(out); v != "" {
			st.Version = &v
		}
	}
	return st
}

func (b *externalBackend) versionArgs() []string {
	if b.wsType == WebServerCaddy {
		return []string{"version"}
	}
	return []string{"-v"}
}

func firstNonEmptyLine(s string) string {
	for _, ln := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(ln); t != "" {
			return t
		}
	}
	return ""
}

func (b *externalBackend) resolveBin() (string, error) {
	if b.binCfg != "" {
		if strings.ContainsAny(b.binCfg, `/\`) {
			st, err := os.Stat(b.binCfg)
			if err != nil || st.IsDir() {
				return "", fmt.Errorf("executable not available")
			}
			return b.binCfg, nil
		}
		return b.reg.lookPath(b.binCfg)
	}
	for _, c := range b.autoBins {
		if p, err := b.reg.lookPath(c); err == nil && p != "" {
			return p, nil
		}
	}
	return "", fmt.Errorf("no apache executable found")
}

func (b *externalBackend) resolveRoot() string {
	if b.rootCfg != "" {
		return b.rootCfg
	}
	for _, c := range b.autoRoot {
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return c
		}
	}
	return ""
}

// fragmentDir 返回 Apache/Caddy 面板片段目录。
func (b *externalBackend) fragmentDir(root string) (string, string) {
	if b.wsType == WebServerCaddy {
		d := filepath.Join(root, caddyFragmentDir)
		return d, d
	}
	if fi, err := os.Stat(filepath.Join(root, apacheDebianFragDir)); err == nil && fi.IsDir() {
		d := filepath.Join(root, apacheDebianFragDir)
		return d, d
	}
	if fi, err := os.Stat(filepath.Join(root, apacheRHELFragDir)); err == nil && fi.IsDir() {
		d := filepath.Join(root, apacheRHELFragDir)
		return d, d
	}
	// 默认：Debian 布局 sites-enabled，RHEL 布局（存在 httpd.conf）conf.d。
	if _, err := os.Stat(filepath.Join(root, "httpd.conf")); err == nil {
		d := filepath.Join(root, apacheRHELFragDir)
		return d, d
	}
	d := filepath.Join(root, apacheDebianFragDir)
	return d, d
}

// mainConfigIncludes 主配置是否包含面板片段目录（不改写主配置）。
func (b *externalBackend) mainConfigIncludes(root, fragBase string) bool {
	if b.wsType == WebServerCaddy {
		raw, err := os.ReadFile(filepath.Join(root, "Caddyfile"))
		if err != nil {
			return false
		}
		s := string(raw)
		return strings.Contains(s, "import") && strings.Contains(s, fragBase)
	}
	for _, name := range []string{"apache2.conf", "httpd.conf", filepath.Join("conf", "httpd.conf")} {
		raw, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		s := strings.ToLower(string(raw))
		if strings.Contains(s, "include") && strings.Contains(s, strings.ToLower(fragBase)) {
			return true
		}
	}
	return false
}

// ---- scan ----

// externalSiteModel 是 Apache/Caddy 面板站点文件的解析模型。
type externalSiteModel struct {
	WebServer   string
	Type        string
	Listen      string
	Enabled     bool
	ServerNames []string
	Root        string
	Upstream    string
	HostHeader  string
	Websocket   bool
	Cert        string
	Key         string
}

func (r *webServerRegistry) scanExternal(ctx context.Context) []SiteEntry {
	var out []SiteEntry
	for _, b := range r.adapters() {
		root := b.resolveRoot()
		if root == "" {
			continue
		}
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			continue
		}
		_, frag := b.fragmentDir(root)
		entries, err := os.ReadDir(frag)
		if err != nil {
			if !os.IsNotExist(err) {
				slog.WarnContext(ctx, "site-mgmt: scan external fragment dir failed",
					"backend", b.wsType, "dir", frag, "err", err)
			}
			continue
		}
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), b.ext) ||
				!strings.HasPrefix(e.Name(), ApacheSiteFilePrefix) {
				continue
			}
			names = append(names, e.Name())
		}
		sort.Strings(names)
		for _, name := range names {
			file := filepath.Join(frag, name)
			content, rerr := os.ReadFile(file)
			if rerr != nil {
				slog.WarnContext(ctx, "site-mgmt: read external site file failed", "file", file, "err", rerr)
				continue
			}
			model, perr := b.parseSite(string(content))
			if perr != nil {
				continue // 无面板标记：不解析存量配置
			}
			out = append(out, b.entryFromModel(file, model, string(content)))
		}
	}
	return out
}

func (b *externalBackend) parseSite(content string) (*externalSiteModel, error) {
	lines := strings.Split(content, "\n")
	markerIdx := -1
	kv := map[string]string{}
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if !strings.HasPrefix(t, SiteMarkerPrefix) {
			continue
		}
		if len(t) > len(SiteMarkerPrefix) && t[len(SiteMarkerPrefix)] != ' ' {
			continue
		}
		markerIdx = i
		for _, tok := range strings.Fields(strings.TrimSpace(strings.TrimPrefix(t, SiteMarkerPrefix))) {
			if k, v, ok := strings.Cut(tok, "="); ok {
				kv[k] = v
			}
		}
		break
	}
	if markerIdx < 0 {
		return nil, fmt.Errorf("no panel marker")
	}
	typ := kv["type"]
	if typ != SiteTypeStatic && typ != SiteTypePHPFPM && typ != SiteTypeReverseProx {
		return nil, fmt.Errorf("invalid marker type")
	}
	m := &externalSiteModel{
		WebServer:  b.wsType,
		Type:       typ,
		Listen:     kv["listen"],
		Enabled:    kv["enabled"] != "0",
		HostHeader: defaultHostHeader,
		Websocket:  kv["ws"] != "0",
	}
	if m.Listen == "" {
		m.Listen = "80"
	}
	if h := kv["host"]; h != "" {
		if decoded, err := url.QueryUnescape(h); err == nil && decoded != "" {
			m.HostHeader = decoded
		}
	}
	body := strings.Join(lines[markerIdx+1:], "\n")
	if !m.Enabled {
		body = nginxx.StripCommentPrefix(body)
	}
	if b.wsType == WebServerApache {
		b.parseApacheBody(m, body)
	} else {
		b.parseCaddyBody(m, body)
	}
	if len(m.ServerNames) == 0 {
		return nil, fmt.Errorf("no server names")
	}
	return m, nil
}

func (b *externalBackend) parseApacheBody(m *externalSiteModel, body string) {
	for _, ln := range strings.Split(body, "\n") {
		t := strings.TrimSpace(ln)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if strings.HasPrefix(t, "<VirtualHost") {
			inner := strings.TrimSpace(strings.TrimPrefix(t, "<VirtualHost"))
			inner = strings.TrimSuffix(inner, ">")
			fields := strings.Fields(inner)
			if len(fields) > 0 {
				h := fields[0]
				if i := strings.LastIndex(h, ":"); i >= 0 && !strings.HasSuffix(h, "]") {
					m.Listen = h[i+1:]
				} else if h != "*" && h != "_" {
					m.Listen = h
				}
			}
			continue
		}
		fields := strings.Fields(t)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "ServerName":
			if len(m.ServerNames) == 0 {
				m.ServerNames = append(m.ServerNames, fields[1])
			}
		case "ServerAlias":
			m.ServerNames = append(m.ServerNames, fields[1:]...)
		case "DocumentRoot":
			m.Root = fields[1]
		case "ProxyPass":
			if len(fields) >= 3 && m.Upstream == "" {
				m.Upstream = fields[2]
			}
		case "SSLCertificateFile":
			m.Cert = fields[1]
		case "SSLCertificateKeyFile":
			m.Key = fields[1]
		}
	}
}

func (b *externalBackend) parseCaddyBody(m *externalSiteModel, body string) {
	for _, ln := range strings.Split(body, "\n") {
		t := strings.TrimSpace(ln)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if strings.HasSuffix(t, "{") && len(m.ServerNames) == 0 {
			head := strings.TrimSpace(strings.TrimSuffix(t, "{"))
			for _, part := range strings.Split(head, ",") {
				m.ServerNames = append(m.ServerNames, strings.Fields(part)...)
			}
			continue
		}
		fields := strings.Fields(t)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "root":
			if len(fields) >= 3 {
				m.Root = fields[2]
			}
		case "reverse_proxy":
			if len(fields) >= 2 && m.Upstream == "" {
				m.Upstream = fields[1]
			}
		case "tls":
			if len(fields) >= 3 {
				m.Cert, m.Key = fields[1], fields[2]
			} else if len(fields) == 2 {
				m.Cert = fields[1]
			}
		}
	}
}

func (b *externalBackend) entryFromModel(file string, m *externalSiteModel, content string) SiteEntry {
	locNode := &nginxx.Node{Kind: nginxx.KindBlock, Name: "location"}
	var locs []nginxx.LocationInfo
	if m.Upstream != "" {
		locNode.Children = append(locNode.Children,
			&nginxx.Node{Kind: nginxx.KindDirective, Name: "proxy_set_header", Args: []string{"Host", m.HostHeader}},
			&nginxx.Node{Kind: nginxx.KindDirective, Name: "proxy_pass", Args: []string{m.Upstream}},
		)
		if m.Websocket {
			locNode.Children = append(locNode.Children,
				&nginxx.Node{Kind: nginxx.KindDirective, Name: "proxy_set_header", Args: []string{"Upgrade", "$http_upgrade"}})
		}
		locs = append(locs, nginxx.LocationInfo{Path: "/", ProxyPass: m.Upstream, Node: locNode})
	}
	node := &nginxx.Node{Kind: nginxx.KindBlock, Name: "server"}
	listen := m.Listen
	if m.Cert != "" && !strings.Contains(listen, "ssl") {
		// 证书引用存在时按 SSL 块投影（不影响展示与证书匹配）。
	}
	blk := &nginxx.ServerBlock{
		Index: 0, Dormant: !m.Enabled, Node: node,
		ServerNames: append([]string(nil), m.ServerNames...),
		Listen:      []string{listen}, Root: m.Root,
		SSLCert: m.Cert, SSLCertKey: m.Key, Locations: locs,
	}
	tree := &nginxx.Tree{Source: content, Nodes: []*nginxx.Node{node}}
	return SiteEntry{
		SiteID: buildSiteID(file, 0), File: file, Dir: filepath.Dir(file), Index: 0,
		Block: blk, Tree: tree, WebServer: b.wsType,
	}
}

// ---- render ----

func (b *externalBackend) render(m *externalSiteModel) string {
	var sb strings.Builder
	marker := fmt.Sprintf(externalSiteMarkerFmt, m.Type, b.wsType, m.Listen)
	if !m.Enabled {
		marker += " enabled=0"
	}
	if m.Type == SiteTypeReverseProx {
		if !m.Websocket {
			marker += " ws=0"
		}
		if m.HostHeader != "" && m.HostHeader != defaultHostHeader {
			marker += " host=" + url.QueryEscape(m.HostHeader)
		}
	}
	sb.WriteString(marker + "\n\n")
	var body string
	if b.wsType == WebServerApache {
		body = renderApacheBody(m)
	} else {
		body = renderCaddyBody(m)
	}
	if m.Enabled {
		sb.WriteString(body)
		return sb.String()
	}
	for _, ln := range strings.SplitAfter(body, "\n") {
		if strings.TrimRight(ln, "\r\n") == "" {
			sb.WriteString(ln)
			continue
		}
		sb.WriteString("# " + strings.TrimRight(ln, "\r\n") + trailingNewlineOf(ln))
	}
	return sb.String()
}

func trailingNewlineOf(ln string) string {
	if strings.HasSuffix(ln, "\r\n") {
		return "\r\n"
	}
	if strings.HasSuffix(ln, "\n") {
		return "\n"
	}
	return ""
}

func renderApacheBody(m *externalSiteModel) string {
	var sb strings.Builder
	sb.WriteString("<VirtualHost *:" + m.Listen + ">\n")
	if len(m.ServerNames) > 0 {
		sb.WriteString("    ServerName " + m.ServerNames[0] + "\n")
		if len(m.ServerNames) > 1 {
			sb.WriteString("    ServerAlias " + strings.Join(m.ServerNames[1:], " ") + "\n")
		}
	}
	if m.Root != "" {
		sb.WriteString("    DocumentRoot " + m.Root + "\n")
	}
	if m.Upstream != "" {
		sb.WriteString("    ProxyPass / " + m.Upstream + "\n")
		sb.WriteString("    ProxyPassReverse / " + m.Upstream + "\n")
	}
	if m.Cert != "" {
		sb.WriteString("    SSLEngine on\n")
		sb.WriteString("    SSLCertificateFile " + m.Cert + "\n")
		key := m.Key
		if key == "" {
			key = certKeyPathOf(m.Cert)
		}
		sb.WriteString("    SSLCertificateKeyFile " + key + "\n")
	}
	sb.WriteString("</VirtualHost>\n")
	return sb.String()
}

func renderCaddyBody(m *externalSiteModel) string {
	var sb strings.Builder
	sb.WriteString(strings.Join(m.ServerNames, ", ") + " {\n")
	if m.Root != "" {
		sb.WriteString("    root * " + m.Root + "\n")
	}
	switch m.Type {
	case SiteTypeStatic:
		sb.WriteString("    file_server\n")
	case SiteTypeReverseProx:
		if m.Upstream != "" {
			sb.WriteString("    reverse_proxy " + m.Upstream + "\n")
		}
	}
	if m.Cert != "" {
		key := m.Key
		if key == "" {
			key = certKeyPathOf(m.Cert)
		}
		sb.WriteString("    tls " + m.Cert + " " + key + "\n")
	}
	sb.WriteString("}\n")
	return sb.String()
}

// ---- validate / restart / write ----

type externalValidateResult struct {
	ok         bool
	output     string
	channelErr error
}

func (b *externalBackend) validate(ctx context.Context) externalValidateResult {
	bin, err := b.resolveBin()
	if err != nil {
		return externalValidateResult{channelErr: err}
	}
	var args []string
	if b.wsType == WebServerCaddy {
		root := b.resolveRoot()
		args = []string{"validate", "--config", filepath.Join(root, "Caddyfile"), "--adapter", "caddyfile"}
	} else {
		base := strings.ToLower(filepath.Base(bin))
		if strings.Contains(base, "apache2ctl") || strings.Contains(base, "apachectl") {
			args = []string{"configtest"}
		} else {
			args = []string{"-t"}
		}
	}
	out, exit, rerr := b.reg.command(ctx, bin, args)
	if rerr != nil {
		return externalValidateResult{channelErr: rerr}
	}
	return externalValidateResult{ok: exit == 0, output: out}
}

func (b *externalBackend) unitName(root string) string {
	if b.wsType == WebServerCaddy {
		return "caddy.service"
	}
	if strings.Contains(strings.ToLower(root), "httpd") {
		return "httpd.service"
	}
	if bin, err := b.resolveBin(); err == nil && strings.Contains(strings.ToLower(filepath.Base(bin)), "httpd") {
		return "httpd.service"
	}
	return "apache2.service"
}

func (b *externalBackend) restart(ctx context.Context) (string, error) {
	sysdGw := b.reg.svc.sysd
	if sysdGw == nil {
		return "", fmt.Errorf("systemd gateway unavailable")
	}
	unit := b.unitName(b.resolveRoot())
	jr, err := sysdGw.RestartUnit(ctx, unit)
	if err != nil || !jr.Succeeded {
		reason := ""
		if err != nil {
			reason = err.Error()
		} else if jr.Reason != "" {
			reason = jr.Reason
		}
		return reason, fmt.Errorf("restart %s failed: %s", unit, reason)
	}
	return "", nil
}

func writeFileAtomicOS(file string, content []byte, mode os.FileMode) error {
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".dougong-ws-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(content); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		return err
	}
	if err := os.Rename(tmpName, file); err != nil {
		return err
	}
	committed = true
	return nil
}

func copyFileOS(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func (b *externalBackend) backupFile(file string) (string, error) {
	bucket := filepath.Join(b.reg.svc.backupRoot, b.wsType, filepath.Base(file))
	if err := os.MkdirAll(bucket, 0o755); err != nil {
		return "", err
	}
	bak := filepath.Join(bucket, strconv.FormatInt(b.reg.svc.clock().UnixNano(), 10)+b.ext)
	if err := copyFileOS(file, bak); err != nil {
		return "", err
	}
	return bak, nil
}

// applyWrite 写入 + 校验 + 重启（失败自动恢复写前内容）。
// 返回 reloadErr（配置已生效但重启失败，SITE_004）；err 为写入前/校验失败。
func (b *externalBackend) applyWrite(ctx context.Context, file string, model *externalSiteModel, existed bool) (reloadErr, err error) {
	orig := ""
	if existed {
		raw, rerr := os.ReadFile(file)
		if rerr != nil {
			return nil, fmt.Errorf("site-mgmt: read external site %s: %w", file, rerr)
		}
		orig = string(raw)
		if _, berr := b.backupFile(file); berr != nil {
			return nil, errcode.ErrSiteBackupFailed.WithData(ReasonData{Reason: berr.Error()})
		}
	}
	content := b.render(model)
	if werr := writeFileAtomicOS(file, []byte(content), 0o644); werr != nil {
		return nil, fmt.Errorf("site-mgmt: write external site %s: %w", file, werr)
	}
	vres := b.validate(ctx)
	if vres.channelErr != nil {
		b.rollbackWrite(file, orig, existed)
		return nil, errcode.ErrWebServerUnavailable.WithData(map[string]any{
			"backend": b.wsType, "reason": "binary_missing"})
	}
	if !vres.ok {
		b.rollbackWrite(file, orig, existed)
		return nil, errcode.ErrNginxTestFailed.WithData(SiteErrorData{Errors: splitOutputLines(vres.output)})
	}
	if out, rerr := b.restart(ctx); rerr != nil {
		return errcode.ErrReloadFailed.WithData(SiteErrorData{Output: out}), nil
	}
	return nil, nil
}

func (b *externalBackend) rollbackWrite(file, orig string, existed bool) {
	if existed {
		if err := writeFileAtomicOS(file, []byte(orig), 0o644); err != nil {
			slog.Error("site-mgmt: external write rollback failed", "file", file, "err", err)
		}
		return
	}
	if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
		slog.Error("site-mgmt: external new file rollback failed", "file", file, "err", err)
	}
}

func splitOutputLines(out string) []string {
	out = strings.TrimRight(out, "\r\n")
	if out == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
}

// ---- 外部后端操作 ----

func (b *externalBackend) createSite(ctx context.Context, req CreateSiteRequest, listen string) (string, string, error, error) {
	root := b.resolveRoot()
	_, frag := b.fragmentDir(root)
	primary := req.ServerNames[0]
	file := filepath.Join(frag, NewSiteFilePrefix+normalizeDomain(primary)+b.ext)
	if _, err := os.Stat(file); err == nil {
		id := buildSiteID(file, 0)
		return "", "", nil, errcode.ErrSiteExists.WithData(ExistingSiteData{
			ExistingSiteID: &id, WebServer: b.wsType})
	}
	ws := true
	if req.Websocket != nil {
		ws = *req.Websocket
	}
	host := req.HostHeader
	if host == "" {
		host = defaultHostHeader
	}
	m := &externalSiteModel{
		WebServer: b.wsType, Type: req.Type, Listen: listen, Enabled: true,
		ServerNames: append([]string(nil), req.ServerNames...),
		Root:        req.Root, Upstream: req.Upstream, HostHeader: host, Websocket: ws,
	}
	reloadErr, err := b.applyWrite(ctx, file, m, false)
	if err != nil {
		return "", "", nil, err
	}
	return file, frag, reloadErr, nil
}

func (b *externalBackend) loadModel(file string) (*externalSiteModel, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("site-mgmt: read external site %s: %w", file, err)
	}
	return b.parseSite(string(raw))
}

func (b *externalBackend) toggleSite(ctx context.Context, e *SiteEntry, enable bool) error {
	m, err := b.loadModel(e.File)
	if err != nil {
		return err
	}
	if m.Enabled == enable {
		return nil // 幂等
	}
	m.Enabled = enable
	reloadErr, err := b.applyWrite(ctx, e.File, m, true)
	if err != nil {
		return err
	}
	return reloadErr
}

func (b *externalBackend) updateProxy(ctx context.Context, e *SiteEntry, p ProxyDTO) error {
	m, err := b.loadModel(e.File)
	if err != nil {
		return err
	}
	if m.Type != SiteTypeReverseProx || m.Upstream == "" {
		return errcode.ErrSiteNotFound.WithData(ReasonData{
			Reason: i18n.T(ctx, "站点没有反向代理配置（proxy）", "Site has no reverse proxy configuration (proxy)")})
	}
	m.Upstream = p.Upstream
	m.HostHeader = p.HostHeader
	m.Websocket = p.Websocket
	reloadErr, err := b.applyWrite(ctx, e.File, m, true)
	if err != nil {
		return err
	}
	return reloadErr
}

func (b *externalBackend) deployCert(ctx context.Context, e *SiteEntry, certPath, keyPath string) (reloadErr, err error) {
	m, lerr := b.loadModel(e.File)
	if lerr != nil {
		return nil, lerr
	}
	m.Cert = certPath
	m.Key = keyPath
	return b.applyWrite(ctx, e.File, m, true)
}

func (b *externalBackend) undeployCert(ctx context.Context, e *SiteEntry, prevCert, prevKey string) (reloadErr, err error) {
	m, lerr := b.loadModel(e.File)
	if lerr != nil {
		return nil, lerr
	}
	m.Cert = prevCert
	m.Key = prevKey
	return b.applyWrite(ctx, e.File, m, true)
}

// deleteSite 删除站点文件（备份 → 删除 → 校验失败恢复 → 重启）。
// 返回 backupFile、restart 输出、reloaded、reloadErr（配置已删但重启失败，SITE_004）、err。
func (b *externalBackend) deleteSite(ctx context.Context, e *SiteEntry) (string, string, bool, error, error) {
	raw, err := os.ReadFile(e.File)
	if err != nil {
		return "", "", false, nil, fmt.Errorf("site-mgmt: read external site %s: %w", e.File, err)
	}
	orig := string(raw)
	bak, berr := b.backupFile(e.File)
	if berr != nil {
		return "", "", false, nil, errcode.ErrSiteBackupFailed.WithData(ReasonData{Reason: berr.Error()})
	}
	if rerr := os.Remove(e.File); rerr != nil && !os.IsNotExist(rerr) {
		return bak, "", false, nil, fmt.Errorf("site-mgmt: remove external site %s: %w", e.File, rerr)
	}
	vres := b.validate(ctx)
	if vres.channelErr != nil {
		_ = writeFileAtomicOS(e.File, []byte(orig), 0o644)
		return bak, "", false, nil, errcode.ErrWebServerUnavailable.WithData(map[string]any{
			"backend": b.wsType, "reason": "binary_missing"})
	}
	if !vres.ok {
		_ = writeFileAtomicOS(e.File, []byte(orig), 0o644)
		return bak, "", false, nil, errcode.ErrNginxTestFailed.WithData(SiteErrorData{Errors: splitOutputLines(vres.output)})
	}
	out, rerr := b.restart(ctx)
	if rerr != nil {
		return bak, out, false, errcode.ErrReloadFailed.WithData(SiteErrorData{Output: out}), nil
	}
	return bak, "", true, nil, nil
}
