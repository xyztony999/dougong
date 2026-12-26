package migration

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// crossFSLstatFailFS 模拟跨文件系统移动（Rename 失败）且复制后读取目标摘要
// 失败（Lstat 目标路径返回注入错误）——覆盖 W-09 区分 verr 分支。
type crossFSLstatFailFS struct {
	OSFileOps
	dst      string
	injected error
}

func (f crossFSLstatFailFS) Rename(oldpath, newpath string) error {
	return errors.New("invalid cross-device link")
}

func (f crossFSLstatFailFS) Lstat(path string) (os.FileInfo, error) {
	if filepath.Clean(path) == filepath.Clean(f.dst) {
		return nil, f.injected
	}
	return f.OSFileOps.Lstat(path)
}

// TestMovePathCrossFSDstDigestReadFailure 目标摘要读取失败时：错误必须包装底层
// 原因（errors.Is 可解链）、清理目标副本并保留源文件。
func TestMovePathCrossFSDstDigestReadFailure(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src.bin")
	dst := filepath.Join(root, "moved", "dst.bin")
	if err := os.WriteFile(src, []byte("migration-fsops"), 0o644); err != nil {
		t.Fatal(err)
	}
	injected := errors.New("injected lstat failure")
	fs := crossFSLstatFailFS{OSFileOps: OSFileOps{}, dst: dst, injected: injected}
	err := movePath(fs, src, dst, "file")
	if err == nil {
		t.Fatal("movePath returned nil, want dst digest read error")
	}
	if !errors.Is(err, injected) {
		t.Fatalf("error %v does not wrap injected cause %v", err, injected)
	}
	if _, serr := os.Stat(dst); !os.IsNotExist(serr) {
		t.Fatalf("target should be cleaned up after digest read failure, stat err=%v", serr)
	}
	if _, serr := os.Stat(src); serr != nil {
		t.Fatalf("source should remain intact, stat err=%v", serr)
	}
}

// TestMovePathCrossFSDigestMismatch 摘要不一致保留原文案并清理目标、保留源。
func TestMovePathCrossFSDigestMismatch(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src.bin")
	dst := filepath.Join(root, "moved", "dst.bin")
	if err := os.WriteFile(src, []byte("source-content"), 0o644); err != nil {
		t.Fatal(err)
	}
	fs := corruptCopyFS{OSFileOps: OSFileOps{}, dst: dst, tampered: filepath.Join(root, "tampered.bin")}
	if werr := os.WriteFile(fs.tampered, []byte("tampered"), 0o644); werr != nil {
		t.Fatal(werr)
	}
	err := movePath(fs, src, dst, "file")
	if err == nil {
		t.Fatal("movePath returned nil, want digest mismatch")
	}
	if got := err.Error(); got != "复制校验失败：目标摘要与源不一致（src.bin）" {
		t.Fatalf("error = %q", got)
	}
	if _, serr := os.Stat(dst); !os.IsNotExist(serr) {
		t.Fatalf("target should be cleaned up after mismatch, stat err=%v", serr)
	}
	if _, serr := os.Stat(src); serr != nil {
		t.Fatalf("source should remain intact, stat err=%v", serr)
	}
}

// corruptCopyFS 模拟复制出的目标内容被改写（摘要不一致）。
type corruptCopyFS struct {
	OSFileOps
	dst      string
	tampered string
}

func (f corruptCopyFS) Rename(oldpath, newpath string) error {
	return errors.New("invalid cross-device link")
}

func (f corruptCopyFS) Open(path string) (*os.File, error) {
	if filepath.Clean(path) == filepath.Clean(f.dst) {
		return os.Open(f.tampered)
	}
	return f.OSFileOps.Open(path)
}
