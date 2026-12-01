// 夹具：只有复核级命中——缺省不阻断，-strict 下阻断。
package review

import (
	"context"
	"os/exec"
)

const nginx = "nginx"

func reviewOnly(ctx context.Context, conf string) {
	exec.CommandContext(ctx, nginx, "-c", conf) // want NOSHELL003
	exec.Command("ls", "-l")                    // want NOSHELL004
	exec.CommandContext(ctx, "build.cmd")       // want NOSHELL006
}
