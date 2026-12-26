package monitoring

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/notifyx"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storemon "github.com/dougong/dougong/backend/internal/store/monitoring"
)

// v15_test.go 覆盖 v0.8.1 B1 监控增量（api-monitoring.md v1.5）：历史落库 / 查询
// （缓冲优先 + 落库回落、长窗口降采样、分设备序列）、保留设置与清理、进程优先级、
// 通知渠道 CRUD / 字段矩阵 / 机密加密、测试消息、告警发送链路（路由 / 重试 / 记录）。

func newDBMonService(t *testing.T) (*Service, *sql.DB) {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	svc := NewServiceWithPrefs(storemon.NewPrefRepo(db))
	svc.SetDataDir(t.TempDir())
	return svc, db
}

func testActor() *authsvc.Identity {
	return &authsvc.Identity{Username: "admin", Role: authsvc.RoleAdmin}
}

func auditCount(t *testing.T, db *sql.DB, action string) int {
	t.Helper()
	rows, _, err := storeauth.NewAuditRepo(db).Search(context.Background(), storeauth.AuditCondition{Action: action}, 0, 100)
	if err != nil {
		t.Fatalf("audit search %s: %v", action, err)
	}
	return len(rows)
}

func ecSymbol(t *testing.T, err error) *errcode.Error {
	t.Helper()
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("err = %v (%T), want errcode.Error", err, err)
	}
	return ec
}

func fieldNames(ec *errcode.Error) []string {
	var out []string
	switch d := ec.Data().(type) {
	case errcode.ValidationData:
		for _, f := range d.Fields {
			out = append(out, f.Field)
		}
	case *errcode.ValidationData:
		if d != nil {
			for _, f := range d.Fields {
				out = append(out, f.Field)
			}
		}
	}
	return out
}

func hasField(ec *errcode.Error, name string) bool {
	for _, f := range fieldNames(ec) {
		if f == name {
			return true
		}
	}
	return false
}

func insertMinute(t *testing.T, svc *Service, ts time.Time, cpu *float64, perCore []float64) {
	t.Helper()
	row := storemon.MinuteRow{
		TS: ts, CPUTotal: cpu, CPUPerCore: perCore, MemUsedBytes: i64(400), MemTotalBytes: i64(1000),
		MemUsedPercent: f64(40), Load1: f64(1.5), Load5: f64(1), Load15: f64(0.5),
		DiskIOReadBps: i64(100), DiskIOWriteBps: i64(200), NetUpBps: i64(10), NetDownBps: i64(20),
		Mounts: []storemon.MinuteMount{{Mount: "/", TotalBytes: 1000, UsedBytes: 500}},
		Disks:  []storemon.MinuteDisk{{Device: "sda", ReadBps: 100, WriteBps: 200}},
		Nets:   []storemon.MinuteNet{{Interface: "eth0", UpBps: 10, DownBps: 20}},
	}
	if err := svc.history.WriteMinute(context.Background(), row); err != nil {
		t.Fatalf("insert minute %s: %v", ts, err)
	}
}

// ---- 历史查询：缓冲优先 + 落库回落、长窗口降采样、分设备 ----

func TestHistoryQueryWindowsAndDevices(t *testing.T) {
	svc, db := newDBMonService(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 20, 12, 0, 30, 0, time.UTC)
	svc.now = func() time.Time { return now }
	svc.buf.now = svc.now
	if err := svc.InitHistory(ctx); err != nil {
		t.Fatalf("init history: %v", err)
	}
	_ = db

	anchor := now.Truncate(time.Minute).Add(-time.Minute) // 11:59
	// 落库：今天 11:59、11:30（近 1h 内）与 10 天前、当前时间。
	insertMinute(t, svc, anchor, f64(50), []float64{40, 60})
	insertMinute(t, svc, anchor.Add(-29*time.Minute), f64(10), []float64{10, 10})
	old := now.Add(-10 * 24 * time.Hour).Truncate(time.Minute)
	insertMinute(t, svc, old, f64(90), []float64{80, 100})

	// 缓冲：只有 11:59 这一分钟（模拟刚重启后缓冲只覆盖近端）——11:30 必须回落落库（D-12）。
	svc.buf.AppendMinute(MinuteEntry{TS: anchor, CPUTotal: f64(55), CPUPerCore: []float64{45, 65},
		MemUsedPercent: f64(41), Load1: f64(1.6), Load5: f64(1.1), Load15: f64(0.6),
		DiskCapacity:  []DiskCapacityItem{{Mount: "/", TotalBytes: 1000, UsedBytes: 501}},
		DiskIOReadBps: i64(110), DiskIOWriteBps: i64(210), NetUpBps: i64(11), NetDownBps: i64(21)})

	// last_1h：60 个点；缓冲优先（11:59 = 55 而非落库的 50），未覆盖时段回落落库（11:30 = 10）。
	h, err := svc.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "cpu", Scope: "total"})
	if err != nil {
		t.Fatalf("last_1h: %v", err)
	}
	if h.Step != 60 || len(h.Series) != 1 || h.Series[0].Key != "cpu_total" || len(h.Series[0].Points) != 60 {
		t.Fatalf("last_1h shape: step=%d series=%d", h.Step, len(h.Series))
	}
	byTS := map[string]*float64{}
	for _, pt := range h.Series[0].Points {
		byTS[pt.TS] = pt.V
	}
	if v := byTS[formatTS(anchor)]; v == nil || *v != 55 {
		t.Fatalf("buffer-first at anchor = %v, want 55", v)
	}
	if v := byTS[formatTS(anchor.Add(-29*time.Minute))]; v == nil || *v != 10 {
		t.Fatalf("db fallback at -29m = %v, want 10", v)
	}
	if !h.Partial {
		t.Fatal("window with gaps must be partial")
	}
	if h.StartTime == nil || *h.StartTime != formatTS(anchor.Add(-29*time.Minute)) {
		t.Fatalf("startTime = %v", h.StartTime)
	}
	if h.DataStart == nil || *h.DataStart != formatTS(old) {
		t.Fatalf("dataStart = %v, want %s", h.DataStart, formatTS(old))
	}
	if h.From != formatTS(anchor.Add(-59*time.Minute)) || h.To != formatTS(anchor.Add(time.Minute)) {
		t.Fatalf("from/to = %s / %s", h.From, h.To)
	}

	// per_core：2 条序列，缓冲值优先。
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "cpu", Scope: "per_core"})
	if err != nil || len(h.Series) != 2 || h.Series[0].Key != "cpu_core_0" || h.Series[1].Key != "cpu_core_1" {
		t.Fatalf("per_core series = %+v err=%v", h, err)
	}
	lastPt := h.Series[1].Points[len(h.Series[1].Points)-1]
	if lastPt.TS != formatTS(anchor) || lastPt.V == nil || *lastPt.V != 65 {
		t.Fatalf("per_core buffer value = %+v", lastPt)
	}

	// disk：挂载点容量（末值）+ 合计 IO。
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "disk"})
	if err != nil {
		t.Fatalf("disk: %v", err)
	}
	keys := map[string]bool{}
	for _, sr := range h.Series {
		keys[sr.Key] = true
	}
	if !keys["disk_capacity:/"] || !keys["disk_io_read"] || !keys["disk_io_write"] {
		t.Fatalf("disk keys = %v", keys)
	}

	// network 带 device：读落库明细子表（network_up:eth0 / network_down:eth0）。
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "network", Device: "eth0"})
	if err != nil || len(h.Series) != 2 || h.Series[0].Key != "network_up:eth0" || h.Series[1].Key != "network_down:eth0" || h.Device != "eth0" {
		t.Fatalf("network device series = %+v err=%v", h, err)
	}
	found := false
	for _, pt := range h.Series[0].Points {
		if pt.TS == formatTS(anchor) && pt.V != nil && *pt.V == 10 {
			found = true
		}
	}
	if !found {
		t.Fatal("network_up:eth0 anchor value missing")
	}
	// disk 带 device。
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "disk", Device: "sda"})
	if err != nil || len(h.Series) != 2 || h.Series[0].Key != "disk_io_read:sda" || h.Series[1].Key != "disk_io_write:sda" {
		t.Fatalf("disk device series = %+v err=%v", h, err)
	}

	// 未知设备 → AUTH_012 field device；device 用于非 disk/network → MON_003。
	if _, err := svc.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "network", Device: "eth9"}); ecSymbol(t, err).Symbol() != "AUTH_012" || !hasField(ecSymbol(t, err), "device") {
		t.Fatalf("unknown device err = %v", err)
	}
	if _, err := svc.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "cpu", Device: "sda"}); ecSymbol(t, err).Symbol() != "MON_003" {
		t.Fatalf("device on cpu err = %v", err)
	}

	// last_7d：只读落库、step=300（7 天 = 2016 个桶）；10 天前的旧行不在窗口内。
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_7d", Dimension: "cpu"})
	if err != nil || h.Step != 300 || len(h.Series) != 1 || len(h.Series[0].Points) != 7*24*12 {
		t.Fatalf("last_7d shape step=%d series=%d err=%v", h.Step, len(h.Series), err)
	}
	if h.StartTime == nil {
		t.Fatal("last_7d startTime nil")
	}
	// 10 天前的数据在 last_30d 内（step=1800，30 天 = 1440 个桶）。
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_30d", Dimension: "cpu"})
	if err != nil || h.Step != 1800 || len(h.Series[0].Points) != 1440 {
		t.Fatalf("last_30d shape step=%d points=%d err=%v", h.Step, len(h.Series[0].Points), err)
	}
	oldTS := formatTS(old.Truncate(30 * time.Minute))
	hit := false
	for _, pt := range h.Series[0].Points {
		if pt.TS == oldTS && pt.V != nil {
			hit = true
		}
	}
	if !hit {
		t.Fatalf("10-day-old bucket %s missing in last_30d", oldTS)
	}
	// per_core 长窗口：分核原始行在服务侧按桶聚合。
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_7d", Dimension: "cpu", Scope: "per_core"})
	if err != nil || len(h.Series) != 2 {
		t.Fatalf("last_7d per_core = %+v err=%v", h, err)
	}

	// last_custom：from/to（ISO-8601）；步长按跨度选档。
	from := now.Add(-48 * time.Hour).Format(time.RFC3339)
	to := now.Format(time.RFC3339)
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_custom", Dimension: "memory", From: from, To: to})
	if err != nil || h.Step != 300 || len(h.Series) != 1 || h.Series[0].Key != "memory_used" {
		t.Fatalf("custom 48h = %+v err=%v", h, err)
	}
	// 跨度上限 = min(保留天数, 365 天)：默认保留 30 天时 100 天跨度被拒（MON_001 field to）。
	if ec := ecSymbol(t, func() error {
		_, e := svc.QueryHistory(ctx, HistoryParams{Window: "last_custom", Dimension: "load", From: now.Add(-100 * 24 * time.Hour).Format(time.RFC3339), To: to})
		return e
	}()); ec.Symbol() != "MON_001" || !hasField(ec, "to") {
		t.Fatalf("100d span over 30d retention err = %v", ec)
	}
	// 保留 365 天后：100 天跨度 → step=21600；超过 365 天 → MON_001 field to。
	if _, err := svc.UpdateRetention(ctx, testActor(), RetentionUpdateBody{RetentionDays: f64(365)}); err != nil {
		t.Fatalf("raise retention: %v", err)
	}
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_custom", Dimension: "load", From: now.Add(-80 * 24 * time.Hour).Format(time.RFC3339), To: to})
	if err != nil || h.Step != 21600 || len(h.Series) != 3 {
		var step, n int
		if h != nil {
			step, n = h.Step, len(h.Series)
		}
		t.Fatalf("custom 80d step=%d series=%d err=%v", step, n, err)
	}
	h, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_custom", Dimension: "load", From: now.Add(-100 * 24 * time.Hour).Format(time.RFC3339), To: to})
	if err != nil || h == nil || h.Step != 86400 || len(h.Series) != 3 {
		t.Fatalf("custom 100d = %+v err=%v", h, err)
	}
	_, err = svc.QueryHistory(ctx, HistoryParams{Window: "last_custom", Dimension: "load", From: now.Add(-400 * 24 * time.Hour).Format(time.RFC3339), To: to})
	if ec := ecSymbol(t, err); ec.Symbol() != "MON_001" || !hasField(ec, "to") {
		t.Fatalf("custom over-limit err = %v", err)
	}
	// 缺失 from / from ≥ to → MON_001 字段级。
	if ec := ecSymbol(t, func() error {
		_, e := svc.QueryHistory(ctx, HistoryParams{Window: "last_custom", Dimension: "load", To: to})
		return e
	}()); ec.Symbol() != "MON_001" || !hasField(ec, "from") {
		t.Fatalf("custom missing from err = %v", ec)
	}
	if ec := ecSymbol(t, func() error {
		_, e := svc.QueryHistory(ctx, HistoryParams{Window: "last_custom", Dimension: "load", From: to, To: to})
		return e
	}()); ec.Symbol() != "MON_001" || !hasField(ec, "to") {
		t.Fatalf("custom from>=to err = %v", ec)
	}

	// 参数校验：MON_001 / MON_002 / MON_003。
	if _, err := svc.QueryHistory(ctx, HistoryParams{Window: "last_5m", Dimension: "cpu"}); ecSymbol(t, err).Symbol() != "MON_001" {
		t.Fatalf("bad window = %v", err)
	}
	if _, err := svc.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "net"}); ecSymbol(t, err).Symbol() != "MON_002" {
		t.Fatalf("bad dim = %v", err)
	}
	if _, err := svc.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "memory", Scope: "total"}); ecSymbol(t, err).Symbol() != "MON_003" {
		t.Fatalf("scope on memory = %v", err)
	}

	// 空数据：series=[] + startTime=null + partial=false + code=0（D-07）。
	empty := NewService()
	empty.now = func() time.Time { return now }
	empty.buf.now = empty.now
	h, err = empty.QueryHistory(ctx, HistoryParams{Window: "last_1h", Dimension: "cpu"})
	if err != nil || len(h.Series) != 0 || h.StartTime != nil || h.Partial || h.Step != 60 {
		t.Fatalf("empty window = %+v err=%v", h, err)
	}
	h, err = empty.QueryHistory(ctx, HistoryParams{Window: "last_7d", Dimension: "cpu"})
	if err != nil || len(h.Series) != 0 || h.StartTime != nil || h.Partial || h.Step != 300 || h.DataStart != nil {
		t.Fatalf("empty long window = %+v err=%v", h, err)
	}
}

// ---- 写入器 / 保留设置 / 清理 ----

func TestHistoryWriterRetentionAndCleanup(t *testing.T) {
	svc, db := newDBMonService(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	if err := svc.InitHistory(ctx); err != nil {
		t.Fatalf("init: %v", err)
	}
	// EnsureSingleton 幂等：重复 InitHistory 不报错、不重复插行。
	if err := svc.InitHistory(ctx); err != nil {
		t.Fatalf("init again: %v", err)
	}

	// 写入器：入队 → 后台单写者落库（主表 + 明细）。
	wctx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- svc.RunHistoryWriter(wctx) }()
	ts := now.Add(-5 * time.Minute).Truncate(time.Minute)
	svc.enqueueMinute(MinuteEntry{
		TS: ts, CPUTotal: f64(42), CPUPerCore: []float64{41, 43}, MemUsedPercent: f64(50),
		MemUsedBytes: u64(500), MemTotalBytes: u64(1000), DiskCapacity: []DiskCapacityItem{{Mount: "/", TotalBytes: 10, UsedBytes: 5}},
		DiskIO: []DiskIORate{{Name: "sda", ReadBps: i64(1), WriteBps: i64(2)}}, NetRates: []NetInterfaceRate{{Name: "eth0", UpBps: i64(3), DownBps: i64(4)}},
	})
	deadline := time.Now().Add(3 * time.Second)
	for {
		e, _ := svc.history.Earliest(ctx)
		if e != nil && e.Equal(ts) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("history writer did not persist the enqueued minute")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("writer exit: %v", err)
	}

	// 保留设置 GET：默认 30 天 + 最早时间 + 设备清单（W-01）。
	rd, err := svc.GetRetention(ctx)
	if err != nil || rd.RetentionDays != 30 || rd.EarliestTs == nil || *rd.EarliestTs != formatTS(ts) ||
		len(rd.Devices.Disk) != 1 || rd.Devices.Disk[0] != "sda" || len(rd.Devices.Net) != 1 || rd.Devices.Net[0] != "eth0" || rd.LastCleanupAt != nil {
		t.Fatalf("retention = %+v err=%v", rd, err)
	}

	// 修改保留天数：字段校验（非整数 / 越界 / 缺失）→ AUTH_012 field retentionDays。
	for _, bad := range []*float64{nil, f64(6), f64(366), f64(30.5)} {
		_, err := svc.UpdateRetention(ctx, testActor(), RetentionUpdateBody{RetentionDays: bad})
		if ec := ecSymbol(t, err); ec.Symbol() != "AUTH_012" || !hasField(ec, "retentionDays") {
			t.Fatalf("bad retention %v err = %v", bad, ec)
		}
	}
	// 同值（30）→ 无操作成功、不写审计。
	if d, err := svc.UpdateRetention(ctx, testActor(), RetentionUpdateBody{RetentionDays: f64(30)}); err != nil || d.RetentionDays != 30 {
		t.Fatalf("same-value update = %+v %v", d, err)
	}
	if n := auditCount(t, db, "monitoring_retention_changed"); n != 0 {
		t.Fatalf("same-value update wrote audit: %d", n)
	}
	// 改为 7 天：写库 + 审计 detail {from:30,to:7}。
	d, err := svc.UpdateRetention(ctx, testActor(), RetentionUpdateBody{RetentionDays: f64(7)})
	if err != nil || d.RetentionDays != 7 {
		t.Fatalf("update 7 = %+v %v", d, err)
	}
	if n := auditCount(t, db, "monitoring_retention_changed"); n != 1 {
		t.Fatalf("monitoring_retention_changed rows = %d, want 1", n)
	}
	if rd, _ := svc.GetRetention(ctx); rd.RetentionDays != 7 {
		t.Fatalf("retention after update = %d", rd.RetentionDays)
	}

	// 清理：8 天前的分钟被删（保留 7 天）、6 天前保留；写回 lastCleanupAt / info；30 天前发送记录同调度清理。
	oldTS := now.Add(-8 * 24 * time.Hour).Truncate(time.Minute)
	freshTS := now.Add(-6 * 24 * time.Hour).Truncate(time.Minute)
	insertMinute(t, svc, oldTS, f64(1), nil)
	insertMinute(t, svc, freshTS, f64(2), nil)
	if _, err := svc.notifyLogs.Append(ctx, storemon.NotifyLog{Kind: "test", ChannelID: 1, ChannelName: "c", ChannelType: "webhook", Status: "success", Attempts: 1, DurationMs: 1, CreatedAt: now.Add(-31 * 24 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.notifyLogs.Append(ctx, storemon.NotifyLog{Kind: "test", ChannelID: 1, ChannelName: "c", ChannelType: "webhook", Status: "success", Attempts: 1, DurationMs: 1, CreatedAt: now.Add(-29 * 24 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	deleted, err := svc.cleanupHistoryOnce(ctx)
	if err != nil || deleted != 1 { // 仅 8 天前一行超期；6 天前与 now-5m 均在 7 天保留期内
		t.Fatalf("cleanup deleted=%d err=%v", deleted, err)
	}
	if e, _ := svc.history.Earliest(ctx); e == nil || !e.Equal(freshTS) {
		t.Fatalf("earliest after cleanup = %v, want %s", e, formatTS(freshTS))
	}
	rd, _ = svc.GetRetention(ctx)
	if rd.LastCleanupAt == nil || *rd.LastCleanupAt != formatTS(now) {
		t.Fatalf("lastCleanupAt = %v", rd.LastCleanupAt)
	}
	info, ok := rd.LastCleanupInfo.(map[string]any)
	if !ok || info["deletedRows"] != float64(1) {
		t.Fatalf("lastCleanupInfo = %#v", rd.LastCleanupInfo)
	}
	if _, total, _ := svc.notifyLogs.Search(ctx, storemon.NotifyLogFilter{}, 0, 10); total != 1 {
		t.Fatalf("notify logs after scheduled purge = %d, want 1", total)
	}
	// 治理动作不写审计：retention_changed 仍只有 1 条。
	if n := auditCount(t, db, "monitoring_retention_changed"); n != 1 {
		t.Fatalf("cleanup wrote audit: %d", n)
	}

	// 启动补跑：距上次清理超过 24 小时 → RunHistoryMaintenance 启动即清理一次。
	svc.now = func() time.Time { return now.Add(48 * time.Hour) }
	svc.buf.now = svc.now
	mctx, mcancel := context.WithCancel(ctx)
	mdone := make(chan error, 1)
	go func() { mdone <- svc.RunHistoryMaintenance(mctx) }()
	deadline = time.Now().Add(3 * time.Second)
	for {
		r2, _ := svc.GetRetention(ctx)
		if r2.LastCleanupAt != nil && *r2.LastCleanupAt == formatTS(now.Add(48*time.Hour)) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("maintenance did not run the overdue cleanup on startup")
		}
		time.Sleep(10 * time.Millisecond)
	}
	mcancel()
	if err := <-mdone; err != nil {
		t.Fatalf("maintenance exit: %v", err)
	}
}

// ---- 进程优先级（D-14）----

type fakePrioritySetter struct {
	mu    sync.Mutex
	pid   int32
	nice  int
	calls int
	fail  error
}

func (f *fakePrioritySetter) SetPriority(pid int32, nice int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.pid, f.nice = pid, nice
	return f.fail
}

func TestProcessPriority(t *testing.T) {
	svc, db := newDBMonService(t)
	ctx := context.Background()
	setter := &fakePrioritySetter{}
	svc.SetPrioritySetter(setter)
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	niceVal := int32(5)
	svc.buf.SetLatest(Sample{TS: now, ProcessesOK: true, Processes: []ProcessInfo{
		{PID: 4321, Name: "worker", Nice: &niceVal, CanSetPriority: true, CanKill: true},
	}})

	// 字段校验：pid 缺失 / nice 越界或非整数 → AUTH_012 逐字段。
	if ec := ecSymbol(t, func() error {
		_, e := svc.SetProcessPriority(ctx, testActor(), PriorityBody{Nice: f64(5)})
		return e
	}()); ec.Symbol() != "AUTH_012" || !hasField(ec, "pid") {
		t.Fatalf("missing pid err = %v", ec)
	}
	for _, bad := range []*float64{nil, f64(20), f64(-21), f64(1.5)} {
		_, err := svc.SetProcessPriority(ctx, testActor(), PriorityBody{PID: f64(4321), Nice: bad})
		if ec := ecSymbol(t, err); ec.Symbol() != "AUTH_012" || !hasField(ec, "nice") {
			t.Fatalf("bad nice %v err = %v", bad, ec)
		}
	}
	if setter.calls != 0 {
		t.Fatal("validation failure must not call setter")
	}

	// 拒绝：pid ≤ 1（pid_too_small）与面板自身（panel_self）→ MON_012 + 失败审计。
	ec := ecSymbol(t, func() error {
		_, e := svc.SetProcessPriority(ctx, testActor(), PriorityBody{PID: f64(1), Nice: f64(5)})
		return e
	}())
	if ec.Symbol() != "MON_012" || ec.Data().(map[string]any)["reason"] != "pid_too_small" {
		t.Fatalf("pid=1 err = %v data=%v", ec, ec.Data())
	}
	ec = ecSymbol(t, func() error {
		_, e := svc.SetProcessPriority(ctx, testActor(), PriorityBody{PID: f64(float64(os.Getpid())), Nice: f64(5)})
		return e
	}())
	if ec.Symbol() != "MON_012" || ec.Data().(map[string]any)["reason"] != "panel_self" {
		t.Fatalf("panel self err = %v data=%v", ec, ec.Data())
	}
	if n := auditCount(t, db, "process_priority_changed"); n != 2 {
		t.Fatalf("rejected audits = %d, want 2", n)
	}

	// 系统拒绝（非 root 调小 nice）→ MON_013 data.reason 为错误摘要 + 失败审计。
	setter.fail = errors.New("operation not permitted")
	ec = ecSymbol(t, func() error {
		_, e := svc.SetProcessPriority(ctx, testActor(), PriorityBody{PID: f64(4321), Nice: f64(0)})
		return e
	}())
	if ec.Symbol() != "MON_013" || !strings.Contains(ec.Data().(map[string]any)["reason"].(string), "operation not permitted") {
		t.Fatalf("setter failure err = %v data=%v", ec, ec.Data())
	}
	if n := auditCount(t, db, "process_priority_changed"); n != 3 {
		t.Fatalf("failure audits = %d, want 3", n)
	}

	// 成功：data={pid, nice, niceBefore}（niceBefore 取自 TOP 清单）；审计成功。
	setter.fail = nil
	d, err := svc.SetProcessPriority(ctx, testActor(), PriorityBody{PID: f64(4321), Nice: f64(10)})
	if err != nil {
		t.Fatalf("success: %v", err)
	}
	if d.PID != 4321 || d.Nice != 10 || d.NiceBefore == nil || *d.NiceBefore != 5 {
		t.Fatalf("priority data = %+v", d)
	}
	if setter.pid != 4321 || setter.nice != 10 {
		t.Fatalf("setter got pid=%d nice=%d", setter.pid, setter.nice)
	}
	if n := auditCount(t, db, "process_priority_changed"); n != 4 {
		t.Fatalf("success audits = %d, want 4", n)
	}
	// 不在 TOP 清单的 pid：niceBefore=null。
	d, err = svc.SetProcessPriority(ctx, testActor(), PriorityBody{PID: f64(9999), Nice: f64(-5)})
	if err != nil || d.NiceBefore != nil || d.Nice != -5 {
		t.Fatalf("unknown pid = %+v err=%v", d, err)
	}

	// 快照 / TOP 的 processes 条目携带 additive 字段 nice / canSetPriority / canKill。
	snap, err := svc.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(snap.Processes)
	for _, field := range []string{`"nice":5`, `"canSetPriority":true`, `"canKill":true`} {
		if !strings.Contains(string(raw), field) {
			t.Fatalf("snapshot processes missing %s: %s", field, raw)
		}
	}
	top, err := svc.TopProcesses(ctx)
	if err != nil || len(top.Processes) != 1 || top.Processes[0].Nice == nil || *top.Processes[0].Nice != 5 {
		t.Fatalf("top = %+v err=%v", top, err)
	}
}

// ---- 通知渠道 CRUD / 字段矩阵 / 机密加密 ----

func createRuleForTest(t *testing.T, svc *Service, metric string, threshold float64, minutes int) int64 {
	t.Helper()
	row, err := svc.CreateAlertRule(context.Background(), testActor(), AlertRuleBody{
		Metric: metric, Threshold: f64(threshold), DurationMinutes: f64(float64(minutes)),
	})
	if err != nil {
		t.Fatalf("create rule: %v", err)
	}
	return row.ID
}

func rawMap(t *testing.T, js string) map[string]json.RawMessage {
	t.Helper()
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(js), &m); err != nil {
		t.Fatalf("unmarshal %s: %v", js, err)
	}
	return m
}

func TestNotifyChannelsCRUDAndValidation(t *testing.T) {
	svc, db := newDBMonService(t)
	ctx := context.Background()
	actor := testActor()
	ruleID := createRuleForTest(t, svc, "cpu", 90, 5)

	smtpCfg := `{"host":"smtp.example.com","port":587,"encryption":"starttls","username":"bot","from":"bot@example.com","recipients":["ops@example.com"]}`
	smtpSec := `{"password":"smtp-pass-value"}`

	// 校验：name 空 / type 非法 → AUTH_012 字段级。
	if ec := ecSymbol(t, func() error {
		_, e := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{Name: " ", Type: "smtp"})
		return e
	}()); ec.Symbol() != "AUTH_012" || !hasField(ec, "name") {
		t.Fatalf("empty name err = %v", ec)
	}
	if ec := ecSymbol(t, func() error {
		_, e := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{Name: "x", Type: "slack"})
		return e
	}()); ec.Symbol() != "AUTH_012" || !hasField(ec, "type") {
		t.Fatalf("bad type err = %v", ec)
	}
	// 字段矩阵：smtp 缺 host/port/password/recipients 等 → 一次看全。
	ec := ecSymbol(t, func() error {
		_, e := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{
			Name: "bad-smtp", Type: "smtp", Config: rawMap(t, `{"port":0,"recipients":["not-an-email"]}`), Secret: map[string]json.RawMessage{},
		})
		return e
	}())
	if ec.Symbol() != "AUTH_012" {
		t.Fatalf("bad smtp err = %v", ec)
	}
	for _, f := range []string{"config.host", "config.port", "config.username", "config.from", "secret.password"} {
		if !hasField(ec, f) {
			t.Fatalf("missing field %s in %v", f, fieldNames(ec))
		}
	}
	// webhook：http 地址拒绝（仅 https）；空白 method 默认 POST。
	ec = ecSymbol(t, func() error {
		_, e := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{
			Name: "http-hook", Type: "webhook", Config: rawMap(t, `{"url":"http://hook.example.com/x"}`),
		})
		return e
	}())
	if ec.Symbol() != "AUTH_012" || !hasField(ec, "config.url") {
		t.Fatalf("http webhook err = %v", ec)
	}
	// wecom / telegram 必填项。
	if ec := ecSymbol(t, func() error {
		_, e := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{Name: "wc", Type: "wecom", Config: rawMap(t, `{}`), Secret: rawMap(t, `{"webhookUrl":"http://qyapi.example.com/x"}`)})
		return e
	}()); ec.Symbol() != "AUTH_012" || !hasField(ec, "secret.webhookUrl") {
		t.Fatalf("wecom bad url err = %v", ec)
	}
	if ec := ecSymbol(t, func() error {
		_, e := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{Name: "tg", Type: "telegram", Config: rawMap(t, `{}`), Secret: rawMap(t, `{}`)})
		return e
	}()); ec.Symbol() != "AUTH_012" || !hasField(ec, "config.chatId") || !hasField(ec, "secret.botToken") {
		t.Fatalf("telegram missing err = %v (%v)", ec, fieldNames(ec))
	}
	// ruleIds 引用不存在 → AUTH_012 field ruleIds。
	badRule := int64(999)
	if ec := ecSymbol(t, func() error {
		_, e := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{
			Name: "smtp-ops", Type: "smtp", RuleIDs: &[]int64{badRule},
			Config: rawMap(t, smtpCfg), Secret: rawMap(t, smtpSec),
		})
		return e
	}()); ec.Symbol() != "AUTH_012" || !hasField(ec, "ruleIds") {
		t.Fatalf("bad ruleIds err = %v", ec)
	}

	// 创建 smtp 渠道成功：{id} + 审计；密文落库不含明文；任何读接口不回显机密。
	created, err := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{
		Name: "smtp-ops", Type: "smtp", RuleIDs: &[]int64{ruleID},
		Config: rawMap(t, smtpCfg), Secret: rawMap(t, smtpSec),
	})
	if err != nil || created.ID <= 0 {
		t.Fatalf("create smtp = %+v err=%v", created, err)
	}
	var cipher []byte
	if err := db.QueryRow(`SELECT secret_cipher FROM monitoring_notify_channel WHERE id = ?`, created.ID).Scan(&cipher); err != nil {
		t.Fatal(err)
	}
	if len(cipher) == 0 || strings.Contains(string(cipher), "smtp-pass-value") {
		t.Fatalf("secret_cipher must be encrypted blob, got %q", cipher)
	}
	item, err := svc.GetNotifyChannel(ctx, created.ID)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if item.Name != "smtp-ops" || item.Type != "smtp" || !item.Enabled || !item.NotifyRecover || !item.SecretSet ||
		len(item.RuleIDs) != 1 || item.RuleIDs[0] != ruleID || item.Config["host"] != "smtp.example.com" || item.Config["port"] != float64(587) {
		t.Fatalf("detail item = %+v", item)
	}
	raw, _ := json.Marshal(item)
	if strings.Contains(string(raw), "smtp-pass-value") || strings.Contains(string(raw), "password") || strings.Contains(string(raw), "secretCipher") {
		t.Fatalf("detail leaked secret: %s", raw)
	}
	if n := auditCount(t, db, "notify_channel_create"); n != 1 {
		t.Fatalf("notify_channel_create audits = %d", n)
	}
	// 名称唯一（MON_011）。
	if ec := ecSymbol(t, func() error {
		_, e := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{Name: "smtp-ops", Type: "webhook", Config: rawMap(t, `{"url":"https://hook.example.com/x"}`)})
		return e
	}()); ec.Symbol() != "MON_011" {
		t.Fatalf("duplicate name err = %v", ec)
	}

	// 其余类型：webhook（GET + headers 机密）、dingtalk（带签名密钥）、feishu、telegram、wecom。
	mk := func(name, typ, cfg, sec string) int64 {
		t.Helper()
		body := NotifyChannelBody{Name: name, Type: typ, Config: rawMap(t, cfg)}
		if sec != "" {
			body.Secret = rawMap(t, sec)
		}
		res, err := svc.CreateNotifyChannel(ctx, actor, body)
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		return res.ID
	}
	hookID := mk("hook", "webhook", `{"url":"https://hook.example.com/x","method":"get"}`, `{"headers":{"Authorization":"Bearer hook-token-value"}}`)
	if it, _ := svc.GetNotifyChannel(ctx, hookID); it.Config["method"] != "GET" || it.Config["url"] != "https://hook.example.com/x" || !it.SecretSet {
		t.Fatalf("webhook item = %+v", it)
	}
	mk("dd", "dingtalk", `{}`, `{"webhookUrl":"https://oapi.dingtalk.example.com/robot/send?access_token=abc","signSecret":"ding-sign"}`)
	mk("fs", "feishu", `{}`, `{"webhookUrl":"https://open.feishu.example.com/open-apis/bot/v2/hook/abc"}`)
	mk("wc", "wecom", `{}`, `{"webhookUrl":"https://qyapi.weixin.example.com/cgi-bin/webhook/send?key=abc"}`)
	tgID := mk("tg", "telegram", `{"chatId":"-100123"}`, `{"botToken":"123:tg-token-value"}`)
	if lst, err := svc.ListNotifyChannels(ctx); err != nil || len(lst.Items) != 6 {
		t.Fatalf("list = %+v err=%v", lst, err)
	}
	// 渠道上限 10（MON_010）。
	for i := 0; i < 4; i++ {
		mk("extra-"+strconv.Itoa(i), "webhook", `{"url":"https://hook.example.com/e"}`, "")
	}
	if ec := ecSymbol(t, func() error {
		_, e := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{Name: "eleventh", Type: "webhook", Config: rawMap(t, `{"url":"https://hook.example.com/e"}`)})
		return e
	}()); ec.Symbol() != "MON_010" {
		t.Fatalf("11th channel err = %v", ec)
	}

	// 更新：不存在 → MON_009；secret 留空保持原密文；新机密整体替换；名称冲突 → MON_011。
	if _, err := svc.UpdateNotifyChannel(ctx, actor, NotifyChannelBody{ChannelID: 9999, Name: "x"}); ecSymbol(t, err).Symbol() != "MON_009" {
		t.Fatalf("update missing err = %v", err)
	}
	if _, err := svc.GetNotifyChannel(ctx, 0); ecSymbol(t, err).Symbol() != "AUTH_012" {
		t.Fatalf("detail bad id err = %v", err)
	}
	var cipherBefore []byte
	_ = db.QueryRow(`SELECT secret_cipher FROM monitoring_notify_channel WHERE id = ?`, tgID).Scan(&cipherBefore)
	upd, err := svc.UpdateNotifyChannel(ctx, actor, NotifyChannelBody{
		ChannelID: tgID, Name: "tg-renamed", Enabled: boolPtr(false),
		Config: rawMap(t, `{"chatId":"-100456"}`),
	})
	if err != nil || upd.ChannelID != tgID {
		t.Fatalf("update keep secret = %+v err=%v", upd, err)
	}
	it, _ := svc.GetNotifyChannel(ctx, tgID)
	if it.Name != "tg-renamed" || it.Enabled || it.Config["chatId"] != "-100456" || !it.SecretSet {
		t.Fatalf("after keep-secret update = %+v", it)
	}
	var cipherAfter []byte
	_ = db.QueryRow(`SELECT secret_cipher FROM monitoring_notify_channel WHERE id = ?`, tgID).Scan(&cipherAfter)
	if string(cipherBefore) != string(cipherAfter) {
		t.Fatal("empty secret on update must keep the existing cipher")
	}
	if _, err := svc.UpdateNotifyChannel(ctx, actor, NotifyChannelBody{
		ChannelID: tgID, Name: "tg-renamed", Config: rawMap(t, `{"chatId":"-100456"}`),
		Secret: rawMap(t, `{"botToken":"999:new-token-value"}`),
	}); err != nil {
		t.Fatalf("update replace secret: %v", err)
	}
	_ = db.QueryRow(`SELECT secret_cipher FROM monitoring_notify_channel WHERE id = ?`, tgID).Scan(&cipherAfter)
	if string(cipherBefore) == string(cipherAfter) {
		t.Fatal("non-empty secret on update must replace the cipher")
	}
	if plain, err := svc.vault.Open(cipherAfter); err != nil || !strings.Contains(string(plain), "999:new-token-value") {
		t.Fatalf("replaced secret plain = %q err=%v", plain, err)
	}
	if ec := ecSymbol(t, func() error {
		_, e := svc.UpdateNotifyChannel(ctx, actor, NotifyChannelBody{ChannelID: tgID, Name: "hook", Config: rawMap(t, `{"chatId":"-100456"}`)})
		return e
	}()); ec.Symbol() != "MON_011" {
		t.Fatalf("update name clash err = %v", ec)
	}
	if n := auditCount(t, db, "notify_channel_update"); n != 2 {
		t.Fatalf("notify_channel_update audits = %d, want 2", n)
	}

	// 删除：不存在 → MON_009；删除成功 → 审计；发送记录不级联（见发送链路用例）。
	if _, err := svc.DeleteNotifyChannel(ctx, actor, 9999); ecSymbol(t, err).Symbol() != "MON_009" {
		t.Fatalf("delete missing err = %v", err)
	}
	if _, err := svc.DeleteNotifyChannel(ctx, actor, hookID); err != nil {
		t.Fatalf("delete hook: %v", err)
	}
	if n := auditCount(t, db, "notify_channel_delete"); n != 1 {
		t.Fatalf("notify_channel_delete audits = %d", n)
	}
	if _, err := svc.GetNotifyChannel(ctx, hookID); ecSymbol(t, err).Symbol() != "MON_009" {
		t.Fatalf("get deleted err = %v", err)
	}

	// 规则删除编排（I-10）：删除规则同事务从渠道 rule_ids 移除该标识。
	if err := svc.DeleteAlertRule(ctx, actor, ruleID); err != nil {
		t.Fatalf("delete rule: %v", err)
	}
	if it, _ := svc.GetNotifyChannel(ctx, created.ID); len(it.RuleIDs) != 0 {
		t.Fatalf("channel rule_ids after rule delete = %+v", it.RuleIDs)
	}
}

func boolPtr(b bool) *bool { return &b }

// ---- 测试消息与告警发送链路 ----

type sentCall struct {
	typ string
	msg notifyx.Message
}

type fakeNotifier struct {
	mu      sync.Mutex
	calls   []sentCall
	results map[string]struct {
		status int
		err    error
	}
}

func (f *fakeNotifier) Send(_ context.Context, ch notifyx.Channel, msg notifyx.Message) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, sentCall{typ: ch.Type, msg: msg})
	if r, ok := f.results[ch.Type]; ok {
		return r.status, r.err
	}
	return 200, nil
}

func (f *fakeNotifier) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func (f *fakeNotifier) callsOf(typ string) []sentCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []sentCall
	for _, c := range f.calls {
		if c.typ == typ {
			out = append(out, c)
		}
	}
	return out
}

func waitNotifyLogs(t *testing.T, svc *Service, want int64) *NotifyLogListData {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, err := svc.ListNotifyLogs(context.Background(), NotifyLogQuery{PageSize: 100})
		if err != nil {
			t.Fatalf("list notify logs: %v", err)
		}
		if data.Total >= want {
			return data
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %d notify logs (have %d)", want, data.Total)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestNotifyTestMessageAndDispatch(t *testing.T) {
	svc, db := newDBMonService(t)
	ctx := context.Background()
	actor := testActor()
	fake := &fakeNotifier{results: map[string]struct {
		status int
		err    error
	}{
		"telegram": {status: 500, err: errors.New("telegram: ok=false Bot was blocked")},
		"wecom":    {status: 200, err: nil},
	}}
	svc.SetNotifier(fake)
	svc.notifyRetry = []time.Duration{time.Millisecond, time.Millisecond}
	svc.notifyTimeout = 2 * time.Second
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	svc.buf.now = svc.now

	// 测试消息：成功（webhook）→ 记录 kind=test attempts=1 + 审计 success。
	body := NotifyChannelBody{Name: "hook", Type: "webhook", Config: rawMap(t, `{"url":"https://hook.example.com/x"}`), Secret: rawMap(t, `{"headers":{"X-Token":"t"}}`)}
	hookRes, err := svc.CreateNotifyChannel(ctx, actor, body)
	if err != nil {
		t.Fatal(err)
	}
	td, err := svc.TestNotifyChannel(ctx, actor, hookRes.ID)
	if err != nil || !td.Success || td.HTTPStatus == nil || *td.HTTPStatus != 200 || td.Error != nil || td.DurationMs < 0 {
		t.Fatalf("test success = %+v err=%v", td, err)
	}
	if calls := fake.callsOf("webhook"); len(calls) != 1 || calls[0].msg.Kind != "test" || !strings.Contains(calls[0].msg.Text, "测试通知") {
		t.Fatalf("webhook test call = %+v", calls)
	}
	if n := auditCount(t, db, "notify_channel_test"); n != 1 {
		t.Fatalf("notify_channel_test audits = %d", n)
	}
	// 测试消息：失败（telegram 返回 500）→ success=false + httpStatus + error + 记录 failure。
	tgRes, err := svc.CreateNotifyChannel(ctx, actor, NotifyChannelBody{Name: "tg", Type: "telegram", Config: rawMap(t, `{"chatId":"1"}`), Secret: rawMap(t, `{"botToken":"1:t"}`)})
	if err != nil {
		t.Fatal(err)
	}
	td, err = svc.TestNotifyChannel(ctx, actor, tgRes.ID)
	if err != nil || td.Success || td.HTTPStatus == nil || *td.HTTPStatus != 500 || td.Error == nil || !strings.Contains(*td.Error, "blocked") {
		t.Fatalf("test failure = %+v err=%v", td, err)
	}
	if n := auditCount(t, db, "notify_channel_test"); n != 2 {
		t.Fatalf("notify_channel_test audits = %d, want 2", n)
	}
	// 测试消息：机密无法解密 → success=false、error=「机密无法读取，请重新填写」，同样写记录。
	if _, err := db.Exec(`UPDATE monitoring_notify_channel SET secret_cipher = ? WHERE id = ?`, []byte{1, 2, 3, 4}, tgRes.ID); err != nil {
		t.Fatal(err)
	}
	td, err = svc.TestNotifyChannel(ctx, actor, tgRes.ID)
	if err != nil || td.Success || td.Error == nil || *td.Error != "机密无法读取，请重新填写" {
		t.Fatalf("test undecryptable = %+v err=%v", td, err)
	}
	if _, err := svc.TestNotifyChannel(ctx, actor, 9999); ecSymbol(t, err).Symbol() != "MON_009" {
		t.Fatalf("test missing channel err = %v", err)
	}
	logs := waitNotifyLogs(t, svc, 3)
	if logs.Total != 3 {
		t.Fatalf("test logs total = %d, want 3", logs.Total)
	}
	if it := logs.Items[0]; it.Kind != "test" || it.ChannelID != tgRes.ID || it.Status != "failure" || it.Attempts != 1 || it.RuleID != nil || it.ErrorSummary == nil {
		t.Fatalf("latest test log = %+v", it)
	}
	// 删除渠道后：发送记录不级联，channelDeleted 读时派生为 true。
	if _, err := svc.DeleteNotifyChannel(ctx, actor, hookRes.ID); err != nil {
		t.Fatal(err)
	}
	logs, _ = svc.ListNotifyLogs(ctx, NotifyLogQuery{ChannelID: hookRes.ID})
	if logs.Total != 1 || !logs.Items[0].ChannelDeleted || logs.Items[0].ChannelName != "hook" {
		t.Fatalf("logs after channel delete = %+v", logs)
	}
	// 列表参数校验：枚举 / 时间格式非法 → AUTH_012 字段级。
	if ec := ecSymbol(t, func() error { _, e := svc.ListNotifyLogs(ctx, NotifyLogQuery{Status: "ok"}); return e }()); ec.Symbol() != "AUTH_012" || !hasField(ec, "status") {
		t.Fatalf("bad status err = %v", ec)
	}
	if ec := ecSymbol(t, func() error { _, e := svc.ListNotifyLogs(ctx, NotifyLogQuery{Kind: "x"}); return e }()); ec.Symbol() != "AUTH_012" || !hasField(ec, "kind") {
		t.Fatalf("bad kind err = %v", ec)
	}
	if ec := ecSymbol(t, func() error { _, e := svc.ListNotifyLogs(ctx, NotifyLogQuery{From: "yesterday"}); return e }()); ec.Symbol() != "AUTH_012" || !hasField(ec, "from") {
		t.Fatalf("bad from err = %v", ec)
	}

	// ---- 告警发送链路（D-16）----
	// 清理旧数据：重建干净库内通知环境（渠道 A 成功 / B 重试 3 次失败 / C 绑定其他规则 /
	// D 停用），规则 r1 = CPU ≥ 90 持续 1 分钟。
	_, _ = db.Exec(`DELETE FROM monitoring_notify_channel`)
	_, _ = db.Exec(`DELETE FROM monitoring_notify_log`)
	_, _ = db.Exec(`DELETE FROM monitoring_alert_rule`)
	ruleID := createRuleForTest(t, svc, "cpu", 90, 1)
	otherRule := createRuleForTest(t, svc, "mem", 50, 100)
	mkCh := func(name, typ, cfg, sec string, enabled, recover bool, rules []int64) int64 {
		t.Helper()
		b := NotifyChannelBody{Name: name, Type: typ, Enabled: boolPtr(enabled), NotifyRecover: boolPtr(recover),
			Config: rawMap(t, cfg), RuleIDs: &rules}
		if sec != "" {
			b.Secret = rawMap(t, sec)
		}
		res, err := svc.CreateNotifyChannel(ctx, actor, b)
		if err != nil {
			t.Fatalf("create channel %s: %v", name, err)
		}
		return res.ID
	}
	chA := mkCh("A-hook", "webhook", `{"url":"https://hook.example.com/a"}`, "", true, true, []int64{})
	chB := mkCh("B-tg", "telegram", `{"chatId":"1"}`, `{"botToken":"1:t"}`, true, false, []int64{})
	mkCh("C-wc", "wecom", `{}`, `{"webhookUrl":"https://qyapi.example.com/x"}`, true, true, []int64{otherRule})
	mkCh("D-smtp", "smtp", `{"host":"smtp.example.com","port":25,"username":"u","from":"u@example.com","recipients":["ad@example.com"]}`, `{"password":"p"}`, false, true, []int64{})

	wctx, cancel := context.WithCancel(ctx)
	dispDone := make(chan error, 1)
	go func() { dispDone <- svc.RunNotifyDispatcher(wctx) }()
	defer func() {
		cancel()
		<-dispDone
	}()

	base := time.Date(2026, 12, 20, 13, 0, 0, 0, time.UTC)
	cpuSample := func(at time.Time, v float64) Sample {
		return Sample{TS: at, CPUTotal: f64(v), MemUsedPercent: f64(10)}
	}
	// 持续超阈值达 1 分钟 → open 事件（非静默）→ 渠道 A（alert 成功）+ 渠道 B（重试 3 次失败）。
	svc.EvaluateAlerts(ctx, cpuSample(base, 95))
	svc.EvaluateAlerts(ctx, cpuSample(base.Add(time.Minute), 95))
	logs = waitNotifyLogs(t, svc, 2)
	if logs.Total != 2 {
		t.Fatalf("open logs total = %d, want 2", logs.Total)
	}
	// 倒序：B 先入（慢），A 后入（快）→ items[0] 是 A。
	var logA, logB *NotifyLogItem
	for i := range logs.Items {
		switch logs.Items[i].ChannelID {
		case chA:
			logA = &logs.Items[i]
		case chB:
			logB = &logs.Items[i]
		}
	}
	if logA == nil || logA.Kind != "alert" || logA.Status != "success" || logA.Attempts != 1 ||
		logA.RuleID == nil || *logA.RuleID != ruleID || logA.RuleLabel == nil || !strings.Contains(*logA.RuleLabel, "CPU 使用率超过 90%") ||
		logA.HTTPStatus == nil || *logA.HTTPStatus != 200 {
		t.Fatalf("log A = %+v", logA)
	}
	if logB == nil || logB.Kind != "alert" || logB.Status != "failure" || logB.Attempts != 3 ||
		logB.ErrorSummary == nil || !strings.Contains(*logB.ErrorSummary, "blocked") || logB.HTTPStatus == nil || *logB.HTTPStatus != 500 {
		t.Fatalf("log B = %+v", logB)
	}
	if n := len(fake.callsOf("telegram")); n != 4 { // 1 次测试消息 + 3 次重试
		t.Fatalf("telegram calls = %d, want 4", n)
	}
	alertCall := fake.callsOf("webhook")[len(fake.callsOf("webhook"))-1]
	if alertCall.msg.Kind != "alert" || alertCall.msg.RuleLabel != *logA.RuleLabel || !strings.Contains(alertCall.msg.Text, "【告警】") ||
		!strings.Contains(alertCall.msg.Text, "95.0%") || !strings.Contains(alertCall.msg.Text, "90.0%") {
		t.Fatalf("alert message = %+v", alertCall.msg)
	}
	if calls := fake.callsOf("wecom"); len(calls) != 0 {
		t.Fatalf("channel C (bound to another rule) must not receive: %+v", calls)
	}

	// 规则被修改导致的 close 为静默事件：不发恢复通知、不新增记录。
	if _, err := svc.UpdateAlertRule(ctx, actor, AlertRuleBody{ID: ruleID, Metric: "cpu", Threshold: f64(80), DurationMinutes: f64(1)}); err != nil {
		t.Fatalf("update rule: %v", err)
	}
	time.Sleep(80 * time.Millisecond)
	if data, _ := svc.ListNotifyLogs(ctx, NotifyLogQuery{PageSize: 100}); data.Total != 2 {
		t.Fatalf("silent close wrote logs: %d", data.Total)
	}
	// 重新触发（阈值 80，持续 1 分钟）→ open（+2 条）。
	svc.EvaluateAlerts(ctx, cpuSample(base.Add(2*time.Minute), 95))
	svc.EvaluateAlerts(ctx, cpuSample(base.Add(3*time.Minute), 95))
	logs = waitNotifyLogs(t, svc, 4)
	if logs.Total != 4 {
		t.Fatalf("re-open logs total = %d, want 4", logs.Total)
	}
	// 指标回落 → close（非静默）→ 仅渠道 A（notifyRecover=true）收到恢复通知（+1 条）；B notifyRecover=false 跳过。
	svc.EvaluateAlerts(ctx, cpuSample(base.Add(4*time.Minute), 10))
	logs = waitNotifyLogs(t, svc, 5)
	if logs.Total != 5 {
		t.Fatalf("recover logs total = %d, want 5", logs.Total)
	}
	time.Sleep(50 * time.Millisecond)
	logs, _ = svc.ListNotifyLogs(ctx, NotifyLogQuery{PageSize: 100})
	if logs.Total != 5 {
		t.Fatalf("notifyRecover=false channel must not receive recover: total=%d", logs.Total)
	}
	recoverLog := logs.Items[0]
	if recoverLog.Kind != "recover" || recoverLog.ChannelID != chA || recoverLog.Status != "success" || recoverLog.RuleID == nil || *recoverLog.RuleID != ruleID {
		t.Fatalf("recover log = %+v", recoverLog)
	}
	recoverCall := fake.callsOf("webhook")[len(fake.callsOf("webhook"))-1]
	if recoverCall.msg.Kind != "recover" || !strings.Contains(recoverCall.msg.Text, "【告警恢复】") {
		t.Fatalf("recover message = %+v", recoverCall.msg)
	}
	// 筛选：kind=recover 仅 1 条。
	if data, _ := svc.ListNotifyLogs(ctx, NotifyLogQuery{Kind: "recover"}); data.Total != 1 {
		t.Fatalf("kind=recover total = %d", data.Total)
	}
}
