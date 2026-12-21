package dockerx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// compose_ext.go 承载 v1.8 一键部署增强新增的 ComposeRunner 扩展方法
// （api-app-mgmt.md v1.8 D-30）：Pull（docker compose pull，升级前）与
// ConfigCheck（docker compose -f - config -q，自定义模板语法校验，标准输入
// 零落盘）。全部字面量参数数组（R-08）；compose 动词 pull 不入
// compose_action 枚举池（池仅覆盖 docker-mgmt HTTP 动作）。

// Pull 拉取项目镜像（docker compose pull；≤30 分钟；同项目互斥同 Run）。
// 兼容契约两种入参形态：项目名（api-app-mgmt.md v1.8 D-30 `Pull(ctx, project)
// (outputTail string, err error)`）或 ComposeProjectFact（含工作目录/编排文件）。
// 返回输出尾部与错误。
func (r *ComposeRunner) Pull(ctx context.Context, target any) (string, error) {
	var fact ComposeProjectFact
	switch v := target.(type) {
	case ComposeProjectFact:
		fact = v
	case string:
		facts, err := r.ListProjectFacts(ctx)
		if err != nil {
			return "", &ExecError{Verb: "compose pull", Reason: err.Error()}
		}
		found := false
		for i := range facts {
			if facts[i].Project == v {
				fact, found = facts[i], true
				break
			}
		}
		if !found {
			return "", &ExecError{Verb: "compose pull", Reason: "project not found: " + v}
		}
	default:
		return "", fmt.Errorf("dockerx: compose pull expects project name or fact, got %T", target)
	}
	if !r.tryAcquire(fact.Project) {
		return "", fmt.Errorf("%w: project %q", ErrBusy, fact.Project)
	}
	defer r.release(fact.Project)
	bin, err := lookPathFor(dockerBin)
	if err != nil {
		return "", &ExecError{Verb: "compose pull", Reason: err.Error()}
	}
	cctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(cctx, bin, composeArgs(fact, "pull")...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if runErr := cmd.Run(); runErr != nil {
		reason := strings.TrimSpace(stderr.String())
		if reason == "" {
			reason = strings.TrimSpace(stdout.String())
		}
		if reason == "" {
			reason = runErr.Error()
		}
		if cctx.Err() != nil {
			reason = fmt.Sprintf("timeout after 30m0s: %s", reason)
		}
		return strings.TrimSpace(stdout.String()), &ExecError{Verb: "compose pull", Reason: reason}
	}
	return strings.TrimSpace(stdout.String()), nil
}

// ConfigCheck 校验 compose 文本语法（`docker compose -f - config -q`，文本经
// 标准输入传入零落盘）。ok=false + output=错误输出 表示语法不合法（err=nil）；
// err≠nil 表示 docker/compose 不可用或通道失败（调用方映射 docker_unavailable）。
func (r *ComposeRunner) ConfigCheck(ctx context.Context, composeYAML string) (bool, string, error) {
	bin, err := lookPathFor(dockerBin)
	if err != nil {
		return false, "", &ExecError{Verb: "compose config", Reason: err.Error()}
	}
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, bin, "compose", "-f", "-", "config", "-q")
	cmd.Stdin = strings.NewReader(composeYAML)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	runErr := cmd.Run()
	output := strings.TrimSpace(out.String())
	if runErr != nil {
		var ee *exec.ExitError
		if errors.As(runErr, &ee) {
			return false, output, nil // 命令已执行，配置语法不合法
		}
		if cctx.Err() != nil {
			return false, output, &ExecError{Verb: "compose config", Reason: "timeout after 30s"}
		}
		return false, output, &ExecError{Verb: "compose config", Reason: runErr.Error()}
	}
	return true, output, nil
}
