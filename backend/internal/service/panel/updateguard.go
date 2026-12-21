package panel

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"
)

// updateguard.go 是面板在线更新安装守护（api-panel-core.md v3.8 4.1.3「面板在线
// 更新安装守护任务」，D-P32③④）：由 systemd-run 独立临时单元运行的上一版二进制
// `dougong update-guard` 子命令执行（cmd/dougong 装配）。
//
// 处理：① 等待宽限期 UPDATE_GUARD_RESPONSE_GRACE（确保安装 / 回滚响应已发出）→
// ② systemctl restart dougong（参数数组，R-08）→ ③ 每 UPDATE_GUARD_POLL_INTERVAL
// 轮询 UPDATE_GUARD_TIMEOUT：出现健康标记 → 收尾（删标记、清暂存、result.json
// outcome=success）退出码 0；超时或服务 failed → 自动回滚（当前二进制移入
// update/failed/ → 换回上一版 → 上一版标记不可用 → 再次重启并再核验 → 成功写
// outcome=rolled_back 并审计 panel_update_auto_rolled_back）→ 回滚后仍不健康 →
// result.json outcome=failed 并返回错误；至多一次自动回滚、不无限重试。

// UpdateGuardOptions 是守护子命令的运行参数（cmd/dougong 装配：数据目录、安装
// 路径、systemctl / 审计 / 时钟注入；时长字段零值取编译期默认）。
type UpdateGuardOptions struct {
	DataDir     string
	InstallPath string                                          // 安装位置的二进制路径（os.Executable 解析）
	Systemctl   func(ctx context.Context, args ...string) error // systemctl restart dougong
	IsFailed    func(ctx context.Context) bool                  // systemctl is-failed dougong
	RecordAudit func(ctx context.Context, action string, detail map[string]any) error
	Logf        func(format string, args ...any) // 人类可读进度输出（journal 可查）
	Grace       time.Duration                    // 默认 UpdateGuardResponseGrace（5s）
	Timeout     time.Duration                    // 默认 UpdateGuardTimeout（120s）
	Poll        time.Duration                    // 默认 UpdateGuardPollInterval（2s）
	Now         func() time.Time
}

// ErrUpdateGuardNoMarker 安装标记缺失（守护无法执行；CLI 退出码 2，D-P34）。
var ErrUpdateGuardNoMarker = errors.New("update guard: install marker is missing")

func guardLog(opts UpdateGuardOptions, format string, args ...any) {
	if opts.Logf != nil {
		opts.Logf(format, args...)
	}
}

// RunUpdateGuard 运行守护（返回 error 时 CLI 退出码 1；成功退出码 0）。
func RunUpdateGuard(ctx context.Context, opts UpdateGuardOptions) error {
	if opts.DataDir == "" {
		return errors.New("update guard: data dir is required")
	}
	u := &updateManager{dataDir: opts.DataDir}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	grace, timeout, poll := opts.Grace, opts.Timeout, opts.Poll
	if grace <= 0 {
		grace = UpdateGuardResponseGrace
	}
	if timeout <= 0 {
		timeout = UpdateGuardTimeout
	}
	if poll <= 0 {
		poll = UpdateGuardPollInterval
	}
	marker := u.installMarker()
	if marker == nil {
		u.writeResult(updateResultData{Outcome: UpdateOutcomeFailed, At: now().UTC().Format(time.RFC3339),
			Reason: "安装标记缺失，无法执行守护"})
		return ErrUpdateGuardNoMarker
	}
	guardLog(opts, "update-guard: from=%s to=%s; waiting grace %s before restart", marker.FromVersion, marker.ToVersion, grace)
	// ① 宽限期：确保安装 / 回滚响应已发出（守护由 systemd-run 启动，重启会结束面板进程）。
	if err := sleepCtx(ctx, grace); err != nil {
		return err
	}
	// ② 重启面板服务（参数数组）。
	if opts.Systemctl == nil {
		u.writeResult(updateResultData{Outcome: UpdateOutcomeFailed, FromVersion: marker.FromVersion,
			ToVersion: marker.ToVersion, At: now().UTC().Format(time.RFC3339), Reason: "systemctl 不可用"})
		return errors.New("update guard: systemctl is not available")
	}
	guardLog(opts, "update-guard: systemctl restart %s", updateUnitName)
	if err := opts.Systemctl(ctx, "restart", updateUnitName); err != nil {
		return guardFail(u, *marker, now, "重启面板服务失败: "+err.Error())
	}
	// ③ 轮询健康标记（超时或服务进入 failed → 自动回滚）。
	if waitGuardHealthy(ctx, u, opts, timeout, poll) {
		guardLog(opts, "update-guard: health marker observed, finalize success")
		finalizeUpdateSuccessFiles(u, *marker, now)
		return nil
	}
	// ④ 自动回滚（至多一次）。
	guardLog(opts, "update-guard: new version not healthy within %s, rolling back", timeout)
	return guardAutoRollback(ctx, u, opts, *marker, now, timeout, poll)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// guardFail 写 result.json outcome=failed 并返回错误。
func guardFail(u *updateManager, marker updateInstallMarkerData, now func() time.Time, reason string) error {
	u.writeResult(updateResultData{
		Outcome: UpdateOutcomeFailed, FromVersion: marker.FromVersion, ToVersion: marker.ToVersion,
		At: now().UTC().Format(time.RFC3339), Reason: reason,
	})
	return errors.New("update guard: " + reason)
}

// waitGuardHealthy 轮询健康标记：见到 → true；服务 is-failed 或超时 → false。
func waitGuardHealthy(ctx context.Context, u *updateManager, opts UpdateGuardOptions, timeout, poll time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if _, err := os.Stat(u.healthMarkerPath()); err == nil {
			return true
		}
		if opts.IsFailed != nil && opts.IsFailed(ctx) {
			return false
		}
		if !time.Now().Before(deadline) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(poll):
		}
	}
}

// finalizeUpdateSuccessFiles 成功收尾：删除安装与健康标记、清理暂存、写 result.json
// outcome=success（与面板进程侧兜底收尾幂等）。
func finalizeUpdateSuccessFiles(u *updateManager, marker updateInstallMarkerData, now func() time.Time) {
	_ = os.RemoveAll(u.stagingDir())
	removeIfExists(u.installMarkerPath())
	removeIfExists(u.healthMarkerPath())
	u.writeResult(updateResultData{
		Outcome: UpdateOutcomeSuccess, FromVersion: marker.FromVersion, ToVersion: marker.ToVersion,
		At: now().UTC().Format(time.RFC3339),
	})
}

// guardAutoRollback 自动回滚：当前二进制移入 failed/ 留存 → 换回上一版 → 上一版
// 标记不可用 → 再次重启并再核验 timeout → 成功写 outcome=rolled_back + 审计
// panel_update_auto_rolled_back（source=system）；失败写 outcome=failed。
func guardAutoRollback(ctx context.Context, u *updateManager, opts UpdateGuardOptions, marker updateInstallMarkerData, now func() time.Time, timeout, poll time.Duration) error {
	pm := u.previousMarker()
	prevBin := u.previousBinaryPath()
	if pm == nil || !pm.Available {
		return guardFail(u, marker, now, "自动回滚失败：没有可用的上一版")
	}
	if _, err := os.Stat(prevBin); err != nil {
		return guardFail(u, marker, now, "自动回滚失败：上一版可执行文件缺失")
	}
	installPath := opts.InstallPath
	if installPath == "" {
		return guardFail(u, marker, now, "自动回滚失败：无法定位安装位置")
	}
	// 当前（新装）二进制移入 failed/（仅保留最近一个）。
	_ = os.RemoveAll(u.failedDir())
	if err := ensurePrivateDir(u.failedDir()); err != nil {
		return guardFail(u, marker, now, "自动回滚失败: "+err.Error())
	}
	if err := os.Rename(installPath, u.failedBinaryPath()); err != nil {
		if cerr := copyPlainFile(installPath, u.failedBinaryPath(), 0o755); cerr != nil {
			return guardFail(u, marker, now, "保存失败版本失败: "+cerr.Error())
		}
	}
	_ = writeJSONFile(u.failedMarkerPath(), updateFailedMarkerData{
		Version: marker.ToVersion, At: now().UTC().Format(time.RFC3339), Reason: "健康检查未通过，已自动回滚",
	})
	// 换回上一版（同目录临时文件 + rename）。
	if err := copyFileAtomic(prevBin, installPath, 0o755); err != nil {
		return guardFail(u, marker, now, "换回上一版失败: "+err.Error())
	}
	// 上一版标记为不可用（已被用作回滚目标，无可回退的上一版 → PANEL_023）。
	_ = writeJSONFile(u.previousMarkerPath(), updatePreviousMarker{
		Version: pm.Version, Available: false, Reason: "已在自动回滚中使用",
	})
	removeIfExists(u.healthMarkerPath())
	// 再次重启并核验。
	if err := opts.Systemctl(ctx, "restart", updateUnitName); err != nil {
		return guardFail(u, marker, now, "回滚后重启面板服务失败: "+err.Error())
	}
	if waitGuardHealthy(ctx, u, opts, timeout, poll) {
		_ = os.RemoveAll(u.stagingDir())
		removeIfExists(u.installMarkerPath())
		removeIfExists(u.healthMarkerPath())
		guardLog(opts, "update-guard: rolled back to %s and healthy", pm.Version)
		reason := "新版本未在时限内通过健康检查，已自动回滚"
		u.writeResult(updateResultData{
			Outcome: UpdateOutcomeRolledBack, FromVersion: marker.FromVersion, ToVersion: marker.ToVersion,
			At: now().UTC().Format(time.RFC3339), Reason: reason,
		})
		if opts.RecordAudit != nil {
			if aerr := opts.RecordAudit(ctx, ActionPanelUpdateAutoRolledBack, map[string]any{
				"fromVersion": marker.FromVersion, "toVersion": marker.ToVersion, "reason": reason,
			}); aerr != nil {
				slog.WarnContext(ctx, "panel: audit panel_update_auto_rolled_back", "err", aerr)
			}
		}
		return nil
	}
	return guardFail(u, marker, now, "自动回滚后新版本仍未通过健康检查，请在服务器终端重跑安装脚本恢复")
}
