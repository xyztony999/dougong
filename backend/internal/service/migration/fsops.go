package migration

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/store/migration"
)

// fsops.go 收敛本模块的文件系统操作与摘要算法（api-migration.md §4.4.1 sha256
// 口径 P2；快照创建/校验/裁剪；移动而非删除；跨文件系统复制+校验+删除源）。

// emptySHA256 是空串的 SHA-256（空目录摘要口径，§4.4.1）。
const emptySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// sha256Hex 计算字节串 SHA-256 小写 hex。
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// digestReader 流式计算 r 的 SHA-256 与字节数。
func digestReader(r io.Reader) (string, int64, error) {
	h := sha256.New()
	n, err := io.Copy(h, r)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// digestFile 计算单文件内容 SHA-256 与大小（不跟随符号链接语义由调用方保证）。
func digestFile(fs FileOps, path string) (string, int64, error) {
	f, err := fs.Open(path)
	if err != nil {
		return "", 0, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	sum, n, err := digestReader(f)
	if err != nil {
		return "", 0, fmt.Errorf("digest %s: %w", path, err)
	}
	return sum, n, nil
}

// treeDigest 计算目录文件树摘要（§4.4.1：递归列出全部普通文件，不跟随符号
// 链接；按相对路径 UTF-8 字节序升序排序；逐行拼接 "<相对路径>\t<内容 SHA-256>\n"；
// 对该串计算 SHA-256；空目录=空串 SHA-256）。返回摘要、文件大小合计、文件数。
func treeDigest(fs FileOps, root string) (string, int64, int, error) {
	type entry struct {
		rel  string
		sha  string
		size int64
	}
	var entries []entry
	var walk func(dir, relBase string) error
	walk = func(dir, relBase string) error {
		items, err := fs.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("readdir %s: %w", dir, err)
		}
		for _, it := range items {
			name := it.Name()
			rel := name
			if relBase != "" {
				rel = relBase + "/" + name
			}
			full := filepath.Join(dir, name)
			mode := it.Type()
			if mode&os.ModeSymlink != 0 {
				// 不跟随符号链接：跳过（不计入文件树摘要）。
				continue
			}
			if it.IsDir() {
				if err := walk(full, rel); err != nil {
					return err
				}
				continue
			}
			if !mode.IsRegular() {
				continue
			}
			sha, size, err := digestFile(fs, full)
			if err != nil {
				return err
			}
			entries = append(entries, entry{rel: rel, sha: sha, size: size})
		}
		return nil
	}
	if err := walk(root, ""); err != nil {
		return "", 0, 0, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].rel < entries[j].rel })
	var b strings.Builder
	var total int64
	for _, e := range entries {
		b.WriteString(e.rel)
		b.WriteByte('\t')
		b.WriteString(e.sha)
		b.WriteByte('\n')
		total += e.size
	}
	return sha256Hex([]byte(b.String())), total, len(entries), nil
}

// digestPath 按清理对象类型计算摘要：目录用文件树摘要（§4.4.1），文件用内容
// SHA-256；返回摘要与大小。kind==directory 或实际为目录时走目录摘要。
func digestPath(fs FileOps, path, kind string) (string, int64, error) {
	info, err := fs.Lstat(path)
	if err != nil {
		return "", 0, fmt.Errorf("stat %s: %w", path, err)
	}
	if kind == CleanupKindDirectory || info.IsDir() {
		if !info.IsDir() {
			return "", 0, fmt.Errorf("路径 %s 不是目录，无法按目录摘要计算", path)
		}
		sha, size, _, err := treeDigest(fs, path)
		if err != nil {
			return "", 0, err
		}
		return sha, size, nil
	}
	return digestFile(fs, path)
}

// pathExists 判断路径存在（含符号链接本身）。
func pathExists(fs FileOps, path string) bool {
	if path == "" {
		return false
	}
	_, err := fs.Lstat(path)
	return err == nil
}

// copyFileTo 复制单文件（创建目标父目录；按源权限落盘）。
func copyFileTo(fs FileOps, src, dst string, perm fs.FileMode) (int64, error) {
	if err := fs.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return 0, fmt.Errorf("mkdir for %s: %w", dst, err)
	}
	in, err := fs.Open(src)
	if err != nil {
		return 0, fmt.Errorf("open source %s: %w", src, err)
	}
	defer func() { _ = in.Close() }()
	out, err := fs.Create(dst)
	if err != nil {
		return 0, fmt.Errorf("create target %s: %w", dst, err)
	}
	n, cerr := io.Copy(out, in)
	if cerr != nil {
		_ = out.Close()
		return 0, fmt.Errorf("copy %s -> %s: %w", src, dst, cerr)
	}
	if cerr := out.Close(); cerr != nil {
		return 0, fmt.Errorf("close target %s: %w", dst, cerr)
	}
	if perm != 0 {
		_ = fs.Chmod(dst, perm)
	}
	return n, nil
}

// copyTreeTo 递归复制目录（文件/目录/符号链接；不跟随符号链接）。
func copyTreeTo(fs FileOps, src, dst string) error {
	info, err := fs.Lstat(src)
	if err != nil {
		return fmt.Errorf("stat %s: %w", src, err)
	}
	if !info.IsDir() {
		_, err = copyFileTo(fs, src, dst, info.Mode().Perm())
		return err
	}
	if err := fs.MkdirAll(dst, info.Mode().Perm()|0o700); err != nil {
		return fmt.Errorf("mkdir %s: %w", dst, err)
	}
	items, err := fs.ReadDir(src)
	if err != nil {
		return fmt.Errorf("readdir %s: %w", src, err)
	}
	for _, it := range items {
		s := filepath.Join(src, it.Name())
		d := filepath.Join(dst, it.Name())
		switch {
		case it.Type()&os.ModeSymlink != 0:
			link, lerr := fs.Readlink(s)
			if lerr != nil {
				return fmt.Errorf("readlink %s: %w", s, lerr)
			}
			if serr := fs.Symlink(link, d); serr != nil {
				return fmt.Errorf("symlink %s -> %s: %w", d, link, serr)
			}
		case it.IsDir():
			if err := copyTreeTo(fs, s, d); err != nil {
				return err
			}
		case it.Type().IsRegular():
			finfo, ierr := it.Info()
			if ierr != nil {
				return fmt.Errorf("info %s: %w", s, ierr)
			}
			if _, err := copyFileTo(fs, s, d, finfo.Mode().Perm()); err != nil {
				return err
			}
		default:
			// 特殊文件（设备/管道/套接字）不复制。
		}
	}
	return nil
}

// copyPath 复制文件或目录到目标路径。
func copyPath(fs FileOps, src, dst string) error {
	info, err := fs.Lstat(src)
	if err != nil {
		return fmt.Errorf("stat %s: %w", src, err)
	}
	if info.IsDir() {
		return copyTreeTo(fs, src, dst)
	}
	_, err = copyFileTo(fs, src, dst, info.Mode().Perm())
	return err
}

// movePath 移动文件或目录（移动而非删除语义 I-23）：优先同文件系统 rename；
// rename 失败（跨文件系统）时按「复制 → 校验目标摘要一致 → 删除源」执行（D-11）。
// 校验失败会清理目标副本并保留源文件原状。
func movePath(fs FileOps, src, dst, kind string) error {
	if err := fs.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("mkdir for %s: %w", dst, err)
	}
	if err := fs.Rename(src, dst); err == nil {
		return nil
	}
	srcInfo, serr := fs.Lstat(src)
	if serr != nil {
		return fmt.Errorf("stat source %s: %w", src, serr)
	}
	srcDigest, _, derr := digestPath(fs, src, kind)
	if derr != nil {
		return derr
	}
	if cerr := copyPath(fs, src, dst); cerr != nil {
		_ = fs.RemoveAll(dst)
		return fmt.Errorf("copy %s -> %s: %w", src, dst, cerr)
	}
	dstDigest, _, verr := digestPath(fs, dst, kind)
	if verr != nil {
		_ = fs.RemoveAll(dst)
		return fmt.Errorf("读取复制目标摘要失败（%s）: %w", srcInfo.Name(), verr)
	}
	if dstDigest != srcDigest {
		_ = fs.RemoveAll(dst)
		return fmt.Errorf("复制校验失败：目标摘要与源不一致（%s）", srcInfo.Name())
	}
	if rerr := fs.RemoveAll(src); rerr != nil {
		return fmt.Errorf("remove source after copy %s: %w", src, rerr)
	}
	return nil
}

// writeJSONFile 将 v 以紧凑 JSON 写入 path（父目录已存在）。
func writeJSONFile(fs FileOps, path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	if err := fs.WriteFile(path, b, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// ---- 快照（D-05 / BackupService） ----

// snapshotDir 返回任务快照目录：{面板数据目录}/migration-snapshots/{taskId}/。
func (s *Service) snapshotDir(taskID int64) string {
	return cleanJoin(s.dataDir, SnapshotRoot, strconv.FormatInt(taskID, 10))
}

// quarantineDir 返回任务隔离目录：{面板数据目录}/migration-quarantine/{taskId}/。
func (s *Service) quarantineDir(taskID int64) string {
	return cleanJoin(s.dataDir, QuarantineRoot, strconv.FormatInt(taskID, 10))
}

// listSnapshotBatches 返回快照根下的批次 taskId（升序；非数字目录忽略）。
func (s *Service) listSnapshotBatches() ([]int64, error) {
	root := cleanJoin(s.dataDir, SnapshotRoot)
	entries, err := s.fs.ReadDir(root)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []int64{}, nil
		}
		return nil, fmt.Errorf("read snapshot root %s: %w", root, err)
	}
	ids := make([]int64, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id, err := strconv.ParseInt(e.Name(), 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

// snapshotStats 返回预览快照统计（count/keep/pruneNeeded）。
func (s *Service) snapshotStats() SnapshotInfo {
	ids, err := s.listSnapshotBatches()
	count := 0
	if err == nil {
		count = len(ids)
	}
	return SnapshotInfo{Count: count, Keep: SnapshotKeepBatches, PruneNeeded: count >= SnapshotKeepBatches}
}

// createSnapshot 创建迁移前快照（apply 前置 I-04）：创建批次目录、备份将被改写
// 的宝塔文件（默认无 → files=[]）、写 snapshot.json 元数据。失败返回错误
// （调用方映射 MIG_007 且不执行任何登记/导入）。
func (s *Service) createSnapshot(ctx context.Context, taskID int64, now string) (*migration.Snapshot, error) {
	dir := s.snapshotDir(taskID)
	if err := s.fs.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("创建快照目录失败: %w", err)
	}
	files := []migration.SnapshotFile{}
	var total int64
	// 默认迁移不改写宝塔文件，因此文件清单为空（仅落斗拱侧登记状态快照与元数据）；
	// 若未来引入需改写宝塔配置的步骤，在此复制原文件并登记 originalPath/backupPath/
	// sizeBytes/sha256（保留相对路径与原路径映射）。
	snap := &migration.Snapshot{Dir: dir, CreatedAt: now, TotalBytes: total, Files: files}
	if err := writeJSONFile(s.fs, filepath.Join(dir, SnapshotMetaName), snap); err != nil {
		return nil, fmt.Errorf("写入快照元数据失败: %w", err)
	}
	return snap, nil
}

// verifySnapshot 校验快照完整性（回滚前置 MIG_026）；返回缺失/摘要不符的文件
// 原路径列表（空=完整）。snapshot.files 为空视为完整（无被改写文件需还原）。
func (s *Service) verifySnapshot(snap *migration.Snapshot) (missing []string, mismatched []string) {
	if snap == nil || len(snap.Files) == 0 {
		return nil, nil
	}
	for _, f := range snap.Files {
		backup := f.BackupPath
		if !filepath.IsAbs(backup) {
			backup = filepath.Join(snap.Dir, filepath.FromSlash(backup))
		}
		info, err := s.fs.Lstat(backup)
		if err != nil || info.IsDir() {
			missing = append(missing, f.OriginalPath)
			continue
		}
		sum, _, derr := digestFile(s.fs, backup)
		if derr != nil || !strings.EqualFold(sum, f.Sha256) {
			mismatched = append(mismatched, f.OriginalPath)
		}
	}
	return missing, mismatched
}

// restoreSnapshotFiles 还原快照中记录的被改写文件（若存在）；返回失败列表。
func (s *Service) restoreSnapshotFiles(snap *migration.Snapshot) []string {
	if snap == nil || len(snap.Files) == 0 {
		return nil
	}
	var failed []string
	for _, f := range snap.Files {
		backup := f.BackupPath
		if !filepath.IsAbs(backup) {
			backup = filepath.Join(snap.Dir, filepath.FromSlash(backup))
		}
		if err := s.fs.MkdirAll(filepath.Dir(f.OriginalPath), 0o755); err != nil {
			failed = append(failed, f.OriginalPath)
			continue
		}
		if err := copyPath(s.fs, backup, f.OriginalPath); err != nil {
			failed = append(failed, f.OriginalPath)
		}
	}
	return failed
}

// pruneSnapshots 裁剪最旧快照批次至保留最近 keep 批（含新快照；仅
// pruneOldSnapshots=true 时调用；D-05 I-09）。返回被删除与保留的 taskId 列表。
func (s *Service) pruneSnapshots(keep int) (removed []int64, kept []int64, err error) {
	ids, err := s.listSnapshotBatches()
	if err != nil {
		return nil, nil, err
	}
	if keep <= 0 {
		keep = SnapshotKeepBatches
	}
	removed = []int64{}
	kept = []int64{}
	if len(ids) <= keep {
		return removed, ids, nil
	}
	cut := len(ids) - keep
	for _, id := range ids[:cut] {
		if rerr := s.fs.RemoveAll(s.snapshotDir(id)); rerr != nil {
			return removed, kept, fmt.Errorf("remove snapshot %d: %w", id, rerr)
		}
		removed = append(removed, id)
	}
	kept = ids[cut:]
	return removed, kept, nil
}
