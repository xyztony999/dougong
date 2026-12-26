//go:build !windows

package serversecurity

import (
	"os"
	"syscall"
)

// osFillOwner 从 os.FileInfo 提取 uid/gid（Unix 平台）。
func osFillOwner(meta *FileMeta, info os.FileInfo) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return
	}
	meta.OwnerUID = int(st.Uid)
	meta.OwnerGID = int(st.Gid)
	meta.HasOwner = true
}

// osChown 修改文件属主（Unix 平台）。
func osChown(path string, uid, gid int) error {
	return os.Chown(path, uid, gid)
}
