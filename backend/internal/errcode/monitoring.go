package errcode

// monitoring 模块错误码（api-monitoring.md §3.4，MON_001~004；MON_ 前缀为本
// 模块新增，认证类复用 AUTH 码族）。symbol 即契约 code 列原值，经响应包络
// code 字段上线符号串。
var (
	// ErrMonitoringInvalidWindow MON_001 window 不在 metric_window 取值内（last_1h|last_24h）。
	ErrMonitoringInvalidWindow = New("MON_001", "window 取值非法（metric_window：last_1h|last_24h）", "Invalid window value (metric_window: last_1h|last_24h)")
	// ErrMonitoringInvalidDimension MON_002 dimension 不在 metric_dimension 取值内（cpu|memory|disk|network|load）。
	ErrMonitoringInvalidDimension = New("MON_002", "dimension 取值非法（metric_dimension：cpu|memory|disk|network|load）", "Invalid dimension value (metric_dimension: cpu|memory|disk|network|load)")
	// ErrMonitoringInvalidScope MON_003 scope 非法，或 dimension≠cpu 时携带 scope（D-04）。
	ErrMonitoringInvalidScope = New("MON_003", "scope 取值非法，或仅 dimension=cpu 时允许携带", "Invalid scope value, or scope is only allowed when dimension=cpu")
	// ErrMonitoringNoData MON_004 启动后尚无成功采样（快照/TOP/趋势均可能；code=0 空序列优先，见 D-07）。
	ErrMonitoringNoData = New("MON_004", "监控数据尚未就绪（启动后首轮采样未完成）", "Monitoring data is not ready yet (first sampling round after startup not complete)")
	// ErrMonitoringRuleNotFound MON_005 告警规则 id 不存在（更新/删除）。
	ErrMonitoringRuleNotFound = New("MON_005", "告警规则不存在", "Alert rule not found")
	// ErrMonitoringSignalRejected MON_006 拒绝向该进程发信号（pid<=1 或面板自身）。
	ErrMonitoringSignalRejected = New("MON_006", "不能向这个进程发信号（PID 过小，或是面板自己）", "Cannot send a signal to this process (PID too small, or it is the panel itself)")
	// ErrMonitoringSignalFailed MON_007 gopsutil 发信号失败（进程已退出或系统拒绝）。
	ErrMonitoringSignalFailed = New("MON_007", "结束进程失败，进程可能已经退出或系统拒绝", "Failed to terminate process; it may have already exited or the system refused")
	// ErrMonitoringRuleLimit MON_008 告警规则条数达到上限。
	ErrMonitoringRuleLimit = New("MON_008", "告警规则已达上限（20 条）", "Alert rule limit reached (20 rules)")
)
