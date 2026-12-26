// Package fileman 是文件管理器应用服务（api-file-manager.md §4）：
// PathScopeGuard（R-04 两步校验全接口前置）、FileProjector（目录投影+排序）、
// EntryActionService/TransferService/EditService/MetaService/ArchiveService/
// TrashService（编排）、TrashIntake（被依赖契约，v1.2 §4.3）与 FSGateway
// 契约消费（adapter/fslocal 实现）。
// file_entry 零持久化（kb 拍板）：投影恒为当次目录读取快照（I-06 无缓存层）。
package fileman

import (
	"time"

	storefileman "github.com/dougong/dougong/backend/internal/store/fileman"
)

// 操作参数与阈值（api-file-manager.md §3.4 业务常量，编译期定值无配置面）。
const (
	// DirectUploadLimit 单请求直传单文件上限 5MiB（D-04；超限 FILE_011 走分块）。
	DirectUploadLimit = 5 << 20
	// UploadChunkSize 分块大小 5MiB（D-04）。
	UploadChunkSize = 5 << 20
	// ChunkTaskTTL 未完成分块上传的保留时间：最后一次收到块之后 24 小时作废
	// （v0.8 断点续传；既有 ChunkSweeper 按此时限清理临时目录）。
	ChunkTaskTTL = int64(24 * 3600)
	// ArchiveDownloadMaxFiles 目录打包下载的文件数上限（不含目录本身）。
	ArchiveDownloadMaxFiles = 10000
	// ArchiveDownloadMaxBytes 目录打包下载的未压缩总量上限 1GiB。
	ArchiveDownloadMaxBytes int64 = 1 << 30
	// EditSizeLimit 在线编辑大小上限 1MiB（D-05）。
	EditSizeLimit = 1 << 20
	// EditBinaryProbe 二进制检测窗口：前 8KB（D-05）。
	EditBinaryProbe = 8 << 10
	// TrashDirName 单一回收站目录名（R-17/ADR-021，受管根下）。
	TrashDirName = ".dougong-trash"
	// ChmodRecursiveMaxEntries 递归 chmod 单次可作用的子树条目数上限（v1.1
	// D-17：含符号链接条目、不含目标自身；超限 FILE_011 零变更整体拒绝）。
	ChmodRecursiveMaxEntries = 50000
	// ChmodFailuresListMax 递归 chmod 响应 failures[] 明细最多返回条数
	//（v1.1 D-17；failedCount 为总数，明细截断）。
	ChmodFailuresListMax = 20
	// TrashSourceRefMax 来源补充标识 sourceRef 最大字符数（v1.2 D-19；超出
	// FILE_001）。
	TrashSourceRefMax = 255

	// ---- v1.3（B3）文件搜索 / 版本历史 / 磁盘配额 ----
	// SearchQueryMax 搜索关键字最大字符数（D-21；AUTH_012 field=q）。
	SearchQueryMax = 128
	// SearchMaxResults 搜索命中条数上限（D-21；达限 truncated=true）。
	SearchMaxResults = 500
	// SearchMaxScanned 搜索扫描条目数上限（D-21）。
	SearchMaxScanned = 100000
	// VersionKeepDefault 每文件版本保留默认版数（D-22）。
	VersionKeepDefault = 20
	// VersionKeepMin / VersionKeepMax 每文件保留版数可调范围（D-22）。
	VersionKeepMin = 1
	VersionKeepMax = 100
	// VersionCapacityDefault 版本历史全局总容量上限默认值 512 MiB（D-22）。
	VersionCapacityDefault int64 = 512 << 20
	// VersionCapacityMin / VersionCapacityMax 全局容量可调范围 64 MiB~10 GiB（D-22）。
	VersionCapacityMin int64 = 64 << 20
	VersionCapacityMax int64 = 10 << 30
	// VersionStorageDirName 版本内容存放目录名（{面板数据目录}/file-versions/，D-22）。
	VersionStorageDirName = "file-versions"
	// QuotaLimitMin / QuotaLimitMax 配额容量上限可调范围 1 MiB~10 TiB（D-23）。
	QuotaLimitMin int64 = 1 << 20
	QuotaLimitMax int64 = 1 << 40
	// QuotaWarnPercentDefault 预警阈值默认值 80（D-23）。
	QuotaWarnPercentDefault = 80
	// QuotaWarnPercentMin / Max 预警阈值可调范围（D-23）。
	QuotaWarnPercentMin = 1
	QuotaWarnPercentMax = 99
	// QuotaEvalInterval 后台配额评估周期 5m；首轮延迟 1m（D-24）。
	QuotaEvalInterval = 5 * time.Minute
	// QuotaEvalFirstDelay 后台配额评估启动后首轮延迟 1m（D-24）。
	QuotaEvalFirstDelay = time.Minute
	// QuotaEvalTimeout 单配额单次评估超时 60s（D-24）。
	QuotaEvalTimeout = 60 * time.Second
	// QuotaAlertKeep 告警记录全局保留条数（D-24）。
	QuotaAlertKeep = 200
	// QuotaAlertListDefault / Max 告警记录列表默认条数 / 上限（D-24）。
	QuotaAlertListDefault = 50
	QuotaAlertListMax     = 200
)

// TRASH_PROTECTED_DIRS（v1.2 D-18）：TrashIntake 拒绝的「文件系统根 + 系统
// 关键目录」清单（真实路径精确匹配、非前缀）。系统关键目录清单由本模块
// 单方维护——site-mgmt 只维护面板自有目录清单 PANEL_OWNED_DIRS（装配期
// 注入，api-site-mgmt.md §3.4），本模块不依赖对侧清单。
var TrashProtectedDirs = []string{
	"/", "/bin", "/boot", "/dev", "/etc", "/home", "/lib", "/lib64", "/media",
	"/mnt", "/opt", "/proc", "/root", "/run", "/sbin", "/snap", "/srv", "/sys",
	"/tmp", "/usr", "/var",
}

// 排序参数取值域（SORT_FIELDS/ORDERS，接口参数非业务枚举）。
const (
	SortFieldName  = "name"
	SortFieldSize  = "size"
	SortFieldMtime = "mtime"
	OrderAsc       = "asc"
	OrderDesc      = "desc"
)

// onConflict 冲突决策参数取值域（D-07；ask 默认）。
const (
	ConflictAsk       = "ask"
	ConflictOverwrite = "overwrite"
	ConflictSkip      = "skip"
)

// file_type 枚举（§3.4：entry/list 响应 entryType；符号链接按链接自身呈现）。
const (
	TypeFile      = "file"
	TypeDirectory = "directory"
	TypeSymlink   = "symlink"
)

// TRASH_ENTRY_SOURCES（v1.2 D-19）来源编码取值域（本模块常量，非枚举池条目；
// 持久化侧同值常量见 store/fileman.TrashSource*）：file_manager=本模块 HTTP
// 删除入站（缺省值，进程内调用方不得传）；site_mgmt=站点管理删除站点时的
// 根目录入站；新调用方须先在本表登记编码。
const (
	TrashSourceFileManager = storefileman.TrashSourceFileManager
	TrashSourceSiteMgmt    = storefileman.TrashSourceSiteMgmt
)

// 审计细粒度动作码（api-file-manager.md §3.4 业务常量，14 个）。
const (
	ActionPathScopeUpdated    = "path_scope_updated"
	ActionFileUploaded        = "file_uploaded"
	ActionFileDownloaded      = "file_downloaded"
	ActionFileContentSaved    = "file_content_saved"
	ActionFileCreated         = "file_created"
	ActionFileRenamed         = "file_renamed"
	ActionFileMoved           = "file_moved"
	ActionFileDeleted         = "file_deleted"
	ActionFileChmod           = "file_chmod"
	ActionFileChown           = "file_chown"
	ActionFileArchived        = "file_archived"
	ActionFileUnarchived      = "file_unarchived"
	ActionTrashRestored       = "trash_restored"
	ActionTrashPurged         = "trash_purged"
	ActionTrashCleanupUpdated = "trash_cleanup_updated"
	// v1.3（B3）新增 5 码（D-25；登记 api-account-auth.md §3.4 字典 v2.11）。
	ActionFileVersionRestored       = "file_version_restored"
	ActionFileVersionSettingUpdated = "file_version_setting_updated"
	ActionQuotaCreated              = "quota_created"
	ActionQuotaUpdated              = "quota_updated"
	ActionQuotaDeleted              = "quota_deleted"
)

// 审计对象类型（object_type 取值，§3.4）。
const (
	ObjectTypeFileEntry         = "file_entry"
	ObjectTypeTrashEntry        = "trash_entry"
	ObjectTypeFsPathScope       = "fs_path_scope"
	ObjectTypeFileVersion       = "file_version"
	ObjectTypeFileVersionConfig = "file_version_setting"
	ObjectTypeDirQuota          = "dir_quota"
)

// FILE_002 data.reason 取值（D-01：两类越界原因）。
const (
	ReasonNotUnderRoot = "not_under_root"
	ReasonExcluded     = "excluded"
)

// FILE_016 data.reason 取值（v1.2 D-18：目录不可入回收站的四类结构原因）。
const (
	ReasonProtected  = "protected"    // 文件系统根/系统关键目录/面板自有目录/回收站目录及其上下级
	ReasonMountPoint = "mount_point"  // 挂载点（目录与其父目录不在同一文件系统）
	ReasonCrossDev   = "cross_device" // 与回收站不在同一文件系统（D-20：拒绝不复制）
	ReasonSymlink    = "symlink"      // 目录自身为符号链接
)
