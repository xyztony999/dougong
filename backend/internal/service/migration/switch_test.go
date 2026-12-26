package migration

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

func (e *testEnv) seedExternalNginx() {
	e.envs.envs = append(e.envs.envs, ExternalEnv{
		EnvType: EnvNginx, BinaryPath: "/www/server/nginx/sbin/nginx", ConfigRoot: "/www/server/nginx/conf",
		InstallRoot: "/www/server/nginx", ServiceUnit: "nginx", Version: "1.24.0", Source: EnvSourceExternalBT,
	})
	e.sysd.setUnit("nginx", "active", "enabled")
}

func (e *testEnv) seedExternalService(service, version string) {
	e.envs.envs = append(e.envs.envs, ExternalEnv{
		EnvType: service, BinaryPath: "/www/server/" + service + "/bin/" + service,
		ConfigRoot: "/www/server/" + service, InstallRoot: "/www/server/" + service,
		ServiceUnit: btUnitForService(service), Version: version, Source: EnvSourceExternalBT,
	})
}

func TestSwitchListAndPreview(t *testing.T) {
	e := newTestEnv(t)
	e.seedExternalNginx()
	list, err := e.svc.SwitchList(ctxBG())
	mustOK(t, err)
	if len(list.Items) != 1 {
		t.Fatalf("switch list = %+v", list)
	}
	c := list.Items[0]
	if c.Service != EnvNginx || c.DisplayName != "Nginx" || c.Engine != nil || !c.Supported ||
		c.UnsupportedReason != nil || c.Version == nil || *c.Version != "1.24.0" ||
		c.InstallRoot == nil || *c.InstallRoot != "/www/server/nginx" || c.Running == nil || !*c.Running {
		t.Fatalf("candidate = %+v", c)
	}

	pv, err := e.svc.SwitchPreview(ctxBG(), EnvNginx)
	mustOK(t, err)
	if pv.Conclusion != ConclusionSwitchable || len(pv.Reasons) != 0 || pv.Plan == nil ||
		len(pv.Plan.Steps) != 6 || !pv.Plan.BackupRequired || pv.Plan.DowntimeHint == "" || pv.Plan.RollbackPlan == "" {
		t.Fatalf("preview = %+v", pv)
	}
	if pv.CurrentVersion == nil || *pv.CurrentVersion != "1.24.0" || pv.TargetVersion == nil || *pv.TargetVersion != "1.24.0" {
		t.Fatalf("versions = %v %v", pv.CurrentVersion, pv.TargetVersion)
	}
	wantSteps := []string{"backup", "stop_bt", "install_standard", "map_config", "verify", "register"}
	for i, st := range pv.Plan.Steps {
		if st.Step != wantSteps[i] || st.Title == "" || st.Description == "" || st.Impact == "" || st.VerifyPoint == "" || !st.Reversible {
			t.Fatalf("step %d = %+v", i, st)
		}
	}
	if !pv.SupportedPlatform {
		t.Fatal("supportedPlatform must be true on apt")
	}

	// 非法 / 未登记目标。
	for _, svc := range []string{"", "bogus"} {
		_, err := e.svc.SwitchPreview(ctxBG(), svc)
		wantMigErr(t, err, "MIG_001")
	}
	_, err = e.svc.SwitchPreview(ctxBG(), EnvRedis)
	wantMigErr(t, err, "MIG_010")

	// RHEL 系（dnf）不在首批支持矩阵 → 候选 unsupported；预检 code=0 + conclusion=unsupported。
	e2 := newTestEnv(t, withPlatform(Platform{GOOS: "linux", Family: "dnf", Systemd: true, Distro: "rocky"}))
	e2.seedExternalNginx()
	l2, err := e2.svc.SwitchList(ctxBG())
	mustOK(t, err)
	if len(l2.Items) != 1 || l2.Items[0].Supported || l2.Items[0].UnsupportedReason == nil ||
		!strings.Contains(*l2.Items[0].UnsupportedReason, "支持矩阵") {
		t.Fatalf("dnf candidate = %+v", l2.Items)
	}
	p2, err := e2.svc.SwitchPreview(ctxBG(), EnvNginx)
	mustOK(t, err)
	if p2.Conclusion != ConclusionUnsupported || p2.Plan != nil || len(p2.Reasons) == 0 || p2.SupportedPlatform {
		t.Fatalf("dnf preview = %+v", p2)
	}
	_, err = e2.svc.SwitchApply(ctxBG(), Actor{Name: "admin", Source: SourceWeb}, EnvNginx)
	wantMigErr(t, err, "MIG_010")

	// 候选版本获取失败 → manual（plan=null）；apply → MIG_011。
	e3 := newTestEnv(t)
	e3.seedExternalNginx()
	e3.pkg.candidateErr = errors.New("apt-cache unavailable")
	p3, err := e3.svc.SwitchPreview(ctxBG(), EnvNginx)
	mustOK(t, err)
	if p3.Conclusion != ConclusionManual || p3.Plan != nil || len(p3.Reasons) == 0 {
		t.Fatalf("manual preview = %+v", p3)
	}
	_, err = e3.svc.SwitchApply(ctxBG(), Actor{Name: "admin", Source: SourceWeb}, EnvNginx)
	ec := wantMigErr(t, err, "MIG_011")
	if m, ok := ec.Data().(map[string]any); !ok || m["conclusion"] != ConclusionManual {
		t.Fatalf("MIG_011 data = %#v", ec.Data())
	}

	// 标准版冲突 & 降级 → manual。
	e4 := newTestEnv(t)
	e4.seedExternalService(EnvMySQL, "8.0.30")
	e4.pkg.candidate = "5.7.42"
	p4, err := e4.svc.SwitchPreview(ctxBG(), EnvMySQL)
	mustOK(t, err)
	if p4.Conclusion != ConclusionManual || p4.Plan != nil {
		t.Fatalf("downgrade preview = %+v", p4)
	}
	e4.facts.snap.Envs = map[string]EnvFact{EnvMySQL: {Installed: true, Standard: true}}
	e4.pkg.candidate = "8.0.36"
	p4b, err := e4.svc.SwitchPreview(ctxBG(), EnvMySQL)
	mustOK(t, err)
	if p4b.Conclusion != ConclusionManual || p4b.Plan != nil {
		t.Fatalf("conflict preview = %+v", p4b)
	}
	// MariaDB 引擎标注。
	e5 := newTestEnv(t)
	e5.envs.envs = append(e5.envs.envs, ExternalEnv{EnvType: EnvMySQL, Engine: DBEngineMariaDB, InstallRoot: "/www/server/mysql", Version: "10.11", Source: EnvSourceExternalBT})
	l5, err := e5.svc.SwitchList(ctxBG())
	mustOK(t, err)
	if len(l5.Items) != 1 || l5.Items[0].Engine == nil || *l5.Items[0].Engine != DBEngineMariaDB {
		t.Fatalf("mariadb candidate = %+v", l5.Items)
	}
}

func TestSwitchApplySuccessAndRollback(t *testing.T) {
	e := newTestEnv(t)
	e.seedExternalNginx()
	actor := Actor{Name: "admin", Source: SourceWeb}
	created, err := e.svc.SwitchApply(ctxBG(), actor, EnvNginx)
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if detail.Status != StatusSucceeded || detail.Error != nil || detail.FailedStage != nil {
		t.Fatalf("switch detail = status=%s err=%v stage=%v", detail.Status, detail.Error, detail.FailedStage)
	}
	if detail.TargetService == nil || *detail.TargetService != EnvNginx || detail.Action != ActionSwitchStandard {
		t.Fatalf("switch task meta = %+v", detail.TaskSummary)
	}
	if len(detail.ItemResults) != 6 || detail.ItemCount != 6 || detail.SucceededCount != 6 {
		t.Fatalf("switch results = %+v len=%d", detail.TaskSummary, len(detail.ItemResults))
	}
	wantSteps := []string{"backup", "stop_bt", "install_standard", "map_config", "verify", "register"}
	for i, r := range detail.ItemResults {
		if r.Step == nil || *r.Step != wantSteps[i] || r.Result != ResultSucceeded {
			t.Fatalf("step result %d = %+v", i, r)
		}
	}
	if detail.Snapshot != nil || detail.CleanupManifest != nil {
		t.Fatalf("switch task must not persist snapshot/manifest: %+v", detail)
	}
	// 提供方调用断言。
	if len(e.pkg.installs) != 1 || e.pkg.installs[0] != EnvNginx {
		t.Fatalf("pkg installs = %v", e.pkg.installs)
	}
	if len(e.pkg.installOpts) != 1 || !e.pkg.installOpts[0].SkipPostInstallBootstrap {
		t.Fatalf("install opts = %+v (must skip post-install bootstrap)", e.pkg.installOpts)
	}
	if len(e.switchOps.mapCalls) != 1 || len(e.switchOps.verifyCalls) != 1 {
		t.Fatalf("switch ops = map %v verify %v", e.switchOps.mapCalls, e.switchOps.verifyCalls)
	}
	foundStop := false
	for _, c := range e.sysd.calls {
		if c == "stop:nginx" {
			foundStop = true
		}
	}
	if !foundStop {
		t.Fatalf("sysd calls = %v", e.sysd.calls)
	}
	// 环境登记来源切换为标准版。
	if len(e.envs.envs) != 1 || e.envs.envs[0].Source != EnvSourceStandard || e.envs.envs[0].InstallRoot != "/www/server/nginx" ||
		e.envs.envs[0].Version != "1.24.0" {
		t.Fatalf("env registry = %+v", e.envs.envs)
	}
	// 备份元数据落盘。
	backupMeta := filepath.Join(e.svc.snapshotDir(created.TaskID), "switch-backup.json")
	if _, err := os.Stat(backupMeta); err != nil {
		t.Fatalf("switch backup meta missing: %v", err)
	}
	// 审计。
	starts := e.findAudit("migration_switch_started")
	if len(starts) != 1 {
		t.Fatalf("switch started audit = %+v", starts)
	}
	sd := deref(derefAudit(starts[0].Detail))
	if !strings.Contains(sd, `"service":"nginx"`) || !strings.Contains(sd, `"fromVersion":"1.24.0"`) || !strings.Contains(sd, `"targetVersion":"1.24.0"`) {
		t.Fatalf("switch started detail = %s", sd)
	}
	fins := e.findAudit("migration_switch_finished")
	if len(fins) != 1 || fins[0].Result != "success" {
		t.Fatalf("switch finished audit = %+v", fins)
	}
	fd := deref(derefAudit(fins[0].Detail))
	if !strings.Contains(fd, `"autoRolledBack":false`) || !strings.Contains(fd, `"failedStage":""`) || strings.Contains(fd, `"errorCode"`) {
		t.Fatalf("switch finished detail = %s", fd)
	}
	// 任务列表：switch 成功且未回滚 → rollbackable=true。
	list, err := e.svc.TaskList(ctxBG(), ActionSwitchStandard, StatusSucceeded, "", "")
	mustOK(t, err)
	if len(list.Items) != 1 || !list.Items[0].Rollbackable {
		t.Fatalf("switch list tail = %+v", list.Items)
	}

	// 标准版切换回滚（缺省 uninstallStandardPackage=false → 保留包与配置）。
	rb, err := e.svc.SwitchRollback(ctxBG(), actor, EnvNginx, false)
	mustOK(t, err)
	if rb.SourceTaskID != created.TaskID {
		t.Fatalf("rollback source = %d", rb.SourceTaskID)
	}
	rbDetail, err := e.svc.TaskDetailByID(ctxBG(), rb.TaskID)
	mustOK(t, err)
	if rbDetail.Status != StatusSucceeded || len(rbDetail.ItemResults) != 5 {
		t.Fatalf("switch rollback detail = status=%s results=%d err=%v", rbDetail.Status, len(rbDetail.ItemResults), rbDetail.Error)
	}
	wantRB := []string{"stop_standard", "restore_bt", "handle_standard", "verify", "register_bt"}
	for i, r := range rbDetail.ItemResults {
		if r.Step == nil || *r.Step != wantRB[i] || r.Result != ResultSucceeded {
			t.Fatalf("rollback step %d = %+v", i, r)
		}
	}
	if len(e.pkg.uninstalls) != 0 {
		t.Fatalf("uninstall must not be called when flag false: %v", e.pkg.uninstalls)
	}
	foundStart, foundEnable := false, false
	for _, c := range e.sysd.calls {
		if c == "start:nginx" {
			foundStart = true
		}
		if c == "enable:nginx" {
			foundEnable = true
		}
	}
	if !foundStart || !foundEnable {
		t.Fatalf("sysd calls after rollback = %v", e.sysd.calls)
	}
	if len(e.envs.envs) != 1 || e.envs.envs[0].Source != EnvSourceExternalBT || e.envs.envs[0].Version != "1.24.0" {
		t.Fatalf("env registry after rollback = %+v", e.envs.envs)
	}
	if len(e.switchOps.rollbackCalls) != 1 {
		t.Fatalf("verify rollback calls = %v", e.switchOps.rollbackCalls)
	}
	// 审计。
	if len(e.findAudit("migration_switch_rollback_started")) != 1 || len(e.findAudit("migration_switch_rollback_finished")) != 1 {
		t.Fatal("switch rollback audit missing")
	}
	// 原 switch 任务派生 followUpDone=true、rollbackable=false。
	orig, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if orig.FollowUpTaskID == nil || *orig.FollowUpTaskID != rb.TaskID || !orig.FollowUpDone || orig.Rollbackable {
		t.Fatalf("switch followUp = %+v", orig.TaskSummary)
	}
	// 当前已恢复外部（宝塔装）→ 再次回滚 MIG_013。
	_, err = e.svc.SwitchRollback(ctxBG(), actor, EnvNginx, false)
	ec := wantMigErr(t, err, "MIG_013")
	if m, ok := ec.Data().(map[string]string); !ok || m["service"] != EnvNginx {
		t.Fatalf("MIG_013 data = %#v", ec.Data())
	}
	// 非法 service → MIG_001。
	_, err = e.svc.SwitchRollback(ctxBG(), actor, "bogus", false)
	wantMigErr(t, err, "MIG_001")
}

func TestSwitchRollbackUninstallAndPreconditions(t *testing.T) {
	// uninstallStandardPackage=true → 调用提供方卸载标准版包（不删业务数据）。
	e := newTestEnv(t)
	e.seedExternalNginx()
	actor := Actor{Name: "admin", Source: SourceWeb}
	_, err := e.svc.SwitchApply(ctxBG(), actor, EnvNginx)
	mustOK(t, err)
	rb, err := e.svc.SwitchRollback(ctxBG(), actor, EnvNginx, true)
	mustOK(t, err)
	rbDetail, err := e.svc.TaskDetailByID(ctxBG(), rb.TaskID)
	mustOK(t, err)
	if rbDetail.Status != StatusSucceeded || len(e.pkg.uninstalls) != 1 || e.pkg.uninstalls[0] != EnvNginx {
		t.Fatalf("uninstall rollback = status=%s uninstalls=%v", rbDetail.Status, e.pkg.uninstalls)
	}

	// 当前为标准版但无成功切换记录 → MIG_006。
	e2 := newTestEnv(t)
	e2.envs.envs = append(e2.envs.envs, ExternalEnv{EnvType: EnvRedis, Source: EnvSourceStandard, InstallRoot: "/www/server/redis", Version: "7.0"})
	_, err = e2.svc.SwitchRollback(ctxBG(), actor, EnvRedis, false)
	wantMigErr(t, err, "MIG_006")

	// 切换任务标记 irreversible=true → rollbackable=false；回滚前置拒绝 MIG_014。
	e3 := newTestEnv(t)
	e3.seedExternalNginx()
	created, err := e3.svc.SwitchApply(ctxBG(), actor, EnvNginx)
	mustOK(t, err)
	task, err := e3.store.Task().GetByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	irreversible := "steps=backup; irreversible=true"
	task.Items[0].Detail = &irreversible
	// 直接更新 items JSON 以模拟不可逆切换任务（重新插入一条终态任务避免互斥）。
	irrID, err := e3.store.Task().Create(ctxBG(), storemig.Task{Action: ActionSwitchStandard, RequestedBy: "admin",
		TargetService: strPtrOrNil(EnvNginx), Items: task.Items, CreatedAt: e3.clock})
	mustOK(t, err)
	mustOK(t, e3.store.Task().MarkRunning(ctxBG(), irrID, e3.clock))
	mustOK(t, e3.store.Task().Finish(ctxBG(), irrID, storemig.FinishPayload{Status: StatusSucceeded, FinishedAt: e3.clock}))
	// 环境当前为标准版。
	e3.envs.envs = []ExternalEnv{{EnvType: EnvNginx, Source: EnvSourceStandard, InstallRoot: "/www/server/nginx", Version: "1.24.0"}}
	det, err := e3.svc.TaskDetailByID(ctxBG(), irrID)
	mustOK(t, err)
	if det.Rollbackable {
		t.Fatalf("irreversible switch task must not be rollbackable: %+v", det.TaskSummary)
	}
	_, err = e3.svc.SwitchRollback(ctxBG(), actor, EnvNginx, false)
	wantMigErr(t, err, "MIG_014")
}

func TestSwitchApplyAutoRollback(t *testing.T) {
	actor := Actor{Name: "admin", Source: SourceWeb}
	// 校验失败 → 自动回滚：清理标准版安装 + 重启宝塔版服务；failed_stage=verify；autoRolledBack=true。
	e := newTestEnv(t)
	e.seedExternalNginx()
	e.switchOps.verifyErr = errors.New("verify failed")
	created, err := e.svc.SwitchApply(ctxBG(), actor, EnvNginx)
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if detail.Status != StatusFailed || detail.Error == nil || !strings.HasPrefix(*detail.Error, "MIG_012: 标准版切换失败") {
		t.Fatalf("auto rollback detail = status=%s err=%v", detail.Status, detail.Error)
	}
	if detail.FailedStage == nil || *detail.FailedStage != "verify" {
		t.Fatalf("failedStage = %v", detail.FailedStage)
	}
	if len(detail.ItemResults) != 6 {
		t.Fatalf("step results = %d", len(detail.ItemResults))
	}
	for i, want := range []string{ResultSucceeded, ResultSucceeded, ResultSucceeded, ResultSucceeded, ResultFailed, ResultSkipped} {
		if detail.ItemResults[i].Result != want {
			t.Fatalf("step %d result = %s, want %s", i, detail.ItemResults[i].Result, want)
		}
	}
	if len(e.pkg.uninstalls) != 1 {
		t.Fatalf("auto rollback must uninstall standard package: %v", e.pkg.uninstalls)
	}
	foundStart := false
	for _, c := range e.sysd.calls {
		if c == "start:nginx" {
			foundStart = true
		}
	}
	if !foundStart {
		t.Fatalf("auto rollback must restart bt service: %v", e.sysd.calls)
	}
	if len(e.envs.envs) != 1 || e.envs.envs[0].Source != EnvSourceExternalBT {
		t.Fatalf("env registry must remain external_bt: %+v", e.envs.envs)
	}
	fin := e.findAudit("migration_switch_finished")
	if len(fin) != 1 || fin[0].Result != "failure" {
		t.Fatalf("finish audit = %+v", fin)
	}
	fd := deref(derefAudit(fin[0].Detail))
	if !strings.Contains(fd, `"autoRolledBack":true`) || !strings.Contains(fd, `"failedStage":"verify"`) || !strings.Contains(fd, `"errorCode":"MIG_012"`) {
		t.Fatalf("finish detail = %s", fd)
	}

	// 自动回滚失败 → failed_stage=auto_rollback、autoRolledBack=false。
	e2 := newTestEnv(t)
	e2.seedExternalNginx()
	e2.switchOps.verifyErr = errors.New("verify failed")
	e2.sysd.failStart = true
	created2, err := e2.svc.SwitchApply(ctxBG(), actor, EnvNginx)
	mustOK(t, err)
	d2, err := e2.svc.TaskDetailByID(ctxBG(), created2.TaskID)
	mustOK(t, err)
	if d2.Status != StatusFailed || d2.FailedStage == nil || *d2.FailedStage != "auto_rollback" {
		t.Fatalf("auto rollback failure = status=%s stage=%v", d2.Status, d2.FailedStage)
	}
	fin2 := e2.findAudit("migration_switch_finished")
	if len(fin2) != 1 || !strings.Contains(deref(derefAudit(fin2[0].Detail)), `"autoRolledBack":false`) {
		t.Fatalf("finish audit 2 = %+v", fin2)
	}

	// 安装失败 → failed_stage=install_standard，自动回滚清理安装并恢复服务。
	e3 := newTestEnv(t)
	e3.seedExternalNginx()
	e3.pkg.installErr = errors.New("apt install failed")
	created3, err := e3.svc.SwitchApply(ctxBG(), actor, EnvNginx)
	mustOK(t, err)
	d3, err := e3.svc.TaskDetailByID(ctxBG(), created3.TaskID)
	mustOK(t, err)
	if d3.Status != StatusFailed || d3.FailedStage == nil || *d3.FailedStage != "install_standard" {
		t.Fatalf("install failure = status=%s stage=%v", d3.Status, d3.FailedStage)
	}
	if len(e3.pkg.uninstalls) != 1 {
		t.Fatalf("install failure auto rollback should clean install: %v", e3.pkg.uninstalls)
	}

	// 停止宝塔版失败 → failed_stage=stop_bt，不执行安装；自动回滚恢复服务。
	e4 := newTestEnv(t)
	e4.seedExternalNginx()
	e4.sysd.failStop = true
	created4, err := e4.svc.SwitchApply(ctxBG(), actor, EnvNginx)
	mustOK(t, err)
	d4, err := e4.svc.TaskDetailByID(ctxBG(), created4.TaskID)
	mustOK(t, err)
	if d4.Status != StatusFailed || d4.FailedStage == nil || *d4.FailedStage != "stop_bt" || len(e4.pkg.installs) != 0 {
		t.Fatalf("stop failure = status=%s stage=%v installs=%d", d4.Status, d4.FailedStage, len(e4.pkg.installs))
	}

	// 备份失败 → 无任何变更，failed_stage=backup，不自动回滚。
	e5 := newTestEnv(t, withFS(failFS{failMkdirContain: SnapshotRoot}))
	e5.seedExternalNginx()
	created5, err := e5.svc.SwitchApply(ctxBG(), actor, EnvNginx)
	mustOK(t, err)
	d5, err := e5.svc.TaskDetailByID(ctxBG(), created5.TaskID)
	mustOK(t, err)
	if d5.Status != StatusFailed || d5.FailedStage == nil || *d5.FailedStage != "backup" || len(e5.pkg.installs) != 0 || len(e5.envs.removes) != 0 {
		t.Fatalf("backup failure = status=%s stage=%v installs=%d", d5.Status, d5.FailedStage, len(e5.pkg.installs))
	}
	fin5 := e5.findAudit("migration_switch_finished")
	if len(fin5) != 1 || !strings.Contains(deref(derefAudit(fin5[0].Detail)), `"autoRolledBack":false`) {
		t.Fatalf("backup failure audit = %+v", fin5)
	}
}

func TestSwitchRollbackFailureAndAudit(t *testing.T) {
	actor := Actor{Name: "admin", Source: SourceWeb}
	e := newTestEnv(t)
	e.seedExternalNginx()
	_, err := e.svc.SwitchApply(ctxBG(), actor, EnvNginx)
	mustOK(t, err)
	e.sysd.failStop = true
	rb, err := e.svc.SwitchRollback(ctxBG(), actor, EnvNginx, false)
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), rb.TaskID)
	mustOK(t, err)
	if detail.Status != StatusFailed || detail.Error == nil || !strings.HasPrefix(*detail.Error, "MIG_015: 标准版切换回滚失败") {
		t.Fatalf("rollback failure = status=%s err=%v", detail.Status, detail.Error)
	}
	if detail.FailedStage == nil || *detail.FailedStage != "stop_standard" {
		t.Fatalf("failedStage = %v", detail.FailedStage)
	}
	if len(detail.ItemResults) != 5 || detail.ItemResults[0].Result != ResultFailed || detail.ItemResults[1].Result != ResultSkipped {
		t.Fatalf("rollback results = %+v", detail.ItemResults)
	}
	fin := e.findAudit("migration_switch_rollback_finished")
	if len(fin) != 1 || fin[0].Result != "failure" ||
		!strings.Contains(deref(derefAudit(fin[0].Detail)), `"errorCode":"MIG_015"`) {
		t.Fatalf("rollback finish audit = %+v", fin)
	}
}
