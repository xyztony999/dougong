package cronback

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/cronx"
	"github.com/dougong/dougong/backend/internal/errcode"
	storecron "github.com/dougong/dougong/backend/internal/store/cronback"
)

// unavailableTab 模拟主机未安装 crontab（cronx gateway lookupErr 链路）。
type unavailableTab struct{ *fakeTab }

func (unavailableTab) List(context.Context) (*cronx.TabProjection, error) {
	// 镜像 cronx.Gateway.ReadRaw 对 lookupErr 的包装形态（含哨兵 %w 链）。
	return nil, fmt.Errorf("%w: locate crontab binary %q: exec: not found",
		cronx.ErrCrontabUnavailable, "crontab")
}

// v0.7 缺陷修复（Gate 1 W-05 / D0 §8.3）：主机未安装 crontab / crontab 不可读
// 时，GET /cron/job/list 返回空列表（HTTP 200、code 0、items=[]），不返回
// INTERNAL、不新增错误码——「没有 crontab」对操作者等价于「没有计划任务」。
// 写接口（create/update/delete）失败语义不变。
func TestListCronJobsCrontabUnavailableReturnsEmpty(t *testing.T) {
	env := newEnv(t, "")
	env.svc.tab = unavailableTab{&fakeTab{}}
	data, err := env.svc.ListCronJobs(context.Background())
	if err != nil {
		t.Fatalf("list with unavailable crontab err = %v, want empty list (no error)", err)
	}
	if data == nil || len(data.Items) != 0 {
		t.Fatalf("items = %+v, want empty non-nil slice", data)
	}
	if data.SystemEntries.CronDFiles == nil || data.SystemEntries.CronDirs == nil {
		t.Fatalf("systemEntries partitions nil, want empty slices (JSON [])")
	}
}

// ---- v0.7 增量（detail / 启停 / 引擎门槛 / U5 行为回归）----

// fakeArchEngines 可配置引擎与连接方式的实例档案替身（D-18 门槛用）。
type fakeArchEngines struct {
	engines   map[int64]string
	connModes map[int64]string
}

func (f fakeArchEngines) InstanceArchive(_ context.Context, id int64) (InstanceArchiveInfo, error) {
	engine, ok := f.engines[id]
	if !ok {
		return InstanceArchiveInfo{}, nil
	}
	cm := f.connModes[id]
	if cm == "" {
		cm = "tcp"
	}
	return InstanceArchiveInfo{Found: true, Engine: engine, ConnMode: cm, InstanceName: "inst"}, nil
}

// TestBackupEligibilityGate 可备份引擎门槛（I-12/D-18；v2.3 扩 postgres）：
// redis 拒、mongodb/postgres socket 拒、mongodb/postgres tcp 与 mysql 族放行
// （保存期前移，CB_001 字段错误中英双语文案）。
func TestBackupEligibilityGate(t *testing.T) {
	env := newEnv(t, "")
	env.svc.instArchive = fakeArchEngines{engines: map[int64]string{
		1: "redis", 2: "mongodb", 3: "mongodb", 4: "mariadb",
		5: "postgres", 6: "postgres", 7: "mysql",
	}, connModes: map[int64]string{2: "socket", 3: "tcp", 5: "tcp", 6: "socket"}}
	ctx := context.Background()
	cases := []struct {
		id        int64
		allowed   bool
		contain   string
		containEn string
	}{
		{1, false, "Redis 实例不支持作为备份源", "Redis instances cannot be used as a backup source"},
		{2, false, "socket 连接方式的 MongoDB 实例暂不支持备份", "Socket-mode MongoDB instances cannot be backed up yet"},
		{3, true, "", ""},
		{4, true, "", ""},
		{5, true, "", ""},
		{6, false, "socket 连接方式的 PostgreSQL 实例暂不支持备份，请改用 TCP 连接方式的实例档案",
			"Socket-mode PostgreSQL instances cannot be backed up yet; please use a TCP instance profile instead"},
		{7, true, "", ""},
	}
	for _, tc := range cases {
		req := validReq()
		req.SourceItems = []SourceItemReq{{Type: "database", InstanceID: tc.id}}
		_, ec := env.svc.validateJobDef(ctx, req)
		if tc.allowed {
			if ec != nil {
				t.Fatalf("instance %d should pass, got %v", tc.id, ec)
			}
			continue
		}
		var fe errcode.FieldError
		if ec != nil {
			if vd, ok := ec.Data().(errcode.ValidationData); ok && len(vd.Fields) > 0 {
				fe = vd.Fields[0]
			}
		}
		if ec == nil || ec.Symbol() != "CB_001" || !strings.Contains(fe.Message, tc.contain) {
			t.Fatalf("instance %d: ec = %v (msg=%q), want CB_001 containing %q", tc.id, ec, fe.Message, tc.contain)
		}
		if tc.containEn != "" && !strings.Contains(fe.MessageEn, tc.containEn) {
			t.Fatalf("instance %d: en msg = %q, want containing %q", tc.id, fe.MessageEn, tc.containEn)
		}
		if fe.Field != "sourceItems" {
			t.Fatalf("instance %d: field = %q, want sourceItems", tc.id, fe.Field)
		}
	}
}

// TestBackupEligibilityPostgresLocalized 英文请求下 postgres socket 文案为英文。
func TestBackupEligibilityPostgresLocalized(t *testing.T) {
	env := newEnv(t, "")
	env.svc.instArchive = fakeArchEngines{engines: map[int64]string{6: "postgres"}, connModes: map[int64]string{6: "socket"}}
	req := validReq()
	req.SourceItems = []SourceItemReq{{Type: "database", InstanceID: 6}}
	_, ec := env.svc.validateJobDef(context.Background(), req)
	if ec == nil || ec.Symbol() != "CB_001" {
		t.Fatalf("ec = %v, want CB_001", ec)
	}
	loc := ec.Localized("en-US")
	vd, ok := loc.Data().(errcode.ValidationData)
	if !ok || len(vd.Fields) == 0 {
		t.Fatalf("localized data = %#v", loc.Data())
	}
	if vd.Fields[0].Message != "Socket-mode PostgreSQL instances cannot be backed up yet; please use a TCP instance profile instead" {
		t.Fatalf("en message = %q", vd.Fields[0].Message)
	}
}

// TestBackupJobDetailStructuredFields detail 结构化回填（D-15）：rsync 端口
// 0→22 回填、database 项 engine 解析、悬空实例 engine=null、CB_004。
func TestBackupJobDetailStructuredFields(t *testing.T) {
	env := newEnv(t, "")
	ctx := context.Background()
	req := validReq()
	req.TargetType = "rsync"
	req.TargetConfig = TargetConfigDTO{Host: "bk.example.com", User: "root", Path: "/vol/bk"}
	created, err := env.svc.CreateBackupJob(ctx, nil, req)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	detail, err := env.svc.BackupJobDetail(ctx, created.ID)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if !detail.Enabled || detail.TargetType != "rsync" {
		t.Fatalf("detail head wrong: %+v", detail)
	}
	if detail.TargetConfig.Port == nil || *detail.TargetConfig.Port != 22 ||
		detail.TargetConfig.Host == nil || *detail.TargetConfig.Host != "bk.example.com" {
		t.Fatalf("rsync targetConfig = %+v, want port 22 + host", detail.TargetConfig)
	}
	if len(detail.SourceItems) != 2 {
		t.Fatalf("sourceItems = %d, want 2", len(detail.SourceItems))
	}
	dbItem := detail.SourceItems[1]
	if dbItem.InstanceID == nil || *dbItem.InstanceID != 7 || dbItem.Engine == nil || *dbItem.Engine != "mysql" {
		t.Fatalf("database item = %+v, want instanceId 7 + engine mysql", dbItem)
	}
	if dbItem.Database == nil || *dbItem.Database != "shop" {
		t.Fatalf("database key = %v, want shop", dbItem.Database)
	}
	if detail.NextFireAt == nil {
		t.Fatalf("enabled detail nextFireAt = null")
	}
	if _, err := time.Parse(time.RFC3339, detail.CreatedAt); err != nil {
		t.Fatalf("createdAt = %q not RFC3339: %v", detail.CreatedAt, err)
	}
	// 悬空实例（D-12 弱引用合法态）：engine=null 如实。
	dangling, ec := env.svc.validateJobDef(ctx, &BackupJobReq{
		Name: "dangling-ok", SourceItems: []SourceItemReq{{Type: "site_dir", Path: "/var/www/x"}},
		TargetType: "local", TargetConfig: TargetConfigDTO{Path: "/var/bk"},
		RetentionCount: 2, ScheduleCron: "0 4 * * *",
	})
	if ec != nil {
		t.Fatalf("build dangling job: %v", ec)
	}
	dangling.SourceItems = []storecron.SourceItem{{Type: "database", InstanceID: 99}}
	id, err := env.st.Job().Create(ctx, dangling, env.svc.clock())
	if err != nil {
		t.Fatalf("seed dangling job: %v", err)
	}
	d2, err := env.svc.BackupJobDetail(ctx, id)
	if err != nil {
		t.Fatalf("dangling detail: %v", err)
	}
	if d2.SourceItems[0].Engine != nil {
		t.Fatalf("dangling engine = %v, want null", *d2.SourceItems[0].Engine)
	}
	// 不存在 → CB_004。
	if _, err := env.svc.BackupJobDetail(ctx, 404); mustEC(t, err).Symbol() != "CB_004" {
		t.Fatalf("missing detail want CB_004, got %v", err)
	}
}

// TestSetBackupJobEnabledIdempotentAndAudit 启停编排（D-16）：首次翻转写库+
// 审计同事务；重复提交幂等（不写库不写审计）；停用后 nextFireAt=null；
// 不存在 CB_004。
func TestSetBackupJobEnabledIdempotentAndAudit(t *testing.T) {
	env := newEnv(t, "")
	ctx := context.Background()
	created, err := env.svc.CreateBackupJob(ctx, nil, validReq())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	// 停用（首次）：写库 + 审计。
	res, err := env.svc.SetBackupJobEnabled(ctx, nil, created.ID, false)
	if err != nil {
		t.Fatalf("disable: %v", err)
	}
	if res.Enabled {
		t.Fatalf("disable result enabled = true")
	}
	if rows := auditRows(t, env.audit, "backup_job_disabled"); len(rows) != 1 {
		t.Fatalf("disabled audit rows = %d, want 1", len(rows))
	}
	job, _ := env.st.Job().GetByID(ctx, created.ID)
	if job.Enabled {
		t.Fatalf("job.Enabled = true after disable")
	}
	list, err := env.svc.ListBackupJobs(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if list.Items[0].NextFireAt != nil {
		t.Fatalf("disabled nextFireAt = %v, want null", *list.Items[0].NextFireAt)
	}
	detail, err := env.svc.BackupJobDetail(ctx, created.ID)
	if err != nil {
		t.Fatalf("disabled detail: %v", err)
	}
	if detail.NextFireAt != nil {
		t.Fatalf("disabled detail nextFireAt = %v, want null", *detail.NextFireAt)
	}
	// 幂等：再次停用 → 无操作（审计不增加）。
	if _, err := env.svc.SetBackupJobEnabled(ctx, nil, created.ID, false); err != nil {
		t.Fatalf("disable again: %v", err)
	}
	if rows := auditRows(t, env.audit, "backup_job_disabled"); len(rows) != 1 {
		t.Fatalf("idempotent disable wrote audit: %d rows", len(rows))
	}
	// 启用：审计 backup_job_enabled；列表 enabled=true。
	if _, err := env.svc.SetBackupJobEnabled(ctx, nil, created.ID, true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if rows := auditRows(t, env.audit, "backup_job_enabled"); len(rows) != 1 {
		t.Fatalf("enabled audit rows = %d, want 1", len(rows))
	}
	list, _ = env.svc.ListBackupJobs(ctx)
	if !list.Items[0].Enabled {
		t.Fatalf("list enabled = false after enable")
	}
	// 不存在 → CB_004。
	if _, err := env.svc.SetBackupJobEnabled(ctx, nil, 404, true); mustEC(t, err).Symbol() != "CB_004" {
		t.Fatalf("enable missing want CB_004, got %v", err)
	}
}

// TestSchedulerSkipsDisabledJobsAndManualRunAllowed U5 行为回归：停用任务不
// 参与调度（到期不触发）；手动立即执行不受启停约束（I-11）；重新启用自当时
// 刻重算下次触发。
func TestSchedulerSkipsDisabledJobsAndManualRunAllowed(t *testing.T) {
	env := newEnv(t, "")
	ctx := context.Background()
	created, err := env.svc.CreateBackupJob(ctx, nil, validReq()) // 0 3 * * *
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := env.svc.SetBackupJobEnabled(ctx, nil, created.ID, false); err != nil {
		t.Fatalf("disable: %v", err)
	}
	fixed := time.Date(2026, 11, 16, 4, 0, 30, 0, time.UTC) // 已越过 03:00 触发点
	env.svc.clock = func() time.Time { return fixed }
	state := &schedulerState{next: map[int64]time.Time{}, clock: env.svc.clock}
	env.svc.scheduleTick(ctx, state)
	if l := len(env.svc.queue); l != 0 {
		t.Fatalf("disabled job fired: queue=%d, want 0", l)
	}
	_, total, _ := env.st.Run().Search(ctx, storecron.RunFilter{JobID: &created.ID}, 0, 10)
	if total != 0 {
		t.Fatalf("disabled job runs = %d, want 0", total)
	}
	// 手动立即执行对停用任务可用（I-11：run 接口不读 enabled）。
	res, err := env.svc.RunBackupJob(ctx, nil, created.ID)
	if err != nil {
		t.Fatalf("manual run on disabled job: %v", err)
	}
	if res.RunID == 0 {
		t.Fatalf("manual run id = 0")
	}
	// 重新启用后自当时刻重算下次触发（下一 tick 生效）。
	if _, err := env.svc.SetBackupJobEnabled(ctx, nil, created.ID, true); err != nil {
		t.Fatalf("re-enable: %v", err)
	}
	env.svc.scheduleTick(ctx, state)
	if got := state.next[created.ID]; got.IsZero() || !got.After(fixed) {
		t.Fatalf("re-enabled next = %s, want recalculated from now", got)
	}
}

// TestUpdateBackupJobKeepsEnabled update 不触碰 enabled（D-16：请求体不含
// enabled，整体替换仅定义列）。
func TestUpdateBackupJobKeepsEnabled(t *testing.T) {
	env := newEnv(t, "")
	ctx := context.Background()
	created, err := env.svc.CreateBackupJob(ctx, nil, validReq())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := env.svc.SetBackupJobEnabled(ctx, nil, created.ID, false); err != nil {
		t.Fatalf("disable: %v", err)
	}
	req := validReq()
	req.JobID = created.ID
	req.Name = "renamed"
	if err := env.svc.UpdateBackupJob(ctx, nil, req); err != nil {
		t.Fatalf("update: %v", err)
	}
	job, _ := env.st.Job().GetByID(ctx, created.ID)
	if job.Name != "renamed" {
		t.Fatalf("name = %q, want renamed", job.Name)
	}
	if job.Enabled {
		t.Fatalf("enabled = true after update, want kept false")
	}
}
