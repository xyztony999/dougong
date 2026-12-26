package envmgmt

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// ---- v0.7 增量测试替身（零 runner 实况依赖——CI 纪律；apt/systemd 实联归
// Linux 冒烟。fakeSysd 复刻真实网关行为：Job 正常终态 done → Succeeded:true）----

type fakeSysd struct {
	detail      sysd.UnitDetail
	getErr      error
	startRes    sysd.JobResult
	stopRes     sysd.JobResult
	restartRes  sysd.JobResult
	startErr    error
	stopErr     error
	restartErr  error
	enableErr   error
	disableErr  error
	restarts    []string
	listUnitsFn func() ([]sysd.UnitSnapshot, error)
}

func newFakeSysd() *fakeSysd {
	return &fakeSysd{detail: sysd.UnitDetail{Name: "nginx.service", LoadState: "loaded", ActiveState: "active"}}
}

func (f *fakeSysd) GetUnit(_ context.Context, _ string) (sysd.UnitDetail, error) {
	return f.detail, f.getErr
}
func (f *fakeSysd) ListUnits(_ context.Context) ([]sysd.UnitSnapshot, error) {
	if f.listUnitsFn != nil {
		return f.listUnitsFn()
	}
	return nil, errors.New("list units unavailable")
}
func (f *fakeSysd) StartUnit(_ context.Context, n string) (sysd.JobResult, error) {
	if f.startErr != nil {
		return sysd.JobResult{}, f.startErr
	}
	if f.startRes.Succeeded || f.startRes.Reason != "" {
		return f.startRes, nil
	}
	return sysd.JobResult{Succeeded: true, Reason: "done"}, nil
}
func (f *fakeSysd) StopUnit(_ context.Context, n string) (sysd.JobResult, error) {
	if f.stopErr != nil {
		return sysd.JobResult{}, f.stopErr
	}
	if f.stopRes.Succeeded || f.stopRes.Reason != "" {
		return f.stopRes, nil
	}
	return sysd.JobResult{Succeeded: true, Reason: "done"}, nil
}
func (f *fakeSysd) RestartUnit(_ context.Context, n string) (sysd.JobResult, error) {
	f.restarts = append(f.restarts, n)
	if f.restartErr != nil {
		return sysd.JobResult{}, f.restartErr
	}
	if f.restartRes.Succeeded || f.restartRes.Reason != "" {
		return f.restartRes, nil
	}
	return sysd.JobResult{Succeeded: true, Reason: "done"}, nil
}
func (f *fakeSysd) EnableUnit(_ context.Context, _ string) error  { return f.enableErr }
func (f *fakeSysd) DisableUnit(_ context.Context, _ string) error { return f.disableErr }

// newV07Service 组装被测服务：apt 通道可用（注入探测），dpkg-query 报已装。
func newV07Service(t *testing.T, sysdGw SysdGateway, cfs *ConfigFS) *Service {
	t.Helper()
	pack := envpack.NewGatewayWithRunners(
		func(name string) (string, error) {
			if name == "apt" || name == "dpkg" || name == "apt-get" {
				return "/usr/bin/" + name, nil
			}
			return "", errors.New("not found: " + name)
		},
		func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			if name == "dpkg-query" {
				return "install ok installed 1.24.0", nil
			}
			return "", errors.New("unexpected command: " + name + " " + strings.Join(args, " "))
		},
	)
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return New(pack, sysdGw, storeenv.New(db), Options{ConfigFS: cfs, Clock: testClockV07()})
}

func v07Actor() *authsvc.Identity {
	return &authsvc.Identity{UserID: 1, Username: "admin", Role: authsvc.RoleAdmin}
}

// envErrOf 从 service 返回的错误提取业务错误（errors.As 提取 *errcode.Error）。
func envErrOf(t *testing.T, err error) (*errcode.Error, map[string]any) {
	t.Helper()
	if err == nil {
		t.Fatal("期望错误，得到 nil")
	}
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("非业务错误: %v", err)
	}
	data, _ := ec.Data().(map[string]any)
	return ec, data
}

// TestServiceOpJobFailureReturnsEnv006（W-05 先红后绿）：systemd Job 非 done
// 终态时网关返回 Succeeded=false 且 err=nil——服务操作必须把它当失败（ENV_006
// data.reason 取 Reason），不得回 ok。
func TestServiceOpJobFailureReturnsEnv006(t *testing.T) {
	fsys := newFakeSysd()
	fsys.restartRes = sysd.JobResult{Succeeded: false, Reason: "exit-code"}
	s := newV07Service(t, fsys, nil)
	_, err := s.ServiceOp(context.Background(), v07Actor(), storeenv.EnvNginx, "restart")
	ec, data := envErrOf(t, err)
	if ec.Symbol() != "ENV_006" {
		t.Fatalf("错误码 = %s, want ENV_006", ec.Symbol())
	}
	if reason, _ := data["reason"].(string); reason != "exit-code" {
		t.Fatalf("data.reason = %q, want systemd 的 Reason=exit-code", reason)
	}
}

// TestServiceOpJobTimeoutReturnsEnv006：等待 Job 终态超时（ErrJobTimeout）同码
// ENV_006，reason 为固定可读文案（D-09 v1.8）。
func TestServiceOpJobTimeoutReturnsEnv006(t *testing.T) {
	fsys := newFakeSysd()
	fsys.restartErr = sysd.ErrJobTimeout
	s := newV07Service(t, fsys, nil)
	_, err := s.ServiceOp(context.Background(), v07Actor(), storeenv.EnvNginx, "restart")
	ec, data := envErrOf(t, err)
	if ec.Symbol() != "ENV_006" {
		t.Fatalf("错误码 = %s, want ENV_006", ec.Symbol())
	}
	if reason, _ := data["reason"].(string); !strings.Contains(reason, "超时") {
		t.Fatalf("data.reason = %q, want 提示超时", reason)
	}
}

// TestServiceOpStartStopJobFailure：start/stop 同样受 JobResult 检查覆盖。
func TestServiceOpStartStopJobFailure(t *testing.T) {
	fsys := newFakeSysd()
	fsys.startRes = sysd.JobResult{Succeeded: false, Reason: "timeout"}
	fsys.stopRes = sysd.JobResult{Succeeded: false, Reason: "skipped"}
	s := newV07Service(t, fsys, nil)
	for _, tc := range []struct{ op, reason string }{{"start", "timeout"}, {"stop", "skipped"}} {
		_, err := s.ServiceOp(context.Background(), v07Actor(), storeenv.EnvNginx, tc.op)
		_, data := envErrOf(t, err)
		if reason, _ := data["reason"].(string); reason != tc.reason {
			t.Fatalf("%s：data.reason = %q, want %q", tc.op, reason, tc.reason)
		}
	}
}

// TestServiceOpSuccessStillOk：Job 正常 done 时操作成功语义不变（防修过头）。
func TestServiceOpSuccessStillOk(t *testing.T) {
	s := newV07Service(t, newFakeSysd(), nil)
	data, err := s.ServiceOp(context.Background(), v07Actor(), storeenv.EnvNginx, "restart")
	if err != nil {
		t.Fatalf("正常 Job 不应报错: %v", err)
	}
	if data.Unit != "nginx.service" {
		t.Fatalf("unit = %q", data.Unit)
	}
}

// ---- D-25 apply 生效结果回报（配合 config_test.go 既有 ConfigFS 注入基座）----

func testClockV07() func() time.Time {
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	return func() time.Time { return base }
}
