package fileman

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storefileman "github.com/dougong/dougong/backend/internal/store/fileman"
)

// VersionService（v1.3 D-22，api-file-manager.md §4.4）：文件版本历史留存/
// 查看/恢复/设置/裁剪与路径跟随。版本内容存面板数据目录 file-versions/
// （经 FSGateway 版本存储三方法）。

// InitVersionSettings 启动 EnsureSingleton：幂等写入默认单行（不覆盖用户
// 已改值；迁移 044 不含种子行）。main 启动期调用。
func (s *Service) InitVersionSettings(ctx context.Context) error {
	if err := s.store.VersionSetting().EnsureSingleton(ctx,
		VersionKeepDefault, VersionCapacityDefault, s.clock()); err != nil {
		return fmt.Errorf("file-manager: ensure version setting: %w", err)
	}
	return nil
}

// versionStorageRelpath 生成版本内容相对路径 {file_sha16}/{unixnano}-{rand8}.bin。
func versionStorageRelpath(realPath string, at time.Time) (string, error) {
	sum := sha256.Sum256([]byte(realPath))
	sha16 := hex.EncodeToString(sum[:])[:16]
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("version relpath rand: %w", err)
	}
	return filepath.ToSlash(filepath.Join(sha16,
		fmt.Sprintf("%d-%s.bin", at.UnixNano(), hex.EncodeToString(buf)))), nil
}

func operatorOf(actor *authsvc.Identity) (id *int64, name string) {
	if actor == nil {
		return nil, "system"
	}
	uid := actor.UserID
	return &uid, actor.Username
}

// recordSnapshotLocked 写入版本内容（先内容文件后 INSERT，I-13）；调用方持
// versionMu。
func (s *Service) recordSnapshotLocked(ctx context.Context, realPath string, data []byte,
	actor *authsvc.Identity, at time.Time) (int64, error) {
	rel, err := versionStorageRelpath(realPath, at)
	if err != nil {
		return 0, err
	}
	if err := s.gw.WriteVersionBlob(rel, data); err != nil {
		return 0, fmt.Errorf("write version blob: %w", err)
	}
	opID, opName := operatorOf(actor)
	v := storefileman.FileVersion{
		FilePath:       realPath,
		Size:           int64(len(data)),
		StorageRelpath: rel,
		OperatorID:     opID,
		OperatorName:   opName,
		CreatedAt:      at,
	}
	if err := s.store.Version().Insert(ctx, &v); err != nil {
		if rerr := s.gw.RemoveVersionBlob(rel); rerr != nil {
			slog.WarnContext(ctx, "file-manager: clean version blob after insert failure",
				"relpath", rel, "err", rerr)
		}
		return 0, fmt.Errorf("insert version row: %w", err)
	}
	return v.ID, nil
}

// deleteVersionRow 先删内容文件后删记录（I-13）；内容文件缺失视为成功。
func (s *Service) deleteVersionRow(ctx context.Context, v storefileman.FileVersion) bool {
	if err := s.gw.RemoveVersionBlob(v.StorageRelpath); err != nil {
		slog.WarnContext(ctx, "file-manager: remove version blob failed",
			"id", v.ID, "relpath", v.StorageRelpath, "err", err)
		return false
	}
	if err := s.store.Version().DeleteByID(ctx, v.ID); err != nil {
		slog.WarnContext(ctx, "file-manager: delete version row failed", "id", v.ID, "err", err)
		return false
	}
	return true
}

// pruneVersionsLocked 按设置裁剪（先每文件 keepPerFile，再全局 capacityBytes；
// 先删内容文件后删记录）；调用方持 versionMu。
func (s *Service) pruneVersionsLocked(ctx context.Context) (int, error) {
	setting, err := s.store.VersionSetting().GetOrDefault(ctx,
		VersionKeepDefault, VersionCapacityDefault)
	if err != nil {
		return 0, err
	}
	all, err := s.store.Version().ListAll(ctx) // created_at ASC, id ASC
	if err != nil {
		return 0, err
	}
	pruned := 0
	perFile := map[string]int{}
	for _, v := range all {
		perFile[v.FilePath]++
		if perFile[v.FilePath] > setting.KeepPerFile {
			if s.deleteVersionRow(ctx, v) {
				pruned++
			}
		}
	}
	// 全局容量：重读剩余最旧在前，逐条删至 ≤ capacity。
	remaining, err := s.store.Version().ListAll(ctx)
	if err != nil {
		return pruned, err
	}
	var used int64
	for _, v := range remaining {
		used += v.Size
	}
	for _, v := range remaining {
		if used <= setting.CapacityBytes {
			break
		}
		if used-v.Size < 0 {
			break
		}
		if s.deleteVersionRow(ctx, v) {
			used -= v.Size
			pruned++
		} else {
			break
		}
	}
	return pruned, nil
}

// recordContentVersion 内容保存/恢复链路留存写前内容（失败仅记日志，调用方
// 按 I-14 降级）。返回版本 id 与是否成功。
func (s *Service) recordContentVersion(ctx context.Context, target string, oldData []byte,
	actor *authsvc.Identity) (int64, bool) {
	if int64(len(oldData)) > EditSizeLimit {
		return 0, false
	}
	s.versionMu.Lock()
	defer s.versionMu.Unlock()
	id, err := s.recordSnapshotLocked(ctx, target, oldData, actor, s.clock())
	if err != nil {
		slog.WarnContext(ctx, "file-manager: record version snapshot failed",
			"path", target, "err", err)
		return 0, false
	}
	if _, perr := s.pruneVersionsLocked(ctx); perr != nil {
		slog.WarnContext(ctx, "file-manager: prune versions failed after record",
			"path", target, "err", perr)
	}
	return id, true
}

// followVersionPath rename/move 成功后跟随更新版本路径（失败只记日志，D-22 ⑤）。
func (s *Service) followVersionPath(ctx context.Context, oldPath, newPath string, prefix bool) {
	var err error
	if prefix {
		err = s.store.Version().UpdatePathPrefix(ctx, oldPath, newPath)
	} else {
		err = s.store.Version().UpdatePath(ctx, oldPath, newPath)
	}
	if err != nil {
		slog.WarnContext(ctx, "file-manager: follow version path failed",
			"old", oldPath, "new", newPath, "prefix", prefix, "err", err)
	}
}

// dropVersionsForPath 清理某路径（或目录前缀）的全部版本记录与内容文件
// （覆盖写通道与回收站清空/自动清理同步清理，D-22 ⑤；失败只记日志）。
func (s *Service) dropVersionsForPath(ctx context.Context, path string) {
	if path == "" {
		return
	}
	s.versionMu.Lock()
	defer s.versionMu.Unlock()
	rows, err := s.store.Version().ListByPathPrefix(ctx, path)
	if err != nil {
		slog.WarnContext(ctx, "file-manager: list versions for cleanup failed", "path", path, "err", err)
		return
	}
	for _, v := range rows {
		s.deleteVersionRow(ctx, v)
	}
}

// ---- 接口：GET /files/version/list ----

// VersionList GET /files/version/list（admin）：版本清单 + 当前设置与全局已用。
func (s *Service) VersionList(ctx context.Context, path string) (*VersionListData, error) {
	real, err := s.guard.Resolve(path)
	if err != nil {
		return nil, s.mapResolveErr(err, errcode.ErrFileEntryNotFound)
	}
	snap, err := s.gw.Stat(ctx, real)
	if err != nil {
		return nil, s.mapFSErr(err)
	}
	if snap.EntryType == TypeDirectory {
		return nil, errcode.ErrFileNotADirectory
	}
	rows, err := s.store.Version().ListByPath(ctx, real)
	if err != nil {
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	items := make([]VersionItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, VersionItem{
			ID:           r.ID,
			Size:         r.Size,
			CreatedAt:    formatTS(r.CreatedAt),
			OperatorName: r.OperatorName,
		})
	}
	retention, err := s.versionRetention(ctx)
	if err != nil {
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	return &VersionListData{Path: real, Items: items, Total: len(items), Retention: retention}, nil
}

func (s *Service) versionRetention(ctx context.Context) (VersionRetention, error) {
	setting, err := s.store.VersionSetting().GetOrDefault(ctx,
		VersionKeepDefault, VersionCapacityDefault)
	if err != nil {
		return VersionRetention{}, err
	}
	used, err := s.store.Version().SumSize(ctx)
	if err != nil {
		return VersionRetention{}, err
	}
	count, err := s.store.Version().Count(ctx)
	if err != nil {
		return VersionRetention{}, err
	}
	return VersionRetention{
		KeepPerFile:   setting.KeepPerFile,
		CapacityBytes: setting.CapacityBytes,
		UsedBytes:     used,
		VersionCount:  count,
	}, nil
}

// ---- 接口：GET /files/version/content ----

// VersionContent GET /files/version/content（admin）：预览版本内容；含 NUL 或
// 非 UTF-8 返回 binary=true, content=""（不截断不猜测）。
func (s *Service) VersionContent(ctx context.Context, id int64) (*VersionContentData, error) {
	row, err := s.store.Version().GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errcode.ErrFileVersionNotFound
		}
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	data, rerr := s.gw.ReadVersionBlob(row.StorageRelpath, EditSizeLimit)
	if rerr != nil {
		if errors.Is(rerr, ErrEntryNotExist) {
			return nil, errcode.ErrFileVersionNotFound
		}
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "io_error"})
	}
	binary := false
	content := ""
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		binary = true
	} else {
		content = string(data)
	}
	return &VersionContentData{
		ID:           row.ID,
		Path:         row.FilePath,
		Size:         row.Size,
		CreatedAt:    formatTS(row.CreatedAt),
		OperatorName: row.OperatorName,
		Content:      content,
		Binary:       binary,
	}, nil
}

// ---- 接口：POST /files/version/restore ----

// VersionRestore POST /files/version/restore（admin+CSRF）：版本存在（FILE_018）
// → 关联路径 PathScopeGuard（FILE_002）→ 文件存在（FILE_003）→ 目标版本内容
// → 当前内容相同则幂等成功；否则留存当前内容为新版本（失败中止且当前不动）
// → 原子写回目标版本内容 → 裁剪 → 审计 file_version_restored。
func (s *Service) VersionRestore(ctx context.Context, actor *authsvc.Identity, id int64) (*VersionRestoreData, error) {
	row, err := s.store.Version().GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errcode.ErrFileVersionNotFound
		}
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	real, err := s.guard.Resolve(row.FilePath)
	if err != nil {
		return nil, s.mapResolveErr(err, errcode.ErrFileEntryNotFound)
	}
	snap, err := s.gw.Stat(ctx, real)
	if err != nil {
		if errors.Is(err, ErrEntryNotExist) {
			return nil, errcode.ErrFileEntryNotFound
		}
		return nil, s.mapFSErr(err)
	}
	if snap.EntryType == TypeDirectory {
		return nil, errcode.ErrFileNotADirectory
	}
	targetData, rerr := s.gw.ReadVersionBlob(row.StorageRelpath, EditSizeLimit)
	if rerr != nil {
		if errors.Is(rerr, ErrEntryNotExist) {
			return nil, errcode.ErrFileVersionNotFound
		}
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "io_error"})
	}
	if snap.Size > EditSizeLimit {
		return nil, errcode.ErrFileTooLarge.WithData(ReasonData{
			Reason: i18n.T(ctx, "当前文件超过版本留存上限，无法安全恢复",
				"The current file exceeds the version retention limit and cannot be restored safely"),
		})
	}
	currentData, rerr := s.gw.ReadFile(ctx, real, EditSizeLimit)
	if rerr != nil {
		return nil, s.mapFSErr(rerr)
	}
	if bytes.Equal(currentData, targetData) {
		return &VersionRestoreData{
			Path:              real,
			RestoredVersionID: id,
			PreviousVersionID: nil,
			Changed:           false,
			Size:              snap.Size,
			Mtime:             formatTS(snap.Mtime),
		}, nil
	}
	// 先留存当前内容为新版本（失败则中止恢复、当前文件不动）。
	s.versionMu.Lock()
	prevID, recErr := s.recordSnapshotLocked(ctx, real, currentData, actor, s.clock())
	s.versionMu.Unlock()
	if recErr != nil {
		s.auditAction(ctx, actor, audit.CategoryChange, ActionFileVersionRestored,
			ObjectTypeFileEntry, real, audit.ResultFailure, detailError(
				errcode.ErrFilesystem.WithData(ReasonData{Reason: "version_record_failed"})))
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "version_record_failed"})
	}
	if werr := s.gw.WriteFileAtomic(ctx, real, targetData); werr != nil {
		s.auditAction(ctx, actor, audit.CategoryChange, ActionFileVersionRestored,
			ObjectTypeFileEntry, real, audit.ResultFailure, detailError(s.mapFSErr(werr)))
		return nil, s.mapFSErr(werr)
	}
	s.versionMu.Lock()
	if _, perr := s.pruneVersionsLocked(ctx); perr != nil {
		slog.WarnContext(ctx, "file-manager: prune versions after restore failed",
			"path", real, "err", perr)
	}
	s.versionMu.Unlock()
	after, serr := s.gw.Stat(ctx, real)
	if serr != nil {
		return nil, s.mapFSErr(serr)
	}
	s.auditAction(ctx, actor, audit.CategoryChange, ActionFileVersionRestored,
		ObjectTypeFileEntry, real, audit.ResultSuccess, map[string]any{
			"path": real, "versionId": id, "previousVersionId": prevID, "size": after.Size,
		})
	return &VersionRestoreData{
		Path:              real,
		RestoredVersionID: id,
		PreviousVersionID: &prevID,
		Changed:           true,
		Size:              after.Size,
		Mtime:             formatTS(after.Mtime),
	}, nil
}

// ---- 接口：GET /files/version/setting · POST /files/version/setting-save ----

// VersionSetting GET /files/version/setting（admin）。
func (s *Service) VersionSetting(ctx context.Context) (*VersionSettingData, error) {
	ret, err := s.versionRetention(ctx)
	if err != nil {
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	return &VersionSettingData{
		KeepPerFile:   ret.KeepPerFile,
		CapacityBytes: ret.CapacityBytes,
		UsedBytes:     ret.UsedBytes,
		VersionCount:  ret.VersionCount,
	}, nil
}

// VersionSettingSave POST /files/version/setting-save（admin+CSRF）：范围
// 校验（AUTH_012 字段级）→ 保存 → 立即按新设置裁剪 → 审计。
func (s *Service) VersionSettingSave(ctx context.Context, actor *authsvc.Identity,
	keepPerFile int, capacityBytes int64) (*VersionSettingSaveData, error) {
	if keepPerFile < VersionKeepMin || keepPerFile > VersionKeepMax {
		err := errcode.ErrValidation.WithFields(errcode.Field(
			"keepPerFile", "每文件保留版数须在 1~100 之间", "Versions kept per file must be between 1 and 100"))
		s.auditAction(ctx, actor, audit.CategoryChange, ActionFileVersionSettingUpdated,
			ObjectTypeFileVersionConfig, "1", audit.ResultFailure, detailError(err))
		return nil, err
	}
	if capacityBytes < VersionCapacityMin || capacityBytes > VersionCapacityMax {
		err := errcode.ErrValidation.WithFields(errcode.Field(
			"capacityBytes", "总容量上限须在 64MiB~10GiB 之间（字节）",
			"Total capacity must be between 64MiB and 10GiB (bytes)"))
		s.auditAction(ctx, actor, audit.CategoryChange, ActionFileVersionSettingUpdated,
			ObjectTypeFileVersionConfig, "1", audit.ResultFailure, detailError(err))
		return nil, err
	}
	s.versionMu.Lock()
	err := s.store.VersionSetting().Upsert(ctx, keepPerFile, capacityBytes, s.clock())
	pruned := 0
	if err == nil {
		var perr error
		pruned, perr = s.pruneVersionsLocked(ctx)
		if perr != nil {
			slog.WarnContext(ctx, "file-manager: prune versions after setting save failed", "err", perr)
		}
	}
	s.versionMu.Unlock()
	if err != nil {
		s.auditAction(ctx, actor, audit.CategoryChange, ActionFileVersionSettingUpdated,
			ObjectTypeFileVersionConfig, "1", audit.ResultFailure, detailError(err))
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	used, _ := s.store.Version().SumSize(ctx)
	count, _ := s.store.Version().Count(ctx)
	s.auditAction(ctx, actor, audit.CategoryChange, ActionFileVersionSettingUpdated,
		ObjectTypeFileVersionConfig, "1", audit.ResultSuccess, map[string]any{
			"keepPerFile": keepPerFile, "capacityBytes": capacityBytes, "prunedCount": pruned,
		})
	return &VersionSettingSaveData{
		KeepPerFile:   keepPerFile,
		CapacityBytes: capacityBytes,
		UsedBytes:     used,
		VersionCount:  count,
		PrunedCount:   pruned,
	}, nil
}
