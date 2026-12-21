package envpack

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
)

// v12_test.go 覆盖 v1.12 包管理增强适配层（pecl / 更新检测 / 依赖树 / 导出）：
// 全部经注入面伪化（runCmd / VendorIO），零 runner 实况依赖。

func TestParsePeclListAndUpgrades(t *testing.T) {
	listOut := `Installed packages, channel pecl.php.net:
=========================================
Package Version State
redis   6.1.0   stable
xdebug  3.3.1   stable
`
	entries := parsePeclList(listOut)
	if len(entries) != 2 || entries[0].Name != "redis" || entries[0].Version != "6.1.0" ||
		entries[1].Name != "xdebug" || entries[1].Version != "3.3.1" {
		t.Fatalf("parsePeclList = %+v", entries)
	}
	up := parsePeclUpgrades(`Available upgrades:
========================
Package  Local   Remote
redis    6.0.0   6.1.0
`)
	if u, ok := up["redis"]; !ok || u.Local != "6.0.0" || u.Remote != "6.1.0" {
		t.Fatalf("parsePeclUpgrades = %+v", up)
	}
}

func TestPeclListVersionsParseXML(t *testing.T) {
	run := &pkgRun{resp: map[string]pkgResp{}}
	body := []byte(`<?xml version="1.0"?><r xmlns="http://pear.php.net/dtd/rest.allreleases2"><p>xdebug</p><r><v>3.3.1</v><s>stable</s></r><r><v>3.2.0</v><s>stable</s></r><r><v>3.4.0beta1</v><s>beta</s></r></r>`)
	vio := &VendorIO{
		PeclGet: func(_ context.Context, url string) ([]byte, error) {
			if !strings.Contains(url, "/rest/r/xdebug/allreleases2.xml") {
				t.Fatalf("url = %s", url)
			}
			return body, nil
		},
	}
	g := newPkgGateway(run, vio)
	vers, err := g.PeclListVersions(context.Background(), "xdebug")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if strings.Join(vers, ",") != "3.4.0beta1,3.3.1,3.2.0" {
		t.Fatalf("versions = %v", vers)
	}
}

func TestPeclInstallWritesEnableIniAndUninstallRemoves(t *testing.T) {
	files := map[string]string{}
	run := &pkgRun{resp: map[string]pkgResp{
		"pecl install xdebug-3.3.1": {out: "Installing '/tmp/pear/install/xdebug.so'\ninstall ok: channel://pecl.php.net/xdebug-3.3.1"},
		"pecl list-upgrades":        {out: "Package Local Remote\nxdebug 3.3.0 3.3.1\n"},
		"pecl upgrade xdebug":       {out: "Installing '/tmp/pear/install/xdebug.so'"},
		"pecl uninstall xdebug":     {out: "uninstall ok"},
	}}
	vio := &VendorIO{
		MkdirAll: func(string, fs.FileMode) error { return nil },
		WriteFile: func(p string, b []byte, _ fs.FileMode) error {
			files[p] = string(b)
			return nil
		},
		RemoveFile: func(p string) error {
			if _, ok := files[p]; !ok {
				return fs.ErrNotExist
			}
			delete(files, p)
			return nil
		},
	}
	g := newPkgGateway(run, vio)
	if _, err := g.PeclInstall(context.Background(), "8.3", "xdebug", "3.3.1"); err != nil {
		t.Fatalf("install: %v", err)
	}
	for _, p := range []string{
		"/etc/php/8.3/fpm/conf.d/99-dougong-xdebug.ini",
		"/etc/php/8.3/cli/conf.d/99-dougong-xdebug.ini",
	} {
		if got := files[p]; got != "extension=xdebug.so\n" {
			t.Fatalf("ini %s = %q", p, got)
		}
	}
	// 非法版本/包名（白名单）写 ini 拒绝。
	if _, err := g.PeclInstall(context.Background(), "8.3;rm", "xdebug", ""); err == nil {
		t.Fatal("invalid phpVersion must fail")
	}
	if _, err := g.PeclUpgrade(context.Background(), "8.3", "xdebug"); err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	if _, err := g.PeclUninstall(context.Background(), "8.3", "xdebug"); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("ini files not removed: %v", files)
	}
}

func TestPeclPrereqChecks(t *testing.T) {
	run := &pkgRun{resp: map[string]pkgResp{}}
	g := NewGatewayWithVendorIO(func(name string) (string, error) {
		switch name {
		case "cc", "pecl":
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}, run.run, &VendorIO{ReadFile: func(string) ([]byte, error) { return nil, errors.New("nf") }})
	ok, reason := g.PeclPrerequisiteCheck(context.Background(), "8.3")
	if ok || reason != "build_tools_missing" {
		t.Fatalf("prereq = %v %q", ok, reason)
	}
	if g.ProbePecl(context.Background()) != true {
		t.Fatal("ProbePecl should be true")
	}
}

func TestParseAptUpgradableAndDnfCheckUpdate(t *testing.T) {
	aptOut := `Listing... Done
nginx/jammy-updates 1.18.0-6ubuntu14.4 amd64 [upgradable from: 1.18.0-6ubuntu14.3]
php8.3-curl/noble-updates 8.3.6-0ubuntu0.24.04.2 amd64 [upgradable from: 8.3.6-0ubuntu0.24.04.1]
`
	m := parseAptUpgradable(aptOut)
	if m["nginx"] != "1.18.0-6ubuntu14.4" || m["php8.3-curl"] != "8.3.6-0ubuntu0.24.04.2" || len(m) != 2 {
		t.Fatalf("apt upgradable = %v", m)
	}
	dnfOut := `Last metadata expiration check: 0:00:01 ago.
nginx.x86_64 1.20.1-2.el9 appstream
Obsoleting Packages
old.x86_64 1.0 base
`
	dm := parseDnfCheckUpdate(dnfOut)
	if dm["nginx"] != "1.20.1-2.el9" {
		t.Fatalf("dnf updatable = %v", dm)
	}
}

func TestUpgradeCheckDistroAndPip(t *testing.T) {
	run := &pkgRun{resp: map[string]pkgResp{
		"dpkg-query -W -f=${Package}|${Status}|${Version}\\n php-*": {out: "php8.3-curl|install ok installed|1.0\nphp8.3-gd|install ok installed|2.0\n"},
		"apt list --upgradable": {out: "php8.3-curl/noble-updates 1.1 amd64 [upgradable from: 1.0]\n"},
	}}
	g := newPkgGateway(run, &VendorIO{ReadFile: func(string) ([]byte, error) { return nil, errors.New("nf") }})
	g.lookPath = func(string) (string, error) { return "/usr/bin/x", nil }
	items, err := g.PackageUpgradeCheck(context.Background(), "php_fpm", "distro", "")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %+v", items)
	}
	for _, it := range items {
		switch it.PackageName {
		case "php8.3-curl":
			if it.UpgradeAvailable == nil || !*it.UpgradeAvailable || it.Latest == nil || *it.Latest != "1.1" {
				t.Fatalf("curl item = %+v", it)
			}
		case "php8.3-gd":
			if it.UpgradeAvailable == nil || *it.UpgradeAvailable || it.Latest == nil || *it.Latest != "2.0" {
				t.Fatalf("gd item = %+v", it)
			}
		}
	}
	// distro 检测命令失败 → 项 null + note（不整体失败）。
	run.resp["apt list --upgradable"] = pkgResp{err: errors.New("boom")}
	items, err = g.PackageUpgradeCheck(context.Background(), "php_fpm", "distro", "")
	if err != nil || len(items) != 2 || items[0].UpgradeAvailable != nil || items[0].Note == nil {
		t.Fatalf("distro fail items = %+v err=%v", items, err)
	}
	// pip outdated 输出解析 + 失败 ENV_018 语义（err）。
	run2 := &pkgRun{resp: map[string]pkgResp{
		"python3 -m pip list --format=json --disable-pip-version-check":            {out: `[{"name":"Flask","version":"2.3.0"},{"name":"requests","version":"2.31.0"}]`},
		"python3 -m pip list --outdated --format=json --disable-pip-version-check": {out: `[{"name":"Flask","version":"2.3.0","latest_version":"3.0.0"}]`},
	}}
	g2 := newPkgGateway(run2, nil)
	pitems, perr := g2.PackageUpgradeCheck(context.Background(), "python", "pip", "")
	if perr != nil || len(pitems) != 2 {
		t.Fatalf("pip items = %+v err=%v", pitems, perr)
	}
	if pitems[0].PackageName != "Flask" || pitems[0].UpgradeAvailable == nil || !*pitems[0].UpgradeAvailable {
		t.Fatalf("pip flask = %+v", pitems[0])
	}
	run2.resp["python3 -m pip list --outdated --format=json --disable-pip-version-check"] = pkgResp{err: errors.New("network down")}
	if _, err := g2.PackageUpgradeCheck(context.Background(), "python", "pip", ""); err == nil {
		t.Fatal("pip outdated failure must return error (ENV_018)")
	}
}

func TestDependencyTreeNpmAndDegradedChannels(t *testing.T) {
	run := &pkgRun{resp: map[string]pkgResp{
		"npm ls -g --all --json": {out: `{"dependencies":{"typescript":{"version":"5.0.0","dependencies":{"dep-a":{"version":"1.0.0"}}}}}`},
	}}
	g := newPkgGateway(run, nil)
	tree, truncated, note, err := g.PackageDependencyTree(context.Background(), "node", "npm", "", "typescript", 10, 500)
	if err != nil || truncated || note != "" {
		t.Fatalf("tree err=%v truncated=%v note=%q", err, truncated, note)
	}
	if tree.Name != "typescript" || tree.Version != "5.0.0" || len(tree.Dependencies) != 1 ||
		tree.Dependencies[0].Name != "dep-a" || tree.Dependencies[0].Depth != 1 {
		t.Fatalf("tree = %+v", tree)
	}
	// 节点上限截断。
	run.resp["npm ls -g --all --json"] = pkgResp{out: `{"dependencies":{"root":{"version":"1","dependencies":{"a":{"version":"1"},"b":{"version":"1"}}}}}`}
	tree, truncated, _, err = g.PackageDependencyTree(context.Background(), "node", "npm", "", "root", 10, 2)
	if err != nil || !truncated || len(tree.Dependencies) != 1 {
		t.Fatalf("truncated tree = %+v truncated=%v err=%v", tree, truncated, err)
	}
	// bun / pecl 降级：根节点 + note。
	run.resp["bun pm ls -g"] = pkgResp{out: "/tmp/bun node_modules (1 installed)\n│── is-odd@3.0.1\n"}
	tree, truncated, note, err = g.PackageDependencyTree(context.Background(), "node", "bun", "", "is-odd", 10, 500)
	if err != nil || truncated || tree.Version != "3.0.1" || note == "" || len(tree.Dependencies) != 0 {
		t.Fatalf("bun tree = %+v note=%q err=%v", tree, note, err)
	}
	run.resp["pecl list"] = pkgResp{out: "Package Version State\nredis 6.1.0 stable\n"}
	tree, _, note, err = g.PackageDependencyTree(context.Background(), "php_fpm", "pecl", "8.3", "redis", 10, 500)
	if err != nil || tree.Version != "6.1.0" || note == "" {
		t.Fatalf("pecl tree = %+v note=%q err=%v", tree, note, err)
	}
}

func TestDistroDependencyTreeAndExportRows(t *testing.T) {
	run := &pkgRun{resp: map[string]pkgResp{
		"dpkg-query -W -f=${Status} ${Version} php8.3-curl":         {out: "install ok installed 8.3.6\n"},
		"apt-cache depends php8.3-curl":                             {out: "  Depends: libc6\n  Depends: <virtual>\n  PreDepends: libssl3\n"},
		"dpkg-query -W -f=${Package}|${Status}|${Version}\\n php-*": {out: "php8.3-curl|install ok installed|8.3.6\nphp8.3-gd|install ok installed|8.3.6\n"},
	}}
	g := newPkgGateway(run, &VendorIO{ReadFile: func(string) ([]byte, error) { return nil, errors.New("nf") }})
	g.lookPath = func(string) (string, error) { return "/usr/bin/x", nil }
	tree, truncated, note, err := g.PackageDependencyTree(context.Background(), "php_fpm", "distro", "", "php8.3-curl", 10, 500)
	if err != nil || truncated || note == "" || len(tree.Dependencies) != 2 ||
		tree.Dependencies[0].Name != "libc6" || tree.Dependencies[1].Name != "libssl3" {
		t.Fatalf("distro tree = %+v note=%q err=%v", tree, note, err)
	}
	rows, err := g.ExportPackageRows(context.Background(), "php_fpm", "distro", "")
	if err != nil || len(rows) != 2 || rows[0].Name != "php8.3-curl" || rows[1].Name != "php8.3-gd" {
		t.Fatalf("export rows = %+v err=%v", rows, err)
	}
}
