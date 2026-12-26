package quickdeploy

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

func floatPtr(v float64) *float64 { return &v }
func strPtr(v string) *string     { return &v }

func newTestQuick(t *testing.T, compose ComposeRunner, db DatabaseProvisioner,
	site AutoSiteGateway, opts ...Option) (*QuickDeploy, *storequick.Store, string, *sql.DB) {
	t.Helper()
	base, panelDir := newBase(t)
	sqlDB := newSQLDB(t)
	st := storequick.New(sqlDB)
	all := append([]Option{WithPanelDataDir(panelDir)}, opts...)
	q := NewQuickDeploy(compose, db, site, st, &memAudit{}, all...)
	_ = base
	return q, st, panelDir, sqlDB
}

func hasAuditActionDB(t *testing.T, db *sql.DB, action string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = ?`, action).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n > 0
}

func validTemplateReq(slug string) TemplateRequest {
	return TemplateRequest{
		Slug: slug, Name: "My App", Description: "第一行摘要\n第二行说明",
		Category: "custom", ContainerPort: 8080, DefaultHostPort: 18080,
		RequiresDatabase: false, Image: "example/app:1.0",
		ComposeContent: "services:\n  app:\n    image: example/app:1.0\n    ports:\n      - \"{{HOST_PORT}}:8080\"\n",
	}
}

func TestTemplateCRUDAndValidation(t *testing.T) {
	compose := &fakeCompose{}
	q, st, panelDir, sqlDB := newTestQuick(t, compose, nil, nil)
	_ = sqlDB
	ctx := context.Background()
	actor := testActor()

	// 合法创建：source=custom、summary 由 description 首行派生、composeContent 下发。
	data, err := q.TemplateCreate(ctx, actor, validTemplateReq("my-app"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if data.Template.ID != "my-app" || data.Template.Source != TemplateSourceCustom ||
		data.Template.Summary != "第一行摘要" || data.Template.ComposeContent == nil ||
		*data.Template.ComposeContent == "" || data.Template.Category != "custom" ||
		data.Template.Image != "example/app:1.0" {
		t.Fatalf("template = %+v", data.Template)
	}
	if _, gerr := st.GetTemplateBySlug(ctx, "my-app"); gerr != nil {
		t.Fatalf("stored template: %v", gerr)
	}

	// 冲突（内置 id / 既有自定义）→ QD_014。
	if _, err := q.TemplateCreate(ctx, actor, validTemplateReq("halo")); errCodeOf(err) != "QD_014" {
		t.Fatalf("builtin conflict err = %v", err)
	}
	if _, err := q.TemplateCreate(ctx, actor, validTemplateReq("my-app")); errCodeOf(err) != "QD_014" {
		t.Fatalf("duplicate err = %v", err)
	}
	// AUTH_012 字段级。
	bad := validTemplateReq("Bad_Slug")
	if _, err := q.TemplateCreate(ctx, actor, bad); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("bad slug err = %v", err)
	}
	bad = validTemplateReq("ok-1")
	bad.Category = "nope"
	if _, err := q.TemplateCreate(ctx, actor, bad); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("bad category err = %v", err)
	}
	bad = validTemplateReq("ok-2")
	bad.Image = "Bad Image"
	if _, err := q.TemplateCreate(ctx, actor, bad); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("bad image err = %v", err)
	}
	bad = validTemplateReq("ok-3")
	bad.RequiresDatabase = false
	bad.DatabaseEngine = "mysql"
	if _, err := q.TemplateCreate(ctx, actor, bad); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("databaseEngine when no db err = %v", err)
	}
	bad = validTemplateReq("ok-4")
	bad.ComposeContent = strings.Repeat("a", ComposeContentMaxBytes+1)
	if _, err := q.TemplateCreate(ctx, actor, bad); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("compose too big err = %v", err)
	}

	// 校验链：语法失败 → QD_013 reason=syntax。
	compose.configInvalid = true
	compose.configOutput = "yaml: line 3: bad indentation"
	_, err = q.TemplateCreate(ctx, actor, validTemplateReq("syntax-bad"))
	ec := wantERC(t, err, "QD_013")
	if ec.Data().(map[string]any)["reason"] != "syntax" {
		t.Fatalf("syntax data = %v", ec.Data())
	}
	compose.configInvalid = false

	// 占位符：白名单外 / 未声明数据库用 DB 占位符。
	ph := validTemplateReq("ph-bad")
	ph.ComposeContent = "services:\n  app:\n    image: x\n    environment:\n      A: \"{{NOPE}}\"\n"
	ec = wantERC(t, q.errTemplateCreate(ctx, actor, ph), "QD_013")
	if ec.Data().(map[string]any)["reason"] != "placeholder" {
		t.Fatalf("placeholder data = %v", ec.Data())
	}
	dbReq := validTemplateReq("ph-db")
	dbReq.RequiresDatabase = false
	dbReq.ComposeContent = "services:\n  app:\n    environment:\n      DB: \"{{DB_PASSWORD}}\"\n"
	ec = wantERC(t, q.errTemplateCreate(ctx, actor, dbReq), "QD_013")
	if ec.Data().(map[string]any)["reason"] != "placeholder" {
		t.Fatalf("db placeholder data = %v", ec.Data())
	}

	// 安全守卫：privileged / docker_sock / network_mode host / 敏感挂载（含面板数据目录）。
	origDataDir := q.panelDataDir
	q.panelDataDir = "/var/lib/dougong-panel"
	guards := []struct {
		name string
		yaml string
		rule string
	}{
		{"privileged", "services:\n  app:\n    privileged: true\n", GuardPrivileged},
		{"socket", "services:\n  app:\n    volumes:\n      - /var/run/docker.sock:/var/run/docker.sock\n", GuardDockerSocket},
		{"pid", "services:\n  app:\n    pid: host\n", GuardPIDHost},
		{"net", "services:\n  app:\n    network_mode: host\n", GuardNetworkModeHost},
		{"mount", "services:\n  app:\n    volumes:\n      - /etc:/host-etc\n", GuardSensitiveMount},
		{"datadir", "services:\n  app:\n    volumes:\n      - /var/lib/dougong-panel/data:/data\n", GuardSensitiveMount},
	}
	for _, tc := range guards {
		req := validTemplateReq("g-" + tc.name)
		req.ComposeContent = tc.yaml
		gerr := q.errTemplateCreate(ctx, actor, req)
		if gerr == nil {
			t.Fatalf("%s: expected QD_013, got nil", tc.name)
		}
		ec := wantERC(t, gerr, "QD_013")
		d := ec.Data().(map[string]any)
		hits, _ := d["hits"].([]guardHit)
		if d["reason"] != "guard" || len(hits) == 0 || hits[0].Rule != tc.rule || hits[0].Line <= 0 {
			t.Fatalf("%s guard data = %v", tc.name, d)
		}
	}
	q.panelDataDir = origDataDir
	_ = panelDir

	// docker 不可用 → QD_013 reason=docker_unavailable。
	qNoCompose := NewQuickDeploy(nil, nil, nil, st, nil)
	ec = wantERC(t, qNoCompose.errTemplateCreate(ctx, actor, validTemplateReq("no-docker")), "QD_013")
	if ec.Data().(map[string]any)["reason"] != "docker_unavailable" {
		t.Fatalf("docker_unavailable data = %v", ec.Data())
	}

	// 更新：内置 / 不存在 / 成功（slug 不可改）。
	if _, err := q.TemplateUpdate(ctx, actor, validTemplateReq("halo")); errCodeOf(err) != "QD_013" {
		t.Fatalf("update builtin err = %v", err)
	}
	if _, err := q.TemplateUpdate(ctx, actor, validTemplateReq("missing-slug")); errCodeOf(err) != "QD_001" {
		t.Fatalf("update missing err = %v", err)
	}
	upd := validTemplateReq("my-app")
	upd.Name = "Renamed"
	upd.Description = "updated"
	if out, err := q.TemplateUpdate(ctx, actor, upd); err != nil || out.Template.Name != "Renamed" || out.Template.Summary != "updated" {
		t.Fatalf("update = %+v err=%v", out, err)
	}

	// 列表：category 筛选（tools 含新内置）+ 非法筛选 + 自定义在后。
	list, err := q.Templates(ctx, "tools")
	if err != nil || len(list.Items) == 0 {
		t.Fatalf("tools list = %+v err=%v", list, err)
	}
	for _, it := range list.Items {
		if it.Category != "tools" || it.Source != TemplateSourceBuiltin {
			t.Fatalf("tools item = %+v", it)
		}
	}
	if _, err := q.Templates(ctx, "nope"); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("bad category filter err = %v", err)
	}
	all, err := q.Templates(ctx, "")
	if err != nil || len(all.Items) != 17 || all.Items[len(all.Items)-1].Source != TemplateSourceCustom {
		t.Fatalf("all templates = %d err=%v", len(all.Items), err)
	}

	// 删除：内置拒绝；被引用 → QD_015；删除后 slug 释放。
	if _, err := q.TemplateDelete(ctx, actor, "halo"); errCodeOf(err) != "QD_013" {
		t.Fatalf("delete builtin err = %v", err)
	}
	base := t.TempDir()
	dir := filepath.Join(base, "use-app")
	seedApp(t, st, storequick.App{Project: "use-app", TemplateID: "my-app", Directory: dir, HostPort: 18080, CreatedBy: "admin"})
	ec = wantERC(t, q.TemplateDeleteErr(ctx, actor, "my-app"), "QD_015")
	if apps, _ := ec.Data().(map[string]any)["apps"].([]string); len(apps) != 1 || apps[0] != "use-app" {
		t.Fatalf("in-use apps = %v", ec.Data())
	}
	if err := st.DeleteByProject(ctx, "use-app"); err != nil {
		t.Fatal(err)
	}
	if out, err := q.TemplateDelete(ctx, actor, "my-app"); err != nil || !out.Deleted || out.Slug != "my-app" {
		t.Fatalf("delete = %+v err=%v", out, err)
	}
	if _, err := q.TemplateCreate(ctx, actor, validTemplateReq("my-app")); err != nil {
		t.Fatalf("recreate after delete: %v", err)
	}
}

// errTemplateCreate 便捷包装（失败返回 error）。
func (q *QuickDeploy) errTemplateCreate(ctx context.Context, actor *authsvc.Identity, req TemplateRequest) error {
	_, err := q.TemplateCreate(ctx, actor, req)
	return err
}

func (q *QuickDeploy) TemplateDeleteErr(ctx context.Context, actor *authsvc.Identity, slug string) error {
	_, err := q.TemplateDelete(ctx, actor, slug)
	return err
}

func errCodeOf(err error) string {
	if err == nil {
		return ""
	}
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec.Symbol()
	}
	return "INTERNAL"
}

func wantERC(t *testing.T, err error, symbol string) *errcode.Error {
	t.Helper()
	var ec *errcode.Error
	if !errors.As(err, &ec) || ec.Symbol() != symbol {
		t.Fatalf("err = %v, want %s", err, symbol)
	}
	return ec
}

func TestCreateCustomTemplateAndCredentials(t *testing.T) {
	compose := &fakeCompose{}
	db := &fakeDB{}
	site := &fakeSite{createSiteID: "site-c1"}
	q, st, _, sqlDB := newTestQuick(t, compose, db, site)
	_ = sqlDB
	ctx := context.Background()
	actor := testActor()

	tpl := validTemplateReq("wp-custom")
	tpl.RequiresDatabase = true
	tpl.DatabaseEngine = "mysql"
	tpl.Image = "registry.example.com/demo/app:2.0"
	tpl.ComposeContent = "services:\n  app:\n    image: registry.example.com/demo/app:2.0\n" +
		"    ports:\n      - \"{{HOST_PORT}}:8080\"\n" +
		"    environment:\n      P: \"{{PROJECT_NAME}}\"\n      D: \"{{INSTALL_DIR}}\"\n" +
		"      DBH: \"{{DB_HOST}}\"\n      DBP: \"{{DB_PORT}}\"\n      DBN: \"{{DB_NAME}}\"\n" +
		"      DBU: \"{{DB_USER}}\"\n      DBW: \"{{DB_PASSWORD}}\"\n      ADM: \"{{ADMIN_PASSWORD}}\"\n"
	if _, err := q.TemplateCreate(ctx, actor, tpl); err != nil {
		t.Fatalf("create template: %v", err)
	}
	base := t.TempDir()
	dir := filepath.Join(base, "custom-app")
	out, err := q.Create(ctx, actor, CreateRequest{
		TemplateID: "wp-custom", Directory: dir, HostPort: 18080,
		Domain: "app.example.com", DBInstanceID: int64PtrLocal(5),
		MemoryLimitMB: intPtr(256), CPULimit: floatPtr(0.5),
	})
	if err != nil {
		t.Fatalf("create app: %v", err)
	}
	if out.Credentials.Admin == nil || out.Credentials.Admin.Username != "admin" ||
		out.Credentials.Admin.Password == "" {
		t.Fatalf("admin creds = %+v", out.Credentials)
	}
	if out.Credentials.Database == nil || out.Credentials.Database.Host != "host.docker.internal" ||
		out.Credentials.Database.Port != 3306 || out.Credentials.Database.Name != "qd_custom_app" ||
		out.Credentials.Database.Password == "" {
		t.Fatalf("db creds = %+v", out.Credentials.Database)
	}
	body, rerr := os.ReadFile(filepath.Join(dir, composeFileName))
	if rerr != nil {
		t.Fatal(rerr)
	}
	content := string(body)
	for _, want := range []string{
		quickMarker, "# template=wp-custom\n",
		"P: \"custom-app\"", "D: \"" + dir + "\"", "DBH: \"host.docker.internal\"",
		"DBP: \"3306\"", "DBN: \"qd_custom_app\"", "DBU: \"qd_custom_app\"",
		"DBW: \"" + out.Credentials.Database.Password + "\"",
		"ADM: \"" + out.Credentials.Admin.Password + "\"",
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("compose missing %q:\n%s", want, content)
		}
	}
	rec, err := st.GetByProject(ctx, "custom-app")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Image != "registry.example.com/demo/app:2.0" || rec.TemplateID != "wp-custom" ||
		rec.MemoryLimitMB != 256 || rec.CPULimit != "0.5" {
		t.Fatalf("record = %+v", rec)
	}
	if out.App.Image != rec.Image || out.App.TemplateImage != rec.Image || out.App.UpgradeAvailable ||
		out.App.MemoryLimitMb == nil || *out.App.MemoryLimitMb != 256 ||
		out.App.CPULimit == nil || *out.App.CPULimit != "0.5" {
		t.Fatalf("app item = %+v", out.App)
	}

	// requiresDatabase=false 的自定义模板部署时出现 DB 占位符（绕过保存校验直插）→ QD_013。
	if _, err := st.CreateTemplate(ctx, storequick.Template{
		Slug: "bad-deploy", Name: "Bad", Category: "custom",
		ContainerPort: 8080, DefaultHostPort: 18081,
		ComposeContent: "services:\n  app:\n    environment:\n      X: \"{{DB_NAME}}\"\n",
		CreatedBy:      "admin",
	}); err != nil {
		t.Fatal(err)
	}
	_, ec := q.Create(ctx, actor, CreateRequest{
		TemplateID: "bad-deploy", Directory: filepath.Join(base, "bad-deploy"), HostPort: 18081,
	})
	ec2 := wantERC(t, ec, "QD_013")
	if ec2.Data().(map[string]any)["reason"] != "placeholder" {
		t.Fatalf("deploy placeholder data = %v", ec2.Data())
	}
}

func int64PtrLocal(v int64) *int64 { return &v }

func TestDeployListFieldsAndInFlightMutex(t *testing.T) {
	compose := &fakeCompose{}
	site := &fakeSite{createSiteID: "site-1"}
	q, st, _, sqlDB := newTestQuick(t, compose, nil, site, WithSyncTasks())
	_ = sqlDB
	ctx := context.Background()
	actor := testActor()

	base := t.TempDir()
	dir := filepath.Join(base, "halo-app")
	makeInstallDir(t, dir, true)
	seedApp(t, st, storequick.App{
		Project: "halo-app", TemplateID: "halo", Directory: dir, HostPort: 8090,
		CreatedBy: "admin", Image: "halohub/halo:2.19", MemoryLimitMB: 0, CPULimit: "",
	})
	compose.facts = []dockerx.ComposeProjectFact{runningFact("halo-app", dir)}
	out, err := q.List(ctx)
	if err != nil || len(out.Items) != 1 {
		t.Fatalf("list: %+v err=%v", out, err)
	}
	it := out.Items[0]
	if it.TemplateImage != "halohub/halo:2.20" || !it.UpgradeAvailable || it.Image != "halohub/halo:2.19" ||
		it.MemoryLimitMb != nil || it.CPULimit != nil || it.RunningTaskID != nil {
		t.Fatalf("item = %+v", it)
	}

	// 在途任务：列表 runningTaskId + 各操作拒绝 QD_016。
	taskID, err := st.DeployTask().Create(ctx, storequick.DeployTask{Project: "halo-app", Action: "upgrade", RequestedBy: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	out, _ = q.List(ctx)
	if out.Items[0].RunningTaskID == nil || *out.Items[0].RunningTaskID != taskID {
		t.Fatalf("runningTaskId = %v want %d", out.Items[0].RunningTaskID, taskID)
	}
	if _, err := q.Start(ctx, actor, "halo-app"); errCodeOf(err) != "QD_016" {
		t.Fatalf("start in-flight err = %v", err)
	}
	if _, err := q.Update(ctx, actor, UpdateAppRequest{Project: "halo-app", HostPort: intPtr(9090)}); errCodeOf(err) != "QD_016" {
		t.Fatalf("update in-flight err = %v", err)
	}
	if _, err := q.Upgrade(ctx, actor, "halo-app"); errCodeOf(err) != "QD_016" {
		t.Fatalf("upgrade in-flight err = %v", err)
	}
	if _, err := q.Backup(ctx, actor, BackupRequest{Project: "halo-app"}); errCodeOf(err) != "QD_016" {
		t.Fatalf("backup in-flight err = %v", err)
	}
	if _, err := q.Remove(ctx, actor, RemoveRequest{Project: "halo-app"}); errCodeOf(err) != "QD_016" {
		t.Fatalf("remove in-flight err = %v", err)
	}
}

func seedRenderedApp(t *testing.T, st *storequick.Store, q *QuickDeploy, project, templateID string,
	rec storequick.App, params composeParams) {
	t.Helper()
	def, ok := findTemplate(templateID)
	if !ok {
		t.Fatalf("no builtin %s", templateID)
	}
	rec.Project, rec.TemplateID = project, templateID
	rec.Image = def.image
	if err := os.MkdirAll(rec.Directory, 0o755); err != nil {
		t.Fatal(err)
	}
	body := renderCompose(def, params)
	if err := os.WriteFile(filepath.Join(rec.Directory, composeFileName), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	seedApp(t, st, rec)
}

func TestUpdateAppConfig(t *testing.T) {
	compose := &fakeCompose{}
	site := &fakeSite{createSiteID: "site-new", certs: []CertInfo{
		{ID: 7, PrimaryDomain: "new.example.com", Domains: []string{"new.example.com"}, Status: "valid"},
	}}
	q, st, _, sqlDB := newTestQuick(t, compose, nil, site)
	_ = sqlDB
	ctx := context.Background()
	actor := testActor()
	base := t.TempDir()
	dir := filepath.Join(base, "demo-app")
	seedRenderedApp(t, st, q, "demo-app", "halo", storequick.App{
		Directory: dir, HostPort: 8080, CreatedBy: "admin",
		MemoryLimitMB: 256, CPULimit: "1",
	}, composeParams{hostPort: 8080, memoryLimitMB: intPtr(256), cpuLimit: floatPtr(1)})

	// 无字段 → AUTH_012 field=values。
	if _, err := q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app"}); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("empty update err = %v", err)
	}
	// 校验：端口 / 域名 / https / 资源限制。
	if _, err := q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", HostPort: intPtr(70000)}); errCodeOf(err) != "QD_003" {
		t.Fatalf("bad port err = %v", err)
	}
	if _, err := q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", Domain: strPtr("bad domain")}); errCodeOf(err) != "QD_011" {
		t.Fatalf("bad domain err = %v", err)
	}
	if _, err := q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", HTTPS: boolPtrLocal(true)}); errCodeOf(err) != "QD_011" {
		t.Fatalf("https without domain err = %v", err)
	}
	if _, err := q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", MemoryLimitMB: intPtr(10)}); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("bad memory err = %v", err)
	}
	if _, err := q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", CPULimit: floatPtr(100)}); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("bad cpu err = %v", err)
	}

	// 成功修改：端口 / 内存 / CPU / 域名 / HTTPS。
	out, err := q.Update(ctx, actor, UpdateAppRequest{
		Project: "demo-app", HostPort: intPtr(9090), MemoryLimitMB: intPtr(512),
		CPULimit: floatPtr(1.5), Domain: strPtr("new.example.com"), HTTPS: boolPtrLocal(true),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if out.SiteID == nil || *out.SiteID != "site-new" || out.UpdatedAt == "" {
		t.Fatalf("update data = %+v", out)
	}
	for _, f := range []string{"hostPort", "domain", "https", "memoryLimitMb", "cpuLimit"} {
		if !containsStr(out.Changed, f) {
			t.Fatalf("changed=%v missing %s", out.Changed, f)
		}
	}
	if len(out.Warnings) != 0 {
		t.Fatalf("warnings = %+v", out.Warnings)
	}
	body, _ := os.ReadFile(filepath.Join(dir, composeFileName))
	for _, want := range []string{"- \"9090:8090\"", "mem_limit: \"512m\"", "cpus: \"1.5\""} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("compose missing %q:\n%s", want, body)
		}
	}
	rec, _ := st.GetByProject(ctx, "demo-app")
	if rec.HostPort != 9090 || rec.Domain != "new.example.com" || !rec.HTTPS || rec.SiteID != "site-new" ||
		rec.MemoryLimitMB != 512 || rec.CPULimit != "1.5" {
		t.Fatalf("record after update = %+v", rec)
	}
	ops := site.ops()
	for _, want := range []string{"create_site", "cert_list", "update_site", "cert_deploy"} {
		if !containsStr(ops, want) {
			t.Fatalf("site ops = %v missing %s", ops, want)
		}
	}
	if !hasAuditAction(q, AuditActionAppUpdated) {
		t.Fatal("missing quick_deploy_app_updated audit")
	}

	// 域名变化：UpdateSite 改 serverNames + https 复用。
	site.calls = nil
	out, err = q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", Domain: strPtr("new2.example.com")})
	if err != nil {
		t.Fatalf("domain change: %v", err)
	}
	ops = site.ops()
	if !containsStr(ops, "update_site") || containsStr(ops, "create_site") {
		t.Fatalf("domain change ops = %v", ops)
	}
	rec, _ = st.GetByProject(ctx, "demo-app")
	if rec.Domain != "new2.example.com" || rec.HTTPS {
		t.Fatalf("domain change record = %+v", rec)
	}
	if len(out.Warnings) == 0 || out.Warnings[0].Kind != WarnHTTPSNoCertificate {
		t.Fatalf("domain change warnings = %+v", out.Warnings)
	}

	// 清空域名：DeleteSite + siteId 清空 + https=false。
	site.calls = nil
	out, err = q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", Domain: strPtr("")})
	if err != nil {
		t.Fatalf("clear domain: %v", err)
	}
	if out.SiteID != nil || !containsStr(site.ops(), "delete_site") {
		t.Fatalf("clear domain out=%+v ops=%v", out, site.ops())
	}
	rec, _ = st.GetByProject(ctx, "demo-app")
	if rec.Domain != "" || rec.SiteID != "" || rec.HTTPS {
		t.Fatalf("record after clear = %+v", rec)
	}

	// 编排文件不是面板生成 → QD_018 reason=compose_marker_missing。
	if err := os.WriteFile(filepath.Join(dir, composeFileName), []byte("services: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", HostPort: intPtr(9191)})
	ec := wantERC(t, err, "QD_018")
	if ec.Data().(map[string]any)["reason"] != "compose_marker_missing" {
		t.Fatalf("marker err data = %v", ec.Data())
	}
	// 重建失败 → QD_018 reason=compose 输出首行。
	def, _ := findTemplate("halo")
	if err := os.WriteFile(filepath.Join(dir, composeFileName),
		[]byte(renderCompose(def, composeParams{hostPort: 8080})), 0o600); err != nil {
		t.Fatal(err)
	}
	compose.runErrByVerb = map[string]error{"up": &dockerx.ExecError{Verb: "compose up", Reason: "port is already allocated\nmore"}}
	_, err = q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", HostPort: intPtr(9292)})
	ec = wantERC(t, err, "QD_018")
	if ec.Data().(map[string]any)["reason"] != "port is already allocated" {
		t.Fatalf("rebuild err data = %v", ec.Data())
	}
	compose.runErrByVerb = nil
	// 站点同步失败 → QD_010。
	site.createErr = errors.New("site conflict")
	_, err = q.Update(ctx, actor, UpdateAppRequest{Project: "demo-app", Domain: strPtr("fail.example.com")})
	wantERC(t, err, "QD_010")
}

func boolPtrLocal(v bool) *bool { return &v }

func containsStr(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func hasAuditAction(q *QuickDeploy, action string) bool {
	if ma, ok := q.audit.(*memAudit); ok {
		for _, e := range ma.entries {
			if e.Action == action {
				return true
			}
		}
	}
	return false
}

func TestUpgradeTaskFlow(t *testing.T) {
	compose := &fakeCompose{}
	q, st, _, sqlDB := newTestQuick(t, compose, nil, nil, WithSyncTasks())
	_ = sqlDB
	ctx := context.Background()
	actor := testActor()
	base := t.TempDir()
	dir := filepath.Join(base, "up-app")
	makeInstallDir(t, dir, true)
	if err := os.WriteFile(filepath.Join(dir, composeFileName),
		[]byte(quickMarker+"# template=halo\nservices:\n  app:\n    image: halohub/halo:2.19\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	seedApp(t, st, storequick.App{
		Project: "up-app", TemplateID: "halo", Directory: dir, HostPort: 8090,
		CreatedBy: "admin", Image: "halohub/halo:2.19",
	})
	out, err := q.Upgrade(ctx, actor, "up-app")
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	if out.Action != DeployTaskActionUpgrade || out.TaskID == 0 {
		t.Fatalf("upgrade out = %+v", out)
	}
	tasks, _ := q.TaskList(ctx, "up-app", "", "", 1, 10)
	if len(tasks.Items) != 1 || tasks.Items[0].Status != DeployTaskSucceeded || tasks.Items[0].ErrorCode != "" {
		t.Fatalf("tasks = %+v", tasks)
	}
	if len(compose.pullCalls) != 1 || compose.pullCalls[0] != "up-app" {
		t.Fatalf("pull calls = %v", compose.pullCalls)
	}
	rec, _ := st.GetByProject(ctx, "up-app")
	if rec.Image != "halohub/halo:2.20" {
		t.Fatalf("image after upgrade = %q", rec.Image)
	}
	body, _ := os.ReadFile(filepath.Join(dir, composeFileName))
	if !strings.Contains(string(body), "image: halohub/halo:2.20") {
		t.Fatalf("compose image not rewritten:\n%s", body)
	}
	if !hasAuditActionDB(t, sqlDB, AuditActionAppUpgraded) {
		t.Fatal("missing quick_deploy_app_upgraded audit")
	}

	// 失败：pull 失败 → error_code QD_019 / reason pull_failed。
	compose.pullErr = &dockerx.ExecError{Verb: "compose pull", Reason: "pull access denied"}
	seedApp(t, st, storequick.App{
		Project: "up-fail", TemplateID: "halo", Directory: dir, HostPort: 8091,
		CreatedBy: "admin", Image: "halohub/halo:2.19",
	})
	if _, err := q.Upgrade(ctx, actor, "up-fail"); err != nil {
		t.Fatalf("upgrade fail start: %v", err)
	}
	tasks, _ = q.TaskList(ctx, "up-fail", "", "", 1, 10)
	if len(tasks.Items) != 1 || tasks.Items[0].Status != DeployTaskFailed ||
		tasks.Items[0].ErrorCode != "QD_019" || tasks.Items[0].Reason != "pull_failed" {
		t.Fatalf("failed task = %+v", tasks.Items)
	}
	compose.pullErr = nil
	// rebuild 失败：端口冲突分类。
	compose.runErrByVerb = map[string]error{"up": &dockerx.ExecError{Verb: "compose up", Reason: "Bind for 0.0.0.0:80 failed: port is already allocated"}}
	seedApp(t, st, storequick.App{
		Project: "up-port", TemplateID: "halo", Directory: dir, HostPort: 8092,
		CreatedBy: "admin", Image: "halohub/halo:2.19",
	})
	if _, err := q.Upgrade(ctx, actor, "up-port"); err != nil {
		t.Fatalf("upgrade port start: %v", err)
	}
	tasks, _ = q.TaskList(ctx, "up-port", "", "", 1, 10)
	if len(tasks.Items) != 1 || tasks.Items[0].ErrorCode != "QD_019" || tasks.Items[0].Reason != "port_conflict" {
		t.Fatalf("port conflict task = %+v", tasks.Items)
	}
	compose.runErrByVerb = nil
}

func readTarEntries(t *testing.T, path string) map[string]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	out := map[string]string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeDir {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		out[h.Name] = string(b)
	}
	return out
}

func TestBackupTaskFlow(t *testing.T) {
	compose := &fakeCompose{}
	db := &fakeDB{}
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	q, st, panelDir, sqlDB := newTestQuick(t, compose, db, nil, WithSyncTasks(), WithClock(func() time.Time { return now }))
	ctx := context.Background()
	actor := testActor()
	base := t.TempDir()
	dir := filepath.Join(base, "bk-app")
	makeInstallDir(t, dir, true)
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), []byte("hello-data"), 0o600); err != nil {
		t.Fatal(err)
	}
	dbID := int64(3)
	seedApp(t, st, storequick.App{
		Project: "bk-app", TemplateID: "wordpress", Directory: dir, HostPort: 8080,
		CreatedBy: "admin", DBInstanceID: &dbID, DBName: "qd_bk_app",
	})
	out, err := q.Backup(ctx, actor, BackupRequest{Project: "bk-app", IncludeData: true})
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if out.Action != DeployTaskActionBackup || out.TaskID == 0 || out.BackupID == 0 {
		t.Fatalf("backup out = %+v", out)
	}
	tasks, _ := q.TaskList(ctx, "bk-app", "backup", "", 1, 10)
	if len(tasks.Items) != 1 || tasks.Items[0].Status != DeployTaskSucceeded {
		t.Fatalf("tasks = %+v", tasks)
	}
	bl, err := q.Backups(ctx, "bk-app")
	if err != nil || len(bl.Items) != 1 {
		t.Fatalf("backups = %+v err=%v", bl, err)
	}
	bi := bl.Items[0]
	if bi.Status != BackupStatusSucceeded || bi.FileName != "bk-app-20261221-100000.tar.gz" ||
		bi.SizeBytes <= 0 || !bi.HasData || !bi.HasDatabase || bi.TaskID != out.TaskID {
		t.Fatalf("backup item = %+v", bi)
	}
	storeRec, _ := st.DeployBackup().GetByID(ctx, out.BackupID)
	if storeRec.FilePath == nil || !strings.HasPrefix(*storeRec.FilePath, filepath.Join(panelDir, BackupDirName, "bk-app")) {
		t.Fatalf("backup path = %v", storeRec.FilePath)
	}
	entries := readTarEntries(t, *storeRec.FilePath)
	if _, ok := entries["compose/docker-compose.yml"]; !ok {
		t.Fatalf("missing compose entry: %v", keysOf(entries))
	}
	if entries["data/note.txt"] != "hello-data" {
		t.Fatalf("data entry = %q", entries["data/note.txt"])
	}
	if entries["database.sql"] != "SQLDUMP:qd_bk_app" {
		t.Fatalf("database.sql = %q", entries["database.sql"])
	}
	manifest := entries["manifest.json"]
	if !strings.Contains(manifest, `"project": "bk-app"`) || strings.Contains(strings.ToLower(manifest), "password") {
		t.Fatalf("manifest = %s", manifest)
	}
	// 任务详情关联备份。
	detail, err := q.TaskDetail(ctx, out.TaskID)
	if err != nil || detail.Backup == nil || detail.Backup.BackupID != out.BackupID ||
		detail.Backup.FileName != bi.FileName || detail.OutputTail == "" {
		t.Fatalf("task detail = %+v err=%v", detail, err)
	}
	// 下载 + 删除。
	path, fileName, err := q.BackupDownload(ctx, out.BackupID)
	if err != nil || fileName != bi.FileName || path == "" {
		t.Fatalf("download = %q %q err=%v", path, fileName, err)
	}
	if _, err := q.BackupDelete(ctx, actor, out.BackupID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("archive should be removed: %v", statErr)
	}
	if _, _, err := q.BackupDownload(ctx, out.BackupID); errCodeOf(err) != "QD_017" {
		t.Fatalf("download after delete err = %v", err)
	}
	if !hasAuditActionDB(t, sqlDB, AuditActionAppBackedUp) || !hasAuditAction(q, AuditActionBackupDeleted) {
		t.Fatal("missing backup audits")
	}

	// 失败：dump 失败 → QD_020 dump_failed，备份记录 failed。
	now = now.Add(time.Minute)
	db.dumpErr = errors.New("mysqldump failed")
	if _, err := q.Backup(ctx, actor, BackupRequest{Project: "bk-app"}); err != nil {
		t.Fatalf("backup fail start: %v", err)
	}
	tasks, _ = q.TaskList(ctx, "bk-app", "backup", "", 1, 10)
	if len(tasks.Items) < 2 || tasks.Items[0].Status != DeployTaskFailed ||
		tasks.Items[0].ErrorCode != "QD_020" || tasks.Items[0].Reason != "dump_failed" {
		t.Fatalf("failed backup task = %+v", tasks.Items)
	}
	db.dumpErr = nil

	// 保留策略：每应用保留最近 5 份成功备份（超量删除最旧归档与记录）。
	var paths []string
	for i := 0; i < 6; i++ {
		now = now.Add(time.Minute)
		res, err := q.Backup(ctx, actor, BackupRequest{Project: "bk-app"})
		if err != nil {
			t.Fatalf("backup %d: %v", i, err)
		}
		r, _ := st.DeployBackup().GetByID(ctx, res.BackupID)
		if r.FilePath != nil {
			paths = append(paths, *r.FilePath)
		}
	}
	succ, _ := st.DeployBackup().ListSucceeded(ctx, "bk-app")
	if len(succ) != BackupKeep {
		t.Fatalf("succeeded backups = %d, want %d", len(succ), BackupKeep)
	}
	if _, err := os.Stat(paths[0]); !os.IsNotExist(err) {
		t.Fatalf("oldest backup file should be removed: %v", err)
	}

	// 备份根目录不可写 → 同步 QD_020 backup_root_unwritable。
	badBase := t.TempDir()
	badPanel := filepath.Join(badBase, "panel")
	if err := os.MkdirAll(badPanel, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badPanel, BackupDirName), []byte("not-a-dir"), 0o600); err != nil {
		t.Fatal(err)
	}
	qBad := NewQuickDeploy(compose, db, nil, st, &memAudit{}, WithPanelDataDir(badPanel))
	ec := wantERC(t, qBad.errBackup(ctx, actor, "bk-app"), "QD_020")
	if ec.Data().(map[string]any)["reason"] != "backup_root_unwritable" {
		t.Fatalf("unwritable data = %v", ec.Data())
	}
}

func (q *QuickDeploy) errBackup(ctx context.Context, actor *authsvc.Identity, project string) error {
	_, err := q.Backup(ctx, actor, BackupRequest{Project: project})
	return err
}

func keysOf(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestTaskListDetailAndRecover(t *testing.T) {
	compose := &fakeCompose{}
	q, st, panelDir, sqlDB := newTestQuick(t, compose, nil, nil)
	_ = sqlDB
	ctx := context.Background()
	actor := testActor()

	// 校验：非法筛选 / 分页。
	if _, err := q.TaskList(ctx, "", "bogus", "", 1, 10); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("bad action err = %v", err)
	}
	if _, err := q.TaskList(ctx, "", "", "bogus", 1, 10); errCodeOf(err) != "AUTH_012" {
		t.Fatalf("bad status err = %v", err)
	}
	// 详情不存在 → APP_008 data.kind=deploy。
	ec := wantERC(t, q.errTaskDetail(ctx, 999), "APP_008")
	if ec.Data().(map[string]any)["kind"] != "deploy" {
		t.Fatalf("detail not found data = %v", ec.Data())
	}

	// 恢复：pending/running 任务终态化 + running 备份 failed + .partial 清理。
	tid1, _ := st.DeployTask().Create(ctx, storequick.DeployTask{Project: "p1", Action: "upgrade", RequestedBy: "admin"})
	tid2, _ := st.DeployTask().Create(ctx, storequick.DeployTask{Project: "p2", Action: "backup", RequestedBy: "admin"})
	if err := st.DeployTask().MarkRunning(ctx, tid2); err != nil {
		t.Fatal(err)
	}
	bid, _ := st.DeployBackup().Create(ctx, storequick.DeployBackup{Project: "p2", TaskID: tid2, CreatedBy: "admin"})
	partialDir := filepath.Join(panelDir, BackupDirName, "p2")
	if err := os.MkdirAll(partialDir, 0o700); err != nil {
		t.Fatal(err)
	}
	partialFile := filepath.Join(partialDir, "p2-x.tar.gz.partial")
	if err := os.WriteFile(partialFile, []byte("half"), 0o600); err != nil {
		t.Fatal(err)
	}
	q.RecoverInFlight(ctx)
	t1, _ := st.DeployTask().GetByID(ctx, tid1)
	t2, _ := st.DeployTask().GetByID(ctx, tid2)
	if t1.Status != DeployTaskFailed || t1.Reason != "面板重启中断" || t1.ErrorCode != "QD_019" {
		t.Fatalf("recovered upgrade task = %+v", t1)
	}
	if t2.Status != DeployTaskFailed || t2.Reason != "面板重启中断" || t2.ErrorCode != "QD_020" {
		t.Fatalf("recovered backup task = %+v", t2)
	}
	b, _ := st.DeployBackup().GetByID(ctx, bid)
	if b.Status != BackupStatusFailed {
		t.Fatalf("recovered backup = %+v", b)
	}
	if _, err := os.Stat(partialFile); !os.IsNotExist(err) {
		t.Fatalf("partial file should be removed: %v", err)
	}

	// task-list 两角色数据 / 分页 / 过滤 / 时长。
	_ = actor
	q2, st2, _, _ := newTestQuick(t, compose, nil, nil, WithSyncTasks())
	base := t.TempDir()
	dir := filepath.Join(base, "tl-app")
	makeInstallDir(t, dir, true)
	seedApp(t, st2, storequick.App{Project: "tl-app", TemplateID: "halo", Directory: dir, HostPort: 8090, CreatedBy: "admin", Image: "halohub/halo:2.20"})
	out, err := q2.Upgrade(ctx, actor, "tl-app")
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := q2.TaskList(ctx, "tl-app", "upgrade", "succeeded", 1, 10)
	if err != nil || tasks.Total != 1 || len(tasks.Items) != 1 || tasks.Items[0].ID != out.TaskID ||
		tasks.Items[0].DurationMs == nil || tasks.Items[0].RequestedBy != "admin" {
		t.Fatalf("task list = %+v err=%v", tasks, err)
	}
}

func (q *QuickDeploy) errTaskDetail(ctx context.Context, id int64) error {
	_, err := q.TaskDetail(ctx, id)
	return err
}

func TestDeployTaskRetentionKeep100(t *testing.T) {
	q, st, _, _ := newTestQuick(t, nil, nil, nil)
	ctx := context.Background()
	for i := 0; i < 105; i++ {
		id, err := st.DeployTask().Create(ctx, storequick.DeployTask{
			Project: "p" + strconv.Itoa(i), Action: "upgrade", RequestedBy: "admin",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := st.DeployTask().Finish(ctx, id, "succeeded", "", "", ""); err != nil {
			t.Fatal(err)
		}
	}
	taskID, _, err := q.createDeployTask(ctx, testActor(), "new-proj", "upgrade", false,
		AuditActionAppUpgraded, map[string]any{"project": "new-proj"})
	if err != nil {
		t.Fatalf("create task with retention: %v", err)
	}
	total, err := st.DeployTask().Count(ctx)
	if err != nil || total != DeployTaskKeep {
		t.Fatalf("task count after prune = %d err=%v, want %d", total, err, DeployTaskKeep)
	}
	if _, err := st.DeployTask().GetByID(ctx, 1); !errors.Is(err, storequick.ErrTaskNotFound) {
		t.Fatalf("oldest task should be pruned: %v", err)
	}
	if got, err := st.DeployTask().GetByID(ctx, taskID); err != nil || got.Status != DeployTaskPending {
		t.Fatalf("new task = %+v err=%v", got, err)
	}
}
