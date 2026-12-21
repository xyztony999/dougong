package monitoring

import (
	"context"
	"log/slog"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// MetricsSampler 是本机指标采样器（api §4.1.1 领域服务；idea.md §5.3 gopsutil
// 选型，材料给定事实）。逐指标容错（PRD N2）：单指标失败该值 nil + degraded，
// 不中断采集进程；速率类指标维护累计计数基线，差分 / 实际流逝时间（A-M6/A-M7）。
// v1.1（D-09）：网络计数按接口独立维护差分基线，所列网卡 = 物理网卡（判定
// 规则见 listedNICs，编译期常量）。
type MetricsSampler struct {
	lastWall     time.Time // 上一轮采样时刻（速率差分基线时钟；零值 = 无基线）
	lastDiskRead uint64    // 磁盘 IO 累计字节基线
	lastDiskWr   uint64
	lastDiskDev  map[string]diskCounterBase // 设备名 → 读写累计字节基线（v1.5 逐磁盘差分）
	lastNet      map[string]netCounterBase  // 接口名 → 收发累计字节基线（v1.1 逐网卡差分）
	lastProcCPU  map[int32]float64          // pid → 累计 CPU 秒基线（瞬时占比差分依据）
	deviceProbe  func(string) bool          // 物理网卡判定探针（默认 sysfs；测试注入）
}

// netCounterBase 是单接口的收发累计字节差分基线。
type netCounterBase struct{ sent, recv uint64 }

// diskCounterBase 是单磁盘的读写累计字节差分基线（v1.5 逐磁盘明细）。
type diskCounterBase struct{ read, write uint64 }

// virtualDiskPrefixes 逐磁盘明细剔除的虚拟设备前缀（⚠️A13 v1.3 修订：回环 /
// 内存盘等虚拟设备不计入）。
var virtualDiskPrefixes = []string{"loop", "ram", "zram", "sr", "fd"}

// NewMetricsSampler 构造采样器（首轮仅建立基线，速率类指标 nil，A-M7）。
func NewMetricsSampler() *MetricsSampler {
	return &MetricsSampler{
		lastProcCPU: make(map[int32]float64),
		lastDiskDev: make(map[string]diskCounterBase),
		deviceProbe: sysfsDeviceEntry,
	}
}

// Sample 执行一轮全量采样（ctx 首参贯穿全部 WithContext 读取）。
func (s *MetricsSampler) Sample(ctx context.Context) Sample {
	nowRaw := time.Now()
	now := nowRaw.UTC().Truncate(time.Second)
	hasBaseline := !s.lastWall.IsZero()
	elapsed := nowRaw.Sub(s.lastWall).Seconds()

	smp := Sample{TS: now}
	degraded := false

	// CPU（A-M5：单次 percpu 调用派生 total，规避库内 lastCPUTimes 状态串扰）。
	if per, ok := safeRead(ctx, "cpu", func() ([]float64, error) {
		return cpu.PercentWithContext(ctx, 0, true)
	}); ok {
		for i := range per {
			per[i] = round1(per[i])
		}
		smp.CPUPerCore = per
		if len(per) > 0 {
			total := round1(mean(per))
			smp.CPUTotal = &total
		}
	} else {
		degraded = true
	}

	// 内存（一次读取派生三值，同生同缺）。
	if m, ok := safeRead(ctx, "memory", func() (*mem.VirtualMemoryStat, error) {
		return mem.VirtualMemoryWithContext(ctx)
	}); ok {
		used, total := m.Used, m.Total
		pct := round1(m.UsedPercent)
		smp.MemUsedBytes, smp.MemTotalBytes, smp.MemUsedPercent = &used, &total, &pct
	} else {
		degraded = true
	}

	// 磁盘容量（A-M8：伪文件系统过滤；单挂载失败该挂载缺席 + degraded）。
	caps, capDegraded := s.sampleDiskCapacity(ctx)
	if caps != nil {
		smp.DiskCapacity = caps
	}
	degraded = degraded || capDegraded

	// 磁盘 IO 速率（全设备合计 + 逐磁盘明细 v1.5 ⚠️A13；首轮无基线 → nil 不计 degraded）。
	diskRead, diskWrite, diskDev, derr := s.sampleDiskIO(ctx, hasBaseline, elapsed)
	smp.DiskIOReadBps, smp.DiskIOWriteBps, smp.DiskIO = diskRead, diskWrite, diskDev
	degraded = degraded || derr
	// 网络速率（v1.1 D-09：逐接口计数差分；合计 = 所列网卡有值项之和，I-09；
	// 单网卡无值不置 degraded，整轮网络采集失败才置位）。
	ifs, netUp, netDown, nerr := s.sampleNetIO(ctx, hasBaseline, elapsed)
	smp.NetInterfaces, smp.NetUpBps, smp.NetDownBps = ifs, netUp, netDown
	degraded = degraded || nerr

	// 负载。
	if avg, ok := safeRead(ctx, "load", func() (*load.AvgStat, error) {
		return load.AvgWithContext(ctx)
	}); ok {
		l1, l5, l15 := round2(avg.Load1), round2(avg.Load5), round2(avg.Load15)
		smp.Load1, smp.Load5, smp.Load15 = &l1, &l5, &l15
	} else {
		degraded = true
	}

	// TOP 进程（进程维度无部分成功语义：Pids 失败 → ProcessesOK=false → MON_004）。
	procs, procOK, procDegraded := s.sampleProcesses(ctx, hasBaseline, elapsed)
	smp.ProcessesOK = procOK
	if procOK {
		smp.Processes = procs
	}
	degraded = degraded || procDegraded

	smp.Degraded = degraded
	s.lastWall = nowRaw
	return smp
}

// sampleDiskCapacity 读取按挂载点容量清单；返回（清单，是否存在失败）。
func (s *MetricsSampler) sampleDiskCapacity(ctx context.Context) ([]DiskCapacityItem, bool) {
	parts, ok := safeRead(ctx, "disk.partitions", func() ([]disk.PartitionStat, error) {
		return disk.PartitionsWithContext(ctx, false)
	})
	if !ok {
		return nil, true
	}
	items := make([]DiskCapacityItem, 0, len(parts))
	degraded := false
	for _, p := range parts {
		if pseudoFilesystems[p.Fstype] {
			continue
		}
		u, uok := safeRead(ctx, "disk.usage", func() (*disk.UsageStat, error) {
			return disk.UsageWithContext(ctx, p.Mountpoint)
		})
		if !uok {
			degraded = true
			continue
		}
		items = append(items, DiskCapacityItem{Mount: p.Mountpoint, TotalBytes: u.Total, UsedBytes: u.Used})
	}
	return items, degraded
}

// sampleDiskIO 读取全设备合计磁盘 IO 速率与逐磁盘读写速率（差分基线；计数器
// 回绕 → 本轮 nil 并重同步基线）。逐磁盘明细剔除回环 / 内存盘等虚拟设备
// （v1.5 D-10 / ⚠️A13 v1.3 修订），按设备名升序（设备消失即弃置基线）。
func (s *MetricsSampler) sampleDiskIO(ctx context.Context, hasBaseline bool, elapsed float64) (*int64, *int64, []DiskIORate, bool) {
	stats, ok := safeRead(ctx, "disk.io", func() (map[string]disk.IOCountersStat, error) {
		return disk.IOCountersWithContext(ctx)
	})
	if !ok {
		return nil, nil, nil, true
	}
	var totalRead, totalWrite uint64
	names := make([]string, 0, len(stats))
	for name, st := range stats {
		totalRead += st.ReadBytes
		totalWrite += st.WriteBytes
		if !isVirtualDiskName(name) {
			names = append(names, name)
		}
	}
	read := diffRate(s.lastDiskRead, totalRead, hasBaseline, elapsed)
	write := diffRate(s.lastDiskWr, totalWrite, hasBaseline, elapsed)
	s.lastDiskRead, s.lastDiskWr = totalRead, totalWrite

	sort.Strings(names)
	next := make(map[string]diskCounterBase, len(names))
	perDev := make([]DiskIORate, 0, len(names))
	for _, name := range names {
		st := stats[name]
		next[name] = diskCounterBase{read: st.ReadBytes, write: st.WriteBytes}
		item := DiskIORate{Name: name}
		if prev, seen := s.lastDiskDev[name]; seen && hasBaseline {
			item.ReadBps = diffRate(prev.read, st.ReadBytes, true, elapsed)
			item.WriteBps = diffRate(prev.write, st.WriteBytes, true, elapsed)
		}
		perDev = append(perDev, item)
	}
	s.lastDiskDev = next
	return read, write, perDev, false
}

// isVirtualDiskName 逐磁盘明细的虚拟设备判定（回环 / 内存盘 / 光驱 / 软驱）。
func isVirtualDiskName(name string) bool {
	for _, p := range virtualDiskPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// sampleNetIO 逐接口读取网络计数器（v1.1 D-09①：gopsutil pernic=true，每块
// 网卡独立差分基线，速率 = 计数差 / 实际流逝时间）。返回（逐网卡速率清单，
// 合计上行，合计下行，整轮采集是否失败）：整轮失败 → 清单 nil + degraded；
// 无可列示网卡 → 空清单 + 合计 nil（非失败）。
func (s *MetricsSampler) sampleNetIO(ctx context.Context, hasBaseline bool, elapsed float64) ([]NetInterfaceRate, *int64, *int64, bool) {
	counters, ok := safeRead(ctx, "net.io", func() ([]gnet.IOCountersStat, error) {
		return gnet.IOCountersWithContext(ctx, true) // pernic=true：逐接口计数（v1.1 D-09①）
	})
	if !ok {
		return nil, nil, nil, true // 整轮网络采集失败：interfaces=null（D-08/4.1.4）
	}
	rates, up, down := s.netRates(counters, hasBaseline, elapsed)
	return rates, up, down, false
}

// netRates 由逐接口计数产出所列网卡速率与合计（读取成功路径；合计由明细求和
// 得出，不另行读取全设备合计——I-09 同源同轮）。读失败不进本函数：差分基线
// 保留上一轮值，下一轮以更长流逝时间差分。
func (s *MetricsSampler) netRates(counters []gnet.IOCountersStat, hasBaseline bool, elapsed float64) ([]NetInterfaceRate, *int64, *int64) {
	byName := make(map[string]gnet.IOCountersStat, len(counters))
	names := make([]string, 0, len(counters))
	for _, c := range counters {
		names = append(names, c.Name)
		byName[c.Name] = c
	}
	listed := listedNICs(names, s.deviceProbe)
	rates := make([]NetInterfaceRate, 0, len(listed))
	next := make(map[string]netCounterBase, len(listed))
	var upSum, downSum int64
	hasUp, hasDown := false, false
	for _, name := range listed {
		c := byName[name]
		next[name] = netCounterBase{sent: c.BytesSent, recv: c.BytesRecv}
		item := NetInterfaceRate{Name: name}
		if prev, seen := s.lastNet[name]; seen && hasBaseline {
			// 新出现的网卡当轮无基线 → 双 null；计数回绕由 diffRate 判 nil。
			item.UpBps = diffRate(prev.sent, c.BytesSent, true, elapsed)
			item.DownBps = diffRate(prev.recv, c.BytesRecv, true, elapsed)
		}
		if item.UpBps != nil {
			upSum += *item.UpBps
			hasUp = true
		}
		if item.DownBps != nil {
			downSum += *item.DownBps
			hasDown = true
		}
		rates = append(rates, item)
	}
	s.lastNet = next // 基线整体重建：消失的接口随之弃置，重现按新网卡处理
	// 合计只累加本轮有值网卡，全部无值 → nil（D-09③）。
	var up, down *int64
	if hasUp {
		up = &upSum
	}
	if hasDown {
		down = &downSum
	}
	return rates, up, down
}

// listedNICs 决定快照 net.interfaces[] 与网络合计的覆盖范围（v1.1 D-09②，
// 编译期常量规则、非用户可配）：主判据 = 物理网卡（存在 /sys/class/net/{name}/
// device——PCI/USB/平台设备入口）；一块物理网卡都没有时（WSL、LXC 等虚拟化
// 环境）回退名称规则「非回环且名称不以 docker/veth/br-/virbr 开头」。输出按
// 名称字典序升序（api 4.1.4 稳定排序，前端按行原位刷新）。
func listedNICs(names []string, probe func(string) bool) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		if probe(n) {
			out = append(out, n)
		}
	}
	if len(out) > 0 {
		sort.Strings(out)
		return out
	}
	out = out[:0]
	for _, n := range names {
		if n != loopbackName && !isVirtualNICName(n) {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// isVirtualNICName 回退名称规则（D-09②：docker0/veth*/br-*/virbr* 判虚拟）。
func isVirtualNICName(name string) bool {
	for _, p := range virtualNICPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// sysfsDeviceEntry 物理网卡主判据（D-09②）：/sys/class/net/{name}/device 存在
// 即物理网卡。无 sysfs 平台（Windows 等）恒 false——面板服务端仅 Linux 部署
// （ADR-008），Windows 形态仅供本地编译。
func sysfsDeviceEntry(name string) bool {
	if name == "" || strings.ContainsRune(name, '/') || strings.ContainsRune(name, '\\') {
		return false // 防御：接口名不进入路径拼接（R-14 输入边界）
	}
	_, err := os.Stat(sysfsNetDevicePrefix + name + "/device")
	return err == nil
}

// sampleProcesses 枚举进程并计算瞬时 CPU 占比（A-M6：pid→累计 CPU 秒基线差分
// / 流逝时间；新进程首轮无基线 → cpuPercent=nil）。返回（清单≤TopN 降序，
// Pids 是否成功，是否存在单项失败）。
func (s *MetricsSampler) sampleProcesses(ctx context.Context, hasBaseline bool, elapsed float64) ([]ProcessInfo, bool, bool) {
	pids, ok := safeRead(ctx, "process.pids", func() ([]int32, error) {
		return process.PidsWithContext(ctx)
	})
	if !ok {
		return nil, false, true
	}
	next := make(map[int32]float64, len(pids))
	list := make([]ProcessInfo, 0, len(pids))
	degraded := false
	for _, pid := range pids {
		p, perr := process.NewProcessWithContext(ctx, pid)
		if perr != nil {
			degraded = true
			continue
		}
		item := ProcessInfo{PID: pid}
		if name, nok := safeRead(ctx, "process.name", func() (string, error) {
			return p.NameWithContext(ctx)
		}); nok {
			item.Name = name
		} else {
			degraded = true
		}
		if times, tok := safeRead(ctx, "process.times", func() (*cpu.TimesStat, error) {
			return p.TimesWithContext(ctx)
		}); tok {
			total := times.Total()
			if hasBaseline && elapsed > 0 {
				if prev, seen := s.lastProcCPU[pid]; seen && total >= prev {
					pct := round1((total - prev) / elapsed * 100)
					item.CPUPercent = &pct
				}
			}
			next[pid] = total
		} else {
			degraded = true
		}
		if mi, mok := safeRead(ctx, "process.mem", func() (*process.MemoryInfoStat, error) {
			return p.MemoryInfoWithContext(ctx)
		}); mok {
			rss := mi.RSS
			item.MemBytes = &rss
		} else {
			degraded = true
		}
		// v1.5（D-14）：nice 当前值（读取失败为 null，不置 degraded——辅助信息）。
		if nice, nok := safeRead(ctx, "process.nice", func() (int32, error) {
			return p.NiceWithContext(ctx)
		}); nok {
			item.Nice = &nice
		}
		// 派生标记：pid > 1 且非面板自身（D-14）。
		can := pid > 1 && pid != panelPID
		item.CanSetPriority, item.CanKill = can, can
		list = append(list, item)
	}
	s.lastProcCPU = next

	// I-06：cpuPercent 降序（nil 排尾——新进程无基线），同值按 pid 升序稳定。
	sort.SliceStable(list, func(i, j int) bool {
		vi, vj := list[i].CPUPercent, list[j].CPUPercent
		switch {
		case vi != nil && vj != nil:
			if *vi != *vj {
				return *vi > *vj
			}
		case vi != nil:
			return true
		case vj != nil:
			return false
		}
		return list[i].PID < list[j].PID
	})
	if len(list) > TopN {
		list = list[:TopN]
	}
	return list, true, degraded
}

// pseudoFilesystems 是容量统计剔除的伪/虚拟文件系统集合（A-M8：正确性过滤
// 非设备数截断——D-05「不虚构截断」针对真实设备）。
var pseudoFilesystems = map[string]bool{
	"proc": true, "procfs": true, "sysfs": true, "tmpfs": true, "devtmpfs": true,
	"devfs": true, "mqueue": true, "cgroup": true, "cgroup2": true, "squashfs": true,
	"iso9660": true, "overlay": true, "aufs": true, "nsfs": true, "rpc_pipefs": true,
	"hugetlbfs": true, "fusectl": true, "tracefs": true, "debugfs": true, "pstore": true,
	"securityfs": true, "configfs": true, "bpf": true, "autofs": true, "binfmt_misc": true,
}

// safeRead 执行单指标读取并兜底 panic（采集容错，PRD N2）；失败返回 ok=false
// 并记结构化日志（含指标名），不中断调用方。
func safeRead[T any](ctx context.Context, metric string, fn func() (T, error)) (v T, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "monitoring sampler read panic", "metric", metric, "panic", r)
			ok = false
		}
	}()
	val, err := fn()
	if err != nil {
		slog.WarnContext(ctx, "monitoring sampler read failed", "metric", metric, "err", err)
		var zero T
		return zero, false
	}
	return val, true
}

// diffRate 由累计计数差分速率（bytes/s 整数，D-02）；无基线/时间无效/计数器
// 回绕 → nil（不虚构，D-08）。
func diffRate(prev, cur uint64, hasBaseline bool, elapsed float64) *int64 {
	if !hasBaseline || elapsed <= 0 || cur < prev {
		return nil
	}
	v := int64(math.Round(float64(cur-prev) / elapsed))
	return &v
}

func mean(vs []float64) float64 {
	if len(vs) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range vs {
		sum += v
	}
	return sum / float64(len(vs))
}

// round1 百分比 1 位小数（D-02）。
func round1(v float64) float64 { return math.Round(v*10) / 10 }

// round2 负载 2 位小数（D-02）。
func round2(v float64) float64 { return math.Round(v*100) / 100 }

// panelPID 面板自身进程号（进程操作 / 优先级调整的拒绝对象，MON_006 / MON_012）。
var panelPID = int32(os.Getpid())
