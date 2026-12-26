package migration

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

func TestPreviewAbsentSource(t *testing.T) {
	e := newTestEnv(t, withEmptyBTRoot())
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	if pv.SourceState != SourceStateAbsent || len(pv.Items) != 0 || pv.Summary.Total != 0 {
		t.Fatalf("absent preview = %+v", pv)
	}
	if pv.Source.PanelVersion != nil || pv.Source.PanelRunning != nil || pv.Source.MetadataRead {
		t.Fatalf("absent source = %+v", pv.Source)
	}
	if pv.Source.MetadataNote == nil || *pv.Source.MetadataNote == "" {
		t.Fatalf("absent metadataNote missing: %+v", pv.Source)
	}
	if pv.Snapshots.Keep != SnapshotKeepBatches || pv.Snapshots.Count != 0 || pv.Snapshots.PruneNeeded {
		t.Fatalf("snapshots = %+v", pv.Snapshots)
	}
	if pv.RunningTaskID != nil || pv.ScannedAt == "" {
		t.Fatalf("preview meta = %+v", pv)
	}
	// 列表项非 nil（JSON [] 而非 null）。
	if pv.Items == nil {
		t.Fatal("items must be empty array, not nil")
	}
	// scan 摘要与 preview 一致。
	ss, err := e.svc.ScanSummary(ctxBG())
	mustOK(t, err)
	if ss.SourceState != SourceStateAbsent || ss.Summary.Total != 0 {
		t.Fatalf("scan summary = %+v", ss)
	}
}

func TestPreviewUnsupportedPlatform(t *testing.T) {
	e := newTestEnv(t, withEmptyBTRoot(), withPlatform(Platform{GOOS: "windows"}))
	_, err := e.svc.PreviewList(ctxBG(), "", "", "")
	ec := wantMigErr(t, err, "MIG_023")
	if !strings.Contains(ec.Error(), "MIG_023") {
		t.Fatalf("err = %v", ec)
	}
	_, err = e.svc.PreviewDetail(ctxBG(), "x:y:z")
	wantMigErr(t, err, "MIG_023")
	_, err = e.svc.ScanSummary(ctxBG())
	wantMigErr(t, err, "MIG_023")
	_, err = e.svc.SwitchList(ctxBG())
	wantMigErr(t, err, "MIG_023")
	_, err = e.svc.CleanupPreview(ctxBG())
	wantMigErr(t, err, "MIG_023")
	// 无 systemd 也拒绝。
	e2 := newTestEnv(t, withEmptyBTRoot(), withPlatform(Platform{GOOS: "linux", Family: "apt", Systemd: false}))
	_, err = e2.svc.PreviewList(ctxBG(), "", "", "")
	wantMigErr(t, err, "MIG_023")
}

func TestPreviewRichSourcesAndFilters(t *testing.T) {
	e := newTestEnv(t, withCredReady())
	e.buildRichBT()
	e.crontab.text = "*/5 * * * * /www/server/panel/script/check.sh\n"
	e.fwBackend.backend = FirewallUFW

	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	if pv.SourceState != SourceStatePresent {
		t.Fatalf("sourceState = %s", pv.SourceState)
	}
	if !pv.Source.MetadataRead || pv.Source.MetadataNote != nil {
		t.Fatalf("source meta = %+v", pv.Source)
	}
	if pv.Source.PanelVersion == nil || *pv.Source.PanelVersion != "8.0.5" {
		t.Fatalf("panelVersion = %+v", pv.Source.PanelVersion)
	}
	if pv.Summary.Total != 15 || pv.Summary.Migratable != 13 || pv.Summary.Manual != 2 || pv.Summary.Unmigratable != 0 {
		for _, it := range pv.Items {
			t.Logf("item kind=%s name=%q feas=%s reason=%v detail=%+v", it.Kind, it.Name, it.Feasibility, ptrStr(it.Reason), it.Detail)
		}
		t.Fatalf("summary = %+v", pv.Summary)
	}
	byKind := map[string][]MigrationItem{}
	for _, it := range pv.Items {
		byKind[it.Kind] = append(byKind[it.Kind], it)
	}
	if len(byKind["env_service"]) != 5 || len(byKind["site"]) != 2 || len(byKind["cert"]) != 1 ||
		len(byKind["db_instance"]) != 3 || len(byKind["cron_job"]) != 2 ||
		len(byKind["firewall_rule"]) != 1 || len(byKind["node_project"]) != 1 {
		t.Fatalf("kind counts = %v", kindCounts(byKind))
	}
	// 站点：域名/代理/根目录。
	var site *MigrationItem
	for i := range byKind["site"] {
		if byKind["site"][i].Name == "site.example.com" {
			site = &byKind["site"][i]
		}
	}
	if site == nil {
		t.Fatalf("site item missing: %+v", byKind["site"])
	}
	sd, ok := site.Detail.(*SiteDetail)
	if !ok || len(sd.Domains) != 2 || sd.RootPath == nil || *sd.RootPath == "" || len(sd.ProxyUpstreams) != 1 ||
		sd.ProxyUpstreams[0] != "http://127.0.0.1:3000" || len(sd.Listen) == 0 {
		t.Fatalf("site detail = %+v", site.Detail)
	}
	if site.Feasibility != FeasibilityMigratable || site.Processed || site.CredentialReady != nil {
		t.Fatalf("site item = %+v", site)
	}
	// 证书：keyPathPresent + 来源 + 引用关系（不返回私钥内容）。
	cert := byKind["cert"][0]
	cd, ok := cert.Detail.(*CertDetail)
	if !ok || !cd.KeyPathPresent || cd.Source != "imported" || len(cd.ReferencedBy) != 1 || cd.ReferencedBy[0] != "secure.example.com" {
		t.Fatalf("cert detail = %+v", cert.Detail)
	}
	if strings.Contains(cert.Summary, "PRIVATE") {
		t.Fatalf("cert summary leaks key: %s", cert.Summary)
	}
	// 数据库：credentialReady=true（注入探测通过）→ 可迁；MariaDB 识别。
	var mysqlItem *MigrationItem
	for i := range byKind["db_instance"] {
		if strings.HasPrefix(byKind["db_instance"][i].Name, "MySQL") {
			mysqlItem = &byKind["db_instance"][i]
		}
	}
	if mysqlItem == nil {
		t.Fatalf("mysql item missing: %+v", byKind["db_instance"])
	}
	dd, ok := mysqlItem.Detail.(*DBInstanceDetail)
	if !ok || dd.Engine != DBEngineMySQL || dd.ConnMode != ConnModeTCP || !dd.CredentialReady || dd.Port == nil || *dd.Port != 3306 {
		t.Fatalf("mysql detail = %+v", mysqlItem.Detail)
	}
	if mysqlItem.CredentialReady == nil || !*mysqlItem.CredentialReady || mysqlItem.Feasibility != FeasibilityMigratable {
		t.Fatalf("mysql item = %+v", mysqlItem)
	}
	// 计划任务（引用宝塔路径）→ 需人工并给出原因/指引。
	for _, cj := range byKind["cron_job"] {
		if cj.Feasibility != FeasibilityManual || cj.Reason == nil || *cj.Reason == "" || cj.Guidance == nil {
			t.Fatalf("cron item = %+v", cj)
		}
	}
	// 防火墙（ufw + 可映射）→ 可迁。
	fw := byKind["firewall_rule"][0]
	fd, ok := fw.Detail.(*FirewallRuleDetail)
	if !ok || !fd.Mappable || fd.Backend != FirewallUFW || fw.Feasibility != FeasibilityMigratable {
		t.Fatalf("firewall item = %+v", fw)
	}
	// Node 项目（PM2 可识别）→ 可迁。
	np := byKind["node_project"][0]
	if np.Feasibility != FeasibilityMigratable || np.Name != "api" {
		t.Fatalf("node project = %+v", np)
	}
	nd, ok := np.Detail.(*NodeProjectDetail)
	if !ok || !nd.PM2Detected || nd.Port == nil || *nd.Port != 3000 || len(nd.Domains) != 1 {
		t.Fatalf("node detail = %+v", np.Detail)
	}

	// 筛选：summary 基于全量，items 为筛选后。
	byCat, err := e.svc.PreviewList(ctxBG(), CategoryDatabase, "", "")
	mustOK(t, err)
	if len(byCat.Items) != 3 || byCat.Summary.Total != 15 {
		t.Fatalf("category filter = len %d summary %+v", len(byCat.Items), byCat.Summary)
	}
	byFeas, err := e.svc.PreviewList(ctxBG(), "", FeasibilityManual, "")
	mustOK(t, err)
	if len(byFeas.Items) != 2 {
		t.Fatalf("feasibility filter = %d", len(byFeas.Items))
	}
	byProc, err := e.svc.PreviewList(ctxBG(), "", "", "true")
	mustOK(t, err)
	if len(byProc.Items) != 0 {
		t.Fatalf("processed=true filter = %d", len(byProc.Items))
	}
	// 非法筛选参数 → MIG_001。
	for _, tc := range []struct{ cat, feas, proc string }{
		{"bogus", "", ""}, {"", "bogus", ""}, {"", "", "maybe"},
	} {
		_, err := e.svc.PreviewList(ctxBG(), tc.cat, tc.feas, tc.proc)
		wantMigErr(t, err, "MIG_001")
	}

	// 详情：命中/未命中/参数缺失。
	det, err := e.svc.PreviewDetail(ctxBG(), site.ItemID)
	mustOK(t, err)
	if det.Item.ItemID != site.ItemID || det.ScannedAt == "" {
		t.Fatalf("preview detail = %+v", det)
	}
	_, err = e.svc.PreviewDetail(ctxBG(), "site_cert:site:/nonexistent#0")
	ec := wantMigErr(t, err, "MIG_002")
	if !strings.Contains(ec.Error(), "MIG_002") {
		t.Fatalf("err = %v", ec)
	}
	_, err = e.svc.PreviewDetail(ctxBG(), "  ")
	wantMigErr(t, err, "MIG_001")

	// 快照统计：3 批 → pruneNeeded=true；在途任务 runningTaskId。
	for _, id := range []string{"91", "92", "93"} {
		if err := os.MkdirAll(filepath.Join(e.dataDir, SnapshotRoot, id), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// 直接创建在途任务（互斥占用）。
	inflightID, err := e.store.Task().Create(ctxBG(), storemig.Task{
		Action: ActionApply, RequestedBy: "admin", CreatedAt: e.clock,
	})
	mustOK(t, err)
	pv2, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	if pv2.Snapshots.Count != 3 || !pv2.Snapshots.PruneNeeded || pv2.Snapshots.Keep != 3 {
		t.Fatalf("snapshots = %+v", pv2.Snapshots)
	}
	if pv2.RunningTaskID == nil || *pv2.RunningTaskID != inflightID {
		t.Fatalf("runningTaskId = %v want %d", pv2.RunningTaskID, inflightID)
	}
	// 清理在途任务供后续断言。
	_ = e.store.Task().MarkRunning(ctxBG(), inflightID, e.clock)
	_ = e.store.Task().Finish(ctxBG(), inflightID, storemig.FinishPayload{Status: StatusFailed, FinishedAt: e.clock})
}

func ptrStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func kindCounts(m map[string][]MigrationItem) map[string]int {
	out := map[string]int{}
	for k, v := range m {
		out[k] = len(v)
	}
	return out
}

func TestPreviewProcessedAndStandardConflict(t *testing.T) {
	e := newTestEnv(t, withCredReady())
	e.buildRichBT()
	e.crontab.text = ""
	e.fwBackend.backend = FirewallUFW
	e.facts.snap = FactsSnapshot{
		Envs: map[string]EnvFact{
			EnvNginx: {Installed: true, Standard: true, Unit: "nginx"},
		},
		Sites: []SiteFact{{Domains: []string{"site.example.com"}, SourceFile: "x"}},
		Databases: []DBFact{
			{Engine: DBEngineMySQL, ConnMode: ConnModeTCP, Host: "127.0.0.1", Port: 3306},
		},
		Crons:        []CronFact{{Expr: "30 2 * * *", Command: "cd /www/server/panel && sh backup.sh"}},
		NodeProjects: []NodeFact{{Name: "api", ProjectDir: "/www/wwwroot/api"}},
		Firewall:     []FirewallFact{{PortRange: "8080", Protocol: "tcp"}},
	}
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	byName := map[string]MigrationItem{}
	for _, it := range pv.Items {
		byName[it.Kind+":"+it.Name] = it
	}
	// 站点按域名推导已处理。
	if sk := byName["site:site.example.com"]; !sk.Processed {
		t.Fatalf("site should be processed: %+v", sk)
	}
	// 证书域名为 secure.example.com，无事实 → 未处理。
	if ck := byName["cert:secure.example.com"]; ck.Processed {
		t.Fatalf("cert should not be processed: %+v", ck)
	}
	// 环境：已装标准版 → processed=true 且 conflictsWithStandard=true → manual。
	nk := byName["env_service:nginx"]
	if !nk.Processed || nk.Feasibility != FeasibilityManual || nk.Reason == nil || !strings.Contains(*nk.Reason, "标准版") {
		t.Fatalf("nginx env = %+v", nk)
	}
	if d, ok := nk.Detail.(*EnvServiceDetail); !ok || !d.ConflictsWithStandard {
		t.Fatalf("nginx detail = %+v", nk.Detail)
	}
	// 数据库/计划任务/Node/防火墙按事实推导已处理。
	if it := byName["db_instance:MySQL 127.0.0.1:3306"]; !it.Processed {
		t.Fatalf("mysql should be processed: %+v", it)
	}
	if it := byName["cron_job:每日备份"]; !it.Processed {
		t.Fatalf("panel cron should be processed: %+v", it)
	}
	if it := byName["node_project:api"]; !it.Processed {
		t.Fatalf("node project should be processed: %+v", it)
	}
	if it := byName["firewall_rule:放行 8080/tcp"]; !it.Processed {
		t.Fatalf("firewall should be processed: %+v", it)
	}
	// summary.processed 计数与事实一致（site 1、env nginx 1、mysql 1、cron panel 1、node 1、firewall 1 = 6）。
	if pv.Summary.Processed != 6 {
		t.Fatalf("processed count = %d (%+v)", pv.Summary.Processed, pv.Summary)
	}
}

func TestPreviewFactsErrorConservativeManual(t *testing.T) {
	e := newTestEnv(t, withCredReady())
	e.buildRichBT()
	e.facts.err = errors.New("provider facts unavailable")
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	if len(pv.Items) == 0 {
		t.Fatal("expected items")
	}
	for _, it := range pv.Items {
		if it.Feasibility != FeasibilityManual || it.Reason == nil || !strings.Contains(*it.Reason, "既有登记实况") {
			t.Fatalf("item must be conservative manual: %+v", it)
		}
	}
}

func TestPreviewRenewalAndDegradedMetadata(t *testing.T) {
	e := newTestEnv(t)
	// 仅有 nginx 配置与续期 crontab，无面板数据库（metadataRead=false 降级）。
	e.writeBT("nginx/conf/nginx.conf", "http {}\n")
	e.writeBT("panel/vhost/nginx/secure.example.com.conf", `server {
  listen 443 ssl;
  server_name secure.example.com;
  root /www/wwwroot/secure;
  ssl_certificate /www/server/panel/vhost/cert/secure/fullchain.pem;
  ssl_certificate_key /www/server/panel/vhost/cert/secure/privkey.pem;
}`+"\n")
	e.writeBT("panel/vhost/cert/secure/fullchain.pem", "x")
	e.writeBT("panel/vhost/cert/secure/privkey.pem", "y")
	e.crontab.text = "0 3 * * * /www/server/panel/class/acme_v2.py --renew=1\n"
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	if pv.SourceState != SourceStatePresent {
		t.Fatalf("sourceState = %s", pv.SourceState)
	}
	if pv.Source.MetadataRead || pv.Source.MetadataNote == nil || *pv.Source.MetadataNote == "" {
		t.Fatalf("metadata should degrade: %+v", pv.Source)
	}
	var cert, site *MigrationItem
	for i := range pv.Items {
		switch pv.Items[i].Kind {
		case "cert":
			cert = &pv.Items[i]
		case "site":
			site = &pv.Items[i]
		}
	}
	if cert == nil || site == nil {
		t.Fatalf("expected cert and site items: %+v", pv.Items)
	}
	// 续期脚本 → 证书 manual（原因/指引（含续期））；站点可迁但带续期风险。
	if cert.Feasibility != FeasibilityManual || cert.Reason == nil || !strings.Contains(*cert.Reason, "续期") {
		t.Fatalf("cert = %+v", cert)
	}
	if site.Feasibility != FeasibilityMigratable || site.Risk == nil || !strings.Contains(*site.Risk, "续期") {
		t.Fatalf("site = %+v", site)
	}
	// 计划任务续期条目本身：命令引用 /www/server → manual。
	foundCron := false
	for _, it := range pv.Items {
		if it.Kind == "cron_job" {
			foundCron = true
			if it.Feasibility != FeasibilityManual || it.Reason == nil {
				t.Fatalf("renewal cron = %+v", it)
			}
		}
	}
	if !foundCron {
		t.Fatal("expected renewal cron item")
	}

	// 损坏面板数据库 → 降级但不报错。
	e2 := newTestEnv(t)
	e2.writeBT("panel/data/default.db", "not a sqlite db")
	e2.writeBT("nginx/sbin/nginx", "#!/bin/sh\n")
	pv2, err := e2.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	if pv2.Source.MetadataRead || pv2.Source.MetadataNote == nil || *pv2.Source.MetadataNote == "" {
		t.Fatalf("corrupt metadata should degrade: %+v", pv2.Source)
	}
	if pv2.SourceState != SourceStatePresent {
		t.Fatalf("sourceState = %s", pv2.SourceState)
	}
}

func TestPreviewUninstalledAndFatalScanError(t *testing.T) {
	e := newTestEnv(t)
	e.writeBT("nginx/sbin/nginx", "#!/bin/sh\n")
	e.writeBT("nginx/conf/nginx.conf", "events {}\n")
	e.sysd.mu.Lock()
	delete(e.sysd.units, "bt")
	e.sysd.mu.Unlock()
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	if pv.SourceState != SourceStateUninstalled {
		t.Fatalf("sourceState = %s", pv.SourceState)
	}
	if pv.Source.MetadataRead || pv.Source.MetadataNote == nil || !strings.Contains(*pv.Source.MetadataNote, "面板目录不存在") {
		t.Fatalf("source = %+v", pv.Source)
	}
	if len(pv.Items) == 0 {
		t.Fatal("uninstalled layout should still scan /www/server services")
	}
	// btRoot 为文件 → 致命扫描失败 MIG_024。
	e2 := newTestEnv(t)
	if err := os.RemoveAll(e2.btRoot); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e2.btRoot, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = e2.svc.PreviewList(ctxBG(), "", "", "")
	wantMigErr(t, err, "MIG_024")
}

func TestTreeDigestAndSanitize(t *testing.T) {
	fs := OSFileOps{}
	root := t.TempDir()
	// 空目录摘要 = 空串 SHA-256。
	emptyDir := filepath.Join(root, "empty")
	if err := os.MkdirAll(emptyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sha, size, count, err := treeDigest(fs, emptyDir)
	mustOK(t, err)
	if sha != emptySHA256 || size != 0 || count != 0 {
		t.Fatalf("empty dir digest = %s size=%d count=%d", sha, size, count)
	}
	// 文件树：按相对路径 UTF-8 字节序排序，逐行 "<rel>\t<sha>\n"。
	dir := filepath.Join(root, "tree")
	for _, f := range []struct{ rel, content string }{
		{"b.txt", "BBB"},
		{"a/x.txt", "A"},
		{"a/sub/y.txt", "YY"},
	} {
		p := filepath.Join(dir, filepath.FromSlash(f.rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f.content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	wantLines := "a/sub/y.txt\t" + sha256Hex([]byte("YY")) + "\n" +
		"a/x.txt\t" + sha256Hex([]byte("A")) + "\n" +
		"b.txt\t" + sha256Hex([]byte("BBB")) + "\n"
	wantDigest := sha256Hex([]byte(wantLines))
	sha, size, count, err = treeDigest(fs, dir)
	mustOK(t, err)
	if sha != wantDigest || size != int64(len("BBB")+len("A")+len("YY")) || count != 3 {
		t.Fatalf("tree digest = %s want %s size=%d count=%d", sha, wantDigest, size, count)
	}
	// 单文件 digestPath 走内容摘要。
	fileSha, fileSize, err := digestPath(fs, filepath.Join(dir, "b.txt"), CleanupKindService)
	mustOK(t, err)
	if fileSha != sha256Hex([]byte("BBB")) || fileSize != 3 {
		t.Fatalf("file digest = %s size=%d", fileSha, fileSize)
	}
	// sanitizeOutput：密码/私钥脱敏 + 截尾 200 行。
	raw := "line1\npassword=hunter2\nrequirepass secret\n-----BEGIN RSA PRIVATE KEY-----\nabc\n-----END RSA PRIVATE KEY-----\nline2"
	out := sanitizeOutput(raw)
	if strings.Contains(out, "hunter2") || strings.Contains(out, "secret") || strings.Contains(out, "abc") {
		t.Fatalf("sanitize leaked secret: %s", out)
	}
	if !strings.Contains(out, "line1") || !strings.Contains(out, "line2") {
		t.Fatalf("sanitize dropped normal lines: %s", out)
	}
	var many []string
	for i := 0; i < 250; i++ {
		many = append(many, "l")
	}
	trimmed := sanitizeOutput(strings.Join(many, "\n"))
	if len(strings.Split(trimmed, "\n")) != OutputTailLines {
		t.Fatalf("tail lines = %d, want %d", len(strings.Split(trimmed, "\n")), OutputTailLines)
	}
}

func TestNginxParserEdgeCases(t *testing.T) {
	root, ok := parseNginxConfig(`http {
  # comment
  server {
    listen 80; server_name a.example.com "b.example.com";
    location / { proxy_pass http://127.0.0.1:8080; }
  }
}`)
	if !ok || len(root.Children) == 0 {
		t.Fatalf("parse failed ok=%v", ok)
	}
	blocks := extractServerBlocks(root, "/tmp/x.conf", 0)
	if len(blocks) != 1 || len(blocks[0].Domains) != 2 || blocks[0].Domains[1] != "b.example.com" ||
		len(blocks[0].ProxyUpstreams) != 1 || blocks[0].Listen[0] != "80" {
		t.Fatalf("blocks = %+v", blocks)
	}
	// 花括号不配对 → ok=false（标 manual 不虚构）。
	if _, ok := parseNginxConfig("server { listen 80; "); ok {
		t.Fatal("unbalanced braces must fail")
	}
	if _, ok := parseNginxConfig(`server { server_name "unterminated; }`); ok {
		t.Fatal("unterminated quote must fail")
	}
}
