package envmgmt

import (
	"context"
	"testing"
)

// TestPackageTaskLifecycle 包任务四态生命周期（SQL #10/#13/#15/#16/#17）与目标
// 版本落台账（D-31）。
func TestPackageTaskLifecycle(t *testing.T) {
	s := openTestDB(t)
	ctx := context.Background()
	id, err := s.PackageTask().Create(ctx, PackageTask{
		EnvType: EnvNode, Manager: ManagerNpm, Action: ActionUpgrade,
		PackageNames: []string{"typescript"}, Version: "5.6.3", RequestedBy: "admin",
	})
	if err != nil || id == 0 {
		t.Fatalf("create: id=%d err=%v", id, err)
	}
	got, err := s.PackageTask().GetByID(ctx, id)
	if err != nil || got.Status != TaskPending || len(got.PackageNames) != 1 ||
		got.PackageNames[0] != "typescript" || got.Version != "5.6.3" {
		t.Fatalf("get: %+v err=%v（want pending / 包名 / 目标版本）", got, err)
	}
	if err := s.PackageTask().MarkRunning(ctx, id); err != nil {
		t.Fatalf("mark running: %v", err)
	}
	if err := s.PackageTask().AppendOutput(ctx, id, "[version] 5.6.3\nadded 1 package"); err != nil {
		t.Fatalf("append: %v", err)
	}
	e := "exit status 1"
	if err := s.PackageTask().Finish(ctx, id, TaskFailed, &e); err != nil {
		t.Fatalf("finish: %v", err)
	}
	got, _ = s.PackageTask().GetByID(ctx, id)
	if got.Status != TaskFailed || got.Error == nil || *got.Error != e || got.OutputTail == "" ||
		got.StartedAt == nil || got.FinishedAt == nil {
		t.Fatalf("终态行异常: %+v", got)
	}
	// 未指定版本：空串落库（非 NULL），读回为空串。
	id2, _ := s.PackageTask().Create(ctx, PackageTask{EnvType: EnvPython, Manager: ManagerPip,
		Action: ActionUninstall, PackageNames: []string{"flask"}, RequestedBy: "admin"})
	g2, _ := s.PackageTask().GetByID(ctx, id2)
	if g2.Version != "" {
		t.Fatalf("未指定版本应为空串: %q", g2.Version)
	}
	if _, err := s.PackageTask().GetByID(ctx, 999999); err != ErrTaskNotFound {
		t.Fatalf("不存在的任务应返回 ErrTaskNotFound，实际 %v", err)
	}
}

// TestPackageTaskMutex 包级互斥按 环境+管理器 粒度（SQL #11：同环境同管理器
// 命中、不同管理器不命中）；环境级反向互斥按环境命中任一管理器（SQL #12）。
func TestPackageTaskMutex(t *testing.T) {
	s := openTestDB(t)
	ctx := context.Background()
	id, _ := s.PackageTask().Create(ctx, PackageTask{EnvType: EnvNode, Manager: ManagerNpm,
		Action: ActionInstall, PackageNames: []string{"pm2"}, RequestedBy: "admin"})
	if inflight, err := s.PackageTask().InFlight(ctx, EnvNode, ManagerNpm); err != nil || inflight == nil || inflight.ID != id {
		t.Fatalf("in-flight = %+v err=%v, want task %d", inflight, err, id)
	}
	// 不同管理器可并行（npm 与 bun 全局目录不同）。
	if inflight, err := s.PackageTask().InFlight(ctx, EnvNode, ManagerBun); err != nil || inflight != nil {
		t.Fatalf("他管理器 in-flight = %+v err=%v, want nil", inflight, err)
	}
	if inflight, err := s.PackageTask().InFlightByEnv(ctx, EnvNode); err != nil || inflight == nil || inflight.ID != id {
		t.Fatalf("in-flight by env = %+v err=%v, want task %d", inflight, err, id)
	}
	if inflight, err := s.PackageTask().InFlightByEnv(ctx, EnvPHPFPM); err != nil || inflight != nil {
		t.Fatalf("他环境 in-flight by env = %+v err=%v, want nil", inflight, err)
	}
	// 终态释放互斥。
	if err := s.PackageTask().Finish(ctx, id, TaskSucceeded, nil); err != nil {
		t.Fatalf("finish: %v", err)
	}
	if inflight, err := s.PackageTask().InFlight(ctx, EnvNode, ManagerNpm); err != nil || inflight != nil {
		t.Fatalf("终态后 in-flight = %+v err=%v, want nil", inflight, err)
	}
}

// TestPackageTaskFailRunningAll 重启恢复（SQL #18：running 与遗留 pending 一并
// 终态化，I-15）；两表互不影响。
func TestPackageTaskFailRunningAll(t *testing.T) {
	s := openTestDB(t)
	ctx := context.Background()
	p1, _ := s.PackageTask().Create(ctx, PackageTask{EnvType: EnvNode, Manager: ManagerPnpm,
		Action: ActionInstall, PackageNames: []string{"pnpm"}, RequestedBy: "admin"})
	p2, _ := s.PackageTask().Create(ctx, PackageTask{EnvType: EnvPHPFPM, Manager: ManagerDistro,
		Action: ActionUninstall, PackageNames: []string{"php8.3-curl"}, RequestedBy: "admin"})
	_ = s.PackageTask().MarkRunning(ctx, p1)
	e1, _ := s.Task().Create(ctx, Task{EnvType: EnvNginx, Action: ActionInstall, RequestedBy: "admin"})

	n, err := s.PackageTask().FailRunningAll(ctx, "面板重启中断")
	if err != nil || n != 2 {
		t.Fatalf("fail running all: n=%d err=%v, want 2", n, err)
	}
	for _, id := range []int64{p1, p2} {
		g, _ := s.PackageTask().GetByID(ctx, id)
		if g.Status != TaskFailed || g.Error == nil || *g.Error != "面板重启中断" {
			t.Fatalf("恢复行异常: %+v", g)
		}
	}
	// 包任务恢复不动环境任务表。
	g, _ := s.Task().GetByID(ctx, e1)
	if g.Status != TaskPending {
		t.Fatalf("环境任务被包任务恢复误伤: %+v", g)
	}
}

// TestPackageTaskListFilter 包任务清单筛选分页（SQL #14）。
func TestPackageTaskListFilter(t *testing.T) {
	s := openTestDB(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		s.PackageTask().Create(ctx, PackageTask{EnvType: EnvPython, Manager: ManagerPip,
			Action: ActionInstall, PackageNames: []string{"flask"}, RequestedBy: "admin"})
	}
	s.PackageTask().Create(ctx, PackageTask{EnvType: EnvNode, Manager: ManagerNpm,
		Action: ActionUninstall, PackageNames: []string{"a", "b"}, RequestedBy: "admin"})
	rows, total, err := s.PackageTask().List(ctx, EnvPython, ManagerPip, TaskPending, 10, 0)
	if err != nil || total != 3 || len(rows) != 3 {
		t.Fatalf("filtered: rows=%d total=%d err=%v, want 3/3", len(rows), total, err)
	}
	rows, total, err = s.PackageTask().List(ctx, "", "", "", 2, 0)
	if err != nil || total != 4 || len(rows) != 2 {
		t.Fatalf("paged: rows=%d total=%d err=%v, want 2/4", len(rows), total, err)
	}
	// created_at 倒序：最新创建（uninstall）在前。
	rows, _, _ = s.PackageTask().List(ctx, "", "", "", 10, 0)
	if rows[0].Action != ActionUninstall || len(rows[0].PackageNames) != 2 {
		t.Fatalf("倒序首行异常: %+v", rows[0])
	}
}

// TestPackageTaskCheckConstraints 迁移 027 CHECK 兜底：env_type 仅支持包管理的
// 三环境、manager 五值、action 三值（R-14 数据库层兜底）。
func TestPackageTaskCheckConstraints(t *testing.T) {
	s := openTestDB(t)
	ctx := context.Background()
	ok := PackageTask{EnvType: EnvPHPFPM, Manager: ManagerDistro, Action: ActionInstall,
		PackageNames: []string{"php-redis"}, RequestedBy: "admin"}
	if _, err := s.PackageTask().Create(ctx, ok); err != nil {
		t.Fatalf("合法行应可写入: %v", err)
	}
	for name, mutate := range map[string]func(*PackageTask){
		"env_type 收窄三值": func(p *PackageTask) { p.EnvType = EnvNginx },
		"manager 五值":    func(p *PackageTask) { p.Manager = "yarn" },
		"action 三值":     func(p *PackageTask) { p.Action = "purge" },
	} {
		bad := ok
		mutate(&bad)
		if _, err := s.PackageTask().Create(ctx, bad); err == nil {
			t.Fatalf("%s：非法值应被 CHECK 拒绝", name)
		}
	}
}
