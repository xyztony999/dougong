// v07_test.go v0.7 monitoring HTTP 层增量回归（api-monitoring.md v1.2）：快照
// net 组 +interfaces[]（null / [] / 有值三形态）、I-09 合计=有值项之和、
// 历史序列仍为 2 条合计序列（分网卡历史不做）。
package monitoring

import (
	"encoding/json"
	"testing"
	"time"

	monsvc "github.com/dougong/dougong/backend/internal/service/monitoring"
)

// fillLatestWithNICs 注入携带逐网卡速率的实时层采样（合计由明细求和——I-09
// 同源，镜像采样侧口径）。
func fillLatestWithNICs(t *testing.T, svc *monsvc.Service) {
	t.Helper()
	i1u, i1d := int64(500), int64(300)
	i2u := int64(100)
	smp := monsvc.Sample{
		TS:          time.Now().UTC().Truncate(time.Second),
		ProcessesOK: true,
		NetInterfaces: []monsvc.NetInterfaceRate{
			{Name: "eth0", UpBps: &i1u, DownBps: &i1d},
			{Name: "eth1", UpBps: &i2u, DownBps: nil}, // 新出现网卡当轮 null
		},
	}
	up, down := i1u+i2u, i1d
	smp.NetUpBps, smp.NetDownBps = &up, &down
	svc.Buffer().SetLatest(smp)
}

// int64ptr 便捷指针。
func int64ptr(v int64) *int64 { return &v }

// TestMonitoringSnapshotNetInterfacesOverHTTP 快照 net 组形状（4.1.4 v1.1）：
// interfaces 按名称升序、可空速率序列化为 null、合计=有值项之和；两角色同等。
func TestMonitoringSnapshotNetInterfacesOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	createReadonly(t, app, admin)
	ro := login(t, app, "watcher")
	fillLatestWithNICs(t, app.svc)

	for name, sess := range map[string]session{"admin": admin, "readonly": ro} {
		env := get(t, app, "/monitoring/metrics/snapshot", &sess)
		wantCode(t, env, "0")
		var data struct {
			Net struct {
				UpBps      *int64 `json:"upBps"`
				DownBps    *int64 `json:"downBps"`
				Interfaces []struct {
					Name    string `json:"name"`
					UpBps   *int64 `json:"upBps"`
					DownBps *int64 `json:"downBps"`
				} `json:"interfaces"`
			} `json:"net"`
		}
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("%s decode: %v (data=%s)", name, err, env.Data)
		}
		if len(data.Net.Interfaces) != 2 || data.Net.Interfaces[0].Name != "eth0" ||
			data.Net.Interfaces[1].Name != "eth1" {
			t.Fatalf("%s interfaces 错位: %+v", name, data.Net.Interfaces)
		}
		it1, it2 := data.Net.Interfaces[0], data.Net.Interfaces[1]
		if *it1.UpBps != 500 || *it1.DownBps != 300 {
			t.Fatalf("%s eth0 速率错位: %+v", name, it1)
		}
		if *it2.UpBps != 100 || it2.DownBps != nil {
			t.Fatalf("%s eth1 速率错位（null 语义）: %+v", name, it2)
		}
		if *data.Net.UpBps != 600 || *data.Net.DownBps != 300 {
			t.Fatalf("%s 合计 I-09: up=%v down=%v, want 600/300", name, data.Net.UpBps, data.Net.DownBps)
		}
	}
}

// TestMonitoringSnapshotNetNullAndEmptyOverHTTP 整轮网络采集失败（interfaces
// null + degraded）与空清单（[] + 合计 null）两种形态的 HTTP 序列化。
func TestMonitoringSnapshotNetNullAndEmptyOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	// 整轮失败形态：interfaces=null、up/down=null、degraded=true。
	app.svc.Buffer().SetLatest(monsvc.Sample{TS: time.Now().UTC(), Degraded: true, ProcessesOK: true})
	env := get(t, app, "/monitoring/metrics/snapshot", &admin)
	wantCode(t, env, "0")
	var fail struct {
		Degraded bool `json:"degraded"`
		Net      struct {
			UpBps      *int64           `json:"upBps"`
			DownBps    *int64           `json:"downBps"`
			Interfaces []map[string]any `json:"interfaces"`
		} `json:"net"`
	}
	if err := json.Unmarshal(env.Data, &fail); err != nil {
		t.Fatalf("decode: %v (data=%s)", err, env.Data)
	}
	if !fail.Degraded || fail.Net.UpBps != nil || fail.Net.DownBps != nil || fail.Net.Interfaces != nil {
		t.Fatalf("整轮失败形态错位: %+v", fail.Net)
	}

	// 空清单形态：interfaces=[]（非 null）、合计 null、非 degraded。
	app.svc.Buffer().SetLatest(monsvc.Sample{
		TS: time.Now().UTC(), ProcessesOK: true, NetInterfaces: []monsvc.NetInterfaceRate{},
	})
	env = get(t, app, "/monitoring/metrics/snapshot", &admin)
	wantCode(t, env, "0")
	var empty struct {
		Degraded bool `json:"degraded"`
		Net      struct {
			UpBps      *int64                    `json:"upBps"`
			DownBps    *int64                    `json:"downBps"`
			Interfaces []monsvc.NetInterfaceRate `json:"interfaces"`
		} `json:"net"`
	}
	if err := json.Unmarshal(env.Data, &empty); err != nil {
		t.Fatalf("decode: %v (data=%s)", err, env.Data)
	}
	if empty.Degraded || empty.Net.UpBps != nil || empty.Net.DownBps != nil ||
		empty.Net.Interfaces == nil || len(empty.Net.Interfaces) != 0 {
		t.Fatalf("空清单形态错位（interfaces 须为 [] 非 null）: %+v", empty.Net)
	}
}

// TestMonitoringHistoryNetworkUnchangedOverHTTP history network 仍为 2 条合计
// 序列（network_up / network_down）——分网卡历史不做（D-09④）。
func TestMonitoringHistoryNetworkUnchangedOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	fillLatestWithNICs(t, app.svc)
	app.svc.Buffer().AppendMinute(monsvc.MinuteEntry{
		TS:         time.Now().UTC().Truncate(time.Minute).Add(-time.Minute),
		NetUpBps:   int64ptr(700),
		NetDownBps: int64ptr(800),
	})
	env := get(t, app, "/monitoring/metrics/history?window=last_1h&dimension=network", &admin)
	wantCode(t, env, "0")
	var data struct {
		Series []struct {
			Key string `json:"key"`
		} `json:"series"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(data.Series) != 2 || data.Series[0].Key != "network_up" || data.Series[1].Key != "network_down" {
		t.Fatalf("network 序列 = %+v, want 2 条合计序列", data.Series)
	}
}
