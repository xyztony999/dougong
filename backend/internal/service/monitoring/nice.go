package monitoring

import (
	"context"
	"math"
	"os"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// nice.go 是进程优先级调整（api-monitoring.md v1.5 D-14）：只调 nice 值
// （-20~19，值越小越优先），经 setpriority(PRIO_PROCESS) 系统调用（R-08：系统
// 调用直连，不经 shell）；拒绝 pid ≤ 1 与面板自身（MON_012）；系统拒绝或进程已
// 退出如实返回 MON_013；成功与失败均记审计 process_priority_changed。

const (
	auditActionPriority = "process_priority_changed"
	minNice             = -20
	maxNice             = 19
)

// ProcessPrioritySetter 设置进程 nice 值。生产实现走系统调用（osPrioritySetter）；
// 测试注入假实现。
type ProcessPrioritySetter interface {
	SetPriority(pid int32, nice int) error
}

// SetPrioritySetter 替换优先级设置实现（测试注入，避免真改本机进程 nice）。
func (s *Service) SetPrioritySetter(p ProcessPrioritySetter) {
	if p != nil {
		s.priority = p
	}
}

// PriorityBody 是 POST /monitoring/process/priority 的请求体。
type PriorityBody struct {
	PID  *float64 `json:"pid"`
	Nice *float64 `json:"nice"`
}

// PriorityData 是调整成功的 data（v1.5 Gate 1 订正 I-01 additive：niceBefore=调整
// 前 nice 值，取自最新一轮 TOP 清单、取不到为 null）。
type PriorityData struct {
	PID        int32  `json:"pid"`
	Nice       int    `json:"nice"`
	NiceBefore *int32 `json:"niceBefore"`
}

// SetProcessPriority 调整进程 nice 值（D-14，admin）。
func (s *Service) SetProcessPriority(ctx context.Context, actor *authsvc.Identity, body PriorityBody) (*PriorityData, error) {
	pid, nice, verr := validatePriority(body)
	if verr != nil {
		return nil, verr
	}
	name, niceBefore := s.topProcessSnapshot(pid)
	detail := func(niceAfter int, reason string) map[string]any {
		d := map[string]any{"pid": pid, "name": name, "niceBefore": niceBefore, "niceAfter": niceAfter}
		if reason != "" {
			d["reason"] = reason
		}
		return d
	}
	// 拒绝对象：pid ≤ 1 或面板自身（MON_012 data.reason ∈ {pid_too_small, panel_self}）。
	if pid <= 1 || pid == panelPID {
		reason := "panel_self"
		if pid <= 1 {
			reason = "pid_too_small"
		}
		s.writeAudit(ctx, actor, auditActionPriority, auditObjectProcess, itoa(int64(pid)), audit.ResultFailure, detail(nice, reason))
		return nil, errcode.ErrProcessPriorityRejected.WithData(map[string]any{"reason": reason})
	}
	if s.priority == nil {
		return nil, errcode.ErrInternal
	}
	if err := s.priority.SetPriority(pid, nice); err != nil {
		reason := clip(err.Error(), 200)
		s.writeAudit(ctx, actor, auditActionPriority, auditObjectProcess, itoa(int64(pid)), audit.ResultFailure, detail(nice, reason))
		return nil, errcode.ErrProcessPriorityFailed.WithData(map[string]any{"reason": reason})
	}
	s.writeAudit(ctx, actor, auditActionPriority, auditObjectProcess, itoa(int64(pid)), audit.ResultSuccess, detail(nice, ""))
	return &PriorityData{PID: pid, Nice: nice, NiceBefore: niceBefore}, nil
}

// validatePriority 校验 pid 必填与 nice ∈ [-20, 19] 整数（AUTH_012 逐字段）。
func validatePriority(body PriorityBody) (int32, int, error) {
	var fields []errcode.FieldError
	var pid int32
	if body.PID == nil {
		fields = append(fields, errcode.Field("pid", "请填写 PID", "PID is required"))
	} else if math.IsNaN(*body.PID) || math.IsInf(*body.PID, 0) || *body.PID != math.Trunc(*body.PID) ||
		*body.PID < math.MinInt32 || *body.PID > math.MaxInt32 {
		fields = append(fields, errcode.Field("pid", "PID 须为整数", "PID must be an integer"))
	} else {
		pid = int32(*body.PID)
	}
	nice := 0
	if body.Nice == nil {
		fields = append(fields, errcode.Field("nice", "请填写 nice 值", "nice value is required"))
	} else {
		d := *body.Nice
		if math.IsNaN(d) || math.IsInf(d, 0) || d != math.Trunc(d) || d < minNice || d > maxNice {
			fields = append(fields, errcode.Field("nice", "nice 须为 -20 到 19 的整数",
				"nice must be an integer between -20 and 19"))
		} else {
			nice = int(d)
		}
	}
	if len(fields) > 0 {
		return 0, 0, errcode.ErrValidation.WithFields(fields...)
	}
	return pid, nice, nil
}

// topProcessSnapshot 从最新一轮 TOP 清单取进程名与 nice 值（取不到为 nil）。
func (s *Service) topProcessSnapshot(pid int32) (*string, *int32) {
	smp, ok := s.buf.Latest()
	if !ok {
		return nil, nil
	}
	for _, proc := range smp.Processes {
		if proc.PID == pid {
			var name *string
			if proc.Name != "" {
				n := proc.Name
				name = &n
			}
			var before *int32
			if proc.Nice != nil {
				v := *proc.Nice
				before = &v
			}
			return name, before
		}
	}
	return nil, nil
}

// hostnameOf 本机主机名（通知正文用；读取失败为 "unknown"）。
func hostnameOf() string {
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "unknown"
}
