package appmgmt

import (
	"context"
	"testing"

	storeapp "github.com/dougong/dougong/backend/internal/store/appmgmt"
)

// TestHasNodeProjects env-mgmt 面板依赖包卸载警示的在用判定读契约（pm2 在用 ⇔
// 存在 Node 项目）：无应用 / 只有 Python 项目为 false，存在 runtime=node 档案
// 即 true；纯读档案。
func TestHasNodeProjects(t *testing.T) {
	svc, _, _, st := newTestService(t)
	ctx := context.Background()
	if got, err := svc.HasNodeProjects(ctx); err != nil || got {
		t.Fatalf("无应用：got=%v err=%v, want false", got, err)
	}
	if _, err := st.App().Create(ctx, storeapp.App{Name: "pyapp", Dir: "/srv/pyapp", Entry: "main.py",
		StartMode: storeapp.StartModeCustom, ListenPort: 18081, UnitName: "pyapp.service"}); err != nil {
		t.Fatalf("create python app: %v", err)
	}
	if got, err := svc.HasNodeProjects(ctx); err != nil || got {
		t.Fatalf("只有 Python 项目：got=%v err=%v, want false", got, err)
	}
	if _, err := st.App().Create(ctx, storeapp.App{Name: "nodeapp", Dir: "/srv/nodeapp",
		Runtime: storeapp.RuntimeNode, StartMode: storeapp.StartModeNpmScript, ListenPort: 18082,
		UnitName: "dougong-app-nodeapp"}); err != nil {
		t.Fatalf("create node app: %v", err)
	}
	if got, err := svc.HasNodeProjects(ctx); err != nil || !got {
		t.Fatalf("存在 Node 项目：got=%v err=%v, want true", got, err)
	}
}
