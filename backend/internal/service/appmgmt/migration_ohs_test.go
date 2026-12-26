package appmgmt

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	storeapp "github.com/dougong/dougong/backend/internal/store/appmgmt"
)

// TestNodeProjectAdopterOHS 覆盖 B.2-7：接管既有 PM2 进程登记为 Node 项目档案
// （不重复启动、不重装依赖）、幂等、无法识别/进程不存在标需人工、Release 仅
// 撤销本次迁移创建的档案且不停既有进程。
func TestNodeProjectAdopterOHS(t *testing.T) {
	ctx := context.Background()
	svc, _, _, st := newTestService(t)
	pm := tstPM2
	pm.status["bt-node"] = true

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"bt-node"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "server.js"), []byte("console.log('hi')"), 0o644); err != nil {
		t.Fatal(err)
	}
	project := BtNodeProject{
		Name: "bt-node", ProjectDir: dir, NodeVersion: "22.14.0",
		StartCommand: "node_file", Port: 3000, PM2ProcessName: "bt-node",
	}
	res, err := svc.AdoptNodeProject(ctx, project)
	if err != nil || res.Status != NodeProjectAdoptionAdopted {
		t.Fatalf("adopt = %+v err=%v", res, err)
	}
	app, gerr := st.App().GetByName(ctx, "bt-node")
	if gerr != nil {
		t.Fatalf("adopted app missing: %v", gerr)
	}
	if app.Runtime != storeapp.RuntimeNode || app.StartMode != storeapp.StartModeNodeFile ||
		app.UnitName != "bt-node" || app.ListenPort != 3000 || app.CreatedBy != appNodeAdoptActor {
		t.Fatalf("adopted app = %+v", app)
	}
	if !containsSub(app.StartSpec, `"file":"server.js"`) {
		t.Fatalf("startSpec = %q, want node file server.js", app.StartSpec)
	}
	// 接管既有 PM2 进程：不重复启动、不重装依赖。
	if len(pm.started) != 0 || len(pm.startedByName) != 0 {
		t.Fatalf("adoption must not start PM2 process: %+v %+v", pm.started, pm.startedByName)
	}
	// AppList 既有读路径可见接管项目。
	list, err := svc.AppList(ctx, "node")
	if err != nil {
		t.Fatalf("app list: %v", err)
	}
	found := false
	for _, it := range list.Items {
		if it.Name == "bt-node" {
			found = true
			if it.Runtime != storeapp.RuntimeNode {
				t.Fatalf("app list runtime = %q", it.Runtime)
			}
		}
	}
	if !found {
		t.Fatalf("adopted node project not in AppList: %+v", list.Items)
	}

	// 幂等：同名 Node 项目已登记 → already_exists。
	res2, err := svc.AdoptNodeProject(ctx, project)
	if err != nil || res2.Status != NodeProjectAdoptionAlreadyExists {
		t.Fatalf("adopt idempotent = %+v err=%v", res2, err)
	}

	// PM2 进程不存在 → manual。
	resMissing, err := svc.AdoptNodeProject(ctx, BtNodeProject{
		Name: "bt-orphan", ProjectDir: dir, StartCommand: "node_file", Port: 3001, PM2ProcessName: "no-such-proc",
	})
	if err != nil || resMissing.Status != NodeProjectAdoptionManual {
		t.Fatalf("adopt missing proc = %+v err=%v", resMissing, err)
	}
	// 无法识别启动方式 → manual。
	pm.status["bt-weird"] = true
	resWeird, err := svc.AdoptNodeProject(ctx, BtNodeProject{
		Name: "bt-weird", ProjectDir: dir, StartCommand: "pm2 start ecosystem.config.js", Port: 3002, PM2ProcessName: "bt-weird",
	})
	if err != nil || resWeird.Status != NodeProjectAdoptionManual {
		t.Fatalf("adopt weird start = %+v err=%v", resWeird, err)
	}
	// 非法端口 → manual。
	pm.status["bt-port"] = true
	resPort, err := svc.AdoptNodeProject(ctx, BtNodeProject{
		Name: "bt-port", ProjectDir: dir, StartCommand: "npm_script", Port: 80, PM2ProcessName: "bt-port",
	})
	if err != nil || resPort.Status != NodeProjectAdoptionManual {
		t.Fatalf("adopt invalid port = %+v err=%v", resPort, err)
	}

	// Release：仅撤销本次迁移创建的档案；保守不停/不删 PM2 进程。
	if err := svc.ReleaseNodeProjectAdoption(ctx, "bt-node"); err != nil {
		t.Fatalf("release: %v", err)
	}
	if _, err := st.App().GetByName(ctx, "bt-node"); err == nil {
		t.Fatal("adopted app should be removed after release")
	}
	if len(pm.deleted) != 0 || len(pm.stopped) != 0 {
		t.Fatalf("release must not delete/stop PM2 process: deleted=%v stopped=%v", pm.deleted, pm.stopped)
	}
	if err := svc.ReleaseNodeProjectAdoption(ctx, "bt-node"); err != nil {
		t.Fatalf("release idempotent: %v", err)
	}

	// 既有纳管保护：非迁移创建的 Node 项目 Release 不动。
	pm.status["manual-node"] = true
	if _, cerr := st.App().Create(ctx, storeapp.App{
		Name: "manual-node", Dir: dir, Entry: "server.js", Runtime: storeapp.RuntimeNode,
		StartMode: storeapp.StartModeNodeFile, StartSpec: `{"file":"server.js"}`,
		ListenPort: 4000, UnitName: "manual-node", CreatedBy: "admin",
	}); cerr != nil {
		t.Fatal(cerr)
	}
	resExisting, err := svc.AdoptNodeProject(ctx, BtNodeProject{
		Name: "manual-node", ProjectDir: dir, StartCommand: "node_file", Port: 4000, PM2ProcessName: "manual-node",
	})
	if err != nil || resExisting.Status != NodeProjectAdoptionAlreadyExists {
		t.Fatalf("adopt existing = %+v err=%v", resExisting, err)
	}
	if err := svc.ReleaseNodeProjectAdoption(ctx, "manual-node"); err != nil {
		t.Fatalf("release pre-existing: %v", err)
	}
	if _, err := st.App().GetByName(ctx, "manual-node"); err != nil {
		t.Fatalf("pre-existing app must remain after release: %v", err)
	}
}

func containsSub(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
