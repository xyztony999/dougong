package migration

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

func envNginxItemID(e *testEnv, pv *PreviewListData) string {
	for _, it := range pv.Items {
		if it.Kind == "env_service" && it.Name == "nginx" {
			return it.ItemID
		}
	}
	e.t.Fatalf("nginx env item not found in %d items", len(pv.Items))
	return ""
}

func TestTaskApplyRollbackAndAudit(t *testing.T) {
	e := newTestEnv(t, withCredReady())
	e.buildRichBT()
	e.crontab.text = ""
	e.fwBackend.backend = FirewallUFW

	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	var ids []string
	wantKinds := map[string]int{}
	for _, it := range pv.Items {
		switch {
		case it.Kind == "env_service" && (it.Name == "nginx" || it.Name == "mysql"):
			ids = append(ids, it.ItemID)
			wantKinds["env_service"]++
		case it.Kind == "node_project":
			ids = append(ids, it.ItemID)
			wantKinds["node_project"]++
		case it.Kind == "site" && it.Name == "site.example.com":
			ids = append(ids, it.ItemID)
			wantKinds["site"]++
		case it.Kind == "cert":
			ids = append(ids, it.ItemID)
			wantKinds["cert"]++
		case it.Kind == "db_instance" && strings.HasPrefix(it.Name, "MySQL"):
			ids = append(ids, it.ItemID)
			wantKinds["db_instance"]++
		case it.Kind == "firewall_rule":
			ids = append(ids, it.ItemID)
			wantKinds["firewall_rule"]++
		}
	}
	if len(ids) != 7 {
		t.Fatalf("selected ids = %d, want 7", len(ids))
	}
	actor := Actor{Name: "admin", Source: SourceWeb}
	created, err := e.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: ids})
	mustOK(t, err)
	if created.TaskID <= 0 || created.Status != StatusPending {
		t.Fatalf("created = %+v", created)
	}
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if detail.Status != StatusSucceeded || detail.Error != nil || detail.FailedStage != nil {
		t.Fatalf("apply detail = status=%s err=%v stage=%v", detail.Status, detail.Error, detail.FailedStage)
	}
	if len(detail.ItemResults) != 7 || detail.ItemCount != 7 || detail.SucceededCount != 7 || detail.FailedCount != 0 {
		t.Fatalf("apply counts = %+v results=%d", detail.TaskSummary, len(detail.ItemResults))
	}
	// 阶段顺序：环境与容器 → 站点与证书 → 数据库 → 计划任务与防火墙。
	if detail.ItemResults[0].Kind == nil || *detail.ItemResults[0].Kind != "env_service" ||
		detail.ItemResults[len(detail.ItemResults)-1].Kind == nil || *detail.ItemResults[len(detail.ItemResults)-1].Kind != "firewall_rule" {
		t.Fatalf("stage order wrong: first=%+v last=%+v", detail.ItemResults[0], detail.ItemResults[len(detail.ItemResults)-1])
	}
	for _, r := range detail.ItemResults {
		if r.Result != ResultSucceeded || r.ProviderRef == nil || *r.ProviderRef == "" {
			t.Fatalf("item result = %+v", r)
		}
	}
	// 提供方 OHS 调用断言。
	if len(e.envs.envs) != 2 {
		t.Fatalf("env registry envs = %+v", e.envs.envs)
	}
	for _, env := range e.envs.envs {
		if env.Source != EnvSourceExternalBT || env.InstallRoot == "" {
			t.Fatalf("registered env = %+v", env)
		}
	}
	if len(e.sites.registers) != 1 || e.sites.registers[0].Source != EnvSourceExternalBT {
		t.Fatalf("site adoption registers = %+v", e.sites.registers)
	}
	if len(e.dbs.regs) != 1 || e.dbs.regs[0].Engine != DBEngineMySQL || e.dbs.regs[0].Source != EnvSourceExternalBT {
		t.Fatalf("db regs = %+v", e.dbs.regs)
	}
	if len(e.nodes.adopted) != 1 || e.nodes.adopted[0].Name != "api" || e.nodes.adopted[0].PM2ProcessName != "api-pm2" {
		t.Fatalf("node adopted = %+v", e.nodes.adopted)
	}
	if len(e.firewalls.imports) != 1 || e.firewalls.imports[0][0].PortRange != "8080" {
		t.Fatalf("firewall imports = %+v", e.firewalls.imports)
	}
	// 快照与输出尾部。
	if detail.Snapshot == nil || detail.Snapshot.FileCount != 0 || detail.Snapshot.Dir == "" {
		t.Fatalf("snapshot = %+v", detail.Snapshot)
	}
	if _, err := os.Stat(filepath.Join(detail.Snapshot.Dir, SnapshotMetaName)); err != nil {
		t.Fatalf("snapshot meta file missing: %v", err)
	}
	if !strings.Contains(detail.OutputTail, "[backup]") || !strings.Contains(detail.OutputTail, "[apply]") {
		t.Fatalf("outputTail = %q", detail.OutputTail)
	}
	if !detail.Rollbackable || detail.FollowUpTaskID != nil || detail.FollowUpDone {
		t.Fatalf("rollbackable/followUp = %+v", detail.TaskSummary)
	}
	// 启动/终态审计（同事务、脱敏 detail）。
	starts := e.findAudit("migration_apply_started")
	finishes := e.findAudit("migration_apply_finished")
	if len(starts) != 1 || len(finishes) != 1 {
		t.Fatalf("audit counts start=%d finish=%d", len(starts), len(finishes))
	}
	if starts[0].ObjectType != "migration_task" || starts[0].Result != "success" || starts[0].Source != "web" {
		t.Fatalf("start audit = %+v", starts[0])
	}
	if !strings.Contains(deref(derefAudit(starts[0].Detail)), `"itemCount":7`) ||
		!strings.Contains(deref(derefAudit(starts[0].Detail)), `"pruneOldSnapshots":false`) {
		t.Fatalf("start audit detail = %v", starts[0].Detail)
	}
	if finishes[0].Result != "success" || !strings.Contains(deref(derefAudit(finishes[0].Detail)), `"succeededCount":7`) {
		t.Fatalf("finish audit = %+v detail=%v", finishes[0], finishes[0].Detail)
	}
	// 任务列表。
	list, err := e.svc.TaskList(ctxBG(), "", "", "", "")
	mustOK(t, err)
	if list.Total != 1 || len(list.Items) != 1 || list.Items[0].ID != created.TaskID || list.InFlightTaskID != nil {
		t.Fatalf("task list = %+v", list)
	}

	// 回滚：逆序撤销提供方登记；rollbackResult 如实；原任务派生 followUp/rollbackable。
	rb, err := e.svc.TaskRollback(ctxBG(), actor, created.TaskID)
	mustOK(t, err)
	if rb.SourceTaskID != created.TaskID || rb.TaskID <= 0 || rb.Status != StatusPending {
		t.Fatalf("rollback created = %+v", rb)
	}
	rbDetail, err := e.svc.TaskDetailByID(ctxBG(), rb.TaskID)
	mustOK(t, err)
	if rbDetail.Status != StatusSucceeded || rbDetail.Snapshot != nil || rbDetail.CleanupManifest != nil {
		t.Fatalf("rollback detail = %+v", rbDetail)
	}
	if len(rbDetail.ItemResults) != 7 {
		t.Fatalf("rollback results = %d", len(rbDetail.ItemResults))
	}
	for _, r := range rbDetail.ItemResults {
		if r.RollbackResult == nil || *r.RollbackResult != ResultSucceeded {
			t.Fatalf("rollback result = %+v", r)
		}
	}
	if len(e.envs.removes) != 2 || len(e.sites.removes) != 1 || len(e.dbs.removes) != 1 ||
		len(e.nodes.released) != 1 || len(e.firewalls.removes) != 1 {
		t.Fatalf("undo calls env=%v site=%v db=%v node=%v fw=%v", e.envs.removes, e.sites.removes, e.dbs.removes, e.nodes.released, e.firewalls.removes)
	}
	if e.dbs.removes[0] != "mysql|mysql:127.0.0.1:3306" {
		t.Fatalf("db remove identity = %v", e.dbs.removes)
	}
	// 回滚审计。
	if len(e.findAudit("migration_rollback_started")) != 1 || len(e.findAudit("migration_rollback_finished")) != 1 {
		t.Fatal("rollback audit missing")
	}
	// 原任务 followUp 派生：已成功回滚 → rollbackable=false。
	orig, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if orig.FollowUpTaskID == nil || *orig.FollowUpTaskID != rb.TaskID || !orig.FollowUpDone || orig.Rollbackable {
		t.Fatalf("orig followUp = %+v", orig.TaskSummary)
	}
	// 重复回滚 → MIG_006（附 rollbackTaskId）。
	_, err = e.svc.TaskRollback(ctxBG(), actor, created.TaskID)
	ec := wantMigErr(t, err, "MIG_006")
	if m, ok := ec.Data().(map[string]any); !ok || m["rollbackTaskId"] != rb.TaskID {
		t.Fatalf("MIG_006 data = %#v", ec.Data())
	}
	// 对回滚任务自身回滚 → MIG_006（仅 apply 支持）。
	_, err = e.svc.TaskRollback(ctxBG(), actor, rb.TaskID)
	wantMigErr(t, err, "MIG_006")
}

func derefAudit(d any) *string {
	switch v := d.(type) {
	case nil:
		return nil
	case *string:
		return v
	case string:
		s := v
		return &s
	case []byte:
		s := string(v)
		return &s
	}
	return nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func TestApplyValidationAndMutualExclusion(t *testing.T) {
	docker := &fakeDocker{containers: []DockerContainerFact{{ContainerID: "abc123", ContainerName: "web", Image: "nginx:1.25", State: "running"}}}
	e := newTestEnv(t, withCredReady(), withDocker(docker))
	e.buildRichBT()
	e.crontab.text = ""
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	nginxID := envNginxItemID(e, pv)
	manualCron := ""
	dockerID := ""
	for _, it := range pv.Items {
		if it.Kind == "cron_job" {
			manualCron = it.ItemID
		}
		if it.Kind == "docker_container" {
			dockerID = it.ItemID
		}
	}
	if manualCron == "" || dockerID == "" || nginxID == "" {
		t.Fatalf("fixture items missing manual=%q docker=%q nginx=%q", manualCron, dockerID, nginxID)
	}
	// docker 项：已纳管（processed=true），可迁但不参与 apply 勾选。
	for _, it := range pv.Items {
		if it.ItemID == dockerID && (!it.Processed || it.Feasibility != FeasibilityMigratable) {
			t.Fatalf("docker item = %+v", it)
		}
	}
	actor := Actor{Name: "admin", Source: SourceWeb}
	_, err = e.svc.TaskApply(ctxBG(), actor, ApplyRequest{})
	wantMigErr(t, err, "MIG_001")
	_, err = e.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: make([]string, MaxItemsPerTask+1)})
	wantMigErr(t, err, "MIG_001")
	_, err = e.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: []string{"  "}})
	wantMigErr(t, err, "MIG_001")
	// 不合规项整体拒绝：不存在 / 需人工 / 已处理。
	_, err = e.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: []string{"site_cert:site:/missing#0", manualCron, dockerID}})
	ec := wantMigErr(t, err, "MIG_003")
	m, ok := ec.Data().(map[string]any)
	if !ok {
		t.Fatalf("MIG_003 data = %#v", ec.Data())
	}
	refs, ok := m["items"].([]SelectionItemRef)
	if !ok || len(refs) != 3 {
		t.Fatalf("MIG_003 items = %#v", m["items"])
	}
	reasons := map[string]string{}
	for _, r := range refs {
		reasons[r.ItemID] = r.Reason
	}
	if reasons["site_cert:site:/missing#0"] != "not_found" || reasons[manualCron] != "manual" || reasons[dockerID] != "processed" {
		t.Fatalf("MIG_003 reasons = %+v", reasons)
	}
	for _, r := range refs {
		if r.ItemID != "site_cert:site:/missing#0" && r.Feasibility == nil {
			t.Fatalf("invalid item should carry feasibility: %+v", r)
		}
	}
	// 全机互斥：在途任务存在时重复发起 → MIG_004（data.taskId）。
	e2 := newTestEnv(t, withCredReady(), withQueuedWorkers())
	e2.buildRichBT()
	e2.crontab.text = ""
	pv2, err := e2.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	nginxID2 := envNginxItemID(e2, pv2)
	first, err := e2.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: []string{nginxID2}})
	mustOK(t, err)
	_, err = e2.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: []string{nginxID2}})
	ec4 := wantMigErr(t, err, "MIG_004")
	if mm, ok := ec4.Data().(map[string]any); !ok || mm["taskId"] != first.TaskID {
		t.Fatalf("MIG_004 data = %#v", ec4.Data())
	}
	_, err = e2.svc.TaskRollback(ctxBG(), actor, first.TaskID)
	wantMigErr(t, err, "MIG_004")
	// preview 仍可看并返回在途 taskId。
	pv3, err := e2.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	if pv3.RunningTaskID == nil || *pv3.RunningTaskID != first.TaskID {
		t.Fatalf("runningTaskId = %v", pv3.RunningTaskID)
	}
	e2.drainQueue()
	after, err := e2.svc.TaskDetailByID(ctxBG(), first.TaskID)
	mustOK(t, err)
	if after.Status != StatusSucceeded {
		t.Fatalf("after drain status = %s", after.Status)
	}
}

func TestApplyPartialFailureAndRollback(t *testing.T) {
	e := newTestEnv(t, withCredReady())
	e.buildRichBT()
	e.crontab.text = ""
	e.sites.regErr = errors.New("site registry down")
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	nginxID := envNginxItemID(e, pv)
	siteID := ""
	for _, it := range pv.Items {
		if it.Kind == "site" && it.Name == "site.example.com" {
			siteID = it.ItemID
		}
	}
	actor := Actor{Name: "admin", Source: SourceWeb}
	created, err := e.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: []string{nginxID, siteID}})
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if detail.Status != StatusPartial {
		t.Fatalf("status = %s, want partial", detail.Status)
	}
	if detail.Error == nil || !strings.HasPrefix(*detail.Error, "MIG_008: 迁移执行失败") {
		t.Fatalf("error = %v", detail.Error)
	}
	if detail.FailedStage == nil || *detail.FailedStage != "execute" {
		t.Fatalf("failedStage = %v", detail.FailedStage)
	}
	if detail.SucceededCount != 1 || detail.FailedCount != 1 {
		t.Fatalf("counts = %+v", detail.TaskSummary)
	}
	// 部分失败不撤销已成功项（I-05）：env 已登记。
	if len(e.envs.envs) != 1 {
		t.Fatalf("env registry = %+v", e.envs.envs)
	}
	fin := e.findAudit("migration_apply_finished")
	if len(fin) != 1 || fin[0].Result != "failure" ||
		!strings.Contains(deref(derefAudit(fin[0].Detail)), `"errorCode":"MIG_008"`) {
		t.Fatalf("finish audit = %+v", fin)
	}
	// partial 可回滚：仅撤销已成功项（失败项 rollbackResult=skipped）。
	if !detail.Rollbackable {
		t.Fatalf("partial task should be rollbackable: %+v", detail.TaskSummary)
	}
	rb, err := e.svc.TaskRollback(ctxBG(), actor, created.TaskID)
	mustOK(t, err)
	rbDetail, err := e.svc.TaskDetailByID(ctxBG(), rb.TaskID)
	mustOK(t, err)
	if rbDetail.Status != StatusSucceeded {
		t.Fatalf("rollback status = %s (%v)", rbDetail.Status, rbDetail.Error)
	}
	for _, r := range rbDetail.ItemResults {
		if r.RollbackResult == nil {
			t.Fatalf("rollbackResult nil: %+v", r)
		}
		if r.Result == ResultSucceeded && *r.RollbackResult != ResultSucceeded {
			t.Fatalf("succeeded item rollback = %+v", r)
		}
		if r.Result == ResultFailed && *r.RollbackResult != ResultSkipped {
			t.Fatalf("failed item rollback = %+v", r)
		}
	}
	if len(e.envs.removes) != 1 || len(e.sites.removes) != 0 {
		t.Fatalf("undo calls env=%v site=%v", e.envs.removes, e.sites.removes)
	}
}

func TestApplyBackupFailureBlocksExecution(t *testing.T) {
	fs := failFS{failMkdirContain: SnapshotRoot}
	e := newTestEnv(t, withCredReady(), withFS(fs))
	e.buildRichBT()
	e.crontab.text = ""
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	nginxID := envNginxItemID(e, pv)
	actor := Actor{Name: "admin", Source: SourceWeb}
	created, err := e.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: []string{nginxID}})
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if detail.Status != StatusFailed || detail.Error == nil || !strings.HasPrefix(*detail.Error, "MIG_007: 迁移前备份失败") {
		t.Fatalf("backup failure detail = status=%s err=%v", detail.Status, detail.Error)
	}
	if detail.FailedStage == nil || *detail.FailedStage != "backup" {
		t.Fatalf("failedStage = %v", detail.FailedStage)
	}
	if len(detail.ItemResults) != 0 || len(e.envs.envs) != 0 || len(e.sites.registers) != 0 {
		t.Fatalf("backup failure must not register anything: results=%d envs=%d", len(detail.ItemResults), len(e.envs.envs))
	}
	fin := e.findAudit("migration_apply_finished")
	if len(fin) != 1 || fin[0].Result != "failure" || !strings.Contains(deref(derefAudit(fin[0].Detail)), `"errorCode":"MIG_007"`) {
		t.Fatalf("finish audit = %+v", fin)
	}
	if detail.Rollbackable {
		t.Fatal("backup-failed task must not be rollbackable")
	}
}

func TestApplyPruneOldSnapshots(t *testing.T) {
	e := newTestEnv(t, withCredReady())
	e.buildRichBT()
	e.crontab.text = ""
	for i := 1; i <= 3; i++ {
		id := e.createFinishedTask(ActionApply, e.clock.Add(time.Duration(i)*time.Second))
		dir := filepath.Join(e.dataDir, SnapshotRoot, itoa64(id))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "old.txt"), []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	if pv.Snapshots.Count != 3 || !pv.Snapshots.PruneNeeded {
		t.Fatalf("snapshots before apply = %+v", pv.Snapshots)
	}
	nginxID := envNginxItemID(e, pv)
	actor := Actor{Name: "admin", Source: SourceWeb}
	created, err := e.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: []string{nginxID}, PruneOldSnapshots: true})
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if detail.Status != StatusSucceeded || detail.Snapshot == nil {
		t.Fatalf("apply prune task = %s snapshot=%v", detail.Status, detail.Snapshot)
	}
	if created.TaskID != 4 {
		t.Fatalf("task id = %d, want 4", created.TaskID)
	}
	batches, err := e.svc.listSnapshotBatches()
	mustOK(t, err)
	if len(batches) != 3 || batches[0] != 2 || batches[1] != 3 || batches[2] != 4 {
		t.Fatalf("batches after prune = %v", batches)
	}
	pruned := e.findAudit("migration_snapshots_pruned")
	if len(pruned) != 1 || pruned[0].ObjectType != "migration_snapshot" || pruned[0].ObjectID == nil || *pruned[0].ObjectID != "snapshots" {
		t.Fatalf("prune audit = %+v", pruned)
	}
	d := deref(derefAudit(pruned[0].Detail))
	if !strings.Contains(d, `"removedTaskIds":[1]`) || !strings.Contains(d, `"keptTaskIds":[2,3,4]`) {
		t.Fatalf("prune audit detail = %s", d)
	}
	if !strings.Contains(detail.OutputTail, "[prune]") {
		t.Fatalf("outputTail = %q", detail.OutputTail)
	}

	// 未确认 pruneOldSnapshots=false → 不自动删除。
	e2 := newTestEnv(t, withCredReady())
	e2.buildRichBT()
	e2.crontab.text = ""
	for i := 1; i <= 3; i++ {
		id := e2.createFinishedTask(ActionApply, e2.clock.Add(time.Duration(i)*time.Second))
		if err := os.MkdirAll(filepath.Join(e2.dataDir, SnapshotRoot, itoa64(id)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	pv2, err := e2.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	_, err = e2.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: []string{envNginxItemID(e2, pv2)}})
	mustOK(t, err)
	batches2, err := e2.svc.listSnapshotBatches()
	mustOK(t, err)
	if len(batches2) != 4 || len(e2.findAudit("migration_snapshots_pruned")) != 0 {
		t.Fatalf("snapshots without prune = %v", batches2)
	}
}

func itoa64(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func TestTaskListDetailAndRollbackValidation(t *testing.T) {
	e := newTestEnv(t, withCredReady())
	e.buildRichBT()
	e.crontab.text = ""
	actor := Actor{Name: "admin", Source: SourceWeb}
	pv, err := e.svc.PreviewList(ctxBG(), "", "", "")
	mustOK(t, err)
	nginxID := envNginxItemID(e, pv)
	created, err := e.svc.TaskApply(ctxBG(), actor, ApplyRequest{Items: []string{nginxID}})
	mustOK(t, err)

	// TaskList 参数校验。
	for _, tc := range []struct{ action, status, page, size string }{
		{"bogus", "", "", ""}, {"", "bogus", "", ""}, {"", "", "0", ""}, {"", "", "x", ""},
		{"", "", "", "0"}, {"", "", "", "101"}, {"", "", "", "x"},
	} {
		_, err := e.svc.TaskList(ctxBG(), tc.action, tc.status, tc.page, tc.size)
		wantMigErr(t, err, "MIG_001")
	}
	list, err := e.svc.TaskList(ctxBG(), ActionApply, StatusSucceeded, "1", "1")
	mustOK(t, err)
	if list.Total != 1 || len(list.Items) != 1 || list.Page != 1 || list.PageSize != 1 || list.GeneratedAt == "" {
		t.Fatalf("task list filtered = %+v", list)
	}
	if _, err := e.svc.TaskList(ctxBG(), ActionCleanup, "", "", ""); err != nil {
		t.Fatalf("filtered empty list: %v", err)
	}

	// TaskDetail 参数校验 / 不存在。
	for _, raw := range []string{"", "0", "-1", "abc", "999999999999999999999999"} {
		_, err := e.svc.TaskDetail(ctxBG(), raw)
		wantMigErr(t, err, "MIG_001")
	}
	_, err = e.svc.TaskDetail(ctxBG(), "999")
	wantMigErr(t, err, "MIG_005")
	det, err := e.svc.TaskDetail(ctxBG(), itoa64(created.TaskID))
	mustOK(t, err)
	if det.ID != created.TaskID {
		t.Fatalf("detail id = %d", det.ID)
	}

	// 回滚校验：非法 taskId / 不存在 / 非 apply / 非终态或失败 / 快照缺失。
	_, err = e.svc.TaskRollback(ctxBG(), actor, 0)
	wantMigErr(t, err, "MIG_001")
	_, err = e.svc.TaskRollback(ctxBG(), actor, 999)
	wantMigErr(t, err, "MIG_005")
	// 非 apply 任务（cleanup 成功）→ MIG_006。
	cleanupID := e.createFinishedTask(ActionCleanup, e.clock.Add(time.Second))
	_, err = e.svc.TaskRollback(ctxBG(), actor, cleanupID)
	wantMigErr(t, err, "MIG_006")
	// 失败 apply 任务 → MIG_006。
	failedID, err := e.store.Task().Create(ctxBG(), storemig.Task{Action: ActionApply, RequestedBy: "admin", CreatedAt: e.clock})
	mustOK(t, err)
	mustOK(t, e.store.Task().MarkRunning(ctxBG(), failedID, e.clock))
	mustOK(t, e.store.Task().Finish(ctxBG(), failedID, storemig.FinishPayload{Status: StatusFailed, Error: "x", FinishedAt: e.clock}))
	_, err = e.svc.TaskRollback(ctxBG(), actor, failedID)
	wantMigErr(t, err, "MIG_006")
	// 快照文件缺失 → MIG_026（data.missingFiles）。
	snapTaskID, err := e.store.Task().Create(ctxBG(), storemig.Task{Action: ActionApply, RequestedBy: "admin", CreatedAt: e.clock,
		Items: []TaskItem{{Name: "nginx"}}})
	mustOK(t, err)
	mustOK(t, e.store.Task().MarkRunning(ctxBG(), snapTaskID, e.clock))
	mustOK(t, e.store.Task().Finish(ctxBG(), snapTaskID, storemig.FinishPayload{
		Status: StatusSucceeded, FinishedAt: e.clock,
		Snapshot: &storemig.Snapshot{Dir: filepath.Join(e.dataDir, SnapshotRoot, "missing"), CreatedAt: e.clock.Format(time.RFC3339),
			Files: []storemig.SnapshotFile{{OriginalPath: "/www/server/nginx/conf/nginx.conf", BackupPath: "files/0-nginx.conf", SizeBytes: 1, Sha256: "deadbeef"}}},
	}))
	_, err = e.svc.TaskRollback(ctxBG(), actor, snapTaskID)
	ec := wantMigErr(t, err, "MIG_026")
	if m, ok := ec.Data().(map[string]any); !ok {
		t.Fatalf("MIG_026 data = %#v", ec.Data())
	} else if mf, ok := m["missingFiles"].([]string); !ok || len(mf) != 1 {
		t.Fatalf("MIG_026 missingFiles = %#v", m["missingFiles"])
	}
	// 该任务 rollbackable=false（快照不完整）。
	snapDetail, err := e.svc.TaskDetailByID(ctxBG(), snapTaskID)
	mustOK(t, err)
	if snapDetail.Rollbackable {
		t.Fatal("task with missing snapshot files must not be rollbackable")
	}
}

func TestRecoverInFlightOnStart(t *testing.T) {
	e := newTestEnv(t)
	repo := e.store.Task()
	// running 孤儿任务（source=cli）→ failed interrupted + finished 审计（沿用任务 source）。
	id, err := repo.Create(ctxBG(), storemig.Task{Action: ActionSwitchStandard, Source: SourceCLI, RequestedBy: "operator", CreatedAt: e.clock})
	mustOK(t, err)
	mustOK(t, repo.MarkRunning(ctxBG(), id, e.clock))
	e.svc.RecoverInFlight(ctxBG())
	got, err := repo.GetByID(ctxBG(), id)
	mustOK(t, err)
	if got.Status != StatusFailed || got.FailedStage != FailedStageInterrupted || got.Error != InterruptedError || got.FinishedAt == nil {
		t.Fatalf("recovered = %+v", got)
	}
	fin := e.findAudit("migration_switch_finished")
	if len(fin) != 1 || fin[0].Result != "failure" || fin[0].Source != "cli" ||
		!strings.Contains(deref(derefAudit(fin[0].Detail)), `"failedStage":"interrupted"`) {
		t.Fatalf("recovery audit = %+v", fin)
	}
	// 遗留 pending 任务 → 同样终态化（防互斥死锁）。
	pid, err := repo.Create(ctxBG(), storemig.Task{Action: ActionCleanup, RequestedBy: "admin", CreatedAt: e.clock})
	mustOK(t, err)
	e.svc.RecoverInFlight(ctxBG())
	pgot, err := repo.GetByID(ctxBG(), pid)
	mustOK(t, err)
	if pgot.Status != StatusFailed || pgot.FailedStage != FailedStageInterrupted || pgot.Error != InterruptedError {
		t.Fatalf("recovered pending = %+v", pgot)
	}
	if inf, err := repo.InFlight(ctxBG()); err != nil || inf != nil {
		t.Fatalf("in-flight after recovery = %+v err=%v", inf, err)
	}
	// 审计查询辅助兼容。
	_ = storeauth.AuditCondition{}
}
