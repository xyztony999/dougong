package cronback

import (
	"context"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/cronx"
)

// TestBtCronImporterOHS 覆盖 B.2-5：既有宝塔条目补全来源标注（不重复写、
// cron_source 仍 existing；撤销仅去标注）与面板任务等价导入（cron_source=panel，
// 移除删除本次创建条目）；幂等且未找到标需人工。
func TestBtCronImporterOHS(t *testing.T) {
	ctx := context.Background()
	env := newEnv(t, t.TempDir())
	existingLine := "0 3 * * * /www/server/cron/backup.sh"
	env.tab.content = existingLine + "\n"

	// ---- adopt_existing ----
	adopt := BtCronImport{
		Mode: "adopt_existing", Name: "宝塔备份", Expr: "0 3 * * *",
		Command: "/www/server/cron/backup.sh", Signature: "sig-adopt-1",
	}
	res, err := env.svc.ImportBtCronJobs(ctx, []BtCronImport{adopt})
	if err != nil || len(res) != 1 || res[0].Result != "succeeded" || res[0].TaskSignature != "sig-adopt-1" {
		t.Fatalf("adopt result = %+v err=%v", res, err)
	}
	raw, _ := env.tab.ReadRaw(ctx)
	if !strings.Contains(raw, "# dugong: migration:bt:sig-adopt-1") {
		t.Fatalf("annotation missing in crontab: %q", raw)
	}
	proj, _ := env.tab.List(ctx)
	if len(proj.Entries) != 1 || proj.Entries[0].Source != cronx.SourceExisting {
		t.Fatalf("adopted entry must keep source=existing: %+v", proj.Entries)
	}
	// 幂等：再次导入同签名 → skipped，不重复写标注。
	res2, err := env.svc.ImportBtCronJobs(ctx, []BtCronImport{adopt})
	if err != nil || len(res2) != 1 || res2[0].Result != "skipped" {
		t.Fatalf("adopt idempotent = %+v err=%v", res2, err)
	}
	// 未找到对应条目 → manual。
	resMissing, err := env.svc.ImportBtCronJobs(ctx, []BtCronImport{{
		Mode: "adopt_existing", Expr: "5 5 * * *", Command: "/no/such/cmd", Signature: "sig-missing",
	}})
	if err != nil || len(resMissing) != 1 || resMissing[0].Result != "manual" {
		t.Fatalf("adopt missing = %+v err=%v", resMissing, err)
	}
	// 回滚：仅撤销标注，原任务行保留。
	if err := env.svc.RemoveImportedCronJob(ctx, "sig-adopt-1"); err != nil {
		t.Fatalf("remove adopt: %v", err)
	}
	rawAfter, _ := env.tab.ReadRaw(ctx)
	if strings.Contains(rawAfter, "migration:bt:sig-adopt-1") {
		t.Fatalf("annotation not removed: %q", rawAfter)
	}
	if !strings.Contains(rawAfter, existingLine) {
		t.Fatalf("existing cron line must remain: %q", rawAfter)
	}
	if err := env.svc.RemoveImportedCronJob(ctx, "sig-adopt-1"); err != nil {
		t.Fatalf("remove adopt idempotent: %v", err)
	}

	// ---- import_panel_task ----
	panelJob := BtCronImport{
		Mode: "import_panel_task", Name: "面板任务", Expr: "0 4 * * *",
		Command: "/www/server/cron/panel.sh", Signature: "sig-panel-1",
		DependsOnPanelPath: true,
	}
	pres, err := env.svc.ImportBtCronJobs(ctx, []BtCronImport{panelJob})
	if err != nil || len(pres) != 1 || pres[0].Result != "succeeded" || pres[0].TaskSignature == "" {
		t.Fatalf("panel import = %+v err=%v", pres, err)
	}
	proj2, _ := env.tab.List(ctx)
	foundPanel := false
	for _, e := range proj2.Entries {
		if strings.Contains(e.Command, "/www/server/cron/panel.sh") {
			foundPanel = true
			if e.Source != cronx.SourcePanel {
				t.Fatalf("imported panel task source = %q, want panel", e.Source)
			}
			if e.Remark == nil || !strings.Contains(*e.Remark, "迁移自宝塔") {
				t.Fatalf("imported task remark = %v", e.Remark)
			}
		}
	}
	if !foundPanel {
		t.Fatalf("imported panel task not found: %+v", proj2.Entries)
	}
	// 幂等：同签名再次导入 → skipped（不重复写 crontab）。
	pres2, err := env.svc.ImportBtCronJobs(ctx, []BtCronImport{panelJob})
	if err != nil || len(pres2) != 1 || pres2[0].Result != "skipped" {
		t.Fatalf("panel import idempotent = %+v err=%v", pres2, err)
	}
	// 回滚：删除本次创建的条目；原既有宝塔条目不动。
	if err := env.svc.RemoveImportedCronJob(ctx, pres[0].TaskSignature); err != nil {
		t.Fatalf("remove panel import: %v", err)
	}
	proj3, _ := env.tab.List(ctx)
	for _, e := range proj3.Entries {
		if strings.Contains(e.Command, "/www/server/cron/panel.sh") {
			t.Fatalf("imported panel task still present: %+v", e)
		}
	}
	if len(proj3.Entries) != 1 || !strings.Contains(proj3.Entries[0].Command, "/www/server/cron/backup.sh") {
		t.Fatalf("existing entry must remain after panel import rollback: %+v", proj3.Entries)
	}
	if err := env.svc.RemoveImportedCronJob(ctx, pres[0].TaskSignature); err != nil {
		t.Fatalf("remove panel import idempotent: %v", err)
	}
	// 无效表达式 → manual。
	badRes, err := env.svc.ImportBtCronJobs(ctx, []BtCronImport{{
		Mode: "import_panel_task", Expr: "not a cron", Command: "echo hi", Signature: "sig-bad",
	}})
	if err != nil || len(badRes) != 1 || badRes[0].Result != "manual" {
		t.Fatalf("invalid cron expr = %+v err=%v", badRes, err)
	}
}
