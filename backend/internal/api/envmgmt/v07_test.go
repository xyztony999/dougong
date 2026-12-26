package envmgmt

import (
	"strings"
	"testing"

	envsvc "github.com/dougong/dougong/backend/internal/service/envmgmt"
)

// ---- v0.7 C5 / D-26 传输层 ----

// TestUpgradeCheckRouteBothRoles（C5）：GET /env/env/upgrade-check 两角色可达；
// 通道不可用（探测注入恒失败）→ code=0 且全部条目结论 null + note（查看类不让
// 列表报错，D-24）；items 覆盖九环境。
func TestUpgradeCheckRouteBothRoles(t *testing.T) {
	app := newTestApp(t)
	admin := loginSession(t, app, "admin")
	ro := createReadonly(t, app, admin)

	out := get(t, app, admin, "/env/env/upgrade-check")
	if !strings.Contains(out, `"code":0`) {
		t.Fatalf("admin upgrade-check: %s", out)
	}
	if !strings.Contains(out, `"upgradeAvailable":null`) || !strings.Contains(out, `"note":"包管理器通道不可用"`) {
		t.Fatalf("通道不可用应全条目 null+note: %s", out)
	}
	for _, envType := range []string{"nginx", "apache", "docker", "mysql", "redis", "php_fpm", "mongodb", "node", "python"} {
		if !strings.Contains(out, `"envType":"`+envType+`"`) {
			t.Fatalf("items 缺少环境 %s: %s", envType, out)
		}
	}
	outRO := get(t, app, ro, "/env/env/upgrade-check")
	if !strings.Contains(outRO, `"code":0`) {
		t.Fatalf("readonly upgrade-check 应两角色可达: %s", outRO)
	}
}

// TestConfigSaveBodyLimit（D-26 ⑤）：save-config-file 请求体超过
// CONFIG_FILE_MAX_BYTES + 64KiB → AUTH_012 field=body（正常界面不可达——
// 前端在提交前已按上限拦截；此处直接发超大体验证服务端兜底）。
func TestConfigSaveBodyLimit(t *testing.T) {
	app := newTestApp(t)
	admin := loginSession(t, app, "admin")
	big := strings.Repeat("a", envsvc.ConfigFileBodyMaxBytes+4096)
	out := post(t, app, admin, "/env/env/save-config-file",
		`{"envType":"nginx","fileId":"main","content":"`+big+`"}`)
	if !strings.Contains(out, `"code":"AUTH_012"`) {
		t.Fatalf("超限请求体应 AUTH_012: %.200s", out)
	}
	if !strings.Contains(out, `"field":"body"`) {
		t.Fatalf("AUTH_012 应 field=body: %.200s", out)
	}
}
