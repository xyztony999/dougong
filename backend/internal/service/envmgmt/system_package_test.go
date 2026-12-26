package envmgmt

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
)

func TestSystemPackageGatewayOHS(t *testing.T) {
	ctx := context.Background()
	run := func(ctx context.Context, env map[string]string, name string, args []string) (string, error) {
		switch name {
		case "apt":
			return "Listing...\nopenssl/noble-security 2.0 amd64 [upgradable from: 1.0]\n", nil
		case "dpkg-query":
			pkg := args[len(args)-1]
			if pkg == "failpkg" {
				return "unknown ok not-installed \n", errors.New("exit status 1")
			}
			if pkg == "newpkg" {
				return "install ok installed 2.0\n", nil
			}
			return "install ok installed 1.0\n", nil
		case "apt-get":
			if strings.Contains(strings.Join(args, " "), "failpkg") {
				return "E: Unable to locate package failpkg\n", errors.New("exit status 100")
			}
			if len(args) > 0 && args[0] == "update" {
				return "Hit:1 http://example.invalid noble InRelease\n", nil
			}
			return "Setting up newpkg (2.0) ...\n", nil
		}
		return "", errors.New("unexpected " + name)
	}
	probe := func(name string) (string, error) {
		switch name {
		case "apt", "dpkg-query", "apt-get":
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
	gw := envpack.NewGatewayWithRunners(probe, run)
	ohs := NewSystemPackageGateway(gw)

	ch := ohs.DetectSystemChannel()
	if !ch.Available || ch.Family != "apt" || ch.Reason != "" {
		t.Fatalf("channel = %+v", ch)
	}
	if err := ohs.RefreshIndex(ctx); err != nil {
		t.Fatalf("RefreshIndex: %v", err)
	}
	list, err := ohs.ListUpgradable(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "openssl" || !list[0].IsSecurity {
		t.Fatalf("ListUpgradable = %+v err=%v", list, err)
	}
	installed, version, err := ohs.QueryInstalled(ctx, "openssl")
	if err != nil || !installed || version != "1.0" {
		t.Fatalf("QueryInstalled = %v/%q err=%v", installed, version, err)
	}
	var chunks []string
	res, err := ohs.InstallSystemPackages(ctx, []string{"newpkg", "failpkg"}, func(s string) { chunks = append(chunks, s) })
	if err != nil {
		t.Fatalf("InstallSystemPackages: %v", err)
	}
	if len(res.Packages) != 2 {
		t.Fatalf("packages = %+v", res.Packages)
	}
	if res.Packages[0].Name != "newpkg" || res.Packages[0].Result != "succeeded" || res.Packages[0].TargetVersion != "2.0" {
		t.Fatalf("newpkg result = %+v", res.Packages[0])
	}
	if res.Packages[1].Name != "failpkg" || res.Packages[1].Result != "failed" || res.Packages[1].Error == "" {
		t.Fatalf("failpkg result = %+v", res.Packages[1])
	}
	if len(chunks) == 0 || !strings.Contains(res.OutputTail, "Setting up newpkg") || !strings.Contains(res.OutputTail, "Unable to locate package failpkg") {
		t.Fatalf("chunks=%v tail=%q", chunks, res.OutputTail)
	}

	// 通道不可用：全部方法如实失败（不虚构）。
	noProbe := func(name string) (string, error) { return "", errors.New("not found") }
	ohs2 := NewSystemPackageGateway(envpack.NewGatewayWithRunners(noProbe, run))
	if ch2 := ohs2.DetectSystemChannel(); ch2.Available || ch2.Reason == "" {
		t.Fatalf("channel unavailable = %+v", ch2)
	}
	if err := ohs2.RefreshIndex(ctx); err == nil {
		t.Fatal("RefreshIndex must fail when channel unavailable")
	}
	if _, err := ohs2.ListUpgradable(ctx); err == nil {
		t.Fatal("ListUpgradable must fail when channel unavailable")
	}
	if _, _, err := ohs2.QueryInstalled(ctx, "openssl"); err == nil {
		t.Fatal("QueryInstalled must fail when channel unavailable")
	}
	if _, err := ohs2.InstallSystemPackages(ctx, []string{"x"}, nil); err == nil {
		t.Fatal("InstallSystemPackages must fail when channel unavailable")
	}
}
