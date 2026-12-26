package fileman

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storefileman "github.com/dougong/dougong/backend/internal/store/fileman"
)

// AuditRecorder 是审计 OHS 契约（*audit.Service 实现；R-03，D-09 非同事务
// 降级语义 + 两处同事务例外经 TxStore.Audit 直写）。
type AuditRecorder interface {
	Record(ctx context.Context, e audit.Entry) error
}

// Service 是文件管理器门面（22 接口的业务承载；handler 薄壳，不感知 HTTP）。
// 各领域服务方法按文件分置：projector（entry/list）、scope（path-scope）、
// transfer（上传/分块/下载）、edit（在线编辑）、entry（整理动作）、meta
// （chmod/chown/候选）、archive（压缩/解压）、trash（回收站）、trashintake
// （被依赖契约 TrashIntake，v1.2 §4.3）。
type Service struct {
	gw     FSGateway
	store  *storefileman.Store
	audit  AuditRecorder
	guard  *PathScopeGuard
	chunks *ChunkStore
	clock  func() time.Time
	// chmodRecursiveLimit 递归 chmod 子树条目数上限（D-17；默认为编译期
	// 常量 ChmodRecursiveMaxEntries，可注入覆盖供测试）。
	chmodRecursiveLimit int
	// 目录打包下载上限（默认为编译期常量；测试可收紧，生产不改）。
	archiveDownloadMaxFiles int
	archiveDownloadMaxBytes int64
	// panelOwnedDirs 面板自有目录清单（v1.2 Gate 1 补强：PANEL_OWNED_DIRS，
	// 装配期由 main 注入——取值权威在 site-mgmt 侧 api-site-mgmt.md §3.4，
	// 本模块不自行推断、不写死路径）。保护判定见 trashintake.go。
	panelOwnedDirs atomic.Pointer[[]string]
	// v1.3（B3）：版本历史裁剪/恢复串行锁与配额评估串行锁（D-22/D-24）。
	versionMu   sync.Mutex
	quotaEvalMu sync.Mutex
	// 配额后台评估时序（默认编译期常量；测试可收紧注入）。
	quotaEvalFirstDelay time.Duration
	quotaEvalInterval   time.Duration
	quotaEvalTimeout    time.Duration
}

// New 构造服务（clock 为 nil 用 time.Now；rec 为审计 OHS，R-03）。
// guard 由 main 启动时自 fs_path_scope 加载注入（D-02 内存副本）。
func New(gw FSGateway, st *storefileman.Store, rec AuditRecorder, guard *PathScopeGuard) *Service {
	if guard == nil {
		guard = NewGuard(ScopeConfig{RootPath: "/"}) // 防御默认（正常装配必传）
	}
	empty := []string(nil)
	s := &Service{
		gw:                      gw,
		store:                   st,
		audit:                   rec,
		guard:                   guard,
		chunks:                  NewChunkStore(time.Now),
		clock:                   time.Now,
		chmodRecursiveLimit:     ChmodRecursiveMaxEntries,
		archiveDownloadMaxFiles: ArchiveDownloadMaxFiles,
		archiveDownloadMaxBytes: ArchiveDownloadMaxBytes,
		quotaEvalFirstDelay:     QuotaEvalFirstDelay,
		quotaEvalInterval:       QuotaEvalInterval,
		quotaEvalTimeout:        QuotaEvalTimeout,
	}
	s.panelOwnedDirs.Store(&empty)
	return s
}

// SetPanelOwnedDirs 注入面板自有目录清单（PANEL_OWNED_DIRS，v1.2 Gate 1
// 补强；装配期调用一次）：TrashIntake 对清单内目录及其上下级恒拒
// FILE_016 reason=protected。传 nil/空清单=仅文件系统根、系统关键目录
// （TRASH_PROTECTED_DIRS）、面板数据目录与回收站目录防线生效。
func (s *Service) SetPanelOwnedDirs(dirs []string) {
	cp := append([]string(nil), dirs...)
	s.panelOwnedDirs.Store(&cp)
}

// panelOwned 返回当前注入的面板自有目录副本。
func (s *Service) panelOwned() []string {
	return *s.panelOwnedDirs.Load()
}

// Guard 暴露守卫（main 启动加载/装配与 api 层测试使用）。
func (s *Service) Guard() *PathScopeGuard { return s.guard }

// SetClock 替换服务与分块仓库共用的时钟（测试注入；nil 恢复 time.Now）。
func (s *Service) SetClock(clock func() time.Time) {
	if clock == nil {
		clock = time.Now
	}
	s.clock = clock
	s.chunks.setClock(clock)
}

// SetArchiveDownloadLimits 收紧目录打包下载上限（测试用；非正值忽略，
// 生产保持 ArchiveDownloadMaxFiles / ArchiveDownloadMaxBytes）。
func (s *Service) SetArchiveDownloadLimits(maxFiles int, maxBytes int64) {
	if maxFiles > 0 {
		s.archiveDownloadMaxFiles = maxFiles
	}
	if maxBytes > 0 {
		s.archiveDownloadMaxBytes = maxBytes
	}
}

func (s *Service) archiveFileCap() int {
	if s.archiveDownloadMaxFiles > 0 {
		return s.archiveDownloadMaxFiles
	}
	return ArchiveDownloadMaxFiles
}

func (s *Service) archiveByteCap() int64 {
	if s.archiveDownloadMaxBytes > 0 {
		return s.archiveDownloadMaxBytes
	}
	return ArchiveDownloadMaxBytes
}

// SetQuotaEvaluatorTiming 收紧配额后台评估时序（测试注入；非正值忽略）。
func (s *Service) SetQuotaEvaluatorTiming(firstDelay, interval, timeout time.Duration) {
	if firstDelay > 0 {
		s.quotaEvalFirstDelay = firstDelay
	}
	if interval > 0 {
		s.quotaEvalInterval = interval
	}
	if timeout > 0 {
		s.quotaEvalTimeout = timeout
	}
}

// ChunkSweeper 暴露分块任务清理循环（main 以 goroutine 编排，G-06 唯一
// 退出路径=ctx 取消；未完成上传在最后活动后保留 ChunkTaskTTL）。
func (s *Service) ChunkSweeper(ctx context.Context, interval time.Duration) error {
	return s.chunks.RunSweeper(ctx, s.gw, interval)
}

// TrashCleanupSweeper 按间隔清理回收站里超过保留天数的条目（main 以
// goroutine 编排；启动先跑一轮，之后按 interval 重复；ctx 取消即退出）。
// 设置关闭时每轮都是空操作。interval ≤ 0 时按 24 小时。
func (s *Service) TrashCleanupSweeper(ctx context.Context, interval time.Duration) error {
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	s.sweepTrash(ctx)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.sweepTrash(ctx)
		}
	}
}

func (s *Service) sweepTrash(ctx context.Context) {
	n, err := s.CleanupExpiredTrash(ctx, s.clock())
	if err != nil {
		slog.WarnContext(ctx, "file-manager: trash cleanup", "purged", n, "err", err)
		return
	}
	if n > 0 {
		slog.InfoContext(ctx, "file-manager: trash cleanup", "purged", n)
	}
}

// ---- 审计（D-09：文件系统操作审计非同事务，失败重试一次、仍失败记面板
// 运行日志兜底；下载 category=security，D-08；其余变更类 change） ----

// auditAction 记录一条操作审计（恰好一条原则；A-F10：FILE_002 越界访问
// 拒绝零审计——由调用方在记审计前判定）。
func (s *Service) auditAction(ctx context.Context, actor *authsvc.Identity,
	category, action, objectType, objectID, result string, detail any) {
	entry := buildAuditEntry(actor, category, action, objectType, objectID, result, detail)
	if err := s.audit.Record(ctx, entry); err != nil {
		if err := s.audit.Record(ctx, entry); err != nil { // 重试一次（D-09）
			slog.WarnContext(ctx, "file-manager: audit record degraded to runtime log",
				"action", action, "object", objectID, "result", result, "err", err)
		}
	}
}

// buildAuditEntry 组装审计四要素载荷（操作者快照；web 来源）。
func buildAuditEntry(actor *authsvc.Identity, category, action, objectType, objectID, result string, detail any) audit.Entry {
	e := audit.Entry{
		Category:   category,
		Action:     action,
		ObjectType: objectType,
		ObjectID:   objectID,
		Detail:     detail,
		Result:     result,
		Source:     audit.SourceWeb,
	}
	if actor != nil {
		uid := actor.UserID
		e.ActorID = &uid
		e.ActorName = actor.Username
	} else { // 防御：AuthRequired 链路下不可达
		e.ActorName = "unknown"
	}
	return e
}

// detailError 构造审计 detail 的 {error: FILE 码} 载荷（失败留痕，A-S5 先例）。
func detailError(err error) map[string]any {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return map[string]any{"error": ec.Symbol()}
	}
	return map[string]any{"error": err.Error()}
}

// isScopeReject 判定是否路径越界拒绝（D-01：越界拒绝不记审计，A-F10）。
func isScopeReject(err error) bool {
	var ec *errcode.Error
	return errors.As(err, &ec) && ec.Symbol() == errcode.ErrFilePathOutOfScope.Symbol()
}

// ---- 错误映射 ----

// mapFSErr fs 通道错误 → FILE 错误码（FILE_013 语义归一，data.reason 粗分
// permission_denied/io_error/unsupported_platform；全量细节进结构化日志）。
func (s *Service) mapFSErr(err error) error {
	switch {
	case errors.Is(err, ErrEntryNotExist):
		return errcode.ErrFileEntryNotFound
	case errors.Is(err, ErrNotADirectory):
		return errcode.ErrFileNotADirectory
	case errors.Is(err, ErrIsDirectory):
		return errcode.ErrFileNotADirectory
	case errors.Is(err, ErrUnsupportedPlatform):
		return errcode.ErrFilesystem.WithData(ReasonData{Reason: "unsupported_platform"})
	case errors.Is(err, fs.ErrPermission):
		return errcode.ErrFilesystem.WithData(ReasonData{Reason: "permission_denied"})
	default:
		return errcode.ErrFilesystem.WithData(ReasonData{Reason: "io_error"})
	}
}

// mapResolveErr guard 解析错误映射：fs.ErrNotExist → notExistCode（各接口
// 语义不同：单点动作 FILE_003 / 目录类 FILE_012，A-F16）；errcode（FILE_001
// 形态 / FILE_002 越界）原样透传；其余按 fs 错误归一。
func (s *Service) mapResolveErr(err error, notExistCode *errcode.Error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return notExistCode
	}
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec // FILE_001 / FILE_002（guard 产出的契约错误）
	}
	return s.mapFSErr(fmt.Errorf("resolve: %w", err))
}
