package migration

import (
	"context"
	"fmt"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// worker_rollback.go 是 rollback 任务执行链（D-08；FR-12）：
// 按原任务 item_results 的逆序调用提供方撤销/恢复通道 → 还原 snapshot.files 中
// 被改写的宝塔文件（若有）→ 逐项 rollbackResult 如实（不可逆项 manual/failed，
// 不强行撤销 I-05）；不删除宝塔原始文件与数据。

type undoOutcome struct {
	result string
	reason string
}

func (s *Service) runRollbackWorker(ctx context.Context, task storemig.Task, ring *outputRing) finishSpec {
	fail := func(reason string) finishSpec {
		ring.append("[rollback] " + reason)
		return finishSpec{
			status:      StatusFailed,
			failedStage: "rollback",
			errorText:   taskErrorText(errcode.ErrMigRollbackFailed, reason),
			errorCode:   taskErrorCode(errcode.ErrMigRollbackFailed),
		}
	}
	if task.RelatedTaskID == nil {
		return fail("回滚任务缺少源任务引用")
	}
	src, err := s.store.Task().GetByID(ctx, *task.RelatedTaskID)
	if err != nil {
		return fail("原迁移任务不存在")
	}
	if len(src.ItemResults) == 0 {
		return fail("原任务无逐项结果，无法回滚")
	}
	// 实时扫描供 part 回落定位（不强制依赖；缺失时按 item_results 自身字段/标识撤销）。
	liveMap := map[string]MigrationItem{}
	if sc, serr := s.scanSource(ctx); serr == nil {
		for _, it := range sc.Items {
			liveMap[it.ItemID] = it
		}
	}
	metaByID := map[string]TaskItem{}
	for _, ti := range src.Items {
		if ti.ItemID != nil {
			metaByID[*ti.ItemID] = ti
		}
	}

	results := make([]storemig.ItemResult, len(src.ItemResults))
	shared := map[string]undoOutcome{}
	timedOut := false
	for i := len(src.ItemResults) - 1; i >= 0; i-- {
		r := src.ItemResults[i]
		base := storemig.ItemResult{
			ItemID:      copyStrPtr(r.ItemID),
			Step:        copyStrPtr(r.Step),
			Category:    copyStrPtr(r.Category),
			Kind:        copyStrPtr(r.Kind),
			Name:        r.Name,
			Result:      r.Result,
			Reason:      copyStrPtr(r.Reason),
			ProviderRef: copyStrPtr(r.ProviderRef),
		}
		if r.Result != ResultSucceeded {
			rb := ResultSkipped
			base.RollbackResult = &rb
			ring.append(fmt.Sprintf("[rollback] %s: skipped（原项未成功，无需撤销）", r.Name))
			results[i] = base
			continue
		}
		if ctx.Err() != nil {
			timedOut = true
			rb := ResultFailed
			why := "任务执行超时"
			base.RollbackResult = &rb
			base.Reason = &why
			results[i] = base
			ring.append(fmt.Sprintf("[rollback] %s: failed（任务执行超时）", r.Name))
			continue
		}
		out := s.undoItem(ctx, r, metaByID, liveMap, shared, ring)
		base.RollbackResult = &out.result
		if out.reason != "" {
			base.Reason = &out.reason
		}
		ring.append(fmt.Sprintf("[rollback] %s: %s%s", r.Name, out.result, reasonSuffix(out.reason)))
		results[i] = base
	}

	// 还原快照中记录的被改写文件（若有；默认无改写 → 无动作）。
	restoreErr := ""
	if src.Snapshot != nil && len(src.Snapshot.Files) > 0 {
		missing, mismatched := s.verifySnapshot(src.Snapshot)
		if len(missing) > 0 || len(mismatched) > 0 {
			restoreErr = "快照备份文件缺失或摘要不符，无法还原被改写文件"
		} else if failedFiles := s.restoreSnapshotFiles(src.Snapshot); len(failedFiles) > 0 {
			restoreErr = "还原快照文件失败: " + strings.Join(failedFiles, ", ")
		}
		if restoreErr != "" {
			ring.append("[rollback] " + restoreErr)
		}
	}

	if restoreErr != "" {
		return finishSpec{
			status:      StatusFailed,
			results:     results,
			failedStage: "rollback",
			errorText:   taskErrorText(errcode.ErrMigRollbackFailed, restoreErr),
			errorCode:   taskErrorCode(errcode.ErrMigRollbackFailed),
		}
	}
	status, succ, failed, skip, manual := summarizeResults(results, true)
	if status == StatusSucceeded {
		return finishSpec{status: status, results: results}
	}
	reason := fmt.Sprintf("部分项未能撤销（成功 %d / 失败 %d / 跳过 %d / 需人工 %d）", succ, failed, skip, manual)
	if timedOut {
		reason = "任务执行超时"
	} else if fr := firstFailureReason(results, true); fr != "" {
		reason += "；首个失败原因: " + fr
	}
	return finishSpec{
		status:      status,
		results:     results,
		failedStage: "rollback",
		errorText:   taskErrorText(errcode.ErrMigRollbackFailed, reason),
		errorCode:   taskErrorCode(errcode.ErrMigRollbackFailed),
	}
}

func reasonSuffix(reason string) string {
	if reason == "" {
		return ""
	}
	return "（" + reason + "）"
}

// undoItem 逆序撤销单个已成功迁移项（提供方移除/恢复通道）。
func (s *Service) undoItem(ctx context.Context, r storemig.ItemResult, metaByID map[string]TaskItem, liveMap map[string]MigrationItem, shared map[string]undoOutcome, ring *outputRing) undoOutcome {
	kind := derefStr(r.Kind)
	if kind == "" {
		if ti, ok := metaByID[derefStr(r.ItemID)]; ok {
			kind = derefStr(ti.Kind)
		}
	}
	ref := derefStr(r.ProviderRef)
	itemID := derefStr(r.ItemID)
	// nginx 纳管来源登记为同一次登记（多站点/证书共享 providerRef）：仅撤销一次。
	if kind == "site" || kind == "cert" {
		if prev, ok := shared[ref]; ok {
			if prev.result == ResultSucceeded {
				return undoOutcome{result: ResultSucceeded}
			}
			return undoOutcome{result: prev.result, reason: "同一登记撤销未成功: " + prev.reason}
		}
	}
	callCtx, cancel := context.WithTimeout(ctx, s.providerTimeout)
	defer cancel()
	var err error
	switch kind {
	case "env_service":
		envType, installRoot := parseEnvRef(ref)
		if envType == "" || installRoot == "" {
			if live, ok := liveMap[itemID]; ok {
				if d, dok := live.Detail.(*EnvServiceDetail); dok {
					envType = d.EnvType
					if installRoot == "" {
						installRoot = strings.TrimPrefix(itemID, "env_container:env_service:")
					}
				}
			}
		}
		if envType == "" || installRoot == "" {
			return undoOutcome{result: ResultFailed, reason: "无法定位外部环境登记标识"}
		}
		err = s.envRegistry.RemoveExternalEnvRegistration(callCtx, envType, installRoot)
	case "node_project":
		name := strings.TrimPrefix(ref, "node_project:")
		if name == ref || name == "" {
			name = r.Name
		}
		err = s.nodeAdopter.ReleaseNodeProjectAdoption(callCtx, name)
	case "site", "cert":
		confRoot := strings.TrimPrefix(ref, "nginx_adoption:")
		if confRoot == ref || confRoot == "" {
			out := undoOutcome{result: ResultFailed, reason: "缺少 nginx 纳管来源登记标识"}
			shared[ref] = out
			return out
		}
		err = s.siteRegistry.RemoveNginxAdoptionSource(callCtx, confRoot)
		if err == nil {
			shared[ref] = undoOutcome{result: ResultSucceeded}
			return undoOutcome{result: ResultSucceeded}
		}
		out := classifyUndoErr(err)
		shared[ref] = out
		return out
	case "db_instance":
		suffix := strings.TrimPrefix(itemID, "database:db_instance:")
		engine := ""
		if parts := strings.SplitN(suffix, ":", 2); len(parts) == 2 {
			engine = parts[0]
		}
		if engine == "" || suffix == "" || suffix == itemID {
			if live, ok := liveMap[itemID]; ok {
				if d, dok := live.Detail.(*DBInstanceDetail); dok {
					engine = d.Engine
				}
			}
		}
		if engine == "" || suffix == "" || suffix == itemID {
			return undoOutcome{result: ResultFailed, reason: "无法定位外部实例登记标识"}
		}
		err = s.dbRegistry.RemoveExternalInstanceRegistration(callCtx, engine, suffix)
	case "cron_job":
		sig := strings.TrimPrefix(ref, "cron:")
		if sig == ref || sig == "" {
			sig = strings.TrimPrefix(itemID, "cron_firewall:cron_job:")
		}
		if sig == "" {
			return undoOutcome{result: ResultFailed, reason: "无法定位计划任务导入标识"}
		}
		err = s.cronImporter.RemoveImportedCronJob(callCtx, sig)
	case "firewall_rule":
		key := strings.TrimPrefix(ref, "firewall:")
		if key == ref || key == "" {
			key = strings.TrimPrefix(itemID, "cron_firewall:firewall_rule:")
		}
		parts := strings.SplitN(key, "|", 3)
		if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
			return undoOutcome{result: ResultFailed, reason: "无法定位防火墙规则导入标识"}
		}
		source := ""
		if len(parts) == 3 && parts[2] != "any" {
			source = parts[2]
		}
		err = s.fwImporter.RemoveImportedFirewallRules(callCtx, []FirewallRuleRef{
			{PortRange: parts[0], Protocol: parts[1], Source: source},
		})
	case "docker_container", "compose_project":
		return undoOutcome{result: ResultSkipped, reason: "沿用既有识别，无需撤销"}
	default:
		return undoOutcome{result: ResultFailed, reason: "未知迁移项类型: " + kind}
	}
	if err == nil {
		return undoOutcome{result: ResultSucceeded}
	}
	return classifyUndoErr(err)
}

func classifyUndoErr(err error) undoOutcome {
	if providerErrorsAsManual(err) {
		return undoOutcome{result: ResultManual, reason: defaultReason(err.Error(), "需人工处理，请按指引撤销")}
	}
	return undoOutcome{result: ResultFailed, reason: sanitizeErr(err)}
}

// parseEnvRef 解析 "env:<envType>:<installRoot>"（installRoot 可含冒号时保留其余段）。
func parseEnvRef(ref string) (envType, installRoot string) {
	if !strings.HasPrefix(ref, "env:") {
		return "", ""
	}
	rest := strings.TrimPrefix(ref, "env:")
	idx := strings.Index(rest, ":")
	if idx <= 0 || idx == len(rest)-1 {
		return "", ""
	}
	return rest[:idx], rest[idx+1:]
}
