// v07_test.go v0.7 monitoring 增量回归（api-monitoring.md v1.2）：C4 多网卡
// 明细（D-09）——逐接口计数差分、物理网卡判定与名称规则回退、合计=所列网卡
// 有值项之和（I-09）、逐网卡仅实时层（分钟聚合条目不含）、快照 net 组
// interfaces[] 的 null/[] 形状。
package monitoring

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	gnet "github.com/shirou/gopsutil/v4/net"
)

// fixedProbe 构造恒定判定探针（device 集合内的名字视为有 /sys/class/net/{n}/device）。
func fixedProbe(devices map[string]bool) func(string) bool {
	return func(name string) bool { return devices[name] }
}

// TestListedNICsPhysicalPrimary 物理主判据：只列有 device 入口的接口（lo、
// docker0、veth*、br-*、bond、VLAN 子接口、tun 均无 device 入口被排除），
// 输出字典序升序（4.1.4 稳定排序）。
func TestListedNICsPhysicalPrimary(t *testing.T) {
	probe := fixedProbe(map[string]bool{"eth0": true, "eth0.100": true, "eth1": true, "wlp3s0": true})
	got := listedNICs([]string{"lo", "docker0", "veth9f2c@if5", "br-abc123", "virbr0",
		"bond0", "eth0.100", "tun0", "wg0", "eth1", "wlp3s0", "eth0"}, probe)
	want := []string{"eth0", "eth0.100", "eth1", "wlp3s0"}
	// 注意：eth0.100 在物理判定下会被真实 sysfs 排除（无 device 入口）；本处
	// 探针模拟「有 device 入口」即列示——fixedProbe 只锁定 listedNICs 的过滤
	// 与排序职责，子接口排除由 sysfsDeviceEntry 的判定依据承担。
	if len(got) != len(want) {
		t.Fatalf("listedNICs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("listedNICs = %v, want %v（升序）", got, want)
		}
	}
}

// TestListedNICsFallbackNameRule 回退规则：一块物理网卡都没有时（探针恒否，
// WSL/LXC 形态），改用名称规则——排除 lo 与 docker/veth/br-/virbr 前缀。
func TestListedNICsFallbackNameRule(t *testing.T) {
	got := listedNICs([]string{"lo", "docker0", "vethXXXX@if3", "br-ff00", "virbr0",
		"eth0", "wlan0", "enp0s3"}, fixedProbe(nil))
	want := []string{"enp0s3", "eth0", "wlan0"}
	if len(got) != len(want) {
		t.Fatalf("fallback listedNICs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("fallback listedNICs = %v, want %v", got, want)
		}
	}
	// 名称规则自身：虚拟前缀与回环逐一排除、普通名保留。
	for name, virtual := range map[string]bool{
		"lo": true, "docker0": true, "dockerd": true, "veth1": true,
		"br-0": true, "brx": false, "virbr1": true, "eth0": false, "enp5s0": false,
	} {
		if got := isVirtualNICName(name) || name == loopbackName; got != virtual {
			t.Fatalf("fallback 判定 %q = %v, want %v", name, got, virtual)
		}
	}
}

// TestNetRatesPerNICDiff 逐网卡独立差分（D-09①）：两网卡各自计数差 / 流逝
// 时间；合计 = 有值项之和（I-09，同一轮由明细求和得出）。
func TestNetRatesPerNICDiff(t *testing.T) {
	s := NewMetricsSampler()
	s.deviceProbe = fixedProbe(map[string]bool{"eth0": true, "eth1": true})
	counters := []gnet.IOCountersStat{
		{Name: "lo", BytesSent: 1 << 20, BytesRecv: 1 << 20}, // 回环不列示
		{Name: "eth0", BytesSent: 1000, BytesRecv: 2000},     // 首轮建基线
		{Name: "docker0", BytesSent: 500, BytesRecv: 500},    // 虚拟不列示
		{Name: "eth1", BytesSent: 300, BytesRecv: 400},       // 首轮建基线
	}
	rates, up, down := s.netRates(counters, false, 3)
	if len(rates) != 2 || rates[0].Name != "eth0" || rates[1].Name != "eth1" {
		t.Fatalf("首轮 rates = %+v, want 仅 eth0/eth1 升序", rates)
	}
	if rates[0].UpBps != nil || rates[0].DownBps != nil || rates[1].UpBps != nil || rates[1].DownBps != nil {
		t.Fatalf("首轮（无基线）速率必须 null: %+v", rates)
	}
	if up != nil || down != nil {
		t.Fatalf("首轮合计必须 nil: up=%v down=%v", up, down)
	}

	// 第二轮：eth0 +1500B/3s=500Bps 上行、+900B/3s=300Bps 下行；eth1 全零计数
	// （速率为 0，有值）。
	counters2 := []gnet.IOCountersStat{
		{Name: "lo", BytesSent: 1<<20 + 7, BytesRecv: 1<<20 + 7},
		{Name: "eth0", BytesSent: 2500, BytesRecv: 2900},
		{Name: "docker0", BytesSent: 900, BytesRecv: 900},
		{Name: "eth1", BytesSent: 300, BytesRecv: 400},
	}
	rates, up, down = s.netRates(counters2, true, 3)
	if len(rates) != 2 {
		t.Fatalf("次轮 rates = %+v", rates)
	}
	if rates[0].UpBps == nil || *rates[0].UpBps != 500 || rates[0].DownBps == nil || *rates[0].DownBps != 300 {
		t.Fatalf("eth0 速率错位: %+v（1500/3=500, 900/3=300）", rates[0])
	}
	if rates[1].UpBps == nil || *rates[1].UpBps != 0 || rates[1].DownBps == nil || *rates[1].DownBps != 0 {
		t.Fatalf("eth1 零流量速率应为 0 非 null: %+v", rates[1])
	}
	if up == nil || *up != 500 || down == nil || *down != 300 {
		t.Fatalf("合计 I-09: up=%v want 500, down=%v want 300", up, down)
	}
}

// TestNetRatesNewAndRewoundNIC 新出现网卡当轮 null（下一轮起有值）；计数回绕
// 当轮 null（D-09①）；全部网卡无值时合计 null（D-09③）。
func TestNetRatesNewAndRewoundNIC(t *testing.T) {
	s := NewMetricsSampler()
	s.deviceProbe = fixedProbe(map[string]bool{"eth0": true, "eth1": true})
	_, _, _ = s.netRates([]gnet.IOCountersStat{
		{Name: "eth0", BytesSent: 1000, BytesRecv: 1000},
	}, false, 3)

	// 新出现 eth1（计数大）；eth0 正常差分。
	rates, up, down := s.netRates([]gnet.IOCountersStat{
		{Name: "eth0", BytesSent: 4000, BytesRecv: 4000},
		{Name: "eth1", BytesSent: 10000, BytesRecv: 10000},
	}, true, 3)
	var e0, e1 *NetInterfaceRate
	for i := range rates {
		switch rates[i].Name {
		case "eth0":
			e0 = &rates[i]
		case "eth1":
			e1 = &rates[i]
		}
	}
	if e0 == nil || e1 == nil {
		t.Fatalf("rates = %+v", rates)
	}
	if e0.UpBps == nil || *e0.UpBps != 1000 || e0.DownBps == nil || *e0.DownBps != 1000 {
		t.Fatalf("eth0 = %+v, want 1000/1000", *e0)
	}
	if e1.UpBps != nil || e1.DownBps != nil {
		t.Fatalf("新出现网卡当轮速率必须 null: %+v", *e1)
	}
	if up == nil || *up != 1000 || down == nil || *down != 1000 {
		t.Fatalf("合计只累加有值网卡: up=%v down=%v", up, down)
	}

	// eth0/eth1 计数双双回绕 → 当轮双 null、合计 null（D-09①③）。
	rates, up, down = s.netRates([]gnet.IOCountersStat{
		{Name: "eth0", BytesSent: 10, BytesRecv: 10}, // 回绕
		{Name: "eth1", BytesSent: 10, BytesRecv: 10}, // 回绕
	}, true, 3)
	for i := range rates {
		if rates[i].UpBps != nil || rates[i].DownBps != nil {
			t.Fatalf("回绕网卡当轮速率必须 null: %+v", rates[i])
		}
	}
	if up != nil || down != nil {
		t.Fatalf("全部网卡无值时合计必须 nil: up=%v down=%v", up, down)
	}
	// 下一轮起回绕网卡恢复有值（基线已重同步）：20B/3s 四舍五入 = 7。
	rates, up, down = s.netRates([]gnet.IOCountersStat{
		{Name: "eth0", BytesSent: 30, BytesRecv: 30},
		{Name: "eth1", BytesSent: 30, BytesRecv: 30},
	}, true, 3)
	for i := range rates {
		if rates[i].UpBps == nil || *rates[i].UpBps != 7 {
			t.Fatalf("回绕次轮 %+v, want up=7", rates[i])
		}
	}
	if up == nil || *up != 14 || down == nil || *down != 14 {
		t.Fatalf("次轮合计 = %v/%v, want 14/14", up, down)
	}
}

// TestSampleNetInterfacesOnlyRealtimeLayer 逐网卡速率仅驻留实时层（D-09④）：
// 携带 interfaces 的采样经分钟聚合后，条目不含分网卡数据、历史投影仍为 2 条
// 合计序列；合计口径 = 采样侧求和值。
func TestSampleNetInterfacesOnlyRealtimeLayer(t *testing.T) {
	svc := NewService()
	smp := Sample{TS: time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)}
	v1, v2 := int64(500), int64(300)
	smp.NetInterfaces = []NetInterfaceRate{
		{Name: "eth0", UpBps: &v1, DownBps: &v2},
		{Name: "eth1", UpBps: nil, DownBps: nil},
	}
	smp.NetUpBps, smp.NetDownBps = &v1, &v2 // 采样侧合计（I-09 同源）
	svc.Buffer().SetLatest(smp)
	svc.Buffer().AppendMinute(MinuteEntry{TS: smp.TS.Truncate(time.Minute), NetUpBps: &v1, NetDownBps: &v2})

	snap, err := svc.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if len(snap.Net.Interfaces) != 2 || snap.Net.Interfaces[0].Name != "eth0" ||
		snap.Net.Interfaces[1].UpBps != nil {
		t.Fatalf("快照 interfaces 错位: %+v", snap.Net.Interfaces)
	}
	if *snap.Net.UpBps != v1 || *snap.Net.DownBps != v2 {
		t.Fatalf("快照合计错位: %+v", snap.Net)
	}
	series, _, _ := svc.Buffer().Series(WindowLast1h, DimNetwork, ScopeTotal)
	if len(series) != 2 {
		t.Fatalf("network 历史序列 = %d 条, want 2（分网卡历史不做）", len(series))
	}
	for _, sr := range series {
		if sr.Key != keyNetUp && sr.Key != keyNetDown {
			t.Fatalf("network 序列 key 越界: %s", sr.Key)
		}
	}
}

// TestSnapshotNetGroupShapes 快照 net 组形状（4.1.4 v1.1）：整轮网络采集失败
// → interfaces=null 且 up/down=null；无可列示网卡 → interfaces=[]、合计 null；
// 单网卡无值不置 degraded。
func TestSnapshotNetGroupShapes(t *testing.T) {
	// 整轮失败形态（采样器失败路径产物）。
	fail := &Sample{TS: time.Now().UTC(), Degraded: true}
	d := snapshotFromSample(fail)
	raw, err := json.Marshal(d.Net)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"interfaces":null`) || !strings.Contains(string(raw), `"upBps":null`) {
		t.Fatalf("整轮失败 net 组形状错: %s", raw)
	}
	if !d.Degraded {
		t.Fatal("整轮网络采集失败必须 degraded")
	}

	// 空清单形态（无物理网卡且名称规则无一命中；ProcessesOK 隔离进程维度）。
	empty := &Sample{TS: time.Now().UTC(), ProcessesOK: true, NetInterfaces: []NetInterfaceRate{}}
	d = snapshotFromSample(empty)
	raw, err = json.Marshal(d.Net)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"interfaces":[]`) ||
		!strings.Contains(string(raw), `"upBps":null`) || !strings.Contains(string(raw), `"downBps":null`) {
		t.Fatalf("空清单 net 组形状错: %s", raw)
	}
	if d.Degraded {
		t.Fatal("空清单非失败，不得置 degraded")
	}

	// 单网卡 null 速率（新出现）不置 degraded。
	v := int64(100)
	partial := &Sample{TS: time.Now().UTC(), ProcessesOK: true,
		NetInterfaces: []NetInterfaceRate{{Name: "eth0", UpBps: &v, DownBps: nil}}}
	partial.NetUpBps = &v // 合计只含上行有值项
	d = snapshotFromSample(partial)
	if d.Degraded {
		t.Fatal("单网卡速率为空不得置 degraded（整轮失败才置位）")
	}
	if d.Net.Interfaces[0].DownBps != nil || *d.Net.UpBps != v || d.Net.DownBps != nil {
		t.Fatalf("部分有值形态错位: %+v", d.Net)
	}
}

// TestSysfsDeviceEntryGuard sysfsDeviceEntry 输入边界：空名与含路径分隔符的
// 名一律 false（名称不进入路径拼接）。
func TestSysfsDeviceEntryGuard(t *testing.T) {
	for _, name := range []string{"", "a/b", `a\b`, ".."} {
		if sysfsDeviceEntry(name) {
			t.Fatalf("sysfsDeviceEntry(%q) = true, want false", name)
		}
	}
}

// TestSamplerLivePerNICShape WSL 实跑（make test 语义）：真实采样第二轮的
// interfaces 结构自洽——升序、I-09 合计 = 有值项之和、名称非空。
func TestSamplerLivePerNICShape(t *testing.T) {
	s := NewMetricsSampler()
	ctx := context.Background()
	_ = s.Sample(ctx)
	time.Sleep(60 * time.Millisecond)
	smp := s.Sample(ctx)
	sumUp, sumDown := int64(0), int64(0)
	sawUp, sawDown := false, false
	prev := ""
	for i, it := range smp.NetInterfaces {
		if it.Name == "" || (i > 0 && it.Name < prev) {
			t.Fatalf("interfaces 顺序/名称非法: %+v", smp.NetInterfaces)
		}
		prev = it.Name
		if it.UpBps != nil {
			if *it.UpBps < 0 {
				t.Fatalf("负速率: %+v", it)
			}
			sumUp += *it.UpBps
			sawUp = true
		}
		if it.DownBps != nil {
			if *it.DownBps < 0 {
				t.Fatalf("负速率: %+v", it)
			}
			sumDown += *it.DownBps
			sawDown = true
		}
	}
	if sawUp && (smp.NetUpBps == nil || *smp.NetUpBps != sumUp) {
		t.Fatalf("I-09 上行合计: net.upBps=%v, 明细和=%d", smp.NetUpBps, sumUp)
	}
	if sawDown && (smp.NetDownBps == nil || *smp.NetDownBps != sumDown) {
		t.Fatalf("I-09 下行合计: net.downBps=%v, 明细和=%d", smp.NetDownBps, sumDown)
	}
	if !sawUp && smp.NetUpBps != nil || !sawDown && smp.NetDownBps != nil {
		t.Fatalf("全部无值时合计必须 nil: up=%v down=%v", smp.NetUpBps, smp.NetDownBps)
	}
}
