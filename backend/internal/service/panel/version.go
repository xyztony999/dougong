package panel

import (
	"runtime"
	"time"
)

// 构建期版本信息（FR-03：ldflags 注入；api 4.1.4 GET /panel/system/version
// 数据源）。经 -X 覆盖：
//
//	-X github.com/dougong/dougong/backend/internal/service/panel.buildVersion=1.2.0
//	-X github.com/dougong/dougong/backend/internal/service/panel.buildGitCommit=abc123…
//	-X github.com/dougong/dougong/backend/internal/service/panel.buildTime=2026-11-14T00:00:00Z
var (
	buildVersion   = "dev"
	buildGitCommit = "none"
	buildTime      = "unknown"
	// procStartedAt 进程启动时刻（包初始化时刻≈进程启动；关于页「已运行」展示用，
	// v3.5 additive）。
	procStartedAt = time.Now()
)

// VersionInfo 是版本与运行环境信息（data={version, gitCommit, buildTime} +
// v3.5 additive 运行环境四项：goVersion / os / arch / startedAt）。
type VersionInfo struct {
	Version   string `json:"version"`
	GitCommit string `json:"gitCommit"`
	BuildTime string `json:"buildTime"`
	GoVersion string `json:"goVersion"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	StartedAt string `json:"startedAt"`
}

// GetVersionInfo 返回构建期注入的版本信息与运行环境（只读展示）。
func GetVersionInfo() VersionInfo {
	return VersionInfo{
		Version:   buildVersion,
		GitCommit: buildGitCommit,
		BuildTime: buildTime,
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		StartedAt: procStartedAt.Format(time.RFC3339),
	}
}
