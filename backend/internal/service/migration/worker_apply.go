package migration

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// worker_apply.go 是 apply 任务执行链（D-05/D-07；FR-09/FR-10）：
// ① 迁移前快照（失败阻断 MIG_007，零登记变更 I-04）→ 可选裁剪旧快照 →
// ② 按固定阶段顺序逐项调用提供方 OHS（环境与容器 → 站点与证书 → 数据库 →
// 计划任务与防火墙）；逐项结果如实、部分失败不撤销已成功项；
// ③ 终态 succeeded/partial/failed + finished 审计同事务定格。

type applyState struct {
	nginxDone bool
	nginxErr  error
	nginxRef  string
}

// orderTaskItemsForApply 按阶段顺序排序任务项（环境与容器 → 站点与证书 →
// 数据库 → 计划任务与防火墙；阶段内保持原顺序）。
func orderTaskItemsForApply(items []TaskItem) []TaskItem {
	out := make([]TaskItem, len(items))
	copy(out, items)
	rank := func(it TaskItem) (int, int) {
		cat := derefStr(it.Category)
		kind := derefStr(it.Kind)
		catRank := 9
		switch cat {
		case CategoryEnvContainer:
			catRank = 1
		case CategorySiteCert:
			catRank = 2
		case CategoryDatabase:
			catRank = 3
		case CategoryCronFirewall:
			catRank = 4
		}
		kindRank := 0
		if cat == CategoryEnvContainer {
			switch kind {
			case "env_service":
				kindRank = 1
			case "node_project":
				kindRank = 2
			case "docker_container":
				kindRank = 3
			case "compose_project":
				kindRank = 4
			}
		}
		return catRank, kindRank
	}
	sort.SliceStable(out, func(i, j int) bool {
		ci, ki := rank(out[i])
		cj, kj := rank(out[j])
		if ci != cj {
			return ci < cj
		}
		return ki < kj
	})
	return out
}

func (s *Service) runApplyWorker(ctx context.Context, task storemig.Task, pin taskPin, ring *outputRing) finishSpec {
	// ① 迁移前快照（先于任何登记/导入；失败阻断）。
	now := s.nowUTC().Format("2006-01-02T15:04:05Z07:00")
	snap, err := s.createSnapshot(ctx, task.ID, now)
	if err != nil {
		ring.append("[backup] 迁移前备份失败: " + sanitizeErr(err))
		return finishSpec{
			status:      StatusFailed,
			failedStage: "backup",
			errorText:   taskErrorText(errcode.ErrMigBackupFailed, err.Error()),
			errorCode:   taskErrorCode(errcode.ErrMigBackupFailed),
		}
	}
	ring.append("[backup] 快照目录 " + snap.Dir)

	// 可选裁剪旧快照（仅 pruneOldSnapshots=true；不自动删除；写 migration_snapshots_pruned 审计）。
	if pin.PruneOldSnapshots {
		s.pruneAndAudit(ctx, task, ring)
	}

	// ② 实时扫描取最新实况与完整 detail（与创建时校验一致性；实况变化按项如实）。
	liveMap := map[string]MigrationItem{}
	scanErr := ""
	if sc, serr := s.scanSource(ctx); serr != nil {
		scanErr = serr.Error()
		ring.append("[scan] 实时扫描失败: " + sanitizeReason(scanErr))
	} else {
		for _, it := range sc.Items {
			liveMap[it.ItemID] = it
		}
	}

	ordered := orderTaskItemsForApply(task.Items)
	results := make([]storemig.ItemResult, 0, len(ordered))
	state := &applyState{}
	timedOut := false
	for _, ti := range ordered {
		if ctx.Err() != nil {
			timedOut = true
			reason := "任务执行超时"
			results = append(results, itemResult(ti.ItemID, ti.Category, ti.Kind, ti.Name, ResultFailed, &reason, nil))
			ring.append("[apply] " + ti.Name + ": failed（任务执行超时）")
			continue
		}
		if scanErr != "" {
			reason := "实时扫描失败，无法执行该项"
			results = append(results, itemResult(ti.ItemID, ti.Category, ti.Kind, ti.Name, ResultFailed, &reason, nil))
			continue
		}
		res := s.applyOneItem(ctx, ti, liveMap, state, ring)
		results = append(results, res)
	}
	if timedOut {
		ring.append("[apply] 任务总超时（" + s.taskTimeout.String() + "）")
	}

	status, succ, fail, skip, manual := summarizeResults(results, false)
	if status == StatusSucceeded {
		return finishSpec{status: status, results: results, snapshot: snap}
	}
	reason := fmt.Sprintf("%d 项迁移项未成功（成功 %d / 失败 %d / 跳过 %d / 需人工 %d）", len(results)-succ, succ, fail, skip, manual)
	if timedOut {
		reason = "任务执行超时"
	} else if fr := firstFailureReason(results, false); fr != "" && fail == 1 && len(results) == 1 {
		reason = fr
	} else if fr != "" {
		reason = reason + "；首个失败原因: " + fr
	}
	return finishSpec{
		status:      status,
		results:     results,
		snapshot:    snap,
		failedStage: "execute",
		errorText:   taskErrorText(errcode.ErrMigApplyFailed, reason),
		errorCode:   taskErrorCode(errcode.ErrMigApplyFailed),
	}
}

// pruneAndAudit 裁剪旧快照至保留最近 SnapshotKeepBatches 批并写审计（失败不阻断迁移）。
func (s *Service) pruneAndAudit(ctx context.Context, task storemig.Task, ring *outputRing) {
	removed, kept, err := s.pruneSnapshots(SnapshotKeepBatches)
	if err != nil {
		ring.append("[prune] 裁剪旧快照失败（不阻断迁移）: " + sanitizeErr(err))
		return
	}
	if len(removed) == 0 {
		return
	}
	ring.append(fmt.Sprintf("[prune] 已裁剪旧快照 %d 批", len(removed)))
	source := task.Source
	if source != SourceWeb && source != SourceCLI {
		source = SourceWeb
	}
	entry := audit.Entry{
		ActorName:  task.RequestedBy,
		Category:   audit.CategoryChange,
		Action:     audit.ActionMigrationSnapshotsPruned,
		ObjectType: audit.ObjectTypeMigrationSnapshot,
		ObjectID:   "snapshots",
		Detail:     map[string]any{"removedTaskIds": removed, "keptTaskIds": kept},
		Result:     audit.ResultSuccess,
		Source:     source,
	}
	if aerr := s.store.Audit().Append(ctx, entry, s.nowUTC()); aerr != nil {
		slog.WarnContext(ctx, "migration: snapshot prune audit degraded", "task", task.ID, "err", aerr)
	}
}

// applyOneItem 执行单个迁移项（实况校验 + 提供方 OHS）。
func (s *Service) applyOneItem(ctx context.Context, ti TaskItem, liveMap map[string]MigrationItem, state *applyState, ring *outputRing) storemig.ItemResult {
	itemID := derefStr(ti.ItemID)
	if itemID == "" {
		reason := "任务项缺少 itemId"
		return itemResult(ti.ItemID, ti.Category, ti.Kind, ti.Name, ResultFailed, &reason, nil)
	}
	live, ok := liveMap[itemID]
	if !ok {
		reason := "迁移项已不存在（实况已变化）"
		ring.append(fmt.Sprintf("[apply] %s: failed（%s）", ti.Name, reason))
		return itemResult(ti.ItemID, ti.Category, ti.Kind, ti.Name, ResultFailed, &reason, nil)
	}
	if live.Processed {
		reason := "该项已处理（幂等跳过）"
		ring.append(fmt.Sprintf("[apply] %s: skipped（%s）", live.Name, reason))
		return itemResult(ti.ItemID, ti.Category, ti.Kind, live.Name, ResultSkipped, &reason, nil)
	}
	if live.Feasibility != FeasibilityMigratable {
		reason := "该项当前不可自动迁移，需人工确认"
		if live.Reason != nil && *live.Reason != "" {
			reason = *live.Reason
		}
		ring.append(fmt.Sprintf("[apply] %s: manual（%s）", live.Name, reason))
		return itemResult(ti.ItemID, ti.Category, ti.Kind, live.Name, ResultManual, &reason, nil)
	}
	result, reason, ref := s.applyLiveItem(ctx, live, state)
	res := itemResult(ti.ItemID, ti.Category, ti.Kind, live.Name, result, nil, nil)
	if result != ResultSucceeded && reason != "" {
		res.Reason = &reason
	}
	if ref != "" {
		res.ProviderRef = &ref
	}
	suffix := ""
	if reason != "" {
		suffix = "（" + reason + "）"
	}
	ring.append(fmt.Sprintf("[apply] %s: %s%s", live.Name, result, suffix))
	return res
}

// applyLiveItem 按 kind 调用提供方 OHS（单次提供方调用超时 ProviderCallTimeout）。
func (s *Service) applyLiveItem(ctx context.Context, live MigrationItem, state *applyState) (result, reason, providerRef string) {
	callCtx, cancel := context.WithTimeout(ctx, s.providerTimeout)
	defer cancel()
	switch live.Kind {
	case "env_service":
		d, ok := live.Detail.(*EnvServiceDetail)
		if !ok {
			return ResultFailed, "环境服务详情缺失", ""
		}
		installRoot := strings.TrimPrefix(live.ItemID, "env_container:env_service:")
		engine := ""
		if d.EnvType == EnvMySQL {
			if live.Name == "mariadb" {
				engine = DBEngineMariaDB
			} else {
				engine = DBEngineMySQL
			}
		}
		env := ExternalEnv{
			EnvType:     d.EnvType,
			Engine:      engine,
			BinaryPath:  d.BinaryPath,
			ConfigRoot:  d.ConfigRoot,
			DataDir:     derefStr(d.DataDir),
			ServiceUnit: derefStr(d.ServiceUnit),
			Version:     derefStr(live.Version),
			InitMode:    initModeOf(d),
			Source:      EnvSourceExternalBT,
			InstallRoot: installRoot,
		}
		if err := s.envRegistry.RegisterExternalEnv(callCtx, env); err != nil {
			return ResultFailed, sanitizeErr(err), ""
		}
		return ResultSucceeded, "", "env:" + d.EnvType + ":" + installRoot
	case "node_project":
		d, ok := live.Detail.(*NodeProjectDetail)
		if !ok {
			return ResultFailed, "Node 项目详情缺失", ""
		}
		startCmd := ""
		if d.StartMode != "unknown" {
			startCmd = d.StartMode
		}
		p := BtNodeProject{
			Name:           live.Name,
			ProjectDir:     d.ProjectDir,
			NodeVersion:    derefStr(d.NodeVersion),
			StartCommand:   startCmd,
			Port:           derefInt(d.Port),
			Domains:        nonNilStrings(d.Domains),
			PM2ProcessName: derefStr(d.PM2ProcessName),
		}
		res, err := s.nodeAdopter.AdoptNodeProject(callCtx, p)
		if err != nil {
			return ResultFailed, sanitizeErr(err), ""
		}
		ref := "node_project:" + live.Name
		switch res.Status {
		case "adopted", "registered", "already_exists":
			return ResultSucceeded, "", ref
		case "manual":
			return ResultManual, defaultReason(res.Reason, "提供方判定需人工处理"), ref
		default:
			return ResultFailed, defaultReason(res.Reason, "接管登记返回未知状态: "+res.Status), ref
		}
	case "docker_container", "compose_project":
		// 沿用 docker-mgmt 既有识别，不重复登记、不启停容器。
		return ResultSucceeded, "", "docker:" + live.Name
	case "site", "cert":
		if !state.nginxDone {
			state.nginxDone = true
			btRoot := s.btRootDir()
			src := NginxAdoptionSource{
				BinaryPath: cleanJoin(btRoot, "nginx", "sbin", "nginx"),
				ConfRoot:   cleanJoin(btRoot, "nginx", "conf"),
				VhostDir:   cleanJoin(btRoot, "panel", "vhost", "nginx"),
				CertDir:    cleanJoin(btRoot, "panel", "vhost", "cert"),
				Source:     EnvSourceExternalBT,
			}
			state.nginxErr = s.siteRegistry.RegisterNginxAdoptionSource(callCtx, src)
			state.nginxRef = "nginx_adoption:" + src.ConfRoot
		}
		if state.nginxErr != nil {
			return ResultFailed, "nginx 纳管来源登记失败: " + sanitizeReason(state.nginxErr.Error()), ""
		}
		return ResultSucceeded, "", state.nginxRef
	case "db_instance":
		d, ok := live.Detail.(*DBInstanceDetail)
		if !ok {
			return ResultFailed, "数据库实例详情缺失", ""
		}
		reg := ExternalInstanceRegistration{
			Engine:      d.Engine,
			ConnMode:    d.ConnMode,
			Host:        derefStr(d.Host),
			Port:        derefInt(d.Port),
			SocketPath:  derefStr(d.SocketPath),
			Version:     derefStr(live.Version),
			DataDir:     derefStr(d.DataDir),
			DisplayName: live.Name,
			Source:      EnvSourceExternalBT,
		}
		res, err := s.dbRegistry.RegisterExternalInstance(callCtx, reg)
		if err != nil {
			return ResultFailed, sanitizeErr(err), ""
		}
		ref := "instance:" + strconv.FormatInt(res.InstanceID, 10)
		switch res.Status {
		case InstanceRegistered, InstanceAlreadyExists:
			return ResultSucceeded, "", ref
		case InstanceCredentialMissing:
			return ResultManual, defaultReason(res.Reason, "缺少可用凭据，请到数据库管理配置凭据"), ref
		case InstanceUnreachable:
			return ResultManual, defaultReason(res.Reason, "实例不可达，需人工确认"), ref
		default:
			return ResultFailed, defaultReason(res.Reason, "实例登记返回未知状态: "+res.Status), ref
		}
	case "cron_job":
		d, ok := live.Detail.(*CronJobDetail)
		if !ok {
			return ResultFailed, "计划任务详情缺失", ""
		}
		sig := strings.TrimPrefix(live.ItemID, "cron_firewall:cron_job:")
		mode := "import_panel_task"
		if d.Origin == "crontab_existing" {
			mode = "adopt_existing"
		}
		job := BtCronImport{
			Mode:               mode,
			Name:               live.Name,
			Expr:               d.CronExpr,
			Command:            d.Command,
			Remark:             "迁移自宝塔：" + live.Name,
			Signature:          sig,
			DependsOnPanelPath: d.DependsOnPanelPath,
		}
		res, err := s.cronImporter.ImportBtCronJobs(callCtx, []BtCronImport{job})
		if err != nil {
			return ResultFailed, sanitizeErr(err), "cron:" + sig
		}
		if len(res) == 0 {
			return ResultFailed, "提供方未返回计划任务导入结果", "cron:" + sig
		}
		r0 := res[0]
		refSig := r0.TaskSignature
		if refSig == "" {
			refSig = sig
		}
		r, why := mapProviderImportResult(r0.Result, r0.Reason)
		return r, why, "cron:" + refSig
	case "firewall_rule":
		d, ok := live.Detail.(*FirewallRuleDetail)
		if !ok {
			return ResultFailed, "防火墙规则详情缺失", ""
		}
		key := strings.TrimPrefix(live.ItemID, "cron_firewall:firewall_rule:")
		rule := BtFirewallRule{PortRange: d.PortRange, Protocol: d.Protocol, Source: derefStr(d.Source), Action: d.Action}
		res, err := s.fwImporter.ImportBtFirewallRules(callCtx, []BtFirewallRule{rule})
		if err != nil {
			return ResultFailed, sanitizeErr(err), "firewall:" + key
		}
		if len(res) == 0 {
			return ResultFailed, "提供方未返回防火墙规则导入结果", "firewall:" + key
		}
		r0 := res[0]
		r, why := mapProviderImportResult(r0.Result, r0.Reason)
		return r, why, "firewall:" + key
	}
	return ResultFailed, "未知迁移项类型: " + live.Kind, ""
}

func initModeOf(d *EnvServiceDetail) string {
	if d.ServiceUnit != nil && *d.ServiceUnit != "" {
		return "systemd"
	}
	return "unknown"
}

func defaultReason(reason, fallback string) string {
	if strings.TrimSpace(reason) != "" {
		return sanitizeReason(reason)
	}
	return fallback
}

// mapProviderImportResult 将提供方逐项导入结果映射为 migration_item_result 语义。
func mapProviderImportResult(res, reason string) (string, string) {
	switch res {
	case ResultSucceeded:
		return ResultSucceeded, ""
	case ResultSkipped:
		return ResultSkipped, defaultReason(reason, "提供方跳过该项")
	case ResultManual:
		return ResultManual, defaultReason(reason, "提供方判定需人工处理")
	case ResultFailed:
		return ResultFailed, defaultReason(reason, "提供方判定该项失败")
	}
	return ResultFailed, defaultReason(reason, "提供方返回未知结果: "+res)
}
