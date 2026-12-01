// 夹具：导入别名要认，同名的外部包不能误当成 os/exec。
package imports

import (
	"context"
	exec "example.com/other/exec"
	xexec "os/exec"
)

func aliased(ctx context.Context, command string) {
	xexec.CommandContext(ctx, "sh", "-c", command) // want NOSHELL001
	// 下两行用的是外部包 example.com/other/exec 的同名函数，不属于本规则。
	exec.Command("sh", "-c", command)
	exec.CommandContext(ctx, "sh", "-c", command)
}
