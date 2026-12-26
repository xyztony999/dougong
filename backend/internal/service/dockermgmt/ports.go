// Package dockermgmt 是容器管理应用服务（api-docker-mgmt.md §4）：DaemonProbeService
// 结论组装（D-01 即时探测）、ContainerProjector（投影+筛选排序+Compose 归属+
// 权威动作面，D-02）、ContainerActionService（矩阵守卫→SDK 执行→审计，D-04/
// I-04）、LogStreamService（尾部读取与 WS 跟随订阅，D-03）、StatsService（单次
// 快照，D-07）、PullService（同步拉取，D-05）、ResourceDeleteService（删除编排
// + daemon 拒绝归一，D-08/I-05）、ComposeProjector/ComposeRunner 编排（label
// 聚合 + locatable + CLI 参数数组，D-06）。零持久化（D-10：无表无 SQL，投影
// 恒为当次 daemon 实况快照，I-01/I-02 无缓存层）。
package dockermgmt

import (
	"context"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/service/audit"
)

// DockerGateway 是 daemon SDK 通道契约（api §4.1.5/§4.2.5；接口定义在
// 消费方，实现为 internal/adapter/dockerx.Gateway，main 装配注入——
// backend-01 §1）。全部方法 ctx 首参；错误以哨兵（ErrNotFound/ErrInUse/
// ErrPredefinedNetwork）与 ExecError（原文透传）表达，服务层按调用面归一
// DK_ 错误码（D-08）；测试以 fake 实现注入（daemon 交互不出本模块单测边界）。
type DockerGateway interface {
	// ProbeDaemon 即时探测接管结论（D-01：state/version/detail；只读）。
	ProbeDaemon(ctx context.Context) dockerx.DaemonInfo
	// ListContainers 容器实况全量投影（I-01/I-02；含 compose label）。
	ListContainers(ctx context.Context) ([]dockerx.ContainerFact, error)
	// ContainerState 单容器终态复核（A-D18：动作后即读实况）。
	ContainerState(ctx context.Context, id string) (string, error)
	// ContainerExists 存在性实况复核（DK_003 判定；WS 握手拒绝通道）。
	ContainerExists(ctx context.Context, id string) (bool, error)
	// GetContainerLogs 尾部日志（D-03 REST 通道）。
	GetContainerLogs(ctx context.Context, id string, tail int) ([]string, error)
	// FollowContainerLogs 跟随订阅（D-03 WS 通道：回放 tail+跟随单流）。
	FollowContainerLogs(ctx context.Context, id string, tail int) (*dockerx.LogStream, error)
	// GetContainerStats 单次资源占用快照（D-07）。
	GetContainerStats(ctx context.Context, id string) (dockerx.StatsFact, error)
	// ContainerAction 生命周期动作（start/stop/restart/pause/unpause；矩阵校验在服务层 D-04）。
	ContainerAction(ctx context.Context, id, action string) error
	// DeleteContainer 删除容器（无 force，I-04/I-05）。
	DeleteContainer(ctx context.Context, id string) error
	// ListImages 镜像投影（A-D6 每 RepoTag 一条）。
	ListImages(ctx context.Context) ([]dockerx.ImageFact, error)
	// PullImage 同步拉取（D-05：≤600s 阻塞终态）。
	PullImage(ctx context.Context, ref string) (dockerx.ImageFact, error)
	// DeleteImage 删除镜像（被引用由 daemon 拒绝，I-05）。
	DeleteImage(ctx context.Context, id string) error
	// ListVolumes 卷投影（sizeBytes 经 /system/df，A-D5）。
	ListVolumes(ctx context.Context) ([]dockerx.VolumeFact, error)
	// DeleteVolume 删除卷（被挂载由 daemon 拒绝，I-05）。
	DeleteVolume(ctx context.Context, name string) error
	// ListNetworks 网络投影（预定义如实呈现，D-08）。
	ListNetworks(ctx context.Context) ([]dockerx.NetworkFact, error)
	// DeleteNetwork 删除网络（预定义/被接入由 daemon 拒绝，I-05）。
	DeleteNetwork(ctx context.Context, id string) error
	// ImageExists 本地镜像存在性（v1.1 D-09 容器创建缺失自动拉取判定）。
	ImageExists(ctx context.Context, ref string) bool
	// CreateContainer 创建并启动容器（v1.1 D-09 docker run 语义）。
	CreateContainer(ctx context.Context, spec dockerx.CreateContainerSpec) (string, error)
	// CreateVolume 创建命名卷（v1.1 D-10）。
	CreateVolume(ctx context.Context, name, driver string) error
	// CreateNetwork 创建自定义网络（v1.1 D-10；subnet/gateway 可选）。
	CreateNetwork(ctx context.Context, name, driver, subnet, gateway string) error
}

// TerminalExecGateway 是容器内执行通道契约（v1.3 C7，api §4.4.5 dockerx 扩展；
// 实现为 internal/adapter/dockerx.Gateway 同实例，main 装配注入）。exec 命令
// 一律编译期字面量参数数组（R-08——候选 shell 与固定探测命令，无任意命令执行
// 面，I-11）；测试以 fake 实现注入。
type TerminalExecGateway interface {
	// InspectContainer 实况复核（存在性 / 运行态 / 默认用户 / 启动时间——
	// D-22 断开归因比对输入）。
	InspectContainer(ctx context.Context, id string) (dockerx.ContainerDetail, error)
	// ProbeShell shell 探测（bash → sh 固定顺序；均不可用 dockerx.ErrNoShell
	// → DK_033；通道失败 dockerx.ExecError → DK_034 reason 透传）。
	ProbeShell(ctx context.Context, id string) (shell string, err error)
	// AttachShell 建立交互通道（exec + TTY + TERM=xterm-256color；返回 dockerx
	// 原生 ExecHandle——须经 ExecPty 适配后才交给 TerminalSessionHost）。
	AttachShell(ctx context.Context, id, shell string) (dockerx.ExecHandle, error)
}

// ComposeRunner 是 Compose CLI 通道契约（api §4.3.5；实现为
// internal/adapter/dockerx.ComposeRunner——docker compose 参数数组 R-08、
// per-project 串行互斥 I-08、≤300s）。
type ComposeRunner interface {
	// ListProjectFacts label 聚合 + locatable 判定（R-13/D-06）。
	ListProjectFacts(ctx context.Context) ([]dockerx.ComposeProjectFact, error)
	// Run 执行动词（up/down/restart；同项目进行中 ErrBusy→DK_018）。
	Run(ctx context.Context, project dockerx.ComposeProjectFact, verb string) error
	// Logs 项目聚合尾部日志（D-03）。
	Logs(ctx context.Context, project dockerx.ComposeProjectFact, tail int) ([]string, error)
	// FollowLogs 项目聚合跟随订阅（D-03 WS 通道）。
	FollowLogs(ctx context.Context, project dockerx.ComposeProjectFact, tail int) (*dockerx.LogStream, error)
}

// AuditRecorder 是审计写入契约（account-auth OHS：AuditService.Record，R-03；
// D-09 降级语义：重试一次仍失败记面板运行日志，不影响操作结果返回）。
type AuditRecorder interface {
	Record(ctx context.Context, e audit.Entry) error
}
