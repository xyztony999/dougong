// cli_update.go 是在线更新相关的两条非 HTTP CLI 入口（api-panel-core.md v3.8
// D-P34 / 4.1.4 CLI 入口；Gate 1 订正 I-07：两处独立入口 main.go 白名单与
// cli.go runCLI switch 均已登记）：
//   - `dougong migrations-list`：只读输出内嵌迁移清单（每行 "{id}\t{kind}"），供
//     更新安装包的可执行性预检（D-P30）——目标版本二进制的输出被取回归档为
//     回滚安全判定（D-P31）的输入；
//   - `dougong update-guard`：安装守护（由 systemd-run 独立临时单元运行上一版
//     二进制的该子命令，D-P32③④）；经 CLI 通道直写 SQLite 审计（source=system）。
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/config"
	"github.com/dougong/dougong/backend/internal/service/audit"
	auditsvc "github.com/dougong/dougong/backend/internal/service/audit"
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// cliMigrationsList `dougong migrations-list`（只读；D-P30/D-P31/D-P34）：逐行
// 输出内嵌迁移文件名（`NNN_*.sql`，按文件名序），第二列为机械判定的顶层语句
// 类型（create_table / add_column / create_index / create_view / additive /
// other——面板据此对目标版本新增迁移做回滚安全判定 PANEL_025）。不读配置、不
// 访问数据库；多余参数不校验（沿 CLI 表约定）。
func cliMigrationsList(env cliEnv, _ []string) int {
	migs, err := store.Migrations()
	if err != nil {
		fmt.Fprintf(env.stdout, "读取内嵌迁移清单失败: %v\n", err)
		return cliExitFail
	}
	for _, m := range migs {
		fmt.Fprintf(env.stdout, "%s.sql\t%s\n", m.ID, store.ClassifyMigration(m.SQL))
	}
	return cliExitOK
}

// cliUpdateGuard `dougong update-guard`（守护；不面向人工操作）：读取数据目录
// update/install.marker，宽限期后 systemctl restart dougong，轮询健康标记；
// 超时或服务 failed 即自动回滚（换回上一版、标记上一版不可用、审计
// panel_update_auto_rolled_back source=system）。
func cliUpdateGuard(ctx context.Context, env cliEnv, args []string) int {
	if len(args) > 0 {
		fmt.Fprintf(env.stdout, "AUTH_012: 参数错误 — update-guard 不接受额外参数\n")
		return cliExitUsage
	}
	cfg, err := config.Load(env.configPath)
	if err != nil {
		fmt.Fprintf(env.stdout, "读取配置失败: %v\n", err)
		return cliExitFail
	}
	cfg.DBPath = config.ResolveDBPath(env.configPath, cfg.DBPath)
	dataDir := filepath.Dir(cfg.DBPath)
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(env.stdout, "无法定位当前可执行文件: %v\n", err)
		return cliExitFail
	}
	if resolved, rerr := filepath.EvalSymlinks(exe); rerr == nil && resolved != "" {
		exe = resolved
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		fmt.Fprintf(env.stdout, "打开数据库失败: %v\n", err)
		return cliExitFail
	}
	defer func() { _ = db.Close() }()
	auditSvc := auditsvc.New(storeauth.NewAuditRepo(db), time.Now)
	opts := panelsvc.UpdateGuardOptions{
		DataDir:     dataDir,
		InstallPath: exe,
		Systemctl: func(ctx context.Context, args ...string) error {
			sctx, cancel := context.WithTimeout(ctx, cliSystemctlTimeout)
			defer cancel()
			res := env.systemctl(sctx, args...)
			if res.Err != nil {
				return res.Err
			}
			if res.ExitCode != 0 {
				return fmt.Errorf("systemctl %s 退出码 %d: %s", strings.Join(args, " "), res.ExitCode, strings.TrimSpace(res.Stderr))
			}
			return nil
		},
		IsFailed: func(ctx context.Context) bool {
			sctx, cancel := context.WithTimeout(ctx, cliSystemctlTimeout)
			defer cancel()
			res := env.systemctl(sctx, "is-failed", cliUnitName)
			return strings.TrimSpace(res.Stdout) == "failed"
		},
		RecordAudit: func(ctx context.Context, action string, detail map[string]any) error {
			return auditSvc.Record(ctx, auditEntryForGuard(action, detail))
		},
		Now: time.Now,
	}
	opts.Logf = func(format string, args ...any) {
		fmt.Fprintf(env.stdout, format+"\n", args...)
	}
	if err := panelsvc.RunUpdateGuard(ctx, opts); err != nil {
		fmt.Fprintf(env.stdout, "update-guard: %v\n", err)
		if errors.Is(err, panelsvc.ErrUpdateGuardNoMarker) {
			return cliExitUsage // 安装标记缺失 → 退出码 2（D-P34 CLI 表）
		}
		return cliExitFail
	}
	fmt.Fprintln(env.stdout, "update-guard: done")
	return cliExitOK
}

// auditEntryForGuard 守护进程的自动回滚审计（source=system，object_type=panel_update）。
func auditEntryForGuard(action string, detail map[string]any) audit.Entry {
	return audit.Entry{
		ActorName: "system", Category: auditsvc.CategoryChange, Action: action,
		ObjectType: panelsvc.ObjectTypePanelUpdate, ObjectID: panelsvc.SingletonObjectID,
		Detail: detail, Result: auditsvc.ResultSuccess, Source: auditsvc.SourceSystem,
	}
}
