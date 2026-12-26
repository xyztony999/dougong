package quickdeploy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

func seedApp(t *testing.T, store *storequick.Store, rec storequick.App) storequick.App {
	t.Helper()
	if _, err := store.Create(context.Background(), rec); err != nil {
		t.Fatalf("seed %s: %v", rec.Project, err)
	}
	got, err := store.GetByProject(context.Background(), rec.Project)
	if err != nil {
		t.Fatalf("seed load %s: %v", rec.Project, err)
	}
	return got
}

func makeInstallDir(t *testing.T, dir string, withCompose bool) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if withCompose {
		if err := os.WriteFile(filepath.Join(dir, composeFileName),
			[]byte(quickMarker+"# template=test\nservices: {}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListStatusesAndItems(t *testing.T) {
	base := t.TempDir()
	store := newQuickStore(t)
	compileDir := func(project string) string {
		dir := filepath.Join(base, project)
		makeInstallDir(t, dir, true)
		return dir
	}
	runDir := compileDir("run-app")
	partDir := compileDir("part-app")
	stopDir := compileDir("stop-app")
	nofileDir := filepath.Join(base, "nofile-app")
	makeInstallDir(t, nofileDir, false)
	unlocDir := compileDir("unlocatable")

	seedApp(t, store, storequick.App{
		Project: "run-app", TemplateID: "wordpress", Directory: runDir,
		HostPort: 8080, Domain: "wp.example.com", HTTPS: true,
		DBInstanceID: int64Ptr(3), DBName: "qd_run_app", DBUser: "qd_run_app",
		CreatedBy: "admin",
	})
	seedApp(t, store, storequick.App{
		Project: "part-app", TemplateID: "halo", Directory: partDir,
		HostPort: 8090, CreatedBy: "admin",
	})
	seedApp(t, store, storequick.App{
		Project: "stop-app", TemplateID: "alist", Directory: stopDir,
		HostPort: 5244, Domain: "alist.example.com", CreatedBy: "admin",
	})
	seedApp(t, store, storequick.App{
		Project: "gone-app", TemplateID: "custom-x", Directory: filepath.Join(base, "gone-app"),
		HostPort: 9999, CreatedBy: "admin",
	})
	seedApp(t, store, storequick.App{
		Project: "nofile-app", TemplateID: "gitea", Directory: nofileDir,
		HostPort: 3000, CreatedBy: "admin",
	})
	seedApp(t, store, storequick.App{
		Project: "unlocatable", TemplateID: "gitea", Directory: unlocDir,
		HostPort: 3001, CreatedBy: "admin",
	})

	facts := []dockerx.ComposeProjectFact{
		{Project: "run-app", WorkingDir: runDir, ConfigFile: composeFilePath(runDir), Locatable: true,
			Containers: []dockerx.ComposeContainerRef{
				{ContainerID: "1", Name: "run-app-1", State: dockerx.StatusRunning},
				{ContainerID: "2", Name: "run-app-2", State: dockerx.StatusRunning},
			}},
		{Project: "part-app", WorkingDir: partDir, ConfigFile: composeFilePath(partDir), Locatable: true,
			Containers: []dockerx.ComposeContainerRef{
				{ContainerID: "3", Name: "part-app-1", State: dockerx.StatusRunning},
				{ContainerID: "4", Name: "part-app-2", State: dockerx.StatusPaused},
				{ContainerID: "5", Name: "part-app-3", State: "exited"},
			}},
		{Project: "stop-app", WorkingDir: stopDir, ConfigFile: composeFilePath(stopDir), Locatable: true,
			Containers: []dockerx.ComposeContainerRef{
				{ContainerID: "6", Name: "stop-app-1", State: "exited"},
				{ContainerID: "7", Name: "stop-app-2", State: "created"},
				{ContainerID: "8", Name: "stop-app-3", State: dockerx.StatusPaused},
			}},
		{Project: "nofile-app", WorkingDir: nofileDir, ConfigFile: composeFilePath(nofileDir), Locatable: true,
			Containers: []dockerx.ComposeContainerRef{
				{ContainerID: "9", Name: "nofile-app-1", State: dockerx.StatusRunning},
			}},
		{Project: "unlocatable", WorkingDir: unlocDir, ConfigFile: composeFilePath(unlocDir), Locatable: false,
			Missing: dockerx.MissingConfigFile,
			Containers: []dockerx.ComposeContainerRef{
				{ContainerID: "10", Name: "unlocatable-1", State: dockerx.StatusRunning},
			}},
	}
	q := NewQuickDeploy(&fakeCompose{facts: facts}, nil, nil, store, nil)
	out, err := q.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out.GeneratedAt == "" || len(out.Items) != 6 {
		t.Fatalf("list meta = %+v len=%d", out.GeneratedAt, len(out.Items))
	}
	// 倒序（后插入在前；created_at 相同按 id 倒序）。
	wantOrder := []string{"unlocatable", "nofile-app", "gone-app", "stop-app", "part-app", "run-app"}
	for i, want := range wantOrder {
		if out.Items[i].Project != want {
			t.Fatalf("order[%d] = %s, want %s", i, out.Items[i].Project, want)
		}
	}
	byProject := map[string]DeployedAppItem{}
	for _, it := range out.Items {
		byProject[it.Project] = it
	}
	if it := byProject["run-app"]; it.Status != StatusRunning || it.Containers != (ContainerCount{2, 2}) ||
		it.TemplateName != "WordPress" || it.AccessURL != "https://wp.example.com" ||
		it.DBInstanceID == nil || *it.DBInstanceID != 3 || it.DBName != "qd_run_app" ||
		it.DBUser != "qd_run_app" || it.CreatedAt == "" || it.CreatedBy != "admin" || !it.HTTPS {
		t.Fatalf("run-app = %+v", it)
	}
	if it := byProject["part-app"]; it.Status != StatusPartial || it.Containers != (ContainerCount{3, 1}) ||
		it.TemplateName != "Halo" || it.AccessURL != "" || it.DBInstanceID != nil {
		t.Fatalf("part-app = %+v", it)
	}
	if it := byProject["stop-app"]; it.Status != StatusStopped || it.Containers != (ContainerCount{3, 0}) ||
		it.AccessURL != "http://alist.example.com" || it.TemplateName != "Alist" {
		t.Fatalf("stop-app = %+v", it)
	}
	if it := byProject["gone-app"]; it.Status != StatusMissing || it.Containers != (ContainerCount{0, 0}) ||
		it.TemplateName != "custom-x" || it.AccessURL != "" {
		t.Fatalf("gone-app = %+v", it)
	}
	if it := byProject["nofile-app"]; it.Status != StatusMissing || it.Containers != (ContainerCount{1, 1}) {
		t.Fatalf("nofile-app = %+v", it)
	}
	if it := byProject["unlocatable"]; it.Status != StatusMissing || it.Containers != (ContainerCount{1, 1}) {
		t.Fatalf("unlocatable = %+v", it)
	}

	// daemon 不可用（读事实失败 / runner nil）→ 全部 unavailable。
	for _, compose := range []ComposeRunner{
		&fakeCompose{listErr: errors.New("daemon down")},
		nil,
	} {
		q2 := NewQuickDeploy(compose, nil, nil, store, nil)
		out2, err := q2.List(context.Background())
		if err != nil {
			t.Fatalf("list unavailable: %v", err)
		}
		if len(out2.Items) != 6 {
			t.Fatalf("items = %d", len(out2.Items))
		}
		for _, it := range out2.Items {
			if it.Status != StatusUnavailable || it.Containers != (ContainerCount{0, 0}) {
				t.Fatalf("unavailable item = %+v", it)
			}
		}
	}

	// 空库：items 为非 nil 空数组。
	emptyStore := newQuickStore(t)
	out3, err := NewQuickDeploy(nil, nil, nil, emptyStore, nil).List(context.Background())
	if err != nil || out3.Items == nil || len(out3.Items) != 0 || out3.GeneratedAt == "" {
		t.Fatalf("empty list = %+v err=%v", out3, err)
	}
}

func TestLogs(t *testing.T) {
	base := t.TempDir()
	store := newQuickStore(t)
	dir := filepath.Join(base, "run-app")
	makeInstallDir(t, dir, true)
	seedApp(t, store, storequick.App{
		Project: "run-app", TemplateID: "halo", Directory: dir, HostPort: 8090, CreatedBy: "admin",
	})
	compose := &fakeCompose{
		facts:     []dockerx.ComposeProjectFact{runningFact("run-app", dir)},
		logsLines: []string{"line1", "line2"},
	}
	q := NewQuickDeploy(compose, nil, nil, store, nil)
	ctx := context.Background()

	res, err := q.Logs(ctx, "run-app", 0)
	if err != nil {
		t.Fatalf("logs: %v", err)
	}
	if compose.logsTail != 500 || len(res.Lines) != 2 || res.Lines[0] != "line1" || res.GeneratedAt == "" {
		t.Fatalf("logs = %+v tail=%d", res, compose.logsTail)
	}
	if _, err := q.Logs(ctx, "run-app", 200); err != nil || compose.logsTail != 200 {
		t.Fatalf("tail 200: err=%v tail=%d", err, compose.logsTail)
	}
	if _, err := q.Logs(ctx, "run-app", 1); err != nil || compose.logsTail != 1 {
		t.Fatalf("tail 1: err=%v tail=%d", err, compose.logsTail)
	}
	if _, err := q.Logs(ctx, "run-app", 2000); err != nil || compose.logsTail != 2000 {
		t.Fatalf("tail 2000: err=%v tail=%d", err, compose.logsTail)
	}
	for _, bad := range []int{-1, 2001} {
		_, err := q.Logs(ctx, "run-app", bad)
		ec := wantSymbol(t, err, "AUTH_012")
		if validationFields(t, ec)["tail"] == "" {
			t.Fatalf("tail %d: field missing", bad)
		}
	}
	if _, err := q.Logs(ctx, "missing", 500); err == nil {
		t.Fatal("missing project should error")
	} else {
		wantSymbol(t, err, "QD_007")
	}

	// 未运行/项目不存在/编排缺失/dir 缺失 → 空 lines（不报错）。
	cases := []struct {
		name  string
		facts []dockerx.ComposeProjectFact
	}{
		{"project absent", nil},
		{"stopped", []dockerx.ComposeProjectFact{{Project: "run-app", WorkingDir: dir,
			ConfigFile: composeFilePath(dir), Locatable: true,
			Containers: []dockerx.ComposeContainerRef{{ContainerID: "c", Name: "c", State: "exited"}}}}},
		{"unlocatable", []dockerx.ComposeProjectFact{{Project: "run-app", WorkingDir: dir,
			ConfigFile: composeFilePath(dir), Locatable: false,
			Containers: []dockerx.ComposeContainerRef{{ContainerID: "c", Name: "c", State: dockerx.StatusRunning}}}}},
	}
	for _, tc := range cases {
		compose.facts = tc.facts
		compose.logsCalls = 0
		res, err := q.Logs(ctx, "run-app", 500)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if res.Lines == nil || len(res.Lines) != 0 || compose.logsCalls != 0 {
			t.Fatalf("%s: lines=%#v calls=%d", tc.name, res.Lines, compose.logsCalls)
		}
	}
	// compose 文件缺失 → 空 lines。
	if err := os.Remove(composeFilePath(dir)); err != nil {
		t.Fatal(err)
	}
	compose.facts = []dockerx.ComposeProjectFact{runningFact("run-app", dir)}
	res, err = q.Logs(ctx, "run-app", 500)
	if err != nil || len(res.Lines) != 0 || compose.logsCalls != 0 {
		t.Fatalf("missing compose file: res=%+v err=%v calls=%d", res, err, compose.logsCalls)
	}

	// compose 不可用/读取失败/日志源失败 → QD_006。
	compose.listErr = errors.New("daemon down")
	if _, err := q.Logs(ctx, "run-app", 500); err == nil {
		t.Fatal("list err should error")
	} else {
		wantSymbol(t, err, "QD_006")
	}
	compose.listErr = nil
	compose.facts = []dockerx.ComposeProjectFact{runningFact("run-app", dir)}
	makeInstallDir(t, dir, true)
	compose.logsErr = errors.New("logs failed")
	if _, err := q.Logs(ctx, "run-app", 500); err == nil {
		t.Fatal("logs err should error")
	} else {
		wantSymbol(t, err, "QD_006")
	}
	qNil := NewQuickDeploy(nil, nil, nil, store, nil)
	if _, err := qNil.Logs(ctx, "run-app", 500); err == nil {
		t.Fatal("nil compose should error")
	} else {
		wantSymbol(t, err, "QD_006")
	}
}

func TestOperateStartStopRestart(t *testing.T) {
	base := t.TempDir()
	store := newQuickStore(t)
	dir := filepath.Join(base, "demo")
	makeInstallDir(t, dir, true)
	seedApp(t, store, storequick.App{
		Project: "demo", TemplateID: "cloudreve", Directory: dir, HostPort: 5212, CreatedBy: "admin",
	})
	ctx := context.Background()
	for _, tc := range []struct {
		action string
		verb   string
		call   func(*QuickDeploy, context.Context, string) (*ActionData, error)
	}{
		{"start", dockerx.VerbUp, func(q *QuickDeploy, c context.Context, p string) (*ActionData, error) {
			return q.Start(c, testActor(), p)
		}},
		{"stop", dockerx.VerbStop, func(q *QuickDeploy, c context.Context, p string) (*ActionData, error) {
			return q.Stop(c, testActor(), p)
		}},
		{"restart", dockerx.VerbRestart, func(q *QuickDeploy, c context.Context, p string) (*ActionData, error) {
			return q.Restart(c, testActor(), p)
		}},
	} {
		compose := &fakeCompose{}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, nil, nil, store, aud)
		res, err := tc.call(q, ctx, "demo")
		if err != nil {
			t.Fatalf("%s: %v", tc.action, err)
		}
		if res.Project != "demo" || res.Action != tc.action || !res.Done {
			t.Fatalf("%s response = %+v", tc.action, res)
		}
		if len(compose.runs) != 1 || compose.runs[0].verb != tc.verb {
			t.Fatalf("%s compose = %+v", tc.action, compose.runs)
		}
		f := compose.runs[0].fact
		if f.Project != "demo" || f.WorkingDir != dir || f.ConfigFile != composeFilePath(dir) {
			t.Fatalf("%s fact = %+v", tc.action, f)
		}
		if len(aud.entries) != 1 || aud.entries[0].Action != AuditActionOperated ||
			aud.entries[0].Result != audit.ResultSuccess || aud.entries[0].ObjectID != "demo" {
			t.Fatalf("%s audit = %+v", tc.action, aud.entries)
		}
		detail := auditDetailJSON(t, aud.entries[0])
		if !strings.Contains(detail, `"project":"demo"`) || !strings.Contains(detail, `"action":"`+tc.action+`"`) {
			t.Fatalf("%s audit detail = %s", tc.action, detail)
		}
	}

	// 记录不存在 QD_007。
	q := NewQuickDeploy(&fakeCompose{}, nil, nil, store, &memAudit{})
	if _, err := q.Start(ctx, testActor(), "missing"); err == nil {
		t.Fatal("missing project")
	} else {
		wantSymbol(t, err, "QD_007")
	}
	// ComposeRunner 不可用 QD_006（失败审计）。
	aud := &memAudit{}
	qNil := NewQuickDeploy(nil, nil, nil, store, aud)
	if _, err := qNil.Start(ctx, testActor(), "demo"); err == nil {
		t.Fatal("nil compose")
	} else {
		wantSymbol(t, err, "QD_006")
	}
	if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure ||
		!strings.Contains(auditDetailJSON(t, aud.entries[0]), `"error":"QD_006"`) {
		t.Fatalf("audit = %+v", aud.entries)
	}
	// ExecError → QD_005 reason 首行，失败审计。
	aud = &memAudit{}
	qErr := NewQuickDeploy(&fakeCompose{runErrByVerb: map[string]error{
		dockerx.VerbStop: &dockerx.ExecError{Verb: "compose stop", Reason: "permission denied\nmore"},
	}}, nil, nil, store, aud)
	if _, err := qErr.Stop(ctx, testActor(), "demo"); err == nil {
		t.Fatal("exec error")
	} else {
		ec := wantSymbol(t, err, "QD_005")
		if reasonOf(ec) != "permission denied" {
			t.Fatalf("reason = %q", reasonOf(ec))
		}
	}
	if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure ||
		!strings.Contains(auditDetailJSON(t, aud.entries[0]), `"error":"QD_005"`) ||
		!strings.Contains(auditDetailJSON(t, aud.entries[0]), `"action":"stop"`) {
		t.Fatalf("audit = %+v", aud.entries)
	}
	// ErrBusy → QD_005。
	qBusy := NewQuickDeploy(&fakeCompose{runErrByVerb: map[string]error{
		dockerx.VerbUp: fmt.Errorf("%w: project %q", dockerx.ErrBusy, "demo"),
	}}, nil, nil, store, nil)
	if _, err := qBusy.Start(ctx, testActor(), "demo"); err == nil {
		t.Fatal("busy")
	} else {
		ec := wantSymbol(t, err, "QD_005")
		if reasonOf(ec) == "" {
			t.Fatal("busy reason empty")
		}
	}
}

func TestRemoveKeepsOrDeletesData(t *testing.T) {
	t.Run("deleteData=false keeps directory and database", func(t *testing.T) {
		base := t.TempDir()
		store := newQuickStore(t)
		dir := filepath.Join(base, "wp")
		makeInstallDir(t, dir, true)
		if err := os.WriteFile(filepath.Join(dir, "data.txt"), []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}
		seedApp(t, store, storequick.App{
			Project: "wp", TemplateID: "wordpress", Directory: dir, HostPort: 8080,
			SiteID: "site-1", DBInstanceID: int64Ptr(7), DBName: "qd_wp", DBUser: "qd_wp",
			CreatedBy: "admin",
		})
		compose := &fakeCompose{}
		db := &fakeDB{}
		site := &fakeSite{}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, db, site, store, aud)
		res, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "wp"})
		if err != nil {
			t.Fatalf("remove: %v", err)
		}
		if res.Project != "wp" || !res.Removed || res.DataDeleted || !res.SiteRemoved || res.DatabaseRemoved {
			t.Fatalf("result = %+v", res)
		}
		if got := compose.verbs(); len(got) != 1 || got[0] != dockerx.VerbDown {
			t.Fatalf("compose = %v", got)
		}
		if got := site.ops(); len(got) != 1 || got[0] != "delete_site" || site.calls[0].siteID != "site-1" {
			t.Fatalf("site = %+v", site.calls)
		}
		if len(db.calls) != 0 {
			t.Fatalf("db must not be touched: %v", db.ops())
		}
		if _, err := os.Stat(filepath.Join(dir, "data.txt")); err != nil {
			t.Fatalf("directory should be kept: %v", err)
		}
		if _, err := store.GetByProject(context.Background(), "wp"); !errors.Is(err, storequick.ErrNotFound) {
			t.Fatalf("record should be removed: %v", err)
		}
		if len(aud.entries) != 1 || aud.entries[0].Action != AuditActionRemoved ||
			aud.entries[0].Result != audit.ResultSuccess {
			t.Fatalf("audit = %+v", aud.entries)
		}
		detail := auditDetailJSON(t, aud.entries[0])
		for _, want := range []string{
			`"project":"wp"`, `"deleteData":false`, `"siteId":"site-1"`, `"dbName":"qd_wp"`,
		} {
			if !strings.Contains(detail, want) {
				t.Fatalf("detail missing %s: %s", want, detail)
			}
		}
		requireNoPassword(t, detail)
	})

	t.Run("deleteData=true removes site database and directory", func(t *testing.T) {
		base := t.TempDir()
		store := newQuickStore(t)
		dir := filepath.Join(base, "wp")
		makeInstallDir(t, dir, true)
		if err := os.MkdirAll(filepath.Join(dir, "data", "nested"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "data", "nested", "file"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		seedApp(t, store, storequick.App{
			Project: "wp", TemplateID: "wordpress", Directory: dir, HostPort: 8080,
			SiteID: "site-1", DBInstanceID: int64Ptr(7), DBName: "qd_wp", DBUser: "qd_wp",
			CreatedBy: "admin",
		})
		compose := &fakeCompose{}
		db := &fakeDB{}
		site := &fakeSite{}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, db, site, store, aud)
		res, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "wp", DeleteData: true})
		if err != nil {
			t.Fatalf("remove: %v", err)
		}
		if !res.Removed || !res.DataDeleted || !res.SiteRemoved || !res.DatabaseRemoved {
			t.Fatalf("result = %+v", res)
		}
		wantDB := []string{"delete_user", "delete_db"}
		if got := db.ops(); strings.Join(got, ",") != strings.Join(wantDB, ",") {
			t.Fatalf("db ops = %v, want %v", got, wantDB)
		}
		if c := db.calls[0]; c.instanceID != 7 || c.user != "qd_wp" || c.host != "%" {
			t.Fatalf("delete_user call = %+v", c)
		}
		if c := db.calls[1]; c.instanceID != 7 || c.name != "qd_wp" {
			t.Fatalf("delete_db call = %+v", c)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("directory should be removed: %v", err)
		}
		if _, err := store.GetByProject(context.Background(), "wp"); !errors.Is(err, storequick.ErrNotFound) {
			t.Fatalf("record should be removed: %v", err)
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultSuccess {
			t.Fatalf("audit = %+v", aud.entries)
		}
		detail := auditDetailJSON(t, aud.entries[0])
		if !strings.Contains(detail, `"deleteData":true`) {
			t.Fatalf("detail = %s", detail)
		}
		requireNoPassword(t, detail)
	})

	t.Run("idempotent when resources already gone", func(t *testing.T) {
		base := t.TempDir()
		store := newQuickStore(t)
		dir := filepath.Join(base, "wp") // 不存在
		seedApp(t, store, storequick.App{
			Project: "wp", TemplateID: "wordpress", Directory: dir, HostPort: 8080,
			SiteID: "site-1", DBInstanceID: int64Ptr(7), DBName: "qd_wp", DBUser: "qd_wp",
			CreatedBy: "admin",
		})
		compose := &fakeCompose{runErrByVerb: map[string]error{
			dockerx.VerbDown: &dockerx.ExecError{Verb: "compose down", Reason: "no configuration file provided: not found"},
		}}
		db := &fakeDB{errByOp: map[string]error{
			"delete_user": errcode.ErrDBMDBUserNotFound,
			"delete_db":   errcode.ErrDBMDatabaseNotFound,
		}}
		site := &fakeSite{deleteErr: errcode.ErrSiteNotFound}
		aud := &memAudit{}
		q := NewQuickDeploy(compose, db, site, store, aud)
		res, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "wp", DeleteData: true})
		if err != nil {
			t.Fatalf("remove: %v", err)
		}
		if !res.Removed || !res.DataDeleted || !res.SiteRemoved || !res.DatabaseRemoved {
			t.Fatalf("result = %+v", res)
		}
		if _, err := store.GetByProject(context.Background(), "wp"); !errors.Is(err, storequick.ErrNotFound) {
			t.Fatalf("record should be removed: %v", err)
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultSuccess {
			t.Fatalf("audit = %+v", aud.entries)
		}
	})

	t.Run("DK_015 and instance gone treated as cleaned", func(t *testing.T) {
		base := t.TempDir()
		store := newQuickStore(t)
		seedApp(t, store, storequick.App{
			Project: "wp", TemplateID: "wordpress", Directory: filepath.Join(base, "wp"), HostPort: 8080,
			DBInstanceID: int64Ptr(7), DBName: "qd_wp", DBUser: "qd_wp", CreatedBy: "admin",
		})
		compose := &fakeCompose{runErrByVerb: map[string]error{
			dockerx.VerbDown: errcode.ErrDkComposeLocateFailed,
		}}
		db := &fakeDB{errByOp: map[string]error{"delete_db": errcode.ErrDBMInstanceNotFound}}
		q := NewQuickDeploy(compose, db, &fakeSite{}, store, &memAudit{})
		res, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "wp", DeleteData: true})
		if err != nil {
			t.Fatalf("remove: %v", err)
		}
		if !res.Removed || !res.DatabaseRemoved {
			t.Fatalf("result = %+v", res)
		}
	})

	t.Run("unknown project", func(t *testing.T) {
		store := newQuickStore(t)
		compose := &fakeCompose{}
		q := NewQuickDeploy(compose, &fakeDB{}, &fakeSite{}, store, &memAudit{})
		if _, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "nope"}); err == nil {
			t.Fatal("expected error")
		} else {
			wantSymbol(t, err, "QD_007")
		}
		if len(compose.runs) != 0 {
			t.Fatalf("compose called: %v", compose.verbs())
		}
	})
}

func TestRemoveFailuresKeepRecord(t *testing.T) {
	newSetup := func(t *testing.T) (base string, store *storequick.Store, dir string, compose *fakeCompose, db *fakeDB, site *fakeSite, aud *memAudit, q *QuickDeploy) {
		t.Helper()
		base = t.TempDir()
		store = newQuickStore(t)
		dir = filepath.Join(base, "wp")
		compose = &fakeCompose{}
		db = &fakeDB{}
		site = &fakeSite{}
		aud = &memAudit{}
		q = NewQuickDeploy(compose, db, site, store, aud)
		return
	}

	t.Run("compose down fails", func(t *testing.T) {
		_, store, dir, compose, db, site, aud, q := newSetup(t)
		makeInstallDir(t, dir, true)
		seedApp(t, store, storequick.App{
			Project: "wp", TemplateID: "wordpress", Directory: dir, HostPort: 8080,
			SiteID: "site-1", DBInstanceID: int64Ptr(7), DBName: "qd_wp", DBUser: "qd_wp", CreatedBy: "admin",
		})
		compose.runErrByVerb = map[string]error{
			dockerx.VerbDown: &dockerx.ExecError{Verb: "compose down", Reason: "permission denied"},
		}
		_, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "wp", DeleteData: true})
		ec := wantSymbol(t, err, "QD_012")
		if !strings.Contains(reasonOf(ec), "permission denied") {
			t.Fatalf("reason = %q", reasonOf(ec))
		}
		if len(site.calls) != 0 || len(db.calls) != 0 {
			t.Fatalf("site/db should not run: %v %v", site.ops(), db.ops())
		}
		if _, statErr := os.Stat(dir); statErr != nil {
			t.Fatal("directory must be kept")
		}
		if _, gerr := store.GetByProject(context.Background(), "wp"); gerr != nil {
			t.Fatalf("record must be kept: %v", gerr)
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
			t.Fatalf("audit = %+v", aud.entries)
		}
		if detail := auditDetailJSON(t, aud.entries[0]); !strings.Contains(detail, `"error":"QD_012"`) {
			t.Fatalf("detail = %s", detail)
		}
	})

	t.Run("site delete fails", func(t *testing.T) {
		_, store, dir, _, db, site, aud, q := newSetup(t)
		makeInstallDir(t, dir, true)
		seedApp(t, store, storequick.App{
			Project: "wp", TemplateID: "wordpress", Directory: dir, HostPort: 8080,
			SiteID: "site-1", DBInstanceID: int64Ptr(7), DBName: "qd_wp", DBUser: "qd_wp", CreatedBy: "admin",
		})
		site.deleteErr = errors.New("site removal failed")
		_, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "wp", DeleteData: true})
		ec := wantSymbol(t, err, "QD_012")
		if !strings.Contains(reasonOf(ec), "site removal failed") {
			t.Fatalf("reason = %q", reasonOf(ec))
		}
		if len(db.calls) != 0 {
			t.Fatalf("db should not run: %v", db.ops())
		}
		if _, statErr := os.Stat(dir); statErr != nil {
			t.Fatal("directory must be kept")
		}
		if _, gerr := store.GetByProject(context.Background(), "wp"); gerr != nil {
			t.Fatalf("record must be kept: %v", gerr)
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
			t.Fatalf("audit = %+v", aud.entries)
		}
	})

	t.Run("database delete fails", func(t *testing.T) {
		_, store, dir, _, db, site, aud, q := newSetup(t)
		makeInstallDir(t, dir, true)
		seedApp(t, store, storequick.App{
			Project: "wp", TemplateID: "wordpress", Directory: dir, HostPort: 8080,
			DBInstanceID: int64Ptr(7), DBName: "qd_wp", DBUser: "qd_wp", CreatedBy: "admin",
		})
		db.errByOp = map[string]error{"delete_user": errors.New("drop user denied")}
		_, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "wp", DeleteData: true})
		ec := wantSymbol(t, err, "QD_009")
		if !strings.Contains(reasonOf(ec), "drop user denied") {
			t.Fatalf("reason = %q", reasonOf(ec))
		}
		// DeleteDBUser 失败后不再删库。
		if got := db.ops(); len(got) != 1 || got[0] != "delete_user" {
			t.Fatalf("db ops = %v", got)
		}
		if _, statErr := os.Stat(dir); statErr != nil {
			t.Fatal("directory must be kept when db delete fails")
		}
		if _, gerr := store.GetByProject(context.Background(), "wp"); gerr != nil {
			t.Fatalf("record must be kept: %v", gerr)
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
			t.Fatalf("audit = %+v", aud.entries)
		}
		if detail := auditDetailJSON(t, aud.entries[0]); !strings.Contains(detail, `"error":"QD_009"`) {
			t.Fatalf("detail = %s", detail)
		}
		_ = site
	})

	t.Run("unsafe directory rejected before destructive cleanup", func(t *testing.T) {
		base := t.TempDir()
		panelDir := filepath.Join(base, "panel-data")
		panelInstall := filepath.Join(panelDir, "wp")
		if err := os.MkdirAll(filepath.Join(panelInstall, "inner"), 0o755); err != nil {
			t.Fatal(err)
		}
		root := string(filepath.Separator)
		if vol := filepath.VolumeName(base); vol != "" {
			root = vol + string(filepath.Separator)
		}
		cases := []struct {
			name string
			dir  string
		}{
			{"relative", "relative/wp"},
			{"root", root},
			{"basename mismatch", filepath.Join(base, "other")},
			{"panel data subdir", panelInstall},
			{"panel data parent", panelDir},
		}
		for _, tc := range cases {
			store := newQuickStore(t)
			seedApp(t, store, storequick.App{
				Project: "wp", TemplateID: "wordpress", Directory: tc.dir, HostPort: 8080,
				DBInstanceID: int64Ptr(7), DBName: "qd_wp", DBUser: "qd_wp", CreatedBy: "admin",
			})
			compose := &fakeCompose{}
			db := &fakeDB{}
			q := NewQuickDeploy(compose, db, &fakeSite{}, store, &memAudit{}, WithPanelDataDir(panelDir))
			_, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "wp", DeleteData: true})
			if err == nil {
				t.Fatalf("%s: expected error", tc.name)
			}
			wantSymbol(t, err, "QD_012")
			if len(db.calls) != 0 {
				t.Fatalf("%s: db must not be touched: %v", tc.name, db.ops())
			}
			if _, gerr := store.GetByProject(context.Background(), "wp"); gerr != nil {
				t.Fatalf("%s: record must be kept: %v", tc.name, gerr)
			}
		}
		if _, err := os.Stat(filepath.Join(panelInstall, "inner")); err != nil {
			t.Fatalf("panel data directory must be untouched: %v", err)
		}
	})

	t.Run("record delete fails", func(t *testing.T) {
		base := t.TempDir()
		store := newQuickStore(t)
		dir := filepath.Join(base, "wp")
		makeInstallDir(t, dir, true)
		seedApp(t, store, storequick.App{
			Project: "wp", TemplateID: "cloudreve", Directory: dir, HostPort: 5212, CreatedBy: "admin",
		})
		fstore := &failingStore{Store: store, deleteErr: errors.New("delete failed")}
		aud := &memAudit{}
		q := NewQuickDeploy(&fakeCompose{}, nil, nil, fstore, aud)
		_, err := q.Remove(context.Background(), testActor(), RemoveRequest{Project: "wp"})
		ec := wantSymbol(t, err, "QD_012")
		if !strings.Contains(reasonOf(ec), "delete failed") {
			t.Fatalf("reason = %q", reasonOf(ec))
		}
		if _, gerr := store.GetByProject(context.Background(), "wp"); gerr != nil {
			t.Fatalf("record must be kept: %v", gerr)
		}
		if _, statErr := os.Stat(dir); statErr != nil {
			t.Fatal("directory must be kept when deleteData=false")
		}
		if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
			t.Fatalf("audit = %+v", aud.entries)
		}
	})
}
