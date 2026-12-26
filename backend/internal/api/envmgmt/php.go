package envmgmt

import (
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/gin-gonic/gin"
)

// v1.11 PHP 多版本并存传输层（api-env-mgmt.md v1.11 A 节）：版本清单两角色
// 可看；安装 / 卸载 admin+CSRF；薄壳——绑定 → service → 包络。

type phpVersionRequest struct {
	PHPVersion string `json:"phpVersion"`
}

func (m *Module) phpVersions(c *gin.Context) {
	data, err := m.svc.PhpVersions(c.Request.Context())
	respond(c, data, err)
}

func (m *Module) phpInstall(c *gin.Context) {
	var req phpVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.PhpInstall(c.Request.Context(), identity(c), req.PHPVersion)
	respond(c, data, err)
}

func (m *Module) phpUninstall(c *gin.Context) {
	var req phpVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.PhpUninstall(c.Request.Context(), identity(c), req.PHPVersion)
	respond(c, data, err)
}
