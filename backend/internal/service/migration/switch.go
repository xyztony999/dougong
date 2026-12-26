package migration

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
)

// switch.go 实现标准版切换（S-94；api-migration.md §4.3）：
//   - switch/list：已接管外部宝塔装服务候选（经 env-mgmt 外部环境登记 + 支持矩阵）；
//   - switch/preview：实时预检计划与结论（不落库）；
//   - switch/apply / switch/rollback：创建 switch_standard / switch_standard_rollback
//     任务（复用 migration_task 聚合、全机互斥与审计框架）。

// switchEnvListErr 映射提供方未装配错误为可读中文 + 合适 MIG 码（MIG_010）；
// 其余错误保持原有包装语义。
func switchEnvListErr(err error) error {
	if errors.Is(err, ErrProviderUnwired) {
		return errcode.ErrMigSwitchUnsupported.WithData(map[string]string{
			"reason": "迁移提供方组件未装配，标准版切换暂不可用",
		})
	}
	return fmt.Errorf("migration: list external envs: %w", err)
}

// SwitchList 实现 GET /migration/switch/list。
func (s *Service) SwitchList(ctx context.Context) (*SwitchListData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	envs, err := s.envRegistry.ListExternalEnvs(ctx)
	if err != nil {
		return nil, switchEnvListErr(err)
	}
	items := make([]SwitchCandidate, 0)
	for _, env := range envs {
		if env.Source != EnvSourceExternalBT || env.EnvType == "" {
			continue
		}
		supported := isSupportedSwitchService(env.EnvType) && s.platform.SwitchPlatformSupported()
		var reason *string
		switch {
		case !isSupportedSwitchService(env.EnvType):
			reason = strPtr("该服务不在首批标准版切换支持范围")
		case !s.platform.SwitchPlatformSupported():
			reason = strPtr("当前发行版不在首批支持矩阵（仅 Debian/Ubuntu apt）")
		}
		var enginePtr *string
		if env.EnvType == EnvMySQL && env.Engine != "" {
			enginePtr = strPtr(env.Engine)
		}
		installRoot := installRootOf(env)
		items = append(items, SwitchCandidate{
			Service:           env.EnvType,
			DisplayName:       envTypeDisplayName(env.EnvType),
			Engine:            enginePtr,
			Version:           strPtrOrNil(env.Version),
			Running:           s.unitRunning(ctx, env.ServiceUnit),
			InstallRoot:       strPtrOrNil(installRoot),
			Supported:         supported,
			UnsupportedReason: reason,
		})
	}
	sortCandidates(items)
	return &SwitchListData{Items: items, GeneratedAt: s.nowUTC().Format(time.RFC3339)}, nil
}

func sortCandidates(items []SwitchCandidate) {
	rank := func(service string) int {
		for i, e := range AllEnvTypes {
			if e == service {
				return i
			}
		}
		return len(AllEnvTypes)
	}
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && rank(items[j].Service) < rank(items[j-1].Service); j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
}

// installRootOf 推导外部环境的安装根路径（优先 ExternalEnv.InstallRoot；否则由
// ConfigRoot / BinaryPath 推导）。
func installRootOf(env ExternalEnv) string {
	if env.InstallRoot != "" {
		return env.InstallRoot
	}
	if env.ConfigRoot != "" {
		base := baseName(env.ConfigRoot)
		if base == "conf" || base == "etc" {
			return parentDir(env.ConfigRoot)
		}
		return env.ConfigRoot
	}
	if env.BinaryPath != "" {
		dir := parentDir(env.BinaryPath)
		base := baseName(dir)
		if base == "sbin" || base == "bin" || base == "src" {
			return parentDir(dir)
		}
		return dir
	}
	return ""
}

func baseName(p string) string {
	p = strings.TrimRight(p, "/\\")
	if i := strings.LastIndexAny(p, "/\\"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func parentDir(p string) string {
	p = strings.TrimRight(p, "/\\")
	if i := strings.LastIndexAny(p, "/\\"); i > 0 {
		return p[:i]
	}
	return ""
}

// SwitchPreview 实现 GET /migration/switch/preview。
func (s *Service) SwitchPreview(ctx context.Context, service string) (*SwitchPreviewData, error) {
	service = strings.TrimSpace(service)
	if service == "" || !containsStr(AllEnvTypes, service) {
		return nil, invalidParam("service 取值非法", "service")
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	envs, err := s.envRegistry.ListExternalEnvs(ctx)
	if err != nil {
		return nil, switchEnvListErr(err)
	}
	env, found := findExternalEnv(envs, service)
	if !found {
		return nil, errcode.ErrMigSwitchUnsupported.WithData(map[string]string{
			"reason": "目标服务不是已接管的宝塔装外部环境",
		})
	}
	return s.evaluateSwitch(ctx, env)
}

func findExternalEnv(envs []ExternalEnv, service string) (ExternalEnv, bool) {
	for _, e := range envs {
		if e.EnvType == service && e.Source == EnvSourceExternalBT {
			return e, true
		}
	}
	return ExternalEnv{}, false
}

func findStandardEnv(envs []ExternalEnv, service string) (ExternalEnv, bool) {
	for _, e := range envs {
		if e.EnvType == service && e.Source == EnvSourceStandard {
			return e, true
		}
	}
	return ExternalEnv{}, false
}

// evaluateSwitch 实时预检（不落库）：支持矩阵 / 版本差异 / 标准版冲突 / 包管理器
// 候选版本；结论 switchable / manual / unsupported；仅 switchable 时 plan 非空。
func (s *Service) evaluateSwitch(ctx context.Context, env ExternalEnv) (*SwitchPreviewData, error) {
	reasons := make([]string, 0)
	supportedPlatform := s.platform.SwitchPlatformSupported()
	conclusion := ConclusionSwitchable
	now := s.nowUTC().Format(time.RFC3339)
	currentPtr := strPtrOrNil(env.Version)
	var targetPtr *string

	switch {
	case !supportedPlatform:
		conclusion = ConclusionUnsupported
		reasons = append(reasons, "当前发行版不在首批支持矩阵（仅 Debian/Ubuntu apt）")
	case !isSupportedSwitchService(env.EnvType):
		conclusion = ConclusionUnsupported
		reasons = append(reasons, "服务类型不在首批标准版切换支持范围")
	}
	if conclusion == ConclusionSwitchable {
		ver, verr := s.pkg.CandidateVersion(ctx, env.EnvType)
		if verr != nil {
			conclusion = ConclusionManual
			reasons = append(reasons, "无法获取标准版候选版本："+sanitizeReason(verr.Error()))
		} else if strings.TrimSpace(ver) == "" {
			conclusion = ConclusionManual
			reasons = append(reasons, "未查询到可用的标准版候选版本")
		} else {
			targetPtr = strPtr(strings.TrimSpace(ver))
		}
	}
	if conclusion == ConclusionSwitchable {
		facts, factsOK := s.loadFacts(ctx)
		if !factsOK {
			conclusion = ConclusionManual
			reasons = append(reasons, "无法读取面板既有登记实况，需人工确认冲突处理")
		} else if f, ok := facts.Envs[env.EnvType]; ok && f.Standard {
			conclusion = ConclusionManual
			reasons = append(reasons, "系统已存在标准版环境，需人工确认冲突处理")
		}
	}
	if conclusion == ConclusionSwitchable && currentPtr != nil && targetPtr != nil {
		curMajor := majorVersion(*currentPtr)
		tgtMajor := majorVersion(*targetPtr)
		if curMajor > 0 && tgtMajor > 0 && curMajor > tgtMajor {
			conclusion = ConclusionManual
			reasons = append(reasons, "标准版候选版本低于当前版本，存在数据格式不兼容风险，需人工处理")
		}
	}
	out := &SwitchPreviewData{
		Service:           env.EnvType,
		Conclusion:        conclusion,
		Reasons:           reasons,
		CurrentVersion:    currentPtr,
		TargetVersion:     targetPtr,
		SupportedPlatform: supportedPlatform,
		Plan:              nil,
		GeneratedAt:       now,
	}
	if conclusion == ConclusionSwitchable {
		steps := make([]SwitchStep, len(SwitchSteps))
		copy(steps, SwitchSteps)
		out.Plan = &SwitchPlan{
			Steps:          steps,
			BackupRequired: true,
			DowntimeHint:   "预计中断 30~120 秒（以实际安装耗时为定）",
			RollbackPlan:   "任一步失败自动回滚到宝塔版；成功后可在任务详情发起人工回滚",
		}
	}
	return out, nil
}

// majorVersion 提取版本号主版本（"8.0" → 8；无法解析返回 0）。
func majorVersion(v string) int {
	v = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(v), "v"))
	end := 0
	for end < len(v) && v[end] >= '0' && v[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0
	}
	n, err := strconv.Atoi(v[:end])
	if err != nil {
		return 0
	}
	return n
}

// SwitchApply 实现 POST /migration/switch/apply。
func (s *Service) SwitchApply(ctx context.Context, actor Actor, service string) (*TaskCreated, error) {
	service = strings.TrimSpace(service)
	if service == "" || !containsStr(AllEnvTypes, service) {
		return nil, invalidParam("service 取值非法", "service")
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if err := s.rejectIfInFlight(ctx); err != nil {
		return nil, err
	}
	envs, err := s.envRegistry.ListExternalEnvs(ctx)
	if err != nil {
		return nil, switchEnvListErr(err)
	}
	env, found := findExternalEnv(envs, service)
	if !found {
		return nil, errcode.ErrMigSwitchUnsupported.WithData(map[string]string{
			"reason": "目标服务不是已接管的宝塔装外部环境",
		})
	}
	preview, err := s.evaluateSwitch(ctx, env)
	if err != nil {
		return nil, err
	}
	switch preview.Conclusion {
	case ConclusionUnsupported:
		return nil, errcode.ErrMigSwitchUnsupported.WithData(map[string]string{
			"reason": strings.Join(preview.Reasons, "；"),
		})
	case ConclusionManual:
		return nil, errcode.ErrMigSwitchNotExecutable.WithData(map[string]any{
			"reason": strings.Join(preview.Reasons, "；"), "conclusion": ConclusionManual,
		})
	}
	installRoot := installRootOf(env)
	kind := "env_service"
	svc := service
	detail := "steps=backup,stop_bt,install_standard,map_config,verify,register; dataDirMode=reuse"
	items := []TaskItem{{
		ItemID:        nil,
		Category:      nil,
		Kind:          &kind,
		Name:          service,
		SourcePath:    strPtrOrNil(installRoot),
		Service:       &svc,
		FromVersion:   preview.CurrentVersion,
		TargetVersion: preview.TargetVersion,
		Detail:        &detail,
	}}
	fromVersion := ""
	if preview.CurrentVersion != nil {
		fromVersion = *preview.CurrentVersion
	}
	targetVersion := ""
	if preview.TargetVersion != nil {
		targetVersion = *preview.TargetVersion
	}
	target := service
	id, err := s.createTask(ctx, actor, taskCreateSpec{
		Action:        ActionSwitchStandard,
		TargetService: &target,
		Items:         items,
		AuditAction:   audit.ActionMigrationSwitchStarted,
		AuditDetail: func(taskID int64) map[string]any {
			return map[string]any{
				"taskId": taskID, "action": ActionSwitchStandard,
				"service": service, "fromVersion": fromVersion, "targetVersion": targetVersion,
			}
		},
	})
	if err != nil {
		return nil, err
	}
	return &TaskCreated{TaskID: id, Status: StatusPending}, nil
}

// SwitchRollback 实现 POST /migration/switch/rollback。
func (s *Service) SwitchRollback(ctx context.Context, actor Actor, service string, uninstallStandardPackage bool) (*FollowUpCreated, error) {
	service = strings.TrimSpace(service)
	if service == "" || !containsStr(AllEnvTypes, service) {
		return nil, invalidParam("service 取值非法", "service")
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if err := s.rejectIfInFlight(ctx); err != nil {
		return nil, err
	}
	envs, err := s.envRegistry.ListExternalEnvs(ctx)
	if err != nil {
		return nil, switchEnvListErr(err)
	}
	stdEnv, isStandard := findStandardEnv(envs, service)
	if !isStandard {
		return nil, errcode.ErrMigServiceNotStandard.WithData(map[string]string{"service": service})
	}
	switchTask, err := s.store.Task().LatestSucceededSwitch(ctx, service)
	if err != nil {
		return nil, fmt.Errorf("migration: latest succeeded switch: %w", err)
	}
	if switchTask == nil {
		return nil, errcode.ErrMigTaskStateConflict.WithData(map[string]string{
			"reason": "该服务没有可回滚的标准版切换记录",
		})
	}
	if !switchReversible(*switchTask) {
		return nil, errcode.ErrMigSwitchRollbackUnsupported.WithData(map[string]string{
			"reason": "切换后存在不可自动回滚的数据格式或目录变更，请人工恢复",
		})
	}
	// 目标服务快照：FromVersion=标准版版本（当前），TargetVersion=宝塔版版本（原）。
	kind := "env_service"
	svc := service
	var fromVer, targetVer *string
	var sourcePath *string
	if len(switchTask.Items) > 0 {
		base := switchTask.Items[0]
		fromVer = copyStrPtr(base.TargetVersion)
		targetVer = copyStrPtr(base.FromVersion)
		sourcePath = copyStrPtr(base.SourcePath)
	}
	if sourcePath == nil {
		if root := installRootOf(stdEnv); root != "" {
			sourcePath = strPtr(root)
		}
	}
	detail := fmt.Sprintf("steps=stop_standard,restore_bt,handle_standard,verify,register_bt; uninstallStandardPackage=%t", uninstallStandardPackage)
	items := []TaskItem{{
		ItemID:        nil,
		Category:      nil,
		Kind:          &kind,
		Name:          service,
		SourcePath:    sourcePath,
		Service:       &svc,
		FromVersion:   fromVer,
		TargetVersion: targetVer,
		Detail:        &detail,
	}}
	srcID := switchTask.ID
	target := service
	newID, err := s.createTask(ctx, actor, taskCreateSpec{
		Action:        ActionSwitchStandardRollback,
		TargetService: &target,
		RelatedTaskID: &srcID,
		Items:         items,
		AuditAction:   audit.ActionMigrationSwitchRollbackStarted,
		AuditDetail: func(taskID int64) map[string]any {
			return map[string]any{
				"taskId": taskID, "action": ActionSwitchStandardRollback,
				"service": service, "sourceTaskId": switchTask.ID,
			}
		},
		Pin: &taskPin{UninstallStandardPackage: uninstallStandardPackage},
	})
	if err != nil {
		return nil, err
	}
	return &FollowUpCreated{TaskID: newID, SourceTaskID: switchTask.ID, Status: StatusPending}, nil
}

// sanitizeReason 精简错误原因（截断过长文本，供用户可见/任务错误文本使用）。
func sanitizeReason(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " "))
	if len(s) > 200 {
		r := []rune(s)
		if len(r) > 120 {
			s = string(r[:120]) + "..."
		}
	}
	return s
}
