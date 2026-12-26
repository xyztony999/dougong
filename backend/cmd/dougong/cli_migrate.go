package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	migsvc "github.com/dougong/dougong/backend/internal/service/migration"
)

// cli_migrate.go 实现 `dougong migrate-bt` CLI 子命令族（api-migration.md §3.6；
// D-19 / ⚠️A14 / ADR-030）：8 顶层子动作 scan / preview / apply / rollback /
// status / standard-switch（list/preview/apply/rollback）/ cleanup /
// cleanup-restore；复用进程内 migration service 层（无 HTTP 绕行），同一任务
// 台账/五态状态机/全机互斥/审计（source=cli）；写命令必须显式确认（-yes 或
// cleanup 的 -confirm <确认短语>），缺确认参数不执行任何动作并退出码 2；
// 退出码 0=成功 / 1=业务或执行失败 / 2=用法或参数校验失败（沿 D-P17）。

const migrateBTUsage = `用法: dougong migrate-bt <子命令> [flags]
子命令:
  scan [-json]                                             只读扫描摘要
  preview [-category <类别>] [-feasibility <结论>] [-processed] [-dry-run] [-json]
                                                           只读迁移预览清单
  apply -items <itemId[,itemId...]|all> -yes [-prune-snapshots] [-json]
                                                           执行迁移（同步至终态）
  rollback -task <taskId> -yes [-json]                     迁移回滚
  status [-task <taskId>] [-json]                          任务列表 / 任务详情
  standard-switch list [-json]                             标准版切换候选服务
  standard-switch preview -service <env_type> [-json]      标准版切换预检与计划
  standard-switch apply -service <env_type> -yes [-json]   标准版切换执行
  standard-switch rollback -service <env_type> [-uninstall-standard-package] -yes [-json]
                                                           标准版切换回滚
  cleanup [-json]                                          残留清理预览
  cleanup -items <itemId[,itemId...]|all> -confirm <确认短语> [-json]
                                                           残留清理执行
  cleanup-restore -task <cleanupTaskId> [-items <itemId[,itemId...]>] -yes [-json]
                                                           残留清理恢复
通用标志: -config <path>（配置文件路径；数据目录/配置路径解析）`

// runMigrateBT 是 `dougong migrate-bt` 分发入口（args 为子命令后的参数）。
func runMigrateBT(ctx context.Context, env cliEnv, args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(env.stdout, migrateBTUsage)
		return cliExitUsage
	}
	sub := args[0]
	rest := args[1:]
	if sub == "standard-switch" && len(rest) == 0 {
		fmt.Fprintln(env.stdout, migrateBTUsage)
		return cliExitUsage
	}
	// 先做用法级校验（缺确认参数/缺必填参数），尽量在打开数据目录前退出 2。
	if code, done := precheckMigrateUsage(sub, rest); done {
		if code != cliExitOK {
			fmt.Fprintln(env.stdout, precheckMessage(code, sub))
		}
		return code
	}
	svc, err := openCLIServices(ctx, env)
	if err != nil {
		fmt.Fprintf(env.stdout, "打开面板数据失败: %v\n", err)
		return cliExitFail
	}
	defer svc.close()
	panelDataDir := filepath.Dir(svc.cfg.DBPath)
	mig := newMigrationCLIService(svc.cfg, svc.db, panelDataDir)
	actor := migsvc.Actor{Name: env.operator, Source: migsvc.SourceCLI}

	switch sub {
	case "scan":
		return cliMigrateScan(ctx, env, mig, rest)
	case "preview":
		return cliMigratePreview(ctx, env, mig, rest)
	case "apply":
		return cliMigrateApply(ctx, env, mig, actor, rest)
	case "rollback":
		return cliMigrateRollback(ctx, env, mig, actor, rest)
	case "status":
		return cliMigrateStatus(ctx, env, mig, rest)
	case "standard-switch":
		return cliMigrateStandardSwitch(ctx, env, mig, actor, rest[0], rest[1:])
	case "cleanup":
		return cliMigrateCleanup(ctx, env, mig, actor, rest)
	case "cleanup-restore":
		return cliMigrateCleanupRestore(ctx, env, mig, actor, rest)
	default:
		fmt.Fprintf(env.stdout, "MIG_001: 参数错误 — 未知子命令 %q\n%s\n", sub, migrateBTUsage)
		return cliExitUsage
	}
}

// precheckMigrateUsage 只解析必要标志以拦截缺确认参数（不执行任何动作）。
func precheckMigrateUsage(sub string, rest []string) (int, bool) {
	hasFlag := func(name string) bool {
		for _, a := range rest {
			if a == "-"+name || a == "--"+name || strings.HasPrefix(a, "-"+name+"=") || strings.HasPrefix(a, "--"+name+"=") {
				return true
			}
		}
		return false
	}
	flagVal := func(name string) string {
		for i := 0; i < len(rest); i++ {
			a := rest[i]
			if a == "-"+name || a == "--"+name {
				if i+1 < len(rest) {
					return rest[i+1]
				}
				return ""
			}
			if strings.HasPrefix(a, "-"+name+"=") || strings.HasPrefix(a, "--"+name+"=") {
				return a[strings.Index(a, "=")+1:]
			}
		}
		return ""
	}
	switch sub {
	case "apply":
		if flagVal("items") == "" || !hasFlag("yes") {
			return cliExitUsage, true
		}
	case "rollback":
		if flagVal("task") == "" || !hasFlag("yes") {
			return cliExitUsage, true
		}
	case "standard-switch":
		if len(rest) == 0 {
			return cliExitUsage, true
		}
		act := rest[0]
		args := rest[1:]
		subHas := func(name string) bool {
			for _, a := range args {
				if a == "-"+name || a == "--"+name || strings.HasPrefix(a, "-"+name+"=") || strings.HasPrefix(a, "--"+name+"=") {
					return true
				}
			}
			return false
		}
		subVal := func(name string) string {
			for i := 0; i < len(args); i++ {
				a := args[i]
				if a == "-"+name || a == "--"+name {
					if i+1 < len(args) {
						return args[i+1]
					}
					return ""
				}
				if strings.HasPrefix(a, "-"+name+"=") || strings.HasPrefix(a, "--"+name+"=") {
					return a[strings.Index(a, "=")+1:]
				}
			}
			return ""
		}
		switch act {
		case "preview":
			if subVal("service") == "" {
				return cliExitUsage, true
			}
		case "apply":
			if subVal("service") == "" || !subHas("yes") {
				return cliExitUsage, true
			}
		case "rollback":
			if subVal("service") == "" || !subHas("yes") {
				return cliExitUsage, true
			}
		case "list":
		default:
			return cliExitUsage, true
		}
	case "cleanup":
		hasItems := hasFlag("items")
		hasConfirm := hasFlag("confirm")
		if hasItems != hasConfirm {
			return cliExitUsage, true
		}
		if hasItems && (flagVal("items") == "" || flagVal("confirm") == "") {
			return cliExitUsage, true
		}
	case "cleanup-restore":
		if flagVal("task") == "" || !hasFlag("yes") {
			return cliExitUsage, true
		}
	}
	return cliExitOK, false
}

func precheckMessage(code int, sub string) string {
	if code == cliExitUsage {
		if sub == "cleanup" {
			return "MIG_001: 参数错误 — cleanup 执行需同时提供 -items 与 -confirm <确认短语>（或都不提供以查看预览）\n" + migrateBTUsage
		}
		return "MIG_001: 参数错误 — 缺少必填参数或确认参数（写命令须显式 -yes / -confirm）\n" + migrateBTUsage
	}
	return ""
}

func newMigrateFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func parseMigrateFlags(env cliEnv, fs *flag.FlagSet, args []string) (bool, int) {
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(env.stdout, "MIG_001: 参数错误 — %v\n%s\n", err, migrateBTUsage)
		return false, cliExitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(env.stdout, "MIG_001: 参数错误 — 存在未识别参数 %q\n%s\n", fs.Arg(0), migrateBTUsage)
		return false, cliExitUsage
	}
	return true, 0
}

func emitJSON(env cliEnv, v any) int {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(env.stdout, "输出 JSON 失败: %v\n", err)
		return cliExitFail
	}
	fmt.Fprintln(env.stdout, string(b))
	return cliExitOK
}

// cliMigrateErr 将错误映射为退出码与可读文本（MIG_001/MIG_017 → 2；其余业务/
// 执行失败 → 1）。
func cliMigrateErr(env cliEnv, err error) int {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		code := cliExitFail
		switch ec.Symbol() {
		case "MIG_001", "MIG_017":
			code = cliExitUsage
		}
		fmt.Fprintln(env.stdout, formatMigErr(ec))
		return code
	}
	fmt.Fprintf(env.stdout, "执行失败: %v\n", err)
	return cliExitFail
}

func formatMigErr(ec *errcode.Error) string {
	base := ec.Symbol() + ": " + ec.Message()
	d := ec.Data()
	if d == nil {
		return base
	}
	b, err := json.Marshal(d)
	if err != nil {
		return base
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil {
		return base
	}
	if r, ok := m["reason"].(string); ok && r != "" {
		base += ": " + r
	}
	if items, ok := m["items"]; ok {
		if ib, err := json.Marshal(items); err == nil {
			base += "；明细: " + string(ib)
		}
	}
	if findings, ok := m["findings"]; ok {
		if fb, err := json.Marshal(findings); err == nil {
			base += "；阻断项: " + string(fb)
		}
	}
	return base
}

// ---- 子命令实现 ----

func cliMigrateScan(ctx context.Context, env cliEnv, svc *migsvc.Service, args []string) int {
	fs := newMigrateFlagSet("scan")
	jsonOut := fs.Bool("json", false, "JSON 输出")
	if ok, code := parseMigrateFlags(env, fs, args); !ok {
		return code
	}
	data, err := svc.ScanSummary(ctx)
	if err != nil {
		return cliMigrateErr(env, err)
	}
	if *jsonOut {
		return emitJSON(env, data)
	}
	fmt.Fprintf(env.stdout, "宝塔存在形态: %s\n", data.SourceState)
	fmt.Fprintf(env.stdout, "面板路径: %s\n", data.Source.PanelPath)
	fmt.Fprintf(env.stdout, "汇总: 共 %d 项（可迁 %d / 需人工 %d / 不可迁 %d / 已处理 %d）\n",
		data.Summary.Total, data.Summary.Migratable, data.Summary.Manual, data.Summary.Unmigratable, data.Summary.Processed)
	if data.Source.MetadataNote != nil && *data.Source.MetadataNote != "" {
		fmt.Fprintf(env.stdout, "说明: %s\n", *data.Source.MetadataNote)
	}
	fmt.Fprintf(env.stdout, "扫描时间: %s\n", data.ScannedAt)
	return cliExitOK
}

func cliMigratePreview(ctx context.Context, env cliEnv, svc *migsvc.Service, args []string) int {
	fs := newMigrateFlagSet("preview")
	category := fs.String("category", "", "类别筛选")
	feasibility := fs.String("feasibility", "", "结论筛选")
	processed := fs.Bool("processed", false, "仅已处理")
	_ = fs.Bool("dry-run", false, "显式 dry-run（恒只读）")
	jsonOut := fs.Bool("json", false, "JSON 输出")
	if ok, code := parseMigrateFlags(env, fs, args); !ok {
		return code
	}
	processedRaw := ""
	if *processed {
		processedRaw = "true"
	}
	data, err := svc.PreviewList(ctx, *category, *feasibility, processedRaw)
	if err != nil {
		return cliMigrateErr(env, err)
	}
	if *jsonOut {
		return emitJSON(env, data)
	}
	fmt.Fprintf(env.stdout, "宝塔存在形态: %s\n", data.SourceState)
	fmt.Fprintf(env.stdout, "汇总: 共 %d 项（可迁 %d / 需人工 %d / 不可迁 %d / 已处理 %d）\n",
		data.Summary.Total, data.Summary.Migratable, data.Summary.Manual, data.Summary.Unmigratable, data.Summary.Processed)
	for _, it := range data.Items {
		state := ""
		if it.Processed {
			state = " [已处理]"
		}
		line := fmt.Sprintf("  - [%s/%s] %s (%s)%s", it.Category, it.Feasibility, it.Name, it.ItemID, state)
		if it.Reason != nil && *it.Reason != "" {
			line += " — " + *it.Reason
		}
		fmt.Fprintln(env.stdout, line)
	}
	fmt.Fprintf(env.stdout, "快照批次: %d（保留 %d 批，需确认裁剪: %t）\n", data.Snapshots.Count, data.Snapshots.Keep, data.Snapshots.PruneNeeded)
	if data.RunningTaskID != nil {
		fmt.Fprintf(env.stdout, "在途任务: #%d\n", *data.RunningTaskID)
	}
	fmt.Fprintf(env.stdout, "扫描时间: %s\n", data.ScannedAt)
	return cliExitOK
}

func parseItemList(raw string) []string {
	out := make([]string, 0)
	for _, part := range strings.Split(raw, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func cliMigrateApply(ctx context.Context, env cliEnv, svc *migsvc.Service, actor migsvc.Actor, args []string) int {
	fs := newMigrateFlagSet("apply")
	itemsRaw := fs.String("items", "", "itemId 列表或 all")
	yes := fs.Bool("yes", false, "确认执行")
	prune := fs.Bool("prune-snapshots", false, "裁剪旧快照")
	jsonOut := fs.Bool("json", false, "JSON 输出")
	if ok, code := parseMigrateFlags(env, fs, args); !ok {
		return code
	}
	if strings.TrimSpace(*itemsRaw) == "" || !*yes {
		fmt.Fprintln(env.stdout, precheckMessage(cliExitUsage, "apply"))
		return cliExitUsage
	}
	var ids []string
	if strings.TrimSpace(*itemsRaw) == "all" {
		pv, err := svc.PreviewList(ctx, "", "", "")
		if err != nil {
			return cliMigrateErr(env, err)
		}
		for _, it := range pv.Items {
			if it.Feasibility == migsvc.FeasibilityMigratable && !it.Processed {
				ids = append(ids, it.ItemID)
			}
		}
		if len(ids) == 0 {
			fmt.Fprintln(env.stdout, "没有可迁移且未处理的项")
			return cliExitFail
		}
	} else {
		ids = parseItemList(*itemsRaw)
		if len(ids) == 0 {
			fmt.Fprintln(env.stdout, "MIG_001: 参数错误 — -items 不能为空")
			return cliExitUsage
		}
	}
	created, err := svc.TaskApply(ctx, actor, migsvc.ApplyRequest{Items: ids, PruneOldSnapshots: *prune})
	if err != nil {
		return cliMigrateErr(env, err)
	}
	detail, err := svc.TaskDetailByID(ctx, created.TaskID)
	if err != nil {
		return cliMigrateErr(env, err)
	}
	return emitTaskDetailOutcome(env, detail, *jsonOut)
}

func cliMigrateRollback(ctx context.Context, env cliEnv, svc *migsvc.Service, actor migsvc.Actor, args []string) int {
	fs := newMigrateFlagSet("rollback")
	taskID := fs.Int64("task", 0, "apply 任务 id")
	yes := fs.Bool("yes", false, "确认执行")
	jsonOut := fs.Bool("json", false, "JSON 输出")
	if ok, code := parseMigrateFlags(env, fs, args); !ok {
		return code
	}
	if *taskID <= 0 || !*yes {
		fmt.Fprintln(env.stdout, precheckMessage(cliExitUsage, "rollback"))
		return cliExitUsage
	}
	created, err := svc.TaskRollback(ctx, actor, *taskID)
	if err != nil {
		return cliMigrateErr(env, err)
	}
	detail, err := svc.TaskDetailByID(ctx, created.TaskID)
	if err != nil {
		return cliMigrateErr(env, err)
	}
	return emitTaskDetailOutcome(env, detail, *jsonOut)
}

func cliMigrateStatus(ctx context.Context, env cliEnv, svc *migsvc.Service, args []string) int {
	fs := newMigrateFlagSet("status")
	taskID := fs.Int64("task", 0, "任务 id")
	jsonOut := fs.Bool("json", false, "JSON 输出")
	if ok, code := parseMigrateFlags(env, fs, args); !ok {
		return code
	}
	taskSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "task" {
			taskSet = true
		}
	})
	if taskSet {
		if *taskID <= 0 {
			fmt.Fprintln(env.stdout, "MIG_001: 参数错误 — task 必须为正整数")
			return cliExitUsage
		}
		detail, err := svc.TaskDetailByID(ctx, *taskID)
		if err != nil {
			return cliMigrateErr(env, err)
		}
		if *jsonOut {
			return emitJSON(env, detail)
		}
		printTaskDetail(env, detail)
		return cliExitOK
	}
	list, err := svc.TaskList(ctx, "", "", "", "")
	if err != nil {
		return cliMigrateErr(env, err)
	}
	if *jsonOut {
		return emitJSON(env, list)
	}
	fmt.Fprintf(env.stdout, "任务总数: %d（第 %d 页，每页 %d）\n", list.Total, list.Page, list.PageSize)
	for _, it := range list.Items {
		line := fmt.Sprintf("  - #%d %s %s 来源=%s 发起者=%s 创建=%s", it.ID, it.Action, it.Status, it.Source, it.RequestedBy, it.CreatedAt)
		if it.Error != nil && *it.Error != "" {
			line += " — " + *it.Error
		}
		fmt.Fprintln(env.stdout, line)
	}
	if list.InFlightTaskID != nil {
		fmt.Fprintf(env.stdout, "在途任务: #%d\n", *list.InFlightTaskID)
	}
	return cliExitOK
}

func cliMigrateStandardSwitch(ctx context.Context, env cliEnv, svc *migsvc.Service, actor migsvc.Actor, action string, args []string) int {
	switch action {
	case "list":
		fs := newMigrateFlagSet("standard-switch list")
		jsonOut := fs.Bool("json", false, "JSON 输出")
		if ok, code := parseMigrateFlags(env, fs, args); !ok {
			return code
		}
		data, err := svc.SwitchList(ctx)
		if err != nil {
			return cliMigrateErr(env, err)
		}
		if *jsonOut {
			return emitJSON(env, data)
		}
		if len(data.Items) == 0 {
			fmt.Fprintln(env.stdout, "暂无已接管的宝塔装外部服务")
		}
		for _, c := range data.Items {
			line := fmt.Sprintf("  - %s (%s) 版本=%s 支持切换=%t", c.Service, c.DisplayName, ptrOrDash(c.Version), c.Supported)
			if c.Engine != nil {
				line += " 引擎=" + *c.Engine
			}
			if c.UnsupportedReason != nil {
				line += " — " + *c.UnsupportedReason
			}
			fmt.Fprintln(env.stdout, line)
		}
		return cliExitOK
	case "preview":
		fs := newMigrateFlagSet("standard-switch preview")
		service := fs.String("service", "", "目标服务 env_type")
		jsonOut := fs.Bool("json", false, "JSON 输出")
		if ok, code := parseMigrateFlags(env, fs, args); !ok {
			return code
		}
		data, err := svc.SwitchPreview(ctx, *service)
		if err != nil {
			return cliMigrateErr(env, err)
		}
		if *jsonOut {
			return emitJSON(env, data)
		}
		fmt.Fprintf(env.stdout, "服务: %s 结论: %s\n", data.Service, data.Conclusion)
		for _, r := range data.Reasons {
			fmt.Fprintf(env.stdout, "  - %s\n", r)
		}
		if data.Plan != nil {
			for _, st := range data.Plan.Steps {
				fmt.Fprintf(env.stdout, "  %s. %s — %s\n", st.Step, st.Title, st.Description)
			}
			fmt.Fprintf(env.stdout, "停机提示: %s\n回滚方案: %s\n", data.Plan.DowntimeHint, data.Plan.RollbackPlan)
		}
		fmt.Fprintf(env.stdout, "生成时间: %s\n", data.GeneratedAt)
		return cliExitOK
	case "apply":
		fs := newMigrateFlagSet("standard-switch apply")
		service := fs.String("service", "", "目标服务 env_type")
		yes := fs.Bool("yes", false, "确认执行")
		jsonOut := fs.Bool("json", false, "JSON 输出")
		if ok, code := parseMigrateFlags(env, fs, args); !ok {
			return code
		}
		if strings.TrimSpace(*service) == "" || !*yes {
			fmt.Fprintln(env.stdout, precheckMessage(cliExitUsage, "standard-switch"))
			return cliExitUsage
		}
		created, err := svc.SwitchApply(ctx, actor, *service)
		if err != nil {
			return cliMigrateErr(env, err)
		}
		detail, err := svc.TaskDetailByID(ctx, created.TaskID)
		if err != nil {
			return cliMigrateErr(env, err)
		}
		return emitTaskDetailOutcome(env, detail, *jsonOut)
	case "rollback":
		fs := newMigrateFlagSet("standard-switch rollback")
		service := fs.String("service", "", "目标服务 env_type")
		uninstall := fs.Bool("uninstall-standard-package", false, "卸载标准版包（缺省 false 保留包与配置）")
		yes := fs.Bool("yes", false, "确认执行")
		jsonOut := fs.Bool("json", false, "JSON 输出")
		if ok, code := parseMigrateFlags(env, fs, args); !ok {
			return code
		}
		if strings.TrimSpace(*service) == "" || !*yes {
			fmt.Fprintln(env.stdout, precheckMessage(cliExitUsage, "standard-switch"))
			return cliExitUsage
		}
		created, err := svc.SwitchRollback(ctx, actor, *service, *uninstall)
		if err != nil {
			return cliMigrateErr(env, err)
		}
		detail, err := svc.TaskDetailByID(ctx, created.TaskID)
		if err != nil {
			return cliMigrateErr(env, err)
		}
		return emitTaskDetailOutcome(env, detail, *jsonOut)
	}
	fmt.Fprintf(env.stdout, "MIG_001: 参数错误 — 未知 standard-switch 子动作 %q（可用：list / preview / apply / rollback）\n", action)
	return cliExitUsage
}

func cliMigrateCleanup(ctx context.Context, env cliEnv, svc *migsvc.Service, actor migsvc.Actor, args []string) int {
	fs := newMigrateFlagSet("cleanup")
	itemsRaw := fs.String("items", "", "itemId 列表或 all")
	confirm := fs.String("confirm", "", "确认短语")
	jsonOut := fs.Bool("json", false, "JSON 输出")
	if ok, code := parseMigrateFlags(env, fs, args); !ok {
		return code
	}
	hasItems := strings.TrimSpace(*itemsRaw) != ""
	hasConfirm := *confirm != ""
	if hasItems != hasConfirm {
		fmt.Fprintln(env.stdout, precheckMessage(cliExitUsage, "cleanup"))
		return cliExitUsage
	}
	if !hasItems {
		// 只读清理预览。
		data, err := svc.CleanupPreview(ctx)
		if err != nil {
			return cliMigrateErr(env, err)
		}
		if *jsonOut {
			return emitJSON(env, data)
		}
		fmt.Fprintf(env.stdout, "默认保留: %t 确认短语: %s 隔离目录可用: %t\n", data.DefaultKeep, data.ConfirmPhrase, data.QuarantineAvailable)
		fmt.Fprintf(env.stdout, "依赖阻断: %t（%d 项发现）\n", data.DependencyCheck.Blocked, len(data.DependencyCheck.Findings))
		for _, f := range data.DependencyCheck.Findings {
			fmt.Fprintf(env.stdout, "  - [%s] %s — %s\n", f.Kind, f.Name, f.Reason)
		}
		for _, it := range data.Items {
			line := fmt.Sprintf("  - [%s] %s (%s) 可清理=%t", it.Kind, it.Name, it.ItemID, it.Cleanable)
			if it.BlockReason != nil && *it.BlockReason != "" {
				line += " — " + *it.BlockReason
			}
			fmt.Fprintln(env.stdout, line)
		}
		return cliExitOK
	}
	var ids []string
	if strings.TrimSpace(*itemsRaw) == "all" {
		pv, err := svc.CleanupPreview(ctx)
		if err != nil {
			return cliMigrateErr(env, err)
		}
		for _, it := range pv.Items {
			if it.Cleanable {
				ids = append(ids, it.ItemID)
			}
		}
		if len(ids) == 0 {
			fmt.Fprintln(env.stdout, "没有可清理项")
			return cliExitFail
		}
	} else {
		ids = parseItemList(*itemsRaw)
	}
	created, err := svc.CleanupApply(ctx, actor, migsvc.CleanupApplyRequest{ItemIDs: ids, ConfirmText: *confirm})
	if err != nil {
		return cliMigrateErr(env, err)
	}
	detail, err := svc.TaskDetailByID(ctx, created.TaskID)
	if err != nil {
		return cliMigrateErr(env, err)
	}
	return emitTaskDetailOutcome(env, detail, *jsonOut)
}

func cliMigrateCleanupRestore(ctx context.Context, env cliEnv, svc *migsvc.Service, actor migsvc.Actor, args []string) int {
	fs := newMigrateFlagSet("cleanup-restore")
	taskID := fs.Int64("task", 0, "cleanup 任务 id")
	itemsRaw := fs.String("items", "", "itemId 列表（缺省全部清理项）")
	yes := fs.Bool("yes", false, "确认执行")
	jsonOut := fs.Bool("json", false, "JSON 输出")
	if ok, code := parseMigrateFlags(env, fs, args); !ok {
		return code
	}
	if *taskID <= 0 || !*yes {
		fmt.Fprintln(env.stdout, precheckMessage(cliExitUsage, "cleanup-restore"))
		return cliExitUsage
	}
	req := migsvc.CleanupRestoreRequest{TaskID: *taskID}
	if strings.TrimSpace(*itemsRaw) != "" {
		ids := parseItemList(*itemsRaw)
		req.ItemIDs = &ids
	}
	created, err := svc.CleanupRestore(ctx, actor, req)
	if err != nil {
		return cliMigrateErr(env, err)
	}
	detail, err := svc.TaskDetailByID(ctx, created.TaskID)
	if err != nil {
		return cliMigrateErr(env, err)
	}
	return emitTaskDetailOutcome(env, detail, *jsonOut)
}

// ---- 输出辅助 ----

func emitTaskDetailOutcome(env cliEnv, detail *migsvc.TaskDetail, jsonOut bool) int {
	if jsonOut {
		code := emitJSON(env, detail)
		if code != cliExitOK {
			return code
		}
	} else {
		printTaskDetail(env, detail)
	}
	if detail.Status == migsvc.StatusSucceeded {
		return cliExitOK
	}
	return cliExitFail
}

func printTaskDetail(env cliEnv, d *migsvc.TaskDetail) {
	fmt.Fprintf(env.stdout, "任务 #%d %s 状态=%s 来源=%s 发起者=%s\n", d.ID, d.Action, d.Status, d.Source, d.RequestedBy)
	fmt.Fprintf(env.stdout, "创建时间: %s", d.CreatedAt)
	if d.StartedAt != nil {
		fmt.Fprintf(env.stdout, " 开始时间: %s", *d.StartedAt)
	}
	if d.FinishedAt != nil {
		fmt.Fprintf(env.stdout, " 完成时间: %s", *d.FinishedAt)
	}
	fmt.Fprintln(env.stdout)
	if d.FailedStage != nil && *d.FailedStage != "" {
		fmt.Fprintf(env.stdout, "失败阶段: %s\n", *d.FailedStage)
	}
	if d.Error != nil && *d.Error != "" {
		fmt.Fprintf(env.stdout, "错误: %s\n", *d.Error)
	}
	fmt.Fprintf(env.stdout, "逐项结果 (%d):\n", len(d.ItemResults))
	for _, r := range d.ItemResults {
		line := fmt.Sprintf("  - %s: %s", r.Name, r.Result)
		if r.RollbackResult != nil {
			line += fmt.Sprintf("（回滚结果: %s）", *r.RollbackResult)
		}
		if r.Step != nil {
			line += fmt.Sprintf(" [步骤 %s]", *r.Step)
		}
		if r.Reason != nil && *r.Reason != "" {
			line += " — " + *r.Reason
		}
		fmt.Fprintln(env.stdout, line)
	}
	if d.OutputTail != "" {
		fmt.Fprintf(env.stdout, "输出尾部:\n%s\n", d.OutputTail)
	}
}

func ptrOrDash(p *string) string {
	if p == nil || *p == "" {
		return "-"
	}
	return *p
}
