package monitoring

import (
	"context"
	"log/slog"
	"math"
	"os"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/shirou/gopsutil/v4/process"
)

const (
	signalTerm = "term"
	signalKill = "kill"

	auditActionSignal     = "process_signal"
	auditActionRuleCreate = "alert_rule_create"
	auditActionRuleUpdate = "alert_rule_update"
	auditActionRuleDelete = "alert_rule_delete"
	auditObjectProcess    = "process"
	auditObjectRule       = "alert_rule"
)

// ProcessSignaler 向指定 pid 发信号。生产实现走 gopsutil；测试注入假进程。
type ProcessSignaler interface {
	Signal(ctx context.Context, pid int32, kind string) error
}

// AuditRecorder 审计写入（account-auth AuditService.Record）。
type AuditRecorder interface {
	Record(ctx context.Context, e audit.Entry) error
}

// gopsutilSignaler 用 gopsutil/process 发信号。
// term → Terminate（Linux 上是 SIGTERM）；kill → Kill（Linux 上是 SIGKILL）。
type gopsutilSignaler struct{}

func (gopsutilSignaler) Signal(ctx context.Context, pid int32, kind string) error {
	p, err := process.NewProcessWithContext(ctx, pid)
	if err != nil {
		return err
	}
	switch kind {
	case signalTerm:
		return p.TerminateWithContext(ctx)
	case signalKill:
		return p.KillWithContext(ctx)
	default:
		return errcode.ErrValidation
	}
}

// 编译期：生产发信号器满足契约。
var _ ProcessSignaler = gopsutilSignaler{}

// SetProcessSignaler 替换发信号实现（测试注入假进程，避免真杀进程）。
func (s *Service) SetProcessSignaler(p ProcessSignaler) {
	if p != nil {
		s.signals = p
	}
}

// SignalBody 是 POST /monitoring/process/signal 的请求体。
type SignalBody struct {
	PID    *int64 `json:"pid"`
	Signal string `json:"signal"`
}

// SignalData 是发信号成功的 data。
type SignalData struct {
	PID    int32  `json:"pid"`
	Signal string `json:"signal"`
}

// SignalProcess 向进程发 term 或 kill。拒绝 pid<=1 和面板自己的 pid。
// 成功与拒绝都写审计。调用方须已限制为管理员。
func (s *Service) SignalProcess(ctx context.Context, actor *authsvc.Identity, body SignalBody) (*SignalData, error) {
	pid, sig, verr := validateSignal(body)
	if verr != nil {
		return nil, verr
	}
	detail := map[string]any{"pid": pid, "signal": sig}
	if pid <= 1 || pid == int32(os.Getpid()) {
		detail["reason"] = "rejected"
		s.writeAudit(ctx, actor, auditActionSignal, auditObjectProcess, itoa(int64(pid)), audit.ResultFailure, detail)
		return nil, errcode.ErrMonitoringSignalRejected
	}
	if s.signals == nil {
		return nil, errcode.ErrInternal
	}
	if err := s.signals.Signal(ctx, pid, sig); err != nil {
		detail["reason"] = clip(err.Error(), 200)
		s.writeAudit(ctx, actor, auditActionSignal, auditObjectProcess, itoa(int64(pid)), audit.ResultFailure, detail)
		slog.WarnContext(ctx, "monitoring: process signal failed", "pid", pid, "signal", sig, "err", err)
		return nil, errcode.ErrMonitoringSignalFailed
	}
	s.writeAudit(ctx, actor, auditActionSignal, auditObjectProcess, itoa(int64(pid)), audit.ResultSuccess, detail)
	return &SignalData{PID: pid, Signal: sig}, nil
}

func validateSignal(body SignalBody) (int32, string, error) {
	var fields []errcode.FieldError
	var pid int32
	if body.PID == nil {
		fields = append(fields, errcode.Field("pid", "请填写 PID", "PID is required"))
	} else if *body.PID > math.MaxInt32 || *body.PID < math.MinInt32 {
		fields = append(fields, errcode.Field("pid", "PID 超出范围", "PID is out of range"))
	} else {
		pid = int32(*body.PID)
	}
	sig := body.Signal
	if sig != signalTerm && sig != signalKill {
		fields = append(fields, errcode.Field("signal", "信号只能是 term 或 kill",
			"Signal must be term or kill"))
	}
	if len(fields) > 0 {
		return 0, "", errcode.ErrValidation.WithFields(fields...)
	}
	return pid, sig, nil
}

func (s *Service) writeAudit(ctx context.Context, actor *authsvc.Identity, action, objectType, objectID, result string, detail any) {
	if s.audit == nil {
		slog.WarnContext(ctx, "monitoring: audit recorder missing", "action", action, "objectId", objectID)
		return
	}
	entry := audit.Entry{
		Category:   audit.CategoryChange,
		Action:     action,
		ObjectType: objectType,
		ObjectID:   objectID,
		Detail:     detail,
		Result:     result,
		Source:     audit.SourceWeb,
	}
	if actor != nil && actor.Username != "" {
		uid := actor.UserID
		entry.ActorID = &uid
		entry.ActorName = actor.Username
	} else {
		entry.ActorName = "unknown"
	}
	if err := s.audit.Record(ctx, entry); err != nil {
		if err2 := s.audit.Record(ctx, entry); err2 != nil {
			slog.WarnContext(ctx, "monitoring: audit record failed", "action", action, "err", err2)
		}
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func clip(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	r := []rune(s)
	return string(r[:maxRunes])
}
