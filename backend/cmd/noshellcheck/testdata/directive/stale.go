// 夹具：两种写坏的标注——标在了没有命中的行、没写理由。
package stale

import (
	"context"
	"os/exec"
)

func stale(ctx context.Context) {
	exec.CommandContext(ctx, "ls", "-l") //noshellcheck:allow 这一行其实没有命中
	//noshellcheck:allow
	exec.CommandContext(ctx, "sh", "-c", "ls")
}
