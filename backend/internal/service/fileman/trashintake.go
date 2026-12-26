package fileman

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storefileman "github.com/dougong/dougong/backend/internal/store/fileman"
)

// TrashIntake 是被依赖契约「目录移入回收站」（v1.2 §4.3，由本模块 Service
// 实现，main 装配期注入消费方；无 HTTP 入口）——供进程内受信模块把其管理的
// 一个绝对路径目录移入文件管理回收站（首个消费方 site-mgmt：删除站点时连
// 网站根目录一起处理）。调用方负责操作者权限校验与路径范围的业务判断；本
// 契约不做会话/角色校验、不做受管根（fs_path_scope）校验，只做结构性校验。
//
// 注：契约定义处的 `*authsvc.Identity` 为包别名记法，实际类型为
// internal/service/auth（package auth）的 auth.Identity。
type TrashIntake interface {
	// CheckTrashable 预检：运行与 TrashDirectory 相同的结构性校验，只读、
	// 不做任何变更；通过返回 nil，不通过返回对应错误（FILE_001/003/012 或
	// FILE_016 data.reason）。只收 dirPath，不校验 source/sourceRef。
	CheckTrashable(ctx context.Context, dirPath string) error

	// TrashDirectory 把 dirPath 指向的目录移入回收站并登记 trash_entry；
	// 成功返回条目标识与展示路径。执行前重跑全部结构性校验；任何不通过或
	// 失败均零变更（目录留在原位）。跨文件系统拒绝、不复制（D-20）。
	TrashDirectory(ctx context.Context, req TrashDirectoryRequest) (*TrashDirectoryResult, error)
}

// TrashDirectoryRequest 是 TrashDirectory 入参（DirPath 与 Source 必填）。
type TrashDirectoryRequest struct {
	// DirPath 绝对路径目录，取自调用方自己的记录（如站点配置的 root），
	// 不是浏览器原样输入。
	DirPath string
	// Source 来源编码：已登记取值 file_manager | site_mgmt；调用方不得传
	// file_manager（该值仅本模块 HTTP 删除路径使用）。
	Source string
	// SourceRef 来源补充标识，可空（如站点主域名；≤255 字符；仅用于回收
	// 站列表展示）。
	SourceRef string
	// Actor 发起者（执行删除站点的管理员）；nil = 系统发起（operator_name
	// 记 "system"）。
	Actor *authsvc.Identity
}

// TrashDirectoryResult 是 TrashDirectory 返回值。
type TrashDirectoryResult struct {
	// TrashID trash_entry.id——回收站条目标识（调用方可记入其业务审计 detail）。
	TrashID int64
	// OriginalPath 展示路径：入站时的真实路径（回收站列表显示；还原的目标位置）。
	OriginalPath string
	// Size 目录累计大小（入站时快照）。
	Size int64
}

// 编译期断言：Service 实现被依赖契约（main 装配期注入消费方）。
var _ TrashIntake = (*Service)(nil)

// CheckTrashable 实现 TrashIntake 预检（§4.3：只读、零变更；只收 dirPath，
// 来源两项仅 TrashDirectory 执行——Gate 1 I-07）。
func (s *Service) CheckTrashable(ctx context.Context, dirPath string) error {
	_, err := s.validateIntakeTarget(ctx, dirPath)
	return err
}

// TrashDirectory 实现 TrashIntake 执行（§4.3 执行步骤 ①~⑥）：
// 校验 → 生成标识与大小统计 → 确保回收站目录 → rename 原子入站 → 同事务
// 登记 + file_deleted 审计 → 返回；登记失败补偿移回原位。
func (s *Service) TrashDirectory(ctx context.Context, req TrashDirectoryRequest) (*TrashDirectoryResult, error) {
	// 第 1 步（来源两项，仅 TrashDirectory 执行；§4.3 校验顺序表注）。
	if req.Source == TrashSourceFileManager || !isRegisteredTrashSource(req.Source) {
		return nil, errcode.ErrFileInvalidPath.WithFields(errcode.Field(
			"source", "来源编码未登记或不可由调用方使用",
			"Source code is not registered or cannot be used by the caller"))
	}
	if len([]rune(req.SourceRef)) > TrashSourceRefMax {
		return nil, errcode.ErrFileInvalidPath.WithFields(errcode.Field(
			"sourceRef", "来源补充标识超过 255 字符", "Source reference exceeds 255 characters"))
	}
	// 第 1~6 步结构性校验（执行前重校）。
	real, err := s.validateIntakeTarget(ctx, req.DirPath)
	if err != nil {
		return nil, err
	}
	trashDir, err := s.guard.TrashDir()
	if err != nil {
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "io_error"})
	}
	// ② 生成 trash_name（D-15）+ 目录累计大小（遍历子树，耗时随目录规模
	// 增长——Gate 1 I-09；调用方可传带超时的 ctx，超时按失败处理零变更）。
	now := s.clock()
	trashName, err := generateTrashName(now)
	if err != nil {
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "io_error"})
	}
	size, err := s.gw.SizeOf(ctx, real)
	if err != nil {
		return nil, s.intakeExecFail(ctx, req, real, s.mapFSErr(err))
	}
	// ③ 确保回收站目录存在。
	if err := s.gw.EnsureDir(ctx, trashDir); err != nil {
		return nil, s.intakeExecFail(ctx, req, real, s.mapFSErr(err))
	}
	// ④ rename 原子入站（同文件系统由校验保证不遇 EXDEV；D-20 拒绝不复制
	// ——EXDEV 为设备号不可得时的兜底判定，同样拒绝、零变更）。
	trashPath := trashPathOf(trashDir, trashName)
	if err := s.gw.Rename(ctx, real, trashPath); err != nil {
		if errors.Is(err, ErrCrossDeviceRename) {
			return nil, errcode.ErrFileDirNotTrashable.WithData(ReasonData{Reason: ReasonCrossDev})
		}
		return nil, s.intakeExecFail(ctx, req, real, s.mapFSErr(err))
	}
	// ⑤ 同事务登记 + 入站审计（I-01/I-12/D-19：file_deleted 归本模块）。
	entry := storefileman.TrashEntry{
		OriginalPath: real,
		TrashName:    trashName,
		EntryType:    storefileman.EntryTypeDirectory,
		Size:         size,
		OperatorName: "system", // nil Actor=系统发起（D-19）
		Source:       req.Source,
	}
	if req.SourceRef != "" {
		ref := req.SourceRef
		entry.SourceRef = &ref
	}
	if req.Actor != nil {
		uid := req.Actor.UserID
		entry.OperatorID = &uid
		entry.OperatorName = req.Actor.Username
	}
	detail := map[string]any{
		"source":  req.Source,
		"via":     "in_process",
		"trashId": entry.ID, // Insert 回填后即为真实值（Append 在 Insert 之后）
	}
	if req.SourceRef != "" {
		detail["sourceRef"] = req.SourceRef
	}
	tx, txErr := s.store.BeginTx(ctx)
	if txErr == nil {
		txErr = tx.Trash().Insert(ctx, &entry, now)
	}
	if txErr == nil {
		detail["trashId"] = entry.ID
		txErr = tx.Audit().Append(ctx, buildIntakeAuditEntry(req.Actor, real, detail), now)
	}
	if txErr == nil {
		txErr = tx.Commit()
	}
	if txErr != nil {
		if tx != nil {
			if rerr := tx.Rollback(); rerr != nil {
				slog.WarnContext(ctx, "file-manager: trash intake tx rollback", "err", rerr)
			}
		}
		// ⑤ 失败补偿：条目 rename 回原位（零变更承诺；补偿失败留孤儿由列表
		// 对账剔除，A-F13 同口径）。
		if cerr := s.gw.Rename(ctx, trashPath, real); cerr != nil {
			slog.ErrorContext(ctx, "file-manager: trash intake compensate failed (orphan left in trash)",
				"trashPath", trashPath, "original", real, "err", cerr)
		}
		return nil, s.intakeExecFail(ctx, req, real, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	return &TrashDirectoryResult{TrashID: entry.ID, OriginalPath: real, Size: size}, nil
}

// validateIntakeTarget 结构性校验（§4.3 六步，预检与执行同一套）：形态 →
// 存在 → 是目录且自身非符号链接 → 非受保护目录 → 非挂载点 → 与回收站同一
// 文件系统。通过返回真实路径（EvalSymlinks；original_path 与审计 object_id
// 记真实路径），任一不通过返回对应契约错误且零变更。
func (s *Service) validateIntakeTarget(ctx context.Context, dirPath string) (string, error) {
	// 1 形态：绝对路径、非空（Clean 折叠冗余段；R-14 同口径）。
	clean, err := validatePathForm(dirPath)
	if err != nil {
		return "", errcode.ErrFileInvalidPath.WithFields(errcode.Field(
			"dirPath", "路径形态非法（须为绝对路径且不含非法段）",
			"Invalid path form (must be absolute and contain no illegal segments)"))
	}
	// 2 存在（Lstat，不跟随最终符号链接）。
	info, err := os.Lstat(clean)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", errcode.ErrFileEntryNotFound
		}
		return "", s.mapFSErr(fmt.Errorf("intake lstat: %w", err))
	}
	// 3 是目录且自身不是符号链接（上级路径中的符号链接随后经 EvalSymlinks
	// 解析，记录真实路径——与 D-01 同口径）。
	if info.Mode()&fs.ModeSymlink != 0 {
		return "", errcode.ErrFileDirNotTrashable.WithData(ReasonData{Reason: ReasonSymlink})
	}
	if !info.IsDir() {
		return "", errcode.ErrFileNotADirectory
	}
	real, err := filepath.EvalSymlinks(clean)
	if err != nil {
		return "", s.mapFSErr(fmt.Errorf("intake resolve: %w", err))
	}
	// 4 受保护目录（真实路径）：文件系统根与系统关键目录精确匹配；面板自有
	// 目录（装配期注入）本身及其上下级；回收站目录本身/子目录/祖先。
	if s.isProtectedDir(real) {
		return "", errcode.ErrFileDirNotTrashable.WithData(ReasonData{Reason: ReasonProtected})
	}
	trashDir, err := s.guard.TrashDir()
	if err != nil {
		return "", errcode.ErrFilesystem.WithData(ReasonData{Reason: "io_error"})
	}
	if real == trashDir || isUnder(real, trashDir) || isUnder(trashDir, real) {
		return "", errcode.ErrFileDirNotTrashable.WithData(ReasonData{Reason: ReasonProtected})
	}
	// 5 不是挂载点（目录与其父目录在同一文件系统；设备号不可得时跳过——
	// 由第 6 步与 rename 兜底）。
	parent := filepath.Dir(real)
	if same, ok := sameDevice(real, parent); ok && !same {
		return "", errcode.ErrFileDirNotTrashable.WithData(ReasonData{Reason: ReasonMountPoint})
	}
	// 6 与回收站目录在同一文件系统（设备号比较；D-20 拒绝不复制；设备号
	// 不可得时以 rename 的 EXDEV 结果为准）。
	if same, ok := sameDevice(real, trashDir); ok && !same {
		return "", errcode.ErrFileDirNotTrashable.WithData(ReasonData{Reason: ReasonCrossDev})
	}
	return real, nil
}

// isProtectedDir 受保护目录判定（第 4 步前半）：文件系统根与系统关键目录
// （TRASH_PROTECTED_DIRS，真实路径精确匹配、非前缀）+ 面板自有目录
// （PANEL_OWNED_DIRS，装配期注入）本身及其上下级。
func (s *Service) isProtectedDir(real string) bool {
	for _, p := range TrashProtectedDirs {
		if real == filepath.Clean(p) {
			return true
		}
	}
	for _, owned := range s.panelOwned() {
		e := resolveProtectedCandidate(owned)
		if real == e || isUnder(e, real) || isUnder(real, e) {
			return true // 本身 / 上级（祖先）/ 下级（后代）
		}
	}
	return false
}

// resolveProtectedCandidate 把注入的保护目录归一为可比形态（可解析则取真实
// 路径；不可解析〔尚不存在〕退回 Clean 形态——防御性，装配注入的目录应存在）。
func resolveProtectedCandidate(p string) string {
	clean := filepath.Clean(p)
	if real, err := filepath.EvalSymlinks(clean); err == nil {
		return real
	}
	return clean
}

// isRegisteredTrashSource 来源编码是否已登记（TRASH_ENTRY_SOURCES；新调用方
// 须先登记编码，D-19）。
func isRegisteredTrashSource(source string) bool {
	switch source {
	case storefileman.TrashSourceSiteMgmt: // file_manager 由调用方禁用（已先行拒绝）
		return true
	default:
		return false
	}
}

// intakeExecFail 执行阶段失败的失败留痕（非同事务 OHS 通道，D-09；结构性
// 校验拒绝零审计——与 A-F10 越界拒绝同口径，业务侧留痕归调用方）。
func (s *Service) intakeExecFail(ctx context.Context, req TrashDirectoryRequest, real string, err error) error {
	actor := req.Actor
	detail := detailError(err)
	if reason := reasonOf(err); reason != "" {
		detail["reason"] = reason
	}
	s.auditAction(ctx, actor, audit.CategoryChange, ActionFileDeleted, ObjectTypeFileEntry,
		real, audit.ResultFailure, detail)
	return err
}

// reasonOf 提取契约错误的 data.reason（失败留痕载荷用）。
func reasonOf(err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		if data, ok := ec.Data().(ReasonData); ok {
			return data.Reason
		}
	}
	return ""
}

// buildIntakeAuditEntry 入站审计载荷（D-19：操作者=调用方传入的发起者，
// nil=系统发起记 "system"、来源记 system；动作码复用 file_deleted）。
func buildIntakeAuditEntry(actor *authsvc.Identity, objectID string, detail map[string]any) audit.Entry {
	e := audit.Entry{
		Category:   audit.CategoryChange,
		Action:     ActionFileDeleted,
		ObjectType: ObjectTypeFileEntry,
		ObjectID:   objectID,
		Detail:     detail,
		Result:     audit.ResultSuccess,
		Source:     audit.SourceWeb,
	}
	if actor != nil {
		uid := actor.UserID
		e.ActorID = &uid
		e.ActorName = actor.Username
	} else {
		e.ActorName = "system"
		e.Source = audit.SourceSystem
	}
	return e
}
