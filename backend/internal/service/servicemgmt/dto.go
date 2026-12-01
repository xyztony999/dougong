package servicemgmt

import "time"

// DTO（camelCase JSON；时间 RFC3339 UTC——api §3.1 公共约定）。结构与
// api-service-mgmt.md §4.1.4 接口详情逐字段对齐，禁止自行增删；nil 指针
// 序列化为 null（description/loadState 可空属性）。

// UnitListItem 是 list 单条（不含 description——单点 detail 承载，载荷考虑）。
// CanViewLogs 为服务端按会话角色计算的权威字段（v1.2 D-12⑥：admin 恒 true，
// readonly=未命中 APP_UNIT_PREFIX；前端据此渲染「日志」页签）。
type UnitListItem struct {
	Name               string `json:"name"`
	UnitType           string `json:"unitType"`
	ActiveState        string `json:"activeState"`
	SubState           string `json:"subState"`
	EnabledState       string `json:"enabledState"`
	CanOperate         bool   `json:"canOperate"`
	CanToggleAutostart bool   `json:"canToggleAutostart"`
	CanViewLogs        bool   `json:"canViewLogs"`
}

// ListData 是 GET /services/unit/list 的 data（全量不分页，D-02；total=过滤后
// 条数；generatedAt=投影生成时刻）。
type ListData struct {
	Items       []UnitListItem `json:"items"`
	Total       int            `json:"total"`
	GeneratedAt string         `json:"generatedAt"`
}

// DetailData 是 GET /services/unit/detail 的 data（description/loadState 为
// 可空属性，缺失为 null；canViewLogs v1.2 新增，口径同 list）。
type DetailData struct {
	Name               string  `json:"name"`
	UnitType           string  `json:"unitType"`
	ActiveState        string  `json:"activeState"`
	SubState           string  `json:"subState"`
	EnabledState       string  `json:"enabledState"`
	CanOperate         bool    `json:"canOperate"`
	CanToggleAutostart bool    `json:"canToggleAutostart"`
	CanViewLogs        bool    `json:"canViewLogs"`
	Description        *string `json:"description"`
	LoadState          *string `json:"loadState"`
}

// ActionData 是 start/stop/restart 成功 data（操作后投影快照，免二次查询）。
type ActionData struct {
	Name         string `json:"name"`
	ActiveState  string `json:"activeState"`
	SubState     string `json:"subState"`
	EnabledState string `json:"enabledState"`
}

// ActionFailureData 是 SVC_007 data（失败原因 + 实际终态；调用期拒绝无终态
// 时 activeState=null）。
type ActionFailureData struct {
	Name        string  `json:"name"`
	Reason      string  `json:"reason"`
	ActiveState *string `json:"activeState"`
}

// TimeoutData 是 SVC_006 data（任务仍在执行，终态经列表刷新确认）。
type TimeoutData struct {
	Name string `json:"name"`
	Note string `json:"note"`
}

// AutostartData 是 enable/disable 成功 data（enabledState=刷新值）。
type AutostartData struct {
	Name         string `json:"name"`
	EnabledState string `json:"enabledState"`
}

// LogEntry 是服务日志条目（api 4.1.4 v1.1：ts=条目实时时间 RFC3339 UTC，
// message=正文纯文本〔前端按文本渲染不得当 HTML〕，cursor=系统日志游标——
// 不展示，仅供续取回传；前端行渲染 key 用 cursor，4.1.4 实现约定⑤）。
type LogEntry struct {
	TS      string `json:"ts"`
	Message string `json:"message"`
	Cursor  string `json:"cursor"`
}

// LogsData 是 GET /services/unit/logs 的 data（v1.1 D-11）：nextCursor=最后
// 一条的游标（无条目时有入参游标原样回传、否则 null）；truncated=续读时新增
// 条目超过 lines（只返回了最新部分）。
type LogsData struct {
	Name        string     `json:"name"`
	Lines       int        `json:"lines"`
	Entries     []LogEntry `json:"entries"`
	NextCursor  *string    `json:"nextCursor"`
	Truncated   bool       `json:"truncated"`
	GeneratedAt string     `json:"generatedAt"`
}

// LogGuardData 是单元级守卫拒绝（AUTH_008）的 data（v1.2 D-12③：机器可读
// 原因，前端正常界面不消费——与全局只读越界〔中间件路径不带 data〕的包络
// 差异见 api §3.4）。
type LogGuardData struct {
	Reason string `json:"reason"`
}

// LogUnavailableData 是 SVC_009 的 data（v1.1：reason=五类固定文案之一，
// api 4.1.4 实现约定①；诊断细节只进服务端结构化日志）。
type LogUnavailableData struct {
	Reason string `json:"reason"`
}

// formatTS 输出 ISO-8601 UTC（RFC3339 秒级精度，api §3.1 时间格式）。
func formatTS(t time.Time) string { return t.UTC().Format(time.RFC3339) }
