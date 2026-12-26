package dbtools

import (
	"context"
	"testing"

	storedbt "github.com/dougong/dougong/backend/internal/store/dbtools"
)

// TestToolDeployed env-mgmt 面板依赖包卸载警示的在用判定读契约（mongo-express /
// PHP 扩展在用 ⇔ 对应工具已部署）：工具档案存在即已部署；纯读档案、不探测运行态。
func TestToolDeployed(t *testing.T) {
	svc, store := newTestService(t, defaultFakes())
	ctx := context.Background()
	for _, tt := range []string{storedbt.ToolPHPMyAdmin, storedbt.ToolMongoExpress} {
		if got, err := svc.ToolDeployed(ctx, tt); err != nil || got {
			t.Fatalf("未部署 %s：got=%v err=%v, want false", tt, got, err)
		}
	}
	if _, err := store.Tool().Create(ctx, storedbt.Tool{
		ToolType: storedbt.ToolPHPMyAdmin, InstalledVersion: "5.2.1", DeployPath: "/var/www/dougong-tools/phpmyadmin",
	}); err != nil {
		t.Fatalf("create tool archive: %v", err)
	}
	if got, err := svc.ToolDeployed(ctx, storedbt.ToolPHPMyAdmin); err != nil || !got {
		t.Fatalf("phpMyAdmin 已部署：got=%v err=%v, want true", got, err)
	}
	if got, err := svc.ToolDeployed(ctx, storedbt.ToolMongoExpress); err != nil || got {
		t.Fatalf("mongo-express 未部署：got=%v err=%v, want false", got, err)
	}
}
