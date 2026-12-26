package sitemgmt

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/phpfpm"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// SiteCreateService（§4.2.1）：三模板建站（FR-14~16）+ D-15 防重 + D-03 落点。
// 模板内置默认值：php_fpm 含 FastCGI 参数模板（⚠️A14，不依赖发行版 snippet）；
// reverse_proxy 含 Host 头与 WS 透传默认值（A-SM 模板口径）。

// CreateSite POST /sites/site/create：校验链（type/域名/端口/根目录/上游/
// pool 实况 → D-15 防重）→ 模板生成 → 写入 D-03 落点文件（dougong-{主域名}.
// conf）→ WritePipeline + reload → 审计 site_created。
func (s *Service) CreateSite(ctx context.Context, actor *authsvc.Identity, req CreateSiteRequest) (*CreateSiteData, error) {
	switch req.Type {
	case SiteTypeStatic, SiteTypePHPFPM, SiteTypeReverseProx:
	default:
		return nil, fieldError("type", "type 须为 static|php_fpm|reverse_proxy",
			"type must be static|php_fpm|reverse_proxy")
	}
	ws := req.WebServer
	if ws == "" {
		ws = WebServerNginx
	}
	if ws != WebServerNginx && ws != WebServerApache && ws != WebServerCaddy {
		return nil, fieldError("webServer", "webServer 须为 nginx|apache|caddy",
			"webServer must be nginx|apache|caddy")
	}
	if e := validateDomainList(req.ServerNames); e != nil {
		return nil, e
	}
	if e := validateListenDecl(req.Listen); e != nil {
		return nil, e
	}
	if ws == WebServerNginx {
		if err := s.requireNginx(); err != nil { // I-12/D-15：nginx 未检出空态前置
			return nil, err
		}
	} else {
		// v3.6 D-35：所选后端可用性（SITE_030）与能力矩阵（SITE_029）。
		adapter := s.webServers.byType(ws)
		status := adapter.probe(ctx)
		if !status.Available {
			reason := "other"
			if status.Reason != nil {
				reason = *status.Reason
			}
			return nil, errcode.ErrWebServerUnavailable.WithData(map[string]any{
				"backend": ws, "reason": reason})
		}
		if req.Type == SiteTypePHPFPM {
			return nil, s.capabilityUnsupported(ws, "php_fpm")
		}
	}
	primary := req.ServerNames[0]
	switch req.Type {
	case SiteTypeStatic:
		if req.Root == "" {
			return nil, fieldError("root", "type=static 时 root 必填", "root is required when type=static")
		}
	case SiteTypePHPFPM:
		// root 为可选项（契约 §4.2.4：root?(type=static 必填)——Gate 2 F-1
		// 修复：php_fpm 不强制 root，空则模板省略 root 指令）。
		if req.PoolName == "" {
			return nil, fieldError("poolName", "type=php_fpm 时 poolName 必填",
				"poolName is required when type=php_fpm")
		}
	case SiteTypeReverseProx:
		if e := validateUpstream(req.Upstream); e != nil {
			return nil, e
		}
	}
	var poolSocket string
	if req.Type == SiteTypePHPFPM {
		// v3.5 D-29 ④：poolName 按 (phpVersion? 或唯一确定版本, poolName) 寻址；
		// 跨多版本同名且未指定 → AUTH_012 field=phpVersion；fastcgi_pass 绑定
		// 目标 pool 的 listen 实况值（D-14）。
		pool, err := s.requirePoolVersioned(ctx, req.PoolName, req.PHPVersion)
		if err != nil {
			return nil, err
		}
		poolSocket = pool // fastcgi_pass 绑定 socket 实况（D-14）
	}
	if req.Root != "" && !s.gw.Exists(req.Root) {
		return nil, fieldError("root", "根目录不存在", "Root directory does not exist")
	}
	// D-15 防重：同「主域名+监听端口」server 块已存在（扫描实况；v0.7 以
	// 全量为准——命中已移出管理的站点时 existingSiteId=null、unmanaged=true，
	// 移出不会使重复建站可行，D-26/v3.1；v3.6 跨全部在管后端统一判定）。
	scan, err := s.scanSites(ctx)
	if err != nil {
		return nil, err
	}
	if existing := findDuplicateSite(scan, primary, listenPort(req.Listen)); existing != "" {
		e := scan.Find(existing)
		unmanaged := false
		hitWS := ws
		if e != nil {
			hitWS = webServerOf(e)
			managed, merr := s.managedView(ctx, scan)
			unmanaged = merr == nil && !containsEntry(managed, existing)
		}
		payload := ExistingSiteData{Unmanaged: unmanaged, WebServer: hitWS}
		if !unmanaged {
			id := existing
			payload.ExistingSiteID = &id
		}
		return nil, errcode.ErrSiteExists.WithData(payload)
	}
	if ws != WebServerNginx {
		// v3.6 D-35：Apache/Caddy 面板片段创建（模板 → 校验 → 重启）。
		adapter := s.webServers.byType(ws)
		file, dir, reloadErr, cerr := adapter.createSite(ctx, req, listenPort(req.Listen))
		if cerr != nil {
			return nil, cerr
		}
		data := &CreateSiteData{
			SiteID: buildSiteID(file, 0), Type: req.Type,
			ServerNames: req.ServerNames, Listen: req.Listen,
			SourceFile: file, SourceDir: dir, WebServer: ws,
		}
		if reloadErr != nil {
			return data, reloadErr
		}
		s.auditAction(ctx, actor, AuditActionSiteCreated, ObjectTypeSite, data.SiteID,
			map[string]any{"type": req.Type, "sourceDir": dir, "webServer": ws}, true)
		return data, nil
	}
	// v0.7 D-22 落点：写入目录由配置加载结论择定（被 nginx 加载且可写；多
	// 可用沿既有优先级取首个——既有择一结果不回退；结论 ok 且无候选 →
	// SITE_020；partial/unknown 回退 FirstWritableDir 并随响应如实标注）。
	dir, _, err := s.ManagedWriteDir(ctx) // fallback 标记随 list coverage 呈现
	if err != nil {
		if isNoWritableLoadedDir(err) {
			return nil, err // SITE_020 原样上浮（data.mainConf/dirs）
		}
		return nil, errcode.ErrNginxUnavailable.WithData(ReasonData{Reason: err.Error()})
	}
	file := filepath.Join(dir, NewSiteFilePrefix+normalizeDomain(primary)+".conf")
	content := renderTemplate(req, poolSocket)
	if err := s.applyPipeline(ctx, file, content, true); err != nil {
		return nil, err
	}
	if rerr := s.reloadAfterWrite(ctx); rerr != nil {
		return &CreateSiteData{
			SiteID: buildSiteID(file, 0), Type: req.Type,
			ServerNames: req.ServerNames, Listen: req.Listen,
			SourceFile: file, SourceDir: dir, WebServer: WebServerNginx,
		}, rerr
	}
	s.auditAction(ctx, actor, AuditActionSiteCreated, ObjectTypeSite, buildSiteID(file, 0),
		map[string]any{"type": req.Type, "sourceDir": dir}, true)
	return &CreateSiteData{
		SiteID: buildSiteID(file, 0), Type: req.Type,
		ServerNames: req.ServerNames, Listen: req.Listen,
		SourceFile: file, SourceDir: dir, WebServer: WebServerNginx,
	}, nil
}

// containsEntry 在管视图内 siteId 存在判定（D-15 unmanaged 标记推导）。
func containsEntry(entries []SiteEntry, siteID string) bool {
	for i := range entries {
		if entries[i].SiteID == siteID {
			return true
		}
	}
	return false
}

// requirePoolVersioned pool 实况存在性 / 版本解析（SITE_009，D-14；v3.5 按
// (phpVersion?, poolName) 寻址）：命中返回 pool listen 值（供 fastcgi_pass
// 模板绑定）。
func (s *Service) requirePoolVersioned(ctx context.Context, name, phpVersion string) (string, error) {
	name = strings.TrimSpace(name)
	phpVersion = strings.TrimSpace(phpVersion)
	if phpVersion != "" {
		if !phpVersionFmtPattern.MatchString(phpVersion) {
			return "", phpVersionFieldError("phpVersion", "phpVersion 格式不合法（形如 8.2）",
				"Invalid phpVersion format (for example 8.2)")
		}
		if ec := s.requirePHPVersionInstalled(ctx, phpVersion); ec != nil {
			return "", ec
		}
	}
	pools, err := s.phpfpm.ListPoolsByVersion(ctx)
	if err != nil {
		return "", fmt.Errorf("site-mgmt: list php pools: %w", err)
	}
	var matches []phpfpm.PoolDetail
	versions := map[string]bool{}
	for _, p := range pools {
		if p.Name != name {
			continue
		}
		if phpVersion != "" && p.PhpVersion != "" && p.PhpVersion != phpVersion {
			continue
		}
		matches = append(matches, p)
		versions[p.PhpVersion] = true
	}
	if len(matches) == 0 {
		return "", errcode.ErrPoolNotFound.WithData(map[string]any{
			"phpVersion": phpVersion, "pool": name})
	}
	if phpVersion == "" && len(versions) > 1 {
		return "", phpVersionFieldError("phpVersion",
			"pool 名在多个 PHP 版本中存在，请指定 phpVersion",
			"This pool name exists in multiple PHP versions; specify phpVersion")
	}
	return matches[0].Socket, nil
}

// listenPort 提取监听声明的端口部分（防重签名；形态已校验）。
func listenPort(decl string) string {
	head := strings.Fields(decl)[0]
	if i := strings.LastIndex(head, ":"); i >= 0 && !strings.HasSuffix(head, "]") {
		return head[i+1:]
	}
	return head
}

// findDuplicateSite D-15：扫描实况中同主域名+端口的 server 块（enabled 或
// disabled 均算存在——停用≠删除，OUT-6）。
func findDuplicateSite(scan *ScanResult, primary, port string) string {
	for i := range scan.Entries {
		e := &scan.Entries[i]
		if len(e.Block.ServerNames) == 0 || e.Block.Listen == nil {
			continue
		}
		if !strings.EqualFold(e.Block.ServerNames[0], primary) {
			continue
		}
		for _, l := range e.Block.Listen {
			if listenPort(l) == port {
				return e.SiteID
			}
		}
	}
	return ""
}

// renderTemplate 按类型生成 server 块文本（三模板，FR-14~16；poolSocket 为
// php_fpm pool 的 listen 实况值）。v0.7（D-24/I-17）：首两行固定为面板标记
// `# dougong: site type=<模板>` + 一个空行——标记行后必留空行，nginxx 停用
// 块识别按连续注释行分组剥离判定，标记行若与被注释的 server 块相邻会被并
// 入同一注释组导致停用块无法识别（解析器已同步加固：遇标记行断组）。
func renderTemplate(req CreateSiteRequest, poolSocket string) string {
	var sb strings.Builder
	sb.WriteString(SiteMarkerPrefix + " type=" + req.Type + "\n\n")
	sb.WriteString("server {\n")
	sb.WriteString("    listen " + req.Listen + ";\n")
	sb.WriteString("    server_name " + strings.Join(req.ServerNames, " ") + ";\n")
	switch req.Type {
	case SiteTypeStatic:
		sb.WriteString("    root " + req.Root + ";\n")
		sb.WriteString("    index index.html index.htm;\n")
	case SiteTypePHPFPM:
		if req.Root != "" { // root 可选（Gate 2 F-1）：空则省略指令（继承上层或默认值）
			sb.WriteString("    root " + req.Root + ";\n")
		}
		sb.WriteString("    index index.php index.html;\n\n")
		sb.WriteString("    location / {\n")
		sb.WriteString("        try_files $uri $uri/ /index.php?$query_string;\n")
		sb.WriteString("    }\n\n")
		sb.WriteString("    location ~ \\.php$ {\n")
		sb.WriteString("        fastcgi_pass " + poolSocket + ";\n")
		// ⚠️A14：FastCGI 参数模板内置，不依赖发行版 snippet。
		sb.WriteString("        fastcgi_index index.php;\n")
		sb.WriteString("        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;\n")
		sb.WriteString("        include fastcgi_params;\n")
		sb.WriteString("    }\n")
	case SiteTypeReverseProx:
		sb.WriteString("\n")
		sb.WriteString("    location / {\n")
		sb.WriteString("        proxy_pass " + req.Upstream + ";\n")
		host := req.HostHeader
		if host == "" {
			host = defaultHostHeader
		}
		sb.WriteString("        proxy_set_header Host " + host + ";\n")
		sb.WriteString("        proxy_set_header X-Real-IP $remote_addr;\n")
		sb.WriteString("        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;\n")
		if req.Websocket == nil || *req.Websocket { // WS 透传默认值（模板内置）
			sb.WriteString("        proxy_set_header Upgrade $http_upgrade;\n")
			sb.WriteString("        proxy_set_header Connection \"upgrade\";\n")
		}
		sb.WriteString("    }\n")
	}
	sb.WriteString("}\n")
	return sb.String()
}
