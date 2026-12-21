package envmgmt

import (
	"bytes"
	"testing"
)

// v1.11 PHP 多版本接口权限矩阵与通道不可用语义（api-env-mgmt.md v1.11 A 节）。
func TestPHPMultiVersionRoutes(t *testing.T) {
	app := newTestApp(t)
	admin := loginSession(t, app, "admin")
	ro := createReadonly(t, app, admin)

	// GET /env/php/versions 两角色可看；通道不可用如实 supported=false。
	for _, s := range []session{admin, ro} {
		out := get(t, app, s, "/env/php/versions")
		if !bytes.Contains([]byte(out), []byte(`"code":0`)) ||
			!bytes.Contains([]byte(out), []byte(`"supported":false`)) ||
			!bytes.Contains([]byte(out), []byte(`"supportedReason":"channel_unavailable"`)) {
			t.Fatalf("php versions: %s", out)
		}
	}
	// readonly 写接口越界 AUTH_008。
	for _, p := range []string{"/env/php/install", "/env/php/uninstall"} {
		if out := post(t, app, ro, p, `{"phpVersion":"8.2"}`); !bytes.Contains([]byte(out), []byte("AUTH_008")) {
			t.Fatalf("readonly %s: %s", p, out)
		}
	}
	// 格式校验 AUTH_012；通道不可用 ENV_001。
	if out := post(t, app, admin, "/env/php/install", `{"phpVersion":"8"}`); !bytes.Contains([]byte(out), []byte("AUTH_012")) {
		t.Fatalf("install bad format: %s", out)
	}
	if out := post(t, app, admin, "/env/php/install", `{"phpVersion":"8.2"}`); !bytes.Contains([]byte(out), []byte("ENV_001")) {
		t.Fatalf("install channel unavailable: %s", out)
	}
	if out := post(t, app, admin, "/env/php/uninstall", `{"phpVersion":"8.2"}`); !bytes.Contains([]byte(out), []byte("ENV_001")) {
		t.Fatalf("uninstall channel unavailable: %s", out)
	}
	// additive：profile 带 phpVersion 组合校验（非 php_fpm → AUTH_012 field=phpVersion）。
	if out := get(t, app, ro, "/env/env/profile?envType=nginx&phpVersion=8.2"); !bytes.Contains([]byte(out), []byte("AUTH_012")) ||
		!bytes.Contains([]byte(out), []byte(`"field":"phpVersion"`)) {
		t.Fatalf("profile phpVersion combo: %s", out)
	}
	// 既有 profile 响应含 additive 字段（非 php_fpm 为空/null）。
	out := get(t, app, ro, "/env/env/profile?envType=nginx")
	if !bytes.Contains([]byte(out), []byte(`"phpVersions":[]`)) || !bytes.Contains([]byte(out), []byte(`"phpVersion":null`)) {
		t.Fatalf("profile additive fields: %s", out)
	}
}
