package quickdeploy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// Start POST /app/deploy/start：docker compose up -d。
func (q *QuickDeploy) Start(ctx context.Context, actor *authsvc.Identity, project string) (*ActionData, error) {
	return q.operate(ctx, actor, project, "start", dockerx.VerbUp)
}

// Stop POST /app/deploy/stop：docker compose stop（保留容器与数据）。
func (q *QuickDeploy) Stop(ctx context.Context, actor *authsvc.Identity, project string) (*ActionData, error) {
	return q.operate(ctx, actor, project, "stop", dockerx.VerbStop)
}

// Restart POST /app/deploy/restart：docker compose restart。
func (q *QuickDeploy) Restart(ctx context.Context, actor *authsvc.Identity, project string) (*ActionData, error) {
	return q.operate(ctx, actor, project, "restart", dockerx.VerbRestart)
}

// operate 启动/停止/重启共用编排：记录不存在 QD_007；按记录 directory +
// configFile 组 fact 调 ComposeRunner.Run；成功后写 operated 审计。
func (q *QuickDeploy) operate(ctx context.Context, actor *authsvc.Identity,
	project, action, verb string) (out *ActionData, err error) {
	project = strings.TrimSpace(project)
	rec, lerr := q.lookup(ctx, project)
	if lerr != nil {
		return nil, lerr
	}
	defer func() {
		if err == nil {
			return
		}
		q.recordAudit(ctx, actor, AuditActionOperated, rec.Project,
			map[string]any{"project": rec.Project, "action": action},
			audit.ResultFailure, symbolOf(err))
	}()
	if oce := q.ensureNoInFlight(ctx, rec.Project); oce != nil {
		return nil, oce
	}
	if q.compose == nil {
		return nil, composeUnavailable(ctx,
			i18n.T(ctx, "本机不能执行 docker compose", "docker compose cannot be executed on this host"))
	}
	fact := dockerx.ComposeProjectFact{
		Project: rec.Project, WorkingDir: rec.Directory,
		ConfigFile: composeFilePath(rec.Directory),
	}
	if rerr := q.compose.Run(ctx, fact, verb); rerr != nil {
		return nil, mapComposeOpError(ctx, rerr)
	}
	q.recordAudit(ctx, actor, AuditActionOperated, rec.Project,
		map[string]any{"project": rec.Project, "action": action},
		audit.ResultSuccess, "")
	return &ActionData{Project: rec.Project, Action: action, Done: true}, nil
}

// Remove POST /app/deploy/remove：down → 删站 →（deleteData）删库删目录 →
// 删记录 → 审计；清理幂等（资源已不存在视为已清理），失败保留记录可重试。
func (q *QuickDeploy) Remove(ctx context.Context, actor *authsvc.Identity, req RemoveRequest) (out *RemoveData, err error) {
	project := strings.TrimSpace(req.Project)
	rec, lerr := q.lookup(ctx, project)
	if lerr != nil {
		return nil, lerr
	}
	defer func() {
		if err == nil {
			return
		}
		q.recordAudit(ctx, actor, AuditActionRemoved, rec.Project,
			map[string]any{
				"project": rec.Project, "deleteData": req.DeleteData,
				"siteId": rec.SiteID, "dbName": rec.DBName,
			},
			audit.ResultFailure, symbolOf(err))
	}()

	if oce := q.ensureNoInFlight(ctx, rec.Project); oce != nil {
		return nil, oce
	}
	// 1) compose down（项目/容器不存在/DK_015 视为已清理）。
	if q.compose != nil {
		fact := dockerx.ComposeProjectFact{
			Project: rec.Project, WorkingDir: rec.Directory,
			ConfigFile: composeFilePath(rec.Directory),
		}
		if derr := q.compose.Run(ctx, fact, dockerx.VerbDown); derr != nil && !isComposeGone(derr) {
			return nil, errReason(errcode.ErrQuickDeployRemoveFailed,
				removeReason(ctx, derr, "停止应用失败", "Failed to stop the application"))
		}
	}
	// 2) 自动创建的站点随移除一并清理（站点不存在视为已清理）。
	siteRemoved := false
	if rec.SiteID != "" {
		if q.site == nil {
			return nil, errReason(errcode.ErrQuickDeployRemoveFailed,
				i18n.T(ctx, "建站通道未装配，无法删除站点", "Site integration is not configured; cannot delete the site"))
		}
		if serr := q.site.DeleteSite(ctx, actor, rec.SiteID); serr != nil && !isSiteNotFound(serr) {
			return nil, errReason(errcode.ErrQuickDeployRemoveFailed,
				removeReason(ctx, serr, "删除站点失败", "Failed to delete the site"))
		}
		siteRemoved = true
	}
	// 3) deleteData=true：删除应用数据库用户/库并递归删除安装目录。
	databaseRemoved := false
	if req.DeleteData {
		if rerr := q.validateRemoveDir(ctx, rec.Directory, rec.Project); rerr != nil {
			return nil, rerr
		}
		if rec.DBInstanceID != nil && rec.DBName != "" {
			if q.db == nil {
				return nil, errReason(errcode.ErrQuickDeployDatabaseFailed,
					i18n.T(ctx, "数据库管理模块不可用", "Database management is unavailable"))
			}
			if rec.DBUser != "" {
				if derr := q.db.DeleteDBUser(ctx, actor, *rec.DBInstanceID, rec.DBUser, "%"); derr != nil && !isDBGone(derr) {
					return nil, errReason(errcode.ErrQuickDeployDatabaseFailed,
						removeReason(ctx, derr, "删除数据库用户失败", "Failed to delete the database user"))
				}
			}
			if derr := q.db.DeleteDatabase(ctx, actor, *rec.DBInstanceID, rec.DBName); derr != nil && !isDBGone(derr) {
				return nil, errReason(errcode.ErrQuickDeployDatabaseFailed,
					removeReason(ctx, derr, "删除数据库失败", "Failed to delete the database"))
			}
			databaseRemoved = true
		}
		if rerr := os.RemoveAll(filepath.Clean(rec.Directory)); rerr != nil && !os.IsNotExist(rerr) {
			return nil, errReason(errcode.ErrQuickDeployRemoveFailed,
				i18n.T(ctx, "删除安装目录失败", "Failed to delete the installation directory")+": "+clipText(rerr.Error(), 120))
		}
	}
	// 4) 删除登记记录。
	if q.store == nil {
		return nil, errReason(errcode.ErrQuickDeployRemoveFailed,
			i18n.T(ctx, "应用记录存储不可用", "Application record store is unavailable"))
	}
	if derr := q.store.DeleteByProject(ctx, rec.Project); derr != nil && !errors.Is(derr, storequick.ErrNotFound) {
		return nil, errReason(errcode.ErrQuickDeployRemoveFailed,
			i18n.T(ctx, "删除应用记录失败", "Failed to delete the application record")+": "+clipText(derr.Error(), 120))
	}
	q.recordAudit(ctx, actor, AuditActionRemoved, rec.Project,
		map[string]any{
			"project": rec.Project, "deleteData": req.DeleteData,
			"siteId": rec.SiteID, "dbName": rec.DBName,
		},
		audit.ResultSuccess, "")
	return &RemoveData{
		Project: rec.Project, Removed: true,
		DataDeleted: req.DeleteData, SiteRemoved: siteRemoved,
		DatabaseRemoved: databaseRemoved,
	}, nil
}

// validateRemoveDir 删除安装目录前的安全校验：绝对路径、非根、非面板数据
// 目录（及子目录/上级目录）、基名=project。
func (q *QuickDeploy) validateRemoveDir(ctx context.Context, raw, project string) *errcode.Error {
	unsafe := func(zh, en string) *errcode.Error {
		return errReason(errcode.ErrQuickDeployRemoveFailed, i18n.T(ctx, zh, en))
	}
	if raw == "" || strings.ContainsRune(raw, 0) {
		return unsafe("安装目录路径为空，拒绝删除", "Installation directory path is empty; refusing to delete")
	}
	dir := filepath.Clean(raw)
	if !filepath.IsAbs(dir) {
		return unsafe("安装目录不是绝对路径，拒绝删除", "Installation directory is not an absolute path; refusing to delete")
	}
	if isFilesystemRoot(dir) {
		return unsafe("不能删除磁盘根目录", "Cannot delete a filesystem root directory")
	}
	if q.panelDataDir != "" {
		if withinDir(q.panelDataDir, dir) || withinDir(dir, q.panelDataDir) {
			return unsafe("安装目录与面板数据目录重叠，拒绝删除", "Installation directory overlaps the panel data directory; refusing to delete")
		}
	}
	if project == "" || filepath.Base(dir) != project {
		return unsafe("安装目录基名与项目名不一致，拒绝删除", "Installation directory name does not match the project name; refusing to delete")
	}
	return nil
}

func removeReason(ctx context.Context, err error, zh, en string) string {
	reason := clipErr(ctx, err)
	if reason == "" {
		return i18n.T(ctx, zh, en)
	}
	return reason
}

// isComposeGone 识别「项目/容器/编排不存在」的 compose down 错误（视为已清理）。
func isComposeGone(err error) bool {
	if err == nil {
		return true
	}
	var ec *errcode.Error
	if errors.As(err, &ec) && ec.Symbol() == "DK_015" {
		return true
	}
	msg := err.Error()
	var ee *dockerx.ExecError
	if errors.As(err, &ee) {
		msg = ee.Reason
	}
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "executable file not found") {
		return false
	}
	for _, needle := range []string{
		"no configuration file provided",
		"no such file or directory",
		"no such project",
		"project not found",
		"nothing to remove",
	} {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

// isSiteNotFound 识别站点不存在（SITE_002，视为已清理）。
func isSiteNotFound(err error) bool {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec.Symbol() == errcode.ErrSiteNotFound.Symbol()
	}
	return false
}

// isDBGone 识别数据库侧「实例/库/用户不存在」（视为已清理）。
func isDBGone(err error) bool {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		switch ec.Symbol() {
		case errcode.ErrDBMInstanceNotFound.Symbol(),
			errcode.ErrDBMDatabaseNotFound.Symbol(),
			errcode.ErrDBMDBUserNotFound.Symbol():
			return true
		}
	}
	return false
}
