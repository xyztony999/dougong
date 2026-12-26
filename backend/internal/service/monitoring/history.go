package monitoring

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storemon "github.com/dougong/dougong/backend/internal/store/monitoring"
)

// history.go 是监控历史落库与查询（api-monitoring.md v1.5 D-10 ~ D-13，ADR-034）：
//   - 写入器：采集链路终结算的分钟条目入队 → 后台单写者每分钟一次批量事务落库，
//     失败只记日志不重试该分钟（I-03 扩展）；
//   - HistoryQuery：last_1h / last_24h 缓冲优先、未覆盖时段回落落库（D-12）；
//     last_7d / last_30d / last_custom 只读落库并按跨度降采样（D-11）；
//     带 device 时读落库明细子表（分磁盘 / 分网卡序列）；
//   - 保留设置（D-13）：单行表启动 EnsureSingleton（W-05）、GET / POST 接口与审计；
//   - 保留清理：每日调度（启动时距上次超过 24 小时补跑），同调度清理 30 天前发送
//     记录，均不写审计（治理动作）。

const (
	auditActionRetention = "monitoring_retention_changed"
	auditObjectHistory   = "monitoring_history"
)

// HistoryParams 是 GET /monitoring/metrics/history 的查询参数（v1.5 扩 device /
// from / to）。
type HistoryParams struct {
	Window    string
	Dimension string
	Scope     string
	Device    string
	From      string
	To        string
}

// RetentionDevices 是落库明细中出现过的设备清单（W-01 additive：历史页设备下拉的
// 数据源，与 device 参数校验同源）。
type RetentionDevices struct {
	Disk []string `json:"disk"`
	Net  []string `json:"net"`
}

// RetentionData 是 GET /monitoring/history/retention 的 data。
type RetentionData struct {
	RetentionDays   int              `json:"retentionDays"`
	EarliestTs      *string          `json:"earliestTs"`
	DataBytes       int64            `json:"dataBytes"`
	Devices         RetentionDevices `json:"devices"`
	LastCleanupAt   *string          `json:"lastCleanupAt"`
	LastCleanupInfo any              `json:"lastCleanupInfo"`
	UpdatedAt       string           `json:"updatedAt"`
}

// RetentionUpdateBody 是 POST /monitoring/history/retention-update 请求体。
type RetentionUpdateBody struct {
	RetentionDays *float64 `json:"retentionDays"`
}

// RetentionUpdateData 是 retention-update 成功 data。
type RetentionUpdateData struct {
	RetentionDays int `json:"retentionDays"`
}

// nowTime 取服务时钟（优先注入时钟；否则沿用缓冲时钟；否则 time.Now）。UTC。
func (s *Service) nowTime() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	if s.buf != nil && s.buf.now != nil {
		return s.buf.now().UTC()
	}
	return time.Now().UTC()
}

// InitHistory 启动初始化：写入保留设置单例行（EnsureSingleton，幂等，W-05）。
func (s *Service) InitHistory(ctx context.Context) error {
	if s.history == nil {
		return nil
	}
	if err := s.history.EnsureSingleton(ctx, s.nowTime()); err != nil {
		return err
	}
	return nil
}

// enqueueMinute 分钟条目异步落库入队（单写者；队列满丢弃该分钟并记日志——不能
// 拖慢采样，D-10）。
func (s *Service) enqueueMinute(e MinuteEntry) {
	if s.history == nil || s.writeQ == nil {
		return
	}
	select {
	case s.writeQ <- e:
	default:
		slog.Warn("monitoring: history write queue full, minute dropped", "ts", e.TS)
	}
}

// RunHistoryWriter 后台单写者：逐条落库（每分钟一次批量事务）；写入失败只记日志、
// 不重试该分钟（D-10）；ctx 取消返回 nil（优雅退出）。
func (s *Service) RunHistoryWriter(ctx context.Context) error {
	if s.history == nil {
		return nil
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case e := <-s.writeQ:
			if err := s.history.WriteMinute(ctx, minuteRowOf(e)); err != nil {
				slog.WarnContext(ctx, "monitoring: history write failed (minute skipped)", "ts", e.TS, "err", err)
			}
		}
	}
}

// RunHistoryMaintenance 保留清理调度：启动时距上次清理超过 24 小时补跑一次，
// 此后每 24 小时一次；ctx 取消返回 nil。
func (s *Service) RunHistoryMaintenance(ctx context.Context) error {
	if s.history == nil {
		return nil
	}
	s.maybeCleanupHistory(ctx)
	ticker := time.NewTicker(HistoryMaintenanceTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.cleanupHistoryLogged(ctx)
		}
	}
}

func (s *Service) maybeCleanupHistory(ctx context.Context) {
	setting, err := s.history.GetSetting(ctx)
	if err != nil {
		slog.WarnContext(ctx, "monitoring: read history setting for cleanup", "err", err)
		return
	}
	now := s.nowTime()
	if setting.LastCleanupAt == nil || now.Sub(*setting.LastCleanupAt) >= HistoryMaintenanceTick {
		s.cleanupHistoryLogged(ctx)
	}
}

func (s *Service) cleanupHistoryLogged(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "monitoring: history cleanup panic", "panic", r)
		}
	}()
	n, err := s.cleanupHistoryOnce(ctx)
	if err != nil {
		slog.WarnContext(ctx, "monitoring: history cleanup failed", "err", err)
		return
	}
	if n > 0 {
		slog.InfoContext(ctx, "monitoring: history retention cleanup", "deletedMinutes", n)
	}
}

// cleanupHistoryOnce 保留清理编排（2.3）：读保留天数 → 删除主表与三张明细中早于
// 「当前时间 − 保留天数」的行（同事务）→ 写回最近清理时间 / 删除行数 / 失败原因 →
// 同一调度删除 30 天前的发送记录；均不写审计（治理动作）。
func (s *Service) cleanupHistoryOnce(ctx context.Context) (int64, error) {
	setting, err := s.history.GetSetting(ctx)
	if err != nil {
		return 0, err
	}
	now := s.nowTime()
	cutoff := now.Add(-time.Duration(setting.RetentionDays) * 24 * time.Hour)
	deleted, perr := s.history.PurgeBefore(ctx, cutoff)
	cleanupErr := ""
	if perr != nil {
		cleanupErr = clip(perr.Error(), 200)
	}
	if err := s.history.SetCleanupResult(ctx, now, deleted, cleanupErr); err != nil {
		slog.WarnContext(ctx, "monitoring: record cleanup result", "err", err)
	}
	if s.notifyLogs != nil {
		if n, lerr := s.notifyLogs.PurgeBefore(ctx, now.Add(-NotifyLogRetention)); lerr != nil {
			slog.WarnContext(ctx, "monitoring: purge notify logs", "err", lerr)
		} else if n > 0 {
			slog.InfoContext(ctx, "monitoring: expired notify logs", "count", n)
		}
	}
	if perr != nil {
		return deleted, perr
	}
	return deleted, nil
}

// minuteRowOf 分钟条目 → 落库批次（主表 + 三张明细子表）。
func minuteRowOf(e MinuteEntry) storemon.MinuteRow {
	row := storemon.MinuteRow{
		TS: e.TS, CPUTotal: e.CPUTotal, CPUPerCore: e.CPUPerCore,
		MemUsedPercent: e.MemUsedPercent,
		Load1:          e.Load1, Load5: e.Load5, Load15: e.Load15,
		DiskIOReadBps: e.DiskIOReadBps, DiskIOWriteBps: e.DiskIOWriteBps,
		NetUpBps: e.NetUpBps, NetDownBps: e.NetDownBps,
	}
	if e.MemUsedBytes != nil {
		v := int64(*e.MemUsedBytes)
		row.MemUsedBytes = &v
	}
	if e.MemTotalBytes != nil {
		v := int64(*e.MemTotalBytes)
		row.MemTotalBytes = &v
	}
	for _, m := range e.DiskCapacity {
		row.Mounts = append(row.Mounts, storemon.MinuteMount{
			Mount: m.Mount, TotalBytes: int64(m.TotalBytes), UsedBytes: int64(m.UsedBytes)})
	}
	for _, d := range e.DiskIO {
		if d.ReadBps == nil && d.WriteBps == nil {
			continue
		}
		var r, w int64
		if d.ReadBps != nil {
			r = *d.ReadBps
		}
		if d.WriteBps != nil {
			w = *d.WriteBps
		}
		row.Disks = append(row.Disks, storemon.MinuteDisk{Device: d.Name, ReadBps: r, WriteBps: w})
	}
	for _, n := range e.NetRates {
		if n.UpBps == nil && n.DownBps == nil {
			continue
		}
		var u, d int64
		if n.UpBps != nil {
			u = *n.UpBps
		}
		if n.DownBps != nil {
			d = *n.DownBps
		}
		row.Nets = append(row.Nets, storemon.MinuteNet{Interface: n.Name, UpBps: u, DownBps: d})
	}
	return row
}

// QueryHistory GET /monitoring/metrics/history（v1.5 扩参）：参数校验（MON_001~003
// / device AUTH_012）→ 读取源选择 → 空数据 series=[] + startTime=null + code=0。
func (s *Service) QueryHistory(ctx context.Context, p HistoryParams) (*HistoryData, error) {
	if !validWindow(p.Window) {
		return nil, errcode.ErrMonitoringInvalidWindow
	}
	dim := Dimension(p.Dimension)
	if !validDimension(p.Dimension) {
		return nil, errcode.ErrMonitoringInvalidDimension
	}
	sc := p.Scope
	if sc == "" {
		sc = string(ScopeTotal) // 省略默认 total（D-04）
	} else if !validScope(sc) || dim != DimCPU {
		// scope 非法，或 dimension≠cpu 时携带 scope（D-04）→ MON_003。
		return nil, errcode.ErrMonitoringInvalidScope
	}
	device := strings.TrimSpace(p.Device)
	if device != "" && dim != DimDisk && dim != DimNetwork {
		return nil, errcode.ErrMonitoringInvalidScope // MON_003：device 仅 disk / network 可带
	}
	win := Window(p.Window)
	now := s.nowTime()
	var from, to time.Time
	var span time.Duration
	if win == WindowLastCustom {
		f, ferr := time.Parse(time.RFC3339, p.From)
		if p.From == "" || ferr != nil {
			return nil, errcode.ErrMonitoringInvalidWindow.WithFields(errcode.Field("from",
				"from 须为 ISO-8601 时间", "from must be an ISO-8601 time"))
		}
		t, terr := time.Parse(time.RFC3339, p.To)
		if p.To == "" || terr != nil {
			return nil, errcode.ErrMonitoringInvalidWindow.WithFields(errcode.Field("to",
				"to 须为 ISO-8601 时间", "to must be an ISO-8601 time"))
		}
		if !f.Before(t) {
			return nil, errcode.ErrMonitoringInvalidWindow.WithFields(errcode.Field("to",
				"to 须晚于 from", "to must be later than from"))
		}
		span = t.Sub(f)
		maxSpan := time.Duration(MaxCustomSpanDays) * 24 * time.Hour
		if s.history != nil {
			if setting, err := s.history.GetSetting(ctx); err == nil && setting.RetentionDays > 0 && setting.RetentionDays < MaxCustomSpanDays {
				maxSpan = time.Duration(setting.RetentionDays) * 24 * time.Hour
			}
		}
		if span > maxSpan {
			return nil, errcode.ErrMonitoringInvalidWindow.WithFields(errcode.Field("to",
				"窗口跨度超过上限（min(保留天数, 365 天)）", "Window span exceeds the limit (min(retention days, 365 days))"))
		}
		from, to = f.UTC(), t.UTC()
	} else {
		span = windowSpan(win)
	}
	step := downsampleStep(span)
	data := &HistoryData{
		Window: p.Window, Dimension: p.Dimension, Scope: sc, Device: device, Step: step,
		Series: []SeriesData{},
	}

	// dataStart = 落库最早可回看时间（无落库数据为 null）。
	if s.history != nil {
		if earliest, err := s.history.Earliest(ctx); err == nil && earliest != nil {
			ds := formatTS(*earliest)
			data.DataStart = &ds
		}
	}
	// device 校验：须为落库明细中出现过的设备名（W-01，AUTH_012 data.fields[device]）。
	if device != "" {
		kind := "disk"
		if dim == DimNetwork {
			kind = "net"
		}
		found := false
		if s.history != nil {
			if devs, err := s.history.Devices(ctx, kind); err == nil {
				for _, d := range devs {
					if d == device {
						found = true
						break
					}
				}
			}
		}
		if !found {
			return nil, errcode.ErrValidation.WithFields(errcode.Field("device",
				"未知设备名（请从历史保留信息 devices 清单选择）",
				"Unknown device name (choose from the devices list in history retention info)"))
		}
	}

	var series []Series
	var qFrom, qTo time.Time
	var err error
	switch {
	case win == WindowLast1h || win == WindowLast24h:
		if device != "" {
			var slots []time.Time
			slots, qFrom, qTo = buildSlots(win, from, to, now, step)
			series, err = s.dbDeviceSeries(ctx, dim, device, slots, qFrom, qTo, step)
		} else {
			series, qFrom, qTo, err = s.shortWindowSeries(ctx, win, dim, Scope(sc), now)
		}
	default:
		var slots []time.Time
		slots, qFrom, qTo = buildSlots(win, from, to, now, step)
		if device != "" {
			series, err = s.dbDeviceSeries(ctx, dim, device, slots, qFrom, qTo, step)
		} else {
			series, err = s.dbSeriesFor(ctx, dim, Scope(sc), slots, qFrom, qTo, step)
		}
	}
	if err != nil {
		return nil, err
	}
	data.From = formatTS(qFrom)
	data.To = formatTS(qTo)

	// 空数据（全部点为 null）→ series=[]、startTime=null、partial=false（D-07）。
	if !hasAnyValue(series) {
		series = []Series{}
	}
	var start *time.Time
	partial := false
	for _, sr := range series {
		for _, pt := range sr.Points {
			if pt.V == nil {
				partial = true
				continue
			}
			if start == nil || pt.TS.Before(*start) {
				t := pt.TS
				start = &t
			}
		}
	}
	if len(series) == 0 {
		partial = false
	}
	data.Partial = partial
	if start != nil {
		ts := formatTS(*start)
		data.StartTime = &ts
	}
	data.Series = make([]SeriesData, 0, len(series))
	for _, sr := range series {
		sd := SeriesData{Key: sr.Key, Label: sr.Label, Unit: sr.Unit, Points: make([]PointData, len(sr.Points))}
		for i, pt := range sr.Points {
			sd.Points[i] = PointData{TS: formatTS(pt.TS), V: pt.V}
		}
		data.Series = append(data.Series, sd)
	}
	return data, nil
}

// buildSlots 计算序列槽位网格与查询范围 [qFrom, qTo)。
//   - 短窗口（last_1h / last_24h）：锚点 = 上一已完成分钟，逐分钟槽位（与缓冲投影
//     同一网格，A-M3/A-M4）；
//   - 长窗口：按 step 对齐的桶起点网格；预定义窗口 in [now−跨度, now 向下取整到 step)；
//     自定义窗口 in [from 向下取整到 step, to)。
func buildSlots(win Window, from, to, now time.Time, step int) (slots []time.Time, qFrom, qTo time.Time) {
	stepD := time.Duration(step) * time.Second
	if win == WindowLast1h || win == WindowLast24h {
		anchor := now.UTC().Truncate(time.Minute).Add(-time.Minute)
		n := win.Minutes()
		slots = make([]time.Time, n)
		for i := range slots {
			slots[i] = anchor.Add(-time.Duration(n-1-i) * time.Minute)
		}
		return slots, slots[0], anchor.Add(time.Minute)
	}
	if win == WindowLastCustom {
		b0 := from.UTC().Truncate(stepD)
		for b := b0; b.Before(to); b = b.Add(stepD) {
			slots = append(slots, b)
		}
		if len(slots) == 0 {
			return nil, from.UTC(), to.UTC()
		}
		return slots, slots[0], to.UTC()
	}
	qTo = now.UTC().Truncate(stepD)
	qFrom = qTo.Add(-windowSpan(win))
	for b := qFrom; b.Before(qTo); b = b.Add(stepD) {
		slots = append(slots, b)
	}
	return slots, qFrom, qTo
}

// shortWindowSeries 短窗口投影（D-12）：缓冲优先、缓冲未覆盖时段（点值 null）回落
// 落库数据补齐（同为 1 分钟步长，无口径差）。
func (s *Service) shortWindowSeries(ctx context.Context, win Window, dim Dimension, scope Scope, now time.Time) ([]Series, time.Time, time.Time, error) {
	slots, qFrom, qTo := buildSlots(win, time.Time{}, time.Time{}, now, step1m)
	bufVals := map[string]map[int64]*float64{}
	bufMeta := map[string]Series{}
	if s.buf != nil {
		bs, _, _ := s.buf.Series(win, dim, scope)
		for _, sr := range bs {
			m := make(map[int64]*float64, len(sr.Points))
			for _, pt := range sr.Points {
				if pt.V != nil {
					m[pt.TS.Unix()] = pt.V
				}
			}
			bufVals[sr.Key] = m
			bufMeta[sr.Key] = sr
		}
	}
	dbSeries, err := s.dbSeriesFor(ctx, dim, scope, slots, qFrom, qTo, step1m)
	if err != nil {
		return nil, qFrom, qTo, err
	}
	dbVals := map[string]map[int64]*float64{}
	dbMeta := map[string]Series{}
	for _, sr := range dbSeries {
		m := map[int64]*float64{}
		for _, pt := range sr.Points {
			if pt.V != nil {
				m[pt.TS.Unix()] = pt.V
			}
		}
		dbVals[sr.Key] = m
		dbMeta[sr.Key] = sr
	}
	keys := orderedHistoryKeys(dim, scope, bufMeta, dbMeta)
	out := make([]Series, 0, len(keys))
	for _, k := range keys {
		meta := bufMeta[k]
		if meta.Key == "" {
			meta = dbMeta[k]
		}
		sr := Series{Key: k, Label: meta.Label, Unit: meta.Unit, Points: make([]Point, len(slots))}
		for i, ts := range slots {
			sr.Points[i] = Point{TS: ts}
			if v := bufVals[k][ts.Unix()]; v != nil {
				vv := *v
				sr.Points[i].V = &vv
			}
			if sr.Points[i].V == nil {
				if v := dbVals[k][ts.Unix()]; v != nil {
					vv := *v
					sr.Points[i].V = &vv
				}
			}
		}
		out = append(out, sr)
	}
	return out, qFrom, qTo, nil
}

// orderedHistoryKeys 给出维度序列的规范顺序（缓冲与落库来源 key 的并集）。
func orderedHistoryKeys(dim Dimension, scope Scope, maps ...map[string]Series) []string {
	has := map[string]bool{}
	for _, m := range maps {
		for k := range m {
			has[k] = true
		}
	}
	switch dim {
	case DimCPU:
		if scope == ScopePerCore {
			var ns []int
			for k := range has {
				if strings.HasPrefix(k, "cpu_core_") {
					if n, err := strconv.Atoi(strings.TrimPrefix(k, "cpu_core_")); err == nil {
						ns = append(ns, n)
					}
				}
			}
			sort.Ints(ns)
			out := make([]string, 0, len(ns))
			for _, n := range ns {
				out = append(out, fmt.Sprintf(keyCPUCoreFmt, n))
			}
			return out
		}
		return []string{keyCPUTotal}
	case DimMemory:
		return []string{keyMemoryUsed}
	case DimDisk:
		var mounts []string
		for k := range has {
			if strings.HasPrefix(k, "disk_capacity:") {
				mounts = append(mounts, strings.TrimPrefix(k, "disk_capacity:"))
			}
		}
		sort.Strings(mounts)
		out := make([]string, 0, len(mounts)+2)
		for _, m := range mounts {
			out = append(out, fmt.Sprintf(keyDiskCapFmt, m))
		}
		return append(out, keyDiskIORead, keyDiskIOWrite)
	case DimNetwork:
		return []string{keyNetUp, keyNetDown}
	case DimLoad:
		return []string{keyLoad1m, keyLoad5m, keyLoad15m}
	}
	return nil
}

// dbSeriesFor 落库投影：按维度产出对齐 slots 的序列（D-11：速率 / 使用率 / 负载
// 取时段均值，容量取时段末值）。history 未装配或无数据时返回空/全 null 序列。
func (s *Service) dbSeriesFor(ctx context.Context, dim Dimension, scope Scope, slots []time.Time, qFrom, qTo time.Time, step int) ([]Series, error) {
	if s.history == nil || len(slots) == 0 {
		return []Series{}, nil
	}
	step64 := int64(step)
	bucketOf := func(ts time.Time) int64 { return (ts.Unix() / step64) * step64 }
	mainAgg, err := s.history.AggregateMain(ctx, qFrom, qTo, step)
	if err != nil {
		return nil, err
	}
	mainMap := make(map[int64]*storemon.MainAgg, len(mainAgg))
	for i := range mainAgg {
		mainMap[mainAgg[i].Bucket] = &mainAgg[i]
	}
	mk := func(key, label, unit string, get func(b int64) *float64) Series {
		pts := make([]Point, len(slots))
		for i, ts := range slots {
			pts[i] = Point{TS: ts}
			if v := get(bucketOf(ts)); v != nil {
				vv := *v
				pts[i].V = &vv
			}
		}
		return Series{Key: key, Label: label, Unit: unit, Points: pts}
	}
	getMain := func(fn func(*storemon.MainAgg) *float64) func(int64) *float64 {
		return func(b int64) *float64 {
			if a := mainMap[b]; a != nil {
				return fn(a)
			}
			return nil
		}
	}
	switch dim {
	case DimCPU:
		if scope == ScopePerCore {
			coresMap, coreN, cerr := s.loadCoreBuckets(ctx, qFrom, qTo, step)
			if cerr != nil {
				return nil, cerr
			}
			out := make([]Series, 0, coreN)
			for idx := 0; idx < coreN; idx++ {
				i := idx
				out = append(out, mk(fmt.Sprintf(keyCPUCoreFmt, i), fmt.Sprintf("核心 %d", i), UnitPercent, func(b int64) *float64 {
					c := coresMap[b]
					if i < len(c) {
						return c[i]
					}
					return nil
				}))
			}
			return out, nil
		}
		return []Series{mk(keyCPUTotal, "CPU 使用率", UnitPercent, getMain(func(a *storemon.MainAgg) *float64 { return a.CPUTotal }))}, nil
	case DimMemory:
		return []Series{mk(keyMemoryUsed, "内存使用率", UnitPercent, getMain(func(a *storemon.MainAgg) *float64 { return a.MemPercent }))}, nil
	case DimDisk:
		mountLast, merr := s.history.MountLastPerBucket(ctx, qFrom, qTo, step)
		if merr != nil {
			return nil, merr
		}
		mounts := map[int64]map[string]float64{}
		nameSet := map[string]bool{}
		for _, m := range mountLast {
			if mounts[m.Bucket] == nil {
				mounts[m.Bucket] = map[string]float64{}
			}
			mounts[m.Bucket][m.Mount] = float64(m.UsedBytes)
			nameSet[m.Mount] = true
		}
		names := make([]string, 0, len(nameSet))
		for n := range nameSet {
			names = append(names, n)
		}
		sort.Strings(names)
		out := make([]Series, 0, len(names)+2)
		for _, name := range names {
			mount := name
			out = append(out, mk(fmt.Sprintf(keyDiskCapFmt, mount), "磁盘 "+mount, UnitBytes, func(b int64) *float64 {
				if v, ok := mounts[b][mount]; ok {
					vv := v
					return &vv
				}
				return nil
			}))
		}
		out = append(out,
			mk(keyDiskIORead, "磁盘读取速率", UnitBps, getMain(func(a *storemon.MainAgg) *float64 { return a.DiskRead })),
			mk(keyDiskIOWrite, "磁盘写入速率", UnitBps, getMain(func(a *storemon.MainAgg) *float64 { return a.DiskWrite })))
		return out, nil
	case DimNetwork:
		return []Series{
			mk(keyNetUp, "上行速率", UnitBps, getMain(func(a *storemon.MainAgg) *float64 { return a.NetUp })),
			mk(keyNetDown, "下行速率", UnitBps, getMain(func(a *storemon.MainAgg) *float64 { return a.NetDown })),
		}, nil
	case DimLoad:
		return []Series{
			mk(keyLoad1m, "负载 1 分钟", UnitValue, getMain(func(a *storemon.MainAgg) *float64 { return a.Load1 })),
			mk(keyLoad5m, "负载 5 分钟", UnitValue, getMain(func(a *storemon.MainAgg) *float64 { return a.Load5 })),
			mk(keyLoad15m, "负载 15 分钟", UnitValue, getMain(func(a *storemon.MainAgg) *float64 { return a.Load15 })),
		}, nil
	}
	return []Series{}, nil
}

// loadCoreBuckets 分核使用率按时间桶求均值（JSON 数组无法在 SQL 内逐核聚合，
// 原始行流出后在服务侧聚合；缺失核以 nil 表达）。
func (s *Service) loadCoreBuckets(ctx context.Context, qFrom, qTo time.Time, step int) (map[int64][]*float64, int, error) {
	rows, err := s.history.CoreRows(ctx, qFrom, qTo)
	if err != nil {
		return nil, 0, err
	}
	type acc struct {
		sums []float64
		cnts []int
	}
	buckets := map[int64]*acc{}
	coreN := 0
	step64 := int64(step)
	for _, r := range rows {
		b := (r.TS.Unix() / step64) * step64
		a := buckets[b]
		if a == nil {
			a = &acc{}
			buckets[b] = a
		}
		for i, v := range r.PerCore {
			for len(a.sums) <= i {
				a.sums = append(a.sums, 0)
				a.cnts = append(a.cnts, 0)
			}
			a.sums[i] += v
			a.cnts[i]++
		}
		if len(r.PerCore) > coreN {
			coreN = len(r.PerCore)
		}
	}
	out := make(map[int64][]*float64, len(buckets))
	for b, a := range buckets {
		cores := make([]*float64, coreN)
		for i := 0; i < coreN && i < len(a.cnts); i++ {
			if a.cnts[i] > 0 {
				v := round1(a.sums[i] / float64(a.cnts[i]))
				cores[i] = &v
			}
		}
		out[b] = cores
	}
	return out, coreN, nil
}

// dbDeviceSeries 分设备序列（v1.5）：带 device 时读落库明细子表（monitoring_minute_disk
// / monitoring_minute_net），返回该设备的 2 条 IO / 收发射速率序列。
func (s *Service) dbDeviceSeries(ctx context.Context, dim Dimension, device string, slots []time.Time, qFrom, qTo time.Time, step int) ([]Series, error) {
	step64 := int64(step)
	if s.history == nil || len(slots) == 0 {
		return []Series{}, nil
	}
	var aggs []storemon.DeviceAgg
	var err error
	if dim == DimDisk {
		aggs, err = s.history.AggregateDisks(ctx, qFrom, qTo, step, device)
	} else {
		aggs, err = s.history.AggregateNets(ctx, qFrom, qTo, step, device)
	}
	if err != nil {
		return nil, err
	}
	vals := map[int64][2]*float64{}
	for _, a := range aggs {
		pair, ok := vals[a.Bucket]
		if !ok {
			pair = [2]*float64{}
		}
		if a.A != nil {
			v := *a.A
			pair[0] = &v
		}
		if a.B != nil {
			v := *a.B
			pair[1] = &v
		}
		vals[a.Bucket] = pair
	}
	mk := func(idx int, key, label string) Series {
		sr := Series{Key: key, Label: label, Unit: UnitBps, Points: make([]Point, len(slots))}
		for i, ts := range slots {
			sr.Points[i] = Point{TS: ts}
			b := (ts.Unix() / step64) * step64
			if pair, ok := vals[b]; ok && pair[idx] != nil {
				v := *pair[idx]
				sr.Points[i].V = &v
			}
		}
		return sr
	}
	if dim == DimDisk {
		return []Series{
			mk(0, fmt.Sprintf(keyDiskIOReadFmt, device), "磁盘 "+device+" 读取速率"),
			mk(1, fmt.Sprintf(keyDiskIOWriteFmt, device), "磁盘 "+device+" 写入速率"),
		}, nil
	}
	return []Series{
		mk(0, fmt.Sprintf(keyNetUpFmt, device), "网卡 "+device+" 上行速率"),
		mk(1, fmt.Sprintf(keyNetDownFmt, device), "网卡 "+device+" 下行速率"),
	}, nil
}

func hasAnyValue(series []Series) bool {
	for _, sr := range series {
		for _, pt := range sr.Points {
			if pt.V != nil {
				return true
			}
		}
	}
	return false
}

// GetRetention GET /monitoring/history/retention（查看类，不写审计）：保留设置
// 当前值 + 落库概览（最早可回看时间 / 数据占用估算 / 设备清单 / 最近清理结果）。
func (s *Service) GetRetention(ctx context.Context) (*RetentionData, error) {
	if s.history == nil {
		return nil, errcode.ErrInternal
	}
	setting, err := s.history.GetSetting(ctx)
	if err != nil {
		return nil, err
	}
	data := &RetentionData{
		RetentionDays: setting.RetentionDays,
		Devices:       RetentionDevices{Disk: []string{}, Net: []string{}},
		UpdatedAt:     formatTS(setting.UpdatedAt),
	}
	if earliest, err := s.history.Earliest(ctx); err == nil && earliest != nil {
		t := formatTS(*earliest)
		data.EarliestTs = &t
	}
	if b, err := s.history.DataBytes(ctx); err == nil {
		data.DataBytes = b
	}
	if d, err := s.history.Devices(ctx, "disk"); err == nil {
		data.Devices.Disk = d
	}
	if n, err := s.history.Devices(ctx, "net"); err == nil {
		data.Devices.Net = n
	}
	if setting.LastCleanupAt != nil {
		t := formatTS(*setting.LastCleanupAt)
		data.LastCleanupAt = &t
	}
	if setting.LastCleanupRaw != nil {
		var info any
		if err := json.Unmarshal([]byte(*setting.LastCleanupRaw), &info); err == nil {
			data.LastCleanupInfo = info
		}
	}
	return data, nil
}

// UpdateRetention POST /monitoring/history/retention-update（admin）：整数 7~365
// （AUTH_012 field retentionDays）；同值无操作成功（不写库不写审计）；否则 UPDATE
// 并写审计 monitoring_retention_changed（detail={from, to}）。
func (s *Service) UpdateRetention(ctx context.Context, actor *authsvc.Identity, body RetentionUpdateBody) (*RetentionUpdateData, error) {
	if s.history == nil {
		return nil, errcode.ErrInternal
	}
	if body.RetentionDays == nil {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("retentionDays",
			"请填写保留天数", "Retention days is required"))
	}
	d := *body.RetentionDays
	if math.IsNaN(d) || math.IsInf(d, 0) || d != math.Trunc(d) ||
		d < float64(storemon.MinRetentionDays) || d > float64(storemon.MaxRetentionDays) {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("retentionDays",
			"保留天数须为 7 到 365 的整数", "Retention days must be an integer between 7 and 365"))
	}
	days := int(d)
	setting, err := s.history.GetSetting(ctx)
	if err != nil {
		return nil, err
	}
	if setting.RetentionDays == days {
		return &RetentionUpdateData{RetentionDays: days}, nil // 无操作成功（不写库不写审计）
	}
	if err := s.history.SetRetentionDays(ctx, days, s.nowTime()); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, actor, auditActionRetention, auditObjectHistory, "retention", audit.ResultSuccess,
		map[string]any{"from": setting.RetentionDays, "to": days})
	return &RetentionUpdateData{RetentionDays: days}, nil
}
