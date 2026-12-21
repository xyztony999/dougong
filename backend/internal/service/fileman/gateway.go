package fileman

import (
	"context"
	"io"
	"time"
)

// EntrySnapshot 是文件系统条目快照（ListDir 元素与 Stat 单点共用形态，
// §4.2.1 投影条目字段；Name 在 Stat 场景同样填充）。
type EntrySnapshot struct {
	Name       string
	EntryType  string // file | directory | symlink
	Size       int64
	Mode       string // 八进制权限位（如 0644）
	OwnerUser  string
	OwnerGroup string
	Mtime      time.Time
}

// SystemAccounts 是系统用户/组实况（D-14 实时读取，无缓存不落库）。
type SystemAccounts struct {
	Users  []SysAccountUser
	Groups []SysAccountGroup
}

// ChmodTreeResult 是递归 chmod 汇总（v1.1 D-17：Applied 含目标自身；
// Skipped=跳过的符号链接条目数；Failed=失败子项总数，不中断不回滚；
// Failures 单项为 ChmodFailure，明细至多 CHMOD_FAILURES_LIST_MAX 条）。
type ChmodTreeResult struct {
	Applied  int
	Skipped  int
	Failed   int
	Failures []ChmodFailure
}

// SearchItem 是搜索命中条目（路径 + 条目快照，D-21）。
type SearchItem struct {
	Path     string
	Snapshot EntrySnapshot
}

// SearchResult 是目录内搜索产物（D-21：按 path 升序；达限 truncated=true）。
type SearchResult struct {
	Items        []SearchItem
	Truncated    bool
	ScannedCount int
}

// UsageResult 是目录占用统计产物（D-24：不跟随符号链接；读取失败跳过置
// Partial=true 并记录 ErrReason）。
type UsageResult struct {
	Bytes     int64
	Files     int64
	Dirs      int64
	Partial   bool
	ErrReason string
}

// FSGateway 是文件系统通道网关契约（§4.2.5，进程内适配层非 SQL）。
// 约束：入参一律为 PathScopeGuard 校验后的真实路径（唯一放行口径，R-04
// 出口收敛）；错误统一语义化（ErrEntryNotExist / ErrNotADirectory 哨兵 +
// 其余归一 FILE_013 语义由 service 映射）。
//
// 实现在 internal/adapter/fslocal（接口定义在消费方，backend-01 惯例）。
type FSGateway interface {
	// ListDir 目录投影（I-06 当次快照；含隐藏条目 I-10；符号链接按链接自身呈现）。
	ListDir(ctx context.Context, realPath string) ([]EntrySnapshot, error)
	// Stat 单点属性快照。
	Stat(ctx context.Context, realPath string) (EntrySnapshot, error)
	// ReadFile 读取文件内容（limit>0 时至多 limit 字节；编辑打开场景 D-05）。
	ReadFile(ctx context.Context, realPath string, limit int64) ([]byte, error)
	// WriteFileAtomic 临时文件+rename 原子写（I-09）。
	WriteFileAtomic(ctx context.Context, realPath string, data []byte) error
	// WriteFileAtomicStreaming 流式原子写（同目录临时文件+rename，I-09 同口径；
	// 归档产物等大体量载荷免全量进内存——A-F5 裁定增补）。
	WriteFileAtomicStreaming(ctx context.Context, realPath string, fn func(w io.Writer) error) error
	// Mkdir 新建空目录。
	Mkdir(ctx context.Context, realPath string) error
	// CreateFile 新建空文件。
	CreateFile(ctx context.Context, realPath string) error
	// Rename 重命名/移动（跨设备 EXDEV 错误上抛触发调用方降级，D-15）。
	Rename(ctx context.Context, from, to string) error
	// CopyThenRemove EXDEV 降级 copy+delete（D-15；降级事实由调用方记审计）。
	CopyThenRemove(ctx context.Context, from, to string) error
	// RemoveTree 递归删除（仅 purge 清 trash 内容与解压/移动覆盖前清理用）。
	RemoveTree(ctx context.Context, realPath string) error
	// Chmod 权限位修改（仅目标自身不递归，D-06；mode 为服务层已校验的
	// 0~0777 八进制串，如 "0644"）。
	Chmod(ctx context.Context, realPath string, mode string) error
	// CountTree 递归 chmod 前置清点（v1.1 D-17：不跟随符号链接的子树条目数，
	// 含符号链接条目、不含目标自身；不可读子目录按错误上抛——服务层归一
	// FILE_013 后建议分目录操作）。
	CountTree(ctx context.Context, realPath string) (int, error)
	// ChmodTree 递归 chmod（v1.1 D-17：先目标自身再子项逐项；文件与子目录
	// 同一 mode 值；符号链接条目跳过计入 Skipped；子项失败汇总不中断）。
	// 目标自身失败时返回错误、零子项变更（调用方归一 FILE_013）。
	ChmodTree(ctx context.Context, realPath string, mode string) (ChmodTreeResult, error)
	// Chown 属主修改（仅目标自身，D-06；uid/gid 由服务层经候选清单实况
	// 解析（D-14 单一校验通道），-1 表示该项不变；unix 完整/windows 退化 A-F7）。
	Chown(ctx context.Context, realPath string, uid, gid int) error
	// OpenReadStream 打开只读流（下载：校验后开流，D-16；调用方负责 Close）。
	OpenReadStream(ctx context.Context, realPath string) (io.ReadCloser, error)
	// ListSystemAccounts 系统用户/组候选清单实时读取（D-14）。
	ListSystemAccounts(ctx context.Context) (SystemAccounts, error)
	// EnsureDir 保证目录存在（MkdirAll 语义；trash 目录惰性建立用）。
	EnsureDir(ctx context.Context, realPath string) error
	// SizeOf 累计大小（文件=自身；目录=子树累计，trash 入站登记 size 列语义）。
	SizeOf(ctx context.Context, realPath string) (int64, error)
	// Exists 存在性探测（不跟随符号链接的 Lstat 语义；冲突预检用）。
	Exists(ctx context.Context, realPath string) (bool, error)
	// RemoveSingle 删除单个条目（不递归；还原/上传覆盖前清理文件/空场景用）。
	RemoveSingle(ctx context.Context, realPath string) error

	// ---- v1.3（B3）----
	// SearchTree 目录内名称搜索（D-21）：不跟随符号链接；跳过 excludedDirs
	// 与 .dougong-trash/；recursive=false 仅列直接子项；名称包含匹配不区分
	// 大小写；结果按 path 升序；命中达 maxResults 或扫描达 maxScanned 即停并
	// 置 Truncated=true。
	SearchTree(ctx context.Context, realDir, q string, recursive bool,
		maxResults, maxScanned int, excludedDirs []string) (SearchResult, error)
	// WalkUsage 目录占用统计（D-24）：不跟随符号链接；跳过 excludedDirs；
	// .dougong-trash/ 在目录内时计入占用；读取失败条目跳过并置 Partial=true。
	WalkUsage(ctx context.Context, realDir string, excludedDirs []string) (UsageResult, error)
	// WriteVersionBlob 版本内容原子写（相对面板数据目录 file-versions/ 的
	// relPath；临时文件+rename，0644）。
	WriteVersionBlob(relPath string, data []byte) error
	// ReadVersionBlob 读取版本内容（limit>0 时至多 limit 字节）。
	ReadVersionBlob(relPath string, limit int64) ([]byte, error)
	// RemoveVersionBlob 删除版本内容文件（不存在视为成功）。
	RemoveVersionBlob(relPath string) error
}

// 哨兵错误（fs 通道错误的细粒度语义；service 映射为 FILE_003/FILE_012/FILE_013）。
var (
	// ErrEntryNotExist 目标条目不存在（Lstat/Stat ENOENT）。
	ErrEntryNotExist = errSentinel("fs: entry not exists")
	// ErrNotADirectory 目标不是目录。
	ErrNotADirectory = errSentinel("fs: not a directory")
	// ErrIsDirectory 目标是目录（期望文件的场景：download/content）。
	ErrIsDirectory = errSentinel("fs: is a directory")
	// ErrCrossDeviceRename 跨设备 rename（EXDEV，调用方降级 D-15）。
	ErrCrossDeviceRename = errSentinel("fs: cross-device rename")
	// ErrUnsupportedPlatform 平台不支持的操作（windows 退化路径，A-F7）。
	ErrUnsupportedPlatform = errSentinel("fs: unsupported on this platform")
)

type errSentinel string

func (e errSentinel) Error() string { return string(e) }
