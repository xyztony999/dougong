//go:build unix

// 文件系统设备号比较（v1.2 D-18/D-20：TrashIntake 结构性校验的挂载点与
// 跨文件系统判定；unix 经 syscall.Stat_t.Dev）。目标环境 Linux 功能完整。
package fileman

import "syscall"

// deviceOf 返回路径所在文件系统设备号（Lstat 语义；ok=false=平台无法取得）。
func deviceOf(path string) (dev uint64, ok bool) {
	var st syscall.Stat_t
	if err := syscall.Lstat(path, &st); err != nil {
		return 0, false
	}
	return uint64(st.Dev), true
}

// sameDevice 判定两路径是否在同一文件系统（ok=false=无法取得设备号，调用方
// 按 D-20 以 rename 的 EXDEV 结果为准）。
func sameDevice(a, b string) (same, ok bool) {
	devA, okA := deviceOf(a)
	devB, okB := deviceOf(b)
	if !okA || !okB {
		return false, false
	}
	return devA == devB, true
}
