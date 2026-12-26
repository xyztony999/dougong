//go:build windows

package serversecurity

import (
	"errors"
	"os"
)

// osFillOwner Windows 平台无法提供 Unix uid/gid（属主校验按「不可知」处理）。
func osFillOwner(meta *FileMeta, info os.FileInfo) {
	_ = meta
	_ = info
}

// osChown Windows 平台不支持 Unix chown（生产环境由平台检查 SEC_002 拒绝）。
func osChown(path string, uid, gid int) error {
	return errors.New("chown is not supported on windows")
}
