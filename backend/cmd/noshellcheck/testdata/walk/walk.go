// 夹具：目录遍历的根——本文件干净；各被跳过目录里都埋了命中。
package walk

import (
	"context"
	"os/exec"
)

func Run(ctx context.Context, name string, args []string) {
	_ = exec.CommandContext(ctx, name, args...)
}
