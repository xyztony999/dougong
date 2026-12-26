package servicemgmt

import (
	"context"

	"github.com/dougong/dougong/backend/internal/adapter/journalx"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/service/audit"
)

// Gateway 是 systemd dbus 网关契约（api §4.1.5 SysdGateway；接口定义在消费方，
// 实现为 internal/adapter/sysd.Gateway，main 装配注入——backend-01 §1）。
// 全部方法 ctx 首参（backend-rules §1.1）；错误以包级哨兵表达（A-S8 归一）。
// 测试以 fake 实现注入（systemd 交互不出本模块单测边界）。
type Gateway interface {
	// ListUnits system 级全量清单投影（I-01/I-03）。
	ListUnits(ctx context.Context) ([]sysd.UnitSnapshot, error)
	// GetUnit 单 unit 属性（含 description/loadState）。
	GetUnit(ctx context.Context, name string) (sysd.UnitDetail, error)
	// StartUnit/StopUnit/RestartUnit 提交 + 等待 Job 终态（≤ActionWaitLimit，I-05）。
	StartUnit(ctx context.Context, name string) (sysd.JobResult, error)
	StopUnit(ctx context.Context, name string) (sysd.JobResult, error)
	RestartUnit(ctx context.Context, name string) (sysd.JobResult, error)
	// EnableUnit/DisableUnit 轻量同步（无 Job 等待）。
	EnableUnit(ctx context.Context, name string) error
	DisableUnit(ctx context.Context, name string) error
}

// AuditRecorder 是审计写入契约（account-auth OHS：AuditService.Record，R-03；
// D-06 降级语义见 auditAction）。实现为 internal/service/audit.Service。
type AuditRecorder interface {
	Record(ctx context.Context, e audit.Entry) error
}

// JournalGateway 是系统日志只读网关契约（api §4.1.5 v1.1；接口定义在消费方，
// 实现为 internal/adapter/journalx.Gateway，main 装配注入——backend-01 §1）。
// unit/cursor 由调用方（LogReader）校验后才传入；命令为字面量参数数组
// （D-10/R-08）；适配层不缓存、不解析正文、无写路径（I-08）。
type JournalGateway interface {
	// Read 读取 unit 日志条目（时间升序；afterCursor 空=尾部读取〔最新 limit
	// 条〕，非空=游标续读〔游标之后的全部新增条目，调用方截尾取最新 limit 条
	// 并判 truncated——D-11；实测 journalctl 的 -n 在 --after-cursor 下取最前
	// N 条、--reverse 忽略游标，故续读不带 -n〕）。哨兵错误：ErrBinNotFound/
	// ErrDenied/ErrCursorInvalid/ErrTimeout/其他非 0 退出。
	Read(ctx context.Context, unit, afterCursor string, limit int) ([]journalx.Entry, error)
}
