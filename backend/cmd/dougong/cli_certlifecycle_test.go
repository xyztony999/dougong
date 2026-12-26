// cli_certlifecycle_test.go v3.4 救援命令与实际监听探测测试（api-panel-core.md
// v3.4 4.1.4，D-P26/F6/F8）：https-off / cert-detach（配置与审计 source=cli、
// -yes / -no-restart、systemd 询问后 systemctl restart 参数数组、非 systemd 手工
// 提示、幂等）、info 的「实际监听」行（TLS / 明文 / 无监听三态，回环实听）、
// 交互菜单 12/13 两项。真实临时 SQLite + fake systemctl（沿 cli_test.go 基座）。
package main

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/tls"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	storepanel "github.com/dougong/dougong/backend/internal/store/panel"
)

// seedPanelCert 直插面板证书行（测试预置态）。
func (e *cliTestEnv) seedPanelCert(t *testing.T) {
	t.Helper()
	certPEM, keyPEM, _, err := issueSelfSignedForTest()
	if err != nil {
		t.Fatalf("issue self signed: %v", err)
	}
	db := e.open(t)
	if err := storepanel.New(db).Cert().Upsert(context.Background(), storepanel.Cert{
		CertPEM: certPEM, KeyPEM: keyPEM, Source: storepanel.CertSourceAcme,
	}, time.Now()); err != nil {
		t.Fatalf("seed panel cert: %v", err)
	}
}

// systemdYes 预置 fake systemctl：list-unit-files 报告单元存在（systemd 环境形）。
func (e *cliTestEnv) systemdYes() {
	e.fake.results = append(e.fake.results,
		systemctlResult{Stdout: "dougong.service enabled enabled\n"})
}

func TestCLIHTTPSOff(t *testing.T) {
	t.Run("-no-restart 只改配置不重启", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{HTTPSMode: ptrStr("acme")})
		e.seedPanelCert(t)
		code := runCLIArgs(t, e, "https-off", "-no-restart")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "已关闭面板 HTTPS（原模式 acme，证书保留）", manualRestartHint)
		if pc := e.panelConfig(t); pc.HTTPSMode != storepanel.HTTPSModeOff {
			t.Fatalf("https_mode=%v want off", pc.HTTPSMode)
		}
		// 证书材料保留（panel_cert 行不动）。
		if _, err := storepanel.New(e.open(t)).Cert().Get(context.Background()); err != nil {
			t.Fatalf("cert row must survive: %v", err)
		}
		var found bool
		for _, r := range e.auditRows(t) {
			if r.Action == "panel_https_forced_off" && r.Source == "cli" &&
				strings.Contains(r.Detail, `"httpsModeBefore":"acme"`) {
				found = true
			}
		}
		if !found {
			t.Fatalf("缺少 panel_https_forced_off source=cli 审计: %+v", e.auditRows(t))
		}
		for _, c := range e.fake.calls {
			if c[0] == "restart" {
				t.Fatalf("-no-restart must not restart: %+v", e.fake.calls)
			}
		}
	})
	t.Run("systemd 下 -yes 跳过询问直接重启", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{HTTPSMode: ptrStr("imported")})
		e.systemdYes()
		code := runCLIArgs(t, e, "https-off", "-yes")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "已关闭面板 HTTPS", "面板服务已重启")
		last := e.fake.calls[len(e.fake.calls)-1]
		if last[0] != "restart" || last[1] != "dougong.service" {
			t.Fatalf("restart args = %+v", last)
		}
		if len(last) != 2 { // 参数数组：无 shell 中介
			t.Fatalf("restart must be bare args: %+v", last)
		}
	})
	t.Run("systemd 下默认询问 N 则不重启", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{HTTPSMode: ptrStr("acme")})
		e.systemdYes()
		e.env.stdin = strings.NewReader("n\n")
		code := runCLIArgs(t, e, "https-off")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "是否立即重启面板服务", manualRestartHint)
		for _, c := range e.fake.calls {
			if c[0] == "restart" {
				t.Fatalf("answer N must not restart: %+v", e.fake.calls)
			}
		}
	})
	t.Run("非 systemd 环境只改配置并提示", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{HTTPSMode: ptrStr("self_signed")})
		code := runCLIArgs(t, e, "https-off")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "已关闭面板 HTTPS", manualRestartHint)
		for _, c := range e.fake.calls {
			if c[0] == "restart" {
				t.Fatalf("non-systemd must not restart: %+v", e.fake.calls)
			}
		}
	})
	t.Run("已 off 幂等零写零审计", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t) // 默认 off
		code := runCLIArgs(t, e, "https-off", "-yes")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "已是关闭状态")
		if rows := e.auditRows(t); len(rows) != 0 {
			t.Fatalf("idempotent must not audit: %+v", rows)
		}
		for _, c := range e.fake.calls {
			if c[0] == "restart" {
				t.Fatalf("idempotent must not restart: %+v", e.fake.calls)
			}
		}
	})
	t.Run("重启失败退出码 1 并如实说明", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{HTTPSMode: ptrStr("acme")})
		e.fake.results = append(e.fake.results,
			systemctlResult{Stdout: "dougong.service enabled enabled\n"},
			systemctlResult{ExitCode: 1, Stderr: "Job for dougong.service failed.\n"})
		code := runCLIArgs(t, e, "https-off", "-yes")
		if code != cliExitFail {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "配置已保存，但重启失败", "Job for dougong.service failed")
	})
	t.Run("参数校验：两标志互斥/多余参数退出码 2", func(t *testing.T) {
		e := newCLITestEnv(t)
		if got := runCLIArgs(t, e, "https-off", "-yes", "-no-restart"); got != cliExitUsage {
			t.Fatalf("mutually exclusive exit=%d", got)
		}
		if got := runCLIArgs(t, e, "https-off", "extra"); got != cliExitUsage {
			t.Fatalf("extra arg exit=%d", got)
		}
	})
}

func TestCLICertDetach(t *testing.T) {
	t.Run("解除+审计+重启询问", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{HTTPSMode: ptrStr("imported")})
		e.seedPanelCert(t)
		e.systemdYes()
		e.env.stdin = strings.NewReader("n\n")
		code := runCLIArgs(t, e, "cert-detach")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "已解除面板证书，HTTPS 已关闭（原模式 imported）", "是否立即重启面板服务")
		if _, err := storepanel.New(e.open(t)).Cert().Get(context.Background()); err == nil {
			t.Fatal("cert row must be deleted")
		}
		if pc := e.panelConfig(t); pc.HTTPSMode != storepanel.HTTPSModeOff {
			t.Fatalf("https_mode=%v want off", pc.HTTPSMode)
		}
		var found bool
		for _, r := range e.auditRows(t) {
			if r.Action == "panel_cert_detached" && r.Source == "cli" &&
				strings.Contains(r.Detail, `"httpsModeBefore":"imported"`) {
				found = true
			}
		}
		if !found {
			t.Fatalf("缺少 panel_cert_detached source=cli 审计: %+v", e.auditRows(t))
		}
		for _, c := range e.fake.calls {
			if c[0] == "restart" {
				t.Fatalf("answer N must not restart: %+v", e.fake.calls)
			}
		}
	})
	t.Run("无行且已 off 幂等", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		code := runCLIArgs(t, e, "cert-detach", "-yes")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "无需解除")
		if rows := e.auditRows(t); len(rows) != 0 {
			t.Fatalf("idempotent must not audit: %+v", rows)
		}
		for _, c := range e.fake.calls {
			if c[0] == "restart" {
				t.Fatalf("idempotent must not restart: %+v", e.fake.calls)
			}
		}
	})
	t.Run("两标志互斥退出码 2", func(t *testing.T) {
		e := newCLITestEnv(t)
		if got := runCLIArgs(t, e, "cert-detach", "-yes", "-no-restart"); got != cliExitUsage {
			t.Fatalf("exit=%d", got)
		}
	})
}

func TestCLIInfoActualListen(t *testing.T) {
	// TLS：本地回环 TLS 监听（自签证书 SAN=localhost）→ 实际监听行附域名与有效期。
	t.Run("TLS 监听附证书域名与有效期", func(t *testing.T) {
		certPEM, keyPEM, _, err := issueSelfSignedForTest()
		if err != nil {
			t.Fatal(err)
		}
		pair, err := tls.X509KeyPair([]byte(certPEM), []byte(keyPEM))
		if err != nil {
			t.Fatalf("keypair: %v", err)
		}
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		srv := &http.Server{Handler: http.NotFoundHandler(),
			TLSConfig: &tls.Config{Certificates: []tls.Certificate{pair}}}
		go func() { _ = srv.ServeTLS(ln, "", "") }()
		defer func() { _ = srv.Close() }()

		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{
			ListenScope:   ptrStr("custom"),
			ListenAddress: ptrStr("127.0.0.1"),
			ListenPort:    intPtr(ln.Addr().(*net.TCPAddr).Port),
		})
		code := runCLIArgs(t, e, "info")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "HTTPS 模式: off", "实际监听: HTTPS（TLS）", "证书域名: localhost", "有效期至 ")
	})
	t.Run("明文监听", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		srv := &http.Server{Handler: http.NotFoundHandler()}
		go func() { _ = srv.Serve(ln) }()
		defer func() { _ = srv.Close() }()

		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{
			ListenScope:   ptrStr("custom"),
			ListenAddress: ptrStr("127.0.0.1"),
			ListenPort:    intPtr(ln.Addr().(*net.TCPAddr).Port),
		})
		code := runCLIArgs(t, e, "info")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "实际监听: HTTP（明文）")
	})
	t.Run("无监听如实提示", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := ln.Addr().(*net.TCPAddr).Port
		_ = ln.Close() // 取一个空闲端口后立即关闭（服务未运行形态）

		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{
			ListenScope:   ptrStr("custom"),
			ListenAddress: ptrStr("127.0.0.1"),
			ListenPort:    intPtr(port),
		})
		code := runCLIArgs(t, e, "info")
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "实际监听: 未能探测（服务未运行或端口不通）")
	})
	t.Run("探测地址回环选择（all → 127.0.0.1）", func(t *testing.T) {
		if got := probeTargetFor(storepanel.Config{ListenScope: storepanel.ListenScopeAll, ListenPort: 18443}); got != "127.0.0.1:18443" {
			t.Fatalf("all target = %s", got)
		}
		if got := probeTargetFor(storepanel.Config{ListenScope: storepanel.ListenScopeLocalhost, ListenPort: 18443}); got != "127.0.0.1:18443" {
			t.Fatalf("localhost target = %s", got)
		}
		if got := probeTargetFor(storepanel.Config{ListenScope: storepanel.ListenScopeCustom,
			ListenAddress: ptrStr("0.0.0.0"), ListenPort: 18443}); got != "127.0.0.1:18443" {
			t.Fatalf("custom wildcard target = %s", got)
		}
	})
}

func TestCLIMenuRescueItems(t *testing.T) {
	t.Run("菜单含 12/13 两项", func(t *testing.T) {
		e := newCLITestEnv(t)
		code := cliMenu(e.env, strings.NewReader("0\n"))
		if code != cliExitOK {
			t.Fatalf("exit=%d", code)
		}
		wantOut(t, e.out, "12) 关闭面板 HTTPS（紧急救援）", "13) 解除面板证书（紧急救援）")
	})
	t.Run("菜单 12 关闭面板 HTTPS（确认后非 systemd 提示手工重启）", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{HTTPSMode: ptrStr("acme")})
		code := cliMenu(e.env, strings.NewReader("12\ny\nn\n0\n"))
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "确认关闭面板 HTTPS", "已关闭面板 HTTPS（原模式 acme，证书保留）", manualRestartHint)
		if pc := e.panelConfig(t); pc.HTTPSMode != storepanel.HTTPSModeOff {
			t.Fatalf("https_mode=%v", pc.HTTPSMode)
		}
	})
	t.Run("菜单 13 解除面板证书（幂等形态如实提示）", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		code := cliMenu(e.env, strings.NewReader("13\ny\n0\n"))
		if code != cliExitOK {
			t.Fatalf("exit=%d out=%s", code, e.out.String())
		}
		wantOut(t, e.out, "确认解除面板证书", "无需解除")
	})
	t.Run("菜单 12 输入非 y 取消", func(t *testing.T) {
		e := newCLITestEnv(t)
		e.ensureConfigRow(t)
		e.mutateConfig(t, storepanel.ConfigChanges{HTTPSMode: ptrStr("acme")})
		code := cliMenu(e.env, strings.NewReader("12\nx\n0\n"))
		if code != cliExitOK {
			t.Fatalf("exit=%d", code)
		}
		wantOut(t, e.out, "已取消")
		if pc := e.panelConfig(t); pc.HTTPSMode != storepanel.HTTPSModeAcme {
			t.Fatalf("cancel must not write: %v", pc.HTTPSMode)
		}
	})
}

// issueSelfSignedForTest 生成自签证书对（SAN=localhost；panel_cert 行与 TLS
// 探测监听用——与生产 IssueSelfSigned 同参）。
func issueSelfSignedForTest() (certPEM, keyPEM string, fields panelsvc.CertFields, err error) {
	return panelsvc.IssueSelfSigned(cryptorand.Reader, time.Now())
}

func ptrStr(s string) *string { return &s }

func intPtr(v int) *int { return &v }
