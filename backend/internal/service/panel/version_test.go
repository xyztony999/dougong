package panel

import (
	"strings"
	"testing"
	"time"
)

// v3.5 additive：版本接口的运行环境字段（关于页「运行环境」卡数据源）。
func TestGetVersionInfoRuntimeFields(t *testing.T) {
	info := GetVersionInfo()
	if !strings.HasPrefix(info.GoVersion, "go1.") {
		t.Fatalf("goVersion = %q", info.GoVersion)
	}
	if info.OS == "" || info.Arch == "" {
		t.Fatalf("os/arch 为空：%q/%q", info.OS, info.Arch)
	}
	ts, err := time.Parse(time.RFC3339, info.StartedAt)
	if err != nil {
		t.Fatalf("startedAt %q: %v", info.StartedAt, err)
	}
	if d := time.Since(ts); d < -time.Minute || d > time.Hour {
		t.Fatalf("startedAt %q 距今 %s，不像进程启动时刻", info.StartedAt, d)
	}
	if info.Version == "" || info.GitCommit == "" || info.BuildTime == "" {
		t.Fatalf("构建字段为空：%+v", info)
	}
}
