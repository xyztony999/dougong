// 夹具：每条检查项至少一处命中；行尾的 want 注记标出该行应命中的规则。
package violations

import (
	"context"
	"os"
	"os/exec"
	"syscall"
)

const (
	shBin  = "/bin/sh"
	cmdExe = "cmd.exe"
	nginx  = "nginx"
	plain  = "plainname"
)

type runner struct{ shellBin string }

// ① 程序本身是 shell（字面量、常量、拼接、名字像 shell）。
func shells(ctx context.Context, user, command string) {
	exec.CommandContext(ctx, "sh", "-c", "ls -l")                 // want NOSHELL001
	exec.CommandContext(ctx, shBin, "-c", "echo "+user)           // want NOSHELL001
	exec.CommandContext(ctx, cmdExe, "/C", "dir "+user)           // want NOSHELL001
	exec.CommandContext(ctx, "pwsh", "-Command", "Get-ChildItem") // want NOSHELL001
	exec.Command("bash", "-lc", user)                             // want NOSHELL001 NOSHELL004
	exec.CommandContext(ctx, r.shellBin, "-c", command)           // want NOSHELL001
}

var r runner

// ② 程序不是 shell，但参数里带着 shell。
func wrapped(ctx context.Context, user, script string) {
	exec.CommandContext(ctx, "sudo", "-u", user, "sh", "-c", script) // want NOSHELL001
	exec.CommandContext(ctx, "env", "FOO=1", "bash", "-lc", script)  // want NOSHELL001
}

// ③ -c 类开关：未解析程序带运行时值 → 阻断；已知程序 → 复核。
func flags(ctx context.Context, name, conf string) {
	exec.CommandContext(ctx, name, "-c", conf)                // want NOSHELL002
	exec.CommandContext(ctx, "su", "-c", conf, "root")        // want NOSHELL002
	exec.CommandContext(ctx, nginx, "-c", "/etc/nginx/nginx") // want NOSHELL003
	exec.CommandContext(ctx, plain, "-c", conf)               // want NOSHELL003
}

// ④⑤ 裸进程启动接口与 Windows 批处理。
func raw(argv []string, ctx context.Context) {
	_, _ = os.StartProcess("ls", argv, nil)      // want NOSHELL005
	_ = syscall.Exec("/bin/ls", argv, nil)       // want NOSHELL005
	_ = &exec.Cmd{Path: "/bin/ls", Args: argv}   // want NOSHELL005
	exec.CommandContext(ctx, "build.bat")        // want NOSHELL006
	exec.CommandContext(ctx, "C:\\tools\\x.CMD") // want NOSHELL006
}
