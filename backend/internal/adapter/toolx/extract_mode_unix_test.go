//go:build !windows

// ExtractTar 权限与进程 umask 解耦回归（v1.6 D-26）：面板若以更严 umask 运行
// （systemd DefaultUMask=0077 等），解压出的程序树仍须目录 0755/文件 0644
// ——nginx/PHP-FPM worker 靠这些位读取网页可见的 phpMyAdmin 程序目录。
// Unix 专属（syscall.Umask）；Windows 开发机不编译，由 Linux CI 实跑。
package toolx

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestExtractTarModesIgnoreUmask(t *testing.T) {
	old := syscall.Umask(0o077)
	defer syscall.Umask(old)

	g := NewGateway()
	p := buildTarGz(t, map[string]string{
		"phpMyAdmin-5.2.2-all-languages/":                     "",
		"phpMyAdmin-5.2.2-all-languages/index.php":            "<?php // index",
		"phpMyAdmin-5.2.2-all-languages/libraries/":           "",
		"phpMyAdmin-5.2.2-all-languages/libraries/Common.php": "<?php // common",
		// 无显式目录条目的父目录（仅经文件路径隐式创建）——同样须精确落定。
		"phpMyAdmin-5.2.2-all-languages/js/vendor/x.js": "// x",
	})
	dest := filepath.Join(t.TempDir(), "phpmyadmin")
	if err := g.ExtractTar(p, dest); err != nil {
		t.Fatalf("extract: %v", err)
	}
	want := map[string]fs.FileMode{
		dest:                             0o755,
		filepath.Join(dest, "index.php"): 0o644,
		filepath.Join(dest, "libraries"): 0o755,
		filepath.Join(dest, "libraries", "Common.php"): 0o644,
		filepath.Join(dest, "js"):                      0o755,
		filepath.Join(dest, "js", "vendor"):            0o755,
		filepath.Join(dest, "js", "vendor", "x.js"):    0o644,
	}
	for path, mode := range want {
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := fi.Mode().Perm(); got != mode {
			t.Fatalf("%s mode = %o, want %o（umask 0077 下仍须精确）", path, got, mode)
		}
	}
}
