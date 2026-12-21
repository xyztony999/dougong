package monitoring

import "time"

// DiskCapacityItem 是按挂载点分设备的磁盘容量（⚠️A13；单位口径 D-02：bytes 整数）。
type DiskCapacityItem struct {
	Mount      string `json:"mount"`
	TotalBytes uint64 `json:"totalBytes"`
	UsedBytes  uint64 `json:"usedBytes"`
}

// DiskIORate 是逐磁盘读写速率（v1.5 D-10：分钟聚合条目承载并落库明细子表；
// 回环 / 内存盘等虚拟设备不计入，⚠️A13 v1.3 修订）。
type DiskIORate struct {
	Name     string `json:"name"`
	ReadBps  *int64 `json:"readBps"`
	WriteBps *int64 `json:"writeBps"`
}

// ProcessInfo 是 TOP 进程清单单项（I-06：≤10、cpuPercent 降序；cpuPercent/memBytes
// 为 null 表该进程本轮读取失败或无基线——D-08 不虚构默认值）。v1.5 additive：
// Nice（当前 nice 值，读取失败 null）、CanSetPriority / CanKill（派生标记：
// pid > 1 且非面板自身，供前端决定是否渲染入口，D-14）。
type ProcessInfo struct {
	PID            int32    `json:"pid"`
	Name           string   `json:"name"`
	CPUPercent     *float64 `json:"cpuPercent"`
	MemBytes       *uint64  `json:"memBytes"`
	Nice           *int32   `json:"nice"`
	CanSetPriority bool     `json:"canSetPriority"`
	CanKill        bool     `json:"canKill"`
}

// NetInterfaceRate 是逐网卡上下行速率（v1.1 C4/D-09：仅实时层条目携带，分钟
// 聚合条目不含——分网卡历史不做；name=系统接口名；upBps/downBps null=该网卡
// 新出现或计数回绕当轮无值，D-08 不虚构）。
type NetInterfaceRate struct {
	Name    string `json:"name"`
	UpBps   *int64 `json:"upBps"`
	DownBps *int64 `json:"downBps"`
}

// Sample 是一轮 3s 采样的完整条目（实时层槽位数据源；指针/slice nil = 该指标
// 本轮采集失败，D-08）。TS 为 UTC 秒精度。
type Sample struct {
	TS time.Time

	CPUTotal       *float64 // CPU 总使用率 %（1 位小数，A-M5 分核均值）
	CPUPerCore     []float64
	MemUsedBytes   *uint64 // 内存占用（三值同源于一次读取，同生同缺）
	MemTotalBytes  *uint64
	MemUsedPercent *float64

	DiskCapacity   []DiskCapacityItem // 按挂载点（nil = 分区读取整体失败）
	DiskIOReadBps  *int64             // 全设备合计 IO 速率（⚠️A13；首轮无基线 → nil）
	DiskIOWriteBps *int64
	// DiskIO 逐磁盘读写速率（v1.5 D-10；虚拟设备不计入；首轮无基线时各项为 nil；
	// 按设备名升序）。
	DiskIO []DiskIORate

	NetUpBps   *int64 // 所列网卡合计上行速率（⚠️A13 v1.1：= NetInterfaces 有值项之和，I-09）
	NetDownBps *int64 // 所列网卡合计下行速率（同上）

	// NetInterfaces 逐网卡速率（v1.1 C4，D-09；仅实时层）。nil = 整轮网络采集
	// 失败（degraded=true）；空切片 = 没有可列示的网卡（非失败）；按接口名
	// 字典序升序。不进分钟聚合条目（MinuteEntry 无此字段——分网卡历史不做）。
	NetInterfaces []NetInterfaceRate

	Load1  *float64 // 系统负载（2 位小数）
	Load5  *float64
	Load15 *float64

	Processes   []ProcessInfo // TOP 清单（I-06；nil = 本轮采集失败）
	ProcessesOK bool          // 本轮进程采集是否成功（MON_004 判据，区别于指标降级）
	Degraded    bool          // 本轮存在采集失败指标（部分字段缺省）
}

// MinuteEntry 是环形缓冲的分钟聚合条目（缓冲条目 = 快照/趋势/TOP 共同数据源；
// I-01 写入后不可变；nil 指针 = 该分钟该指标全程缺失，趋势点 v=null，I-05）。
type MinuteEntry struct {
	TS time.Time // 分钟聚合锚点（UTC，对齐分钟边界）

	CPUTotal       *float64  // 窗口内算术平均（A-M2；下同）
	CPUPerCore     []float64 // 分核均值（nil = 全程缺失）
	MemUsedBytes   *uint64
	MemTotalBytes  *uint64
	MemUsedPercent *float64

	DiskCapacity   []DiskCapacityItem // 该分钟最后一次成功值
	DiskIOReadBps  *int64
	DiskIOWriteBps *int64
	// DiskIO 逐磁盘分钟级均值（v1.5 D-10：落库 monitoring_minute_disk；按设备名升序）。
	DiskIO []DiskIORate

	NetUpBps   *int64
	NetDownBps *int64
	// NetRates 逐网卡分钟级均值（v1.5 D-10：落库 monitoring_minute_net；所列网卡
	// 口径，按接口名升序；实时层条目同口径见 Sample.NetInterfaces）。
	NetRates []NetInterfaceRate

	Load1  *float64
	Load5  *float64
	Load15 *float64

	TopProcesses []ProcessInfo // 该分钟最后一次成功值
	Degraded     bool          // 该分钟任一样本存在采集失败
}

// Point 是趋势序列点（D-03：v=null 表该分钟缺失）。
type Point struct {
	TS time.Time
	V  *float64
}

// Series 是一条趋势序列的进程内形态（D-03 统一形状；只读投影，调用方不持有
// 内部切片引用——api §4.1.5 缓冲访问契约约束）。
type Series struct {
	Key    string
	Label  string
	Unit   string
	Points []Point
}
