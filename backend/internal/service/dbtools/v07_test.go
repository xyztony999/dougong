// v07_test.go v0.7 db-tools 增量回归（api-db-tools.md v1.9）：
// D-27 入口路径自动跟随（规范回环地址、staleCheck/rebake 三通道、旧装机迁移、
// entryPathStale 投影）、D-28 凭据变更传播（订阅方、惰性刷新、credentialStale、
// cred_synced_at 写点）、D-19①⑨ 落地块目录经 ManagedWriteDir 与 landingLoaded
// 投影、NON_SITE_CONF_NAMES 含落地块文件名锁定（db-tools 依赖 site-mgmt、无
// 反向 import，D-19①）。
package dbtools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/service/audit"
	sitemgmtsvc "github.com/dougong/dougong/backend/internal/service/sitemgmt"
	storedbt "github.com/dougong/dougong/backend/internal/store/dbtools"
)

// TestNonSiteConfNamesContainLanding 落地块文件名在 site-mgmt 面板自有配置
// 名集合内（D-19①/D-23：不进站点列表、不参与存量证书识别；db-tools 侧测试
// 锁定，两侧任一改名即红）。
func TestNonSiteConfNamesContainLanding(t *testing.T) {
	found := false
	for _, n := range sitemgmtsvc.NonSiteConfNames {
		if n == ToolLandingConfName {
			found = true
		}
	}
	if !found {
		t.Fatalf("NON_SITE_CONF_NAMES = %v, 须含 ToolLandingConfName=%q（D-19① 测试锁定）",
			sitemgmtsvc.NonSiteConfNames, ToolLandingConfName)
	}
}

// TestCanonicalLoopbackForms 规范回环地址形态锁定（D-27① 收窄）：gate
// proxy_pass 与 signon 回调均不带入口前缀；EntryPath 只出现在 SignonURL。
func TestCanonicalLoopbackForms(t *testing.T) {
	pa := PanelAccess{BindDomain: "p.test", ListenHost: "127.0.0.1", ListenPort: 8687, EntryPath: "/ent"}
	if got := canonicalGatePass(pa); got != "proxy_pass http://127.0.0.1:8687/dbtool/gate/verify;" {
		t.Fatalf("canonicalGatePass = %q", got)
	}
	if got := canonicalSignonVerify(pa); got != "http://127.0.0.1:8687/dbtool/signon/verify" {
		t.Fatalf("canonicalSignonVerify = %q", got)
	}
	pa.HTTPSEnabled = true
	if !strings.HasPrefix(canonicalGatePass(pa), "proxy_pass https://") {
		t.Fatalf("TLS 面板 scheme 应跟随: %q", canonicalGatePass(pa))
	}
	// SignonURL 前缀含入口路径（唯一随入口比对项）。
	if got := reopenPrefix(pa); got != "/ent/dbtool/access/reopen?instanceId=" {
		t.Fatalf("reopenPrefix = %q", got)
	}
	pa.EntryPath = ""
	if got := reopenPrefix(pa); got != "/dbtool/access/reopen?instanceId=" {
		t.Fatalf("入口关闭 reopenPrefix = %q", got)
	}
}

// TestLegacyLoopbackMigrationHook 旧装机迁移（D-27③⑥）：安装后把 gate span
// 篡改为带旧入口前缀的旧形态 →
// OnEntryPathChanged 钩子（启动自愈同通道）→ gate span/signon.php/config.inc.php
// 全部迁到规范路径；一致项零写入（再次触发零 ConfigApply）。
func TestLegacyLoopbackMigrationHook(t *testing.T) {
	f := autoLandingFakes()
	svc, _ := newTestService(t, f)
	ctx := context.Background()
	installAutoTool(t, svc, storedbt.ToolPHPMyAdmin, nil)

	conf := f.pipeline.files[testLandingConf]
	// 模拟 v1.8 及之前装机形态：gate 回环地址带入口前缀、scheme 过期。
	legacy := strings.Replace(conf,
		"proxy_pass http://127.0.0.1:8687/dbtool/gate/verify;",
		"proxy_pass http://127.0.0.1:8687/old-ent/dbtool/gate/verify;", 1)
	if legacy == conf {
		t.Fatalf("旧形态注入失败（模板已为规范路径？）")
	}
	f.pipeline.files[testLandingConf] = legacy
	f.nginx.files[testLandingConf] = legacy

	// 入口同时被重新生成为 /new-ent（PanelAccess 实时读将看到新前缀——
	// SignonURL 前缀须跟随）。
	f.panel.pa.EntryPath = "/new-ent"
	// 钩子触发（enabled=true, entryPath=当前值——载荷仅供参考，重写以
	// PanelAccess 实时读为准）。
	svc.OnEntryPathChanged(ctx, true, "")

	migrated := f.pipeline.files[testLandingConf]
	if !strings.Contains(migrated, canonicalGatePass(f.panel.pa)) {
		t.Fatalf("迁移后 gate span 仍非规范回环地址:\n%s", migrated)
	}
	if strings.Contains(migrated, "/old-ent/dbtool/gate/verify") {
		t.Fatalf("旧前缀回环地址残留:\n%s", migrated)
	}
	if !hasMarker(migrated, markerKeyGate) || !strings.Contains(migrated, "location = /dbtool-gate-internal") {
		t.Fatalf("gate 标记 span 结构被破坏:\n%s", migrated)
	}
	// 工具 location 注入字节不动（phpmyadmin span 仍在）。
	if !hasMarker(migrated, storedbt.ToolPHPMyAdmin) {
		t.Fatal("工具 location span 不应被重写移除")
	}
	// phpMyAdmin 文件迁到规范形态：signon.php 回调、config.inc.php SignonURL 前缀。
	dir := svc.phpMyAdminDir()
	signon, err := svc.deploy.ReadFile(filepath.Join(dir, "signon.php"))
	if err != nil || !strings.Contains(string(signon), canonicalSignonVerify(f.panel.pa)) {
		t.Fatalf("signon.php 未迁到规范回调: err=%v", err)
	}
	cfg, err := svc.deploy.ReadFile(filepath.Join(dir, "config.inc.php"))
	if err != nil || !strings.Contains(string(cfg), reopenPrefix(f.panel.pa)) {
		t.Fatalf("config.inc.php SignonURL 未跟随当前入口路径: err=%v", err)
	}
	if !phpSingleQuoteBalance(string(signon)) || !phpSingleQuoteBalance(string(cfg)) {
		t.Fatal("重渲染文件单引号未配平")
	}
	// 幂等：再次触发零写（pipeline applies 不再增长）。
	appliesBefore := len(f.pipeline.applies)
	svc.OnEntryPathChanged(ctx, true, "")
	if after := len(f.pipeline.applies); after != appliesBefore {
		t.Fatalf("一致态再次触发 ConfigApply %d → %d, want 零写入", appliesBefore, after)
	}
}

// TestEntryPathStaleProjection tool/list entryPathStale 投影（D-27⑨ 收窄语义）：
// 未装=null；gate 回环旧形态=true；迁移后=false。
func TestEntryPathStaleProjection(t *testing.T) {
	f := autoLandingFakes()
	svc, _ := newTestService(t, f)
	ctx := context.Background()
	installAutoTool(t, svc, storedbt.ToolPHPMyAdmin, nil)
	f.panel.pa.EntryPath = "/ent" // 入口已变更（烘焙值≠当前）→ SignonURL 过期

	list, err := svc.ToolList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var stale *bool
	for _, it := range list.Items {
		if it.ToolType == storedbt.ToolPHPMyAdmin {
			stale = it.EntryPathStale
		}
	}
	if stale == nil || !*stale {
		t.Fatalf("入口变更后 entryPathStale = %v, want true", stale)
	}
	// 打开一次（惰性校正）→ 投影回 false。
	if _, err := svc.Open(ctx, testActor(), storedbt.ToolPHPMyAdmin, ptrInt64(9), "panel.example.test"); err != nil {
		t.Fatal(err)
	}
	list, err = svc.ToolList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range list.Items {
		if it.ToolType == storedbt.ToolPHPMyAdmin && (it.EntryPathStale == nil || *it.EntryPathStale) {
			t.Fatalf("惰性校正后 entryPathStale = %v, want false", it.EntryPathStale)
		}
	}
}

// TestCredentialLazyRefreshOnOpen mongo_express 惰性刷新（D-28③）：安装写点
// 登记 t1 → 改密（更新时间前进 t2+新密码）→ tool/list credentialStale=true
// （比对不刷新）→ open 触发刷新 → 单元重写（新 MongoURL、口令不变）+
// cred_synced_at 回写 t2 + 审计 trigger=lazy → credentialStale=false。
func TestCredentialLazyRefreshOnOpen(t *testing.T) {
	f := autoLandingFakes()
	svc, store := newTestService(t, f)
	ctx := context.Background()
	t1, t2 := "2026-12-01T00:00:00Z", "2026-12-01T08:00:00Z"
	f.creds.ready[7] = ReadyInfo{Ready: true, Engine: "mongodb", CredentialsUpdatedAt: &t1}
	inst := int64(7)
	installAutoTool(t, svc, storedbt.ToolMongoExpress, &inst)

	archive, err := store.Tool().GetByType(ctx, storedbt.ToolMongoExpress)
	if err != nil || archive == nil || archive.CredSyncedAt == nil || *archive.CredSyncedAt != t1 {
		t.Fatalf("安装落档 cred_synced_at = %v err=%v, want %q（I-16 安装写点）",
			archiveCredSynced(archive), err, t1)
	}
	list, err := svc.ToolList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range list.Items {
		if it.ToolType == storedbt.ToolMongoExpress && (it.CredentialStale == nil || *it.CredentialStale) {
			t.Fatalf("同步态 credentialStale = %v, want false", it.CredentialStale)
		}
	}
	// 实例改密（模拟 database-mgmt 登录信息变更：更新时间前进 + 新密码）。
	f.creds.ready[7] = ReadyInfo{Ready: true, Engine: "mongodb", CredentialsUpdatedAt: &t2}
	f.creds.creds[inst] = ToolCreds{Username: "root", Password: "new-pass", Host: "127.0.0.1", Port: 27017, Engine: "mongodb"}

	list, err = svc.ToolList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var stale *bool
	for _, it := range list.Items {
		if it.ToolType == storedbt.ToolMongoExpress {
			stale = it.CredentialStale
		}
	}
	if stale == nil || !*stale {
		t.Fatalf("改密后 credentialStale = %v, want true（比对不刷新）", stale)
	}
	if _, err := svc.Open(ctx, testActor(), storedbt.ToolMongoExpress, nil, "10.0.0.5"); err != nil {
		t.Fatalf("open: %v", err)
	}
	// 单元重写为新连接串、basic auth 口令保持不变。
	unit, err := svc.deploy.ReadFile(MongoExpressUnitPath)
	if err != nil {
		t.Fatalf("单元读取: %v", err)
	}
	if !strings.Contains(string(unit), "new-pass") {
		t.Fatalf("单元未写入新连接串:\n%s", unit)
	}
	var cj toolCredJSON
	if err := svc.decryptToolCreds(archive.CredCipher, &cj); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(unit), cj.BasicAuthPassword) {
		t.Fatalf("basic auth 口令应保持不变:\n%s", unit)
	}
	// cred_synced_at 回写为该次读取到的更新时间（I-16）。
	updated, err := store.Tool().GetByType(ctx, storedbt.ToolMongoExpress)
	if err != nil || updated == nil || updated.CredSyncedAt == nil || *updated.CredSyncedAt != t2 {
		t.Fatalf("cred_synced_at 未回写: %v err=%v, want %q", archiveCredSynced(updated), err, t2)
	}
	// 审计（同事务落库，R-03/I-16）：trigger=lazy、source=web。
	entries, _, aerr := store.Audit().Search(ctx, auditConditionAction(AuditActionCredentialRefreshed), 0, 10)
	if aerr != nil || len(entries) != 1 {
		t.Fatalf("dbt_credential_refreshed 审计行 = %d err=%v, want 1", len(entries), aerr)
	}
	if entries[0].Source != audit.SourceWeb {
		t.Fatalf("惰性触发 source = %q, want web", entries[0].Source)
	}
	if entries[0].Detail == nil || !strings.Contains(*entries[0].Detail, credTriggerLazy) {
		t.Fatalf("审计 detail = %v, want trigger=lazy", entries[0].Detail)
	}
	// credentialStale 转 false。
	list, err = svc.ToolList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range list.Items {
		if it.ToolType == storedbt.ToolMongoExpress && (it.CredentialStale == nil || *it.CredentialStale) {
			t.Fatalf("刷新后 credentialStale = %v, want false", it.CredentialStale)
		}
	}
}

func archiveCredSynced(a *storedbt.Tool) *string {
	if a == nil {
		return nil
	}
	return a.CredSyncedAt
}

// TestCredentialChangeSubscriber 订阅方（D-28①）：目标实例匹配 → 刷新；非
// 匹配/未装 → nil 无动作。
func TestCredentialChangeSubscriber(t *testing.T) {
	f := autoLandingFakes()
	svc, _ := newTestService(t, f)
	ctx := context.Background()
	t1 := "2026-12-01T00:00:00Z"
	f.creds.ready[7] = ReadyInfo{Ready: true, Engine: "mongodb", CredentialsUpdatedAt: &t1}
	inst := int64(7)
	installAutoTool(t, svc, storedbt.ToolMongoExpress, &inst)
	// 未改密直接通知（幂等——重复提交同一登录信息语义）。
	if err := svc.OnInstanceCredentialsChanged(ctx, 7); err != nil {
		t.Fatalf("匹配实例通知: %v", err)
	}
	// 非目标实例 → nil。
	if err := svc.OnInstanceCredentialsChanged(ctx, 42); err != nil {
		t.Fatalf("非目标实例: %v", err)
	}
	// phpmyadmin 未装不影响。
	if err := svc.OnInstanceCredentialsChanged(ctx, 9); err != nil {
		t.Fatalf("未装形态: %v", err)
	}
}

// TestLandingWriteDirViaManagedWriteDir 落地块目录经 site-mgmt ManagedWriteDir
// 择定（D-19① 修订）：供给目录优先（sites-enabled），不再直接 FirstWritableDir。
func TestLandingWriteDirViaManagedWriteDir(t *testing.T) {
	f := autoLandingFakes()
	f.pipeline.writeDirs = []string{"/etc/nginx/sites-enabled"}
	svc, _ := newTestService(t, f)
	ctx := context.Background()
	path, err := svc.landingConfPath(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.ToSlash(filepath.Join("/etc/nginx/sites-enabled", ToolLandingConfName))
	if got := filepath.ToSlash(path); got != want {
		t.Fatalf("landingConfPath = %s, want %s（ManagedWriteDir 择定）", got, want)
	}
}

// TestLandingLoadedProjection landingLoaded 投影（D-19⑨）：自动块文件在
// include 链内=true；不在=false；非自动块/主配置不可读=null。
func TestLandingLoadedProjection(t *testing.T) {
	// 真实文件 include 链（nginxx.ResolveIncludes OSConfFS）。
	root := t.TempDir()
	confD := filepath.Join(root, "conf.d")
	if err := os.MkdirAll(confD, 0o755); err != nil {
		t.Fatal(err)
	}
	mainConf := filepath.Join(root, "nginx.conf")
	if err := os.WriteFile(mainConf, []byte("events {}\nhttp {\n    include conf.d/*.conf;\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loadedFile := filepath.Join(confD, ToolLandingConfName)
	if err := os.WriteFile(loadedFile, []byte(renderLandingConf("", landingTLS{})), 0o644); err != nil {
		t.Fatal(err)
	}
	f := autoLandingFakes()
	f.nginx.confRoot = root
	svc, _ := newTestService(t, f)

	auto := &siteRef{File: loadedFile, AutoCreated: true, Port: ToolLandingPort}
	if got := svc.landingLoadedPtr(auto); got == nil || !*got {
		t.Fatalf("已加载自动块 landingLoaded = %v, want true", got)
	}
	stray := &siteRef{File: filepath.Join(root, "elsewhere.conf"), AutoCreated: true}
	if got := svc.landingLoadedPtr(stray); got == nil || *got {
		t.Fatalf("未加载自动块 landingLoaded = %v, want false", got)
	}
	existing := &siteRef{File: loadedFile, AutoCreated: false}
	if got := svc.landingLoadedPtr(existing); got != nil {
		t.Fatalf("非自动块 landingLoaded = %v, want null", got)
	}
	if got := svc.landingLoadedPtr(nil); got != nil {
		t.Fatalf("未装 landingLoaded = %v, want null", got)
	}
	// 主配置不可读 → unknown 结论 → null（不下结论）。
	f2 := autoLandingFakes()
	f2.nginx.confRoot = filepath.Join(root, "missing")
	svc2, _ := newTestService(t, f2)
	if got := svc2.landingLoadedPtr(auto); got != nil {
		t.Fatalf("unknown 结论 landingLoaded = %v, want null", got)
	}
}

// TestResolveIncludesLandingSmoke include 链对落地块文件的 FileLoaded 判定
// 与 site-mgmt 同源（nginxx 共享适配器；防两侧检测分叉）。
func TestResolveIncludesLandingSmoke(t *testing.T) {
	root := t.TempDir()
	confD := filepath.Join(root, "conf.d")
	if err := os.MkdirAll(confD, 0o755); err != nil {
		t.Fatal(err)
	}
	mainConf := filepath.Join(root, "nginx.conf")
	if err := os.WriteFile(mainConf, []byte("events {}\nhttp {\n    include conf.d/*.conf;\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	landing := filepath.Join(confD, ToolLandingConfName)
	if err := os.WriteFile(landing, []byte(renderLandingConf("", landingTLS{})), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := nginxx.ResolveIncludes(nginxx.OSConfFS{}, mainConf, nginxx.DefaultResolveOptions())
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != nginxx.CoverageOK {
		t.Fatalf("include 链状态 = %s, want ok", report.Status)
	}
	if !nginxx.FileLoaded(&report, landing) {
		t.Fatalf("落地块文件应被识别为已加载")
	}
}
