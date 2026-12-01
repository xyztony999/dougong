// 夹具：就地豁免标注的合规用法——每条标注都对应一处命中，且都写了理由。
package directive

import (
	"context"
	"os/exec"
)

func withDirectives(ctx context.Context, command string) {
	exec.CommandContext(ctx, "sh", "-c", "ls") //noshellcheck:allow 固定脚本，不含任何用户输入
	//noshellcheck:allow 历史接口只能收整条命令，改造排期见 tasks T12
	exec.CommandContext(ctx, "bash", "-c", command)
	exec.Command("sh") //noshellcheck:allow 仅启动交互 shell，不执行命令串
}
