package envpack

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
)

func TestListPhpVersionsAptAndRpm(t *testing.T) {
	ctx := context.Background()
	var gotName string
	var gotArgs []string
	run := func(_ context.Context, env map[string]string, name string, args []string) (string, error) {
		if env["LC_ALL"] != "C" {
			t.Fatalf("LC_ALL not set: %v", env)
		}
		gotName, gotArgs = name, append([]string(nil), args...)
		return strings.Join([]string{
			"php8.2-fpm|install ok installed|8.2.20-1",
			"php8.3-fpm|hold ok installed|8.3.10-1",
			"php8.3-fpm|install ok installed|8.3.10-1",
			"php7.4-fpm|deinstall ok config-files|7.4.3-1",
			"php8.4-fpm|unknown ok not-installed|",
			"php-common|install ok installed|1",
		}, "\n") + "\n", nil
	}
	g := NewGatewayWithRunners(nil, run)
	facts, err := g.ListPhpVersions(ctx, "apt")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if gotName != "dpkg-query" || len(gotArgs) != 3 || !strings.Contains(gotArgs[1], "${Status}") || gotArgs[2] != "php[0-9]*.[0-9]*-fpm" {
		t.Fatalf("cmd = %s %v", gotName, gotArgs)
	}
	if len(facts) != 2 || facts[0].Version != "8.2" || facts[1].Version != "8.3" || facts[1].PackageVersion != "8.3.10-1" {
		t.Fatalf("facts = %+v", facts)
	}

	// 包数据库里没有 php* 条目 = 空集合（非错误）。
	gEmpty := NewGatewayWithRunners(nil, func(context.Context, map[string]string, string, []string) (string, error) {
		return "dpkg-query: no packages found matching php[0-9]*.[0-9]*-fpm", errors.New("exit status 1")
	})
	if facts, err := gEmpty.ListPhpVersions(ctx, "apt"); err != nil || len(facts) != 0 {
		t.Fatalf("empty apt = %+v err=%v", facts, err)
	}

	// rpm 单版本主次版本提取。
	gRpm := NewGatewayWithRunners(nil, func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
		if name != "rpm" || len(args) == 0 || args[0] != "-q" {
			t.Fatalf("rpm cmd = %s %v", name, args)
		}
		return "8.2.29-1.el9\n", nil
	})
	rfacts, err := gRpm.ListPhpVersions(ctx, "dnf")
	if err != nil || len(rfacts) != 1 || rfacts[0].Version != "8.2" {
		t.Fatalf("rpm facts = %+v err=%v", rfacts, err)
	}
	// rpm 未装 = 空集合。
	gRpmMissing := NewGatewayWithRunners(nil, func(context.Context, map[string]string, string, []string) (string, error) {
		return "package php-fpm is not installed", errors.New("exit status 1")
	})
	if facts, err := gRpmMissing.ListPhpVersions(ctx, "yum"); err != nil || len(facts) != 0 {
		t.Fatalf("rpm missing = %+v err=%v", facts, err)
	}
}

func TestListPhpVersionPackages(t *testing.T) {
	ctx := context.Background()
	var gotArg string
	g := NewGatewayWithRunners(nil, func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
		if name != "dpkg-query" || len(args) != 3 {
			t.Fatalf("cmd = %s %v", name, args)
		}
		gotArg = args[2]
		return strings.Join([]string{
			"php8.3-cli|install ok installed|8.3.10-1",
			"php8.3-fpm|install ok installed|8.3.10-1",
			"php8.3-common|deinstall ok config-files|8.3.10-1",
			"php8.2-curl|install ok installed|8.2.20-1",
		}, "\n"), nil
	})
	pkgs, err := g.ListPhpVersionPackages(ctx, "apt", "8.3")
	if err != nil {
		t.Fatalf("packages: %v", err)
	}
	if gotArg != "php8.3-*" || strings.Join(pkgs, ",") != "php8.3-cli,php8.3-fpm" {
		t.Fatalf("pkgs = %v (arg %s)", pkgs, gotArg)
	}
	if _, err := g.ListPhpVersionPackages(ctx, "apt", "8;rm -rf /"); err == nil {
		t.Fatal("invalid version must be rejected before argv")
	}
	gRpm := NewGatewayWithRunners(nil, func(_ context.Context, _ map[string]string, _ string, _ []string) (string, error) {
		return "php-fpm-8.2.29-1.el9.x86_64\n", nil
	})
	if pkgs, err := gRpm.ListPhpVersionPackages(ctx, "dnf", "8.2"); err != nil || len(pkgs) != 1 || pkgs[0] != "php-fpm" {
		t.Fatalf("rpm pkgs = %v err=%v", pkgs, err)
	}
}

func TestEnsureSuryRepo(t *testing.T) {
	ctx := context.Background()
	files := map[string]string{"/etc/os-release": "ID=debian\nVERSION_CODENAME=bookworm\nVERSION_ID=\"12\"\n"}
	httpCalls := 0
	mkdirs := 0
	keyBody := "-----BEGIN PGP PUBLIC KEY BLOCK-----\nKEY\n"
	vio := &VendorIO{
		ReadFile: func(p string) ([]byte, error) {
			if c, ok := files[p]; ok {
				return []byte(c), nil
			}
			return nil, fs.ErrNotExist
		},
		WriteFile: func(p string, b []byte, _ fs.FileMode) error {
			files[p] = string(b)
			return nil
		},
		MkdirAll: func(string, fs.FileMode) error { mkdirs++; return nil },
		HTTPGet: func(context.Context, string) ([]byte, error) {
			httpCalls++
			return []byte(keyBody), nil
		},
	}
	g := NewGatewayWithVendorIO(nil, nil, vio)
	sum, changed, err := g.EnsureSuryRepo(ctx)
	if err != nil || !changed {
		t.Fatalf("first ensure: sum=%q changed=%v err=%v", sum, changed, err)
	}
	list := files[SuryListPath]
	if !strings.Contains(list, "deb [arch=") || !strings.Contains(list, "signed-by="+SuryKeyringPath) ||
		!strings.Contains(list, SuryRepoURL+" bookworm main") {
		t.Fatalf("sury list = %q", list)
	}
	if files[SuryKeyringPath] != keyBody || httpCalls != 1 || mkdirs < 2 {
		t.Fatalf("key=%q http=%d mkdirs=%d", files[SuryKeyringPath], httpCalls, mkdirs)
	}
	// 已存在且一致 → changed=false 且不重复下载。
	sum2, changed2, err := g.EnsureSuryRepo(ctx)
	if err != nil || changed2 || httpCalls != 1 {
		t.Fatalf("second ensure: sum=%q changed=%v http=%d err=%v", sum2, changed2, httpCalls, err)
	}

	// 公钥内容非法（缺 PGP armored 头）→ 错误且零写入。
	badFiles := map[string]string{"/etc/os-release": "ID=ubuntu\nVERSION_CODENAME=noble\nVERSION_ID=\"24.04\"\n"}
	badVio := &VendorIO{
		ReadFile: func(p string) ([]byte, error) {
			if c, ok := badFiles[p]; ok {
				return []byte(c), nil
			}
			return nil, fs.ErrNotExist
		},
		WriteFile: func(p string, b []byte, _ fs.FileMode) error { badFiles[p] = string(b); return nil },
		MkdirAll:  func(string, fs.FileMode) error { return nil },
		HTTPGet:   func(context.Context, string) ([]byte, error) { return []byte("<html>error</html>"), nil },
	}
	gBad := NewGatewayWithVendorIO(nil, nil, badVio)
	if _, _, err := gBad.EnsureSuryRepo(ctx); err == nil {
		t.Fatal("invalid key must fail")
	}
	if _, ok := badFiles[SuryListPath]; ok {
		t.Fatal("failed ensure must not write list")
	}
	if _, ok := badFiles[SuryKeyringPath]; ok {
		t.Fatal("failed ensure must not write key")
	}

	// 支持矩阵外发行版（RHEL）→ 错误零写入。
	rhelFiles := map[string]string{"/etc/os-release": "ID=rhel\nVERSION_ID=\"9.4\"\n"}
	rhelVio := &VendorIO{
		ReadFile: func(p string) ([]byte, error) {
			if c, ok := rhelFiles[p]; ok {
				return []byte(c), nil
			}
			return nil, fs.ErrNotExist
		},
	}
	gRhel := NewGatewayWithVendorIO(nil, nil, rhelVio)
	if _, _, err := gRhel.EnsureSuryRepo(ctx); err == nil {
		t.Fatal("rhel sury must fail")
	}

	id, codename, _, err := g.OSReleaseInfo(ctx)
	if err != nil || id != "debian" || codename != "bookworm" {
		t.Fatalf("os release = %s/%s err=%v", id, codename, err)
	}
}
