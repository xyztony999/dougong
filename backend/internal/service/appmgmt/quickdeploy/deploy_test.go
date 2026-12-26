package quickdeploy

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/service/audit"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

func intPtr(v int) *int             { return &v }
func int64Ptr(v int64) *int64       { return &v }
func float64Ptr(v float64) *float64 { return &v }

func TestCreateValidationOrderAndCodes(t *testing.T) {
	base, panelDir := newBase(t)
	store := newQuickStore(t)
	compose := &fakeCompose{}
	db := &fakeDB{}
	site := &fakeSite{}
	aud := &memAudit{}
	q := NewQuickDeploy(compose, db, site, store, aud, WithPanelDataDir(panelDir))
	ctx := context.Background()
	actor := testActor()

	existingFile := filepath.Join(base, "plain-file")
	if err := os.WriteFile(existingFile, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := string(filepath.Separator)
	if vol := filepath.VolumeName(base); vol != "" {
		root = vol + string(filepath.Separator)
	}
	// 预置同名记录（冲突）。
	if _, err := store.Create(ctx, storequick.App{
		Project: "taken", TemplateID: "halo", Directory: filepath.Join(base, "taken"),
		HostPort: 8090, CreatedBy: "admin",
	}); err != nil {
		t.Fatal(err)
	}
	// 外来 compose 文件。
	for _, name := range []string{"compose.yaml", "compose.yml", "docker-compose.yml"} {
		proj := "conf-" + strings.ReplaceAll(name, ".", "-")
		dir := filepath.Join(base, "apps", proj)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("services: {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	okDir := filepath.Join(base, "apps", "valid-dir")
	cases := []struct {
		name   string
		req    CreateRequest
		symbol string
	}{
		{"unknown template before dir", CreateRequest{TemplateID: "nope", Directory: ""}, "QD_001"},
		{"empty dir", CreateRequest{TemplateID: "cloudreve", Directory: ""}, "QD_002"},
		{"relative dir", CreateRequest{TemplateID: "cloudreve", Directory: "relative/app"}, "QD_002"},
		{"root dir", CreateRequest{TemplateID: "cloudreve", Directory: root}, "QD_002"},
		{"panel data dir", CreateRequest{TemplateID: "cloudreve", Directory: panelDir}, "QD_002"},
		{"panel data subdir", CreateRequest{TemplateID: "cloudreve", Directory: filepath.Join(panelDir, "sub")}, "QD_002"},
		{"existing file as dir", CreateRequest{TemplateID: "cloudreve", Directory: existingFile}, "QD_002"},
		{"port zero", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 0}, "QD_003"},
		{"port too big", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 65536}, "QD_003"},
		{"project uppercase", CreateRequest{TemplateID: "cloudreve", Directory: filepath.Join(base, "apps", "BadName"), HostPort: 5212}, "QD_004"},
		{"project leading hyphen", CreateRequest{TemplateID: "cloudreve", Directory: filepath.Join(base, "apps", "-bad"), HostPort: 5212}, "QD_004"},
		{"record exists", CreateRequest{TemplateID: "cloudreve", Directory: filepath.Join(base, "taken"), HostPort: 5212}, "QD_004"},
		{"compose.yaml conflict", CreateRequest{TemplateID: "cloudreve", Directory: filepath.Join(base, "apps", "conf-compose-yaml"), HostPort: 5212}, "QD_004"},
		{"compose.yml conflict", CreateRequest{TemplateID: "cloudreve", Directory: filepath.Join(base, "apps", "conf-compose-yml"), HostPort: 5212}, "QD_004"},
		{"foreign docker-compose.yml conflict", CreateRequest{TemplateID: "cloudreve", Directory: filepath.Join(base, "apps", "conf-docker-compose-yml"), HostPort: 5212}, "QD_004"},
		{"https without domain", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, HTTPS: true}, "QD_011"},
		{"domain scheme", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, Domain: "http://example.com"}, "QD_011"},
		{"domain path", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, Domain: "example.com/path"}, "QD_011"},
		{"domain port", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, Domain: "example.com:80"}, "QD_011"},
		{"domain wildcard", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, Domain: "*.example.com"}, "QD_011"},
		{"domain space", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, Domain: "bad domain.com"}, "QD_011"},
		{"domain uppercase", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, Domain: "Example.com"}, "QD_011"},
		{"domain too long", CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, Domain: strings.Repeat("a", 254)}, "QD_011"},
		{"db missing", CreateRequest{TemplateID: "wordpress", Directory: filepath.Join(base, "apps", "wp-nodb"), HostPort: 8080}, "QD_008"},
		{"db zero", CreateRequest{TemplateID: "wordpress", Directory: filepath.Join(base, "apps", "wp-nodb"), HostPort: 8080, DBInstanceID: int64Ptr(0)}, "QD_008"},
	}
	for _, tc := range cases {
		if _, err := q.Create(ctx, actor, tc.req); err == nil {
			t.Fatalf("%s: expected error %s", tc.name, tc.symbol)
		} else {
			wantSymbol(t, err, tc.symbol)
		}
	}

	// 资源限制 AUTH_012 fields（单字段 / 双字段）。
	_, err := q.Create(ctx, actor, CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, MemoryLimitMB: intPtr(63)})
	ec := wantSymbol(t, err, "AUTH_012")
	if fields := validationFields(t, ec); fields["memoryLimitMb"] == "" {
		t.Fatalf("memoryLimitMb field missing: %+v", fields)
	}
	_, err = q.Create(ctx, actor, CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, CPULimit: float64Ptr(0.123)})
	ec = wantSymbol(t, err, "AUTH_012")
	if fields := validationFields(t, ec); fields["cpuLimit"] == "" {
		t.Fatalf("cpuLimit field missing: %+v", fields)
	}
	for _, cpu := range []float64{0.09, 64.01, 0} {
		_, err = q.Create(ctx, actor, CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212, CPULimit: float64Ptr(cpu)})
		ec = wantSymbol(t, err, "AUTH_012")
		if validationFields(t, ec)["cpuLimit"] == "" {
			t.Fatalf("cpu %v: cpuLimit field missing", cpu)
		}
	}
	_, err = q.Create(ctx, actor, CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212,
		MemoryLimitMB: intPtr(1048577), CPULimit: float64Ptr(0.1)})
	ec = wantSymbol(t, err, "AUTH_012")
	fields := validationFields(t, ec)
	if fields["memoryLimitMb"] == "" || fields["cpuLimit"] != "" {
		t.Fatalf("fields = %+v", fields)
	}
	_, err = q.Create(ctx, actor, CreateRequest{TemplateID: "cloudreve", Directory: okDir, HostPort: 5212,
		MemoryLimitMB: intPtr(10), CPULimit: float64Ptr(65)})
	ec = wantSymbol(t, err, "AUTH_012")
	if fields := validationFields(t, ec); fields["memoryLimitMb"] == "" || fields["cpuLimit"] == "" {
		t.Fatalf("both fields expected: %+v", fields)
	}

	// 数据库实例不可用 QD_008（校验失败原因透传）。
	db.validateErr = errors.New("实例连接不可达")
	_, err = q.Create(ctx, actor, CreateRequest{TemplateID: "wordpress", Directory: filepath.Join(base, "apps", "wp-dbdown"), HostPort: 8080, DBInstanceID: int64Ptr(9)})
	ec = wantSymbol(t, err, "QD_008")
	if !strings.Contains(reasonOf(ec), "实例连接不可达") {
		t.Fatalf("QD_008 reason = %q", reasonOf(ec))
	}

	// 校验失败不应产生任何执行副作用（不创建目录、不调 compose/建库/建站、不写审计）。
	if len(compose.runs) != 0 || len(db.calls) != 0 || len(site.calls) != 0 || len(aud.entries) != 0 {
		t.Fatalf("unexpected side effects: compose=%v db=%v site=%v audit=%d",
			compose.verbs(), db.ops(), site.ops(), len(aud.entries))
	}
	recs, err := store.List(ctx)
	if err != nil || len(recs) != 1 {
		t.Fatalf("store rows = %d err=%v", len(recs), err)
	}
	if _, statErr := os.Stat(okDir); !os.IsNotExist(statErr) {
		t.Fatalf("invalid create must not create dir %s", okDir)
	}
}

func TestValidateResourceLimitsBoundaries(t *testing.T) {
	valid := []CreateRequest{
		{MemoryLimitMB: intPtr(64), CPULimit: float64Ptr(0.1)},
		{MemoryLimitMB: intPtr(1048576), CPULimit: float64Ptr(64)},
		{CPULimit: float64Ptr(1.25)},
		{},
	}
	for _, req := range valid {
		if err := validateResourceLimits(req); err != nil {
			t.Fatalf("expected valid %+v, got %v", req, err)
		}
	}
	invalid := []CreateRequest{
		{MemoryLimitMB: intPtr(63)},
		{MemoryLimitMB: intPtr(1048577)},
		{CPULimit: float64Ptr(0.1 - 0.01)},
		{CPULimit: float64Ptr(64.01)},
		{CPULimit: float64Ptr(0.125)},
	}
	for _, req := range invalid {
		if err := validateResourceLimits(req); err == nil {
			t.Fatalf("expected invalid %+v", req)
		}
	}
}

func TestCreateWordPressWithDatabaseSuccess(t *testing.T) {
	base, panelDir := newBase(t)
	dir := filepath.Join(base, "apps", "wp-blog")
	store := newQuickStore(t)
	compose := &fakeCompose{facts: []dockerx.ComposeProjectFact{runningFact("wp-blog", dir)}}
	db := &fakeDB{target: DatabaseInstance{ID: 5, Port: 3306, Engine: "mysql"}}
	site := &fakeSite{}
	aud := &memAudit{}
	q := NewQuickDeploy(compose, db, site, store, aud, WithPanelDataDir(panelDir))
	ctx := context.Background()
	actor := testActor()

	res, err := q.Create(ctx, actor, CreateRequest{
		TemplateID: "wordpress", Directory: dir, HostPort: 8080,
		DBInstanceID: int64Ptr(5), MemoryLimitMB: intPtr(512), CPULimit: float64Ptr(0.5),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	// 数据库配套参数与顺序。
	if len(db.validated) != 1 || db.validated[0] != 5 {
		t.Fatalf("validated = %v", db.validated)
	}
	if got := db.ops(); len(got) != 3 || got[0] != "create_db" || got[1] != "create_user" || got[2] != "grant" {
		t.Fatalf("db ops = %v", got)
	}
	if c := db.calls[0]; c.instanceID != 5 || c.name != "qd_wp_blog" || c.charset != "utf8mb4" {
		t.Fatalf("create_db call = %+v", c)
	}
	if c := db.calls[1]; c.instanceID != 5 || c.user != "qd_wp_blog" || c.host != "%" || !isStrongPassword(c.password) {
		t.Fatalf("create_user call = %+v", c)
	}
	dbPassword := db.calls[1].password
	if c := db.calls[2]; c.instanceID != 5 || c.user != "qd_wp_blog" || c.host != "%" ||
		c.database != "qd_wp_blog" || c.level != "all" {
		t.Fatalf("grant call = %+v", c)
	}
	if len(site.calls) != 0 {
		t.Fatalf("site should not be called without domain: %v", site.ops())
	}
	// compose up。
	if got := compose.verbs(); len(got) != 1 || got[0] != dockerx.VerbUp {
		t.Fatalf("compose verbs = %v", got)
	}
	run := compose.runs[0]
	if run.fact.Project != "wp-blog" || run.fact.WorkingDir != dir ||
		run.fact.ConfigFile != filepath.Join(dir, "docker-compose.yml") {
		t.Fatalf("compose fact = %+v", run.fact)
	}
	// compose 文件内容与 0600 权限。
	bodyBytes, err := os.ReadFile(filepath.Join(dir, "docker-compose.yml"))
	if err != nil {
		t.Fatalf("read compose: %v", err)
	}
	body := string(bodyBytes)
	for _, want := range []string{
		"# dougong-quick-deploy\n# template=wordpress\n",
		"    image: wordpress:6-apache\n",
		"      - \"8080:80\"\n",
		"      - ./data:/var/www/html\n",
		`      WORDPRESS_DB_HOST: "host.docker.internal:3306"`,
		`      WORDPRESS_DB_NAME: "qd_wp_blog"`,
		`      WORDPRESS_DB_USER: "qd_wp_blog"`,
		`      WORDPRESS_DB_PASSWORD: "` + dbPassword + `"`,
		`      - "host.docker.internal:host-gateway"`,
		`    mem_limit: "512m"`,
		`    cpus: "0.5"`,
	} {
		if want != "" && !strings.Contains(body, want) {
			t.Fatalf("compose missing %q:\n%s", want, body)
		}
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dir, "docker-compose.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("compose mode = %o, want 600", info.Mode().Perm())
		}
	}
	// 响应。
	if res.App.Project != "wp-blog" || res.App.TemplateID != "wordpress" ||
		res.App.TemplateName != "WordPress" || res.App.Directory != dir ||
		res.App.HostPort != 8080 || res.App.Domain != "" || res.App.HTTPS ||
		res.App.SiteID != "" || res.App.DBInstanceID == nil || *res.App.DBInstanceID != 5 ||
		res.App.DBName != "qd_wp_blog" || res.App.DBUser != "qd_wp_blog" ||
		res.App.Status != StatusRunning || res.App.Containers.Total != 1 ||
		res.App.Containers.Running != 1 || res.App.AccessURL != "" ||
		res.App.CreatedBy != "admin" || res.App.CreatedAt == "" {
		t.Fatalf("app item = %+v", res.App)
	}
	if res.Credentials.Database == nil {
		t.Fatal("database credentials missing")
	}
	if c := *res.Credentials.Database; c.Host != "host.docker.internal" || c.Port != 3306 ||
		c.Name != "qd_wp_blog" || c.User != "qd_wp_blog" || c.Password != dbPassword {
		t.Fatalf("database credentials = %+v", c)
	}
	if res.Credentials.Admin != nil {
		t.Fatalf("unexpected admin credentials: %+v", res.Credentials.Admin)
	}
	if res.Warnings == nil || len(res.Warnings) != 0 {
		t.Fatalf("warnings = %#v", res.Warnings)
	}
	// 记录落库（不含密码，https 为 false）。
	rec, err := store.GetByProject(ctx, "wp-blog")
	if err != nil {
		t.Fatalf("store get: %v", err)
	}
	if rec.TemplateID != "wordpress" || rec.Directory != dir || rec.HostPort != 8080 ||
		rec.Domain != "" || rec.HTTPS || rec.SiteID != "" || rec.DBInstanceID == nil ||
		*rec.DBInstanceID != 5 || rec.DBName != "qd_wp_blog" || rec.DBUser != "qd_wp_blog" ||
		rec.CreatedBy != "admin" {
		t.Fatalf("stored record = %+v", rec)
	}
	// 审计成功，detail 不含密码。
	if len(aud.entries) != 1 {
		t.Fatalf("audit entries = %d", len(aud.entries))
	}
	e := aud.entries[0]
	if e.Action != AuditActionCreated || e.Result != audit.ResultSuccess ||
		e.ObjectType != auditObjectType || e.ObjectID != "wp-blog" || e.Category != audit.CategoryChange ||
		e.Source != audit.SourceWeb || e.ActorName != "admin" {
		t.Fatalf("audit entry = %+v", e)
	}
	detail := auditDetailJSON(t, e)
	for _, want := range []string{`"templateId":"wordpress"`, `"project":"wp-blog"`, `"dbName":"qd_wp_blog"`, `"dbInstanceId":5`, `"https":false`} {
		if !strings.Contains(detail, want) {
			t.Fatalf("audit detail missing %s: %s", want, detail)
		}
	}
	requireNoPassword(t, detail, dbPassword)
}

func TestCreateNextcloudDomainHTTPSReusesCert(t *testing.T) {
	base, panelDir := newBase(t)
	dir := filepath.Join(base, "apps", "nc-cloud")
	store := newQuickStore(t)
	compose := &fakeCompose{facts: []dockerx.ComposeProjectFact{runningFact("nc-cloud", dir)}}
	db := &fakeDB{target: DatabaseInstance{ID: 4, Port: 3307, Engine: "mariadb"}}
	site := &fakeSite{
		createSiteID: "site-42",
		certs: []CertInfo{
			{ID: 1, PrimaryDomain: "cloud.example.com", Domains: []string{"cloud.example.com"}, Status: "expired"},
			{ID: 9, PrimaryDomain: "*.example.com", Domains: []string{"*.example.com"}, Status: "valid"},
		},
	}
	aud := &memAudit{}
	q := NewQuickDeploy(compose, db, site, store, aud, WithPanelDataDir(panelDir))
	ctx := context.Background()

	res, err := q.Create(ctx, testActor(), CreateRequest{
		TemplateID: "nextcloud", Directory: dir, HostPort: 8082,
		Domain: "cloud.example.com", HTTPS: true, DBInstanceID: int64Ptr(4),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got := site.ops(); len(got) != 4 || got[0] != "create_site" || got[1] != "cert_list" ||
		got[2] != "update_site" || got[3] != "cert_deploy" {
		t.Fatalf("site ops = %v", got)
	}
	if c := site.calls[0]; c.domain != "cloud.example.com" || c.port != 8082 {
		t.Fatalf("create site call = %+v", c)
	}
	if c := site.calls[2]; c.siteID != "site-42" || c.domain != "cloud.example.com" ||
		len(c.listen) != 2 || c.listen[0] != "80" || c.listen[1] != "443 ssl" {
		t.Fatalf("update site call = %+v", c)
	}
	if c := site.calls[3]; c.certID != 9 || c.siteID != "site-42" {
		t.Fatalf("cert deploy call = %+v", c)
	}
	if len(res.Warnings) != 0 {
		t.Fatalf("warnings = %+v", res.Warnings)
	}
	if res.Credentials.Admin == nil || res.Credentials.Admin.Username != "admin" ||
		!isStrongPassword(res.Credentials.Admin.Password) {
		t.Fatalf("admin credentials = %+v", res.Credentials.Admin)
	}
	if res.Credentials.Database == nil || res.Credentials.Database.Port != 3307 {
		t.Fatalf("db credentials = %+v", res.Credentials.Database)
	}
	dbPassword := db.calls[1].password
	adminPassword := res.Credentials.Admin.Password
	if res.App.SiteID != "site-42" || !res.App.HTTPS || res.App.Domain != "cloud.example.com" ||
		res.App.AccessURL != "https://cloud.example.com" || res.App.Status != StatusRunning {
		t.Fatalf("app item = %+v", res.App)
	}
	bodyBytes, _ := os.ReadFile(filepath.Join(dir, "docker-compose.yml"))
	body := string(bodyBytes)
	for _, want := range []string{
		`      NEXTCLOUD_ADMIN_USER: "admin"`,
		`      NEXTCLOUD_ADMIN_PASSWORD: "` + adminPassword + `"`,
		`      NEXTCLOUD_TRUSTED_DOMAINS: "cloud.example.com"`,
		`      MYSQL_HOST: "host.docker.internal:3307"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("compose missing %q:\n%s", want, body)
		}
	}
	rec, err := store.GetByProject(ctx, "nc-cloud")
	if err != nil {
		t.Fatalf("store get: %v", err)
	}
	if !rec.HTTPS || rec.SiteID != "site-42" || rec.Domain != "cloud.example.com" {
		t.Fatalf("record = %+v", rec)
	}
	if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultSuccess {
		t.Fatalf("audit = %+v", aud.entries)
	}
	detail := auditDetailJSON(t, aud.entries[0])
	requireNoPassword(t, detail, dbPassword, adminPassword)
	if !strings.Contains(detail, `"https":true`) || !strings.Contains(detail, `"siteId":"site-42"`) {
		t.Fatalf("audit detail = %s", detail)
	}
}

func TestCreateHTTPSWarningsKeepHTTP(t *testing.T) {
	t.Run("no certificate", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "cr-nocert")
		store := newQuickStore(t)
		compose := &fakeCompose{facts: []dockerx.ComposeProjectFact{runningFact("cr-nocert", dir)}}
		site := &fakeSite{createSiteID: "site-1"}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, nil, site, store, aud, WithPanelDataDir(panelDir))

		res, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "cloudreve", Directory: dir, HostPort: 5212,
			Domain: "app.example.com", HTTPS: true,
		})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		if len(res.Warnings) != 1 || res.Warnings[0].Kind != WarnHTTPSNoCertificate || res.Warnings[0].Message == "" {
			t.Fatalf("warnings = %+v", res.Warnings)
		}
		if got := site.ops(); len(got) != 2 || got[0] != "create_site" || got[1] != "cert_list" {
			t.Fatalf("site ops = %v", got)
		}
		if res.App.HTTPS || res.App.AccessURL != "http://app.example.com" || res.App.SiteID != "site-1" {
			t.Fatalf("app item = %+v", res.App)
		}
		if res.Credentials.Database != nil || res.Credentials.Admin != nil {
			t.Fatalf("credentials should be empty: %+v", res.Credentials)
		}
		rec, err := store.GetByProject(context.Background(), "cr-nocert")
		if err != nil || rec.HTTPS || rec.SiteID != "site-1" {
			t.Fatalf("record = %+v err=%v", rec, err)
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultSuccess {
			t.Fatalf("audit = %+v", aud.entries)
		}
	})

	t.Run("cert deploy failure reverts listen", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "cr-deployfail")
		store := newQuickStore(t)
		compose := &fakeCompose{facts: []dockerx.ComposeProjectFact{runningFact("cr-deployfail", dir)}}
		site := &fakeSite{
			createSiteID: "site-7",
			certs: []CertInfo{
				{ID: 5, PrimaryDomain: "app.example.com", Domains: []string{"app.example.com"}, Status: "valid"},
			},
			certDeployErr: errors.New("nginx reload failed"),
		}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, nil, site, store, aud, WithPanelDataDir(panelDir))

		res, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "cloudreve", Directory: dir, HostPort: 5212,
			Domain: "app.example.com", HTTPS: true,
		})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		if len(res.Warnings) != 1 || res.Warnings[0].Kind != WarnHTTPSAttachFailed || res.Warnings[0].Message == "" {
			t.Fatalf("warnings = %+v", res.Warnings)
		}
		if got := site.ops(); len(got) != 5 || got[0] != "create_site" || got[1] != "cert_list" ||
			got[2] != "update_site" || got[3] != "cert_deploy" || got[4] != "update_site" {
			t.Fatalf("site ops = %v", got)
		}
		if c := site.calls[2]; len(c.listen) != 2 || c.listen[1] != "443 ssl" {
			t.Fatalf("first update = %+v", c)
		}
		if c := site.calls[4]; len(c.listen) != 1 || c.listen[0] != "80" {
			t.Fatalf("revert update = %+v", c)
		}
		if res.App.HTTPS || res.App.AccessURL != "http://app.example.com" {
			t.Fatalf("app item = %+v", res.App)
		}
		rec, err := store.GetByProject(context.Background(), "cr-deployfail")
		if err != nil || rec.HTTPS {
			t.Fatalf("record = %+v err=%v", rec, err)
		}
	})

	t.Run("site update failure", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "cr-updatefail")
		store := newQuickStore(t)
		compose := &fakeCompose{facts: []dockerx.ComposeProjectFact{runningFact("cr-updatefail", dir)}}
		site := &fakeSite{
			certs: []CertInfo{
				{ID: 5, PrimaryDomain: "app.example.com", Domains: []string{"app.example.com"}, Status: "expiring_soon"},
			},
			updateErr: errors.New("update failed"),
		}
		q := NewQuickDeploy(compose, nil, site, store, &memAudit{}, WithPanelDataDir(panelDir))
		res, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "cloudreve", Directory: dir, HostPort: 5212,
			Domain: "app.example.com", HTTPS: true,
		})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		if len(res.Warnings) != 1 || res.Warnings[0].Kind != WarnHTTPSAttachFailed {
			t.Fatalf("warnings = %+v", res.Warnings)
		}
		if got := site.ops(); len(got) != 3 || got[2] != "update_site" {
			t.Fatalf("site ops = %v", got)
		}
		if res.App.HTTPS {
			t.Fatalf("app should stay http: %+v", res.App)
		}
	})
}

func TestCreateReusesPanelComposeAndLimitsBoundaries(t *testing.T) {
	base, panelDir := newBase(t)
	dir := filepath.Join(base, "apps", "existing-panel")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docker-compose.yml"),
		[]byte(quickMarker+"# template=old\nservices: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := newQuickStore(t)
	compose := &fakeCompose{facts: []dockerx.ComposeProjectFact{runningFact("existing-panel", dir)}}
	db := &fakeDB{validateErr: errors.New("should not validate for non-db template")}
	site := &fakeSite{}
	aud := &memAudit{}
	q := NewQuickDeploy(compose, db, site, store, aud, WithPanelDataDir(panelDir))

	res, err := q.Create(context.Background(), testActor(), CreateRequest{
		TemplateID: "cloudreve", Directory: dir, HostPort: 5212,
		DBInstanceID: int64Ptr(99), MemoryLimitMB: intPtr(64), CPULimit: float64Ptr(0.1),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(db.validated) != 0 || len(db.calls) != 0 {
		t.Fatalf("db must not be touched for non-db template: validated=%v calls=%v", db.validated, db.ops())
	}
	if res.App.Status != StatusRunning || res.App.TemplateName != "Cloudreve" {
		t.Fatalf("app = %+v", res.App)
	}
	if res.Credentials.Database != nil || res.Credentials.Admin != nil {
		t.Fatalf("credentials = %+v", res.Credentials)
	}
	body, _ := os.ReadFile(filepath.Join(dir, "docker-compose.yml"))
	text := string(body)
	if !strings.HasPrefix(text, quickMarker+"# template=cloudreve\n") ||
		!strings.Contains(text, `    mem_limit: "64m"`) || !strings.Contains(text, `    cpus: "0.1"`) {
		t.Fatalf("compose = %s", text)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dir, "docker-compose.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("mode = %o, want 600", info.Mode().Perm())
		}
	}
}

func TestCreateRollbackOnDBFailures(t *testing.T) {
	t.Run("create user fails", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "wp-userfail")
		store := newQuickStore(t)
		compose := &fakeCompose{}
		db := &fakeDB{errByOp: map[string]error{"create_user": errors.New("user boom")}}
		site := &fakeSite{}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, db, site, store, aud, WithPanelDataDir(panelDir))
		_, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "wordpress", Directory: dir, HostPort: 8080, DBInstanceID: int64Ptr(7),
		})
		ec := wantSymbol(t, err, "QD_009")
		if !strings.Contains(reasonOf(ec), "user boom") {
			t.Fatalf("reason = %q", reasonOf(ec))
		}
		if got := db.ops(); len(got) != 3 || got[0] != "create_db" || got[1] != "create_user" || got[2] != "delete_db" {
			t.Fatalf("db ops = %v", got)
		}
		if len(compose.runs) != 0 || len(site.calls) != 0 {
			t.Fatalf("compose/site should not run: %v %v", compose.verbs(), site.ops())
		}
		if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
			t.Fatal("dir should not be created")
		}
		if _, err := store.GetByProject(context.Background(), "wp-userfail"); !errors.Is(err, storequick.ErrNotFound) {
			t.Fatalf("record should not exist: %v", err)
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure ||
			aud.entries[0].Action != AuditActionCreated {
			t.Fatalf("audit = %+v", aud.entries)
		}
		detail := auditDetailJSON(t, aud.entries[0])
		if !strings.Contains(detail, `"error":"QD_009"`) {
			t.Fatalf("detail = %s", detail)
		}
		requireNoPassword(t, detail, db.calls[1].password)
	})

	t.Run("grant fails", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "wp-grantfail")
		store := newQuickStore(t)
		compose := &fakeCompose{}
		db := &fakeDB{errByOp: map[string]error{"grant": errors.New("grant denied")}}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, db, &fakeSite{}, store, aud, WithPanelDataDir(panelDir))
		_, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "wordpress", Directory: dir, HostPort: 8080, DBInstanceID: int64Ptr(7),
		})
		ec := wantSymbol(t, err, "QD_009")
		if !strings.Contains(reasonOf(ec), "grant denied") {
			t.Fatalf("reason = %q", reasonOf(ec))
		}
		wantOps := []string{"create_db", "create_user", "grant", "delete_user", "delete_db"}
		got := db.ops()
		if len(got) != len(wantOps) {
			t.Fatalf("db ops = %v", got)
		}
		for i := range wantOps {
			if got[i] != wantOps[i] {
				t.Fatalf("db ops = %v, want %v", got, wantOps)
			}
		}
		if got := db.calls[3]; got.user != "qd_wp_grantfail" || got.host != "%" {
			t.Fatalf("delete_user call = %+v", got)
		}
		if got := db.calls[4]; got.name != "qd_wp_grantfail" {
			t.Fatalf("delete_db call = %+v", got)
		}
		if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
			t.Fatal("dir should not be created")
		}
		requireNoPassword(t, auditDetailJSON(t, aud.entries[0]), db.calls[1].password)
	})
}

func TestCreateRollbackOnComposeFailure(t *testing.T) {
	t.Run("compose up error", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "wp-upfail")
		store := newQuickStore(t)
		compose := &fakeCompose{runErrByVerb: map[string]error{
			dockerx.VerbUp: &dockerx.ExecError{Verb: "compose up", Reason: "image pull denied\nextra line"},
		}}
		db := &fakeDB{}
		site := &fakeSite{}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, db, site, store, aud, WithPanelDataDir(panelDir))
		_, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "wordpress", Directory: dir, HostPort: 8080, DBInstanceID: int64Ptr(7),
		})
		ec := wantSymbol(t, err, "QD_005")
		if reasonOf(ec) != "image pull denied" {
			t.Fatalf("reason = %q, want first line", reasonOf(ec))
		}
		if got := compose.verbs(); len(got) != 2 || got[0] != dockerx.VerbUp || got[1] != dockerx.VerbDown {
			t.Fatalf("compose verbs = %v", got)
		}
		wantDB := []string{"create_db", "create_user", "grant", "delete_user", "delete_db"}
		if got := db.ops(); strings.Join(got, ",") != strings.Join(wantDB, ",") {
			t.Fatalf("db ops = %v, want %v", got, wantDB)
		}
		if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
			t.Fatal("new directory should be removed on rollback")
		}
		if _, err := store.GetByProject(context.Background(), "wp-upfail"); !errors.Is(err, storequick.ErrNotFound) {
			t.Fatalf("record should not exist: %v", err)
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
			t.Fatalf("audit = %+v", aud.entries)
		}
		detail := auditDetailJSON(t, aud.entries[0])
		if !strings.Contains(detail, `"error":"QD_005"`) {
			t.Fatalf("detail = %s", detail)
		}
		requireNoPassword(t, detail, db.calls[1].password)
	})

	t.Run("compose executable missing", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "cr-nodocker")
		store := newQuickStore(t)
		compose := &fakeCompose{runErrByVerb: map[string]error{
			dockerx.VerbUp: &dockerx.ExecError{Verb: "compose up", Reason: `exec: "docker": executable file not found in $PATH`},
		}}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, nil, nil, store, aud, WithPanelDataDir(panelDir))
		_, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "cloudreve", Directory: dir, HostPort: 5212,
		})
		wantSymbol(t, err, "QD_006")
		if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
			t.Fatal("dir should be removed on rollback")
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
			t.Fatalf("audit = %+v", aud.entries)
		}
		if detail := auditDetailJSON(t, aud.entries[0]); !strings.Contains(detail, `"error":"QD_006"`) {
			t.Fatalf("detail = %s", detail)
		}
	})

	t.Run("compose runner nil", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "cr-nilrunner")
		store := newQuickStore(t)
		aud := &memAudit{}
		q := NewQuickDeploy(nil, nil, nil, store, aud, WithPanelDataDir(panelDir))
		_, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "cloudreve", Directory: dir, HostPort: 5212,
		})
		wantSymbol(t, err, "QD_006")
		if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
			t.Fatal("dir should be removed when compose is unavailable")
		}
	})
}

func TestCreateRollbackOnSiteAndStoreFailures(t *testing.T) {
	t.Run("site create fails", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "wp-sitefail")
		store := newQuickStore(t)
		compose := &fakeCompose{}
		db := &fakeDB{}
		site := &fakeSite{createErr: errors.New("site already exists")}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, db, site, store, aud, WithPanelDataDir(panelDir))
		_, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "wordpress", Directory: dir, HostPort: 8080,
			Domain: "blog.example.com", DBInstanceID: int64Ptr(7),
		})
		ec := wantSymbol(t, err, "QD_010")
		if !strings.Contains(reasonOf(ec), "site already exists") {
			t.Fatalf("reason = %q", reasonOf(ec))
		}
		if got := compose.verbs(); len(got) != 2 || got[0] != dockerx.VerbUp || got[1] != dockerx.VerbDown {
			t.Fatalf("compose verbs = %v", got)
		}
		wantDB := []string{"create_db", "create_user", "grant", "delete_user", "delete_db"}
		if got := db.ops(); strings.Join(got, ",") != strings.Join(wantDB, ",") {
			t.Fatalf("db ops = %v, want %v", got, wantDB)
		}
		if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
			t.Fatal("dir should be removed")
		}
		if _, err := store.GetByProject(context.Background(), "wp-sitefail"); !errors.Is(err, storequick.ErrNotFound) {
			t.Fatalf("record should not exist: %v", err)
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
			t.Fatalf("audit = %+v", aud.entries)
		}
		if detail := auditDetailJSON(t, aud.entries[0]); !strings.Contains(detail, `"error":"QD_010"`) {
			t.Fatalf("detail = %s", detail)
		}
	})

	t.Run("store insert fails", func(t *testing.T) {
		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "cr-storefail")
		realStore := newQuickStore(t)
		store := &failingStore{Store: realStore, createErr: errors.New("db locked")}
		compose := &fakeCompose{}
		site := &fakeSite{createSiteID: "site-77"}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, nil, site, store, aud, WithPanelDataDir(panelDir))
		_, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "cloudreve", Directory: dir, HostPort: 5212,
			Domain: "demo.example.com",
		})
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "db locked") {
			t.Fatalf("err = %v", err)
		}
		if got := compose.verbs(); len(got) != 2 || got[1] != dockerx.VerbDown {
			t.Fatalf("compose verbs = %v", got)
		}
		if got := site.ops(); len(got) != 2 || got[0] != "create_site" || got[1] != "delete_site" {
			t.Fatalf("site ops = %v", got)
		}
		if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
			t.Fatal("dir should be removed")
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
			t.Fatalf("audit = %+v", aud.entries)
		}
		if detail := auditDetailJSON(t, aud.entries[0]); !strings.Contains(detail, `"error":"INTERNAL"`) {
			t.Fatalf("detail = %s", detail)
		}
	})

	t.Run("rollback failures keep main error", func(t *testing.T) {
		var buf bytes.Buffer
		prev := slog.Default()
		slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
		defer slog.SetDefault(prev)

		base, panelDir := newBase(t)
		dir := filepath.Join(base, "apps", "wp-rollbackfail")
		store := newQuickStore(t)
		compose := &fakeCompose{runErrByVerb: map[string]error{
			dockerx.VerbUp:   &dockerx.ExecError{Verb: "compose up", Reason: "up failed"},
			dockerx.VerbDown: &dockerx.ExecError{Verb: "compose down", Reason: "down failed"},
		}}
		db := &fakeDB{errByOp: map[string]error{
			"delete_user": errors.New("drop user failed"),
			"delete_db":   errors.New("drop db failed"),
		}}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, db, &fakeSite{}, store, aud, WithPanelDataDir(panelDir))
		_, err := q.Create(context.Background(), testActor(), CreateRequest{
			TemplateID: "wordpress", Directory: dir, HostPort: 8080, DBInstanceID: int64Ptr(7),
		})
		wantSymbol(t, err, "QD_005")
		if !strings.Contains(buf.String(), "rollback compose down failed") {
			t.Fatalf("expected rollback warn log: %s", buf.String())
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
			t.Fatalf("audit = %+v", aud.entries)
		}
	})
}
