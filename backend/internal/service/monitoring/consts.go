// Package monitoring 是系统监控服务：后台采集链路（3s 采样 → 1min 聚合 →
// 进程内环形缓冲 1440 条 ≈ 24h）+ 查询。指标历史仍不落库（ADR-014）。
// v0.8 起告警规则存库（迁移 030）；告警事件只留在内存环形（最多 200 条）。
package monitoring

import "time"

// 业务常量（api-monitoring.md §3.4：⚠️A12 编译期定值，非配置键、不入库）。
const (
	// SampleInterval 采样周期（3s，采集协程节拍）。
	SampleInterval = 3 * time.Second
	// BufferCapacity 环形缓冲容量（1440 条 1min 粒度 ≈ 24h，满后滚动淘汰）。
	BufferCapacity = 1440
	// TopN TOP 进程条数（按 cpuPercent 降序，I-06；v1.3 起 10→50——概览条数选择
	// 10/25/50 需要服务端返回更多候选，前端默认仍切片展示 10）。
	TopN = 50
	// sysfsNetDevicePrefix 物理网卡主判据入口（v1.1 D-09②：存在
	// /sys/class/net/{name}/device 即物理网卡——回环、网桥、veth、bond、
	// VLAN 子接口、tun/tap/wg 均无此入口，一并排除）。
	sysfsNetDevicePrefix = "/sys/class/net/"
	// loopbackName 回环接口名（回退名称规则固定排除）。
	loopbackName = "lo"
)

// virtualNICPrefixes 回退名称规则的虚拟接口前缀（v1.1 D-09②：主判据一块
// 物理网卡都没有时〔WSL、LXC 等虚拟化环境接口无 device 入口〕，排除名称以
// 这些前缀开头的接口）。编译期定值，非用户可配。
var virtualNICPrefixes = []string{"docker", "veth", "br-", "virbr"}

// Window 是趋势时间窗口枚举（metric_window；v1.5 扩三值：last_7d / last_30d /
// last_custom，D-11/D-12）。
type Window string

// 窗口取值（01-solution/04-business-enum.md 定稿）。
const (
	WindowLast1h     Window = "last_1h"
	WindowLast24h    Window = "last_24h"
	WindowLast7d     Window = "last_7d"
	WindowLast30d    Window = "last_30d"
	WindowLastCustom Window = "last_custom"
)

// Minutes 返回短窗口覆盖的分钟数（= 序列点数上限，api 4.1.4；仅 last_1h /
// last_24h 走缓冲投影，其余窗口按 step 降采样读落库）。
func (w Window) Minutes() int {
	if w == WindowLast24h {
		return BufferCapacity
	}
	return 60
}

// validWindow 校验 window ∈ metric_window（MON_001 映射依据）。
func validWindow(s string) bool {
	switch Window(s) {
	case WindowLast1h, WindowLast24h, WindowLast7d, WindowLast30d, WindowLastCustom:
		return true
	}
	return false
}

// 降采样步长（D-11，编译期常量）：跨度 ≤24h→60s；≤7d→300s；≤30d→1800s；
// ≤90d→21600s；更长→86400s。
const (
	step1m  = 60
	step5m  = 300
	step30m = 1800
	step6h  = 21600
	step1d  = 86400

	// MaxCustomSpanDays 自定义窗口跨度上限（min(保留天数, 365 天)，D-11/4.1.4）。
	MaxCustomSpanDays = 365
	// NotifyLogRetention 发送记录保留期（30 天每日清理，D-16）。
	NotifyLogRetention = 30 * 24 * time.Hour
	// HistoryMaintenanceTick 保留清理调度周期（每日；启动时距上次超过 24h 补跑）。
	HistoryMaintenanceTick = 24 * time.Hour
)

// downsampleStep 由窗口跨度选择降采样步长秒数（D-11）。
func downsampleStep(span time.Duration) int {
	switch {
	case span <= 24*time.Hour:
		return step1m
	case span <= 7*24*time.Hour:
		return step5m
	case span <= 30*24*time.Hour:
		return step30m
	case span <= 90*24*time.Hour:
		return step6h
	default:
		return step1d
	}
}

// windowSpan 预定义窗口的时长（last_custom 由 from/to 决定，返回 0）。
func windowSpan(w Window) time.Duration {
	switch w {
	case WindowLast1h:
		return time.Hour
	case WindowLast24h:
		return 24 * time.Hour
	case WindowLast7d:
		return 7 * 24 * time.Hour
	case WindowLast30d:
		return 30 * 24 * time.Hour
	}
	return 0
}

// Dimension 是趋势指标维度枚举（metric_dimension）。
type Dimension string

// 维度取值。
const (
	DimCPU     Dimension = "cpu"
	DimMemory  Dimension = "memory"
	DimDisk    Dimension = "disk"
	DimNetwork Dimension = "network"
	DimLoad    Dimension = "load"
)

// validDimension 校验 dimension ∈ metric_dimension（MON_002 映射依据）。
func validDimension(s string) bool {
	switch Dimension(s) {
	case DimCPU, DimMemory, DimDisk, DimNetwork, DimLoad:
		return true
	}
	return false
}

// Scope 是 cpu 维度统计口径枚举（metric_scope，D-04：仅 dimension=cpu 合法）。
type Scope string

// 口径取值。
const (
	ScopeTotal   Scope = "total"
	ScopePerCore Scope = "per_core"
)

// validScope 校验 scope ∈ metric_scope（MON_003 映射依据；空串由调用方先归一为 total）。
func validScope(s string) bool {
	return s == string(ScopeTotal) || s == string(ScopePerCore)
}

// series key 常量（api-monitoring.md §3.3 series 命名前缀，D-03 统一形状）。
const (
	keyCPUTotal    = "cpu_total"
	keyCPUCoreFmt  = "cpu_core_%d"
	keyMemoryUsed  = "memory_used"
	keyDiskCapFmt  = "disk_capacity:%s"
	keyDiskIORead  = "disk_io_read"
	keyDiskIOWrite = "disk_io_write"
	keyNetUp       = "network_up"
	keyNetDown     = "network_down"
	// v1.5 分设备序列 key（D-11/4.1.4）：disk_io_read:{device} / disk_io_write:{device}
	// / network_up:{interface} / network_down:{interface}。
	keyDiskIOReadFmt  = "disk_io_read:%s"
	keyDiskIOWriteFmt = "disk_io_write:%s"
	keyNetUpFmt       = "network_up:%s"
	keyNetDownFmt     = "network_down:%s"
	keyLoad1m         = "load_1m"
	keyLoad5m         = "load_5m"
	keyLoad15m        = "load_15m"
)

// 序列单位（D-02：SI 基本单位，人类可读格式化归前端）。
const (
	UnitPercent = "percent"
	UnitBytes   = "bytes"
	UnitBps     = "bps"
	UnitValue   = "value"
)
