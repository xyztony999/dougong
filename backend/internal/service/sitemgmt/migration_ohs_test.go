package sitemgmt

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestNginxAdoptionSourceRegistryAndScan 覆盖 B.2-3：纳管来源登记幂等/持久化/
// 撤销，以及 site-mgmt 存量扫描读取宝塔 vhost 目录（只读不改写；未进主配置
// include 链的文件 loaded=false 如实呈现）。
func TestNginxAdoptionSourceRegistryAndScan(t *testing.T) {
	ctx := context.Background()
	env := newEnv(t)
	// 主配置存在但不 include 宝塔 vhost 目录 → 加载结论 ok 且该文件未加载。
	if err := os.WriteFile(filepath.Join(env.gw.root, "nginx.conf"), []byte("http { server { listen 80; server_name main.example.com; } }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	btVhost := t.TempDir()
	vhostFile := filepath.Join(btVhost, "adopt.example.com.conf")
	content := "server {\n  listen 80;\n  server_name adopt.example.com;\n  root /www/wwwroot/adopt;\n}\n"
	if err := os.WriteFile(vhostFile, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	src := NginxAdoptionSource{
		BinaryPath: "/www/server/nginx/sbin/nginx",
		ConfRoot:   "/www/server/nginx/conf",
		VhostDir:   btVhost,
		CertDir:    "/www/server/panel/vhost/cert",
		Source:     "external_bt",
	}
	if err := env.svc.RegisterNginxAdoptionSource(ctx, src); err != nil {
		t.Fatalf("register adoption source: %v", err)
	}
	// 幂等：同 confRoot 更新。
	src2 := src
	src2.CertDir = "/www/server/panel/vhost/cert2"
	if err := env.svc.RegisterNginxAdoptionSource(ctx, src2); err != nil {
		t.Fatalf("register idempotent: %v", err)
	}
	// 跨进程共享（CLI 写入 / 服务读取）：同 dataDir 新建 registry 可见。
	reg2 := NewNginxAdoptionRegistry(env.dataDir)
	list, err := reg2.ListNginxAdoptionSources(ctx)
	if err != nil || len(list) != 1 || list[0].CertDir != "/www/server/panel/vhost/cert2" {
		t.Fatalf("persisted adoption sources = %+v err=%v", list, err)
	}

	// 存量扫描读取纳管来源 vhost 目录：出现站点且 loaded=false（不改写配置）。
	data, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatalf("list sites: %v", err)
	}
	found := false
	for _, it := range data.Items {
		for _, d := range it.ServerNames {
			if d == "adopt.example.com" {
				found = true
				if it.SourceFile != vhostFile {
					t.Fatalf("sourceFile = %q, want %q", it.SourceFile, vhostFile)
				}
				if it.Loaded == nil || *it.Loaded {
					t.Fatalf("adopted vhost loaded = %v, want false（未被主配置 include）", it.Loaded)
				}
			}
		}
	}
	if !found {
		t.Fatalf("adopted site adopt.example.com not found in list: %+v", data.Items)
	}
	if got, _ := os.ReadFile(vhostFile); string(got) != content {
		t.Fatal("adoption scan must not rewrite vhost config")
	}

	// 撤销登记：站点不再作为纳管来源出现；幂等。
	if err := env.svc.RemoveNginxAdoptionSource(ctx, "/www/server/nginx/conf"); err != nil {
		t.Fatalf("remove adoption source: %v", err)
	}
	if err := env.svc.RemoveNginxAdoptionSource(ctx, "/www/server/nginx/conf"); err != nil {
		t.Fatalf("remove adoption source idempotent: %v", err)
	}
	data2, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatalf("list sites after remove: %v", err)
	}
	for _, it := range data2.Items {
		for _, d := range it.ServerNames {
			if d == "adopt.example.com" {
				t.Fatalf("site still listed after removing adoption source: %+v", it)
			}
		}
	}
	// 非法来源被拒绝。
	if err := env.svc.RegisterNginxAdoptionSource(ctx, NginxAdoptionSource{Source: "external_bt"}); err == nil {
		t.Fatal("register empty adoption source should fail")
	}
}
