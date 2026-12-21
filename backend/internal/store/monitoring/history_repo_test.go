package monitoring

import (
	"context"
	"errors"
	"testing"
	"time"
)

func f64p(v float64) *float64 { return &v }
func i64p(v int64) *int64     { return &v }

// ---- 迁移 037：历史落库仓储 ----

func TestHistoryRepoSettingLifecycle(t *testing.T) {
	db := newPrefDB(t)
	repo := NewHistoryRepo(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC)

	// 迁移不含种子行（W-05）：建库后单行表为空；EnsureSingleton 幂等写入 id=1 / 30 天。
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM monitoring_history_setting`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("table rows after migrate = %d err=%v, want 0 (no seed row)", n, err)
	}
	for i := 0; i < 2; i++ {
		if err := repo.EnsureSingleton(ctx, now); err != nil {
			t.Fatalf("ensure singleton #%d: %v", i, err)
		}
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM monitoring_history_setting`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("singleton rows = %d err=%v, want 1", n, err)
	}
	set, err := repo.GetSetting(ctx)
	if err != nil || set.RetentionDays != DefaultRetentionDays || set.LastCleanupAt != nil || set.LastCleanupRaw != nil || !set.UpdatedAt.Equal(now) {
		t.Fatalf("setting = %+v err=%v", set, err)
	}
	// 修改保留天数（updated_at 同写）。
	later := now.Add(time.Hour)
	if err := repo.SetRetentionDays(ctx, 90, later); err != nil {
		t.Fatalf("set retention: %v", err)
	}
	set, _ = repo.GetSetting(ctx)
	if set.RetentionDays != 90 || !set.UpdatedAt.Equal(later) {
		t.Fatalf("after update = %+v", set)
	}
	// 清理结果写回（成功无 error 键 / 失败附 error 键）。
	if err := repo.SetCleanupResult(ctx, later.Add(time.Minute), 42, ""); err != nil {
		t.Fatal(err)
	}
	set, _ = repo.GetSetting(ctx)
	if set.LastCleanupAt == nil || !set.LastCleanupAt.Equal(later.Add(time.Minute)) || set.LastCleanupRaw == nil || *set.LastCleanupRaw != `{"deletedRows":42}` {
		t.Fatalf("cleanup info = %+v raw=%v", set.LastCleanupAt, set.LastCleanupRaw)
	}
	if err := repo.SetCleanupResult(ctx, later.Add(2*time.Minute), 0, "disk full"); err != nil {
		t.Fatal(err)
	}
	set, _ = repo.GetSetting(ctx)
	if set.LastCleanupRaw == nil || *set.LastCleanupRaw != `{"deletedRows":0,"error":"disk full"}` {
		t.Fatalf("cleanup failure info = %q", *set.LastCleanupRaw)
	}
	// CHECK：保留天数 7~365。
	if _, err := db.Exec(`UPDATE monitoring_history_setting SET retention_days = 6 WHERE id = 1`); err == nil {
		t.Fatal("retention_days=6 must violate CHECK")
	}
	if _, err := db.Exec(`UPDATE monitoring_history_setting SET retention_days = 366 WHERE id = 1`); err == nil {
		t.Fatal("retention_days=366 must violate CHECK")
	}
}

func TestHistoryRepoWriteQueryPurge(t *testing.T) {
	db := newPrefDB(t)
	repo := NewHistoryRepo(db)
	ctx := context.Background()
	base := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

	write := func(min int, cpu, mem float64, used int64) {
		t.Helper()
		row := MinuteRow{
			TS: base.Add(time.Duration(min) * time.Minute), CPUTotal: f64p(cpu), CPUPerCore: []float64{cpu, cpu + 1},
			MemUsedBytes: i64p(used), MemTotalBytes: i64p(1000), MemUsedPercent: f64p(mem),
			Load1: f64p(1.0 + float64(min)), Load5: f64p(2), Load15: f64p(3),
			DiskIOReadBps: i64p(100), DiskIOWriteBps: i64p(200), NetUpBps: i64p(10), NetDownBps: i64p(20),
			Mounts: []MinuteMount{{Mount: "/", TotalBytes: 1000, UsedBytes: used}, {Mount: "/data", TotalBytes: 5000, UsedBytes: 2000}},
			Disks:  []MinuteDisk{{Device: "sda", ReadBps: 100, WriteBps: 200}, {Device: "sdb", ReadBps: 1, WriteBps: 2}},
			Nets:   []MinuteNet{{Interface: "eth0", UpBps: 10, DownBps: 20}},
		}
		if err := repo.WriteMinute(ctx, row); err != nil {
			t.Fatalf("write minute %d: %v", min, err)
		}
	}
	// 三分钟：10:00、10:01、10:02。
	write(0, 10, 50, 100)
	write(1, 30, 60, 150)
	write(2, 20, 70, 300)
	// 幂等重放（I-13）：同 ts 再写被跳过（值不变、明细不重复）。
	if err := repo.WriteMinute(ctx, MinuteRow{TS: base, CPUTotal: f64p(99), Mounts: []MinuteMount{{Mount: "/", TotalBytes: 1, UsedBytes: 1}}}); err != nil {
		t.Fatalf("duplicate write: %v", err)
	}
	var cnt int
	if err := db.QueryRow(`SELECT COUNT(*) FROM monitoring_minute`).Scan(&cnt); err != nil || cnt != 3 {
		t.Fatalf("minute rows = %d err=%v", cnt, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM monitoring_minute_mount WHERE mount = '/'`).Scan(&cnt); err != nil || cnt != 3 {
		t.Fatalf("mount rows = %d err=%v", cnt, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM monitoring_minute_disk`).Scan(&cnt); err != nil || cnt != 6 {
		t.Fatalf("disk rows = %d err=%v", cnt, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM monitoring_minute_net`).Scan(&cnt); err != nil || cnt != 3 {
		t.Fatalf("net rows = %d err=%v", cnt, err)
	}
	var cpu float64
	if err := db.QueryRow(`SELECT cpu_total FROM monitoring_minute WHERE ts = ?`, fmtDBTime(base)).Scan(&cpu); err != nil || cpu != 10 {
		t.Fatalf("duplicate write must not overwrite: cpu=%v err=%v", cpu, err)
	}

	// 最早一分钟。
	earliest, err := repo.Earliest(ctx)
	if err != nil || earliest == nil || !earliest.Equal(base) {
		t.Fatalf("earliest = %v err=%v", earliest, err)
	}
	// 设备清单（SQL #4：DISTINCT 排序）。
	disks, err := repo.Devices(ctx, "disk")
	if err != nil || len(disks) != 2 || disks[0] != "sda" || disks[1] != "sdb" {
		t.Fatalf("devices disk = %v err=%v", disks, err)
	}
	nets, err := repo.Devices(ctx, "net")
	if err != nil || len(nets) != 1 || nets[0] != "eth0" {
		t.Fatalf("devices net = %v err=%v", nets, err)
	}

	// 主表均值聚合（step=60：逐分钟桶）。
	aggs, err := repo.AggregateMain(ctx, base, base.Add(3*time.Minute), 60)
	if err != nil || len(aggs) != 3 {
		t.Fatalf("aggregate main = %+v err=%v", aggs, err)
	}
	if aggs[0].Bucket != base.Unix() || aggs[0].CPUTotal == nil || *aggs[0].CPUTotal != 10 || *aggs[0].MemPercent != 50 || *aggs[0].Load1 != 1 {
		t.Fatalf("agg[0] = %+v", aggs[0])
	}
	if aggs[2].Bucket != base.Add(2*time.Minute).Unix() || *aggs[2].CPUTotal != 20 || *aggs[2].Load15 != 3 {
		t.Fatalf("agg[2] = %+v", aggs[2])
	}
	// 降采样：step=180（3 分钟一个桶）→ 1 个桶，均值 = (10+30+20)/3 = 20。
	aggs, err = repo.AggregateMain(ctx, base, base.Add(3*time.Minute), 180)
	if err != nil || len(aggs) != 1 || *aggs[0].CPUTotal != 20 || *aggs[0].MemPercent != 60 {
		t.Fatalf("aggregate step 180 = %+v err=%v", aggs, err)
	}

	// 分核原始行。
	cores, err := repo.CoreRows(ctx, base, base.Add(3*time.Minute))
	if err != nil || len(cores) != 3 || len(cores[0].PerCore) != 2 || cores[0].PerCore[1] != 11 {
		t.Fatalf("core rows = %+v err=%v", cores, err)
	}

	// 容量末值：3 分钟一个桶 → 取桶内最后一行（used=300）。
	last, err := repo.MountLastPerBucket(ctx, base, base.Add(3*time.Minute), 180)
	if err != nil || len(last) != 2 {
		t.Fatalf("mount last = %+v err=%v", last, err)
	}
	for _, m := range last {
		if m.Mount == "/" && m.UsedBytes != 300 {
			t.Fatalf("mount / must take last value 300, got %d", m.UsedBytes)
		}
		if m.Mount == "/data" && m.UsedBytes != 2000 {
			t.Fatalf("mount /data used = %d", m.UsedBytes)
		}
	}

	// 明细表按设备聚合 + device 过滤。
	devAgg, err := repo.AggregateDisks(ctx, base, base.Add(3*time.Minute), 180, "sda")
	if err != nil || len(devAgg) != 1 || devAgg[0].Device != "sda" || *devAgg[0].A != 100 || *devAgg[0].B != 200 {
		t.Fatalf("aggregate disks = %+v err=%v", devAgg, err)
	}
	allDev, err := repo.AggregateDisks(ctx, base, base.Add(3*time.Minute), 60, "")
	if err != nil || len(allDev) != 6 {
		t.Fatalf("aggregate disks all = %d err=%v", len(allDev), err)
	}
	netAgg, err := repo.AggregateNets(ctx, base, base.Add(3*time.Minute), 60, "eth0")
	if err != nil || len(netAgg) != 3 || *netAgg[1].A != 10 || *netAgg[1].B != 20 {
		t.Fatalf("aggregate nets = %+v err=%v", netAgg, err)
	}

	// 保留清理：cutoff=base+1min 删除 10:00 一行及其明细。
	deleted, err := repo.PurgeBefore(ctx, base.Add(time.Minute))
	if err != nil || deleted != 1 {
		t.Fatalf("purge deleted=%d err=%v", deleted, err)
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM monitoring_minute`).Scan(&cnt)
	if cnt != 2 {
		t.Fatalf("minute rows after purge = %d", cnt)
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM monitoring_minute_mount`).Scan(&cnt)
	if cnt != 4 {
		t.Fatalf("mount rows after purge = %d, want 4", cnt)
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM monitoring_minute_disk`).Scan(&cnt)
	if cnt != 4 {
		t.Fatalf("disk rows after purge = %d, want 4", cnt)
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM monitoring_minute_net`).Scan(&cnt)
	if cnt != 2 {
		t.Fatalf("net rows after purge = %d, want 2", cnt)
	}
	earliest, _ = repo.Earliest(ctx)
	if earliest == nil || !earliest.Equal(base.Add(time.Minute)) {
		t.Fatalf("earliest after purge = %v", earliest)
	}
	// 数据占用估算不报错（非负）。
	if b, err := repo.DataBytes(ctx); err != nil || b < 0 {
		t.Fatalf("data bytes = %d err=%v", b, err)
	}
}

// ---- 迁移 038：通知渠道与发送记录仓储 ----

func TestNotifyRepoChannelsAndLogs(t *testing.T) {
	db := newPrefDB(t)
	chRepo := NewNotifyChannelRepo(db)
	logRepo := NewNotifyLogRepo(db)
	ruleRepo := NewAlertRepo(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)

	// 空库。
	if n, err := chRepo.Count(ctx); err != nil || n != 0 {
		t.Fatalf("count empty = %d err=%v", n, err)
	}
	if ch, err := chRepo.GetByID(ctx, 1); err != nil || ch != nil {
		t.Fatalf("get missing = %+v err=%v", ch, err)
	}

	// 新增 + 唯一约束（I-17）。
	id1, err := chRepo.Create(ctx, NotifyChannel{
		Name: "ops-mail", Type: "smtp", Enabled: true, RuleIDs: []int64{1, 2}, NotifyRecover: true,
		Config: `{"host":"smtp.example.com","port":587}`, SecretCipher: []byte{1, 2, 3},
	}, now)
	if err != nil || id1 <= 0 {
		t.Fatalf("create = %d err=%v", id1, err)
	}
	if _, err := chRepo.Create(ctx, NotifyChannel{Name: "ops-mail", Type: "webhook", Config: "{}"}, now); !errors.Is(err, ErrNotifyChannelNameTaken) {
		t.Fatalf("duplicate name err = %v, want ErrNotifyChannelNameTaken", err)
	}
	id2, err := chRepo.Create(ctx, NotifyChannel{Name: "hook", Type: "webhook", Enabled: true, RuleIDs: []int64{2}, NotifyRecover: false, Config: `{"url":"https://hook.example.com/x"}`}, now)
	if err != nil {
		t.Fatalf("create 2: %v", err)
	}
	got, err := chRepo.GetByID(ctx, id1)
	if err != nil || got == nil || got.Name != "ops-mail" || got.Type != "smtp" || !got.Enabled || !got.NotifyRecover ||
		len(got.RuleIDs) != 2 || got.RuleIDs[0] != 1 || len(got.SecretCipher) != 3 || got.Config == "" {
		t.Fatalf("get by id = %+v err=%v", got, err)
	}
	byName, err := chRepo.GetByName(ctx, "hook")
	if err != nil || byName == nil || byName.ID != id2 || byName.NotifyRecover || byName.SecretCipher != nil {
		t.Fatalf("get by name = %+v err=%v", byName, err)
	}
	if n, _ := chRepo.Count(ctx); n != 2 {
		t.Fatalf("count = %d", n)
	}
	// 更新（含机密整体替换）+ 名称冲突。
	upd := *byName
	upd.Name = "hook-2"
	upd.RuleIDs = []int64{1, 2}
	upd.SecretCipher = []byte{9, 9}
	if err := chRepo.Update(ctx, upd, now.Add(time.Minute)); err != nil {
		t.Fatalf("update: %v", err)
	}
	got2, _ := chRepo.GetByID(ctx, id2)
	if got2.Name != "hook-2" || len(got2.RuleIDs) != 2 || len(got2.SecretCipher) != 2 || !got2.UpdatedAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("after update = %+v", got2)
	}
	clash := upd
	clash.Name = "ops-mail"
	if err := chRepo.Update(ctx, clash, now); !errors.Is(err, ErrNotifyChannelNameTaken) {
		t.Fatalf("update clash err = %v", err)
	}
	missing := upd
	missing.ID = 999
	if err := chRepo.Update(ctx, missing, now); !errors.Is(err, ErrNotifyChannelNotFound) {
		t.Fatalf("update missing err = %v", err)
	}

	// 规则删除编排（I-10）：同事务删规则 + 从所有渠道 rule_ids 移除该标识。
	r1, _ := ruleRepo.InsertAlertRule(ctx, "cpu", 90, 5, true)
	r2, _ := ruleRepo.InsertAlertRule(ctx, "mem", 80, 5, true)
	if _, err := chRepo.Create(ctx, NotifyChannel{Name: "third", Type: "wecom", Enabled: true, RuleIDs: []int64{r1.ID, r2.ID}, NotifyRecover: true, Config: "{}"}, now); err != nil {
		t.Fatal(err)
	}
	// 让渠道绑定真实规则 id 后删除 r1。
	var firstID int64
	if err := db.QueryRow(`SELECT id FROM monitoring_notify_channel WHERE name = 'ops-mail'`).Scan(&firstID); err != nil {
		t.Fatal(err)
	}
	if err := ruleRepo.DeleteAlertRuleAndUnbindChannels(ctx, r1.ID); err != nil {
		t.Fatalf("delete rule and unbind: %v", err)
	}
	if err := ruleRepo.DeleteAlertRuleAndUnbindChannels(ctx, r1.ID); !errors.Is(err, ErrAlertRuleNotFound) {
		t.Fatalf("second delete err = %v", err)
	}
	for _, name := range []string{"third", "hook-2", "ops-mail"} {
		ch, _ := chRepo.GetByName(ctx, name)
		if ch == nil || len(ch.RuleIDs) != 1 || ch.RuleIDs[0] != r2.ID {
			t.Fatalf("channel %s rule_ids after rule delete = %+v", name, ch)
		}
	}
	// 单独移除规则标识（SQL #9）：三个渠道都绑定 r2 → 全部被更新。
	n, err := chRepo.RemoveRuleFromChannels(ctx, r2.ID, now)
	if err != nil || n != 3 {
		t.Fatalf("remove rule from channels n=%d err=%v", n, err)
	}
	if ch, _ := chRepo.GetByName(ctx, "third"); ch == nil || len(ch.RuleIDs) != 0 || ch.RuleIDs == nil {
		t.Fatalf("third channel rule_ids after remove = %+v", ch)
	}

	// 发送记录：追加 + 分页筛选（id 倒序）+ 30 天清理。
	ruleID := r2.ID
	label := "内存使用率超过 80%，持续 5 分钟"
	httpStatus := int64(500)
	errSummary := "HTTP 500: boom"
	for i := 0; i < 5; i++ {
		kind := "alert"
		if i%2 == 1 {
			kind = "test"
		}
		status := "success"
		var hs *int64
		var es *string
		if i == 2 {
			status, hs, es = "failure", &httpStatus, &errSummary
		}
		_, err := logRepo.Append(ctx, NotifyLog{
			Kind: kind, ChannelID: id1, ChannelName: "ops-mail", ChannelType: "smtp",
			RuleID: &ruleID, RuleLabel: &label, Status: status, Attempts: 2, HTTPStatus: hs,
			ErrorSummary: es, DurationMs: int64(100 + i), CreatedAt: now.Add(time.Duration(i) * time.Hour),
		})
		if err != nil {
			t.Fatalf("append log %d: %v", i, err)
		}
	}
	// test 记录 rule_id 为空（NULL）。
	if _, err := logRepo.Append(ctx, NotifyLog{Kind: "test", ChannelID: id2, ChannelName: "hook-2", ChannelType: "webhook", Status: "success", Attempts: 1, DurationMs: 5, CreatedAt: now.Add(10 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	logs, total, err := logRepo.Search(ctx, NotifyLogFilter{}, 0, 3)
	if err != nil || total != 6 || len(logs) != 3 {
		t.Fatalf("search all = %d/%d err=%v", len(logs), total, err)
	}
	if logs[0].ID < logs[1].ID || logs[0].Kind != "test" || logs[0].RuleID != nil {
		t.Fatalf("order/content = %+v", logs[0])
	}
	// 筛选：channelId + status + kind + 时间窗。
	chFilter := int64(id1)
	logs, total, _ = logRepo.Search(ctx, NotifyLogFilter{ChannelID: &chFilter, Status: "failure"}, 0, 10)
	if total != 1 || len(logs) != 1 || logs[0].ErrorSummary == nil || *logs[0].ErrorSummary != errSummary ||
		logs[0].HTTPStatus == nil || *logs[0].HTTPStatus != 500 || logs[0].Attempts != 2 || logs[0].RuleID == nil || *logs[0].RuleID != ruleID {
		t.Fatalf("failure logs = %+v total=%d", logs, total)
	}
	logs, total, _ = logRepo.Search(ctx, NotifyLogFilter{Kind: "test"}, 0, 10)
	if total != 3 {
		t.Fatalf("kind=test total = %d", total)
	}
	from := now.Add(2 * time.Hour)
	to := now.Add(3 * time.Hour)
	logs, total, _ = logRepo.Search(ctx, NotifyLogFilter{From: &from, To: &to}, 0, 10)
	if total != 2 || len(logs) != 2 {
		t.Fatalf("time window total = %d logs=%+v", total, logs)
	}
	// 分页 offset。
	if logs, total, _ := logRepo.Search(ctx, NotifyLogFilter{}, 5, 10); total != 6 || len(logs) != 1 {
		t.Fatalf("offset page = %d/%d", len(logs), total)
	}
	// 清理：now+2h 之前删除前 2 条（10:00、11:00）。
	purged, err := logRepo.PurgeBefore(ctx, now.Add(2*time.Hour))
	if err != nil || purged != 2 {
		t.Fatalf("purge logs = %d err=%v", purged, err)
	}
	if _, total, _ := logRepo.Search(ctx, NotifyLogFilter{}, 0, 10); total != 4 {
		t.Fatalf("total after purge = %d", total)
	}

	// 渠道删除：发送记录不级联（I-11）。
	if err := chRepo.Delete(ctx, id2); err != nil {
		t.Fatalf("delete channel: %v", err)
	}
	if err := chRepo.Delete(ctx, id2); !errors.Is(err, ErrNotifyChannelNotFound) {
		t.Fatalf("second delete err = %v", err)
	}
	chFilter2 := int64(id2)
	if logs, total, _ := logRepo.Search(ctx, NotifyLogFilter{ChannelID: &chFilter2}, 0, 10); total != 1 || len(logs) != 1 || logs[0].ChannelName != "hook-2" {
		t.Fatalf("logs after channel delete = %+v total=%d", logs, total)
	}
}
