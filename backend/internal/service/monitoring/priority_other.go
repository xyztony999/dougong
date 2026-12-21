//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package monitoring

import "errors"

// osPrioritySetter 在无 setpriority(PRIO_PROCESS) 语义的平台（如本地 Windows 开发
// 机；面板服务端仅 Linux 部署，ADR-008）如实返回不支持——MON_013 语义。
type osPrioritySetter struct{}

func (osPrioritySetter) SetPriority(pid int32, nice int) error {
	return errors.New("process priority adjustment is not supported on this platform")
}
