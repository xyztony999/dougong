//go:build windows

// 文件系统设备号比较（v1.2 D-18/D-20）——Windows 开发机退化实现：标准库
// 不暴露卷设备号，ok=false 使调用方按 D-20 以 rename 的 EXDEV 结果为准
// （fslocal A-F7 同口径：目标环境 Linux 功能完整）。
package fileman

// sameDevice 判定两路径是否在同一文件系统（Windows 恒 ok=false——调用方
// 以 rename 结果兜底）。
func sameDevice(a, b string) (same, ok bool) {
	return false, false
}
