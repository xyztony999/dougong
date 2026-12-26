package migration

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// scanner.go 是迁移源只读扫描（S-92-01~05；api-migration.md §4.2.1 扫描口径）：
// 宝塔环境识别与面板元数据只读解析、网站与证书、数据库、计划任务与防火墙、
// 环境与容器。全部只读：不写宝塔文件、不改系统配置、不启停服务（I-13/I-14）；
// 所有扫描均基于注入的 FileOps 与只读数据源，测试可在临时目录构造宝塔布局。

// scanResult 是一次完整扫描的投影结果（不落库）。
type scanResult struct {
	SourceState string
	Source      PreviewSource
	Items       []MigrationItem
	Facts       FactsSnapshot
	FactsOK     bool
	Backend     string
}

// scanContext 是各子扫描器共享的只读上下文。
type scanContext struct {
	btRoot      string
	panelDir    string
	meta        storemig.PanelMeta
	facts       FactsSnapshot
	factsOK     bool
	backend     string
	renewal     *string
	crontabText string
	crontabErr  error
}

// scanSource 执行四类只读扫描 + 面板元数据读取 + 可行性判定（实时投影，不落库）。
// 仅 btRoot 读取权限类致命失败返回错误（→ MIG_024）；单类扫描失败降级为 manual。
func (s *Service) scanSource(ctx context.Context) (*scanResult, error) {
	btRoot := s.btRootDir()
	panelDir := cleanJoin(btRoot, "panel")
	facts, factsOK := s.loadFacts(ctx)
	res := &scanResult{Items: []MigrationItem{}, Facts: facts, FactsOK: factsOK, Backend: FirewallNone}

	info, err := s.fs.Stat(btRoot)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			res.SourceState = SourceStateAbsent
			res.Source = PreviewSource{
				PanelPath:    panelDir,
				PanelVersion: nil,
				PanelRunning: nil,
				MetadataRead: false,
				MetadataNote: strPtr("未发现宝塔目录 " + btRoot + "，无可迁移项"),
			}
			return res, nil
		}
		return nil, fmt.Errorf("读取宝塔目录 %s 失败: %w", btRoot, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("宝塔路径 %s 不是目录", btRoot)
	}
	if _, rerr := s.fs.ReadDir(btRoot); rerr != nil {
		return nil, fmt.Errorf("读取宝塔目录 %s 失败: %w", btRoot, rerr)
	}

	// 面板在场与元数据只读解析（⚠️A17）。
	panelExists := dirExistsInFS(s.fs, panelDir) || s.btUnitPresent(ctx)
	var meta storemig.PanelMeta
	var metadataRead bool
	var metadataNote string
	if dirExistsInFS(s.fs, panelDir) {
		meta, metadataRead, metadataNote = storemig.ReadPanelMeta(ctx, panelDir)
	} else {
		metadataNote = "面板目录不存在，按磁盘实况扫描"
	}

	panelRunning := s.unitRunning(ctx, btServiceUnit)
	panelVersion := strPtrOrNil(strings.TrimSpace(meta.Version))

	// 存在形态三态（present / uninstalled / absent）。
	switch {
	case panelExists:
		res.SourceState = SourceStatePresent
	case s.hasLeftoverLayout(btRoot):
		res.SourceState = SourceStateUninstalled
	default:
		res.SourceState = SourceStateAbsent
	}
	res.Source = PreviewSource{
		PanelPath:    panelDir,
		PanelVersion: panelVersion,
		PanelRunning: panelRunning,
		MetadataRead: metadataRead,
		MetadataNote: strPtrOrNil(metadataNote),
	}
	if res.SourceState == SourceStateAbsent {
		return res, nil
	}

	// root crontab 只读读取（一次读取多用途：续期脚本识别 + 计划任务扫描）。
	sc := &scanContext{btRoot: btRoot, panelDir: panelDir, meta: meta, facts: facts, factsOK: factsOK}
	if s.crontab != nil {
		sc.crontabText, sc.crontabErr = s.crontab.Read(ctx)
	}
	sc.renewal = findRenewalScript(meta.Crons, sc.crontabText)
	if s.firewall != nil {
		if b, berr := s.firewall.Backend(ctx); berr == nil {
			sc.backend = normalizeFirewallBackend(b)
		}
	}
	res.Backend = sc.backend

	items := make([]MigrationItem, 0)
	items = append(items, s.scanSitesCerts(ctx, sc)...)
	items = append(items, s.scanDatabases(ctx, sc)...)
	items = append(items, s.scanCronFirewall(ctx, sc)...)
	items = append(items, s.scanEnvsContainers(ctx, sc)...)

	items = s.evaluateItems(ctx, items, sc)
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].SuggestedOrder != items[j].SuggestedOrder {
			return items[i].SuggestedOrder < items[j].SuggestedOrder
		}
		return items[i].ItemID < items[j].ItemID
	})
	res.Items = items
	return res, nil
}

// loadFacts 加载提供方既有登记/纳管实况（读取失败 ok=false → 判定保守 manual）。
func (s *Service) loadFacts(ctx context.Context) (FactsSnapshot, bool) {
	if s.facts == nil {
		return FactsSnapshot{Envs: map[string]EnvFact{}}, true
	}
	snap, err := s.facts.Load(ctx)
	if err != nil {
		return FactsSnapshot{Envs: map[string]EnvFact{}}, false
	}
	if snap.Envs == nil {
		snap.Envs = map[string]EnvFact{}
	}
	return snap, true
}

// btUnitPresent 尝试经 systemd 探测宝塔面板服务是否存在（sysd 未装配返回 false）。
func (s *Service) btUnitPresent(ctx context.Context) bool {
	if s.sysd == nil {
		return false
	}
	detail, err := s.sysd.GetUnit(ctx, btServiceUnit)
	if err != nil {
		return false
	}
	return detail.LoadState != "" && detail.LoadState != "not-found"
}

// unitRunning 探测 systemd 单元运行态（无单元/通道不可用返回 nil，不虚构）。
func (s *Service) unitRunning(ctx context.Context, unit string) *bool {
	if s.sysd == nil || unit == "" {
		return nil
	}
	detail, err := s.sysd.GetUnit(ctx, unit)
	if err != nil || detail.LoadState == "not-found" {
		return nil
	}
	active := detail.ActiveState == "active"
	return &active
}

// hasLeftoverLayout 判断 /www/server 是否残留宝塔服务/站点布局（uninstalled 态）。
func (s *Service) hasLeftoverLayout(btRoot string) bool {
	for _, name := range []string{"nginx", "mysql", "redis", "php", "mongodb", "nodejs", "data", filepath.Join("panel", "vhost")} {
		if pathExists(s.fs, cleanJoin(btRoot, name)) {
			return true
		}
	}
	return false
}

func normalizeFirewallBackend(b string) string {
	switch strings.ToLower(strings.TrimSpace(b)) {
	case FirewallUFW:
		return FirewallUFW
	case FirewallFirewalld:
		return FirewallFirewalld
	}
	return FirewallNone
}

// findRenewalScript 从面板计划任务与 root crontab 命令中识别宝塔自动续期脚本路径
// （命中即返回首个路径；不迁移、不执行，仅用于标记需人工）。
func findRenewalScript(crons []storemig.PanelCron, crontab string) *string {
	for _, c := range crons {
		if p := extractRenewalScriptPath(c.Command); p != nil {
			return p
		}
	}
	for _, e := range parseCrontabEntries(crontab) {
		if p := extractRenewalScriptPath(e.Command); p != nil {
			return p
		}
	}
	return nil
}

// ---- 网站与证书扫描（S-92-02） ----

func (s *Service) scanSitesCerts(ctx context.Context, sc *scanContext) []MigrationItem {
	_ = ctx
	btRoot := sc.btRoot
	mainConf := cleanJoin(btRoot, "nginx", "conf", "nginx.conf")
	vhostDir := cleanJoin(btRoot, "panel", "vhost", "nginx")
	if !pathExists(s.fs, mainConf) && !dirExistsInFS(s.fs, vhostDir) {
		return nil
	}
	files := parseNginxFiles(s.fs, mainConf, vhostDir)
	items := make([]MigrationItem, 0)
	type certAgg struct {
		domains      []string
		referencedBy []string
		keyPath      string
	}
	certOrder := make([]string, 0)
	certs := map[string]*certAgg{}
	for _, f := range files {
		if f.ReadErr != nil {
			items = append(items, s.nginxBrokenItem(f.Path, "nginx 配置文件不可读，请检查文件权限", "以 root 身份确认配置文件可读后重新扫描"))
			continue
		}
		if !f.ParseOK {
			items = append(items, s.nginxBrokenItem(f.Path, "nginx 配置语法无法解析，需人工检查后迁移", "人工检查该配置文件的 server 块语法与大括号配对"))
			continue
		}
		for _, b := range f.Blocks {
			itemID := fmt.Sprintf("site_cert:site:%s#%d", b.ConfigFile, b.Index)
			name := ""
			if len(b.Domains) > 0 {
				name = b.Domains[0]
			} else if b.RootPath != "" {
				name = filepath.Base(b.RootPath)
			} else {
				name = fmt.Sprintf("站点 %s#%d", filepath.Base(b.ConfigFile), b.Index)
			}
			var certPath, certExpires *string
			if b.CertPath != "" {
				cp := b.CertPath
				certPath = &cp
				na, _ := parseCertInfo(s.fs, b.CertPath)
				certExpires = na
				agg, ok := certs[b.CertPath]
				if !ok {
					agg = &certAgg{}
					certs[b.CertPath] = agg
					certOrder = append(certOrder, b.CertPath)
				}
				for _, d := range b.Domains {
					agg.domains = appendUnique(agg.domains, d)
				}
				agg.referencedBy = appendUnique(agg.referencedBy, name)
				if b.KeyPath != "" && agg.keyPath == "" {
					agg.keyPath = b.KeyPath
				}
			}
			sourcePath := b.ConfigFile
			domains := nonNilStrings(b.Domains)
			listen := nonNilStrings(b.Listen)
			upstreams := nonNilStrings(b.ProxyUpstreams)
			summary := "宝塔 nginx 站点"
			if len(domains) > 0 {
				summary = "宝塔 nginx 站点：" + strings.Join(domains, ", ")
			}
			detail := &SiteDetail{
				ConfigFile:        b.ConfigFile,
				Domains:           domains,
				Listen:            listen,
				RootPath:          strPtrOrNil(b.RootPath),
				ProxyUpstreams:    upstreams,
				CertPath:          certPath,
				CertExpiresAt:     certExpires,
				RenewalScriptPath: sc.renewal,
			}
			items = append(items, MigrationItem{
				ItemID:      itemID,
				Category:    CategorySiteCert,
				Kind:        "site",
				Name:        name,
				SourcePath:  &sourcePath,
				Version:     nil,
				Summary:     summary,
				Feasibility: FeasibilityMigratable,
				Detail:      detail,
			})
		}
	}
	for _, cp := range certOrder {
		agg := certs[cp]
		issuer, notAfter := parseCertInfo(s.fs, cp)
		keyPresent := agg.keyPath != "" && fileExistsInFS(s.fs, agg.keyPath)
		domains := nonNilStrings(agg.domains)
		refBy := nonNilStrings(agg.referencedBy)
		name := filepath.Base(cp)
		if len(domains) > 0 {
			name = domains[0]
			if len(domains) > 1 {
				name = domains[0] + " 等"
			}
		}
		summary := "宝塔 SSL 证书（" + certRenewalSource(cp) + "）"
		if len(domains) > 0 {
			summary = "SSL 证书：" + strings.Join(domains, ", ")
		}
		detail := &CertDetail{
			Domains:           domains,
			CertPath:          cp,
			KeyPathPresent:    keyPresent,
			Issuer:            issuer,
			NotAfter:          notAfter,
			Source:            certRenewalSource(cp),
			ReferencedBy:      refBy,
			RenewalScriptPath: sc.renewal,
		}
		sourcePath := cp
		items = append(items, MigrationItem{
			ItemID:      "site_cert:cert:" + cp,
			Category:    CategorySiteCert,
			Kind:        "cert",
			Name:        name,
			SourcePath:  &sourcePath,
			Version:     nil,
			Summary:     summary,
			Feasibility: FeasibilityMigratable,
			Detail:      detail,
		})
	}
	return items
}

func (s *Service) nginxBrokenItem(path, reason, guidance string) MigrationItem {
	sourcePath := path
	item := MigrationItem{
		ItemID:      fmt.Sprintf("site_cert:site:%s#0", path),
		Category:    CategorySiteCert,
		Kind:        "site",
		Name:        "nginx 配置 " + filepath.Base(path),
		SourcePath:  &sourcePath,
		Summary:     "nginx 配置解析异常",
		Feasibility: FeasibilityManual,
		Detail: &SiteDetail{
			ConfigFile:     path,
			Domains:        []string{},
			Listen:         []string{},
			ProxyUpstreams: []string{},
			RootPath:       nil,
			CertPath:       nil,
			CertExpiresAt:  nil,
		},
	}
	item.forceManual = true
	item.forceReason = reason
	item.forceGuidance = guidance
	return item
}

// ---- 数据库扫描（S-92-03） ----

func (s *Service) scanDatabases(ctx context.Context, sc *scanContext) []MigrationItem {
	btRoot := sc.btRoot
	items := make([]MigrationItem, 0)

	// MySQL / MariaDB
	mysqlDir := cleanJoin(btRoot, "mysql")
	if dirExistsInFS(s.fs, mysqlDir) {
		engine := DBEngineMySQL
		if fileExistsInFS(s.fs, cleanJoin(mysqlDir, "bin", "mariadbd")) || fileExistsInFS(s.fs, cleanJoin(mysqlDir, "bin", "mariadb")) {
			engine = DBEngineMariaDB
		}
		confPath := ""
		kv := map[string]string{}
		for _, p := range []string{cleanJoin(mysqlDir, "my.cnf"), cleanJoin(mysqlDir, "etc", "my.cnf")} {
			if fileExistsInFS(s.fs, p) {
				confPath = p
				kv = parseKeyValueConf(s.fs, p)
				break
			}
		}
		if strings.Contains(strings.ToLower(kv["#mariadb"]), "mariadb") {
			engine = DBEngineMariaDB
		}
		port := 3306
		if v, ok := atoiKey(kv["port"]); ok {
			port = v
		}
		host := "127.0.0.1"
		if v := kv["bind-address"]; v != "" {
			host = v
		}
		socket := kv["socket"]
		if socket == "" {
			socket = "/tmp/mysql.sock"
		}
		connMode := ConnModeTCP
		_, skipNet := kv["skip-networking"]
		if skipNet {
			connMode = ConnModeSocket
		}
		var hostPtr *string
		var portPtr *int
		var sockPtr *string
		if connMode == ConnModeTCP {
			hostPtr = &host
			portPtr = &port
		} else {
			sockPtr = &socket
		}
		dataDir := kv["datadir"]
		if dataDir == "" && dirExistsInFS(s.fs, cleanJoin(btRoot, "data")) {
			dataDir = cleanJoin(btRoot, "data")
		}
		version := readVersionFile(s.fs, mysqlDir)
		name := "MySQL " + host + ":" + strconv.Itoa(port)
		canonical := fmt.Sprintf("%s:%s:%d", engine, host, port)
		if connMode == ConnModeSocket {
			name = map[bool]string{true: "MariaDB", false: "MySQL"}[engine == DBEngineMariaDB] + " unix:" + socket
			canonical = fmt.Sprintf("%s:unix:%s", engine, socket)
		} else if engine == DBEngineMariaDB {
			name = "MariaDB " + host + ":" + strconv.Itoa(port)
		}
		cred := s.probeCredential(ctx, engine, host, port, socket)
		detail := &DBInstanceDetail{
			Engine:          engine,
			ConnMode:        connMode,
			Host:            hostPtr,
			Port:            portPtr,
			SocketPath:      sockPtr,
			DataDir:         strPtrOrNil(dataDir),
			ServiceUnit:     strPtr("mysqld"),
			Databases:       []string{},
			Users:           []string{},
			CredentialReady: cred,
		}
		items = append(items, dbItem(canonical, name, detail, version, confPath, mysqlDir))
	}

	// Redis
	redisDir := cleanJoin(btRoot, "redis")
	if dirExistsInFS(s.fs, redisDir) {
		confPath := ""
		kv := map[string]string{}
		for _, p := range []string{cleanJoin(redisDir, "redis.conf"), cleanJoin(redisDir, "etc", "redis.conf")} {
			if fileExistsInFS(s.fs, p) {
				confPath = p
				kv = parseKeyValueConf(s.fs, p)
				break
			}
		}
		port := 6379
		if v, ok := atoiKey(kv["port"]); ok {
			port = v
		}
		host := "127.0.0.1"
		if v := kv["bind"]; v != "" {
			host = strings.Fields(v)[0]
		}
		dataDir := kv["dir"]
		if dataDir == "" && dirExistsInFS(s.fs, cleanJoin(redisDir, "data")) {
			dataDir = cleanJoin(redisDir, "data")
		}
		version := readVersionFile(s.fs, redisDir)
		cred := s.probeCredential(ctx, DBEngineRedis, host, port, "")
		detail := &DBInstanceDetail{
			Engine:          DBEngineRedis,
			ConnMode:        ConnModeTCP,
			Host:            &host,
			Port:            &port,
			SocketPath:      nil,
			DataDir:         strPtrOrNil(dataDir),
			ServiceUnit:     strPtr("redis"),
			Databases:       []string{},
			Users:           []string{},
			CredentialReady: cred,
		}
		canonical := fmt.Sprintf("%s:%s:%d", DBEngineRedis, host, port)
		items = append(items, dbItem(canonical, "Redis "+host+":"+strconv.Itoa(port), detail, version, confPath, redisDir))
	}

	// MongoDB
	mongoDir := cleanJoin(btRoot, "mongodb")
	if dirExistsInFS(s.fs, mongoDir) {
		confPath := ""
		kv := map[string]string{}
		for _, p := range []string{cleanJoin(mongoDir, "mongodb.conf"), cleanJoin(mongoDir, "mongod.conf"), cleanJoin(mongoDir, "conf", "mongod.conf")} {
			if fileExistsInFS(s.fs, p) {
				confPath = p
				kv = parseKeyValueConf(s.fs, p)
				break
			}
		}
		port := 27017
		if v, ok := atoiKey(kv["port"]); ok {
			port = v
		}
		host := "127.0.0.1"
		if v := kv["bindIp"]; v != "" {
			host = strings.Split(v, ",")[0]
		}
		dataDir := kv["dbPath"]
		if dataDir == "" && dirExistsInFS(s.fs, cleanJoin(mongoDir, "data")) {
			dataDir = cleanJoin(mongoDir, "data")
		}
		version := readVersionFile(s.fs, mongoDir)
		cred := s.probeCredential(ctx, DBEngineMongoDB, host, port, "")
		detail := &DBInstanceDetail{
			Engine:          DBEngineMongoDB,
			ConnMode:        ConnModeTCP,
			Host:            &host,
			Port:            &port,
			SocketPath:      nil,
			DataDir:         strPtrOrNil(dataDir),
			ServiceUnit:     strPtr("mongod"),
			Databases:       []string{},
			Users:           []string{},
			CredentialReady: cred,
		}
		canonical := fmt.Sprintf("%s:%s:%d", DBEngineMongoDB, host, port)
		items = append(items, dbItem(canonical, "MongoDB "+host+":"+strconv.Itoa(port), detail, version, confPath, mongoDir))
	}

	// PostgreSQL（识别并默认需人工；⚠️A10）
	pgDir := cleanJoin(btRoot, "postgresql")
	if dirExistsInFS(s.fs, pgDir) {
		host := "127.0.0.1"
		port := 5432
		dataDir := ""
		if dirExistsInFS(s.fs, cleanJoin(pgDir, "data")) {
			dataDir = cleanJoin(pgDir, "data")
		}
		cred := s.probeCredential(ctx, DBEnginePostgres, host, port, "")
		detail := &DBInstanceDetail{
			Engine:          DBEnginePostgres,
			ConnMode:        ConnModeTCP,
			Host:            &host,
			Port:            &port,
			SocketPath:      nil,
			DataDir:         strPtrOrNil(dataDir),
			ServiceUnit:     strPtr("postgresql"),
			Databases:       []string{},
			Users:           []string{},
			CredentialReady: cred,
		}
		canonical := fmt.Sprintf("%s:%s:%d", DBEnginePostgres, host, port)
		items = append(items, dbItem(canonical, "PostgreSQL "+host+":5432", detail, "", "", pgDir))
	}
	return items
}

func dbItem(canonical, name string, detail *DBInstanceDetail, version, confPath, fallbackPath string) MigrationItem {
	sourcePath := confPath
	if sourcePath == "" {
		sourcePath = fallbackPath
	}
	cred := detail.CredentialReady
	return MigrationItem{
		ItemID:          "database:db_instance:" + canonical,
		Category:        CategoryDatabase,
		Kind:            "db_instance",
		Name:            name,
		SourcePath:      strPtrOrNil(sourcePath),
		Version:         strPtrOrNil(version),
		Summary:         "宝塔安装的 " + name,
		Feasibility:     FeasibilityMigratable,
		CredentialReady: &cred,
		Detail:          detail,
	}
}

// probeCredential 走注入的凭据可得性/连通性探测（nil=保守 false，不虚构可迁）。
func (s *Service) probeCredential(ctx context.Context, engine, host string, port int, socket string) bool {
	if s.credProbe == nil {
		return false
	}
	return s.credProbe(ctx, engine, host, port, socket)
}

// parseKeyValueConf 解析简单 key=value / key: value 配置（忽略注释；键名小写化；
// 仅取首层字段，不保留任何凭据值到日志/输出）。
func parseKeyValueConf(fs FileOps, path string) map[string]string {
	out := map[string]string{}
	b, err := fs.ReadFile(path)
	if err != nil {
		return out
	}
	for _, raw := range splitLines(string(b)) {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		sep := strings.IndexAny(line, "=:")
		if sep <= 0 {
			key := strings.ToLower(strings.TrimSpace(line))
			if key == "skip-networking" {
				out[key] = "1"
			}
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:sep]))
		val := strings.TrimSpace(line[sep+1:])
		val = strings.Trim(val, `"'`)
		if key != "" {
			out[key] = val
		}
	}
	return out
}

func readVersionFile(fs FileOps, dir string) string {
	for _, name := range []string{"version.pl", "version.txt", "VERSION"} {
		b, err := fs.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		v := strings.TrimSpace(strings.Trim(string(b), "\r\n\x00"))
		if v != "" && len(v) <= 64 {
			return v
		}
	}
	return ""
}

func atoiKey(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}

// ---- 计划任务与防火墙扫描（S-92-04） ----

type cronEntry struct {
	Expr    string
	Command string
}

// parseCrontabEntries 解析 root crontab 文本，仅返回引用 /www/server 的宝塔相关条目。
func parseCrontabEntries(text string) []cronEntry {
	out := make([]cronEntry, 0)
	seen := map[string]bool{}
	for _, raw := range splitLines(text) {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		// 环境变量赋值行（SHELL=/bin/bash 等）跳过。
		if len(fields) == 1 && strings.Contains(fields[0], "=") {
			continue
		}
		if strings.Contains(fields[0], "=") && !strings.HasPrefix(fields[0], "/") {
			continue
		}
		var expr, cmd string
		if strings.HasPrefix(fields[0], "@") {
			if len(fields) < 2 {
				continue
			}
			expr = fields[0]
			cmd = strings.Join(fields[1:], " ")
		} else {
			if len(fields) < 6 {
				continue
			}
			expr = strings.Join(fields[:5], " ")
			cmd = strings.Join(fields[5:], " ")
		}
		if !strings.Contains(cmd, "/www/server") {
			continue
		}
		sig := cronSignature(expr, cmd)
		if seen[sig] {
			continue
		}
		seen[sig] = true
		out = append(out, cronEntry{Expr: expr, Command: cmd})
	}
	return out
}

// cronSignature 是计划任务幂等签名（按表达式与命令）。
func cronSignature(expr, command string) string {
	return sha256Hex([]byte(strings.TrimSpace(expr) + "\x00" + strings.TrimSpace(command)))[:16]
}

func (s *Service) scanCronFirewall(ctx context.Context, sc *scanContext) []MigrationItem {
	_ = ctx
	items := make([]MigrationItem, 0)
	seenSig := map[string]bool{}
	// root crontab 宝塔条目。
	if sc.crontabErr != nil {
		item := MigrationItem{
			ItemID:      "cron_firewall:cron_job:crontab-unreadable",
			Category:    CategoryCronFirewall,
			Kind:        "cron_job",
			Name:        "root crontab",
			Summary:     "root crontab 不可读，无法扫描宝塔计划任务",
			Feasibility: FeasibilityManual,
			Detail: &CronJobDetail{
				CronExpr: "", Command: "", Origin: "crontab_existing",
				DependsOnPanelPath: false, ScriptPath: nil,
			},
		}
		item.forceManual = true
		item.forceReason = "无法读取 root crontab，请检查读取权限"
		item.forceGuidance = "以 root 身份确认 crontab 可读后重新扫描"
		items = append(items, item)
	} else {
		for _, e := range parseCrontabEntries(sc.crontabText) {
			sig := cronSignature(e.Expr, e.Command)
			seenSig[sig] = true
			scriptPath := extractPanelPath(e.Command)
			name := "crontab 宝塔条目"
			if scriptPath != nil {
				name = "crontab 条目（" + filepath.Base(*scriptPath) + "）"
			}
			detail := &CronJobDetail{
				CronExpr:           e.Expr,
				Command:            e.Command,
				Origin:             "crontab_existing",
				DependsOnPanelPath: true,
				ScriptPath:         scriptPath,
			}
			items = append(items, MigrationItem{
				ItemID:      "cron_firewall:cron_job:" + sig,
				Category:    CategoryCronFirewall,
				Kind:        "cron_job",
				Name:        name,
				Summary:     "root crontab 宝塔条目：" + truncateText(e.Command, 80),
				Feasibility: FeasibilityMigratable,
				Detail:      detail,
			})
		}
	}
	// 宝塔面板任务（未落 crontab 的任务按等价命令导入；与 crontab 既有条目按签名去重）。
	for i, c := range sc.meta.Crons {
		expr := c.Expr
		sigInput := expr
		if !c.ExprOK {
			sigInput = fmt.Sprintf("panel-unparsed:%s:%s", c.Type, c.Command)
		}
		sig := cronSignature(sigInput, c.Command)
		if c.ExprOK && seenSig[sig] {
			continue
		}
		seenSig[sig] = true
		name := c.Name
		if name == "" {
			name = fmt.Sprintf("面板计划任务 #%d", i+1)
		}
		depends := strings.Contains(c.Command, "/www/server")
		detail := &CronJobDetail{
			CronExpr:           expr,
			Command:            c.Command,
			Origin:             "panel_data",
			DependsOnPanelPath: depends,
			ScriptPath:         extractPanelPath(c.Command),
		}
		item := MigrationItem{
			ItemID:      "cron_firewall:cron_job:" + sig,
			Category:    CategoryCronFirewall,
			Kind:        "cron_job",
			Name:        name,
			Summary:     "宝塔面板任务：" + name,
			Feasibility: FeasibilityMigratable,
			Detail:      detail,
		}
		if !c.ExprOK {
			item.forceManual = true
			item.forceReason = "计划任务表达式无法自动解析（类型 " + c.Type + "），需人工确认"
			item.forceGuidance = "在计划任务页面按原命令手工创建等价任务"
			item.cronParseFailed = true
		}
		items = append(items, item)
	}
	// 宝塔防火墙规则（只读读取面板元数据）。
	for _, r := range sc.meta.Firewall {
		source := strings.TrimSpace(r.Source)
		mappable := mappableFirewallRule(sc.backend, r)
		var mappedNote *string
		if !mappable {
			note := "规则超出当前防火墙后端可映射能力，需人工处理（不删除原规则）"
			if sc.backend == FirewallNone {
				note = "当前主机未检测到可用防火墙后端（ufw/firewalld），需人工处理"
			}
			mappedNote = &note
		}
		key := r.PortRange + "|" + r.Protocol + "|" + sourceOrAny(source)
		detail := &FirewallRuleDetail{
			PortRange:  r.PortRange,
			Protocol:   r.Protocol,
			Source:     strPtrOrNil(source),
			Action:     r.Action,
			Backend:    sc.backend,
			Mappable:   mappable,
			MappedNote: mappedNote,
		}
		summary := "宝塔防火墙规则：" + r.PortRange + "/" + r.Protocol
		if source != "" {
			summary += "（来源 " + source + "）"
		}
		items = append(items, MigrationItem{
			ItemID:      "cron_firewall:firewall_rule:" + key,
			Category:    CategoryCronFirewall,
			Kind:        "firewall_rule",
			Name:        "放行 " + r.PortRange + "/" + r.Protocol,
			Summary:     summary,
			Feasibility: FeasibilityMigratable,
			Detail:      detail,
		})
	}
	return items
}

func sourceOrAny(s string) string {
	if s == "" {
		return "any"
	}
	return s
}

// mappableFirewallRule 判断宝塔放行规则是否在目标后端能力内可映射（保守：仅
// 协议 tcp/udp、动作 allow、端口为单端口/范围/逗号列表、来源为空/any/简单地址）。
func mappableFirewallRule(backend string, r storemig.PanelFirewallRule) bool {
	if backend != FirewallUFW && backend != FirewallFirewalld {
		return false
	}
	if r.Action != "allow" {
		return false
	}
	if r.Protocol != "tcp" && r.Protocol != "udp" {
		return false
	}
	if !validPortSpec(r.PortRange) {
		return false
	}
	src := strings.TrimSpace(r.Source)
	if src != "" && !strings.EqualFold(src, "all") && !strings.EqualFold(src, "any") {
		if len(src) > 64 || !onlyChars(src, "0123456789abcdefABCDEF.:/-, ") {
			return false
		}
	}
	return true
}

func validPortSpec(spec string) bool {
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return false
		}
		if strings.Contains(part, "-") {
			ab := strings.SplitN(part, "-", 2)
			a, ok1 := atoiKey(ab[0])
			b, ok2 := atoiKey(ab[1])
			if !ok1 || !ok2 || a < 1 || b > 65535 || a > b {
				return false
			}
			continue
		}
		p, ok := atoiKey(part)
		if !ok || p < 1 || p > 65535 {
			return false
		}
	}
	return true
}

func onlyChars(s, allowed string) bool {
	for _, r := range s {
		if !strings.ContainsRune(allowed, r) {
			return false
		}
	}
	return true
}

// ---- 环境与容器扫描（S-92-05） ----

func (s *Service) scanEnvsContainers(ctx context.Context, sc *scanContext) []MigrationItem {
	btRoot := sc.btRoot
	items := make([]MigrationItem, 0)

	addEnv := func(envType, engine, name, installRoot, binary, configRoot, dataDir, unit, version string) {
		if !pathExists(s.fs, installRoot) {
			return
		}
		conflict := false
		if sc.factsOK {
			if f, ok := sc.facts.Envs[envType]; ok && f.Standard {
				conflict = true
			}
		}
		detail := &EnvServiceDetail{
			EnvType:               envType,
			BinaryPath:            binary,
			ConfigRoot:            configRoot,
			DataDir:               strPtrOrNil(dataDir),
			ServiceUnit:           strPtrOrNil(unit),
			Running:               s.unitRunning(ctx, unit),
			ConflictsWithStandard: conflict,
		}
		sourcePath := binary
		summary := "宝塔安装的 " + name + "（" + installRoot + "）"
		items = append(items, MigrationItem{
			ItemID:      "env_container:env_service:" + installRoot,
			Category:    CategoryEnvContainer,
			Kind:        "env_service",
			Name:        name,
			SourcePath:  &sourcePath,
			Version:     strPtrOrNil(version),
			Summary:     summary,
			Feasibility: FeasibilityMigratable,
			Detail:      detail,
		})
	}

	// Nginx
	nginxRoot := cleanJoin(btRoot, "nginx")
	addEnv(EnvNginx, "", EnvNginx, nginxRoot,
		cleanJoin(nginxRoot, "sbin", "nginx"), cleanJoin(nginxRoot, "conf"), "", "nginx", readVersionFile(s.fs, nginxRoot))

	// MySQL / MariaDB
	mysqlRoot := cleanJoin(btRoot, "mysql")
	if dirExistsInFS(s.fs, mysqlRoot) {
		name := EnvMySQL
		engine := DBEngineMySQL
		if fileExistsInFS(s.fs, cleanJoin(mysqlRoot, "bin", "mariadbd")) || fileExistsInFS(s.fs, cleanJoin(mysqlRoot, "bin", "mariadb")) {
			name = "mariadb"
			engine = DBEngineMariaDB
		}
		dataDir := ""
		if dirExistsInFS(s.fs, cleanJoin(btRoot, "data")) {
			dataDir = cleanJoin(btRoot, "data")
		}
		addEnv(EnvMySQL, engine, name, mysqlRoot,
			cleanJoin(mysqlRoot, "bin", "mysqld"), mysqlRoot, dataDir, "mysqld", readVersionFile(s.fs, mysqlRoot))
	}

	// Redis
	redisRoot := cleanJoin(btRoot, "redis")
	addEnv(EnvRedis, "", EnvRedis, redisRoot,
		cleanJoin(redisRoot, "src", "redis-server"), redisRoot, "", "redis", readVersionFile(s.fs, redisRoot))

	// PHP-FPM（多版本）
	phpRoot := cleanJoin(btRoot, "php")
	if entries, err := s.fs.ReadDir(phpRoot); err == nil {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if e.IsDir() {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, ver := range names {
			dir := cleanJoin(phpRoot, ver)
			bin := cleanJoin(dir, "sbin", "php-fpm")
			if !fileExistsInFS(s.fs, bin) {
				bin = cleanJoin(dir, "bin", "php")
			}
			if !fileExistsInFS(s.fs, bin) && !dirExistsInFS(s.fs, cleanJoin(dir, "etc")) {
				continue
			}
			addEnv(EnvPHPFPM, "", EnvPHPFPM, dir, bin, cleanJoin(dir, "etc"), "", "php-fpm-"+ver, formatPHPVersion(ver))
		}
	}

	// MongoDB
	mongoRoot := cleanJoin(btRoot, "mongodb")
	mongoData := ""
	if dirExistsInFS(s.fs, cleanJoin(mongoRoot, "data")) {
		mongoData = cleanJoin(mongoRoot, "data")
	}
	addEnv(EnvMongoDB, "", EnvMongoDB, mongoRoot,
		cleanJoin(mongoRoot, "bin", "mongod"), mongoRoot, mongoData, "mongod", readVersionFile(s.fs, mongoRoot))

	// Node（宝塔 nodejs 多版本目录）
	nodeRoot := cleanJoin(btRoot, "nodejs")
	if entries, err := s.fs.ReadDir(nodeRoot); err == nil {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if e.IsDir() {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, verDir := range names {
			dir := cleanJoin(nodeRoot, verDir)
			if !fileExistsInFS(s.fs, cleanJoin(dir, "bin", "node")) {
				continue
			}
			addEnv(EnvNode, "", EnvNode, dir, cleanJoin(dir, "bin", "node"), dir, "", "", strings.TrimPrefix(verDir, "v"))
		}
	}

	// 宝塔 Node 项目管理器项目（面板元数据容错读取）。
	for _, p := range sc.meta.NodeProjects {
		dir := p.ProjectDir
		name := p.Name
		if name == "" {
			name = filepath.Base(dir)
		}
		if dir == "" && name == "" {
			continue
		}
		startMode := p.StartMode
		if startMode == "" {
			startMode = "unknown"
		}
		pm2Detected := p.PM2Process != ""
		var portPtr *int
		if p.PortOK {
			v := p.Port
			portPtr = &v
		}
		detail := &NodeProjectDetail{
			ProjectDir:     dir,
			NodeVersion:    strPtrOrNil(p.NodeVersion),
			StartMode:      startMode,
			PM2ProcessName: strPtrOrNil(p.PM2Process),
			PM2Detected:    pm2Detected,
			Port:           portPtr,
			Domains:        nonNilStrings(p.Domains),
		}
		key := dir
		if key == "" {
			key = name
		}
		items = append(items, MigrationItem{
			ItemID:      "env_container:node_project:" + key,
			Category:    CategoryEnvContainer,
			Kind:        "node_project",
			Name:        name,
			SourcePath:  strPtrOrNil(dir),
			Version:     strPtrOrNil(p.NodeVersion),
			Summary:     "宝塔 Node 项目管理器项目：" + name,
			Feasibility: FeasibilityMigratable,
			Detail:      detail,
		})
	}

	// Docker 容器与 Compose 项目（既有识别只读复用，不重复登记、不启停）。
	if s.docker != nil {
		if containers, err := s.docker.Containers(ctx); err == nil {
			for _, c := range containers {
				state := normalizeContainerState(c.State)
				detail := &DockerContainerDetail{
					ContainerID:    c.ContainerID,
					ContainerName:  c.ContainerName,
					Image:          c.Image,
					State:          state,
					ComposeProject: strPtrOrNil(c.ComposeProject),
				}
				items = append(items, MigrationItem{
					ItemID:      "env_container:docker_container:" + c.ContainerID,
					Category:    CategoryEnvContainer,
					Kind:        "docker_container",
					Name:        c.ContainerName,
					Summary:     "Docker 容器 " + c.ContainerName + "（" + state + "）",
					Feasibility: FeasibilityMigratable,
					Detail:      detail,
				})
			}
		}
		if projects, err := s.docker.ComposeProjects(ctx); err == nil {
			for _, p := range projects {
				detail := &ComposeProjectDetail{
					ProjectName:    p.ProjectName,
					WorkDir:        p.WorkDir,
					ComposeFile:    p.ComposeFile,
					ContainerNames: nonNilStrings(p.ContainerNames),
				}
				items = append(items, MigrationItem{
					ItemID:      "env_container:compose_project:" + p.ProjectName,
					Category:    CategoryEnvContainer,
					Kind:        "compose_project",
					Name:        p.ProjectName,
					SourcePath:  strPtrOrNil(p.WorkDir),
					Summary:     "Docker Compose 项目 " + p.ProjectName,
					Feasibility: FeasibilityMigratable,
					Detail:      detail,
				})
			}
		}
	}
	return items
}

func normalizeContainerState(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case ContainerRunning:
		return ContainerRunning
	case ContainerPaused:
		return ContainerPaused
	default:
		return ContainerStopped
	}
}

func formatPHPVersion(dir string) string {
	if dir == "" {
		return ""
	}
	if len(dir) >= 2 && dir[0] >= '0' && dir[0] <= '9' && dir[1] >= '0' && dir[1] <= '9' {
		if len(dir) == 2 {
			return string(dir[0]) + "." + string(dir[1])
		}
		return string(dir[0]) + "." + dir[1:]
	}
	return dir
}

func truncateText(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func strPtr(s string) *string { return &s }

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
