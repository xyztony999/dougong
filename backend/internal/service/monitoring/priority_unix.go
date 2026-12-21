//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package monitoring

import "syscall"

// osPrioritySetter 经 setpriority(PRIO_PROCESS) 系统调用设置 nice 值（D-14；系统
// 调用直连，不经 shell，R-08）。非 root 运行时调小 nice（提高优先级）会被内核
// 拒绝——错误如实上抛（MON_013），不虚报成功。
type osPrioritySetter struct{}

func (osPrioritySetter) SetPriority(pid int32, nice int) error {
	return syscall.Setpriority(syscall.PRIO_PROCESS, int(pid), nice)
}
