package panel

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// update.go 是在线更新接口编排（api-panel-core.md v3.8 D-P32 ~ D-P34）：状态视图
// （读时派生）、安装、回滚、原子换入（BinarySwapper）、启动自检钩子（写健康标记 +
// 延迟兜底收尾）。下载与校验链见 updatedownload.go；守护见 updateguard.go。

// normalizeUpdateVersion 版本号归一（强确认比较：忽略首尾空白与前导 v）。
func normalizeUpdateVersion(v string) string {
	s := strings.TrimSpace(v)
	s = strings.TrimSpace(strings.TrimPrefix(s, "v"))
	s = strings.TrimSpace(strings.TrimPrefix(s, "V"))
	return s
}

// validateUpdateVersionInput 校验 install / rollback 请求体的 version 字段
// （缺失 / 非字符串 / 空白 → AUTH_012 data.fields[version]）。
func validateUpdateVersionInput(v *string) (string, error) {
	if v == nil || strings.TrimSpace(*v) == "" {
		return "", invalid(errcode.Field("version", "请填写目标版本号", "Target version is required"))
	}
	return strings.TrimSpace(*v), nil
}

// updateBusyState 单任务互斥判据（D-P33③）：下载 / 校验 / 安装中 → (state, true)。
// installing 态由安装标记文件承载（跨重启仍成立直到收尾）。
func (s *Service) updateBusyState() (string, bool) {
	u := s.upd
	u.mu.Lock()
	active, taskState := u.active, u.taskState
	u.mu.Unlock()
	if active && (taskState == UpdateStateDownloading || taskState == UpdateStateVerifying || taskState == UpdateStateInstalling) {
		return taskState, true
	}
	if u.installMarker() != nil {
		return UpdateStateInstalling, true
	}
	return "", false
}

// UpdateStatus GET /panel/update/status（两角色）：读时由「进程内任务状态 +
// update/ 文件事实」派生；无库访问（除 panel_config 开关值）。
func (s *Service) UpdateStatus(ctx context.Context) (*UpdateStatusView, error) {
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("panel: update status get config: %w", err)
	}
	u := s.upd
	if u.dataDir == "" {
		return nil, errcode.ErrInternal.WithData(map[string]any{"reason": "update data dir not configured"})
	}
	view := &UpdateStatusView{
		OnlineUpdate:   OnlineUpdateView{Enabled: cfg.OnlineUpdate, EffectMode: EffectImmediate},
		CurrentVersion: GetVersionInfo().Version,
		State:          UpdateStateIdle,
		EnvCheck:       s.envCheck(),
		Source:         UpdateSourceView{APIBaseURL: u.apiBaseURL, DownloadBaseURL: u.downloadBaseURL},
	}
	if r := u.readResult(); r != nil {
		lr := &UpdateLastResultView{Outcome: r.Outcome, FromVersion: r.FromVersion, ToVersion: r.ToVersion, At: r.At}
		if r.Reason != "" {
			reason := r.Reason
			lr.Reason = &reason
		}
		view.LastResult = lr
	}
	if pm := u.previousMarker(); pm != nil {
		if _, serr := os.Stat(u.previousBinaryPath()); serr == nil {
			pv := &UpdatePreviousView{Version: pm.Version, Available: pm.Available}
			if pm.Reason != "" {
				r := pm.Reason
				pv.Reason = &r
			}
			view.Previous = pv
		}
	}
	staged := u.stagedMarker()
	stagedBinOK := false
	if staged != nil {
		if _, serr := os.Stat(u.stagedBinaryPath()); serr == nil {
			stagedBinOK = true
		}
	}
	marker := u.installMarker()
	u.mu.Lock()
	active, taskState, prog, fail := u.active, u.taskState, u.progress, u.fail
	u.mu.Unlock()
	switch {
	case active && (taskState == UpdateStateDownloading || taskState == UpdateStateVerifying):
		view.State = taskState
		if taskState == UpdateStateDownloading && prog != nil {
			p := *prog
			if prog.TotalBytes != nil {
				t := *prog.TotalBytes
				p.TotalBytes = &t
			}
			view.Progress = &p
		}
	case marker != nil:
		view.State = UpdateStateInstalling
	case staged != nil && stagedBinOK && !staged.RollbackSafe:
		// 回滚安全不通过的暂存保留供查看结论（重启后仍呈现，D-P34）。
		view.State = UpdateStateFailed
		view.Error = &UpdateErrorView{Stage: UpdateStageRollbackSafe, Code: "PANEL_025",
			Reason: "目标版本包含非纯新增数据库迁移，不能在面板内安装或回退，请经服务器终端执行安装脚本升级"}
		view.Migrations = append([]UpdateMigrationItem{}, staged.Migrations...)
		view.Staged = stagedViewOf(staged)
	case staged != nil && stagedBinOK:
		view.State = UpdateStateReady
		view.Staged = stagedViewOf(staged)
	case taskState == UpdateStateFailed && fail != nil:
		view.State = UpdateStateFailed
		f := *fail
		view.Error = &f
	default:
		view.State = UpdateStateIdle
	}
	return view, nil
}

func stagedViewOf(m *updateStagedMarker) *UpdateStagedView {
	return &UpdateStagedView{
		Version: m.Version, SizeBytes: m.SizeBytes, SHA256: m.SHA256, VerifiedAt: m.VerifiedAt, Checks: m.Checks,
	}
}

// InstallUpdate POST /panel/update/install（admin）：同步校验链（§4.1.4）→ 原子
// 换入 + 启动守护（参数数组，不经 shell）→ {state:"installing", ...}。
// 任一步失败恢复原状（PANEL_024），面板继续以当前版本运行（D-P32②）。
func (s *Service) InstallUpdate(ctx context.Context, actor *authsvc.Identity, req UpdateVersionRequest) (*UpdateInstallResult, error) {
	version, verr := validateUpdateVersionInput(req.Version)
	if verr != nil {
		return nil, verr
	}
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("panel: install get config: %w", err)
	}
	if !cfg.OnlineUpdate {
		return nil, errcode.ErrOnlineUpdateDisabled // PANEL_016
	}
	u := s.upd
	if u.dataDir == "" {
		return nil, errcode.ErrInternal.WithData(map[string]any{"reason": "update data dir not configured"})
	}
	if st, busy := s.updateBusyState(); busy {
		return nil, errcode.ErrUpdateInProgress.WithData(map[string]any{"state": st}) // PANEL_017
	}
	staged := u.stagedMarker()
	if staged == nil {
		return nil, errcode.ErrUpdateStagedNotFound // PANEL_018
	}
	if _, serr := os.Stat(u.stagedBinaryPath()); serr != nil {
		return nil, errcode.ErrUpdateStagedNotFound
	}
	if normalizeUpdateVersion(version) != normalizeUpdateVersion(staged.Version) {
		return nil, errcode.ErrUpdateConfirmMismatch.WithData(map[string]any{"expected": staged.Version}) // PANEL_022
	}
	if !staged.RollbackSafe {
		migs := staged.Migrations
		if migs == nil {
			migs = []UpdateMigrationItem{}
		}
		return nil, errcode.ErrUpdateNotRollbackSafe.WithData(map[string]any{"version": staged.Version, "migrations": migs}) // PANEL_025
	}
	env := s.envCheck()
	if !env.Supported {
		return nil, errcode.ErrUpdateEnvUnsupported.WithData(map[string]any{"items": env.Items}) // PANEL_021
	}
	installPath, berr := u.binaryPath()
	if berr != nil || installPath == "" {
		return nil, errcode.ErrUpdateEnvUnsupported.WithData(map[string]any{"items": env.Items})
	}
	curVersion := GetVersionInfo().Version
	u.beginInstall()
	restore, serr := s.swapBinary(installPath, u.stagedBinaryPath(), curVersion, staged.Version)
	if serr != nil {
		u.clearTask()
		return nil, errcode.ErrUpdateSwapFailed.WithData(map[string]any{"reason": serr.Error()}) // PANEL_024
	}
	// 审计 panel_update_installed（source=web，detail={fromVersion, toVersion}）。
	if aerr := s.st.Audit().Append(ctx, auditEntry(actor, ActionPanelUpdateInstalled, ObjectTypePanelUpdate,
		map[string]any{"fromVersion": curVersion, "toVersion": staged.Version}), s.now()); aerr != nil {
		restore()
		u.clearTask()
		return nil, errcode.ErrUpdateSwapFailed.WithData(map[string]any{"reason": "写入审计失败: " + aerr.Error()})
	}
	// 经 systemd-run 启动守护（上一版二进制 = previous/dougong 的 update-guard）。
	if lerr := u.launcher(ctx, u.previousBinaryPath(), []string{updateGuardSubcommand, "-config", u.configPath}); lerr != nil {
		restore()
		u.clearTask()
		return nil, errcode.ErrUpdateSwapFailed.WithData(map[string]any{"reason": "守护启动失败: " + lerr.Error()})
	}
	u.clearTask() // 安装中状态此后由 install.marker 承载（跨重启仍成立）
	return &UpdateInstallResult{State: UpdateStateInstalling, FromVersion: curVersion, ToVersion: staged.Version, RestartExpected: true}, nil
}

// RollbackUpdate POST /panel/update/rollback（admin）：回滚到上一版（上一版与当前
// 互换，被换下的当前版本成为新的上一版），同样经守护重启与自检保护（D-P32⑤）。
func (s *Service) RollbackUpdate(ctx context.Context, actor *authsvc.Identity, req UpdateVersionRequest) (*UpdateInstallResult, error) {
	version, verr := validateUpdateVersionInput(req.Version)
	if verr != nil {
		return nil, verr
	}
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("panel: rollback get config: %w", err)
	}
	if !cfg.OnlineUpdate {
		return nil, errcode.ErrOnlineUpdateDisabled // PANEL_016
	}
	u := s.upd
	if u.dataDir == "" {
		return nil, errcode.ErrInternal.WithData(map[string]any{"reason": "update data dir not configured"})
	}
	if st, busy := s.updateBusyState(); busy {
		return nil, errcode.ErrUpdateInProgress.WithData(map[string]any{"state": st}) // PANEL_017
	}
	pm := u.previousMarker()
	prevBin := u.previousBinaryPath()
	if pm == nil || !pm.Available {
		reason := "没有上一版可回退"
		if pm != nil && pm.Reason != "" {
			reason = pm.Reason
		}
		return nil, errcode.ErrUpdateRollbackUnavailable.WithData(map[string]any{"reason": reason}) // PANEL_023
	}
	if _, serr := os.Stat(prevBin); serr != nil {
		return nil, errcode.ErrUpdateRollbackUnavailable.WithData(map[string]any{"reason": "上一版可执行文件缺失"})
	}
	if normalizeUpdateVersion(version) != normalizeUpdateVersion(pm.Version) {
		return nil, errcode.ErrUpdateConfirmMismatch.WithData(map[string]any{"expected": pm.Version}) // PANEL_022
	}
	env := s.envCheck()
	if !env.Supported {
		return nil, errcode.ErrUpdateEnvUnsupported.WithData(map[string]any{"items": env.Items}) // PANEL_021
	}
	installPath, berr := u.binaryPath()
	if berr != nil || installPath == "" {
		return nil, errcode.ErrUpdateEnvUnsupported.WithData(map[string]any{"items": env.Items})
	}
	curVersion := GetVersionInfo().Version
	u.beginInstall()
	restore, serr := s.swapBinary(installPath, prevBin, curVersion, pm.Version)
	if serr != nil {
		u.clearTask()
		return nil, errcode.ErrUpdateSwapFailed.WithData(map[string]any{"reason": serr.Error()}) // PANEL_024
	}
	// 审计 panel_update_rolled_back（source=web，detail={fromVersion, toVersion}）。
	if aerr := s.st.Audit().Append(ctx, auditEntry(actor, ActionPanelUpdateRolledBack, ObjectTypePanelUpdate,
		map[string]any{"fromVersion": curVersion, "toVersion": pm.Version}), s.now()); aerr != nil {
		restore()
		u.clearTask()
		return nil, errcode.ErrUpdateSwapFailed.WithData(map[string]any{"reason": "写入审计失败: " + aerr.Error()})
	}
	// 守护由被换下的当前版本运行（= 换入后 previous/dougong 的 update-guard）。
	if lerr := u.launcher(ctx, prevBin, []string{updateGuardSubcommand, "-config", u.configPath}); lerr != nil {
		restore()
		u.clearTask()
		return nil, errcode.ErrUpdateSwapFailed.WithData(map[string]any{"reason": "守护启动失败: " + lerr.Error()})
	}
	u.clearTask()
	return &UpdateInstallResult{State: UpdateStateInstalling, FromVersion: curVersion, ToVersion: pm.Version, RestartExpected: true}, nil
}

// swapBinary 原子换入（BinarySwapper，D-P32②；install 与 rollback 共用）：
//  1. 当前二进制复制为 previous/dougong.incoming（先落盘再改名：换入失败不动既有上一版）；
//  2. 写安装标记 update/install.marker；
//  3. 源二进制复制到安装位置同目录临时文件后 rename 换入（同文件系统原子）；
//  4. dougong.incoming 改名为 previous/dougong（替换更早的上一版，仅留最近一个）
//     并写 PREVIOUS 标记（version=来源版本）。
//
// 任一步失败恢复原状并返回错误；返回的 restore 闭包供换入后失败（审计 / 守护启动
// 失败）时把原二进制换回并清理 previous（此时 previous 与当前版本相同，作回滚目标
// 无意义）。
func (s *Service) swapBinary(installPath, sourceBinary, fromVersion, toVersion string) (func(), error) {
	u := s.upd
	if err := ensurePrivateDir(u.previousDir()); err != nil {
		return nil, fmt.Errorf("创建上一版目录失败: %w", err)
	}
	incoming := filepath.Join(u.previousDir(), updateIncomingName)
	previousBin := u.previousBinaryPath()
	// ① 当前二进制 → dougong.incoming。
	if err := copyPlainFile(installPath, incoming, 0o755); err != nil {
		return nil, fmt.Errorf("备份当前版本失败: %w", err)
	}
	// ② 安装标记。
	marker := updateInstallMarkerData{ToVersion: toVersion, FromVersion: fromVersion, At: s.now().Format(time.RFC3339)}
	if err := writeJSONFile(u.installMarkerPath(), marker); err != nil {
		removeIfExists(incoming)
		return nil, fmt.Errorf("写安装标记失败: %w", err)
	}
	// ③ 同目录临时文件 + rename 换入。
	if err := copyFileAtomic(sourceBinary, installPath, 0o755); err != nil {
		removeIfExists(incoming)
		removeIfExists(u.installMarkerPath())
		return nil, fmt.Errorf("换入新版本失败: %w", err)
	}
	// ④ incoming 改名为 previous/dougong（替换更早的上一版）并写标记。
	if err := os.Rename(incoming, previousBin); err != nil {
		// 换入后失败须换回原二进制（incoming 仍在，即刚复制的原版本）。
		_ = copyFileAtomic(incoming, installPath, 0o755)
		removeIfExists(incoming)
		removeIfExists(u.installMarkerPath())
		return nil, fmt.Errorf("更新上一版文件失败: %w", err)
	}
	if err := writeJSONFile(u.previousMarkerPath(), updatePreviousMarker{Version: fromVersion, Available: true}); err != nil {
		_ = copyFileAtomic(previousBin, installPath, 0o755)
		removeIfExists(previousBin)
		removeIfExists(u.previousMarkerPath())
		removeIfExists(u.installMarkerPath())
		return nil, fmt.Errorf("写上一版标记失败: %w", err)
	}
	restore := func() {
		_ = copyFileAtomic(previousBin, installPath, 0o755)
		removeIfExists(previousBin)
		removeIfExists(u.previousMarkerPath())
		removeIfExists(u.installMarkerPath())
		removeIfExists(incoming)
	}
	return restore, nil
}

// OnPanelStarted 面板启动后钩子（main 在 HTTP 监听就绪后调用；启动自检与收尾兜底，
// D-P32⑥）：
//  1. 启动清理：清理无 STAGED 标记的暂存残留（进行中的下载任务随重启中止）；
//     PANEL_025 保留的暂存与已校验暂存保留；
//  2. 安装标记存在 → 写健康标记（新进程完成数据库迁移并正常监听后）；
//  3. 延迟 UPDATE_FINALIZE_DELAY 兜底复查一次：安装标记仍在即视为守护已不在，
//     自行幂等收尾（写 result.json outcome=success 并清理标记与暂存）。
func (s *Service) OnPanelStarted(ctx context.Context) {
	u := s.upd
	if u == nil || u.dataDir == "" {
		return
	}
	u.startupCleanup()
	marker := u.installMarker()
	if marker == nil {
		return
	}
	_ = writeJSONFile(u.healthMarkerPath(), updateHealthMarkerData{Version: marker.ToVersion, At: s.now().Format(time.RFC3339)})
	m := *marker
	go s.finalizeUpdateFallback(m)
}

// finalizeUpdateFallback 延迟兜底收尾（守护正常时已先行收尾 → 安装标记已删，本处无操作）。
func (s *Service) finalizeUpdateFallback(marker updateInstallMarkerData) {
	delay := s.upd.finalizeDelay
	if delay <= 0 {
		delay = UpdateFinalizeDelay
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	<-timer.C
	if s.upd.installMarker() == nil {
		return
	}
	s.finalizeUpdateSuccess(marker)
}

// finalizeUpdateSuccess 幂等收尾（成功）：删除安装与健康标记、清理暂存、写
// result.json outcome=success（守护与兜底路径重复执行无副作用，D-P32⑥）。
func (s *Service) finalizeUpdateSuccess(marker updateInstallMarkerData) {
	u := s.upd
	// 先清暂存再删标记：标记消失即表示收尾已完成（状态读时派生的一致性）。
	_ = os.RemoveAll(u.stagingDir())
	removeIfExists(u.installMarkerPath())
	removeIfExists(u.healthMarkerPath())
	u.writeResult(updateResultData{
		Outcome: UpdateOutcomeSuccess, FromVersion: marker.FromVersion, ToVersion: marker.ToVersion,
		At: s.now().Format(time.RFC3339),
	})
}

// startupCleanup 启动清理：staging/ 下无 STAGED 标记 → 整体清理；有 STAGED 标记 →
// 仅清理暂存文件与标记以外的残留（如 tmp-* 下载临时目录）。
func (u *updateManager) startupCleanup() {
	// update/ 根的下载工作目录（tmp-*）一律清理：进行中的下载任务随重启中止（D-P33）。
	if entries, err := os.ReadDir(u.root()); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), updateTmpPrefix) {
				_ = os.RemoveAll(filepath.Join(u.root(), e.Name()))
			}
		}
	}
	staging := u.stagingDir()
	if _, err := os.Stat(staging); err != nil {
		return
	}
	if u.stagedMarker() == nil {
		_ = os.RemoveAll(staging)
		return
	}
	entries, err := os.ReadDir(staging)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if name == updateBinaryFileName || name == updateStagedMarkerName {
			continue
		}
		_ = os.RemoveAll(filepath.Join(staging, name))
	}
}

// ---- 进程内任务态辅助（updateManager）----

func (u *updateManager) beginDownload() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.active = true
	u.taskState = UpdateStateDownloading
	u.progress = &UpdateProgressView{}
	u.fail = nil
}

func (u *updateManager) beginInstall() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.active = true
	u.taskState = UpdateStateInstalling
	u.progress = nil
	u.fail = nil
}

func (u *updateManager) clearTask() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.active = false
	u.taskState = ""
	u.progress = nil
	u.fail = nil
}

func (u *updateManager) setVerifying() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.taskState = UpdateStateVerifying
	u.progress = nil
}

func (u *updateManager) setReady() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.active = false
	u.taskState = UpdateStateReady
	u.progress = nil
	u.fail = nil
}

func (u *updateManager) setFailed(stage, code, reason string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.active = false
	u.taskState = UpdateStateFailed
	u.progress = nil
	u.fail = &UpdateErrorView{Stage: stage, Code: code, Reason: reason}
}

func (u *updateManager) setProgress(received int64, total int64) {
	u.mu.Lock()
	defer u.mu.Unlock()
	p := &UpdateProgressView{ReceivedBytes: received}
	if total > 0 {
		t := total
		p.TotalBytes = &t
	}
	u.progress = p
}

// clipReason 截断可直接展示的失败说明（防外部错误文本过长）。
func clipReason(s string) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) > 300 {
		return string(r[:300]) + "…"
	}
	return s
}

func warnUpdateLog(msg string, args ...any) { slog.Warn("panel: "+msg, args...) }
