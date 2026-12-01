// 夹具：产品代码干净，命中只在测试文件里（-include-tests 才纳入）。
package tests

import (
	"context"
	"os/exec"
)

func Run(ctx context.Context, name string, args []string) {
	_ = exec.CommandContext(ctx, name, args...)
}
