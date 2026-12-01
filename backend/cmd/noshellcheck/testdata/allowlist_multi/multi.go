// 夹具：两行文本完全相同，用来验证一条清单条目不会一次放行多行。
package multi

import (
	"context"
	"os/exec"
)

type runner struct{ shellBin string }

func (r *runner) First(ctx context.Context, command string) {
	exec.CommandContext(ctx, r.shellBin, "-c", command)
}

func (r *runner) Second(ctx context.Context, command string) {
	exec.CommandContext(ctx, r.shellBin, "-c", command)
}
