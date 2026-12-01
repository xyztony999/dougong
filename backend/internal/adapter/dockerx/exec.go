package dockerx

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/errdefs"
)

// exec.go 承载容器内终端（v1.3 C7，api-docker-mgmt.md §4.4.5）的 daemon exec
// 通道：InspectContainer（实况复核与 D-22 归因输入）、ProbeShell（bash→sh
// 固定顺序探测）、AttachShell（TTY 交互通道）与 ExecHandle。exec 命令一律为
// 编译期字面量参数数组（R-08——候选 shell 与固定探测命令，不含任何用户输入；
// 请求参数仅 containerId，无任意命令执行面，I-11）。
//
// 「可用」=该 exec 能被 daemon 创建并启动（不看退出码——dash 等对 --version
// 可能非 0 退出，D-19）；首个能启动的候选即所选 shell，结论不缓存（D-19）。

// exec 通道编译期常量（api §3.4 业务常量表）。
const (
	// ProbeTimeoutPerCandidate 单个候选探测等待上限（10s；超时归一 DK_034）。
	ProbeTimeoutPerCandidate = 10 * time.Second
	// ExecEnvTerm 交互通道环境（容器未定义终端类型时保证按键与颜色正常）。
	ExecEnvTerm = "TERM=xterm-256color"
	// DefaultRunUser 容器未配置 User 时的默认用户（Docker 语义 uid 0）。
	DefaultRunUser = "root"
)

// ShellCandidates 容器内 shell 候选顺序（bash → sh，服务端固定白名单；D-19
// 请求不可指定）。
var ShellCandidates = []string{"bash", "sh"}

// ErrNoShell 容器内未找到可用 shell（bash / sh 均不存在，如精简镜像）
// → DK_033（哨兵；通道失败走 ExecError → DK_034）。
var ErrNoShell = errors.New("dockerx: no usable shell in container")

// execNotFoundHint daemon 对容器内不存在可执行文件的报错特征（exec 启动被拒
// 或 OCI runtime 失败文案；LANG=C 环境下 docker daemon 恒以英文报错）。
const execNotFoundHint = "executable file not found"

// ContainerDetail 是容器实况详情（预检/握手校验链与 D-22 断开归因的数据源；
// 读取即消亡的过程数据）。
type ContainerDetail struct {
	ContainerID string
	Name        string
	State       string // 映射态（running/stopped/paused 或过渡态原始值）
	RunUser     string // 容器配置 User 原文；未配置时 root（Docker 语义 uid 0）
	StartedAt   time.Time
	// StartedAtOK 启动时间是否可解析（D-22 归因输入：空值/零值/无法解析时
	// 归因从严 target_gone；false 时 StartedAt 为零值）。
	StartedAtOK bool
}

// InspectContainer 实况复核单容器（ID / 名称 / 映射态 / 默认用户 / 启动时间
// ——State.StartedAt 供断开归因区分重启用，D-22）。不存在→ErrNotFound（包装）。
func (g *Gateway) InspectContainer(ctx context.Context, id string) (ContainerDetail, error) {
	cctx, cancel := withTimeout(ctx, SDKTimeout)
	defer cancel()
	insp, err := g.cli.ContainerInspect(cctx, id)
	if err != nil {
		return ContainerDetail{}, sdkError("container inspect", err)
	}
	detail := ContainerDetail{
		ContainerID: insp.ID,
		Name:        strings.TrimPrefix(insp.Name, "/"),
		RunUser:     insp.Config.User,
	}
	if insp.State != nil {
		detail.State = MapState(insp.State.Status)
	}
	if detail.RunUser == "" {
		detail.RunUser = DefaultRunUser
	}
	if insp.State != nil {
		if t, perr := time.Parse(time.RFC3339Nano, insp.State.StartedAt); perr == nil && !t.IsZero() {
			detail.StartedAt, detail.StartedAtOK = t, true
		}
	}
	return detail, nil
}

// ProbeShell 顺序探测 bash → sh（D-19：每次打开重新探测、不缓存）。首个能被
// daemon 创建并启动的候选即所选 shell；全部候选均报「可执行文件不存在」类
// 错误 → ErrNoShell（DK_033）；其他通道失败 → ExecError（DK_034 reason 原文）。
func (g *Gateway) ProbeShell(ctx context.Context, id string) (string, error) {
	for _, shell := range ShellCandidates {
		err := g.probeShellOne(ctx, id, shell)
		if err == nil {
			return shell, nil
		}
		if errors.Is(err, ErrNoShell) {
			continue // 该候选不存在：试下一个
		}
		return "", err // 通道失败（含探测超时）如实上抛 → DK_034
	}
	return "", ErrNoShell
}

// probeShellOne 探测单个候选（编译期字面量 [shell, --version]；可用=exec 能
// 被创建并启动，不看退出码）。
func (g *Gateway) probeShellOne(ctx context.Context, id, shell string) error {
	pctx, cancel := context.WithTimeout(ctx, ProbeTimeoutPerCandidate)
	defer cancel()
	execID, err := g.cli.ContainerExecCreate(pctx, id, container.ExecOptions{
		Cmd:          []string{shell, "--version"},
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		if errdefs.IsNotFound(err) {
			return fmt.Errorf("%w: probe exec create: %v", ErrNotFound, err)
		}
		return &ExecError{Verb: "probe shell", Reason: err.Error()}
	}
	resp, err := g.cli.ContainerExecAttach(pctx, execID.ID, container.ExecStartOptions{})
	if err != nil {
		// exec 启动被拒：可执行文件不存在 → ErrNoShell；其余原文 → DK_034。
		if isExecNotFoundError(err) {
			return ErrNoShell
		}
		return &ExecError{Verb: "probe shell", Reason: err.Error()}
	}
	defer resp.Conn.Close()
	// 排空输出至流结束（探测命令立即退出；10s 截断——超时归一 DK_034）。
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		buf := make([]byte, 4096)
		for {
			if _, rerr := resp.Reader.Read(buf); rerr != nil {
				return
			}
		}
	}()
	select {
	case <-drained:
	case <-pctx.Done():
		return &ExecError{Verb: "probe shell", Reason: "probe timeout after 10s"}
	}
	insp, ierr := g.cli.ContainerExecInspect(pctx, execID.ID)
	if ierr != nil {
		// 启动成功后实况查询失败：从严按通道失败（不误报无 shell → DK_034）。
		return &ExecError{Verb: "probe shell", Reason: ierr.Error()}
	}
	if insp.ExitCode == execNotFoundExitCode {
		// 旧版 daemon 路径：可执行文件不存在时 exec 以退出码 127 终结（OCI
		// runtime exec failed 语义）——判为候选不可用而非通道失败（D-19 判据）。
		return ErrNoShell
	}
	return nil
}

// execNotFoundExitCode 容器内可执行文件不存在时 exec 的退出码（shell 语义）。
const execNotFoundExitCode = 127

// isExecNotFoundError 判定 daemon 报错是否为「可执行文件不存在」类（DK_033 判据）。
func isExecNotFoundError(err error) bool {
	return isExecNotFoundText(err.Error())
}

func isExecNotFoundText(s string) bool {
	return strings.Contains(s, execNotFoundHint)
}

// AttachShell 建立容器内交互通道（exec + TTY + TERM=xterm-256color，以容器
// 默认用户运行；D-19）。返回 ExecHandle（dockerx 原生形态——须经服务层
// ExecPty 适配为终端模块 PtyHandle 后登记会话，§4.4.5）。
func (g *Gateway) AttachShell(ctx context.Context, id, shell string) (ExecHandle, error) {
	cctx, cancel := withTimeout(ctx, SDKTimeout)
	defer cancel()
	execID, err := g.cli.ContainerExecCreate(cctx, id, container.ExecOptions{
		Cmd:          []string{shell},
		Env:          []string{ExecEnvTerm},
		Tty:          true,
		AttachStdin:  true,
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		return nil, sdkError("container exec create", err)
	}
	resp, err := g.cli.ContainerExecAttach(cctx, execID.ID, container.ExecStartOptions{Tty: true})
	if err != nil {
		if isExecNotFoundError(err) {
			return nil, ErrNoShell // 竞态窗口：探测后镜像层变化等，归一同一判据
		}
		return nil, sdkError("container exec attach", err)
	}
	return &execHandle{gw: g, execID: execID.ID, conn: resp.Conn, reader: resp.Reader}, nil
}

// ExecHandle 是容器内交互通道句柄（api-docker-mgmt.md §4.4.5；接口形态便于
// 服务层 ExecPty 适配与测试替身注入）。TTY 开启时流为原始字节（无多路复用
// 头）；通道结束（命令行退出 / 容器被停止·重启·删除 / Close 关闭流）→
// Read 返回 io.EOF。
type ExecHandle interface {
	// Read 读取容器内输出（TTY 原始字节）。
	Read(p []byte) (n int, err error)
	// Write 写入键入字节。
	Write(p []byte) error
	// Resize 经 exec resize 同步容器内终端尺寸。
	Resize(cols, rows uint16) error
	// Inspect exec 实况（SDK ContainerExecInspect）：是否仍在运行 / 退出状态
	// ——Kill 复核与 Wait 取状态用。
	Inspect() (running bool, exitCode int, err error)
	// Close 关闭读写流（仅作收尾；终止 exec 会话须经服务层 ExecPty.Kill，
	// 不得以 Close 代替——§4.4.5）。
	Close() error
}

// execHandle 是 ExecHandle 的 SDK 实现（hijack 连接直读直写）。
type execHandle struct {
	gw        *Gateway
	execID    string
	conn      net.Conn
	reader    *bufio.Reader
	closeOnce sync.Once
}

// Read 直读 hijack 流（TTY 原始字节）。
func (h *execHandle) Read(p []byte) (int, error) { return h.reader.Read(p) }

// Write 直写 hijack 流（键入字节）。
func (h *execHandle) Write(p []byte) error {
	_, err := h.conn.Write(p)
	return err
}

// Resize 同步容器内终端尺寸（exec resize；exec 已结束时 daemon 拒绝，错误由
// 终端模块忽略——§4.4.5）。
func (h *execHandle) Resize(cols, rows uint16) error {
	cctx, cancel := withTimeout(context.Background(), SDKTimeout)
	defer cancel()
	return h.gw.cli.ContainerExecResize(cctx, h.execID,
		container.ResizeOptions{Width: uint(cols), Height: uint(rows)})
}

// Inspect exec 实况复核（ContainerExecInspect）。错误原样上抛（含 NotFound
// 语义原文），由服务层按 Wait/Kill 语义表归因。
func (h *execHandle) Inspect() (bool, int, error) {
	cctx, cancel := withTimeout(context.Background(), SDKTimeout)
	defer cancel()
	insp, err := h.gw.cli.ContainerExecInspect(cctx, h.execID)
	if err != nil {
		return false, 0, err
	}
	return insp.Running, insp.ExitCode, nil
}

// Close 关闭读写流（幂等）：先半关闭写侧（shell stdin 得到 EOF，配合 daemon
// 收回 exec 会话），再整连关闭。仅作收尾——终止语义在服务层 ExecPty.Kill。
func (h *execHandle) Close() error {
	var err error
	h.closeOnce.Do(func() {
		if cw, ok := h.conn.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
		err = h.conn.Close()
	})
	return err
}
