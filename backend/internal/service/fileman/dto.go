package fileman

// DTO 是 HTTP 契约数据形态（api-file-manager.md §4.2.4/§4.1.4；camelCase、
// RFC3339 UTC）。service 不感知 HTTP，仅定义传输中立的数据结构。

// EntryItem 是目录条目投影项（§4.2.1 投影条目字段清单）。
type EntryItem struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	EntryType  string `json:"entryType"` // file | directory | symlink
	Size       int64  `json:"size"`
	Mode       string `json:"mode"` // 八进制权限位（如 0644）
	OwnerUser  string `json:"ownerUser"`
	OwnerGroup string `json:"ownerGroup"`
	Mtime      string `json:"mtime"` // RFC3339 UTC
}

// ListData 是 GET /files/entry/list 响应（D-03 全量 + 服务端排序）。
type ListData struct {
	Path        string      `json:"path"`
	Items       []EntryItem `json:"items"`
	Total       int         `json:"total"`
	GeneratedAt string      `json:"generatedAt"`
}

// ScopeData 是受管根配置（path-scope/get 与 update 响应）。
type ScopeData struct {
	RootPath     string   `json:"rootPath"`
	ExcludedDirs []string `json:"excludedDirs"`
}

// UploadItemResult 是直传单文件结果（status: ok | skipped）。
type UploadItemResult struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Status string `json:"status"`
}

// UploadData 是 POST /files/entry/upload 响应。
type UploadData struct {
	Results       []UploadItemResult `json:"results"`
	UploadedCount int                `json:"uploadedCount"`
}

// ChunkInitData 是 POST /files/upload/chunk-init 响应。
type ChunkInitData struct {
	UploadID string `json:"uploadId"`
}

// ChunkProgressData 是 POST /files/upload/chunk 响应。
type ChunkProgressData struct {
	UploadID string `json:"uploadId"`
	Received int    `json:"received"`
	Total    int    `json:"total"`
}

// ChunkCompleteData 是 POST /files/upload/chunk-complete 响应。
type ChunkCompleteData struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// ChunkStatusData 是 GET /files/upload/chunk-status 响应（已收到的块序号，
// 供刷新后用同一个 uploadId 跳过；received 无块时为 [] 不是 null）。
type ChunkStatusData struct {
	UploadID    string `json:"uploadId"`
	FileName    string `json:"fileName"`
	Dir         string `json:"dir"`
	TotalSize   int64  `json:"totalSize"`
	TotalChunks int    `json:"totalChunks"`
	Received    []int  `json:"received"`
}

// ContentData 是 GET /files/entry/content 响应（UTF-8 文本全量，D-05）。
type ContentData struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	Mtime   string `json:"mtime"`
	Content string `json:"content"`
}

// SaveResultData 是 content-save / 单点写后快照（新值供前端刷新）。
// v1.3 additive：VersionID = 本次留存写前内容的版本 id（未留存 null）；
// VersionRecorded = 是否成功留存版本（失败不阻断保存，I-14）。
type SaveResultData struct {
	Path            string `json:"path"`
	Size            int64  `json:"size"`
	Mtime           string `json:"mtime"`
	VersionID       *int64 `json:"versionId"`
	VersionRecorded bool   `json:"versionRecorded"`
}

// CreateData 是 POST /files/entry/create 响应。
type CreateData struct {
	Path      string `json:"path"`
	EntryType string `json:"entryType"`
}

// RenameData 是 POST /files/entry/rename 响应（新路径）。
type RenameData struct {
	Path string `json:"path"`
}

// MoveItem 是移动单项（from→to）。
type MoveItem struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// MoveData 是 POST /files/entry/move 响应。
type MoveData struct {
	Moved        []MoveItem `json:"moved"`
	SkippedCount int        `json:"skippedCount"`
}

// DeleteData 是 POST /files/entry/delete 响应（入站登记凭据，D-15）。
type DeleteData struct {
	TrashID   int64  `json:"trashId"`
	TrashName string `json:"trashName"`
}

// ChmodFailure 是递归 chmod 部分失败明细（v1.1 D-17：failures[] 单项，
// 响应至多 ChmodFailuresListMax 条）。
type ChmodFailure struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// ChmodData 是 POST /files/entry/chmod 响应（v1.1 后五项 additive：非递归
// 恒为 recursive=false/appliedCount=1/skippedCount=0/failedCount=0/failures=[]；
// 递归时 appliedCount 含目标自身，failedCount>0 仍为 200+code=0——部分生效
// 如实汇总而非伪装整体成败，D-17⑤）。
type ChmodData struct {
	Path         string         `json:"path"`
	Mode         string         `json:"mode"`
	Recursive    bool           `json:"recursive"`
	AppliedCount int            `json:"appliedCount"`
	SkippedCount int            `json:"skippedCount"`
	FailedCount  int            `json:"failedCount"`
	Failures     []ChmodFailure `json:"failures"`
}

// ChownData 是 POST /files/entry/chown 响应。
type ChownData struct {
	Path       string `json:"path"`
	OwnerUser  string `json:"ownerUser"`
	OwnerGroup string `json:"ownerGroup"`
}

// SysAccountUser 是系统用户候选（name/uid；home/shell 不下发，§4.2.4）。
type SysAccountUser struct {
	Name string `json:"name"`
	UID  int    `json:"uid"`
}

// SysAccountGroup 是系统组候选。
type SysAccountGroup struct {
	Name string `json:"name"`
	GID  int    `json:"gid"`
}

// SystemAccountsData 是 GET /files/system-accounts/list 响应（实时读取，D-14）。
type SystemAccountsData struct {
	Users  []SysAccountUser  `json:"users"`
	Groups []SysAccountGroup `json:"groups"`
}

// ArchiveData 是 POST /files/entry/archive 响应。
type ArchiveData struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	Format string `json:"format"`
}

// UnarchiveData 是 POST /files/entry/unarchive 响应。
type UnarchiveData struct {
	ExtractedCount int    `json:"extractedCount"`
	TargetDir      string `json:"targetDir"`
}

// TrashItem 是回收站在站条目（§4.1.4 trash/list items；v1.2 +source/+sourceRef
// 来源标记 D-19：source 为 TRASH_ENTRY_SOURCES 编码，sourceRef 可空、无则
// 显式 null——调用方给定的展示补充标识如站点主域名）。
type TrashItem struct {
	ID           int64   `json:"id"`
	OriginalPath string  `json:"originalPath"`
	EntryType    string  `json:"entryType"`
	Size         int64   `json:"size"`
	OperatorName string  `json:"operatorName"`
	DeletedAt    string  `json:"deletedAt"`
	Source       string  `json:"source"`
	SourceRef    *string `json:"sourceRef"`
}

// TrashListData 是 GET /files/trash/list 响应（D-03 全量，deleted_at 倒序）；
// Warning 非空时提示孤儿记录剔除事实（PRD N2，A-F11）。
type TrashListData struct {
	Items   []TrashItem `json:"items"`
	Total   int         `json:"total"`
	Warning string      `json:"warning,omitempty"`
}

// RestoreData 是 POST /files/trash/restore 响应。
type RestoreData struct {
	ID           int64  `json:"id"`
	OriginalPath string `json:"originalPath"`
	Status       string `json:"status"`
}

// PurgeData 是 POST /files/trash/purge 响应（空站清空幂等成功，PRD N3）。
type PurgeData struct {
	PurgedCount int `json:"purgedCount"`
}

// TrashCleanupData 是回收站自动清理设置（GET /files/trash/cleanup 与
// POST /files/trash/cleanup/update 共用；默认关闭，保留天数 1–90）。
type TrashCleanupData struct {
	Enabled    bool `json:"enabled"`
	RetainDays int  `json:"retainDays"`
}

// ConflictItem 是 FILE_005 的 data.conflicts[] 单项（upload 用 name，
// 还原/移动/解压用 path，§4.2.4 各接口详情）。
type ConflictItem struct {
	Path string `json:"path,omitempty"`
	Name string `json:"name,omitempty"`
}

// ConflictData 是 FILE_005 载荷。
type ConflictData struct {
	Conflicts []ConflictItem `json:"conflicts"`
}

// ReasonData 是 FILE_002/FILE_013 的 data.reason 载荷。
type ReasonData struct {
	Reason string `json:"reason"`
}

// ---- v1.3（B3）：搜索 / 路径解析 / 版本历史 / 磁盘配额 ----

// SearchData 是 GET /files/entry/search 响应（D-21）。
type SearchData struct {
	Path         string      `json:"path"`
	Q            string      `json:"q"`
	Recursive    bool        `json:"recursive"`
	Items        []EntryItem `json:"items"`
	Total        int         `json:"total"`
	Truncated    bool        `json:"truncated"`
	ScannedCount int         `json:"scannedCount"`
	GeneratedAt  string      `json:"generatedAt"`
}

// ResolveData 是 GET /files/entry/resolve 响应（D-21）。
type ResolveData struct {
	RequestedPath string  `json:"requestedPath"`
	Path          string  `json:"path"`
	EntryType     string  `json:"entryType"`
	Name          string  `json:"name"`
	ParentPath    *string `json:"parentPath"`
}

// VersionItem 是 version/list 条目（D-22）。
type VersionItem struct {
	ID           int64  `json:"id"`
	Size         int64  `json:"size"`
	CreatedAt    string `json:"createdAt"`
	OperatorName string `json:"operatorName"`
}

// VersionRetention 是版本设置与全局已用（version/list、version/setting 共用）。
type VersionRetention struct {
	KeepPerFile   int   `json:"keepPerFile"`
	CapacityBytes int64 `json:"capacityBytes"`
	UsedBytes     int64 `json:"usedBytes"`
	VersionCount  int64 `json:"versionCount"`
}

// VersionListData 是 GET /files/version/list 响应。
type VersionListData struct {
	Path      string           `json:"path"`
	Items     []VersionItem    `json:"items"`
	Total     int              `json:"total"`
	Retention VersionRetention `json:"retention"`
}

// VersionContentData 是 GET /files/version/content 响应。
type VersionContentData struct {
	ID           int64  `json:"id"`
	Path         string `json:"path"`
	Size         int64  `json:"size"`
	CreatedAt    string `json:"createdAt"`
	OperatorName string `json:"operatorName"`
	Content      string `json:"content"`
	Binary       bool   `json:"binary"`
}

// VersionRestoreData 是 POST /files/version/restore 响应。
type VersionRestoreData struct {
	Path              string `json:"path"`
	RestoredVersionID int64  `json:"restoredVersionId"`
	PreviousVersionID *int64 `json:"previousVersionId"`
	Changed           bool   `json:"changed"`
	Size              int64  `json:"size"`
	Mtime             string `json:"mtime"`
}

// VersionSettingData 是 GET /files/version/setting 响应。
type VersionSettingData struct {
	KeepPerFile   int   `json:"keepPerFile"`
	CapacityBytes int64 `json:"capacityBytes"`
	UsedBytes     int64 `json:"usedBytes"`
	VersionCount  int64 `json:"versionCount"`
}

// VersionSettingSaveData 是 POST /files/version/setting-save 响应。
type VersionSettingSaveData struct {
	KeepPerFile   int   `json:"keepPerFile"`
	CapacityBytes int64 `json:"capacityBytes"`
	UsedBytes     int64 `json:"usedBytes"`
	VersionCount  int64 `json:"versionCount"`
	PrunedCount   int   `json:"prunedCount"`
}

// QuotaItem 是配额项（quota/list 条目与 create/update 响应同形，D-24）。
type QuotaItem struct {
	ID              int64    `json:"id"`
	Path            string   `json:"path"`
	LimitBytes      int64    `json:"limitBytes"`
	WarnPercent     int      `json:"warnPercent"`
	Enabled         bool     `json:"enabled"`
	Status          *string  `json:"status"`
	UsedBytes       *int64   `json:"usedBytes"`
	FileCount       *int64   `json:"fileCount"`
	DirCount        *int64   `json:"dirCount"`
	UsedPercent     *float64 `json:"usedPercent"`
	Partial         bool     `json:"partial"`
	LastError       *string  `json:"lastError"`
	LastEvaluatedAt *string  `json:"lastEvaluatedAt"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}

// QuotaTotals 是配额清单汇总（quota/list totals）。
type QuotaTotals struct {
	Count            int `json:"count"`
	ExceededCount    int `json:"exceededCount"`
	WarningCount     int `json:"warningCount"`
	UnavailableCount int `json:"unavailableCount"`
	OKCount          int `json:"okCount"`
	PendingCount     int `json:"pendingCount"`
}

// QuotaListData 是 GET /files/quota/list 响应。
type QuotaListData struct {
	Items       []QuotaItem `json:"items"`
	Totals      QuotaTotals `json:"totals"`
	GeneratedAt string      `json:"generatedAt"`
}

// QuotaUsageData 是 GET /files/quota/usage 响应。
type QuotaUsageData struct {
	Path        string  `json:"path"`
	UsedBytes   int64   `json:"usedBytes"`
	FileCount   int64   `json:"fileCount"`
	DirCount    int64   `json:"dirCount"`
	Partial     bool    `json:"partial"`
	Error       *string `json:"error"`
	GeneratedAt string  `json:"generatedAt"`
}

// QuotaAlertItem 是告警记录条目（quota/alert-list 与 refresh alertsAdded 同形）。
type QuotaAlertItem struct {
	ID          int64   `json:"id"`
	QuotaID     int64   `json:"quotaId"`
	Path        string  `json:"path"`
	Level       string  `json:"level"`
	UsedBytes   int64   `json:"usedBytes"`
	LimitBytes  int64   `json:"limitBytes"`
	UsedPercent float64 `json:"usedPercent"`
	CreatedAt   string  `json:"createdAt"`
}

// QuotaAlertListData 是 GET /files/quota/alert-list 响应。
type QuotaAlertListData struct {
	Items       []QuotaAlertItem `json:"items"`
	Total       int              `json:"total"`
	GeneratedAt string           `json:"generatedAt"`
}

// QuotaDeleteData 是 POST /files/quota/delete 响应。
type QuotaDeleteData struct {
	ID            int64 `json:"id"`
	DeletedAlerts int64 `json:"deletedAlerts"`
}

// QuotaRefreshData 是 POST /files/quota/refresh 响应。
type QuotaRefreshData struct {
	Item        QuotaItem        `json:"item"`
	AlertsAdded []QuotaAlertItem `json:"alertsAdded"`
}
