package envpack

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

type sysTestExitErr int

func (e sysTestExitErr) Error() string { return fmt.Sprintf("exit status %d", int(e)) }
func (e sysTestExitErr) ExitCode() int { return int(e) }

func TestParseAptUpgradableDetailed(t *testing.T) {
	out := "Listing...\n" +
		"openssl/noble-security 3.0.2-0ubuntu1.15 amd64 [upgradable from: 3.0.2-0ubuntu1.10]\n" +
		"curl/noble-updates 8.5-1 amd64 [upgradable from: 8.5-0]\n" +
		"libssl3/noble-security 3.0.2-0ubuntu1.15 amd64 [upgradable from: 3.0.2-0ubuntu1.10]\n"
	items := parseAptUpgradableDetailed(out)
	if len(items) != 3 {
		t.Fatalf("items = %d: %+v", len(items), items)
	}
	ssl := items[0]
	if ssl.Name != "openssl" || ssl.CandidateVersion != "3.0.2-0ubuntu1.15" || ssl.CurrentVersion != "3.0.2-0ubuntu1.10" ||
		ssl.Source != "noble-security" || !ssl.IsSecurity {
		t.Fatalf("ssl item = %+v", ssl)
	}
	if items[1].IsSecurity || items[1].Source != "noble-updates" {
		t.Fatalf("curl item = %+v", items[1])
	}
}

func TestListUpgradableAptAndDnf(t *testing.T) {
	ctx := context.Background()
	var calls []string
	run := func(ctx context.Context, env map[string]string, name string, args []string) (string, error) {
		calls = append(calls, cmdKeyOf(name, args))
		switch name {
		case "apt":
			return "Listing...\nopenssl/noble-security 3.0.2-0ubuntu1.15 amd64 [upgradable from: 3.0.2-0ubuntu1.10]\n", nil
		case "dnf":
			return "openssl.x86_64 3.0.2-2 updates-security\n", sysTestExitErr(100)
		case "rpm":
			return "3.0.2-1", nil
		}
		return "", errors.New("unexpected " + name)
	}
	aptProbe := func(name string) (string, error) {
		if name == "apt" {
			return "/usr/bin/apt", nil
		}
		return "", errors.New("not found")
	}
	g := NewGatewayWithRunners(aptProbe, run)
	items, err := g.ListUpgradable(ctx, "apt")
	if err != nil {
		t.Fatalf("apt ListUpgradable: %v", err)
	}
	if len(items) != 1 || items[0].Name != "openssl" || !items[0].IsSecurity || items[0].CurrentVersion != "3.0.2-0ubuntu1.10" {
		t.Fatalf("apt items = %+v", items)
	}
	if calls[0] != "apt list --upgradable" {
		t.Fatalf("apt call = %q", calls[0])
	}

	dnfProbe := func(name string) (string, error) {
		if name == "dnf" || name == "rpm" {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
	g2 := NewGatewayWithRunners(dnfProbe, run)
	items2, err := g2.ListUpgradable(ctx, "dnf")
	if err != nil {
		t.Fatalf("dnf ListUpgradable: %v", err)
	}
	if len(items2) != 1 || items2[0].Name != "openssl" || !items2[0].IsSecurity ||
		items2[0].Source != "updates-security" || items2[0].CurrentVersion != "3.0.2-1" {
		t.Fatalf("dnf items = %+v", items2)
	}

	// 命令失败 → 错误（消费方映射 SEC_037）。
	g3 := NewGatewayWithRunners(aptProbe, func(ctx context.Context, env map[string]string, name string, args []string) (string, error) {
		return "E: failed", errors.New("exit status 100")
	})
	if _, err := g3.ListUpgradable(ctx, "apt"); err == nil {
		t.Fatal("apt failure must return error")
	}
	if _, err := g.ListUpgradable(ctx, "pacman"); err == nil {
		t.Fatal("unsupported family must return error")
	}
}

func cmdKeyOf(name string, args []string) string {
	out := name
	for _, a := range args {
		out += " " + a
	}
	return out
}
