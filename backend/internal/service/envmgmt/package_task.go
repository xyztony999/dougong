package envmgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// 包任务台账与执行链（api-env-mgmt.md D-28~D-32）：创建+发起审计同事务（I-15）
// → 双层互斥（I-13 包级 / I-14 与环境级任务双向）→ worker goroutine 有限时
// 执行（distro install/upgrade 先 RefreshIndex；pip/npm/bun/pnpm 直执行；批量
// 卸载逐包串行）→ 终态+终态审计同事务。包任务链不含仓库代配/引导/PM2 随装。

// ---- DTO（api §4.3.4）----

// PackageTaskItem 包任务清单项（无 bootstrapStatus——包任务无引导步骤）。
type PackageTaskItem struct {
	ID           int64    `json:"id"`
	EnvType      string   `json:"envType"`
	Manager      string   `json:"manager"`
	Action       string   `json:"action"`
	PackageNames []string `json:"packageNames"`
	// Version 目标版本（指定版本安装/切换；未指定为 null）。
	Version     *string `json:"version"`
	Status      string  `json:"status"`
	RequestedBy string  `json:"requestedBy"`
	CreatedAt   string  `json:"createdAt"`
	StartedAt   *string `json:"startedAt"`
	FinishedAt  *string `json:"finishedAt"`
	Error       *string `json:"error"`
}

// PackageTaskListData GET /env/package-task/list 响应。
type PackageTaskListData struct {
	Items []PackageTaskItem `json:"items"`
	Total int               `json:"total"`
}

// PackageTaskDetailData GET /env/package-task/detail 响应（+输出尾部）。
type PackageTaskDetailData struct {
	PackageTaskItem
	OutputTail string `json:"outputTail"`
}

// PackageInstall POST /env/package/install（D-28/D-29/D-31/D-32）：安装单包，
// 可指定版本；bun/pnpm 代装同走本接口（manager=npm、包名 bun|pnpm，零新接口）。
// action 按实况判定：未装=install；已装且带 version=upgrade（切换到指定版本，
// 可新可旧——沿 D-23 不扩枚举）。
func (s *Service) PackageInstall(ctx context.Context, actor *authsvc.Identity,
	envType, manager, packageName, version string, phpVersion ...string) (*TaskCreatedData, error) {
	if CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	pv, pvErr := s.validatePackagePHPVersionFor(ctx, envType, manager, firstOpt(phpVersion))
	if pvErr != nil {
		return nil, pvErr
	}
	pc, ec := s.resolvePackageContext(ctx, envType, manager, pv)
	if ec != nil {
		return nil, ec
	}
	if !validatePackageName(pc.manager, packageName) {
		return nil, errcodeInvalidPackageName("")
	}
	if pv != "" && pc.manager != storeenv.ManagerPecl && !checkVersionedPackageName(pv, packageName) {
		return nil, errcodeVersionedPackageNameMismatch(pv)
	}
	if version != "" && !envpack.ValidPkgVersion(version) {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"version", "版本号不合法", "Invalid version"))
	}
	action := storeenv.ActionInstall
	if version != "" {
		if _, installed := s.installedPackageVersion(ctx, pc, packageName); installed {
			action = storeenv.ActionUpgrade
		}
	}
	taskID, err := s.createPackageTask(ctx, actor, pc, action, []string{packageName}, version)
	if err != nil {
		return nil, err
	}
	s.rememberPkgPin(taskID, pc)
	s.dispatchPackageWorker(taskID)
	return &TaskCreatedData{TaskID: taskID, Action: action}, nil
}

// PackageInstallBatch POST /env/package/install 批量形态（v1.12 D-38）：
// packageNames 1~PACKAGE_BATCH_MAX、batch 禁带 version（AUTH_012 field=version）、
// 单任务逐包串行、action 统一记 install。
func (s *Service) PackageInstallBatch(ctx context.Context, actor *authsvc.Identity,
	envType, manager string, packageNames []string, phpVersion ...string) (*TaskCreatedData, error) {
	return s.packageBatch(ctx, actor, envType, manager, packageNames, false, phpVersion...)
}

// PackageUpgradeBatch POST /env/package/upgrade 批量形态（v1.12 D-38）：
// 前置全部已装（任一未装整体拒绝 ENV_012 data.packageName）；action 统一 upgrade。
func (s *Service) PackageUpgradeBatch(ctx context.Context, actor *authsvc.Identity,
	envType, manager string, packageNames []string, phpVersion ...string) (*TaskCreatedData, error) {
	return s.packageBatch(ctx, actor, envType, manager, packageNames, true, phpVersion...)
}

// packageBatch 批量安装/升级共用编排（D-38）：校验 → 逐一已装前置（升级）→
// 单任务创建（package_names 数组、version 空串）+ 发起审计同事务 → worker。
func (s *Service) packageBatch(ctx context.Context, actor *authsvc.Identity,
	envType, manager string, packageNames []string, upgrade bool, phpVersion ...string) (*TaskCreatedData, error) {
	if CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	pv, pvErr := s.validatePackagePHPVersionFor(ctx, envType, manager, firstOpt(phpVersion))
	if pvErr != nil {
		return nil, pvErr
	}
	if len(packageNames) == 0 || len(packageNames) > PkgBatchMax {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"packageNames",
			"批量操作的包数量须在 1~"+strconv.Itoa(PkgBatchMax)+" 之间",
			"Number of packages must be between 1 and "+strconv.Itoa(PkgBatchMax)))
	}
	pc, ec := s.resolvePackageContext(ctx, envType, manager, pv)
	if ec != nil {
		return nil, ec
	}
	seen := map[string]bool{}
	names := make([]string, 0, len(packageNames))
	for _, name := range packageNames {
		if !validatePackageName(pc.manager, name) {
			return nil, errcodeInvalidPackageName(name)
		}
		if pv != "" && pc.manager != storeenv.ManagerPecl && !checkVersionedPackageName(pv, name) {
			return nil, errcodeVersionedPackageNameMismatch(pv)
		}
		if pc.manager == storeenv.ManagerDistro && upgrade && isPhpBasePackage(name) {
			return nil, errcode.ErrValidation.WithFields(errcode.Field(
				"packageName", "这是 PHP 运行时基础包，如需移除 PHP 请使用环境卸载",
				"This is a base PHP runtime package; to remove PHP, use environment uninstall"))
		}
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	if upgrade {
		for _, name := range names {
			if _, installed := s.installedPackageVersion(ctx, pc, name); !installed {
				return nil, errcodePackageNotInstalled(name)
			}
		}
	}
	action := storeenv.ActionInstall
	if upgrade {
		action = storeenv.ActionUpgrade
	}
	taskID, err := s.createPackageTask(ctx, actor, pc, action, names, "")
	if err != nil {
		return nil, err
	}
	s.rememberPkgPin(taskID, pc)
	s.dispatchPackageWorker(taskID)
	return &TaskCreatedData{TaskID: taskID, Action: action}, nil
}

// PackageUpgrade POST /env/package/upgrade：升级单包到通道最新版（恒到最新——
// 指定版本走 install 的 version）。已装前置 ENV_012（以包数据库/元数据状态为准，
// 不以显示过滤后的清单为准）。
func (s *Service) PackageUpgrade(ctx context.Context, actor *authsvc.Identity,
	envType, manager, packageName string, phpVersion ...string) (*TaskCreatedData, error) {
	if CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	pv, pvErr := s.validatePackagePHPVersionFor(ctx, envType, manager, firstOpt(phpVersion))
	if pvErr != nil {
		return nil, pvErr
	}
	pc, ec := s.resolvePackageContext(ctx, envType, manager, pv)
	if ec != nil {
		return nil, ec
	}
	if !validatePackageName(pc.manager, packageName) {
		return nil, errcodeInvalidPackageName("")
	}
	if pv != "" && pc.manager != storeenv.ManagerPecl && !checkVersionedPackageName(pv, packageName) {
		return nil, errcodeVersionedPackageNameMismatch(pv)
	}
	if _, installed := s.installedPackageVersion(ctx, pc, packageName); !installed {
		return nil, errcodePackageNotInstalled(packageName)
	}
	taskID, err := s.createPackageTask(ctx, actor, pc, storeenv.ActionUpgrade, []string{packageName}, "")
	if err != nil {
		return nil, err
	}
	s.rememberPkgPin(taskID, pc)
	s.dispatchPackageWorker(taskID)
	return &TaskCreatedData{TaskID: taskID, Action: storeenv.ActionUpgrade}, nil
}

// PackageUninstall POST /env/package/uninstall：卸载单包或多选批量（接口形态
// 统一为数组）。逐个包名白名单；distro 通道基础包名拒绝；逐个已装前置——任一
// 未装整体拒绝（指明首个未装包，避免部分执行歧义）。强确认与面板依赖包加重
// 警示归前端（D-30），服务端知情决策不硬阻断。
func (s *Service) PackageUninstall(ctx context.Context, actor *authsvc.Identity,
	envType, manager string, packageNames []string, phpVersion ...string) (*TaskCreatedData, error) {
	if CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	pv, pvErr := s.validatePackagePHPVersionFor(ctx, envType, manager, firstOpt(phpVersion))
	if pvErr != nil {
		return nil, pvErr
	}
	pc, ec := s.resolvePackageContext(ctx, envType, manager, pv)
	if ec != nil {
		return nil, ec
	}
	if len(packageNames) == 0 || len(packageNames) > PkgBatchUninstallMax {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"packageNames",
			fmt.Sprintf("卸载的包数量须在 1~%d 之间", PkgBatchUninstallMax),
			fmt.Sprintf("Number of packages to uninstall must be between 1 and %d", PkgBatchUninstallMax)))
	}
	for _, name := range packageNames {
		if !validatePackageName(pc.manager, name) {
			return nil, errcodeInvalidPackageName(name)
		}
		if pv != "" && pc.manager != storeenv.ManagerPecl && !checkVersionedPackageName(pv, name) {
			return nil, errcodeVersionedPackageNameMismatch(pv)
		}
		if pc.manager == storeenv.ManagerDistro && isPhpBasePackage(name) {
			return nil, errcode.ErrValidation.WithFields(errcode.Field(
				"packageName", "这是 PHP 运行时基础包，如需移除 PHP 请使用环境卸载",
				"This is a base PHP runtime package; to remove PHP, use environment uninstall"))
		}
	}
	for _, name := range packageNames {
		if _, installed := s.installedPackageVersion(ctx, pc, name); !installed {
			return nil, errcodePackageNotInstalled(name)
		}
	}
	taskID, err := s.createPackageTask(ctx, actor, pc, storeenv.ActionUninstall, packageNames, "")
	if err != nil {
		return nil, err
	}
	s.rememberPkgPin(taskID, pc)
	s.dispatchPackageWorker(taskID)
	return &TaskCreatedData{TaskID: taskID, Action: storeenv.ActionUninstall}, nil
}

func errcodeVersionedPackageNameMismatch(phpVersion string) *errcode.Error {
	return errcode.ErrValidation.WithFields(errcode.Field(
		"packageName",
		"带 phpVersion 时包名须带同一版本段（php"+phpVersion+"-<名>）",
		"Package name must carry the same version segment when phpVersion is specified (php"+phpVersion+"-<name>)"))
}

func errcodeInvalidPackageName(name string) *errcode.Error {
	zh, en := "包名不合法", "Invalid package name"
	if name != "" {
		zh, en = "包名不合法："+name, "Invalid package name: "+name
	}
	return errcode.ErrValidation.WithFields(errcode.Field("packageName", zh, en))
}

func errcodePackageNotInstalled(name string) *errcode.Error {
	return errcode.ErrEnvPackageNotInstalled.WithData(map[string]any{"packageName": name})
}

func errcodePackageManagerUnavailable(envType, manager, reason string) *errcode.Error {
	return errcode.ErrEnvPackageManagerUnavailable.WithData(map[string]any{
		"envType": envType, "manager": manager, "reason": reason})
}

// createPackageTask 双层互斥判定与任务创建+发起审计同事务（I-13/I-14/I-15；
// SQLite 单连接写串行保证原子——跨两表的互斥 SELECT 与 INSERT 事务内完成）。
func (s *Service) createPackageTask(ctx context.Context, actor *authsvc.Identity, pc *packageContext,
	action string, names []string, version string) (int64, error) {
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("envmgmt: create package task tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if inflight, err := tx.PackageTask().InFlight(ctx, pc.entry.Type, pc.manager); err != nil {
		return 0, fmt.Errorf("envmgmt: package in-flight check: %w", err)
	} else if inflight != nil {
		return 0, errcode.ErrEnvPackageTaskInFlight.WithData(map[string]any{"taskId": inflight.ID})
	}
	if inflight, err := tx.Task().InFlight(ctx, pc.entry.Type); err != nil {
		return 0, fmt.Errorf("envmgmt: env in-flight check: %w", err)
	} else if inflight != nil {
		return 0, errcodeTaskInFlightScoped(inflight.ID, "env")
	}
	id, err := tx.PackageTask().Create(ctx, storeenv.PackageTask{
		EnvType: pc.entry.Type, Manager: pc.manager, Action: action,
		PackageNames: names, Version: version, RequestedBy: actorName(actor),
	})
	if err != nil {
		return 0, fmt.Errorf("envmgmt: package task create: %w", err)
	}
	detail := map[string]any{"envType": pc.entry.Type, "manager": pc.manager, "packageNames": names}
	if version != "" {
		detail["version"] = version
	}
	if err := tx.Audit().Append(ctx, auditEntry(actor, packageAuditActionFor(action),
		ObjectTypeEnvPackageTask, fmtAppendID(id), detail), s.clock()); err != nil {
		return 0, fmt.Errorf("envmgmt: package task create audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("envmgmt: package task create commit: %w", err)
	}
	return id, nil
}

func packageAuditActionFor(action string) string {
	switch action {
	case storeenv.ActionUpgrade:
		return AuditActionEnvPackageUpgradeStarted
	case storeenv.ActionUninstall:
		return AuditActionEnvPackageUninstallStarted
	}
	return AuditActionEnvPackageInstallStarted
}

// PackageTaskList 包任务台账（筛选+分页，created_at 倒序）。
func (s *Service) PackageTaskList(ctx context.Context, envType, manager, status string,
	page, pageSize int) (*PackageTaskListData, error) {
	if envType != "" && CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	if manager != "" && packageNamePatterns[manager] == nil {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"manager", "包管理器筛选值非法（package_manager 取值域）",
			"Invalid package manager filter (not a package_manager value)"))
	}
	known := map[string]bool{storeenv.TaskPending: true, storeenv.TaskRunning: true,
		storeenv.TaskSucceeded: true, storeenv.TaskFailed: true}
	if status != "" && !known[status] {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"status", "status 筛选值非法（env_task_status 取值域）",
			"Invalid status filter (not an env_task_status value)"))
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = TaskListPageSize
	}
	rows, total, err := s.store.PackageTask().List(ctx, envType, manager, status, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, fmt.Errorf("envmgmt: package task list: %w", err)
	}
	items := make([]PackageTaskItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, packageTaskItemOf(r))
	}
	return &PackageTaskListData{Items: items, Total: total}, nil
}

// PackageTaskDetail 单包任务详情（输出尾部排障；任务不存在复用 ENV_005）。
func (s *Service) PackageTaskDetail(ctx context.Context, taskID int64) (*PackageTaskDetailData, error) {
	r, err := s.store.PackageTask().GetByID(ctx, taskID)
	if err != nil {
		return nil, errcode.ErrEnvTaskNotFound
	}
	return &PackageTaskDetailData{PackageTaskItem: packageTaskItemOf(r), OutputTail: r.OutputTail}, nil
}

func packageTaskItemOf(r storeenv.PackageTask) PackageTaskItem {
	item := PackageTaskItem{
		ID: r.ID, EnvType: r.EnvType, Manager: r.Manager, Action: r.Action,
		PackageNames: r.PackageNames, Status: r.Status,
		RequestedBy: r.RequestedBy, CreatedAt: formatTS(r.CreatedAt),
		StartedAt: timePtrStr(r.StartedAt), FinishedAt: timePtrStr(r.FinishedAt),
		Error: r.Error,
	}
	if r.Version != "" {
		v := r.Version
		item.Version = &v
	}
	return item
}

// ---- worker（PackageTaskWorker，D-28）----

// dispatchPackageWorker 创建即触发（D-04 同构：ctx 独立于请求；goroutine 生命
// 周期=命令链结束，批量卸载上界 包数×OpTimeout——无长驻无泄漏）。
func (s *Service) dispatchPackageWorker(taskID int64) {
	go s.runPackageTask(taskID)
}

// pkgTaskPin 包任务在途附加参数（v1.12：pecl 通道按 PHP 版本寻址；任务表无
// php_version 列，随创建期内存钉住——面板重启后在途任务统一终态化 failed 不续跑）。
type pkgTaskPin struct {
	PHPVersion string
}

func (s *Service) rememberPkgPin(taskID int64, pc *packageContext) {
	if pc.manager == storeenv.ManagerPecl {
		s.pkgPins.Store(taskID, pkgTaskPin{PHPVersion: pc.phpVersion})
	}
}

func (s *Service) pkgPinOf(taskID int64) pkgTaskPin {
	if v, ok := s.pkgPins.Load(taskID); ok {
		if p, ok := v.(pkgTaskPin); ok {
			return p
		}
	}
	return pkgTaskPin{}
}

// resolvePeclTaskVersion pecl 任务执行期 PHP 版本：优先创建期 pin，缺失（如
// 旧数据/测试直插）回落当前已装最高版本。
func (s *Service) resolvePeclTaskVersion(ctx context.Context, pin pkgTaskPin) string {
	if pin.PHPVersion != "" {
		return pin.PHPVersion
	}
	if facts, _, ok := s.installedPHPFacts(ctx); ok && len(facts) > 0 {
		return phpHighestVersion(facts)
	}
	return ""
}

// runPackageTask 单包任务执行链：pending→running → 命令链 → 终态落库+终态审计。
func (s *Service) runPackageTask(taskID int64) {
	ctx := context.Background()
	pin := s.pkgPinOf(taskID)
	defer s.pkgPins.Delete(taskID)
	task, err := s.store.PackageTask().GetByID(ctx, taskID)
	if err != nil || task.Status != storeenv.TaskPending {
		return // 任务不存在/已被恢复流程终态化——不执行
	}
	if err := s.store.PackageTask().MarkRunning(ctx, taskID); err != nil {
		slog.Error("envmgmt: mark package task running", "task", taskID, "err", err)
		return
	}
	ring := newOutputRing()
	finish := func(status string, taskErr *string) {
		_ = s.store.PackageTask().AppendOutput(ctx, taskID, tailLines(ring.String(), TaskOutputTailLines))
		if err := s.finishPackageTask(ctx, taskID, status, taskErr, task); err != nil {
			slog.Error("envmgmt: finish package task", "task", taskID, "err", err)
		}
	}
	var execErr error
	if task.Action == storeenv.ActionUninstall {
		execErr = s.uninstallPackages(ctx, task, ring, pin)
	} else {
		execErr = s.installPackages(ctx, task, ring, pin)
	}
	if execErr != nil {
		e := execErr.Error()
		finish(storeenv.TaskFailed, &e)
		return
	}
	finish(storeenv.TaskSucceeded, nil)
}

// distroFamily distro 通道任务解析发行版族（通道不可用如实失败，ENV_001 语义）。
func (s *Service) distroFamily(ctx context.Context, ring *outputRing) (string, error) {
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return "", errors.New(i18n.T(ctx,
			"包管理器不可用（未检出 apt/dnf/yum）", "Package manager is unavailable (apt/dnf/yum not detected)"))
	}
	ring.append(fmt.Sprintf("[channel] %s", ch.Family))
	return ch.Family, nil
}

// installPackages 安装/升级/切换版本执行链（v1.12：批量逐包串行，输出环逐包
// [pkg <名>] 注记，任一失败任务 failed 并写明失败包名、已成功不回滚；pecl
// 通道先补装构建前置依赖再执行 PeclInstall / PeclUpgrade）。
func (s *Service) installPackages(ctx context.Context, task storeenv.PackageTask, ring *outputRing, pin pkgTaskPin) error {
	multi := len(task.PackageNames) > 1
	brk := false
	if task.Manager == storeenv.ManagerPip {
		// PEP 668（D-29）：受保护系统自动附加 --break-system-packages 并如实注记。
		if brk = s.pack.ExternallyManagedPython(ctx); brk {
			ring.append("[note] 该系统的 Python 受发行版保护，面板以系统级方式安装")
		}
	}
	if task.Version != "" {
		ring.append("[version] " + task.Version)
	} else if task.Action == storeenv.ActionUpgrade && task.Manager != storeenv.ManagerDistro &&
		task.Manager != storeenv.ManagerPecl {
		ring.append("[upgrade]")
	}
	var family string
	peclVer := ""
	if task.Manager == storeenv.ManagerDistro {
		f, err := s.distroFamily(ctx, ring)
		if err != nil {
			return err
		}
		family = f
		out, err := s.pack.RefreshIndex(ctx, family)
		ring.append(out)
		if err != nil {
			return fmt.Errorf(i18n.T(ctx,
				"刷新包索引失败: %v", "Failed to refresh package index: %v"), err)
		}
	}
	if task.Manager == storeenv.ManagerPecl {
		peclVer = s.resolvePeclTaskVersion(ctx, pin)
		if peclVer == "" {
			return errors.New(i18n.T(ctx,
				"未找到已安装的 PHP 版本，无法执行 PECL 操作",
				"No installed PHP version found; cannot perform the PECL operation"))
		}
		ch := s.pack.DetectChannel()
		if !ch.Available {
			return errors.New(i18n.T(ctx,
				"包管理器不可用（未检出 apt/dnf/yum）", "Package manager is unavailable (apt/dnf/yum not detected)"))
		}
		out, err := s.pack.EnsurePeclPrereqs(ctx, ch.Family, peclVer)
		if out != "" {
			ring.append("[pecl] " + out)
		}
		if err != nil {
			return fmt.Errorf(i18n.T(ctx,
				"PECL 前置构建依赖安装失败: %v", "Failed to install PECL build prerequisites: %v"), err)
		}
	}
	for i, pkg := range task.PackageNames {
		if multi {
			ring.append(fmt.Sprintf("[pkg %s]", pkg))
		}
		if err := s.installOne(ctx, task, pkg, family, brk, peclVer, ring); err != nil {
			if multi {
				zh := fmt.Sprintf("安装 %s 失败: %v", pkg, err)
				en := fmt.Sprintf("Failed to install %s: %v", pkg, err)
				if rest := len(task.PackageNames) - i - 1; rest > 0 {
					zh += fmt.Sprintf("（其余 %d 个包未处理）", rest)
					en += fmt.Sprintf(" (%d remaining packages were not processed)", rest)
				}
				return errors.New(i18n.T(ctx, zh, en))
			}
			return err
		}
	}
	return nil
}

// installOne 单包执行（批量循环体）。
func (s *Service) installOne(ctx context.Context, task storeenv.PackageTask, pkg, family string,
	brk bool, peclVer string, ring *outputRing) error {
	var out string
	var err error
	switch task.Manager {
	case storeenv.ManagerDistro:
		switch {
		case task.Version != "":
			out, err = s.pack.InstallAtVersion(ctx, family, pkg, task.Version)
		case task.Action == storeenv.ActionUpgrade:
			out, err = s.pack.InstallOnlyUpgrade(ctx, family, pkg)
		default:
			out, err = s.pack.Install(ctx, family, pkg)
		}
	case storeenv.ManagerPip:
		switch {
		case task.Version != "":
			out, err = s.pack.PipInstallVersion(ctx, pkg, task.Version, brk)
		case task.Action == storeenv.ActionUpgrade:
			out, err = s.pack.PipInstall(ctx, pkg, true, brk)
		default:
			out, err = s.pack.PipInstall(ctx, pkg, false, brk)
		}
	case storeenv.ManagerNpm:
		if task.Version != "" {
			out, err = s.pack.NpmInstallGlobalVersion(ctx, pkg, task.Version)
		} else {
			out, err = s.pack.NpmInstallGlobal(ctx, pkg)
		}
	case storeenv.ManagerBun:
		if task.Version != "" {
			out, err = s.pack.BunInstallGlobalVersion(ctx, pkg, task.Version)
		} else {
			out, err = s.pack.BunInstallGlobal(ctx, pkg)
		}
	case storeenv.ManagerPnpm:
		if task.Version != "" {
			out, err = s.pack.PnpmInstallGlobalVersion(ctx, pkg, task.Version)
		} else {
			out, err = s.pack.PnpmInstallGlobal(ctx, pkg)
		}
	case storeenv.ManagerPecl:
		switch {
		case task.Version != "":
			out, err = s.pack.PeclInstall(ctx, peclVer, pkg, task.Version)
		case task.Action == storeenv.ActionUpgrade:
			out, err = s.pack.PeclUpgrade(ctx, peclVer, pkg)
		default:
			out, err = s.pack.PeclInstall(ctx, peclVer, pkg, "")
		}
	}
	ring.append(out)
	if err != nil {
		return fmt.Errorf(i18n.T(ctx,
			"安装 %s 失败: %v", "Failed to install %s: %v"), pkg, err)
	}
	// 代装 bun/pnpm（D-32④）：全局命令目录默认不在管理员终端的 PATH 上，如实
	// 告知——面板不改写 shell 配置。
	if task.Manager == storeenv.ManagerNpm && (pkg == "bun" || pkg == "pnpm") {
		if dir, derr := s.pack.GlobalCommandDir(ctx, pkg); derr == nil && dir != "" {
			ring.append("[note] 全局命令目录：" + dir + "；在终端里直接使用需自行加入 PATH")
		}
	}
	return nil
}

// uninstallPackages 卸载执行链：逐包串行、输出环逐包 [pkg <名>] 注记；任一包
// 失败任务 failed（error 写明失败包名），已成功卸载不回滚如实呈现。
func (s *Service) uninstallPackages(ctx context.Context, task storeenv.PackageTask, ring *outputRing, pin pkgTaskPin) error {
	brk := false
	if task.Manager == storeenv.ManagerPip {
		if brk = s.pack.ExternallyManagedPython(ctx); brk {
			ring.append("[note] 该系统的 Python 受发行版保护，面板以系统级方式卸载")
		}
	}
	var family string
	if task.Manager == storeenv.ManagerDistro {
		var err error
		if family, err = s.distroFamily(ctx, ring); err != nil {
			return err
		}
	}
	peclVer := ""
	if task.Manager == storeenv.ManagerPecl {
		peclVer = s.resolvePeclTaskVersion(ctx, pin)
		if peclVer == "" {
			return errors.New(i18n.T(ctx,
				"未找到已安装的 PHP 版本，无法执行 PECL 操作",
				"No installed PHP version found; cannot perform the PECL operation"))
		}
	}
	for i, pkg := range task.PackageNames {
		ring.append(fmt.Sprintf("[pkg %s]", pkg))
		var out string
		var err error
		switch task.Manager {
		case storeenv.ManagerDistro:
			out, err = s.pack.Remove(ctx, family, pkg) // 不刷新索引，D-07 同构
		case storeenv.ManagerPip:
			out, err = s.pack.PipUninstall(ctx, pkg, brk)
		case storeenv.ManagerNpm:
			out, err = s.pack.NpmUninstallGlobal(ctx, pkg)
		case storeenv.ManagerBun:
			out, err = s.pack.BunUninstallGlobal(ctx, pkg)
		case storeenv.ManagerPnpm:
			out, err = s.pack.PnpmUninstallGlobal(ctx, pkg)
		case storeenv.ManagerPecl:
			out, err = s.pack.PeclUninstall(ctx, peclVer, pkg)
		}
		ring.append(out)
		if err != nil {
			zh := fmt.Sprintf("卸载 %s 失败: %v", pkg, err)
			en := fmt.Sprintf("Failed to uninstall %s: %v", pkg, err)
			if rest := len(task.PackageNames) - i - 1; rest > 0 {
				zh += fmt.Sprintf("（其余 %d 个包未处理）", rest)
				en += fmt.Sprintf(" (%d remaining packages were not processed)", rest)
			}
			return errors.New(i18n.T(ctx, zh, en))
		}
	}
	return nil
}

// finishPackageTask 终态落库与终态审计同事务（I-15；succeeded/failed 均记——
// 批量卸载一次发起一次终态，任务是审计对象，不逐包记）。
func (s *Service) finishPackageTask(ctx context.Context, taskID int64, status string,
	taskErr *string, task storeenv.PackageTask) error {
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("envmgmt: finish package task tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.PackageTask().Finish(ctx, taskID, status, taskErr); err != nil {
		return fmt.Errorf("envmgmt: finish package task: %w", err)
	}
	result := audit.ResultSuccess
	if status != storeenv.TaskSucceeded {
		result = audit.ResultFailure
	}
	detail := map[string]any{
		"action": task.Action, "status": status, "envType": task.EnvType,
		"manager": task.Manager, "packageNames": task.PackageNames,
	}
	if taskErr != nil {
		detail["error"] = *taskErr
	}
	if err := tx.Audit().Append(ctx, audit.Entry{
		ActorName: task.RequestedBy, Category: audit.CategoryChange,
		Action: AuditActionEnvPackageTaskFinished, ObjectType: ObjectTypeEnvPackageTask,
		ObjectID: strconv.FormatInt(taskID, 10),
		Detail:   detail, Result: result, Source: audit.SourceWeb,
	}, s.clock()); err != nil {
		return fmt.Errorf("envmgmt: finish package task audit: %w", err)
	}
	return tx.Commit()
}
