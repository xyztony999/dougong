package walk

import (
	"context"
	"os/exec"
)

func Bad(ctx context.Context) {
	_ = exec.CommandContext(ctx, "sh", "-c", "echo hi")
}
