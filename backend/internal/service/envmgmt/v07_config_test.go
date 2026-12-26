package envmgmt

import (
	"context"
	"errors"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// ---- D-25 apply 生效结果回报 ----

// TestApplySkippedWhenServiceNotRunning（D-25 ①）：服务未运行保存 → 不生效、
// 不因保存而启动服务、code=0、文件已保存（不回滚）。
func TestApplySkippedWhenServiceNotRunning(t *testing.T) {
	files := map[string]string{"/etc/nginx/nginx.conf": "worker_processes auto;\n"}
	fsys := newFakeSysd()
	fsys.detail = sysd.UnitDetail{Name: "nginx.service", LoadState: "loaded", ActiveState: "inactive"}
	s := newV07Service(t, fsys, &ConfigFS{
		Exists:    func(p string) bool { return p == "/etc/nginx/nginx.conf" },
		ReadFile:  func(p string) ([]byte, error) { return []byte(files[p]), nil },
		WriteFile: func(p string, b []byte, _ fs.FileMode) error { files[p] = string(b); return nil },
		LookPath:  func(name string) (string, error) { return "/usr/sbin/" + name, nil },
		Run: func(_ context.Context, name string, args []string) (string, error) {
			return "", nil
		},
		FileSize: func(p string) (int64, error) { return int64(len(files[p])), nil },
	})
	data, err := s.ConfigFileSave(context.Background(), v07Actor(), storeenv.EnvNginx, "main", "worker_processes 4;\n")
	if err != nil {
		t.Fatalf("保存成功恒 code=0: %v", err)
	}
	if data.Apply.Outcome != "skipped" {
		t.Fatalf("outcome = %q, want skipped（服务未运行不生效）", data.Apply.Outcome)
	}
	if data.Apply.Reason == nil || !strings.Contains(*data.Apply.Reason, "未运行") {
		t.Fatalf("reason = %v, want 说明服务未运行", data.Apply.Reason)
	}
	if data.Apply.Action != nil {
		t.Fatalf("skipped 时 action 应为 null, got %q", *data.Apply.Action)
	}
	if !strings.Contains(files["/etc/nginx/nginx.conf"], "worker_processes 4;") {
		t.Fatal("生效 skipped 不应回滚已保存的文件")
	}
	if len(fsys.restarts) != 0 {
		t.Fatal("服务未运行时不得因保存而重启服务")
	}
}

// TestApplyNginxReloadFailureNoRestartFallback（D-25 ②）：nginx 运行中保存 →
// nginx -s reload 失败 → apply.outcome=failed、action=reload、reason=命令输出，
// 不得自动回退 RestartUnit（v0.6.0 实况缺陷），文件不回滚。
func TestApplyNginxReloadFailureNoRestartFallback(t *testing.T) {
	files := map[string]string{"/etc/nginx/nginx.conf": "worker_processes auto;\n"}
	fsys := newFakeSysd() // ActiveState=active（默认）
	reloadCalls := 0
	s := newV07Service(t, fsys, &ConfigFS{
		Exists:    func(p string) bool { return p == "/etc/nginx/nginx.conf" },
		ReadFile:  func(p string) ([]byte, error) { return []byte(files[p]), nil },
		WriteFile: func(p string, b []byte, _ fs.FileMode) error { files[p] = string(b); return nil },
		LookPath:  func(name string) (string, error) { return "/usr/sbin/" + name, nil },
		Run: func(_ context.Context, name string, args []string) (string, error) {
			if strings.HasSuffix(name, "nginx") && len(args) > 0 && args[0] == "-s" {
				reloadCalls++
				return "nginx: [emerg] bind() failed", errors.New("exit status 1")
			}
			return "", nil
		},
		FileSize: func(p string) (int64, error) { return int64(len(files[p])), nil },
	})
	data, err := s.ConfigFileSave(context.Background(), v07Actor(), storeenv.EnvNginx, "main", "worker_processes 4;\n")
	if err != nil {
		t.Fatalf("生效失败仍应 code=0: %v", err)
	}
	if data.Apply.Outcome != "failed" {
		t.Fatalf("outcome = %q, want failed", data.Apply.Outcome)
	}
	if data.Apply.Action == nil || *data.Apply.Action != "reload" {
		t.Fatalf("action = %v, want reload", data.Apply.Action)
	}
	if data.Apply.Reason == nil || !strings.Contains(*data.Apply.Reason, "bind() failed") {
		t.Fatalf("reason = %v, want 命令输出原因", data.Apply.Reason)
	}
	if reloadCalls != 1 {
		t.Fatalf("reload 次数 = %d, want 1（只生效一次）", reloadCalls)
	}
	if len(fsys.restarts) != 0 {
		t.Fatal("nginx 重载失败不得自动回退为重启服务")
	}
}

// TestApplyRestartJobFailureReported（D-25 ③）：非 nginx 环境（Redis）保存 →
// RestartUnit Job Succeeded=false → apply.outcome=failed、reason 取 Reason。
func TestApplyRestartJobFailureReported(t *testing.T) {
	files := map[string]string{"/etc/redis/redis.conf": "port 6379\n"}
	fsys := newFakeSysd()
	fsys.detail = sysd.UnitDetail{Name: "redis-server.service", LoadState: "loaded", ActiveState: "active"}
	fsys.restartRes = sysd.JobResult{Succeeded: false, Reason: "exit-code"}
	s := newV07Service(t, fsys, &ConfigFS{
		Exists:    func(p string) bool { return p == "/etc/redis/redis.conf" },
		ReadFile:  func(p string) ([]byte, error) { return []byte(files[p]), nil },
		WriteFile: func(p string, b []byte, _ fs.FileMode) error { files[p] = string(b); return nil },
		FileSize:  func(p string) (int64, error) { return int64(len(files[p])), nil },
	})
	data, err := s.SettingsSave(context.Background(), v07Actor(), storeenv.EnvRedis,
		map[string]string{"port": "6380"})
	if err != nil {
		t.Fatalf("生效失败仍应 code=0: %v", err)
	}
	if data.Apply.Outcome != "failed" {
		t.Fatalf("outcome = %q, want failed", data.Apply.Outcome)
	}
	if data.Apply.Action == nil || *data.Apply.Action != "restart" {
		t.Fatalf("action = %v, want restart", data.Apply.Action)
	}
	if data.Apply.Reason == nil || !strings.Contains(*data.Apply.Reason, "exit-code") {
		t.Fatalf("reason = %v, want 含 Job Reason", data.Apply.Reason)
	}
	if data.Apply.Unit == nil || *data.Apply.Unit != "redis-server.service" {
		t.Fatalf("unit = %v, want redis-server.service", data.Apply.Unit)
	}
}

// TestApplyRestartApplied（D-25 ③ 正向）：Redis 运行中保存 → RestartUnit 成功
// → applied / restart、reason=null。
func TestApplyRestartApplied(t *testing.T) {
	files := map[string]string{"/etc/redis/redis.conf": "port 6379\n"}
	fsys := newFakeSysd()
	fsys.detail = sysd.UnitDetail{Name: "redis-server.service", LoadState: "loaded", ActiveState: "active"}
	s := newV07Service(t, fsys, &ConfigFS{
		Exists:    func(p string) bool { return p == "/etc/redis/redis.conf" },
		ReadFile:  func(p string) ([]byte, error) { return []byte(files[p]), nil },
		WriteFile: func(p string, b []byte, _ fs.FileMode) error { files[p] = string(b); return nil },
		FileSize:  func(p string) (int64, error) { return int64(len(files[p])), nil },
	})
	data, err := s.SettingsSave(context.Background(), v07Actor(), storeenv.EnvRedis,
		map[string]string{"port": "6380"})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if data.Apply.Outcome != "applied" || data.Apply.Action == nil || *data.Apply.Action != "restart" {
		t.Fatalf("apply = %+v, want applied/restart", data.Apply)
	}
	if data.Apply.Reason != nil {
		t.Fatalf("applied 时 reason 应为 null, got %q", *data.Apply.Reason)
	}
}

// ---- D-22 多文件写回全有或全无 ----

// TestSettingsSaveAllOrNothingOnWriteFailure（D-22）：php_fpm 两个文件（phpini
// + pool）同批保存，pool 写入失败 → phpini 已写入的必须还原；返回 ENV_008
// data.reason 注明已恢复。
func TestSettingsSaveAllOrNothingOnWriteFailure(t *testing.T) {
	const phpiniPath = "/etc/php.ini"
	const poolPath = "/etc/php-fpm.d/www.conf"
	files := map[string]string{
		phpiniPath: "memory_limit = 128M\n",
		poolPath:   "pm.max_children = 10\n",
	}
	fsys := newFakeSysd()
	fsys.detail = sysd.UnitDetail{Name: "php-fpm.service", LoadState: "loaded", ActiveState: "inactive"}
	s := newV07Service(t, fsys, &ConfigFS{
		Exists:   func(p string) bool { return p == phpiniPath || p == poolPath },
		ReadFile: func(p string) ([]byte, error) { return []byte(files[p]), nil },
		WriteFile: func(p string, b []byte, _ fs.FileMode) error {
			if p == poolPath {
				return errors.New("disk full")
			}
			files[p] = string(b)
			return nil
		},
		FileSize: func(p string) (int64, error) { return int64(len(files[p])), nil },
	})
	_, err := s.SettingsSave(context.Background(), v07Actor(), storeenv.EnvPHPFPM,
		map[string]string{"memory_limit": "256M", "pm.max_children": "20"})
	if err == nil {
		t.Fatal("任一文件写入失败应返回 ENV_008")
	}
	ec, data := envErrOf(t, err)
	if ec.Symbol() != "ENV_008" {
		t.Fatalf("错误码 = %s, want ENV_008", ec.Symbol())
	}
	if reason, _ := data["reason"].(string); !strings.Contains(reason, "已恢复原内容") {
		t.Fatalf("reason = %q, want 注明已恢复", reason)
	}
	if !strings.Contains(files[phpiniPath], "memory_limit = 128M") {
		t.Fatalf("phpini 未还原: %q", files[phpiniPath])
	}
	if strings.Contains(files[poolPath], "pm.max_children = 20") {
		t.Fatalf("pool 不应写入: %q", files[poolPath])
	}
}

// ---- D-26 读取大小上限 ----

// TestConfigFileGetTooLarge（D-26 ①）：超 1 MiB 文件读取 → ENV_007
// data={path, sizeBytes, limitBytes}，不读取内容。
func TestConfigFileGetTooLarge(t *testing.T) {
	fsys := newFakeSysd()
	s := newV07Service(t, fsys, &ConfigFS{
		Exists:    func(p string) bool { return p == "/etc/nginx/nginx.conf" },
		ReadFile:  func(p string) ([]byte, error) { return []byte("should not be read"), nil },
		WriteFile: func(string, []byte, fs.FileMode) error { return nil },
		FileSize:  func(p string) (int64, error) { return int64(ConfigFileMaxBytes) + 1, nil },
	})
	_, err := s.ConfigFileGet(context.Background(), storeenv.EnvNginx, "main")
	ec, data := envErrOf(t, err)
	if ec.Symbol() != "ENV_007" {
		t.Fatalf("错误码 = %s, want ENV_007", ec.Symbol())
	}
	if sz, _ := data["sizeBytes"].(int64); sz != int64(ConfigFileMaxBytes)+1 {
		t.Fatalf("sizeBytes = %v", data["sizeBytes"])
	}
	if lb, _ := data["limitBytes"].(int64); lb != int64(ConfigFileMaxBytes) {
		t.Fatalf("limitBytes = %v", data["limitBytes"])
	}
}

// TestConfigFileSaveContentTooLarge（D-26 ③）：提交内容超限 → AUTH_012
// field=content，写入前拒绝。
func TestConfigFileSaveContentTooLarge(t *testing.T) {
	fsys := newFakeSysd()
	s := newV07Service(t, fsys, &ConfigFS{
		Exists:    func(p string) bool { return p == "/etc/nginx/nginx.conf" },
		ReadFile:  func(p string) ([]byte, error) { return []byte("x"), nil },
		WriteFile: func(string, []byte, fs.FileMode) error { return nil },
		FileSize:  func(p string) (int64, error) { return 1, nil },
	})
	big := strings.Repeat("a", ConfigFileMaxBytes+1)
	_, err := s.ConfigFileSave(context.Background(), v07Actor(), storeenv.EnvNginx, "main", big)
	ec, _ := envErrOf(t, err)
	if ec.Symbol() != "AUTH_012" {
		t.Fatalf("错误码 = %s, want AUTH_012", ec.Symbol())
	}
}

// TestProfileSizeBytesTooLarge（D-26 ②）：profile configFiles[] 携带
// sizeBytes/tooLarge；超限文件不读内容、常用项 value=""。
func TestProfileSizeBytesTooLarge(t *testing.T) {
	const redisPath = "/etc/redis/redis.conf"
	files := map[string]string{redisPath: "port 6379\n"}
	fsys := newFakeSysd()
	fsys.detail = sysd.UnitDetail{Name: "redis-server.service", LoadState: "loaded", ActiveState: "active"}
	readCalls := 0
	s := newV07Service(t, fsys, &ConfigFS{
		Exists:    func(p string) bool { return p == redisPath },
		ReadFile:  func(p string) ([]byte, error) { readCalls++; return []byte(files[p]), nil },
		WriteFile: func(string, []byte, fs.FileMode) error { return nil },
		FileSize: func(p string) (int64, error) {
			if p == redisPath {
				return int64(ConfigFileMaxBytes) + 42, nil
			}
			return 0, errors.New("missing")
		},
	})
	data, err := s.EnvProfile(context.Background(), storeenv.EnvRedis)
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	if len(data.ConfigFiles) != 1 {
		t.Fatalf("configFiles 数 = %d", len(data.ConfigFiles))
	}
	cf := data.ConfigFiles[0]
	if cf.SizeBytes == nil || *cf.SizeBytes != int64(ConfigFileMaxBytes)+42 {
		t.Fatalf("sizeBytes = %v", cf.SizeBytes)
	}
	if !cf.TooLarge {
		t.Fatal("tooLarge 应为 true")
	}
	if readCalls != 0 {
		t.Fatal("超限文件不应读取内容")
	}
	for _, st := range data.Settings {
		if st.Value != "" {
			t.Fatalf("超限文件的常用项 %s 应为空串, got %q", st.Key, st.Value)
		}
	}
}

// ---- 注释示例占位行按未配置读取（D-22 v1.7）----

func TestCaptureValueCommentedPlaceholder(t *testing.T) {
	re := regexp.MustCompile(`(?m)^(\s*)#?\s*maxmemory\s+\S+`)
	if got := captureValue(re, "# maxmemory <bytes>\n"); got != "" {
		t.Fatalf("注释占位行应按未配置读取, got %q", got)
	}
	if got := captureValue(re, "maxmemory 256mb\n"); got != "256mb" {
		t.Fatalf("未注释行正常捕获, got %q", got)
	}
	if got := captureValue(re, "maxmemory 0\n"); got != "0" {
		t.Fatalf("填 0 表示不限制, got %q", got)
	}
	iniRe := regexp.MustCompile(`(?m)^(\s*);?\s*memory_limit\s*=\s*\S+`)
	if got := captureValue(iniRe, "; memory_limit = 128M\n"); got != "128M" {
		t.Fatalf("被注释但非占位符保持既有口径, got %q", got)
	}
}

// TestRedisMaxmemoryHint（用户裁决：提示与校验对齐——「填 0 表示不限制」；
// 0 为合法取值，空值仍被白名单拒绝。v1.10 起改为「数字 + 固定单位 MB」口径）。
func TestRedisMaxmemoryHint(t *testing.T) {
	for _, d := range envSettingDefs(storeenv.EnvRedis) {
		if d.Key == "maxmemory" {
			if d.Hint != "只填数字，单位 MB 自动补；0 表示不限制" {
				t.Fatalf("hint = %q", d.Hint)
			}
			if d.Unit != "mb" {
				t.Fatalf("unit = %q", d.Unit)
			}
		}
	}
}
