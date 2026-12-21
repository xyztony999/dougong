package panel

import (
	"os"
	"path/filepath"
	"time"
)

// updatetypes.go 是在线更新（api-panel-core.md v3.8 / ADR-037，D-P29 ~ D-P34）的
// 常量、DTO 与文件布局数据结构。状态以面板数据目录 update/ 下文件为事实源
// （D-P33）：staging/（STAGED 标记）、previous/（PREVIOUS 标记）、failed/（FAILED
// 标记）、install.marker、health.marker、result.json。

// 业务常量（api-panel-core.md v3.8 §3.4，编译期定值，不可配）。
const (
	// UpdatePackageMaxBytes 安装包（压缩包）大小上限：64MB（超出即下载阶段失败 PANEL_020）。
	UpdatePackageMaxBytes int64 = 64 << 20
	// UpdateBinaryMaxBytes 解包后单个文件大小上限：128MB（超出即包结构校验失败 PANEL_019）。
	UpdateBinaryMaxBytes int64 = 128 << 20
	// UpdateDownloadTimeout 下载总时限：10 分钟。
	UpdateDownloadTimeout = 10 * time.Minute
	// UpdateGuardTimeout 守护等待健康标记的时限：120 秒（超时或服务 failed 即自动回滚）。
	UpdateGuardTimeout = 120 * time.Second
	// UpdateGuardResponseGrace 守护启动后、执行重启前的固定宽限期：5 秒。
	UpdateGuardResponseGrace = 5 * time.Second
	// UpdateGuardPollInterval 守护轮询健康标记与服务状态的间隔：2 秒。
	UpdateGuardPollInterval = 2 * time.Second
	// UpdateFinalizeDelay 新进程写健康标记后兜底复查安装标记的延迟：15 秒。
	UpdateFinalizeDelay = 15 * time.Second

	// updateSecondaryMaxBytes sha256sums.txt / 签名包等辅助文件大小上限。
	updateSecondaryMaxBytes int64 = 8 << 20
)

// 更新任务状态取值（panel_update_state 枚举）。
const (
	UpdateStateIdle        = "idle"
	UpdateStateDownloading = "downloading"
	UpdateStateVerifying   = "verifying"
	UpdateStateReady       = "ready"
	UpdateStateInstalling  = "installing"
	UpdateStateFailed      = "failed"
)

// 最近一次更新结果 outcome 取值（PANEL_UPDATE_OUTCOME）。
const (
	UpdateOutcomeSuccess    = "success"
	UpdateOutcomeRolledBack = "rolled_back"
	UpdateOutcomeFailed     = "failed"
)

// 更新状态 error.stage 取值（D-P32/D-P34）。
const (
	UpdateStageDownload     = "download"
	UpdateStageSHA256       = "sha256"
	UpdateStageSigstore     = "sigstore"
	UpdateStagePackage      = "package"
	UpdateStageExecutable   = "executable"
	UpdateStageRollbackSafe = "rollback_safe"
	UpdateStageInstall      = "install"
	UpdateStageGuard        = "guard"
)

// 在线更新审计动作码与对象类型（v3.8，object_type=panel_update）。
const (
	ActionPanelUpdateDownloaded     = "panel_update_downloaded"
	ActionPanelUpdateInstalled      = "panel_update_installed"
	ActionPanelUpdateRolledBack     = "panel_update_rolled_back"
	ActionPanelUpdateAutoRolledBack = "panel_update_auto_rolled_back"
	ObjectTypePanelUpdate           = "panel_update"
)

// update/ 目录与标记文件名（D-P33 文件布局）。
const (
	updateDirName          = "update"
	updateStagingDirName   = "staging"
	updatePreviousDirName  = "previous"
	updateFailedDirName    = "failed"
	updateInstallMarker    = "install.marker"
	updateHealthMarker     = "health.marker"
	updateResultFileName   = "result.json"
	updateStagedMarkerName = "STAGED"
	updatePrevMarkerName   = "PREVIOUS"
	updateFailMarkerName   = "FAILED"
	updateBinaryFileName   = "dougong"
	updateIncomingName     = "dougong.incoming"
	updateTmpPrefix        = "tmp-"
	updateGuardSubcommand  = "update-guard"
	updateGuardUnitPrefix  = "dougong-update-guard-"

	// Sigstore 身份口径（D-P30）：签发方 = GitHub Actions OIDC；签名身份 SAN 模板 =
	// https://github.com/{repo}/.github/workflows/release.yml@refs/tags/{tag}。
	sigstoreGitHubIssuer  = "https://token.actions.githubusercontent.com"
	sigstoreIdentityFmt   = "https://github.com/%s/.github/workflows/release.yml@refs/tags/%s"
	updateReleaseAssetFmt = "dougong-linux-%s.tar.gz"
	updateSHA256SumsName  = "sha256sums.txt"
	updateBundleSuffix    = ".sigstore.json"
	updateUnitName        = "dougong.service"
)

// ---- 响应 DTO（§4.1.4 GET /panel/update/status 等）----

// OnlineUpdateView 在线更新开关组（detail.onlineUpdate 与 status.onlineUpdate 同值同形）。
type OnlineUpdateView struct {
	Enabled    bool   `json:"enabled"`
	EffectMode string `json:"effectMode"`
}

// UpdateProgressView 下载进度（仅 downloading 时非空）。
type UpdateProgressView struct {
	ReceivedBytes int64  `json:"receivedBytes"`
	TotalBytes    *int64 `json:"totalBytes"`
}

// UpdateErrorView 失败态（仅 failed 时非空；code ∈ PANEL_019 / PANEL_020 / PANEL_025）。
type UpdateErrorView struct {
	Stage  string `json:"stage"`
	Code   string `json:"code"`
	Reason string `json:"reason"`
}

// UpdateMigrationItem 被判为非纯新增的迁移（仅 error.code=PANEL_025 时非空）。
type UpdateMigrationItem struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// UpdateStagedChecks 暂存版本的五项校验结论。
type UpdateStagedChecks struct {
	SHA256       bool `json:"sha256"`
	Sigstore     bool `json:"sigstore"`
	Package      bool `json:"package"`
	Executable   bool `json:"executable"`
	RollbackSafe bool `json:"rollbackSafe"`
}

// UpdateStagedView 暂存版本视图（ready 时必有；PANEL_025 保留时呈现供查看结论）。
type UpdateStagedView struct {
	Version    string             `json:"version"`
	SizeBytes  int64              `json:"sizeBytes"`
	SHA256     string             `json:"sha256"`
	VerifiedAt string             `json:"verifiedAt"`
	Checks     UpdateStagedChecks `json:"checks"`
}

// UpdatePreviousView 上一版视图（无上一版文件为 null；available=false 表示已在
// 自动回滚中用掉）。
type UpdatePreviousView struct {
	Version   string  `json:"version"`
	Available bool    `json:"available"`
	Reason    *string `json:"reason"`
}

// UpdateEnvItem 环境预检单项（key ∈ linux / systemd / writable / binaryPath）。
type UpdateEnvItem struct {
	Key    string  `json:"key"`
	OK     bool    `json:"ok"`
	Reason *string `json:"reason"`
}

// UpdateEnvCheckView 环境预检四项（update/status 的 envCheck 与 install / rollback
// 的 PANEL_021 判定同源）。
type UpdateEnvCheckView struct {
	Supported bool            `json:"supported"`
	Items     []UpdateEnvItem `json:"items"`
}

// UpdateSourceView 发布源生效地址只读透传（配置文件 update.* 的生效值）。
type UpdateSourceView struct {
	APIBaseURL      string `json:"apiBaseUrl"`
	DownloadBaseURL string `json:"downloadBaseUrl"`
}

// UpdateLastResultView 最近一次更新结果（读自 update/result.json；无记录 null）。
type UpdateLastResultView struct {
	Outcome     string  `json:"outcome"`
	FromVersion string  `json:"fromVersion"`
	ToVersion   string  `json:"toVersion"`
	At          string  `json:"at"`
	Reason      *string `json:"reason"`
}

// UpdateStatusView GET /panel/update/status 的 data（download 受理响应同形）。
type UpdateStatusView struct {
	OnlineUpdate   OnlineUpdateView      `json:"onlineUpdate"`
	CurrentVersion string                `json:"currentVersion"`
	State          string                `json:"state"`
	Progress       *UpdateProgressView   `json:"progress"`
	Error          *UpdateErrorView      `json:"error"`
	Migrations     []UpdateMigrationItem `json:"migrations"`
	Staged         *UpdateStagedView     `json:"staged"`
	Previous       *UpdatePreviousView   `json:"previous"`
	EnvCheck       UpdateEnvCheckView    `json:"envCheck"`
	Source         UpdateSourceView      `json:"source"`
	LastResult     *UpdateLastResultView `json:"lastResult"`
}

// UpdateVersionRequest install / rollback 请求体（version 为强确认输入的目标版本号）。
type UpdateVersionRequest struct {
	Version *string `json:"version"`
}

// UpdateInstallResult install / rollback 成功响应。
type UpdateInstallResult struct {
	State           string `json:"state"`
	FromVersion     string `json:"fromVersion"`
	ToVersion       string `json:"toVersion"`
	RestartExpected bool   `json:"restartExpected"`
}

// ---- 文件标记结构（D-P33，update/ 目录下 JSON 文件）----

// updateStagedMarker staging/STAGED 标记。
type updateStagedMarker struct {
	Version      string                `json:"version"`
	SizeBytes    int64                 `json:"sizeBytes"`
	SHA256       string                `json:"sha256"`
	VerifiedAt   string                `json:"verifiedAt"`
	Checks       UpdateStagedChecks    `json:"checks"`
	RollbackSafe bool                  `json:"rollbackSafe"`
	Migrations   []UpdateMigrationItem `json:"migrations,omitempty"`
}

// updatePreviousMarker previous/PREVIOUS 标记。
type updatePreviousMarker struct {
	Version   string `json:"version"`
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

// updateInstallMarkerData install.marker（安装中：目标 / 来源版本、时间）。
type updateInstallMarkerData struct {
	ToVersion   string `json:"toVersion"`
	FromVersion string `json:"fromVersion"`
	At          string `json:"at"`
}

// updateHealthMarkerData health.marker（新进程健康）。
type updateHealthMarkerData struct {
	Version string `json:"version"`
	At      string `json:"at"`
}

// updateResultData result.json（最近一次更新结果）。
type updateResultData struct {
	Outcome     string `json:"outcome"`
	FromVersion string `json:"fromVersion"`
	ToVersion   string `json:"toVersion"`
	At          string `json:"at"`
	Reason      string `json:"reason,omitempty"`
}

// updateFailedMarkerData failed/FAILED 标记（自动回滚留存的失败版本）。
type updateFailedMarkerData struct {
	Version string `json:"version"`
	At      string `json:"at"`
	Reason  string `json:"reason,omitempty"`
}

// updDir 返回面板数据目录下 update/ 目录。
func (u *updateManager) root() string { return filepath.Join(u.dataDir, updateDirName) }
func (u *updateManager) stagingDir() string {
	return filepath.Join(u.root(), updateStagingDirName)
}
func (u *updateManager) previousDir() string {
	return filepath.Join(u.root(), updatePreviousDirName)
}
func (u *updateManager) failedDir() string { return filepath.Join(u.root(), updateFailedDirName) }
func (u *updateManager) installMarkerPath() string {
	return filepath.Join(u.root(), updateInstallMarker)
}
func (u *updateManager) healthMarkerPath() string {
	return filepath.Join(u.root(), updateHealthMarker)
}
func (u *updateManager) resultPath() string { return filepath.Join(u.root(), updateResultFileName) }
func (u *updateManager) stagedBinaryPath() string {
	return filepath.Join(u.stagingDir(), updateBinaryFileName)
}
func (u *updateManager) stagedMarkerPath() string {
	return filepath.Join(u.stagingDir(), updateStagedMarkerName)
}
func (u *updateManager) previousBinaryPath() string {
	return filepath.Join(u.previousDir(), updateBinaryFileName)
}
func (u *updateManager) previousMarkerPath() string {
	return filepath.Join(u.previousDir(), updatePrevMarkerName)
}
func (u *updateManager) failedBinaryPath() string {
	return filepath.Join(u.failedDir(), updateBinaryFileName)
}
func (u *updateManager) failedMarkerPath() string {
	return filepath.Join(u.failedDir(), updateFailMarkerName)
}

// dirMode / fileMode update/ 目录 0700、标记与结果文件 0600、可执行文件 0755
// （api-panel-core.md §3.2 权限口径）。
func ensurePrivateDir(dir string) error { return os.MkdirAll(dir, 0o700) }
