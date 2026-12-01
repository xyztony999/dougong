// 夹具：全部是合规的参数数组调用，不应有任何命中。
package clean

import (
	"context"
	"os/exec"
)

const nginxBin = "nginx"

func extraArgs() []string { return []string{"--no-pager"} }

func Run(ctx context.Context, name, dir string) {
	cmd := exec.CommandContext(ctx, nginxBin, "-t")
	_ = cmd.Run()
	_ = exec.CommandContext(ctx, "tar", "-czf", "out.tgz", dir)
	_ = exec.CommandContext(ctx, "systemctl", "show", "nginx.service", "--property=MainPID")
	_ = exec.CommandContext(ctx, "journalctl", extraArgs()...)
	_ = exec.CommandContext(ctx, name, "-n", "20")
	_ = exec.CommandContext(ctx, "docker", "compose", "-f", dir, "up", "-d")
	_ = exec.CommandContext(ctx, "sh")           // 只启动 shell，没有命令串
	_ = exec.CommandContext(ctx, "bash", "x.sh") // 执行脚本文件，不是命令串
	_ = exec.CommandContext(ctx, "tar", "-c")    // -c 后面没有参数，不是命令串
	_ = exec.CommandContext(ctx)                 // 没有参数
}
