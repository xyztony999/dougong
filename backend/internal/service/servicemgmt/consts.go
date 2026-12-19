package servicemgmt

import (
	"regexp"
	"time"
)

// ActionWaitLimit 操作终态等待上限（D-01：90s 编译期常量，非配置键——
// api §3.4「无新增配置键」；对齐 systemd 默认 TimeoutStartSec/TimeoutStopSec
// 上限情形）。
const ActionWaitLimit = 90 * time.Second

// TimeoutNote SVC_006 提示文案（api §4.1.4：note=「任务仍在执行，请稍后刷新
// 列表确认终态」）。
const TimeoutNote = "任务仍在执行，请稍后刷新列表确认结果"

// TimeoutNoteEn 是 TimeoutNote 的英文文案（v0.8.0 双语）。
const TimeoutNoteEn = "The task is still running; refresh the list later to confirm the result"

// unitNamePattern 名称形态正则（D-09/SVC_001 校验依据；后缀集=unit_type
// 官方全集，api §3.4 业务常量表）。
const unitNamePattern = `^[A-Za-z0-9@._-]+\.(service|socket|timer|mount|path|target|automount|slice|swap|scope|device)$`

var unitNameRe = regexp.MustCompile(unitNamePattern)

// service_active_state 枚举（引用 01-solution/04-business-enum.md，无新增）。
const (
	ActiveStateActive   = "active"
	ActiveStateInactive = "inactive"
	ActiveStateFailed   = "failed"
)

// service_enabled_state 两态主轴（实际 enabledState 透传可含非两态值，D-05）。
const (
	EnabledStateEnabled  = "enabled"
	EnabledStateDisabled = "disabled"
)

// panel_role（引用 01-solution/04-business-enum.md 定稿值；守卫与 canViewLogs
// 判定用，D-12：角色取自会话身份，不自建会话解析）。
const (
	RoleAdmin    = "admin"
	RoleReadonly = "readonly"
)

// TypeService unit_type 枚举中唯一可操作类型（I-04 动作边界）。
const TypeService = "service"

// 审计业务常量（api §3.4：操作审计细粒度动作码——action 列存此码，
// category=change，object_type=systemd_service，object_id=unit 全名）。
const (
	AuditActionServiceStarted   = "service_started"
	AuditActionServiceStopped   = "service_stopped"
	AuditActionServiceRestarted = "service_restarted"
	AuditActionServiceEnabled   = "service_enabled"
	AuditActionServiceDisabled  = "service_disabled"
	ObjectTypeSystemdService    = "systemd_service"
)

// 服务日志常量（api §3.4 v1.1/v1.2 业务常量；编译期定值、非配置键）。
const (
	// AppUnitPrefix 面板托管应用单元的名称前缀（v1.2 D-12：日志可见范围守卫
	// 判定依据——readonly ∧ 单元全名以此前缀开头 → AUTH_008；canViewLogs 同源
	// 计算）。与 app-mgmt 单元命名常量（appmgmt.UnitPrefix）同值：本模块自持
	// 一份，生产代码不 import app-mgmt（消费终模块不引入跨模块编译依赖），
	// 同值由跨包测试锁定（先例：dbtools v07_test 锁定 site-mgmt 常量）。
	AppUnitPrefix = "dougong-app-"
	// ReasonAppLogAdminOnly AUTH_008 拒绝的机器可读原因（D-12③：data.reason，
	// 前端正常界面不消费，仅供排障与日志）。
	ReasonAppLogAdminOnly = "app_log_admin_only"
	// LogTailDefault 服务日志行数档位缺省值（D-10：lines 省略取 200）。
	LogTailDefault = 200
)

// LogTailOptions 服务日志行数档位（api §3.4 LOG_TAIL_OPTIONS：200/500/1000；
// 非档位值 → AUTH_012 field=lines，沿 app-mgmt D-11 档位先例）。
var LogTailOptions = []int{200, 500, 1000}

// logCursorPattern 续读游标格式校验（api §3.4 LOG_CURSOR_PATTERN：游标为系统
// 日志定义的 s=…;i=…;m=…;t=…;e=… 形态串，面板只校验字符集与长度、不解析；
// 不合 → AUTH_012 field=afterCursor）。
const logCursorPattern = `^[A-Za-z0-9+/=;]{1,512}$`

var logCursorRe = regexp.MustCompile(logCursorPattern)

// SVC_009 data.reason 五类固定文案（api 4.1.4 实现约定①：用户可见、不含内部
// 术语；与 JournalGateway 哨兵错误一一对应；诊断细节只进服务端日志）。
const (
	LogReasonBinMissing     = "系统缺少读取日志的工具，无法查看服务日志"
	LogReasonDenied         = "没有权限读取这个服务的日志"
	LogReasonTimeout        = "读取日志超时，请稍后重试"
	LogReasonCursorInvalid  = "日志读取位置已失效，请重新加载"
	LogReasonUnexpectedFail = "读取日志时出现意外错误"
)

// LogReason*En 是对应中文文案的英文版本（v0.8.0 双语）。
const (
	LogReasonBinMissingEn     = "The system is missing a log reading tool, so service logs cannot be viewed"
	LogReasonDeniedEn         = "You do not have permission to read this service's logs"
	LogReasonTimeoutEn        = "Timed out reading logs; please try again later"
	LogReasonCursorInvalidEn  = "The log cursor has expired; please reload"
	LogReasonUnexpectedFailEn = "An unexpected error occurred while reading logs"
)
