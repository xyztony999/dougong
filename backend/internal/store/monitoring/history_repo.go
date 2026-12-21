package monitoring

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// history_repo.go 是监控历史落库仓储（迁移 037；api-monitoring.md v1.5 §4.1.5
// HistoryStore 契约）：分钟条目批量写入（单写者、每分钟一次事务）、长窗口时间桶
// 降采样查询（D-11：速率 / 使用率取均值、容量取时段末值）、保留设置单行表
// （EnsureSingleton 启动写入，W-05）、设备清单（W-01）与保留清理（D-13）。

// 历史保留天数档位（D-13：默认 30，可设 7~365）。
const (
	DefaultRetentionDays = 30
	MinRetentionDays     = 7
	MaxRetentionDays     = 365
)

// MinuteMount 是逐挂载点容量明细行（monitoring_minute_mount）。
type MinuteMount struct {
	Mount      string
	TotalBytes int64
	UsedBytes  int64
}

// MinuteDisk 是逐磁盘读写速率明细行（monitoring_minute_disk）。
type MinuteDisk struct {
	Device   string
	ReadBps  int64
	WriteBps int64
}

// MinuteNet 是逐网卡收发速率明细行（monitoring_minute_net）。
type MinuteNet struct {
	Interface string
	UpBps     int64
	DownBps   int64
}

// MinuteRow 是一分钟落库批次：主表一行 + 三张明细子表若干行（单事务写入）。
// 指针为 nil 表示该分钟该指标全程缺失（主表 NULL，历史视图 v=null，I-05）。
type MinuteRow struct {
	TS             time.Time
	CPUTotal       *float64
	CPUPerCore     []float64
	MemUsedBytes   *int64
	MemTotalBytes  *int64
	MemUsedPercent *float64
	Load1          *float64
	Load5          *float64
	Load15         *float64
	DiskIOReadBps  *int64
	DiskIOWriteBps *int64
	NetUpBps       *int64
	NetDownBps     *int64
	Mounts         []MinuteMount
	Disks          []MinuteDisk
	Nets           []MinuteNet
}

// HistorySetting 是 monitoring_history_setting 单行（id=1）。
type HistorySetting struct {
	RetentionDays  int
	LastCleanupAt  *time.Time
	LastCleanupRaw *string // last_cleanup_info 原文（JSON：{deletedRows, error?}）
	UpdatedAt      time.Time
}

// MainAgg 是主表时间桶聚合（速率 / 使用率 / 负载取时段均值）。
type MainAgg struct {
	Bucket     int64 // 桶起点（unix 秒）
	CPUTotal   *float64
	MemPercent *float64
	Load1      *float64
	Load5      *float64
	Load15     *float64
	DiskRead   *float64
	DiskWrite  *float64
	NetUp      *float64
	NetDown    *float64
}

// CoreRow 是主表分核使用率原始行（分核均值在服务侧按桶聚合——JSON 数组无法在
// SQL 内逐核求均值）。
type CoreRow struct {
	TS      time.Time
	PerCore []float64
}

// MountLast 是某桶某挂载点的时段末值（容量类取末值，D-11）。
type MountLast struct {
	Bucket     int64
	Mount      string
	TotalBytes int64
	UsedBytes  int64
}

// DeviceAgg 是明细子表按（桶, 设备）的均值聚合。
type DeviceAgg struct {
	Bucket int64
	Device string
	A      *float64
	B      *float64
}

// HistoryRepo 监控历史仓储（迁移 037 四张表 + 单行设置表）。
type HistoryRepo struct {
	db *sql.DB
}

// NewHistoryRepo 构造仓储。
func NewHistoryRepo(db *sql.DB) *HistoryRepo { return &HistoryRepo{db: db} }

// HistoryRepo 从偏好仓库的同一连接打开历史仓储（main 只注入 PrefRepo）。
func (r *PrefRepo) HistoryRepo() *HistoryRepo { return NewHistoryRepo(r.db) }

func fmtDBTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// EnsureSingleton 启动时写入保留设置单例行（幂等 INSERT OR IGNORE；默认 30 天；
// W-05：迁移不含种子行，单例行由面板启动写入，沿 panel_config I-P01 先例）。
func (r *HistoryRepo) EnsureSingleton(ctx context.Context, now time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO monitoring_history_setting (id, retention_days, updated_at) VALUES (1, ?, ?)`,
		DefaultRetentionDays, fmtDBTime(now))
	if err != nil {
		return fmt.Errorf("store/monitoring: ensure history setting: %w", err)
	}
	return nil
}

// GetSetting 读取保留设置单行（单例行缺失时按默认值返回，不报错）。
func (r *HistoryRepo) GetSetting(ctx context.Context) (HistorySetting, error) {
	var s HistorySetting
	var lastAt, info, updated any
	err := r.db.QueryRowContext(ctx,
		`SELECT retention_days, last_cleanup_at, last_cleanup_info, updated_at
		 FROM monitoring_history_setting WHERE id = 1`).
		Scan(&s.RetentionDays, &lastAt, &info, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return HistorySetting{RetentionDays: DefaultRetentionDays, UpdatedAt: time.Now().UTC()}, nil
	}
	if err != nil {
		return HistorySetting{}, fmt.Errorf("store/monitoring: get history setting: %w", err)
	}
	if s.LastCleanupAt, err = flexTimePtr(lastAt); err != nil {
		return HistorySetting{}, fmt.Errorf("store/monitoring: history last_cleanup_at: %w", err)
	}
	s.LastCleanupRaw = flexStringPtr(info)
	if s.UpdatedAt, err = flexTime(updated); err != nil {
		return HistorySetting{}, fmt.Errorf("store/monitoring: history updated_at: %w", err)
	}
	return s, nil
}

// SetRetentionDays 更新保留天数与 updated_at（单行 UPDATE）。
func (r *HistoryRepo) SetRetentionDays(ctx context.Context, days int, now time.Time) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE monitoring_history_setting SET retention_days = ?, updated_at = ? WHERE id = 1`,
		days, fmtDBTime(now)); err != nil {
		return fmt.Errorf("store/monitoring: set retention days: %w", err)
	}
	return nil
}

// SetCleanupResult 写回最近清理时间与结果 JSON（{deletedRows, error?}）。
// error 非空时附 error 字段（成功为 nil 不写该键）。
func (r *HistoryRepo) SetCleanupResult(ctx context.Context, at time.Time, deletedRows int64, cleanupErr string) error {
	info := map[string]any{"deletedRows": deletedRows}
	if cleanupErr != "" {
		info["error"] = cleanupErr
	}
	b, err := json.Marshal(info)
	if err != nil {
		return fmt.Errorf("store/monitoring: marshal cleanup info: %w", err)
	}
	if _, err := r.db.ExecContext(ctx,
		`UPDATE monitoring_history_setting SET last_cleanup_at = ?, last_cleanup_info = ? WHERE id = 1`,
		fmtDBTime(at), string(b)); err != nil {
		return fmt.Errorf("store/monitoring: set cleanup result: %w", err)
	}
	return nil
}

// WriteMinute 分钟条目批量写入（SQL #1：主表一行 + 三张明细子表多行，单事务）。
// 主键冲突即跳过该分钟（I-13 幂等重放保护：主表被忽略时明细同跳过）。
func (r *HistoryRepo) WriteMinute(ctx context.Context, row MinuteRow) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store/monitoring: begin write minute: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	ts := fmtDBTime(row.TS)
	var perCore any
	if row.CPUPerCore != nil {
		b, merr := json.Marshal(row.CPUPerCore)
		if merr != nil {
			return fmt.Errorf("store/monitoring: marshal cpu_per_core: %w", merr)
		}
		perCore = string(b)
	}
	res, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO monitoring_minute
		 (ts, cpu_total, cpu_per_core, mem_used_bytes, mem_total_bytes, mem_used_percent,
		  load_1m, load_5m, load_15m, disk_io_read_bps, disk_io_write_bps, net_up_bps, net_down_bps)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ts, floatArg(row.CPUTotal), perCore, intArg(row.MemUsedBytes), intArg(row.MemTotalBytes),
		floatArg(row.MemUsedPercent), floatArg(row.Load1), floatArg(row.Load5), floatArg(row.Load15),
		intArg(row.DiskIOReadBps), intArg(row.DiskIOWriteBps), intArg(row.NetUpBps), intArg(row.NetDownBps))
	if err != nil {
		return fmt.Errorf("store/monitoring: insert minute %s: %w", ts, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return tx.Commit() // 该分钟已存在：幂等跳过（I-13）
	}
	for _, m := range row.Mounts {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO monitoring_minute_mount (ts, mount, total_bytes, used_bytes) VALUES (?, ?, ?, ?)`,
			ts, m.Mount, m.TotalBytes, m.UsedBytes); err != nil {
			return fmt.Errorf("store/monitoring: insert minute mount %s: %w", ts, err)
		}
	}
	for _, d := range row.Disks {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO monitoring_minute_disk (ts, device, read_bps, write_bps) VALUES (?, ?, ?, ?)`,
			ts, d.Device, d.ReadBps, d.WriteBps); err != nil {
			return fmt.Errorf("store/monitoring: insert minute disk %s: %w", ts, err)
		}
	}
	for _, n := range row.Nets {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO monitoring_minute_net (ts, interface, up_bps, down_bps) VALUES (?, ?, ?, ?)`,
			ts, n.Interface, n.UpBps, n.DownBps); err != nil {
			return fmt.Errorf("store/monitoring: insert minute net %s: %w", ts, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store/monitoring: commit minute %s: %w", ts, err)
	}
	return nil
}

// purgeBatchSize 清理时分批删除的行数（主表 ts 条件）。
const purgeBatchSize = 5000

// PurgeBefore 保留清理（SQL #5：主表与三张明细同条件同事务；cutoff = 当前时间 −
// 保留天数）。返回到期删除的分钟行数（主表）。
func (r *HistoryRepo) PurgeBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	cut := fmtDBTime(cutoff)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store/monitoring: begin purge: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var total int64
	for {
		res, err := tx.ExecContext(ctx,
			`DELETE FROM monitoring_minute WHERE ts IN (SELECT ts FROM monitoring_minute WHERE ts < ? LIMIT ?)`,
			cut, purgeBatchSize)
		if err != nil {
			return 0, fmt.Errorf("store/monitoring: purge minute: %w", err)
		}
		n, _ := res.RowsAffected()
		total += n
		if n < purgeBatchSize {
			break
		}
	}
	for _, q := range []string{
		`DELETE FROM monitoring_minute_mount WHERE ts < ?`,
		`DELETE FROM monitoring_minute_disk WHERE ts < ?`,
		`DELETE FROM monitoring_minute_net WHERE ts < ?`,
	} {
		if _, err := tx.ExecContext(ctx, q, cut); err != nil {
			return 0, fmt.Errorf("store/monitoring: purge detail: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store/monitoring: commit purge: %w", err)
	}
	return total, nil
}

// AggregateMain 主表时间桶降采样（SQL #2：均值；SQLite AVG 自动忽略 NULL，
// 全 NULL 桶 AVG 为 NULL → 返回 nil 指针）。桶 = (unix(ts)/step)*step。
func (r *HistoryRepo) AggregateMain(ctx context.Context, from, to time.Time, step int) ([]MainAgg, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT (CAST(strftime('%s', ts) AS INTEGER) / ?) * ? AS bucket,
		        AVG(cpu_total), AVG(mem_used_percent), AVG(load_1m), AVG(load_5m), AVG(load_15m),
		        AVG(disk_io_read_bps), AVG(disk_io_write_bps), AVG(net_up_bps), AVG(net_down_bps)
		 FROM monitoring_minute WHERE ts >= ? AND ts < ? GROUP BY bucket ORDER BY bucket`,
		step, step, fmtDBTime(from), fmtDBTime(to))
	if err != nil {
		return nil, fmt.Errorf("store/monitoring: aggregate minute: %w", err)
	}
	defer rows.Close()
	var out []MainAgg
	for rows.Next() {
		var a MainAgg
		var cpu, mem, l1, l5, l15, dr, dw, nu, nd sql.NullFloat64
		if err := rows.Scan(&a.Bucket, &cpu, &mem, &l1, &l5, &l15, &dr, &dw, &nu, &nd); err != nil {
			return nil, fmt.Errorf("store/monitoring: scan minute agg: %w", err)
		}
		a.CPUTotal, a.MemPercent = nullF64(cpu), nullF64(mem)
		a.Load1, a.Load5, a.Load15 = nullF64(l1), nullF64(l5), nullF64(l15)
		a.DiskRead, a.DiskWrite, a.NetUp, a.NetDown = nullF64(dr), nullF64(dw), nullF64(nu), nullF64(nd)
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store/monitoring: aggregate minute rows: %w", err)
	}
	return out, nil
}

// CoreRows 读取区间内分核使用率原始行（供服务侧按桶逐核求均值）。
func (r *HistoryRepo) CoreRows(ctx context.Context, from, to time.Time) ([]CoreRow, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT ts, cpu_per_core FROM monitoring_minute
		 WHERE ts >= ? AND ts < ? AND cpu_per_core IS NOT NULL ORDER BY ts`,
		fmtDBTime(from), fmtDBTime(to))
	if err != nil {
		return nil, fmt.Errorf("store/monitoring: core rows: %w", err)
	}
	defer rows.Close()
	var out []CoreRow
	for rows.Next() {
		var rawTS string
		var raw string
		if err := rows.Scan(&rawTS, &raw); err != nil {
			return nil, fmt.Errorf("store/monitoring: scan core row: %w", err)
		}
		ts, perr := time.Parse(time.RFC3339, rawTS)
		if perr != nil {
			return nil, fmt.Errorf("store/monitoring: parse core ts %q: %w", rawTS, perr)
		}
		var cores []float64
		if jerr := json.Unmarshal([]byte(raw), &cores); jerr != nil {
			return nil, fmt.Errorf("store/monitoring: parse cpu_per_core: %w", jerr)
		}
		out = append(out, CoreRow{TS: ts.UTC(), PerCore: cores})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store/monitoring: core rows: %w", err)
	}
	return out, nil
}

// MountLastPerBucket 逐挂载点容量时段末值（SQL #3：bucket + mount 取 MAX(ts)
// 所在行的 total_bytes / used_bytes，D-11 容量取末值）。
func (r *HistoryRepo) MountLastPerBucket(ctx context.Context, from, to time.Time, step int) ([]MountLast, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT b.bucket, m.mount, m.total_bytes, m.used_bytes
		 FROM (
		   SELECT (CAST(strftime('%s', ts) AS INTEGER) / ?) * ? AS bucket, mount, MAX(ts) AS mts
		   FROM monitoring_minute_mount WHERE ts >= ? AND ts < ?
		   GROUP BY bucket, mount
		 ) b
		 JOIN monitoring_minute_mount m ON m.ts = b.mts AND m.mount = b.mount
		 ORDER BY b.bucket, m.mount`,
		step, step, fmtDBTime(from), fmtDBTime(to))
	if err != nil {
		return nil, fmt.Errorf("store/monitoring: mount last per bucket: %w", err)
	}
	defer rows.Close()
	var out []MountLast
	for rows.Next() {
		var m MountLast
		if err := rows.Scan(&m.Bucket, &m.Mount, &m.TotalBytes, &m.UsedBytes); err != nil {
			return nil, fmt.Errorf("store/monitoring: scan mount last: %w", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store/monitoring: mount last rows: %w", err)
	}
	return out, nil
}

// AggregateDisks 逐磁盘读写速率按（桶, 磁盘）均值聚合；device 非空时按设备过滤
// （SQL #3，表名与列名均为编译期字面量）。
func (r *HistoryRepo) AggregateDisks(ctx context.Context, from, to time.Time, step int, device string) ([]DeviceAgg, error) {
	q := `SELECT (CAST(strftime('%s', ts) AS INTEGER) / ?) * ? AS bucket, device, AVG(read_bps), AVG(write_bps)
	      FROM monitoring_minute_disk WHERE ts >= ? AND ts < ?`
	args := []any{step, step, fmtDBTime(from), fmtDBTime(to)}
	if device != "" {
		q += ` AND device = ?`
		args = append(args, device)
	}
	q += ` GROUP BY bucket, device ORDER BY bucket, device`
	return r.queryDeviceAgg(ctx, q, args...)
}

// AggregateNets 逐网卡收发速率按（桶, 网卡）均值聚合；iface 非空时按接口过滤。
func (r *HistoryRepo) AggregateNets(ctx context.Context, from, to time.Time, step int, iface string) ([]DeviceAgg, error) {
	q := `SELECT (CAST(strftime('%s', ts) AS INTEGER) / ?) * ? AS bucket, interface, AVG(up_bps), AVG(down_bps)
	      FROM monitoring_minute_net WHERE ts >= ? AND ts < ?`
	args := []any{step, step, fmtDBTime(from), fmtDBTime(to)}
	if iface != "" {
		q += ` AND interface = ?`
		args = append(args, iface)
	}
	q += ` GROUP BY bucket, interface ORDER BY bucket, interface`
	return r.queryDeviceAgg(ctx, q, args...)
}

func (r *HistoryRepo) queryDeviceAgg(ctx context.Context, q string, args ...any) ([]DeviceAgg, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("store/monitoring: aggregate device io: %w", err)
	}
	defer rows.Close()
	var out []DeviceAgg
	for rows.Next() {
		var d DeviceAgg
		var a, b sql.NullFloat64
		if err := rows.Scan(&d.Bucket, &d.Device, &a, &b); err != nil {
			return nil, fmt.Errorf("store/monitoring: scan device io: %w", err)
		}
		d.A, d.B = nullF64(a), nullF64(b)
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store/monitoring: device io rows: %w", err)
	}
	return out, nil
}

// Devices 返回落库明细中出现过的设备清单（SQL #4：DISTINCT，按名称排序）。
// kind ∈ {"disk","net"}（其余返回空）。
func (r *HistoryRepo) Devices(ctx context.Context, kind string) ([]string, error) {
	var q string
	switch kind {
	case "disk":
		q = `SELECT DISTINCT device FROM monitoring_minute_disk ORDER BY device`
	case "net":
		q = `SELECT DISTINCT interface FROM monitoring_minute_net ORDER BY interface`
	default:
		return []string{}, nil
	}
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("store/monitoring: devices %s: %w", kind, err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("store/monitoring: scan device: %w", err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store/monitoring: devices %s rows: %w", kind, err)
	}
	return out, nil
}

// Earliest 返回落库最早一分钟（无数据返回 nil, nil）。
func (r *HistoryRepo) Earliest(ctx context.Context) (*time.Time, error) {
	var raw any
	if err := r.db.QueryRowContext(ctx, `SELECT MIN(ts) FROM monitoring_minute`).Scan(&raw); err != nil {
		return nil, fmt.Errorf("store/monitoring: earliest minute: %w", err)
	}
	t, err := flexTimePtr(raw)
	if err != nil {
		return nil, fmt.Errorf("store/monitoring: earliest minute: %w", err)
	}
	return t, nil
}

// DataBytes 监控历史各表占用估算（SQL #7）：优先 dbstat 按表页大小求和，不可用
// 时回落 PRAGMA page_count × page_size（整库估算）。
func (r *HistoryRepo) DataBytes(ctx context.Context) (int64, error) {
	var total int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(pgsize), 0) FROM dbstat
		 WHERE name IN ('monitoring_minute','monitoring_minute_mount','monitoring_minute_disk','monitoring_minute_net')`).Scan(&total)
	if err == nil {
		return total, nil
	}
	var pages, size int64
	if perr := r.db.QueryRowContext(ctx, `PRAGMA page_count`).Scan(&pages); perr != nil {
		return 0, nil // 估算失败不阻断读取（按 0 呈现）
	}
	if serr := r.db.QueryRowContext(ctx, `PRAGMA page_size`).Scan(&size); serr != nil {
		return 0, nil
	}
	return pages * size, nil
}

func floatArg(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func intArg(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullF64(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}

func flexTimePtr(v any) (*time.Time, error) {
	if v == nil {
		return nil, nil
	}
	t, err := flexTime(v)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func flexStringPtr(v any) *string {
	switch s := v.(type) {
	case nil:
		return nil
	case string:
		return &s
	case []byte:
		str := string(s)
		return &str
	default:
		return nil
	}
}
