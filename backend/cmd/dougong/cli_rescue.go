// 本文件是 v3.4 紧急救援扩展（api-panel-core.md v3.4 4.1.4「CLI 入口」，D-P26/F8）：
// dougong https-off / cert-detach 两命令与 dougong info 的「实际监听」现场探测。
// 形态沿 unbind-domain / disable-2fa 先例（进程内 service 复用、同事务审计、
// 来源 cli）；重启交互为两条救援命令的例外口径——修复对象恰是「改了配置但
// 没重启」的卡死态，故 systemd 环境默认询问后 systemctl restart dougong
// （参数数组，R-08），-yes 跳过询问、-no-restart 只改配置；非 systemd 环境只
// 改配置并打印手工重启提示。
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	storepanel "github.com/dougong/dougong/backend/internal/store/panel"
)

const (
	// probeListenTimeout 实际监听探测总时限（D-P26/F6③：对本机监听端口做一次
	// 现场探测，TLS 握手尝试失败再以明文 HTTP 探测——两阶段共享 2s 预算）。
	probeListenTimeout = 2 * time.Second
	// manualRestartHint 非 systemd 环境 / -no-restart / 询问回答否时输出的
	// 手工重启提示（救援命令的修复对象是「改了配置没重启」，此提示必须醒目）。
	manualRestartHint = "请手动重启面板服务，HTTPS 关闭才会生效"
)

// listenProbe 是一次实际监听探测的结论（进程实况，D0 P6/R7——与配置态
// 「HTTPS 模式」行区分）。
type listenProbe struct {
	Kind     string   // tls | plain | none
	Domains  []string // TLS：当前证书覆盖域名（SAN）
	NotAfter string   // TLS：证书有效期至（本地时区可读形态）
}

// probeListen 对 addr 做一次现场探测（先 TLS 握手、失败再明文 HTTP 探测，
// 共享 total 预算）：TLS 握手成功 → kind=tls 并附证书域名与有效期；明文响应
// → kind=plain；端口不通/未运行 → kind=none。
func probeListen(addr string, total time.Duration) listenProbe {
	deadline := time.Now().Add(total)
	// 第一阶段：TLS 握手（InsecureSkipVerify——探测目的是「是否 TLS」，不校验
	// 证书链；MinVersion 保持默认从严）。
	dialer := &net.Dialer{Deadline: deadline}
	if conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{InsecureSkipVerify: true}); err == nil {
		p := listenProbe{Kind: "tls"}
		cs := conn.ConnectionState()
		if len(cs.PeerCertificates) > 0 {
			leaf := cs.PeerCertificates[0]
			p.Domains = append([]string(nil), leaf.DNSNames...)
			p.NotAfter = leaf.NotAfter.Local().Format("2006-01-02 15:04:05 MST")
		}
		_ = conn.Close()
		return p
	}
	// 第二阶段：明文 HTTP 探测（HEAD / HTTP/1.0；响应行以 HTTP/ 开头即明文服务）。
	conn, err := net.DialTimeout("tcp", addr, time.Until(deadline))
	if err != nil {
		return listenProbe{Kind: "none"}
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(deadline); err != nil {
		return listenProbe{Kind: "none"}
	}
	if _, err := conn.Write([]byte("HEAD / HTTP/1.0\r\n\r\n")); err != nil {
		return listenProbe{Kind: "none"}
	}
	buf := make([]byte, 64)
	n, rerr := conn.Read(buf)
	if rerr == nil && n > 0 && bytes.HasPrefix(buf[:n], []byte("HTTP/")) {
		return listenProbe{Kind: "plain"}
	}
	return listenProbe{Kind: "none"}
}

// probeTargetFor 探测地址选择（listen_scope/listen_address/listen_port）：
// 通配地址（0.0.0.0/::/空）用本机回环 127.0.0.1——探测的是本机进程；
// custom 沿配置地址；localhost 恒 127.0.0.1。
func probeTargetFor(pc storepanel.Config) string {
	host := "127.0.0.1"
	switch pc.ListenScope {
	case storepanel.ListenScopeLocalhost:
	case storepanel.ListenScopeCustom:
		if pc.ListenAddress != nil && *pc.ListenAddress != "" {
			host = *pc.ListenAddress
			if host == "0.0.0.0" || host == "::" {
				host = "127.0.0.1"
			}
		}
	}
	return net.JoinHostPort(host, strconv.Itoa(pc.ListenPort))
}

// systemdUnitAvailable systemd 环境判定（systemctl 可用且 dougong.service
// 单元存在）：`systemctl list-unit-files <unit> --no-legend` 通道级成功且
// 输出非空即视为可用（二进制缺失/非 systemd 主机 → 通道失败或空输出）。
func systemdUnitAvailable(ctx context.Context, run systemctlRunner) bool {
	sctx, cancel := context.WithTimeout(ctx, cliSystemctlTimeout)
	defer cancel()
	res := run(sctx, "list-unit-files", cliUnitName, "--no-legend")
	return res.Err == nil && strings.TrimSpace(res.Stdout) != ""
}

// askRestartQuestion 询问是否立即重启（默认 N；EOF/非交互输入视为否）。
func askRestartQuestion(env cliEnv) bool {
	in := env.stdin
	if in == nil {
		in = io.Reader(strings.NewReader("\n"))
	}
	fmt.Fprint(env.stdout, "是否立即重启面板服务？〔y/N〕")
	line, _ := bufio.NewReader(in).ReadString('\n')
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes"
}

// rescueRestartFlow 救援命令的重启编排（v3.4 例外口径）：-no-restart 或非
// systemd 环境只打印手工重启提示；systemd 环境默认询问（-yes 跳过）后执行
// `systemctl restart dougong`（参数数组）；重启失败退出码 1 并如实说明
// 「配置已保存，但重启失败」。
func rescueRestartFlow(ctx context.Context, env cliEnv, yes, noRestart bool) int {
	if noRestart {
		fmt.Fprintln(env.stdout, manualRestartHint)
		return cliExitOK
	}
	if !systemdUnitAvailable(ctx, env.systemctl) {
		fmt.Fprintln(env.stdout, manualRestartHint)
		return cliExitOK
	}
	if !yes && !askRestartQuestion(env) {
		fmt.Fprintln(env.stdout, manualRestartHint)
		return cliExitOK
	}
	sctx, cancel := context.WithTimeout(ctx, cliSystemctlTimeout)
	defer cancel()
	res := env.systemctl(sctx, "restart", cliUnitName)
	if res.Err != nil || res.ExitCode != 0 {
		reason := ""
		if res.Err != nil {
			reason = res.Err.Error()
		} else {
			reason = strings.TrimSpace(res.Stderr)
			if reason == "" {
				reason = strings.TrimSpace(res.Stdout)
			}
			if reason == "" {
				reason = fmt.Sprintf("退出码 %d", res.ExitCode)
			}
		}
		fmt.Fprintf(env.stdout, "配置已保存，但重启失败: %s\n", reason)
		fmt.Fprintln(env.stdout, manualRestartHint)
		return cliExitFail
	}
	fmt.Fprintln(env.stdout, "面板服务已重启，HTTPS 模式的修改已生效")
	return cliExitOK
}

// parseRescueFlags 解析 https-off / cert-detach 两命令的旗标（-yes /
// -no-restart 互斥；多余位置参数拒绝）。
func parseRescueFlags(name string, args []string, env cliEnv) (yes, noRestart bool, code int) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(env.stdout)
	yesPtr := fs.Bool("yes", false, "跳过重启询问，直接重启面板服务")
	noRestartPtr := fs.Bool("no-restart", false, "只改配置，不重启面板服务")
	if err := fs.Parse(args); err != nil {
		return false, false, cliExitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(env.stdout, "AUTH_012: 参数错误 — 用法：dougong %s [-yes | -no-restart]（多余参数 %q）\n", name, fs.Arg(0))
		return false, false, cliExitUsage
	}
	if *yesPtr && *noRestartPtr {
		fmt.Fprintf(env.stdout, "AUTH_012: 参数错误 — -yes 与 -no-restart 互斥\n")
		return false, false, cliExitUsage
	}
	return *yesPtr, *noRestartPtr, cliExitOK
}

// runRescueService 打开 CLI 服务并完成幂等单例自检（两救援命令共用前置）。
type rescueSvc struct {
	*cliServices
	panelCfg storepanel.Config
}

func openRescueServices(ctx context.Context, env cliEnv) (*rescueSvc, int) {
	svc, err := openCLIServices(ctx, env)
	if err != nil {
		fmt.Fprintf(env.stdout, "打开面板数据失败: %v\n", err)
		return nil, cliExitFail
	}
	pc, err := svc.panelSvc.Bootstrap(ctx) // 幂等单例自检（I-P01）
	if err != nil {
		svc.close()
		fmt.Fprintf(env.stdout, "读取面板配置失败: %v\n", err)
		return nil, cliExitFail
	}
	return &rescueSvc{cliServices: svc, panelCfg: pc}, cliExitOK
}

// cliHTTPSOff `dougong https-off [-yes | -no-restart]`（写，紧急救援，v3.4）：
// 强制关闭面板 HTTPS（https_mode=off，证书材料保留）；systemd 环境默认询问
// 后重启；审计 panel_https_forced_off（change，source=cli，detail=
// {httpsModeBefore}）。已 off → 零写入并如实提示（不询问重启）。
func cliHTTPSOff(ctx context.Context, env cliEnv, args []string) int {
	yes, noRestart, code := parseRescueFlags("https-off", args, env)
	if code != cliExitOK {
		return code
	}
	svc, code := openRescueServices(ctx, env)
	if svc == nil {
		return code
	}
	defer svc.close()

	before, changed, err := svc.panelSvc.HTTPSOffViaCLI(ctx, env.operator)
	if err != nil {
		if _, usage := printErrcode(env.stdout, err); usage {
			return cliExitUsage
		}
		fmt.Fprintf(env.stdout, "关闭面板 HTTPS 失败: %v\n", err)
		return cliExitFail
	}
	if !changed {
		fmt.Fprintln(env.stdout, "面板 HTTPS 已是关闭状态，无需处理")
		return cliExitOK
	}
	fmt.Fprintf(env.stdout, "已关闭面板 HTTPS（原模式 %s，证书保留）\n", before)
	return rescueRestartFlow(ctx, env, yes, noRestart)
}

// cliCertDetach `dougong cert-detach [-yes | -no-restart]`（写，紧急救援，
// v3.4）：解除面板证书（与 HTTP POST /panel/cert/detach 同一 service 层——
// 删 panel_cert 行 + https_mode=off，证书表行不动）；重启交互与 https-off
// 同规则；审计 panel_cert_detached（source=cli）。无行且已 off → 幂等如实
// 提示（不询问重启）。
func cliCertDetach(ctx context.Context, env cliEnv, args []string) int {
	yes, noRestart, code := parseRescueFlags("cert-detach", args, env)
	if code != cliExitOK {
		return code
	}
	svc, code := openRescueServices(ctx, env)
	if svc == nil {
		return code
	}
	defer svc.close()

	before, changed, err := svc.panelSvc.CertDetachViaCLI(ctx, env.operator)
	if err != nil {
		if _, usage := printErrcode(env.stdout, err); usage {
			return cliExitUsage
		}
		fmt.Fprintf(env.stdout, "解除面板证书失败: %v\n", err)
		return cliExitFail
	}
	if !changed {
		fmt.Fprintln(env.stdout, "面板未安装证书且 HTTPS 已关闭，无需解除")
		return cliExitOK
	}
	fmt.Fprintf(env.stdout, "已解除面板证书，HTTPS 已关闭（原模式 %s）\n", before)
	return rescueRestartFlow(ctx, env, yes, noRestart)
}
