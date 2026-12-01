package appmgmt

import "time"

// 审计细粒度动作码与对象类型（api-app-mgmt.md §3.4 业务常量，非枚举池条目；
// category 均为 change；detail 不含环境变量值与启动参数值 ⚠️A9）。
const (
	AuditActionTaskStarted      = "app_task_started"
	AuditActionTaskFinished     = "app_task_finished"
	AuditActionServiceStarted   = "app_service_started"
	AuditActionServiceStopped   = "app_service_stopped"
	AuditActionServiceRestarted = "app_service_restarted"
	AuditActionServiceEnabled   = "app_service_enabled"
	AuditActionServiceDisabled  = "app_service_disabled"
	AuditActionParamsUpdated    = "app_params_updated"
	AuditActionSiteLinked       = "app_site_linked"
	AuditActionHealthUpdated    = "app_health_updated" // v1.3 C6：detail={enabled, intervalSeconds, expectedStatus}，不含地址

	ObjTypeTask = "app_task"
	ObjTypeApp  = "app"
)

// 健康检查业务常量（api §3.4 v1.3，C6/D-19~D-21；编译期钉死）。
const (
	// HealthCheckTick 后台探测循环基础节拍（=最小检查间隔，D-20）。
	HealthCheckTick = 10 * time.Second
	// HealthIntervalDefault / Min / Max 检查间隔缺省与取值域（D-19）。
	HealthIntervalDefault = 30
	HealthIntervalMin     = 10
	HealthIntervalMax     = 3600
	// HealthExpectedStatusDefault 期望状态码缺省（取值域 100~599）。
	HealthExpectedStatusDefault = 200
	HealthStatusMin             = 100
	HealthStatusMax             = 599
	// HealthCheckTimeout 单次探测超时（D-20；超时 → unhealthy，reason=连接超时）。
	HealthCheckTimeout = 5 * time.Second
	// HealthProbeConcurrency 同时在途的探测数上限（D-20；超出排到下一拍）。
	HealthProbeConcurrency = 8
	// HealthURLMaxLen 健康地址长度上限（D-21）。
	HealthURLMaxLen = 512
	// HealthStatuses 健康结论三态（app_health_status 枚举；结论为内存数据不落库）。
	HealthStatusHealthy   = "healthy"
	HealthStatusUnhealthy = "unhealthy"
	HealthStatusUnknown   = "unknown"
)

// 创建计划承载（D-05：create 参数经任务输出首行 plan:{json} 传递——worker 与
// 发起解耦；重启后 pending 不续跑〔I-08 保守〕，参数不丢台账语义）。
const planPrefix = "plan:"
