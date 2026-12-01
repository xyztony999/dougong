// 夹具：供登记清单豁免的命中（形态与 cronx/runner.go 的 A-C2 登记豁免相同）。
package site

import (
	"context"
	"os/exec"
)

type runner struct{ shellBin string }

func (r *runner) Run(ctx context.Context, command string) {
	exec.CommandContext(ctx, r.shellBin, "-c", command)
}
