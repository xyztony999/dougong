package quickdeploy

import (
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// tasks_panic_test.go 覆盖 W-06：部署任务 worker 顶层 panic 隔离（升级/备份
// panic 后不终止进程，任务与备份记录置 failed 终态；同步与异步派发路径一致）。

type panicCompose struct{}

func (p *panicCompose) Pull(context.Context, dockerx.ComposeProjectFact) error {
	panic("compose pull boom")
}

func (p *panicCompose) Run(context.Context, dockerx.ComposeProjectFact, string) error {
	panic("unexpected compose run")
}

func (p *panicCompose) ListProjectFacts(context.Context) ([]dockerx.ComposeProjectFact, error) {
	panic("unexpected compose list")
}

func (p *panicCompose) Logs(context.Context, dockerx.ComposeProjectFact, int) ([]string, error) {
	panic("unexpected compose logs")
}

type panicDB struct{ *fakeDB }

func (p *panicDB) DumpStream(context.Context, int64, string) (io.ReadCloser, error) {
	panic("dump stream boom")
}

func TestDeployTaskPanicIsolation(t *testing.T) {
	ctx := context.Background()
	actor := testActor()

	t.Run("upgrade 同步 worker panic → failed/QD_019/panic", func(t *testing.T) {
		q, st, _, _ := newTestQuick(t, &panicCompose{}, nil, nil, WithSyncTasks())
		dir := filepath.Join(t.TempDir(), "panic-up")
		makeInstallDir(t, dir, true)
		seedApp(t, st, storequick.App{
			Project: "panic-up", TemplateID: "halo", Directory: dir, HostPort: 8090,
			CreatedBy: "admin", Image: "halohub/halo:2.19",
		})
		out, err := q.Upgrade(ctx, actor, "panic-up")
		if err != nil {
			t.Fatalf("upgrade dispatch: %v", err)
		}
		detail, derr := q.TaskDetail(ctx, out.TaskID)
		if derr != nil {
			t.Fatalf("task detail: %v", derr)
		}
		if detail.Status != DeployTaskFailed || detail.ErrorCode != "QD_019" || detail.Reason != "panic" {
			t.Fatalf("task after panic = %+v", detail.DeployTaskItem)
		}
		if detail.FinishedAt == nil {
			t.Fatalf("finishedAt missing: %+v", detail.DeployTaskItem)
		}
		if !strings.Contains(detail.OutputTail, "panic 已隔离") {
			t.Fatalf("output tail = %q", detail.OutputTail)
		}
	})

	t.Run("backup 同步 worker panic → failed/QD_020/panic + 备份记录 failed", func(t *testing.T) {
		db := &panicDB{fakeDB: &fakeDB{}}
		q, st, _, _ := newTestQuick(t, &fakeCompose{}, db, nil, WithSyncTasks())
		dir := filepath.Join(t.TempDir(), "panic-bk")
		makeInstallDir(t, dir, true)
		dbID := int64(3)
		seedApp(t, st, storequick.App{
			Project: "panic-bk", TemplateID: "wordpress", Directory: dir, HostPort: 8080,
			CreatedBy: "admin", DBInstanceID: &dbID, DBName: "qd_panic_bk",
		})
		out, err := q.Backup(ctx, actor, BackupRequest{Project: "panic-bk"})
		if err != nil {
			t.Fatalf("backup dispatch: %v", err)
		}
		detail, derr := q.TaskDetail(ctx, out.TaskID)
		if derr != nil {
			t.Fatalf("task detail: %v", derr)
		}
		if detail.Status != DeployTaskFailed || detail.ErrorCode != "QD_020" || detail.Reason != "panic" {
			t.Fatalf("task after panic = %+v", detail.DeployTaskItem)
		}
		if !strings.Contains(detail.OutputTail, "panic 已隔离") {
			t.Fatalf("output tail = %q", detail.OutputTail)
		}
		b, berr := st.DeployBackup().GetByID(ctx, out.BackupID)
		if berr != nil {
			t.Fatalf("backup record: %v", berr)
		}
		if b.Status != BackupStatusFailed {
			t.Fatalf("backup status = %q, want failed", b.Status)
		}
	})

	t.Run("upgrade 异步 goroutine worker panic 被隔离", func(t *testing.T) {
		q, st, _, _ := newTestQuick(t, &panicCompose{}, nil, nil)
		dir := filepath.Join(t.TempDir(), "panic-async")
		makeInstallDir(t, dir, true)
		seedApp(t, st, storequick.App{
			Project: "panic-async", TemplateID: "halo", Directory: dir, HostPort: 8093,
			CreatedBy: "admin", Image: "halohub/halo:2.19",
		})
		out, err := q.Upgrade(ctx, actor, "panic-async")
		if err != nil {
			t.Fatalf("upgrade dispatch: %v", err)
		}
		q.WaitTasks()
		detail, derr := q.TaskDetail(ctx, out.TaskID)
		if derr != nil {
			t.Fatalf("task detail: %v", derr)
		}
		if detail.Status != DeployTaskFailed || detail.ErrorCode != "QD_019" || detail.Reason != "panic" {
			t.Fatalf("async task after panic = %+v", detail.DeployTaskItem)
		}
	})
}
