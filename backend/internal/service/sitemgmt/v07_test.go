package sitemgmt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	"github.com/dougong/dougong/backend/internal/service/fileman"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

// ---- v0.7 增量测试（api-site-mgmt.md v3.1 D-22~D-27）----
// include 覆盖检测 / ManagedWriteDir / 站点来源 / 删除与移出管理 / 安全响应头 /
// 证书扫描排除落地块 / HTTP-01 候选限定。路径断言经 filepath.ToSlash 归一。

// fakeTrash TrashIntake 替身：记录请求、可注入预检/执行错误。
type fakeTrash struct {
	checkErr error
	trashErr error
	calls    []fileman.TrashDirectoryRequest
	checks   []string
}

func (f *fakeTrash) CheckTrashable(_ context.Context, dirPath string) error {
	f.checks = append(f.checks, dirPath)
	return f.checkErr
}

func (f *fakeTrash) TrashDirectory(_ context.Context, req fileman.TrashDirectoryRequest) (*fileman.TrashDirectoryResult, error) {
	f.calls = append(f.calls, req)
	if f.trashErr != nil {
		return nil, f.trashErr
	}
	p := req.DirPath
	id := int64(5 + len(f.calls))
	size := int64(1024)
	return &fileman.TrashDirectoryResult{TrashID: id, OriginalPath: p, Size: size}, nil
}

// newEnvWithTrash 带回收站替身的测试环境（其余同 newEnv）。
func newEnvWithTrash(t *testing.T, ft *fakeTrash) *testEnv {
	t.Helper()
	env := newEnv(t)
	env.svc.trash = ft
	return env
}

// writeMainConf 写入主配置（D-22 结论 ok 的前提；include 相对路径按主配置
// 所在目录解析——与生产 nginx.conf 同形）。
func (e *testEnv) writeMainConf(t *testing.T, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(e.gw.root, "nginx.conf"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

const mainConfSitesEnabled = "http {\n    include sites-enabled/*.conf;\n}\n"

// panelSite 面板创建站点（static 模板）配置体：首两行=面板标记+空行（D-24）。
func panelSite(root string) string {
	return SiteMarkerPrefix + " type=static\n\n" +
		"server {\n    listen 80;\n    server_name app.example.com;\n    root " + root + ";\n}\n"
}

// ---- D-22 ManagedWriteDir 与 coverage ----

// 结论 ok：候选=被加载且可写的惯例目录（sites-enabled），既有优先级不回退；
// 主配置只加载 conf.d 时写入目录切换到 conf.d（实机事故形态）。
func TestManagedWriteDirSelection(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	// 未写 nginx.conf → unknown：回退 FirstWritableDir（既有行为）+ fallback。
	dir, fallback, err := env.svc.ManagedWriteDir(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(filepath.ToSlash(dir), "/sites-enabled") || !fallback {
		t.Fatalf("unknown 回退 = %s (fallback=%v), want sites-enabled + true", filepath.ToSlash(dir), fallback)
	}
	// ok：主配置加载 sites-enabled → 写入 sites-enabled，不回退。
	env.writeMainConf(t, mainConfSitesEnabled)
	dir, fallback, err = env.svc.ManagedWriteDir(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(filepath.ToSlash(dir), "/sites-enabled") || fallback {
		t.Fatalf("ok 择定 = %s (fallback=%v), want sites-enabled + false", filepath.ToSlash(dir), fallback)
	}
	// ok 但主配置只 include conf.d/*.conf：写入目录切换到 conf.d（被加载目录）。
	env.writeMainConf(t, "http {\n    include conf.d/*.conf;\n}\n")
	dir, fallback, err = env.svc.ManagedWriteDir(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(filepath.ToSlash(dir), "/conf.d") || fallback {
		t.Fatalf("仅 conf.d 被加载时择定 = %s, want conf.d", filepath.ToSlash(dir))
	}
	// ok 且无候选（惯例目录均未被加载）→ SITE_020。
	env.writeMainConf(t, "http {\n    include custom.d/*.conf;\n}\n")
	if err := os.MkdirAll(filepath.Join(env.gw.root, "custom.d"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, _, err = env.svc.ManagedWriteDir(ctx)
	wantSymbol(t, err, "SITE_020")
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatal("errcode 期望失败")
	}
	data, ok := ec.Data().(NoWritableDirData)
	if !ok || data.MainConf == "" || len(data.Dirs) != len(ScanDirNames) {
		t.Fatalf("SITE_020 data = %+v", ec.Data())
	}
}

// site/list 的 coverage 与 loaded 标记（nginx 二进制不可用时 coverage 照常）。
func TestSiteListCoverageAndLoaded(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	env.writeConf(t, "sites-enabled", "a.conf",
		"server {\n    listen 80;\n    server_name app.example.com;\n}\n")
	env.writeConf(t, "conf.d", "b.conf",
		"server {\n    listen 8080;\n    server_name other.example.com;\n}\n")
	// unknown（无主配置）：loaded=null 不虚构、fallback=true。
	data, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if data.Coverage.Status != CoverageStatusUnknown || !data.Coverage.Fallback || data.Coverage.Reason == nil {
		t.Fatalf("coverage = %+v, want unknown + fallback + reason", data.Coverage)
	}
	if data.Coverage.WritableDir == nil {
		t.Fatalf("unknown 回退后 writableDir 应非空")
	}
	for _, it := range data.Items {
		if it.Loaded != nil {
			t.Fatalf("unknown 结论下 loaded 应为 null，got %v", *it.Loaded)
		}
	}
	if len(data.UnmanagedItems) != 0 {
		t.Fatalf("unmanagedItems 应为空数组")
	}
	// ok：主配置只加载 sites-enabled → a.conf loaded=true、b.conf loaded=false。
	env.writeMainConf(t, mainConfSitesEnabled)
	data, err = env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if data.Coverage.Status != CoverageStatusOK || data.Coverage.Reason != nil || data.Coverage.Fallback {
		t.Fatalf("coverage = %+v, want ok", data.Coverage)
	}
	if !strings.HasSuffix(filepath.ToSlash(data.Coverage.MainConf), "/nginx.conf") {
		t.Fatalf("coverage.mainConf = %s", data.Coverage.MainConf)
	}
	byName := map[string]SiteItem{}
	for _, it := range data.Items {
		byName[it.ServerNames[0]] = it
	}
	if it := byName["app.example.com"]; it.Loaded == nil || !*it.Loaded {
		t.Fatalf("sites-enabled 站点应 loaded=true: %+v", it.Loaded)
	}
	if it := byName["other.example.com"]; it.Loaded == nil || *it.Loaded {
		t.Fatalf("conf.d 未加载站点应 loaded=false: %+v", it.Loaded)
	}
	// nginx 不可用：items 空、coverage 照常返回。
	env.gw.availErr = errors.New("no nginx")
	data, err = env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Items) != 0 || data.Coverage.Status != CoverageStatusOK {
		t.Fatalf("nginx 不可用时 items=%d coverage=%+v", len(data.Items), data.Coverage)
	}
}

// ---- D-24 站点来源与面板标记 ----

func TestSiteOriginResolution(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	www := filepath.Join(t.TempDir(), "www", "app")
	// ① 标记行 → panel + siteType。
	env.writeConf(t, "sites-enabled", "a.conf", "server {\n    listen 80;\n    server_name app.example.com;\n}\n")
	p := env.writeConf(t, "sites-enabled", "dougong-app.example.com.conf", panelSite(www))
	tree := nginxx.Parse(readConf(t, p))
	blk := nginxx.ExtractServers(tree)[0]
	o := resolveOrigin(&SiteEntry{File: p, Tree: tree, Block: blk})
	if o.Origin != SiteOriginPanel || o.Legacy || o.SiteType == nil || *o.SiteType != SiteTypeStatic {
		t.Fatalf("标记行 origin = %+v", o)
	}
	// ② dougong- 前缀无标记 → panel legacy。
	p2 := env.writeConf(t, "conf.d", "dougong-old.example.com.conf",
		"server {\n    listen 80;\n    server_name old.example.com;\n}\n")
	o2 := resolveOrigin(&SiteEntry{File: p2, Tree: nginxx.Parse(readConf(t, p2)), Block: nginxx.ExtractServers(nginxx.Parse(readConf(t, p2)))[0]})
	if o2.Origin != SiteOriginPanel || !o2.Legacy || o2.SiteType != nil {
		t.Fatalf("旧版建站 origin = %+v", o2)
	}
	// ③ 其余 → existing（文件名与内容均无标记/前缀）。
	plainContent := "server {\n    listen 80;\n    server_name app.example.com;\n}\n"
	tree3 := nginxx.Parse(plainContent)
	o3 := resolveOrigin(&SiteEntry{File: filepath.Join(env.gw.PriorityDirs()[0], "a.conf"),
		Tree: tree3, Block: nginxx.ExtractServers(tree3)[0]})
	if o3.Origin != SiteOriginExisting || o3.Legacy {
		t.Fatalf("存量导入 origin = %+v", o3)
	}
	// 非法/缺失 type → siteType=null。
	p4 := env.writeConf(t, "conf.d", "dougong-bad.conf",
		SiteMarkerPrefix+" type=nope\n\nserver {\n    listen 80;\n}\n")
	o4 := resolveOrigin(&SiteEntry{File: p4, Tree: nginxx.Parse(readConf(t, p4)), Block: nginxx.ExtractServers(nginxx.Parse(readConf(t, p4)))[0]})
	if o4.Origin != SiteOriginPanel || o4.SiteType != nil {
		t.Fatalf("非法 type origin = %+v", o4)
	}
	// 停用块内标记行同样成立（整块被注释）。
	disabled := SiteMarkerPrefix + " type=static\n\n" +
		"# server {\n#     listen 80;\n#     server_name off.example.com;\n# }\n"
	p5 := env.writeConf(t, "conf.d", "dougong-off.conf", disabled)
	o5 := resolveOrigin(&SiteEntry{File: p5, Tree: nginxx.Parse(readConf(t, p5)), Block: nginxx.ExtractServers(nginxx.Parse(readConf(t, p5)))[0]})
	if o5.Origin != SiteOriginPanel {
		t.Fatalf("停用态标记 origin = %+v", o5)
	}
	// create 产物带标记（首两行=标记+空行）。
	data, err := env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeReverseProx, ServerNames: []string{"rev.example.com"},
		Listen: "80", Upstream: "http://127.0.0.1:9000",
	})
	if err != nil {
		t.Fatal(err)
	}
	content := readConf(t, data.SourceFile)
	lines := strings.Split(content, "\n")
	if lines[0] != SiteMarkerPrefix+" type=reverse_proxy" || lines[1] != "" {
		t.Fatalf("建站产物首两行 = %q / %q", lines[0], lines[1])
	}
	if data.SourceDir == "" {
		t.Fatalf("create 响应缺 sourceDir")
	}
}

// ---- D-25 removePipeline ----

// nginx -t 失败：删除管线自动恢复写前内容（SITE_003，diff=全量 `-` 行）。
func TestRemovePipelineRestoresOnTestFail(t *testing.T) {
	env := newEnv(t)
	env.gw.testOK = false
	f := env.writeConf(t, "sites-enabled", "dougong-app.conf",
		"server {\n    listen 80;\n    server_name app.example.com;\n}\n")
	orig := readConf(t, f)
	_, err := env.svc.removePipeline(context.Background(), f)
	wantSymbol(t, err, "SITE_003")
	if readConf(t, f) != orig {
		t.Fatalf("nginx -t 失败后配置未恢复")
	}
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatal("errcode 期望失败")
	}
	if d, ok := ec.Data().(SiteErrorData); !ok || !strings.Contains(d.Diff, "-server {") {
		t.Fatalf("SITE_003 diff = %+v", ec.Data())
	}
}

// ---- D-25 站点删除 ----

// 快乐路径：守卫 → removePipeline → 清键 → reload → TrashDirectory → 审计。
func TestDeleteSiteHappyPath(t *testing.T) {
	ft := &fakeTrash{}
	env := newEnvWithTrash(t, ft)
	ctx := context.Background()
	www := filepath.Join(t.TempDir(), "www", "app")
	if err := os.MkdirAll(www, 0o755); err != nil {
		t.Fatal(err)
	}
	env.writeConf(t, "sites-enabled", "dougong-app.example.com.conf", panelSite(www))
	env.writeMainConf(t, mainConfSitesEnabled)

	data, err := env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: "", TrashRoot: true})
	if err == nil {
		t.Fatal("空 siteId 应被 SITE_001 拒绝")
	}
	wantSymbol(t, err, "SITE_001")

	siteID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "dougong-app.example.com.conf"), 0)
	data, err = env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: siteID, TrashRoot: true})
	if err != nil {
		t.Fatal(err)
	}
	if !data.RootTrashed || data.TrashID == nil || *data.TrashID != 6 || data.Reloaded != true {
		t.Fatalf("delete data = %+v", data)
	}
	if data.TrashOriginalPath == nil || filepath.ToSlash(*data.TrashOriginalPath) != filepath.ToSlash(www) {
		t.Fatalf("trashOriginalPath = %v", data.TrashOriginalPath)
	}
	if data.TrashSize == nil || *data.TrashSize != 1024 {
		t.Fatalf("trashSize = %v", data.TrashSize)
	}
	if _, statErr := os.Stat(filepath.Join(env.gw.PriorityDirs()[0], "dougong-app.example.com.conf")); !os.IsNotExist(statErr) {
		t.Fatalf("配置文件未删除")
	}
	// 快照留存（删除前配置快照）。
	bucket := filepath.Join(env.dataDir, BackupDirName, "dougong-app.example.com.conf")
	entries, _ := os.ReadDir(bucket)
	if len(entries) != 1 {
		t.Fatalf("conf.backup 快照 = %d 份, want 1", len(entries))
	}
	// TrashIntake 请求字段（DirPath=root / Source=site_mgmt / SourceRef=主域名 / Actor）。
	if len(ft.calls) != 1 {
		t.Fatalf("TrashDirectory 调用 = %d, want 1", len(ft.calls))
	}
	call := ft.calls[0]
	if filepath.ToSlash(call.DirPath) != filepath.ToSlash(www) || call.Source != fileman.TrashSourceSiteMgmt ||
		call.SourceRef != "app.example.com" || call.Actor == nil || call.Actor.Username != adminActorName {
		t.Fatalf("TrashDirectory req = %+v", call)
	}
	// 审计：site_deleted detail 含 trashOriginalPath（固定字段）与 reload=ok。
	found := false
	for _, e := range env.rec.snapshot() {
		if e.Action == AuditActionSiteDeleted {
			found = true
			d, ok := e.Detail.(map[string]any)
			if !ok {
				t.Fatalf("site_deleted detail = %T", e.Detail)
			}
			if d["trashOriginalPath"] == nil || d["reload"] != "ok" || d["rootTrashed"] != true {
				t.Fatalf("site_deleted detail = %+v", d)
			}
		}
	}
	if !found {
		t.Fatalf("缺 site_deleted 审计")
	}
	// 删除后列表与 nginx 实况一致（条目消失）。
	lst, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(lst.Items) != 0 {
		t.Fatalf("删除后列表应空: %+v", lst.Items)
	}
}

// 移入回收站失败：站点删除成立、目录留原位、warnings 带原因（不回滚配置）。
func TestDeleteSiteTrashFailureWarning(t *testing.T) {
	ft := &fakeTrash{trashErr: errcode.ErrFileDirNotTrashable.WithData(fileman.ReasonData{Reason: fileman.ReasonCrossDev})}
	env := newEnvWithTrash(t, ft)
	ctx := context.Background()
	www := filepath.Join(t.TempDir(), "www", "app")
	if err := os.MkdirAll(www, 0o755); err != nil {
		t.Fatal(err)
	}
	env.writeConf(t, "sites-enabled", "dougong-app.example.com.conf", panelSite(www))
	siteID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "dougong-app.example.com.conf"), 0)
	data, err := env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: siteID, TrashRoot: true})
	if err != nil {
		t.Fatalf("移入失败不应整体失败: %v", err)
	}
	if data.RootTrashed {
		t.Fatalf("rootTrashed 应为 false")
	}
	if len(data.Warnings) != 1 || data.Warnings[0].Kind != WarnRootTrashFailed ||
		!strings.Contains(data.Warnings[0].Message, "磁盘") {
		t.Fatalf("warnings = %+v", data.Warnings)
	}
	if _, statErr := os.Stat(www); statErr != nil {
		t.Fatalf("根目录应留在原位: %v", statErr)
	}
}

// reload 失败：配置已删除不回滚（SITE_004 + data 根目录未处理）。
func TestDeleteSiteReloadFailureKeepsRoot(t *testing.T) {
	ft := &fakeTrash{}
	env := newEnvWithTrash(t, ft)
	env.gw.reloadErr = errors.New("reload failed")
	ctx := context.Background()
	www := filepath.Join(t.TempDir(), "www", "app")
	if err := os.MkdirAll(www, 0o755); err != nil {
		t.Fatal(err)
	}
	env.writeConf(t, "sites-enabled", "dougong-app.example.com.conf", panelSite(www))
	siteID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "dougong-app.example.com.conf"), 0)
	data, err := env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: siteID, TrashRoot: true})
	wantSymbol(t, err, "SITE_004")
	if data == nil || data.RootTrashed || data.Reloaded || len(ft.calls) != 0 {
		t.Fatalf("SITE_004 data = %+v, trash 调用 = %d", data, len(ft.calls))
	}
	hasSkipped := false
	for _, w := range data.Warnings {
		if w.Kind == WarnRootTrashSkipped {
			hasSkipped = true
		}
	}
	if !hasSkipped {
		t.Fatalf("缺 root_trash_skipped 告警: %+v", data.Warnings)
	}
	if _, statErr := os.Stat(filepath.Join(env.gw.PriorityDirs()[0], "dougong-app.example.com.conf")); !os.IsNotExist(statErr) {
		t.Fatalf("配置应已删除（reload 失败不回滚）")
	}
	// 审计如实记录 reload=failed。
	for _, e := range env.rec.snapshot() {
		if e.Action == AuditActionSiteDeleted {
			d := e.Detail.(map[string]any)
			if d["reload"] != "failed" {
				t.Fatalf("审计 reload = %v, want failed", d["reload"])
			}
		}
	}
}

// 守卫：来源错配 SITE_016 / 文件含其他站点 SITE_017 / 共用根目录 SITE_018 /
// 根目录已存在性例外（not_exists 不拒绝、跳过并告警）。
func TestDeleteSiteGuards(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	www := filepath.Join(t.TempDir(), "www", "app")
	// 存量导入站点调用 delete → SITE_016。
	env.writeConf(t, "conf.d", "legacy.conf",
		"server {\n    listen 80;\n    server_name old.example.com;\n    root /srv/www/old;\n}\n")
	existingID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[1], "legacy.conf"), 0)
	_, err := env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: existingID})
	wantSymbol(t, err, "SITE_016")

	// 文件内含其他站点 → SITE_017。
	env.writeConf(t, "sites-enabled", "dougong-multi.conf",
		panelSite(www)+"server {\n    listen 8081;\n    server_name second.example.com;\n    root /srv/second;\n}\n")
	multiID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "dougong-multi.conf"), 0)
	_, err = env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: multiID})
	wantSymbol(t, err, "SITE_017")

	// 共用根目录（另一站点 root 相同）→ SITE_018 shared_root。
	env.writeConf(t, "sites-enabled", "dougong-app.example.com.conf", panelSite(www))
	env.writeConf(t, "conf.d", "twin.conf",
		"server {\n    listen 80;\n    server_name twin.example.com;\n    root "+www+";\n}\n")
	appID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "dougong-app.example.com.conf"), 0)
	_, err = env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: appID, TrashRoot: true})
	wantSymbol(t, err, "SITE_018")
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatal("errcode 期望失败")
	}
	if d, ok := ec.Data().(RootTrashData); !ok || d.Reason != RootReasonSharedRoot || d.Cause != "" {
		t.Fatalf("SITE_018 data = %+v", ec.Data())
	}
	// 无 root（反代站）→ SITE_018 no_root（trashRoot=true 时）。
	env.writeConf(t, "sites-enabled", "dougong-proxy.conf",
		SiteMarkerPrefix+" type=reverse_proxy\n\nserver {\n    listen 80;\n    server_name proxy.example.com;\n}\n")
	proxyID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "dougong-proxy.conf"), 0)
	_, err = env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: proxyID, TrashRoot: true})
	wantSymbol(t, err, "SITE_018")

	// 根目录不存在：trashRoot=true 不拒绝——跳过处理 + root_not_exists 告警。
	ft := &fakeTrash{checkErr: errcode.ErrFileEntryNotFound}
	env2 := newEnvWithTrash(t, ft)
	absent := filepath.Join(t.TempDir(), "www", "gone")
	env2.writeConf(t, "sites-enabled", "dougong-gone.conf", panelSite(absent))
	goneID := buildSiteID(filepath.Join(env2.gw.PriorityDirs()[0], "dougong-gone.conf"), 0)
	data, err := env2.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: goneID, TrashRoot: true})
	if err != nil {
		t.Fatalf("not_exists 不应拒绝: %v", err)
	}
	if data.RootTrashed || len(ft.calls) != 0 {
		t.Fatalf("not_exists 应跳过根目录处理: %+v calls=%d", data, len(ft.calls))
	}
	hasWarn := false
	for _, w := range data.Warnings {
		if w.Kind == WarnRootNotExists {
			hasWarn = true
		}
	}
	if !hasWarn {
		t.Fatalf("缺 root_not_exists 告警: %+v", data.Warnings)
	}
}

// ---- D-26 移出管理 / 重新纳入 ----

func TestUnmanageManageCycle(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	env.writeConf(t, "conf.d", "legacy.conf",
		"server {\n    listen 80;\n    server_name old.example.com;\n    root /srv/old;\n}\n")
	file := filepath.Join(env.gw.PriorityDirs()[1], "legacy.conf")
	existingID := buildSiteID(file, 0)

	// 面板创建站点调用 unmanage → SITE_016。
	env.writeConf(t, "sites-enabled", "dougong-app.conf",
		"server {\n    listen 80;\n    server_name app.example.com;\n}\n")
	panelID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "dougong-app.conf"), 0)
	_, err := env.svc.UnmanageSite(ctx, adminActor(), panelID)
	wantSymbol(t, err, "SITE_016")

	// 移出管理：登记 + 不改文件 + 清单随列表。
	ud, err := env.svc.UnmanageSite(ctx, adminActor(), existingID)
	if err != nil {
		t.Fatal(err)
	}
	if ud.ExclusionID == 0 || ud.SourceFile != file {
		t.Fatalf("unmanage data = %+v", ud)
	}
	if content := readConf(t, file); !strings.Contains(content, "old.example.com") {
		t.Fatalf("移出管理不得改文件")
	}
	lst, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(lst.Items) != 1 { // 仅剩 panel 站点
		t.Fatalf("移出后列表 items = %d, want 1", len(lst.Items))
	}
	if len(lst.UnmanagedItems) != 1 || lst.UnmanagedItems[0].ID != ud.ExclusionID ||
		lst.UnmanagedItems[0].ServerNames[0] != "old.example.com" {
		t.Fatalf("unmanagedItems = %+v", lst.UnmanagedItems)
	}
	// 详情/寻址：已移出站点视同不存在（SITE_002）。
	if _, err = env.svc.SiteDetail(ctx, existingID); err == nil {
		t.Fatalf("已移出站点应 SITE_002")
	}
	// 建站防重以全量为准：同域名同端口建站拒绝（SITE_005 unmanaged=true、
	// existingSiteId=null——v3.1）。
	newRoot := t.TempDir()
	_, err = env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeStatic, ServerNames: []string{"old.example.com"}, Listen: "80", Root: newRoot})
	wantSymbol(t, err, "SITE_005")
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatal("errcode 期望失败")
	}
	d, ok := ec.Data().(ExistingSiteData)
	if !ok || !d.Unmanaged || d.ExistingSiteID != nil {
		t.Fatalf("SITE_005 data = %+v", ec.Data())
	}
	// 幂等：重复移出成功、同一 exclusionId、不重复记审计。
	auditsBefore := countAudit(env.rec.snapshot(), AuditActionSiteUnmanaged)
	ud2, err := env.svc.UnmanageSite(ctx, adminActor(), existingID)
	if err != nil {
		t.Fatal(err)
	}
	if ud2.ExclusionID != ud.ExclusionID {
		t.Fatalf("重复移出 exclusionId 漂移: %d vs %d", ud2.ExclusionID, ud.ExclusionID)
	}
	if got := countAudit(env.rec.snapshot(), AuditActionSiteUnmanaged); got != auditsBefore {
		t.Fatalf("重复移出不应重复记审计")
	}
	// 重新纳入：站点回到列表；幂等第二次 restored=false。
	md, err := env.svc.ManageSite(ctx, adminActor(), SiteManageRequest{ID: ud.ExclusionID})
	if err != nil {
		t.Fatal(err)
	}
	if !md.Restored {
		t.Fatalf("首次 manage 应 restored=true")
	}
	if countAudit(env.rec.snapshot(), AuditActionSiteManaged) != 1 {
		t.Fatalf("site_managed 审计应恰一条")
	}
	lst2, _ := env.svc.ListSites(ctx, "")
	if len(lst2.Items) != 2 || len(lst2.UnmanagedItems) != 0 {
		t.Fatalf("重新纳入后列表 = %d items / %d unmanaged", len(lst2.Items), len(lst2.UnmanagedItems))
	}
	md2, err := env.svc.ManageSite(ctx, adminActor(), SiteManageRequest{ID: ud.ExclusionID})
	if err != nil || md2.Restored {
		t.Fatalf("幂等 manage = %+v err=%v", md2, err)
	}
	if countAudit(env.rec.snapshot(), AuditActionSiteManaged) != 1 {
		t.Fatalf("restored=false 不记审计")
	}
}

// 证书守卫（统一判据，与 remove-preview deployedCerts 同一函数）：ssl_cert
// 命中 acme storage_path，或 deploy_prev_refs 含本站点键——任一命中 SITE_019。
func TestUnmanageBlockedByDeployedCert(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	storage := filepath.Join(env.dataDir, "certs", "app.example.com-fullchain.pem")
	// ① ssl_cert 命中 storage_path。
	env.writeConf(t, "conf.d", "legacy.conf",
		"server {\n    listen 443 ssl;\n    server_name old.example.com;\n    ssl_certificate "+storage+";\n}\n")
	existingID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[1], "legacy.conf"), 0)
	if _, err := env.svc.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "app.example.com", Domains: []string{"app.example.com"},
		Source: storesitemgmt.SourceAcme, Status: storesitemgmt.StatusValid,
		Challenge: strptr("http_01"), StoragePath: &storage,
	}); err != nil {
		t.Fatal(err)
	}
	_, err := env.svc.UnmanageSite(ctx, adminActor(), existingID)
	wantSymbol(t, err, "SITE_019")
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatal("errcode 期望失败")
	}
	if d, ok := ec.Data().(CertDeployedData); !ok || len(d.Certs) != 1 || d.Certs[0].PrimaryDomain != "app.example.com" {
		t.Fatalf("SITE_019 data = %+v", ec.Data())
	}
	// ② 引用已手工改走、但 deploy_prev_refs 仍含本站点键 → 同判据命中。
	env.writeConf(t, "conf.d", "legacy.conf",
		"server {\n    listen 443 ssl;\n    server_name old.example.com;\n    ssl_certificate /etc/nginx/ssl/hand.pem;\n}\n")
	if err := env.svc.store.Cert().SetDeployPrevRef(ctx, 1, existingID,
		storesitemgmt.DeployRef{Cert: storage, Key: storage}); err != nil {
		t.Fatal(err)
	}
	_, err = env.svc.UnmanageSite(ctx, adminActor(), existingID)
	wantSymbol(t, err, "SITE_019")
	// remove-preview 的 deployedCerts 与执行守卫同一结论。
	prev, err := env.svc.RemovePreview(ctx, existingID)
	if err != nil {
		t.Fatal(err)
	}
	if len(prev.DeployedCerts) != 1 || !prev.UnmanageBlocked {
		t.Fatalf("remove-preview deployedCerts = %+v", prev.DeployedCerts)
	}
	// 解除后放行。
	if err := env.svc.store.Cert().ClearDeployPrevRef(ctx, 1, existingID); err != nil {
		t.Fatal(err)
	}
	ud, err := env.svc.UnmanageSite(ctx, adminActor(), existingID)
	if err != nil {
		t.Fatal(err)
	}
	if ud.ExclusionID == 0 {
		t.Fatalf("解除后移出应成功: %+v", ud)
	}
}

func strptr(s string) *string { return &s }

func countAudit(entries []audit.Entry, action string) int {
	n := 0
	for _, e := range entries {
		if e.Action == action {
			n++
		}
	}
	return n
}

// ---- 修复回归（v0.7 冒烟）：nginx 缺席宿主机上 list 降级而非 INTERNAL ----

// noWritableGw 包裹 fakeNginx：全部惯例目录不可写（DirWritable=false、
// FirstWritableDir 无候选）——模拟配置目录只读 / 属主不符的宿主机。
type noWritableGw struct{ *fakeNginx }

func (g noWritableGw) DirWritable(string) bool { return false }

func (g noWritableGw) FirstWritableDir() (string, error) {
	return "", fmt.Errorf("nginxx: no writable config dir under %s", g.root)
}

// assertDegradeList 断言降级形态（api-site-mgmt.md §4.2.4：nginx 不可用 /
// 无可写目录 / 主配置不可读时 list 正常返回）：nginxAvailable=false、
// items=[]、coverage.status=unknown、reason 非空、writableDir=null、
// fallback=false（未择定任何目录）、dirs 恒为三个惯例目录的结论。
func assertDegradeList(t *testing.T, data *SiteListData) {
	t.Helper()
	if data.NginxAvailable {
		t.Fatal("nginxAvailable 应为 false")
	}
	if data.Items == nil || len(data.Items) != 0 {
		t.Fatalf("items = %+v, want 空数组", data.Items)
	}
	cov := data.Coverage
	if cov.Status != CoverageStatusUnknown {
		t.Fatalf("coverage.status = %s, want unknown", cov.Status)
	}
	if cov.Reason == nil || *cov.Reason == "" {
		t.Fatal("coverage.reason 应为自然语言原因")
	}
	if cov.WritableDir != nil {
		t.Fatalf("writableDir = %s, want null（无可用写入目录）", *cov.WritableDir)
	}
	if cov.Fallback {
		t.Fatal("fallback 应为 false（未回退择定任何目录）")
	}
	if len(cov.Dirs) != len(ScanDirNames) {
		t.Fatalf("coverage.dirs = %d 项, want %d", len(cov.Dirs), len(ScanDirNames))
	}
}

// TestListDegradesWhenNginxEnvUnavailable list 只读降级三情形（D-22 保守行为
// + I-06 空态非错误）：无配置目录（nginx 未装）/ 目录存在但不可写 / 主配置
// 不可读，list 均 err=nil 呈现空态；只有建站等写操作才报 SITE_020/SITE_012。
// 证书列表同场景保持只读可用。
func TestListDegradesWhenNginxEnvUnavailable(t *testing.T) {
	ctx := context.Background()

	// ① 无配置目录：惯例目录整体不存在 + nginx 二进制未检出（e2e 实机形态）。
	env := newEnv(t)
	for _, d := range env.gw.PriorityDirs() {
		if err := os.RemoveAll(d); err != nil {
			t.Fatal(err)
		}
	}
	env.gw.availErr = errors.New("nginx not found in PATH")
	data, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatalf("无配置目录时 list 不应失败: %v", err)
	}
	assertDegradeList(t, data)
	if cl, cerr := env.svc.CertList(ctx, "", ""); cerr != nil {
		t.Fatalf("同场景 cert/list 不应失败: %v", cerr)
	} else if cl.Items == nil || len(cl.Items) != 0 {
		t.Fatalf("cert/list items = %+v, want 空数组", cl.Items)
	}

	// ② 目录存在但不可写：写入目录择定全程无候选（回退探测亦失败）。
	env2 := newEnv(t)
	env2.gw.availErr = errors.New("nginx not found in PATH")
	env2.svc.gw = noWritableGw{env2.gw}
	data, err = env2.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatalf("目录不可写时 list 不应失败: %v", err)
	}
	assertDegradeList(t, data)

	// ③ 主配置不可读（nginx.conf 无法读取）叠加目录不可写：结论 unknown 且
	// reason 说明主配置不可读。
	env3 := newEnv(t)
	env3.gw.availErr = errors.New("nginx not found in PATH")
	env3.svc.gw = noWritableGw{env3.gw}
	if err := os.Mkdir(filepath.Join(env3.gw.root, "nginx.conf"), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err = env3.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatalf("主配置不可读时 list 不应失败: %v", err)
	}
	assertDegradeList(t, data)
}

// ---- A2 非站点配置排除（dougong-tools.conf）----

func TestCertScanSkipsToolsLanding(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	landing := filepath.Join(t.TempDir(), "ssl", "landing-cert.pem") // 平台无关（Linux 实跑无 /etc 写权限）
	if err := os.MkdirAll(filepath.Dir(landing), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(landing, []byte(genCertPEM(t, "panel.example.com",
		time.Now().Add(-24*time.Hour), time.Now().Add(24*time.Hour))), 0o644); err != nil {
		t.Fatal(err)
	}
	// 落地块文件（面板自有配置块）：不再被当作站点提取。
	env.writeConf(t, "sites-enabled", NonSiteConfNames[0],
		"server {\n    listen 2087;\n    server_name panel.example.com;\n    ssl_certificate "+landing+";\n}\n")
	lst, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(lst.Items) != 0 {
		t.Fatalf("面板自有配置块不应进站点列表: %+v", lst.Items)
	}
	// 存量证书识别不再为落地块导入影子行（迁移后新扫描零新增 imported 行）。
	rows, err := env.svc.store.Cert().List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("落地块证书不应被纳管: %+v", rows)
	}
	// 历史影子行（升级前误导入）：referencedSites 变空、可直接删除。
	if _, err := env.svc.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "panel.example.com", Domains: []string{"panel.example.com"},
		Source: storesitemgmt.SourceImported, Status: storesitemgmt.StatusValid,
		OriginPath: &landing,
	}); err != nil {
		t.Fatal(err)
	}
	cl, err := env.svc.CertList(ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cl.Items) != 1 || len(cl.Items[0].ReferencedSites) != 0 {
		t.Fatalf("影子行 referencedSites 应为空: %+v", cl.Items)
	}
	// 寻址：落地块内 siteId 视同不存在（SITE_002）。
	shadowID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], NonSiteConfNames[0]), 0)
	if _, err = env.svc.SiteDetail(ctx, shadowID); err == nil {
		t.Fatalf("落地块 siteId 应不可寻址")
	}
	// 建站防重以全量为准：与落地块同域名同端口建站仍被拒（fail-closed）。
	if _, err = env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeStatic, ServerNames: []string{"panel.example.com"}, Listen: "2087", Root: "/srv/x"}); err == nil {
		t.Fatalf("与落地块同域名同端口建站应被拒（全量防重）")
	}
	// 历史影子行可删（imported 删除语义：仅删行）。
	if _, err = env.svc.CertDelete(ctx, adminActor(), cl.Items[0].ID); err != nil {
		t.Fatalf("影子行删除失败: %v", err)
	}
}

// ---- remove-preview ----

func TestRemovePreviewFields(t *testing.T) {
	env := newEnvWithTrash(t, &fakeTrash{})
	ctx := context.Background()
	www := filepath.Join(t.TempDir(), "www", "app")
	env.writeConf(t, "sites-enabled", "dougong-app.example.com.conf", panelSite(www))
	appID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "dougong-app.example.com.conf"), 0)
	prev, err := env.svc.RemovePreview(ctx, appID)
	if err != nil {
		t.Fatal(err)
	}
	if prev.Origin != SiteOriginPanel || prev.Action != RemoveActionDelete || prev.FileShared || prev.UnmanageBlocked {
		t.Fatalf("preview = %+v", prev)
	}
	if prev.Root == nil || filepath.ToSlash(*prev.Root) != filepath.ToSlash(www) || !prev.RootTrashable {
		t.Fatalf("root 预检 = %+v", prev.RootTrashableReason)
	}
	// 存量导入站点：action=unmanage、deployedCerts 空、rootTrashable 判定同口径。
	env.writeConf(t, "conf.d", "legacy.conf",
		"server {\n    listen 80;\n    server_name old.example.com;\n    root /srv/old;\n}\n")
	existingID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[1], "legacy.conf"), 0)
	prev2, err := env.svc.RemovePreview(ctx, existingID)
	if err != nil {
		t.Fatal(err)
	}
	if prev2.Origin != SiteOriginExisting || prev2.Action != RemoveActionUnmanage || !prev2.RootTrashable {
		t.Fatalf("preview(existing) = %+v", prev2)
	}
	// 未声明 root → no_root（不可勾选）。
	env.writeConf(t, "sites-enabled", "dougong-proxy.conf",
		SiteMarkerPrefix+" type=reverse_proxy\n\nserver {\n    listen 80;\n    server_name proxy.example.com;\n}\n")
	proxyID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "dougong-proxy.conf"), 0)
	prev3, err := env.svc.RemovePreview(ctx, proxyID)
	if err != nil {
		t.Fatal(err)
	}
	if prev3.Root != nil || prev3.RootTrashable || prev3.RootTrashableReason == nil || *prev3.RootTrashableReason != RootReasonNoRoot {
		t.Fatalf("preview(no_root) = %+v", prev3)
	}
}

// ---- D-27 安全响应头 ----

func TestSecurityHeadersLifecycle(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	env.writeConf(t, "sites-enabled", "tls.conf",
		"server {\n    listen 443 ssl;\n    server_name app.example.com;\n    ssl_certificate /etc/ssl/a.pem;\n    add_header X-Custom always_on;\n}\n")
	siteID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "tls.conf"), 0)

	// 未启用 HTTPS 的站点开启 → SITE_015（data.reason=no_https）。
	env.writeConf(t, "conf.d", "plain.conf",
		"server {\n    listen 80;\n    server_name plain.example.com;\n}\n")
	plainID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[1], "plain.conf"), 0)
	_, err := env.svc.SetSecurityHeaders(ctx, adminActor(), SecurityHeadersRequest{SiteID: plainID, Enabled: true})
	wantSymbol(t, err, "SITE_015")
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatal("errcode 期望失败")
	}
	if d, ok := ec.Data().(ReasonData); !ok || d.Reason != "no_https" {
		t.Fatalf("SITE_015 data = %+v", ec.Data())
	}
	// 关闭不受 HTTPS 前置限制（plain 站点关闭零变更）。
	offData, err := env.svc.SetSecurityHeaders(ctx, adminActor(), SecurityHeadersRequest{SiteID: plainID, Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	if offData.Enabled || len(offData.Removed) != 0 || len(offData.Kept) != 0 {
		t.Fatalf("plain 关闭 = %+v", offData)
	}

	// 开启：四项预设插入、已有同名不覆盖、detail 审计。
	data, err := env.svc.SetSecurityHeaders(ctx, adminActor(), SecurityHeadersRequest{SiteID: siteID, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if !data.Enabled || len(data.Applied) != 4 || len(data.Kept) != 0 || len(data.Removed) != 0 {
		t.Fatalf("enable data = %+v", data)
	}
	content := readConf(t, filepath.Join(env.gw.PriorityDirs()[0], "tls.conf"))
	for _, want := range []string{
		`add_header Strict-Transport-Security "max-age=31536000" always;`,
		`add_header X-Content-Type-Options "nosniff" always;`,
		`add_header X-Frame-Options "SAMEORIGIN" always;`,
		`add_header Referrer-Policy "strict-origin-when-cross-origin" always;`,
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("预设缺失: %s\n%s", want, content)
		}
	}
	if !strings.Contains(content, "add_header X-Custom always_on;") {
		t.Fatalf("既有自定义头被改动:\n%s", content)
	}
	// detail 状态读时推导：enabled=true、panelManaged=true。
	det, err := env.svc.SiteDetail(ctx, siteID)
	if err != nil {
		t.Fatal(err)
	}
	if !det.SecurityHeaders.Enabled || !det.SecurityHeaders.PanelManaged {
		t.Fatalf("detail securityHeaders = %+v", det.SecurityHeaders)
	}
	// 重复开启：零写回幂等（不 reload、不记审计）。
	reloadBefore := env.gw.reloadCalls
	auditBefore := countAudit(env.rec.snapshot(), AuditActionSecurityHeaders)
	data2, err := env.svc.SetSecurityHeaders(ctx, adminActor(), SecurityHeadersRequest{SiteID: siteID, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(data2.Applied) != 0 || len(data2.Kept) != 4 {
		t.Fatalf("重复开启 = %+v", data2)
	}
	if env.gw.reloadCalls != reloadBefore || countAudit(env.rec.snapshot(), AuditActionSecurityHeaders) != auditBefore {
		t.Fatalf("零写回不应 reload/审计")
	}
	// 手工改写 HSTS 取值后关闭：非预设值保留（kept）、面板预设三项移除。
	orig := readConf(t, filepath.Join(env.gw.PriorityDirs()[0], "tls.conf"))
	rewritten := strings.Replace(orig,
		`add_header Strict-Transport-Security "max-age=31536000" always;`,
		`add_header Strict-Transport-Security "max-age=63072000" always;`, 1)
	if err := os.WriteFile(filepath.Join(env.gw.PriorityDirs()[0], "tls.conf"), []byte(rewritten), 0o644); err != nil {
		t.Fatal(err)
	}
	data3, err := env.svc.SetSecurityHeaders(ctx, adminActor(), SecurityHeadersRequest{SiteID: siteID, Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	if !data3.Enabled {
		t.Fatalf("手工 HSTS 保留后 enabled 应为 true（写后状态）")
	}
	if len(data3.Removed) != 3 || len(data3.Kept) != 1 || data3.Kept[0] != hstsHeaderName {
		t.Fatalf("disable = %+v", data3)
	}
	content3 := readConf(t, filepath.Join(env.gw.PriorityDirs()[0], "tls.conf"))
	if !strings.Contains(content3, "max-age=63072000") {
		t.Fatalf("手工编写的 HSTS 被误删:\n%s", content3)
	}
	// detail：面板预设移除后 panelManaged=false、enabled=true（手工值）。
	det2, err := env.svc.SiteDetail(ctx, siteID)
	if err != nil {
		t.Fatal(err)
	}
	if !det2.SecurityHeaders.Enabled || det2.SecurityHeaders.PanelManaged {
		t.Fatalf("detail securityHeaders = %+v", det2.SecurityHeaders)
	}
}

// 停用中的站点（dormant 块）同样可开关安全响应头（D-27）。
func TestSecurityHeadersOnDormantBlock(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	dormant := "# server {\n#     listen 443 ssl;\n#     server_name off.example.com;\n#     ssl_certificate /etc/ssl/off.pem;\n# }\n"
	env.writeConf(t, "conf.d", "off.conf", dormant)
	siteID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[1], "off.conf"), 0)
	data, err := env.svc.SetSecurityHeaders(ctx, adminActor(), SecurityHeadersRequest{SiteID: siteID, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if !data.Enabled || len(data.Applied) != 4 {
		t.Fatalf("dormant 开启 = %+v", data)
	}
	content := readConf(t, filepath.Join(env.gw.PriorityDirs()[1], "off.conf"))
	if !strings.Contains(content, `#     add_header Strict-Transport-Security "max-age=31536000" always;`) {
		t.Fatalf("dormant 块内插入未随整块注释:\n%s", content)
	}
	// 停用识别未被破坏（仍可还原启用）。
	if _, err := env.svc.EnableSite(ctx, adminActor(), siteID); err != nil {
		t.Fatalf("dormant 还原失败: %v", err)
	}
	restored := readConf(t, filepath.Join(env.gw.PriorityDirs()[1], "off.conf"))
	if !strings.Contains(restored, "add_header Strict-Transport-Security") || strings.Contains(restored, "# server {") {
		t.Fatalf("还原后内容异常:\n%s", restored)
	}
}

// ---- D-19 v3.0 HTTP-01 候选限定 ----

// 结论 ok 且相关块全部未被加载 → 不注入、签发失败（data.reason 说明）。
func TestHTTP01CandidateLimitedToLoaded(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	env.writeConf(t, "vhost.d", "app.conf",
		"server {\n    listen 80;\n    server_name app.example.com;\n}\n")
	env.writeMainConf(t, "http {\n    include sites-enabled/*.conf;\n}\n") // vhost.d 未加载
	siteID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[2], "app.conf"), 0)
	_, err := env.svc.CertRequest(ctx, adminActor(), CertRequestRequest{SiteID: siteID, Challenge: "http_01"})
	wantSymbol(t, err, "CERT_004")
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatal("errcode 期望失败")
	}
	d, ok := ec.Data().(ReasonData)
	if !ok || !strings.Contains(d.Reason, "未被 nginx 加载") || !strings.Contains(d.Reason, "DNS-01") {
		t.Fatalf("CERT_004 reason = %+v", ec.Data())
	}
	if env.acmeGw.calls != 0 {
		t.Fatalf("不应发起 ACME 调用: %d", env.acmeGw.calls)
	}
	rows, _ := env.svc.store.Cert().List(ctx)
	if len(rows) != 1 || rows[0].Status != storesitemgmt.StatusRenewFailed || rows[0].LastError == nil {
		t.Fatalf("证书终态 = %+v", rows)
	}
	// 结论 unknown（无主配置）时不限定：签发照常进行（既有行为不回退）。
	env2 := newEnv(t)
	env2.acmeGw.res = issueResult(env2.now.Add(90 * 24 * time.Hour))
	env2.writeConf(t, "vhost.d", "app.conf",
		"server {\n    listen 80;\n    server_name app.example.com;\n}\n")
	siteID2 := buildSiteID(filepath.Join(env2.gw.PriorityDirs()[2], "app.conf"), 0)
	if _, err = env2.svc.CertRequest(ctx, adminActor(), CertRequestRequest{SiteID: siteID2, Challenge: "http_01"}); err != nil {
		t.Fatalf("unknown 不应限定候选: %v", err)
	}
	if env2.acmeGw.calls != 1 {
		t.Fatalf("unknown 应照常注入签发: %d", env2.acmeGw.calls)
	}
	// 结论 ok 且站点文件已加载：注入签发正常。
	env3 := newEnv(t)
	env3.acmeGw.res = issueResult(env3.now.Add(90 * 24 * time.Hour))
	env3.writeConf(t, "sites-enabled", "app.conf",
		"server {\n    listen 80;\n    server_name app.example.com;\n}\n")
	env3.writeMainConf(t, mainConfSitesEnabled)
	siteID3 := buildSiteID(filepath.Join(env3.gw.PriorityDirs()[0], "app.conf"), 0)
	if _, err = env3.svc.CertRequest(ctx, adminActor(), CertRequestRequest{SiteID: siteID3, Challenge: "http_01"}); err != nil {
		t.Fatalf("ok 且已加载应正常签发: %v", err)
	}
	if env3.acmeGw.calls != 1 {
		t.Fatalf("ok 且已加载应发起签发: %d", env3.acmeGw.calls)
	}
}

// D-23 名单单点定义（与 db-tools ToolLandingConfName 的一致性由两侧各自锁定
// 同一字面量；db-tools 侧锁定测试归批2/R4——单向依赖 db-tools → site-mgmt）。
func TestNonSiteConfNamesLocked(t *testing.T) {
	if len(NonSiteConfNames) != 1 || NonSiteConfNames[0] != "dougong-tools.conf" {
		t.Fatalf("NON_SITE_CONF_NAMES = %v, want [dougong-tools.conf]", NonSiteConfNames)
	}
	if SiteMarkerPrefix != "# dougong: site" {
		t.Fatalf("SITE_MARKER_PREFIX = %q", SiteMarkerPrefix)
	}
	if WriteDirProbeName != "dougong-probe.conf" {
		t.Fatalf("WRITE_DIR_PROBE_NAME = %q", WriteDirProbeName)
	}
	if IncludeMaxDepth != 16 || IncludeMaxFiles != 512 || IncludeFileSizeLimit != 1<<20 {
		t.Fatalf("include 上限 = %d/%d/%d", IncludeMaxDepth, IncludeMaxFiles, IncludeFileSizeLimit)
	}
	if len(securityHeaderPresets) != 4 || securityHeaderPresets[0].Value != "max-age=31536000" ||
		securityHeaderPresets[1].Value != "nosniff" || securityHeaderPresets[2].Value != "SAMEORIGIN" ||
		securityHeaderPresets[3].Value != "strict-origin-when-cross-origin" {
		t.Fatalf("SECURITY_HEADERS 预设漂移: %+v", securityHeaderPresets)
	}
	// PANEL_OWNED_DIRS 六项（nginx 配置根 / 数据目录及 conf.backup·certs /
	// /var/www/dougong-acme / /var/www/dougong-tools）。
	owned := PanelOwnedDirs("/etc/nginx", "/var/lib/dougong")
	if len(owned) != 6 || owned[0] != "/etc/nginx" || owned[1] != "/var/lib/dougong" ||
		filepath.ToSlash(owned[4]) != "/var/www/dougong-acme" || filepath.ToSlash(owned[5]) != "/var/www/dougong-tools" {
		t.Fatalf("PANEL_OWNED_DIRS = %v", owned)
	}
}

// 建站调用链消费同一结论（三方共用之一）：主配置只加载 conf.d → 新建站点
// 文件落在 conf.d（既有 sites-enabled 优先级在加载结论前不适用）。
func TestCreateSiteUsesLoadedDir(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	env.writeMainConf(t, "http {\n    include conf.d/*.conf;\n}\n")
	root := t.TempDir()
	data, err := env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeStatic, ServerNames: []string{"z.example.com"}, Listen: "80", Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(filepath.ToSlash(data.SourceDir), "/conf.d") ||
		!strings.Contains(filepath.ToSlash(data.SourceFile), "/conf.d/dougong-z.example.com.conf") {
		t.Fatalf("建站落点 = %s / %s, want conf.d", filepath.ToSlash(data.SourceDir), filepath.ToSlash(data.SourceFile))
	}
	// 无主配置（unknown）：回退既有优先级 sites-enabled——行为不回退。
	env2 := newEnv(t)
	data2, err := env2.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeStatic, ServerNames: []string{"y.example.com"}, Listen: "80", Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(filepath.ToSlash(data2.SourceDir), "/sites-enabled") {
		t.Fatalf("unknown 回退落点 = %s, want sites-enabled（既有行为）", filepath.ToSlash(data2.SourceDir))
	}
}
