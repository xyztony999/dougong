package tests

import (
	"context"
	"os/exec"
	"testing"
)

func TestShellInTestFile(t *testing.T) {
	_ = exec.CommandContext(context.Background(), "sh", "-c", "echo hi")
}
