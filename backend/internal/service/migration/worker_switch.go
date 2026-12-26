package migration

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/dougong/dougong/backend/internal/errcode"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// worker_switch.go 是标准版切换与切换回滚执行链（D-09/D-10；S-94）：
//   - switch_standard 六步：backup → stop_bt → install_standard → map_config →
//     verify → register；任一步失败按逆序自动回滚到宝塔版（重启原服务、解除
//     标准版登记、清理未完成安装/配置）；自动回滚失败 failed_stage=auto_rollback。
//   - switch_standard_rollback 五步：stop_standard → restore_bt → handle_standard →
//     verify → register_bt；失败终态 failed（MIG_015）。

// btUnitForService 返回宝塔装服务的 systemd 单元名（BT 常规命名；空=运行时型）。
func btUnitForService(service string) string {
	switch service {
	case EnvNginx:
		return "nginx"
	case EnvMySQL:
		return "mysqld"
	case EnvRedis:
		return "redis"
	case EnvPHPFPM:
		return "php-fpm"
	case EnvMongoDB:
		return "mongod"
	}
	return ""
}

// lookupEnvByService 在外部环境登记中查找指定服务与来源（找不到返回 ok=false）。
func (s *Service) lookupEnvByService(ctx context.Context, service, source string) (ExternalEnv, bool, error) {
	envs, err := s.envRegistry.ListExternalEnvs(ctx)
	if err != nil {
		return ExternalEnv{}, false, err
	}
	for _, e := range envs {
		if e.EnvType == service && e.Source == source {
			return e, true, nil
		}
	}
	return ExternalEnv{}, false, nil
}

func (s *Service) runSwitchWorker(ctx context.Context, task storemig.Task, pin taskPin, ring *outputRing) finishSpec {
	_ = pin
	service := derefStr(task.TargetService)
	var targetItem TaskItem
	if len(task.Items) > 0 {
		targetItem = task.Items[0]
	}
	if service == "" && targetItem.Service != nil {
		service = *targetItem.Service
	}
	if service == "" {
		return finishSpec{
			status: StatusFailed, failedStage: "backup",
			errorText: taskErrorText(errcode.ErrMigSwitchFailed, "任务缺少目标服务"), errorCode: taskErrorCode(errcode.ErrMigSwitchFailed),
		}
	}
	installRoot := derefStr(targetItem.SourcePath)
	fromVersion := derefStr(targetItem.FromVersion)
	targetVersion := derefStr(targetItem.TargetVersion)

	// 读取外部宝塔装环境登记（失败时回落任务快照字段，不虚构成功）。
	env, found, lerr := s.lookupEnvByService(ctx, service, EnvSourceExternalBT)
	if lerr != nil {
		ring.append("[switch] 读取外部环境登记失败（使用任务快照继续）: " + sanitizeReason(lerr.Error()))
	}
	if !found {
		env = ExternalEnv{
			EnvType: service, Source: EnvSourceExternalBT,
			InstallRoot: installRoot, ConfigRoot: installRoot, BinaryPath: installRoot,
			ServiceUnit: btUnitForService(service), Version: fromVersion,
		}
	}
	if env.InstallRoot == "" {
		env.InstallRoot = installRoot
	}
	if env.ConfigRoot == "" {
		env.ConfigRoot = env.InstallRoot
	}

	results := make([]storemig.ItemResult, 0, len(SwitchSteps))
	executed := make([]string, 0, len(SwitchSteps))
	failedStep := ""
	failReason := ""
	backupDir := s.snapshotDir(task.ID)

	record := func(step string, result string, reason string) {
		title := switchStepByName(step).Title
		var rp *string
		if reason != "" {
			rp = &reason
		}
		results = append(results, stepResult(step, title, result, rp))
	}
	runStep := func(step string) (ok bool, reason string) {
		callCtx, cancel := context.WithTimeout(ctx, s.providerTimeout)
		defer cancel()
		switch step {
		case "backup":
			if err := s.fs.MkdirAll(backupDir, 0o700); err != nil {
				return false, "创建备份目录失败: " + sanitizeErr(err)
			}
			cfgRoot := env.ConfigRoot
			if cfgRoot != "" && dirExistsInFS(s.fs, cfgRoot) {
				dst := filepath.Join(backupDir, "switch-config")
				if err := copyTreeTo(s.fs, cfgRoot, dst); err != nil {
					return false, "备份宝塔配置失败: " + sanitizeErr(err)
				}
				ring.append("[switch] backup: 已备份配置目录 " + cfgRoot + " → " + dst)
			} else {
				ring.append("[switch] backup: 未发现配置目录，记录环境快照元数据")
			}
			meta := map[string]any{
				"service": service, "installRoot": env.InstallRoot, "configRoot": env.ConfigRoot,
				"fromVersion": fromVersion, "targetVersion": targetVersion,
				"createdAt": s.nowUTC().Format("2006-01-02T15:04:05Z07:00"),
			}
			if err := writeJSONFile(s.fs, filepath.Join(backupDir, "switch-backup.json"), meta); err != nil {
				return false, "写入备份元数据失败: " + sanitizeErr(err)
			}
			return true, ""
		case "stop_bt":
			unit := env.ServiceUnit
			if unit == "" {
				unit = btUnitForService(service)
			}
			if unit == "" {
				ring.append("[switch] stop_bt: 运行时型服务无 systemd 单元，跳过停止")
				return true, ""
			}
			if s.sysd == nil {
				return false, "systemd 通道未装配"
			}
			job, err := s.sysd.StopUnit(callCtx, unit)
			if err != nil {
				return false, "停止宝塔版服务失败: " + sanitizeErr(err)
			}
			if !job.Succeeded {
				return false, "停止宝塔版服务失败: " + defaultReason(job.Reason, "systemd 作业未成功")
			}
			if err := s.sysd.DisableUnit(callCtx, unit); err != nil {
				return false, "禁用宝塔版服务自启失败: " + sanitizeErr(err)
			}
			ring.append("[switch] stop_bt: 已停止并禁用自启 " + unit)
			return true, ""
		case "install_standard":
			instCtx, instCancel := context.WithTimeout(ctx, s.switchInstallTimeout)
			defer instCancel()
			err := s.pkg.InstallStandardEnv(instCtx, service, StandardInstallOptions{SkipPostInstallBootstrap: true})
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) || errors.Is(instCtx.Err(), context.DeadlineExceeded) {
					return false, "标准版安装超时"
				}
				return false, "标准版安装失败: " + sanitizeErr(err)
			}
			ring.append("[switch] install_standard: 已安装标准版 " + service)
			return true, ""
		case "map_config":
			note, err := s.switchOps.MapConfig(callCtx, service, env.InstallRoot, backupDir)
			if err != nil {
				return false, "配置映射失败: " + sanitizeErr(err)
			}
			ring.append("[switch] map_config: " + sanitizeReason(note))
			return true, ""
		case "verify":
			note, err := s.switchOps.VerifyStandard(callCtx, service)
			if err != nil {
				return false, "校验失败: " + sanitizeErr(err)
			}
			ring.append("[switch] verify: " + sanitizeReason(note))
			return true, ""
		case "register":
			out := env
			out.EnvType = service
			out.Source = EnvSourceStandard
			out.InstallRoot = env.InstallRoot
			out.ConfigRoot = env.ConfigRoot
			out.BinaryPath = env.BinaryPath
			if targetVersion != "" {
				out.Version = targetVersion
			}
			if err := s.envRegistry.RegisterExternalEnv(callCtx, out); err != nil {
				return false, "切换环境登记来源失败: " + sanitizeErr(err)
			}
			ring.append("[switch] register: 环境登记来源已切换为标准版")
			return true, ""
		}
		return false, "未知切换步骤: " + step
	}

	for _, st := range SwitchSteps {
		if failedStep != "" {
			results = append(results, stepResult(st.Step, st.Title, ResultSkipped, strPtr("前置步骤失败未执行")))
			continue
		}
		executed = append(executed, st.Step)
		if ctx.Err() != nil {
			failedStep, failReason = st.Step, "任务执行超时"
			record(st.Step, ResultFailed, failReason)
			continue
		}
		ok, reason := runStep(st.Step)
		if ok {
			record(st.Step, ResultSucceeded, "")
			continue
		}
		failedStep, failReason = st.Step, reason
		record(st.Step, ResultFailed, reason)
	}

	if failedStep == "" {
		return finishSpec{status: StatusSucceeded, results: results}
	}

	// 失败自动回滚（逆序）：失败在 backup 时无任何变更，无需回滚。
	autoRolledBack := false
	failedStage := failedStep
	if failedStep != "backup" {
		rollbackFailed, rbNotes := s.autoRollbackSwitch(ctx, service, env, executed)
		for _, n := range rbNotes {
			ring.append("[switch] auto_rollback: " + n)
		}
		if rollbackFailed {
			failedStage = "auto_rollback"
			autoRolledBack = false
			ring.append("[switch] 自动回滚失败，需人工介入")
		} else {
			autoRolledBack = true
			ring.append("[switch] 已自动回滚到宝塔版")
		}
	}
	return finishSpec{
		status:         StatusFailed,
		results:        results,
		failedStage:    failedStage,
		errorText:      taskErrorText(errcode.ErrMigSwitchFailed, failReason),
		errorCode:      taskErrorCode(errcode.ErrMigSwitchFailed),
		autoRolledBack: autoRolledBack,
	}
}

// autoRollbackSwitch 按逆序自动回滚已执行步骤（重启宝塔版服务、解除标准版登记、
// 清理未完成安装/配置）；返回是否存在回滚失败与可读记录。
func (s *Service) autoRollbackSwitch(ctx context.Context, service string, env ExternalEnv, executed []string) (failed bool, notes []string) {
	for i := len(executed) - 1; i >= 0; i-- {
		step := executed[i]
		stepFailed, note := func() (bool, string) {
			callCtx, cancel := context.WithTimeout(ctx, s.providerTimeout)
			defer cancel()
			switch step {
			case "register":
				// register 是失败步骤（最后一步）时未确认登记成功；保守尝试恢复外部登记来源。
				out := env
				out.EnvType = service
				out.Source = EnvSourceExternalBT
				if err := s.envRegistry.RegisterExternalEnv(callCtx, out); err != nil {
					return true, "恢复外部环境登记失败: " + sanitizeErr(err)
				}
				return false, "已恢复外部环境登记来源"
			case "verify", "map_config", "backup":
				// 无写入副作用（配置映射保留宝塔原配置备份；数据目录原地复用）。
				return false, ""
			case "install_standard":
				if err := s.pkg.UninstallStandardEnv(callCtx, service); err != nil {
					return true, "清理未完成的标准版安装失败: " + sanitizeErr(err)
				}
				return false, "已清理未完成的标准版安装"
			case "stop_bt":
				unit := env.ServiceUnit
				if unit == "" {
					unit = btUnitForService(service)
				}
				if unit == "" {
					return false, ""
				}
				if s.sysd == nil {
					return true, "systemd 通道未装配，无法重启宝塔版服务"
				}
				job, err := s.sysd.StartUnit(callCtx, unit)
				if err != nil || !job.Succeeded {
					reason := ""
					if err != nil {
						reason = sanitizeErr(err)
					} else {
						reason = defaultReason(job.Reason, "systemd 作业未成功")
					}
					return true, "重启宝塔版服务 " + unit + " 失败: " + reason
				}
				if err := s.sysd.EnableUnit(callCtx, unit); err != nil {
					return true, "恢复宝塔版服务自启失败: " + sanitizeErr(err)
				}
				return false, "已重启并恢复宝塔版服务 " + unit
			}
			return false, ""
		}()
		if stepFailed {
			failed = true
		}
		if note != "" {
			notes = append(notes, note)
		}
	}
	return failed, notes
}

func (s *Service) runSwitchRollbackWorker(ctx context.Context, task storemig.Task, pin taskPin, ring *outputRing) finishSpec {
	service := derefStr(task.TargetService)
	var targetItem TaskItem
	if len(task.Items) > 0 {
		targetItem = task.Items[0]
	}
	if service == "" && targetItem.Service != nil {
		service = *targetItem.Service
	}
	if service == "" {
		return finishSpec{
			status: StatusFailed, failedStage: "stop_standard",
			errorText: taskErrorText(errcode.ErrMigSwitchRollbackFailed, "任务缺少目标服务"), errorCode: taskErrorCode(errcode.ErrMigSwitchRollbackFailed),
		}
	}
	stdEnv, found, lerr := s.lookupEnvByService(ctx, service, EnvSourceStandard)
	if lerr != nil {
		ring.append("[switch-rollback] 读取标准版环境登记失败（使用任务快照继续）: " + sanitizeReason(lerr.Error()))
	}
	if !found {
		stdEnv = ExternalEnv{EnvType: service, Source: EnvSourceStandard}
	}
	installRoot := derefStr(targetItem.SourcePath)
	if installRoot == "" {
		installRoot = installRootOf(stdEnv)
	}
	btVersion := derefStr(targetItem.TargetVersion)

	results := make([]storemig.ItemResult, 0, len(switchRollbackSteps))
	failedStep := ""
	failReason := ""
	btUnit := btUnitForService(service)

	record := func(step, result, reason string) {
		var rp *string
		if reason != "" {
			rp = &reason
		}
		results = append(results, stepResult(step, switchRollbackStepByName(step).Title, result, rp))
	}
	runStep := func(step string) (bool, string) {
		callCtx, cancel := context.WithTimeout(ctx, s.providerTimeout)
		defer cancel()
		switch step {
		case "stop_standard":
			unit := standardUnit(service)
			if unit == "" {
				ring.append("[switch-rollback] stop_standard: 运行时型服务无 systemd 单元，跳过停止")
				return true, ""
			}
			if s.sysd == nil {
				return false, "systemd 通道未装配"
			}
			job, err := s.sysd.StopUnit(callCtx, unit)
			if err != nil {
				return false, "停止标准版服务失败: " + sanitizeErr(err)
			}
			if !job.Succeeded {
				return false, "停止标准版服务失败: " + defaultReason(job.Reason, "systemd 作业未成功")
			}
			if err := s.sysd.DisableUnit(callCtx, unit); err != nil {
				return false, "禁用标准版服务自启失败: " + sanitizeErr(err)
			}
			ring.append("[switch-rollback] stop_standard: 已停止标准版服务 " + unit)
			return true, ""
		case "restore_bt":
			if btUnit == "" {
				ring.append("[switch-rollback] restore_bt: 运行时型服务无 systemd 单元，跳过启动")
				return true, ""
			}
			if s.sysd == nil {
				return false, "systemd 通道未装配"
			}
			job, err := s.sysd.StartUnit(callCtx, btUnit)
			if err != nil {
				return false, "启动宝塔版服务失败: " + sanitizeErr(err)
			}
			if !job.Succeeded {
				return false, "启动宝塔版服务失败: " + defaultReason(job.Reason, "systemd 作业未成功")
			}
			if err := s.sysd.EnableUnit(callCtx, btUnit); err != nil {
				return false, "恢复宝塔版服务自启失败: " + sanitizeErr(err)
			}
			ring.append("[switch-rollback] restore_bt: 已启动并恢复宝塔版服务 " + btUnit)
			return true, ""
		case "handle_standard":
			if !pin.UninstallStandardPackage {
				ring.append("[switch-rollback] handle_standard: 已停用并解除标准版登记，保留包与配置")
				return true, ""
			}
			unCtx, unCancel := context.WithTimeout(ctx, s.switchInstallTimeout)
			defer unCancel()
			if err := s.pkg.UninstallStandardEnv(unCtx, service); err != nil {
				return false, "卸载标准版包失败: " + sanitizeErr(err)
			}
			ring.append("[switch-rollback] handle_standard: 已卸载标准版包（不删除业务数据）")
			return true, ""
		case "verify":
			note, err := s.switchOps.VerifyRollback(callCtx, service, btUnit)
			if err != nil {
				return false, "校验宝塔版服务失败: " + sanitizeErr(err)
			}
			ring.append("[switch-rollback] verify: " + sanitizeReason(note))
			return true, ""
		case "register_bt":
			out := stdEnv
			out.EnvType = service
			out.Source = EnvSourceExternalBT
			if out.InstallRoot == "" {
				out.InstallRoot = installRoot
			}
			if out.ConfigRoot == "" {
				out.ConfigRoot = out.InstallRoot
			}
			if out.BinaryPath == "" {
				out.BinaryPath = out.InstallRoot
			}
			if out.ServiceUnit == "" {
				out.ServiceUnit = btUnit
			}
			if btVersion != "" {
				out.Version = btVersion
			}
			if err := s.envRegistry.RegisterExternalEnv(callCtx, out); err != nil {
				return false, "恢复外部环境登记来源失败: " + sanitizeErr(err)
			}
			ring.append("[switch-rollback] register_bt: 环境登记来源已恢复为外部（宝塔装）")
			return true, ""
		}
		return false, "未知切换回滚步骤: " + step
	}

	for _, st := range switchRollbackSteps {
		if failedStep != "" {
			results = append(results, stepResult(st.Step, st.Title, ResultSkipped, strPtr("前置步骤失败未执行")))
			continue
		}
		if ctx.Err() != nil {
			failedStep, failReason = st.Step, "任务执行超时"
			record(st.Step, ResultFailed, failReason)
			continue
		}
		ok, reason := runStep(st.Step)
		if ok {
			record(st.Step, ResultSucceeded, "")
			continue
		}
		failedStep, failReason = st.Step, reason
		record(st.Step, ResultFailed, reason)
	}
	if failedStep == "" {
		return finishSpec{status: StatusSucceeded, results: results}
	}
	return finishSpec{
		status:      StatusFailed,
		results:     results,
		failedStage: failedStep,
		errorText:   taskErrorText(errcode.ErrMigSwitchRollbackFailed, failReason),
		errorCode:   taskErrorCode(errcode.ErrMigSwitchRollbackFailed),
	}
}
