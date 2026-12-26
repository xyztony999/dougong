package envmgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// 业务常量（api-env-mgmt.md §3.4）。
const (
	// TaskOutputTailLines 任务输出尾部采集行数（D-08）。
	TaskOutputTailLines = 200
	// TaskListPageSize 任务列表默认分页。
	TaskListPageSize = 50
)

// 审计动作码与对象类型（api §3.4 业务常量；v1.1 补 env_repo_configured 实现）。
const (
	AuditActionEnvInstallStarted        = "env_install_started"
	AuditActionEnvUpgradeStarted        = "env_upgrade_started"
	AuditActionEnvUninstallStarted      = "env_uninstall_started"
	AuditActionEnvMajorUpgradeStarted   = "env_major_upgrade_started"   // 跨大版本，与普通升级分开
	AuditActionEnvPurgeUninstallStarted = "env_purge_uninstall_started" // 卸载并删除数据和配置
	AuditActionEnvTaskFinished          = "env_task_finished"
	AuditActionEnvRepoConfigured        = "env_repo_configured"
	AuditActionEnvBootstrap             = "env_bootstrap" // v1.2 安装后配置就绪引导（detail 不含密码）
	AuditActionEnvServiceStarted        = "env_service_started"
	AuditActionEnvServiceStopped        = "env_service_stopped"
	AuditActionEnvServiceRestarted      = "env_service_restarted"
	AuditActionEnvServiceEnabled        = "env_service_enabled"
	AuditActionEnvServiceDisabled       = "env_service_disabled"
	// v1.9 包与扩展管理四个审计动作码（api §3.4；发起与终态各一次，批量卸载
	// 不逐包记——任务是审计对象，与 env_task_finished 粒度一致）。
	AuditActionEnvPackageInstallStarted   = "env_package_install_started"
	AuditActionEnvPackageUpgradeStarted   = "env_package_upgrade_started"
	AuditActionEnvPackageUninstallStarted = "env_package_uninstall_started"
	AuditActionEnvPackageTaskFinished     = "env_package_task_finished"
	// v1.11 PHP 版本级任务审计动作码（api §3.4）。
	AuditActionEnvPHPVersionInstallStarted   = "env_php_version_install_started"
	AuditActionEnvPHPVersionUninstallStarted = "env_php_version_uninstall_started"
	ObjectTypeEnvTask                        = "env_install_task"
	ObjectTypeEnvPackageTask                 = "env_package_task"
	ObjectTypeEnv                            = "env"
)

// ---- DTO（api §4.1.4）----

// ChannelDTO 通道状态。
type ChannelDTO struct {
	Family    string `json:"family"`
	Available bool   `json:"available"`
}

// EnvItem 环境全景条目（目录+实况+在途标记；探测不可用字段为 null，D-01）。
// v1.11：php_fpm 条目 +phpVersions / defaultPhpVersion / multiVersionSupported。
type EnvItem struct {
	EnvType        string  `json:"envType"`
	DisplayName    string  `json:"displayName"`
	Description    string  `json:"description"`
	Installed      *bool   `json:"installed"`
	Version        *string `json:"version"`
	ServiceRunning *bool   `json:"serviceRunning"`
	ServiceEnabled *bool   `json:"serviceEnabled"`
	UnitName       string  `json:"unitName"`
	RunningTaskID  *int64  `json:"runningTaskId"`
	// Source 是环境来源维度（v1.14 B.2-1）：external_bt=外部（宝塔装）/
	// standard=标准版（系统包管理器）；未装或探测不可用为 null。
	Source                *string  `json:"source"`
	PHPVersions           []string `json:"phpVersions"`
	DefaultPHPVersion     *string  `json:"defaultPhpVersion"`
	MultiVersionSupported *bool    `json:"multiVersionSupported"`
}

// EnvListData GET /env/env/list 响应。
type EnvListData struct {
	Channel     ChannelDTO `json:"channel"`
	Items       []EnvItem  `json:"items"`
	GeneratedAt string     `json:"generatedAt"`
}

// TaskCreatedData install/uninstall 响应。
type TaskCreatedData struct {
	TaskID int64  `json:"taskId"`
	Action string `json:"action"`
}

// TaskItem 任务清单项。
type TaskItem struct {
	ID          int64   `json:"id"`
	EnvType     string  `json:"envType"`
	Action      string  `json:"action"`
	Status      string  `json:"status"`
	RequestedBy string  `json:"requestedBy"`
	CreatedAt   string  `json:"createdAt"`
	StartedAt   *string `json:"startedAt"`
	FinishedAt  *string `json:"finishedAt"`
	Error       *string `json:"error"`
	// 引导结果（v1.2 安装后配置就绪，D-18）：null=无引导步骤；与 status 独立。
	BootstrapStatus *string `json:"bootstrapStatus"`
	BootstrapNote   *string `json:"bootstrapNote"`
	// 目标版本（v1.11 PHP 多版本）：环境级任务 null。
	TargetVersion *string `json:"targetVersion"`
}

// TaskListData GET /env/task/list 响应。
type TaskListData struct {
	Items []TaskItem `json:"items"`
	Total int        `json:"total"`
}

// TaskDetailData GET /env/task/detail 响应（+输出尾部）。
type TaskDetailData struct {
	TaskItem
	OutputTail string `json:"outputTail"`
}

// ServiceOpData service/{start,...} 响应。
type ServiceOpData struct {
	EnvType string `json:"envType"`
	Unit    string `json:"unit"`
}

// ---- 任务与服务操作编排 ----

// TaskList 任务台账（筛选+分页，created_at 倒序）。
func (s *Service) TaskList(ctx context.Context, envType, status string, page, pageSize int) (*TaskListData, error) {
	if envType != "" && CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	known := map[string]bool{storeenv.TaskPending: true, storeenv.TaskRunning: true,
		storeenv.TaskSucceeded: true, storeenv.TaskFailed: true}
	if status != "" && !known[status] {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"status", "status 筛选值非法（env_task_status 取值域）",
			"Invalid status filter (not an env_task_status value)"))
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = TaskListPageSize
	}
	rows, total, err := s.store.Task().List(ctx, envType, status, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, fmt.Errorf("envmgmt: task list: %w", err)
	}
	items := make([]TaskItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, taskItemOf(r))
	}
	return &TaskListData{Items: items, Total: total}, nil
}

// TaskDetail 单任务详情（输出尾部排障）。
func (s *Service) TaskDetail(ctx context.Context, taskID int64) (*TaskDetailData, error) {
	r, err := s.store.Task().GetByID(ctx, taskID)
	if err != nil {
		return nil, errcode.ErrEnvTaskNotFound
	}
	return &TaskDetailData{TaskItem: taskItemOf(r), OutputTail: r.OutputTail}, nil
}

func taskItemOf(r storeenv.Task) TaskItem {
	return TaskItem{
		ID: r.ID, EnvType: r.EnvType, Action: r.Action, Status: r.Status,
		RequestedBy: r.RequestedBy, CreatedAt: formatTS(r.CreatedAt),
		StartedAt: timePtrStr(r.StartedAt), FinishedAt: timePtrStr(r.FinishedAt),
		Error: r.Error, BootstrapStatus: r.BootstrapStatus, BootstrapNote: r.BootstrapNote,
		TargetVersion: r.TargetVersion,
	}
}

// ServiceOp service/{start,stop,restart,enable,disable}（D-09：目录单元限定、
// 已装前置、SysdGateway 复用；结果如实 ENV_006）。单元经 unitFor 解析（php-fpm
// apt 版本化单元 D-02；规范全名 ⚠️A8/D-13——EnableUnitFiles 无后缀补全）。
// v1.8（W-05）：start/stop/restart 必须检查 JobResult——网关对 Job 非 done 终态
// 返回 Succeeded=false 且 err 为 nil，只看 err 会把 systemd 侧失败当成功
// （Succeeded=false → ENV_006，data.reason 取 Reason；ErrJobTimeout 超时同码）。
func (s *Service) ServiceOp(ctx context.Context, actor *authsvc.Identity, envType, op string, phpVersion ...string) (*ServiceOpData, error) {
	entry := CatalogByType(envType)
	if entry == nil {
		return nil, errcodeInvalidEnvType()
	}
	// ⚠️A17 运行时型无服务单元（v1.3 Node，FR-08③）：不在服务操作对象集——
	// 如实拒绝（ENV_006 data.reason），不发起任何 systemd 调用。
	if len(entry.UnitByFamily) == 0 && len(entry.UnitPatternByFamily) == 0 {
		return nil, errcode.ErrEnvUnitOpFailed.WithData(map[string]any{
			"reason": i18n.T(ctx,
				"运行时环境无常驻服务单元，服务操作不适用（"+envType+"）",
				"The runtime environment has no long-running service unit; service operations are not applicable ("+envType+")")})
	}
	reqVersion := ""
	if len(phpVersion) > 0 {
		reqVersion = phpVersion[0]
	}
	var unit string
	if strings.TrimSpace(reqVersion) != "" {
		// v1.11 D-36 ⑤：按版本寻址单元 php{X.Y}-fpm.service。
		u, ec := s.resolveServiceUnit(ctx, envType, reqVersion)
		if ec != nil {
			return nil, ec
		}
		unit = u
	} else {
		_, hasExternal := s.externalEnvFor(ctx, envType)
		ch := s.pack.DetectChannel()
		if ch.Available && !hasExternal {
			if _, _, found, ok := s.installedPkg(ctx, entry, ch.Family); ok && !found {
				return nil, errcodeNotInstalled()
			}
		}
		unit, _, _ = s.unitFor(ctx, entry, ch.Family)
		if unit == "" {
			return nil, errcodeNotInstalled()
		}
	}
	switch op {
	case "start":
		jr, jerr := s.sysd.StartUnit(ctx, unit)
		if err := jobResultErr(ctx, jr, jerr); err != nil {
			return nil, err
		}
	case "stop":
		jr, jerr := s.sysd.StopUnit(ctx, unit)
		if err := jobResultErr(ctx, jr, jerr); err != nil {
			return nil, err
		}
	case "restart":
		jr, jerr := s.sysd.RestartUnit(ctx, unit)
		if err := jobResultErr(ctx, jr, jerr); err != nil {
			return nil, err
		}
	case "enable":
		if err := s.sysd.EnableUnit(ctx, unit); err != nil {
			return nil, errcode.ErrEnvUnitOpFailed.WithData(map[string]any{"reason": err.Error()})
		}
	case "disable":
		if err := s.sysd.DisableUnit(ctx, unit); err != nil {
			return nil, errcode.ErrEnvUnitOpFailed.WithData(map[string]any{"reason": err.Error()})
		}
	default:
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"op", "服务动作非法", "Invalid service action"))
	}
	s.recordAudit(ctx, actor, serviceAuditAction(op), ObjectTypeEnv, envType,
		map[string]any{"envType": envType, "unit": unit})
	return &ServiceOpData{EnvType: envType, Unit: unit}, nil
}

// jobResultErr 归一 systemd Job 结果（v1.8 W-05，D-09）：err 为 nil 但
// Succeeded=false → ENV_006（reason 取 systemd 的 Reason，如 exit-code/timeout）；
// ErrJobTimeout 等待超时 → 同码，reason 固定可读文案；其余 err 原样透传原因。
func jobResultErr(ctx context.Context, jr sysd.JobResult, err error) error {
	if err != nil {
		if errors.Is(err, sysd.ErrJobTimeout) {
			return errcode.ErrEnvUnitOpFailed.WithData(map[string]any{
				"reason": i18n.T(ctx, "服务操作超时（90 秒内未完成）",
					"Service operation timed out (not completed within 90 seconds)")})
		}
		return errcode.ErrEnvUnitOpFailed.WithData(map[string]any{"reason": err.Error()})
	}
	if !jr.Succeeded {
		reason := jr.Reason
		if reason == "" {
			reason = i18n.T(ctx, "systemd 任务未成功完成", "systemd job did not complete successfully")
		}
		return errcode.ErrEnvUnitOpFailed.WithData(map[string]any{"reason": reason})
	}
	return nil
}

func serviceAuditAction(op string) string {
	switch op {
	case "start":
		return AuditActionEnvServiceStarted
	case "stop":
		return AuditActionEnvServiceStopped
	case "restart":
		return AuditActionEnvServiceRestarted
	case "enable":
		return AuditActionEnvServiceEnabled
	}
	return AuditActionEnvServiceDisabled
}

func auditActionFor(action string, _ bool) string {
	switch action {
	case storeenv.ActionUpgrade:
		return AuditActionEnvUpgradeStarted
	case storeenv.ActionUninstall:
		return AuditActionEnvUninstallStarted
	}
	return AuditActionEnvInstallStarted
}

// recordAudit 服务操作审计（D-12 常规口径：失败重试一次后日志兜底，不影响
// 操作结果返回）。
func (s *Service) recordAudit(ctx context.Context, actor *authsvc.Identity,
	action, objectType, objectID string, detail map[string]any) {
	e := auditEntry(actor, action, objectType, objectID, detail)
	if err := s.audit(ctx, e); err != nil {
		if err := s.audit(ctx, e); err != nil {
			slog.WarnContext(ctx, "envmgmt: audit record degraded", "action", action, "err", err)
		}
	}
}

// slog 引用（recordAudit 兜底日志）。

// auditEntry 组装审计条目。
func auditEntry(actor *authsvc.Identity, action, objectType, objectID string, detail map[string]any) audit.Entry {
	e := audit.Entry{
		Category: audit.CategoryChange, Action: action,
		ObjectType: objectType, ObjectID: objectID,
		Detail: detail, Result: audit.ResultSuccess, Source: audit.SourceWeb,
	}
	if actor != nil {
		id := actor.UserID
		e.ActorID = &id
		e.ActorName = actor.Username
	} else {
		e.ActorName = "unknown"
	}
	return e
}

// ---- errcode 便捷构造 ----

func errcodeInvalidEnvType() *errcode.Error { return errcode.ErrEnvInvalidType }
func errcodeChannelUnavailable(ctx context.Context, reason string) *errcode.Error {
	if reason == "包管理器不可用（未检出 apt/dnf/yum）" {
		reason = i18n.T(ctx, reason, "Package manager is unavailable (apt/dnf/yum not detected)")
	}
	return errcode.ErrEnvChannelUnavailable.WithData(map[string]any{"reason": reason})
}

// errcodeTaskInFlightScoped ENV_003（v1.9 语义扩展：data.taskScope 指明在途任务
// 所在台账——env=环境任务 / package=包操作任务，前端提示文案据此区分）。
func errcodeTaskInFlightScoped(taskID int64, scope string) *errcode.Error {
	return errcode.ErrEnvTaskInFlight.WithData(map[string]any{"taskId": taskID, "taskScope": scope})
}
func errcodeNotInstalled() *errcode.Error {
	return errcode.ErrEnvNotInstalled.WithData(map[string]any{"installed": false})
}

func formatTS(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func timePtrStr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	v := formatTS(*t)
	return &v
}
