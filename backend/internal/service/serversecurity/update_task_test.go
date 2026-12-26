package serversecurity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/store"
	storesec "github.com/dougong/dougong/backend/internal/store/serversecurity"
)

type taskTestEnv struct {
	env   *testEnv
	db    *sql.DB
	store *storesec.Store
}

func (t *taskTestEnv) close() { _ = t.db.Close() }

func newTaskTestEnv(t *testing.T, opts ...envOpt) *taskTestEnv {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ctx := context.Background()
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st := storesec.New(db)
	e := buildTestEnv(t, st, opts...)
	te := &taskTestEnv{env: e, db: db, store: st}
	t.Cleanup(func() { _ = db.Close() })
	return te
}

func TestUpdateListClassification(t *testing.T) {
	e := newTestEnv(t)
	e.pkg.upgradable = []UpgradablePackage{
		{Name: "openssl", CurrentVersion: "3.0.2-1", CandidateVersion: "3.0.2-2", Source: "noble-security", Summary: "SSL toolkit"},
		{Name: "libc6", CurrentVersion: "2.39-1", CandidateVersion: "2.39-2", Source: "bookworm", Origin: "Debian-Security"},
		{Name: "curl", CurrentVersion: "8.5-1", CandidateVersion: "8.5-2", Source: "noble-updates"},
	}
	list, err := e.svc.UpdateList(context.Background())
	if err != nil {
		t.Fatalf("UpdateList: %v", err)
	}
	if list.Manager != "apt" || len(list.SecurityUpdates) != 2 || list.OtherUpgradableCount != 1 {
		t.Fatalf("list = %+v", list)
	}
	if list.SecurityUpdates[0].Name != "openssl" || list.SecurityUpdates[0].Summary == nil || *list.SecurityUpdates[0].Summary != "SSL toolkit" {
		t.Fatalf("security update[0] = %+v", list.SecurityUpdates[0])
	}

	// 通道不可用 → SEC_036；查询失败 → SEC_037。
	e.pkg.channel = SystemChannelInfo{Available: false, Reason: "no manager"}
	if _, err := e.svc.UpdateList(context.Background()); asErrCode(err) != "SEC_036" {
		t.Fatalf("err = %v, want SEC_036", err)
	}
	e.pkg.channel = SystemChannelInfo{Family: "apt", Available: true}
	e.pkg.listErr = errors.New("apt failed")
	if _, err := e.svc.UpdateList(context.Background()); asErrCode(err) != "SEC_037" {
		t.Fatalf("err = %v, want SEC_037", err)
	}
}

func TestUpdateRefresh(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	e.pkg.upgradable = []UpgradablePackage{{Name: "openssl", Source: "noble-security"}}
	if _, err := e.svc.UpdateRefresh(ctx, testActor(), ConfirmRequest{}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	e.pkg.refreshErr = errors.New("network unreachable")
	if _, err := e.svc.UpdateRefresh(ctx, testActor(), ConfirmRequest{ConfirmDanger: true}); asErrCode(err) != "SEC_038" {
		t.Fatalf("err = %v, want SEC_038", err)
	}
	e.pkg.refreshErr = nil
	list, err := e.svc.UpdateRefresh(ctx, testActor(), ConfirmRequest{ConfirmDanger: true})
	if err != nil {
		t.Fatalf("UpdateRefresh: %v", err)
	}
	if len(list.SecurityUpdates) != 1 {
		t.Fatalf("list = %+v", list)
	}
	if _, ok := e.audit.find(AuditActionSecurityUpdateIndexRefreshed); !ok {
		t.Fatal("expected security_update_index_refreshed audit")
	}
}

func TestUpdateInstallValidationAndTask(t *testing.T) {
	var pending []func()
	env := newTaskTestEnv(t, withSpawn(func(f func()) { pending = append(pending, f) }))
	defer env.close()
	e := env.env
	ctx := context.Background()
	e.pkg.upgradable = []UpgradablePackage{
		{Name: "openssl", CurrentVersion: "3.0.2-1", CandidateVersion: "3.0.2-2", Source: "noble-security"},
		{Name: "curl", CurrentVersion: "8.5-1", CandidateVersion: "8.5-2", Source: "noble-updates"},
	}

	// 字段校验：二选一 / 去重。
	badReqs := []UpdateInstallRequest{
		{ConfirmDanger: true},
		{All: true, PackageNames: []string{"openssl"}, ConfirmDanger: true},
		{PackageNames: []string{"openssl", "openssl"}, ConfirmDanger: true},
	}
	for _, req := range badReqs {
		if _, err := e.svc.UpdateInstall(ctx, testActor(), req); asErrCode(err) != "SEC_001" {
			t.Fatalf("req %+v: err = %v, want SEC_001", req, err)
		}
	}
	// 无安全更新（all=true）→ SEC_039。
	e.pkg.upgradable = []UpgradablePackage{{Name: "curl", Source: "noble-updates"}}
	if _, err := e.svc.UpdateInstall(ctx, testActor(), UpdateInstallRequest{All: true, ConfirmDanger: true}); asErrCode(err) != "SEC_039" {
		t.Fatalf("err = %v, want SEC_039", err)
	}
	// 非安全更新包 → SEC_040 data.invalid。
	e.pkg.upgradable = append(e.pkg.upgradable, UpgradablePackage{Name: "openssl", Source: "noble-security"})
	_, err := e.svc.UpdateInstall(ctx, testActor(), UpdateInstallRequest{PackageNames: []string{"openssl", "curl"}, ConfirmDanger: true})
	if asErrCode(err) != "SEC_040" {
		t.Fatalf("err = %v, want SEC_040", err)
	}
	inv, _ := asErrData(err)["invalid"].([]string)
	if len(inv) != 1 || inv[0] != "curl" {
		t.Fatalf("invalid = %#v", asErrData(err)["invalid"])
	}
	// 确认缺失 → SEC_004（首次调用不带 confirmDanger）。
	_, err = e.svc.UpdateInstall(ctx, testActor(), UpdateInstallRequest{PackageNames: []string{"openssl"}})
	if asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	// 确认后创建任务（pending）；再次提交 → SEC_041 在途互斥。
	res, err := e.svc.UpdateInstall(ctx, testActor(), UpdateInstallRequest{PackageNames: []string{"openssl"}, ConfirmDanger: true})
	if err != nil {
		t.Fatalf("UpdateInstall: %v", err)
	}
	if res.TaskID <= 0 || res.Action != TaskActionSecurityUpdateInstall || res.Status != TaskStatusPending || len(res.PackageNames) != 1 {
		t.Fatalf("result = %+v", res)
	}
	if len(pending) != 1 {
		t.Fatalf("dispatched workers = %d, want 1", len(pending))
	}
	_, err = e.svc.UpdateInstall(ctx, testActor(), UpdateInstallRequest{All: true, ConfirmDanger: true})
	if asErrCode(err) != "SEC_041" {
		t.Fatalf("err = %v, want SEC_041", err)
	}
	if asErrData(err)["taskId"] != res.TaskID {
		t.Fatalf("data = %#v, want taskId %d", asErrData(err), res.TaskID)
	}

	// 列表：inFlightTaskId 指向在途任务。
	list, err := e.svc.TaskList(ctx, "", "", "", "")
	if err != nil {
		t.Fatalf("TaskList: %v", err)
	}
	if list.Total != 1 || list.InFlightTaskID == nil || *list.InFlightTaskID != res.TaskID {
		t.Fatalf("task list = %+v", list)
	}
	item := list.Items[0]
	if item.Status != TaskStatusPending || item.RebootRequired != nil || item.SucceededCount != 0 {
		t.Fatalf("task summary = %+v", item)
	}
	// 非法筛选 / 分页 → SEC_001。
	if _, err := e.svc.TaskList(ctx, "bogus", "", "", ""); asErrCode(err) != "SEC_001" {
		t.Fatalf("err = %v, want SEC_001", err)
	}
	if _, err := e.svc.TaskList(ctx, "", "", "0", ""); asErrCode(err) != "SEC_001" {
		t.Fatalf("err = %v, want SEC_001", err)
	}
	// 详情：未终态 rebootRequired=null、packageResults=[]。
	detail, err := e.svc.TaskDetail(ctx, strconv.FormatInt(res.TaskID, 10))
	if err != nil {
		t.Fatalf("TaskDetail: %v", err)
	}
	if detail.RebootRequired != nil || len(detail.PackageResults) != 0 || detail.Error != nil || len(detail.PackageNames) != 1 {
		t.Fatalf("detail = %+v", detail)
	}
	if _, err := e.svc.TaskDetail(ctx, ""); asErrCode(err) != "SEC_001" {
		t.Fatalf("err = %v, want SEC_001", err)
	}
	if _, err := e.svc.TaskDetail(ctx, "999"); asErrCode(err) != "SEC_042" {
		t.Fatalf("err = %v, want SEC_042", err)
	}
}

func TestTaskWorkerSuccessAndFailure(t *testing.T) {
	ctx := context.Background()

	// --- 场景 1：fail2ban 安装成功 ---
	var pending []func()
	env := newTaskTestEnv(t, withSpawn(func(f func()) { pending = append(pending, f) }))
	e := env.env
	e.runner.setMissing(Fail2banClientBin)
	e.pkg.installFn = func(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error) {
		onOutput("Reading package lists...\nSetting up fail2ban (1.0.2) ...\n")
		return SystemInstallResult{
			Packages:   []SystemPackageResult{{Name: "fail2ban", TargetVersion: "1.0.2", Result: "succeeded"}},
			OutputTail: "Setting up fail2ban (1.0.2) ...",
		}, nil
	}
	created, err := e.svc.Fail2banInstall(ctx, testActor(), ConfirmRequest{ConfirmDanger: true})
	if err != nil {
		t.Fatalf("Fail2banInstall: %v", err)
	}
	pending[0]()
	detail, err := e.svc.TaskDetail(ctx, strconv.FormatInt(*created.TaskID, 10))
	if err != nil {
		t.Fatalf("TaskDetail: %v", err)
	}
	if detail.Status != TaskStatusSucceeded || detail.SucceededCount != 1 || detail.FailedCount != 0 {
		t.Fatalf("detail = %+v", detail)
	}
	if detail.RebootRequired == nil || *detail.RebootRequired {
		t.Fatalf("rebootRequired = %v, want false", detail.RebootRequired)
	}
	if detail.Error != nil || len(detail.PackageResults) != 1 || detail.PackageResults[0].TargetVersion == nil || *detail.PackageResults[0].TargetVersion != "1.0.2" {
		t.Fatalf("packageResults = %+v", detail.PackageResults)
	}
	if !strings.Contains(detail.OutputTail, "Setting up fail2ban") {
		t.Fatalf("outputTail = %q", detail.OutputTail)
	}
	if detail.FinishedAt == nil || detail.StartedAt == nil {
		t.Fatalf("timestamps = %+v", detail)
	}
	var finishedStatus string
	if err := env.db.QueryRow(`SELECT result FROM audit_log WHERE action = ?`, AuditActionSecurityTaskFinished).Scan(&finishedStatus); err != nil || finishedStatus != "success" {
		t.Fatalf("finished audit = %q err=%v", finishedStatus, err)
	}
	env.close()

	// --- 场景 2：安全更新安装部分失败 + 重启需求 ---
	var pending2 []func()
	env2 := newTaskTestEnv(t, withSpawn(func(f func()) { pending2 = append(pending2, f) }))
	defer env2.close()
	e2 := env2.env
	e2.pkg.upgradable = []UpgradablePackage{
		{Name: "openssl", CurrentVersion: "3.0.2-1", CandidateVersion: "3.0.2-2", Source: "noble-security"},
		{Name: "curl", CurrentVersion: "8.5-1", CandidateVersion: "8.5-2", Source: "noble-security"},
	}
	e2.pkg.installFn = func(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error) {
		onOutput("E: Sub-process /usr/bin/dpkg returned an error code (1)\n")
		return SystemInstallResult{Packages: []SystemPackageResult{
			{Name: "openssl", CurrentVersion: "3.0.2-1", TargetVersion: "3.0.2-2", Result: "succeeded"},
			{Name: "curl", CurrentVersion: "8.5-1", Result: "failed", Error: "dpkg: error processing package curl"},
		}}, nil
	}
	ins, err := e2.svc.UpdateInstall(ctx, testActor(), UpdateInstallRequest{All: true, ConfirmDanger: true})
	if err != nil {
		t.Fatalf("UpdateInstall: %v", err)
	}
	pending2[0]()
	detail2, err := e2.svc.TaskDetail(ctx, strconv.FormatInt(ins.TaskID, 10))
	if err != nil {
		t.Fatalf("TaskDetail: %v", err)
	}
	if detail2.Status != TaskStatusFailed || detail2.FailedCount != 1 || detail2.SucceededCount != 1 || detail2.RebootRequired == nil {
		t.Fatalf("detail = %+v", detail2)
	}
	if detail2.Error == nil || !strings.HasPrefix(*detail2.Error, "SEC_044: 安全更新安装失败") || !strings.Contains(*detail2.Error, "dpkg: error processing package curl") {
		t.Fatalf("error = %v", detail2.Error)
	}
	if len(detail2.PackageResults) != 2 || detail2.PackageResults[1].Result != "failed" || detail2.PackageResults[1].Error == nil {
		t.Fatalf("packageResults = %+v", detail2.PackageResults)
	}
	if !strings.Contains(detail2.OutputTail, "dpkg returned an error") {
		t.Fatalf("outputTail = %q", detail2.OutputTail)
	}
	var failResult string
	if err := env2.db.QueryRow(`SELECT result FROM audit_log WHERE action = ?`, AuditActionSecurityTaskFinished).Scan(&failResult); err != nil || failResult != "failure" {
		t.Fatalf("finished audit = %q err=%v", failResult, err)
	}

	// --- 场景 3：fail2ban 安装失败（通道错误）+ 重启提示 ---
	var pending3 []func()
	env3 := newTaskTestEnv(t, withSpawn(func(f func()) { pending3 = append(pending3, f) }))
	defer env3.close()
	e3 := env3.env
	e3.runner.setMissing(Fail2banClientBin)
	e3.pkg.installFn = func(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error) {
		return SystemInstallResult{}, errors.New("E: Unable to locate package fail2ban")
	}
	created3, err := e3.svc.Fail2banInstall(ctx, testActor(), ConfirmRequest{ConfirmDanger: true})
	if err != nil {
		t.Fatalf("Fail2banInstall: %v", err)
	}
	pending3[0]()
	detail3, err := e3.svc.TaskDetail(ctx, strconv.FormatInt(*created3.TaskID, 10))
	if err != nil {
		t.Fatalf("TaskDetail: %v", err)
	}
	if detail3.Status != TaskStatusFailed || detail3.Error == nil || !strings.HasPrefix(*detail3.Error, "SEC_043: fail2ban 安装失败") ||
		!strings.Contains(*detail3.Error, "Unable to locate package fail2ban") {
		t.Fatalf("detail = %+v", detail3)
	}

	// --- 场景 4：安全更新成功且 /var/run/reboot-required 存在 → rebootRequired=true ---
	var pending4 []func()
	env4 := newTaskTestEnv(t, withSpawn(func(f func()) { pending4 = append(pending4, f) }))
	defer env4.close()
	e4 := env4.env
	e4.pkg.upgradable = []UpgradablePackage{{Name: "openssl", CurrentVersion: "1", CandidateVersion: "2", Source: "noble-security"}}
	e4.fs.putFile("/var/run/reboot-required", []byte("*** System restart required ***\n"), 0o644, 0, 0)
	e4.pkg.installFn = func(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error) {
		return SystemInstallResult{Packages: []SystemPackageResult{{Name: "openssl", CurrentVersion: "1", TargetVersion: "2", Result: "succeeded"}}}, nil
	}
	ins4, err := e4.svc.UpdateInstall(ctx, testActor(), UpdateInstallRequest{All: true, ConfirmDanger: true})
	if err != nil {
		t.Fatalf("UpdateInstall: %v", err)
	}
	pending4[0]()
	detail4, err := e4.svc.TaskDetail(ctx, strconv.FormatInt(ins4.TaskID, 10))
	if err != nil {
		t.Fatalf("TaskDetail: %v", err)
	}
	if detail4.Status != TaskStatusSucceeded || detail4.RebootRequired == nil || !*detail4.RebootRequired {
		t.Fatalf("detail = %+v", detail4)
	}
}

// TestTaskFailureFallbackMessages 覆盖 ER-04 兜底文案：包管理器失败无逐包原因、
// worker panic 隔离后的任务错误文本均给出可操作的下一步。
func TestTaskFailureFallbackMessages(t *testing.T) {
	ctx := context.Background()

	// 场景 1：包管理器返回失败但逐包无错误说明 → 兜底提示「请查看输出或重试」。
	var pending1 []func()
	env1 := newTaskTestEnv(t, withSpawn(func(f func()) { pending1 = append(pending1, f) }))
	defer env1.close()
	e1 := env1.env
	e1.runner.setMissing(Fail2banClientBin)
	e1.pkg.installFn = func(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error) {
		return SystemInstallResult{Packages: []SystemPackageResult{{Name: "fail2ban", Result: "failed"}}}, nil
	}
	ins1, err := e1.svc.Fail2banInstall(ctx, testActor(), ConfirmRequest{ConfirmDanger: true})
	if err != nil {
		t.Fatalf("Fail2banInstall: %v", err)
	}
	pending1[0]()
	detail1, err := e1.svc.TaskDetail(ctx, strconv.FormatInt(*ins1.TaskID, 10))
	if err != nil {
		t.Fatalf("TaskDetail: %v", err)
	}
	if detail1.Status != TaskStatusFailed || detail1.Error == nil ||
		!strings.Contains(*detail1.Error, "包管理器返回失败，请查看输出或重试") {
		t.Fatalf("detail = %+v", detail1)
	}

	// 场景 2：worker panic 被隔离 → 任务终态 failed，文案提示重试与查看面板日志。
	var pending2 []func()
	env2 := newTaskTestEnv(t, withSpawn(func(f func()) { pending2 = append(pending2, f) }))
	defer env2.close()
	e2 := env2.env
	e2.runner.setMissing(Fail2banClientBin)
	e2.pkg.installFn = func(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error) {
		panic("boom")
	}
	ins2, err := e2.svc.Fail2banInstall(ctx, testActor(), ConfirmRequest{ConfirmDanger: true})
	if err != nil {
		t.Fatalf("Fail2banInstall: %v", err)
	}
	pending2[0]()
	detail2, err := e2.svc.TaskDetail(ctx, strconv.FormatInt(*ins2.TaskID, 10))
	if err != nil {
		t.Fatalf("TaskDetail: %v", err)
	}
	if detail2.Status != TaskStatusFailed || detail2.Error == nil ||
		!strings.Contains(*detail2.Error, "任务执行中断，请重试；如仍失败请查看面板日志") {
		t.Fatalf("detail = %+v", detail2)
	}
	if len(detail2.PackageResults) != 1 || detail2.PackageResults[0].Error == nil {
		t.Fatalf("packageResults = %+v", detail2.PackageResults)
	}
}

func TestTaskRecoveryAndFilters(t *testing.T) {
	env := newTaskTestEnv(t)
	defer env.close()
	e := env.env
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)
	// 直接落库：一个 pending + 一个 running（注意在途互斥索引只允许 1 条，
	// 先插 pending 并恢复，再插 running 并恢复）。
	id1, err := env.store.Task().Create(ctx, storesec.Task{
		Action: TaskActionFail2banInstall, Status: storesec.StatusPending,
		PackageNames: []string{"fail2ban"}, RequestedBy: "admin", CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if _, err := env.store.Task().Create(ctx, storesec.Task{
		Action: TaskActionFail2banInstall, Status: storesec.StatusPending,
		PackageNames: []string{"fail2ban"}, RequestedBy: "admin", CreatedAt: now, UpdatedAt: now,
	}); !errors.Is(err, storesec.ErrStateConflict) {
		t.Fatalf("second inflight create err = %v, want ErrStateConflict", err)
	}
	// 启动恢复：pending → failed「面板重启中断」+ audit 同事务。
	n, err := e.svc.RecoverInFlight(ctx)
	if err != nil || n != 1 {
		t.Fatalf("RecoverInFlight = %d err=%v", n, err)
	}
	detail, err := e.svc.TaskDetail(ctx, strconv.FormatInt(id1, 10))
	if err != nil {
		t.Fatalf("TaskDetail: %v", err)
	}
	if detail.Status != TaskStatusFailed || detail.Error == nil || *detail.Error != ErrTextInterrupted {
		t.Fatalf("detail = %+v", detail)
	}
	if detail.FinishedAt == nil {
		t.Fatal("finishedAt must be set on recovery")
	}
	var cnt int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = ? AND result = 'failure'`, AuditActionSecurityTaskFinished).Scan(&cnt); err != nil || cnt != 1 {
		t.Fatalf("recovery audit count = %d err=%v", cnt, err)
	}
	// 恢复后互斥释放：新任务可创建。
	id2, err := env.store.Task().Create(ctx, storesec.Task{
		Action: TaskActionSecurityUpdateInstall, Status: storesec.StatusPending,
		PackageNames: []string{"openssl"}, RequestedBy: "admin",
		CreatedAt: now.Add(time.Hour), UpdatedAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("create after recovery: %v", err)
	}
	if err := env.store.Task().MarkRunning(ctx, id2, now.Add(time.Hour)); err != nil {
		t.Fatalf("mark running: %v", err)
	}
	if n, err := e.svc.RecoverInFlight(ctx); err != nil || n != 1 {
		t.Fatalf("RecoverInFlight running = %d err=%v", n, err)
	}

	// 列表：按 created_at DESC, id DESC；筛选与分页。
	list, err := e.svc.TaskList(ctx, "", "", "", "")
	if err != nil {
		t.Fatalf("TaskList: %v", err)
	}
	if list.Total != 2 || len(list.Items) != 2 || list.Items[0].ID != id2 || list.Items[1].ID != id1 {
		t.Fatalf("list = %+v", list)
	}
	if list.InFlightTaskID != nil {
		t.Fatalf("inFlightTaskId = %v, want nil", *list.InFlightTaskID)
	}
	filtered, err := e.svc.TaskList(ctx, TaskActionSecurityUpdateInstall, TaskStatusFailed, "1", "1")
	if err != nil {
		t.Fatalf("TaskList filtered: %v", err)
	}
	if filtered.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].ID != id2 {
		t.Fatalf("filtered = %+v", filtered)
	}
	if filtered.Items[0].RebootRequired == nil || *filtered.Items[0].RebootRequired {
		t.Fatalf("terminal task without result rebootRequired = %v, want false", filtered.Items[0].RebootRequired)
	}
}

func TestOutputRingTailLimits(t *testing.T) {
	r := newOutputRing(5, 100)
	for i := 0; i < 10; i++ {
		r.append(fmt.Sprintf("line-%d-control\x01char", i))
	}
	out := r.String()
	lines := strings.Split(out, "\n")
	if len(lines) != 5 || lines[len(lines)-1] != "line-9-controlchar" || strings.Contains(out, "\x01") {
		t.Fatalf("ring output = %q", out)
	}
	if len(out) > 100 {
		t.Fatalf("ring bytes = %d, want <= 100", len(out))
	}
	r2 := newOutputRing(200, 50)
	r2.append(strings.Repeat("x", 120))
	if got := r2.String(); len(got) > 50 || len(got) == 0 {
		t.Fatalf("ring byte truncation = %d", len(got))
	}
}
