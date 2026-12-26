package quickdeploy

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// composePuller 是 ComposeRunner 的镜像拉取扩展方法（docker-mgmt 适配器提供；
// 兼容 fact 入参与契约文档的项目名入参两种形态）。
type composePuller interface {
	Pull(ctx context.Context, fact dockerx.ComposeProjectFact) error
}

type composePullerString interface {
	Pull(ctx context.Context, project string) (string, error)
}

type composePullerAny interface {
	Pull(ctx context.Context, target any) (string, error)
}

// dumpStreamer 是 database-mgmt DumpStream 读契约（v1.8 D-27/D-30）。
type dumpStreamer interface {
	DumpStream(ctx context.Context, instanceID int64, database string) (io.ReadCloser, error)
}

type backupPin struct {
	includeData bool
	// 结果（executeBackup 成功后回填，终态事务内与任务一并落库）。
	done        bool
	filePath    string
	sizeBytes   int64
	hasData     bool
	hasDatabase bool
}

// 任务输出尾部采集（≤200 行）。
type taskOutput struct{ lines []string }

func (r *taskOutput) append(s string) {
	if s == "" {
		return
	}
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		r.lines = append(r.lines, l)
	}
	if len(r.lines) > DeployTaskOutputTailLines {
		r.lines = append([]string(nil), r.lines[len(r.lines)-DeployTaskOutputTailLines:]...)
	}
}

func (r *taskOutput) String() string { return strings.Join(r.lines, "\n") }

func tailText(s string, n int) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// Upgrade POST /app/deploy/upgrade（v1.8 D-26，异步）：记录存在 → 无在途 →
// 创建 deploy_app_task(upgrade, pending)+发起审计同事务 → 立即返回。
func (q *QuickDeploy) Upgrade(ctx context.Context, actor *authsvc.Identity, project string) (*UpgradeData, error) {
	project = strings.TrimSpace(project)
	rec, err := q.lookup(ctx, project)
	if err != nil {
		return nil, err
	}
	if oce := q.ensureNoInFlight(ctx, rec.Project); oce != nil {
		return nil, oce
	}
	toImage := q.templateImageFor(ctx, rec.TemplateID)
	taskID, _, err := q.createDeployTask(ctx, actor, rec.Project, DeployTaskActionUpgrade, false,
		AuditActionAppUpgraded, map[string]any{
			"project": rec.Project, "fromImage": rec.Image, "toImage": toImage,
		})
	if err != nil {
		return nil, err
	}
	q.dispatchDeployTask(taskID)
	return &UpgradeData{TaskID: taskID, Action: DeployTaskActionUpgrade}, nil
}

// Backup POST /app/deploy/backup（v1.8 D-27，异步）：记录存在 → 无在途 →
// 备份根目录可写（否则 QD_020 backup_root_unwritable）→ 创建任务 + 备份记录
// （running）→ 发起审计同事务 → 返回 {taskId, backupId, action:"backup"}。
func (q *QuickDeploy) Backup(ctx context.Context, actor *authsvc.Identity, req BackupRequest) (*BackupCreateData, error) {
	project := strings.TrimSpace(req.Project)
	rec, err := q.lookup(ctx, project)
	if err != nil {
		return nil, err
	}
	if oce := q.ensureNoInFlight(ctx, rec.Project); oce != nil {
		return nil, oce
	}
	if berr := q.ensureBackupRoot(); berr != nil {
		return nil, errcode.ErrQuickDeployAppBackupFailed.WithData(map[string]any{
			"reason": "backup_root_unwritable"})
	}
	taskID, backupID, err := q.createDeployTask(ctx, actor, rec.Project, DeployTaskActionBackup, true,
		AuditActionAppBackedUp, map[string]any{
			"project": rec.Project, "includeData": req.IncludeData,
		})
	if err != nil {
		return nil, err
	}
	q.taskPins.Store(taskID, backupPin{includeData: req.IncludeData})
	q.dispatchDeployTask(taskID)
	return &BackupCreateData{TaskID: taskID, BackupID: backupID, Action: DeployTaskActionBackup}, nil
}

// createDeployTask 创建任务（+可选备份记录）+发起审计同事务（部分唯一索引
// 兜底同应用在途互斥；保留最近 DEPLOY_TASK_KEEP 条）。
func (q *QuickDeploy) createDeployTask(ctx context.Context, actor *authsvc.Identity,
	project, action string, createBackup bool, auditAction string,
	detail map[string]any) (taskID, backupID int64, err error) {
	if q.store == nil {
		return 0, 0, errors.New("quickdeploy: store unavailable")
	}
	tx, err := q.store.BeginTx(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("quickdeploy: create task tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if inflight, ierr := tx.DeployTask().InFlightByProject(ctx, project); ierr != nil {
		return 0, 0, fmt.Errorf("quickdeploy: in-flight check: %w", ierr)
	} else if inflight != nil {
		return 0, 0, errcode.ErrQuickDeployAppTaskInFlight.WithData(map[string]any{
			"taskId": inflight.ID, "action": inflight.Action})
	}
	taskID, err = tx.DeployTask().Create(ctx, storequick.DeployTask{
		Project: project, Action: action, RequestedBy: actorName(actor),
	})
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return 0, 0, errcode.ErrQuickDeployAppTaskInFlight
		}
		return 0, 0, fmt.Errorf("quickdeploy: create task: %w", err)
	}
	if createBackup {
		backupID, err = tx.DeployBackup().Create(ctx, storequick.DeployBackup{
			Project: project, TaskID: taskID, CreatedBy: actorName(actor),
		})
		if err != nil {
			return 0, 0, fmt.Errorf("quickdeploy: create backup record: %w", err)
		}
	}
	if n, cerr := tx.DeployTask().Count(ctx); cerr == nil && n > DeployTaskKeep {
		if perr := tx.DeployTask().DeleteOldestTerminal(ctx, n-DeployTaskKeep); perr != nil {
			return 0, 0, fmt.Errorf("quickdeploy: prune tasks: %w", perr)
		}
	}
	auditDetail := make(map[string]any, len(detail)+1)
	for k, v := range detail {
		auditDetail[k] = v
	}
	auditDetail["taskId"] = taskID
	if err := tx.Audit().Append(ctx,
		buildAuditEntry(actor, auditAction, auditObjectType, project, auditDetail, audit.ResultSuccess),
		q.now()); err != nil {
		return 0, 0, fmt.Errorf("quickdeploy: create task audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("quickdeploy: create task commit: %w", err)
	}
	return taskID, backupID, nil
}

// dispatchDeployTask 触发后台 worker（测试可同步执行）。
func (q *QuickDeploy) dispatchDeployTask(taskID int64) {
	if q.syncTasks {
		q.runDeployTaskSafely(taskID)
		return
	}
	q.wg.Add(1)
	go func() {
		defer q.wg.Done()
		q.runDeployTaskSafely(taskID)
	}()
}

// runDeployTaskSafely 单任务执行入口（panic 隔离；与 cronback/panel 异步 worker
// 对齐）：worker 内 panic 不致进程退出，任务置 failed 终态并记录日志。
func (q *QuickDeploy) runDeployTaskSafely(taskID int64) {
	defer func() {
		if r := recover(); r != nil {
			logWarn(context.Background(), "deploy task worker panic", "task", taskID, "panic", r)
			q.failDeployTaskAfterPanic(taskID, "内部错误（panic 已隔离）")
		}
	}()
	q.runDeployTask(taskID)
}

// failDeployTaskAfterPanic panic 兜底终态回写：任务仍处 pending/running 时置
// failed（error_code 按动作记 QD_019 / QD_020，reason=panic；备份记录同事务置
// failed）。已有终态（panic 发生于终态落库之后）不覆写。
func (q *QuickDeploy) failDeployTaskAfterPanic(taskID int64, message string) {
	if q.store == nil {
		return
	}
	ctx := context.Background()
	task, err := q.store.DeployTask().GetByID(ctx, taskID)
	if err != nil {
		logWarn(ctx, "panic fallback load task failed", "task", taskID, "err", err)
		return
	}
	if task.Status != DeployTaskPending && task.Status != DeployTaskRunning {
		return
	}
	failCode := ""
	switch task.Action {
	case DeployTaskActionUpgrade:
		failCode = errcode.ErrQuickDeployAppUpgradeFailed.Symbol()
	case DeployTaskActionBackup:
		failCode = errcode.ErrQuickDeployAppBackupFailed.Symbol()
	}
	q.finishDeployTask(ctx, task, DeployTaskFailed, failCode, "panic", "[error] "+message)
	if task.Action == DeployTaskActionBackup {
		q.taskPins.Delete(taskID)
	}
}

// runDeployTask 任务执行链：running 落库 → 动作执行 → 终态（+备份回写）落库。
func (q *QuickDeploy) runDeployTask(taskID int64) {
	ctx := context.Background()
	if q.store == nil {
		return
	}
	task, err := q.store.DeployTask().GetByID(ctx, taskID)
	if err != nil || task.Status != DeployTaskPending {
		return
	}
	if err := q.store.DeployTask().MarkRunning(ctx, taskID); err != nil {
		return
	}
	out := &taskOutput{}
	var (
		failCode string
		status   = DeployTaskSucceeded
		reason   string
		failMsg  string
	)
	tctx := ctx
	var cancel context.CancelFunc
	switch task.Action {
	case DeployTaskActionUpgrade:
		failCode = errcode.ErrQuickDeployAppUpgradeFailed.Symbol()
		tctx, cancel = context.WithTimeout(ctx, UpgradeTaskTimeoutSecs*time.Second)
	case DeployTaskActionBackup:
		failCode = errcode.ErrQuickDeployAppBackupFailed.Symbol()
		tctx, cancel = context.WithTimeout(ctx, BackupTaskTimeoutSeconds*time.Second)
	default:
		status = DeployTaskFailed
		reason = "unsupported_action"
		failMsg = "未知任务动作: " + task.Action
	}
	if cancel != nil {
		defer cancel()
	}
	if status != DeployTaskFailed {
		switch task.Action {
		case DeployTaskActionUpgrade:
			reason, failMsg = q.executeUpgrade(tctx, task, out)
		case DeployTaskActionBackup:
			reason, failMsg = q.executeBackup(tctx, task, out)
		}
		if reason != "" {
			status = DeployTaskFailed
		}
	}
	if failMsg != "" {
		out.append("[error] " + failMsg)
	}
	if status == DeployTaskSucceeded {
		failCode, reason = "", ""
	}
	q.finishDeployTask(ctx, task, status, failCode, reason, out.String())
	if task.Action == DeployTaskActionBackup {
		q.taskPins.Delete(taskID)
	}
	if status == DeployTaskSucceeded && task.Action == DeployTaskActionBackup {
		if rerr := q.rotateBackups(ctx, task.Project); rerr != nil {
			logWarn(ctx, "backup rotation failed", "project", task.Project, "err", rerr)
		}
	}
}

// finishDeployTask 终态回写（任务终态 + 备份记录回写同事务）。
func (q *QuickDeploy) finishDeployTask(ctx context.Context, task storequick.DeployTask,
	status, failCode, reason, output string) {
	tail := tailText(output, DeployTaskOutputTailLines)
	tx, err := q.store.BeginTx(ctx)
	if err != nil {
		logWarn(ctx, "finish task tx failed", "task", task.ID, "err", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.DeployTask().Finish(ctx, task.ID, status, failCode, reason, tail); err != nil {
		logWarn(ctx, "finish task failed", "task", task.ID, "err", err)
		return
	}
	if task.Action == DeployTaskActionBackup {
		if b, gerr := tx.DeployBackup().GetByTaskID(ctx, task.ID); gerr == nil {
			pin, _ := q.loadBackupPin(task.ID)
			if status == DeployTaskSucceeded && pin.done {
				_ = tx.DeployBackup().FinishSuccess(ctx, b.ID, pin.filePath, pin.sizeBytes,
					pin.hasData, pin.hasDatabase)
			} else {
				_ = tx.DeployBackup().FinishFailed(ctx, b.ID)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		logWarn(ctx, "finish task commit failed", "task", task.ID, "err", err)
	}
}

// executeUpgrade 升级执行链：Pull → 改写 image 行（模板镜像非空且变化）→ up
// 重建 → 回写记录 image。返回失败分类 reason（空=成功）与可读文案。
func (q *QuickDeploy) executeUpgrade(ctx context.Context, task storequick.DeployTask,
	out *taskOutput) (reason, message string) {
	rec, err := q.store.GetByProject(ctx, task.Project)
	if err != nil {
		return "rebuild_failed", "应用记录不存在"
	}
	configPath := composeFilePath(rec.Directory)
	if q.compose == nil {
		return "compose_unavailable", "本机不能执行 docker compose"
	}
	fact := dockerx.ComposeProjectFact{
		Project: rec.Project, WorkingDir: rec.Directory, ConfigFile: configPath,
	}
	var pullOut string
	var pullErr error
	switch p := q.compose.(type) {
	case composePuller:
		pullErr = p.Pull(ctx, fact)
	case composePullerString:
		pullOut, pullErr = p.Pull(ctx, rec.Project)
	case composePullerAny:
		pullOut, pullErr = p.Pull(ctx, fact)
	default:
		return "compose_unavailable", "本机不支持拉取镜像（docker compose pull 不可用）"
	}
	if pullOut != "" {
		out.append(pullOut)
	}
	if pullErr != nil {
		out.append(composeErrText(pullErr))
		if ctx.Err() == context.DeadlineExceeded || errors.Is(pullErr, context.DeadlineExceeded) {
			return "timeout", "拉取镜像超时"
		}
		return classifyComposeFailure(pullErr, "pull_failed"), composeErrText(pullErr)
	}
	out.append("[pull] 镜像拉取完成")
	templateImage := q.templateImageFor(ctx, rec.TemplateID)
	if templateImage != "" && templateImage != rec.Image {
		content, rerr := readPanelCompose(configPath)
		if rerr != nil {
			return "compose_marker_missing", "编排文件缺失或不是面板生成"
		}
		updated, ok := rewriteComposeImage(content, templateImage)
		if !ok {
			return "rebuild_failed", "编排文件中未找到 image 行，无法改写镜像"
		}
		if werr := writeComposeAtomic(configPath, updated); werr != nil {
			return "rebuild_failed", "编排文件写入失败: " + werr.Error()
		}
		out.append("[image] " + rec.Image + " → " + templateImage)
	}
	if err := q.compose.Run(ctx, fact, dockerx.VerbUp); err != nil {
		out.append(composeErrText(err))
		if ctx.Err() == context.DeadlineExceeded || errors.Is(err, context.DeadlineExceeded) {
			return "timeout", "重建超时"
		}
		return classifyComposeFailure(err, "rebuild_failed"), composeErrText(err)
	}
	out.append("[up] 容器已重建")
	if templateImage != "" {
		if err := q.store.UpdateImage(ctx, rec.Project, templateImage); err != nil {
			return "rebuild_failed", "回写部署镜像失败: " + err.Error()
		}
	}
	return "", ""
}

func composeErrText(err error) string {
	var ee *dockerx.ExecError
	if errors.As(err, &ee) {
		return ee.Reason
	}
	return err.Error()
}

// classifyComposeFailure 归一 compose 失败分类（QD_019/QD_020 reason 枚举）。
func classifyComposeFailure(err error, fallback string) string {
	msg := strings.ToLower(composeErrText(err))
	switch {
	case strings.Contains(msg, "executable file not found"):
		return "compose_unavailable"
	case strings.Contains(msg, "port is already allocated"),
		strings.Contains(msg, "address already in use"),
		strings.Contains(msg, "bind for"):
		return "port_conflict"
	case strings.Contains(msg, "timeout after"), strings.Contains(msg, "context deadline exceeded"):
		return "timeout"
	}
	return fallback
}

// executeBackup 备份执行链：manifest + 编排 + 可选 data/ + 可选 database.sql；
// 先写 .partial 再 rename。返回失败分类 reason（空=成功）与可读文案。
func (q *QuickDeploy) executeBackup(ctx context.Context, task storequick.DeployTask,
	out *taskOutput) (reason, message string) {
	includeData := false
	if pin, ok := q.loadBackupPin(task.ID); ok {
		includeData = pin.includeData
	}
	rec, err := q.store.GetByProject(ctx, task.Project)
	if err != nil {
		return "write_failed", "应用记录不存在"
	}
	root := q.backupRootDir()
	if root == "" {
		return "write_failed", "面板数据目录未配置"
	}
	projectDir := filepath.Join(root, rec.Project)
	if err := os.MkdirAll(projectDir, 0o700); err != nil {
		return "write_failed", "无法创建备份目录: " + err.Error()
	}
	finalPath := uniqueArchivePath(projectDir, rec.Project, q.now())
	partialPath := finalPath + ".partial"
	f, err := os.OpenFile(partialPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "write_failed", "无法创建临时归档文件: " + err.Error()
	}
	cleanupPartial := func() {
		_ = f.Close()
		_ = os.Remove(partialPath)
	}
	// panic 展开时也要关闭句柄并清理 .partial（成功后 partialPath 已改名，
	// 重复 Close/Remove 均为幂等无操作）。
	defer cleanupPartial()
	hasDB := rec.DBInstanceID != nil && rec.DBName != ""
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	// manifest.json（不含任何密码）。
	manifest := map[string]any{
		"project": rec.Project, "template": rec.TemplateID, "image": rec.Image,
		"hostPort": rec.HostPort, "domain": rec.Domain, "https": rec.HTTPS,
		"includeData": includeData, "includeDatabase": hasDB,
		"generatedAt": formatTS(q.now()),
	}
	manifestBytes, _ := json.MarshalIndent(manifest, "", "  ")
	if err := writeTarBytes(tw, "manifest.json", manifestBytes); err != nil {
		cleanupPartial()
		return "archive_failed", "写入 manifest 失败: " + err.Error()
	}
	configPath := composeFilePath(rec.Directory)
	composeBytes, rerr := os.ReadFile(configPath)
	if rerr != nil {
		cleanupPartial()
		return "write_failed", "读取编排文件失败: " + rerr.Error()
	}
	if err := writeTarBytes(tw, "compose/docker-compose.yml", composeBytes); err != nil {
		cleanupPartial()
		return "archive_failed", "写入编排文件失败: " + err.Error()
	}
	if includeData {
		if err := archiveDataDir(tw, rec.Directory, configPath); err != nil {
			cleanupPartial()
			return "write_failed", "归档数据目录失败: " + err.Error()
		}
		out.append("[data] 已归档数据目录")
	}
	dbIncluded := false
	if hasDB {
		dumper, ok := q.db.(dumpStreamer)
		if !ok {
			cleanupPartial()
			return "dump_failed", "数据库导出通道不可用"
		}
		tmpSQL := partialPath + ".sql"
		if err := dumpToTempFile(ctx, dumper, *rec.DBInstanceID, rec.DBName, tmpSQL); err != nil {
			_ = os.Remove(tmpSQL)
			cleanupPartial()
			if ctx.Err() == context.DeadlineExceeded || errors.Is(err, context.DeadlineExceeded) {
				return "timeout", "数据库导出超时"
			}
			return "dump_failed", "数据库导出失败: " + err.Error()
		}
		err := archiveFileInto(tw, tmpSQL, "database.sql")
		_ = os.Remove(tmpSQL)
		if err != nil {
			cleanupPartial()
			return "archive_failed", "写入数据库转储失败: " + err.Error()
		}
		dbIncluded = true
		out.append("[database] 已导出数据库 " + rec.DBName)
	}
	if err := tw.Close(); err != nil {
		cleanupPartial()
		return "archive_failed", "关闭归档失败: " + err.Error()
	}
	if err := gz.Close(); err != nil {
		cleanupPartial()
		return "archive_failed", "关闭压缩流失败: " + err.Error()
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(partialPath)
		return "write_failed", "关闭归档文件失败: " + err.Error()
	}
	if err := os.Chmod(partialPath, 0o600); err != nil {
		_ = os.Remove(partialPath)
		return "write_failed", err.Error()
	}
	if err := os.Rename(partialPath, finalPath); err != nil {
		_ = os.Remove(partialPath)
		return "write_failed", "重命名归档文件失败: " + err.Error()
	}
	st, serr := os.Stat(finalPath)
	if serr != nil {
		_ = os.Remove(finalPath)
		return "write_failed", "读取归档文件失败: " + serr.Error()
	}
	pin, _ := q.loadBackupPin(task.ID)
	pin.done = true
	pin.filePath = finalPath
	pin.sizeBytes = st.Size()
	pin.hasData = includeData
	pin.hasDatabase = dbIncluded
	q.taskPins.Store(task.ID, pin)
	out.append("[archive] " + filepath.Base(finalPath))
	return "", ""
}

func (q *QuickDeploy) loadBackupPin(taskID int64) (backupPin, bool) {
	v, ok := q.taskPins.Load(taskID)
	if !ok {
		return backupPin{}, false
	}
	pin, ok := v.(backupPin)
	return pin, ok
}

// finishDeployTask 需要读取已写入的 FilePath 与 has_data/has_database：成功时
// 用 GetByID 取回后原样重写（幂等）。
func (q *QuickDeploy) rotateBackups(ctx context.Context, project string) error {
	rows, err := q.store.DeployBackup().ListSucceeded(ctx, project)
	if err != nil {
		return err
	}
	if len(rows) <= BackupKeep {
		return nil
	}
	for _, old := range rows[BackupKeep:] {
		if old.FilePath != nil {
			if rerr := os.Remove(*old.FilePath); rerr != nil && !os.IsNotExist(rerr) {
				logWarn(ctx, "remove old backup file failed", "backup", old.ID, "err", rerr)
				continue // 文件删不掉则保留记录，避免记录消失后文件失控
			}
		}
		if derr := q.store.DeployBackup().Delete(ctx, old.ID); derr != nil && !errors.Is(derr, storequick.ErrBackupNotFound) {
			return derr
		}
	}
	return nil
}

// ensureBackupRoot 备份根目录 {面板数据目录}/app-backups/ 可写探测。
func (q *QuickDeploy) ensureBackupRoot() error {
	root := q.backupRootDir()
	if root == "" {
		return errors.New("panel data dir unavailable")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return err
	}
	probe, err := os.CreateTemp(root, ".probe-*")
	if err != nil {
		return err
	}
	name := probe.Name()
	_ = probe.Close()
	_ = os.Remove(name)
	return nil
}

func (q *QuickDeploy) backupRootDir() string {
	if q.panelDataDir == "" {
		return ""
	}
	return filepath.Join(q.panelDataDir, BackupDirName)
}

// uniqueArchivePath 生成 {project}-{yyyyMMdd-HHmmss}.tar.gz；同秒冲突时追加 -2/-3 后缀。
func uniqueArchivePath(dir, project string, now time.Time) string {
	base := fmt.Sprintf("%s-%s", project, now.UTC().Format("20060102-150405"))
	candidate := filepath.Join(dir, base+".tar.gz")
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate
	}
	for i := 2; i < 1000; i++ {
		c := filepath.Join(dir, fmt.Sprintf("%s-%d.tar.gz", base, i))
		if _, err := os.Stat(c); os.IsNotExist(err) {
			return c
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%d.tar.gz", base, time.Now().UnixNano()))
}

// writeTarBytes 写入单文件 tar 条目。
func writeTarBytes(tw *tar.Writer, name string, data []byte) error {
	hdr := &tar.Header{Name: name, Mode: 0o600, Size: int64(len(data)), ModTime: time.Now().UTC()}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err := tw.Write(data)
	return err
}

// archiveFileInto 将宿主文件内容写入 tar 条目（流式）。
func archiveFileInto(tw *tar.Writer, src, name string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	hdr := &tar.Header{Name: name, Mode: 0o600, Size: st.Size(), ModTime: st.ModTime().UTC()}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err = io.Copy(tw, f)
	return err
}

// archiveDataDir 归档安装目录内除编排文件外的全部内容（写入 data/ 前缀）。
func archiveDataDir(tw *tar.Writer, dir, configPath string) error {
	configAbs := filepath.Clean(configPath)
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if filepath.Clean(path) == filepath.Clean(dir) {
			return nil
		}
		if filepath.Clean(path) == configAbs {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil // 不跟随/不打包符号链接（避免越界读取宿主机文件）
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		name := "data/" + filepath.ToSlash(rel)
		info, herr := d.Info()
		if herr != nil {
			return herr
		}
		if d.IsDir() {
			hdr := &tar.Header{Name: name + "/", Mode: 0o755, Typeflag: tar.TypeDir, ModTime: info.ModTime().UTC()}
			return tw.WriteHeader(hdr)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = name
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, cerr := io.Copy(tw, f)
		closeErr := f.Close()
		if cerr != nil {
			return cerr
		}
		return closeErr
	})
}

// dumpToTempFile 经 DumpStream 将数据库转储写入临时文件（tar 需要已知大小）。
func dumpToTempFile(ctx context.Context, dumper dumpStreamer, instanceID int64, database, path string) error {
	stream, err := dumper.DumpStream(ctx, instanceID, database)
	if err != nil {
		return err
	}
	defer stream.Close()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, stream); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

// Backups GET /app/deploy/backups（两角色）：created_at 倒序；fileName 不含绝对路径。
func (q *QuickDeploy) Backups(ctx context.Context, project string) (*BackupListData, error) {
	out := &BackupListData{Items: []BackupItem{}, GeneratedAt: formatTS(q.now())}
	if q.store == nil {
		return out, nil
	}
	rows, err := q.store.DeployBackup().List(ctx, strings.TrimSpace(project))
	if err != nil {
		return nil, err
	}
	for _, b := range rows {
		out.Items = append(out.Items, backupItemOf(b))
	}
	return out, nil
}

func backupItemOf(b storequick.DeployBackup) BackupItem {
	fileName := ""
	if b.FilePath != nil {
		fileName = filepath.Base(*b.FilePath)
	}
	return BackupItem{
		ID: b.ID, Project: b.Project, TaskID: b.TaskID, FileName: fileName,
		SizeBytes: b.SizeBytes, HasData: b.HasData, HasDatabase: b.HasDatabase,
		Status: b.Status, CreatedBy: b.CreatedBy, CreatedAt: formatTS(b.CreatedAt),
	}
}

// BackupDownload GET /app/deploy/backup-download（仅管理员；不写审计）：
// 记录不存在 / 未成功 / 归档文件缺失 → QD_017 data.backupId。
func (q *QuickDeploy) BackupDownload(ctx context.Context, backupID int64) (path, fileName string, err error) {
	notFound := func() *errcode.Error {
		return errcode.ErrQuickDeployBackupNotFound.WithData(map[string]any{"backupId": backupID})
	}
	if q.store == nil {
		return "", "", notFound()
	}
	b, gerr := q.store.DeployBackup().GetByID(ctx, backupID)
	if gerr != nil {
		if errors.Is(gerr, storequick.ErrBackupNotFound) {
			return "", "", notFound()
		}
		return "", "", gerr
	}
	if b.Status != BackupStatusSucceeded || b.FilePath == nil {
		return "", "", notFound()
	}
	info, serr := os.Stat(*b.FilePath)
	if serr != nil || info.IsDir() {
		return "", "", notFound()
	}
	return *b.FilePath, filepath.Base(*b.FilePath), nil
}

// BackupDelete POST /app/deploy/backup-delete：先删归档文件（不存在视为已清理）
// 再删记录 → 审计。
func (q *QuickDeploy) BackupDelete(ctx context.Context, actor *authsvc.Identity, backupID int64) (*BackupDeleteData, error) {
	notFound := func() *errcode.Error {
		return errcode.ErrQuickDeployBackupNotFound.WithData(map[string]any{"backupId": backupID})
	}
	if q.store == nil {
		return nil, notFound()
	}
	b, gerr := q.store.DeployBackup().GetByID(ctx, backupID)
	if gerr != nil {
		if errors.Is(gerr, storequick.ErrBackupNotFound) {
			return nil, notFound()
		}
		return nil, gerr
	}
	if b.FilePath != nil {
		if rerr := os.Remove(*b.FilePath); rerr != nil && !os.IsNotExist(rerr) {
			return nil, errReason(errcode.ErrQuickDeployAppBackupFailed,
				i18n.T(ctx, "删除备份归档文件失败", "Failed to delete the backup archive")+": "+clipText(rerr.Error(), 120))
		}
	}
	if derr := q.store.DeployBackup().Delete(ctx, backupID); derr != nil {
		if errors.Is(derr, storequick.ErrBackupNotFound) {
			return nil, notFound()
		}
		return nil, derr
	}
	q.recordAudit(ctx, actor, AuditActionBackupDeleted, b.Project,
		map[string]any{"project": b.Project, "backupId": backupID}, audit.ResultSuccess, "")
	return &BackupDeleteData{BackupID: backupID, Deleted: true}, nil
}

// TaskList GET /app/deploy/task-list（两角色；created_at 倒序，最多 100 条）。
func (q *QuickDeploy) TaskList(ctx context.Context, project, action, status string, page, pageSize int) (*DeployTaskListData, error) {
	if action != "" && action != DeployTaskActionUpgrade && action != DeployTaskActionBackup {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"action", "action 筛选值非法（upgrade|backup）", "Invalid action filter (upgrade|backup)"))
	}
	switch status {
	case "", DeployTaskPending, DeployTaskRunning, DeployTaskSucceeded, DeployTaskFailed:
	default:
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"status", "status 筛选值非法（pending|running|succeeded|failed）",
			"Invalid status filter (pending|running|succeeded|failed)"))
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 100 {
		pageSize = 100
	}
	out := &DeployTaskListData{Items: []DeployTaskItem{}, Total: 0}
	if q.store == nil {
		return out, nil
	}
	rows, total, err := q.store.DeployTask().List(ctx, strings.TrimSpace(project), action, status,
		pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	for _, t := range rows {
		out.Items = append(out.Items, deployTaskItemOf(t))
	}
	out.Total = total
	return out, nil
}

// TaskDetail GET /app/deploy/task-detail（两角色；不存在 → APP_008 data.kind=deploy）。
func (q *QuickDeploy) TaskDetail(ctx context.Context, taskID int64) (*DeployTaskDetailData, error) {
	notFound := func() *errcode.Error {
		return errcode.ErrAppTaskNotFound.WithData(map[string]any{"kind": "deploy"})
	}
	if q.store == nil {
		return nil, notFound()
	}
	t, err := q.store.DeployTask().GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, storequick.ErrTaskNotFound) {
			return nil, notFound()
		}
		return nil, err
	}
	out := &DeployTaskDetailData{DeployTaskItem: deployTaskItemOf(t), OutputTail: t.OutputTail}
	if b, berr := q.store.DeployBackup().GetByTaskID(ctx, taskID); berr == nil {
		ref := &BackupRef{BackupID: b.ID, SizeBytes: b.SizeBytes}
		if b.FilePath != nil {
			ref.FileName = filepath.Base(*b.FilePath)
		}
		out.Backup = ref
	}
	return out, nil
}

func deployTaskItemOf(t storequick.DeployTask) DeployTaskItem {
	item := DeployTaskItem{
		ID: t.ID, Project: t.Project, Action: t.Action, Status: t.Status,
		RequestedBy: t.RequestedBy, CreatedAt: formatTS(t.CreatedAt),
		StartedAt: timePtrString(t.StartedAt), FinishedAt: timePtrString(t.FinishedAt),
		ErrorCode: t.ErrorCode, Reason: t.Reason,
	}
	if t.StartedAt != nil && t.FinishedAt != nil {
		ms := t.FinishedAt.Sub(*t.StartedAt).Milliseconds()
		if ms < 0 {
			ms = 0
		}
		item.DurationMs = &ms
	}
	return item
}

func timePtrString(t *time.Time) *string {
	if t == nil {
		return nil
	}
	v := formatTS(*t)
	return &v
}

// RecoverInFlight 启动恢复：running 与遗留 pending 任务一并置 failed（reason=
// 面板重启中断，error_code 按 action 记 QD_019 / QD_020）；running 备份记录置
// failed；清理遗留 .partial 临时文件。worker 不续跑。
func (q *QuickDeploy) RecoverInFlight(ctx context.Context) {
	if q.store == nil {
		return
	}
	const reason = "面板重启中断"
	tx, err := q.store.BeginTx(ctx)
	if err != nil {
		logWarn(ctx, "recover in-flight tx failed", "err", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	n1, e1 := tx.DeployTask().FailInFlight(ctx, DeployTaskActionUpgrade,
		errcode.ErrQuickDeployAppUpgradeFailed.Symbol(), reason)
	n2, e2 := tx.DeployTask().FailInFlight(ctx, DeployTaskActionBackup,
		errcode.ErrQuickDeployAppBackupFailed.Symbol(), reason)
	nb, e3 := tx.DeployBackup().FailRunningAll(ctx)
	if e1 != nil || e2 != nil || e3 != nil {
		logWarn(ctx, "recover in-flight failed", "err1", e1, "err2", e2, "err3", e3)
		return
	}
	if err := tx.Commit(); err != nil {
		logWarn(ctx, "recover in-flight commit failed", "err", err)
		return
	}
	if n1+n2+nb > 0 {
		logWarn(ctx, "recovered in-flight deploy tasks after restart",
			"upgrade", n1, "backup", n2, "backups", nb)
	}
	q.cleanupPartialArchives(ctx)
}

func (q *QuickDeploy) cleanupPartialArchives(ctx context.Context) {
	root := q.backupRootDir()
	if root == "" {
		return
	}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), ".partial") || strings.HasSuffix(d.Name(), ".partial.sql") {
			if rerr := os.Remove(path); rerr != nil && !os.IsNotExist(rerr) {
				logWarn(ctx, "cleanup partial archive failed", "file", path, "err", rerr)
			}
		}
		return nil
	})
}
