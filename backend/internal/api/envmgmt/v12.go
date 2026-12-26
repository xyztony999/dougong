package envmgmt

import (
	"strconv"

	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/gin-gonic/gin"
)

// v1.12 包管理增强与配置历史传输层（api-env-mgmt.md v1.12 A/B 节）：
// 升级检测 / 依赖树 / CSV 导出 / 配置历史清单与内容——薄壳。

func (m *Module) packageUpgradeCheck(c *gin.Context) {
	data, err := m.svc.PackageUpgradeCheck(c.Request.Context(),
		c.Query("envType"), c.Query("manager"), c.Query("phpVersion"))
	respond(c, data, err)
}

func (m *Module) packageTree(c *gin.Context) {
	data, err := m.svc.PackageTree(c.Request.Context(),
		c.Query("envType"), c.Query("manager"), c.Query("packageName"), c.Query("phpVersion"))
	respond(c, data, err)
}

func (m *Module) packageExport(c *gin.Context) {
	res, err := m.svc.PackageExport(c.Request.Context(), identity(c),
		c.Query("envType"), c.Query("manager"), c.Query("phpVersion"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition",
		`attachment; filename="`+res.Filename+`"`)
	c.Status(200)
	if _, werr := c.Writer.Write(res.Content); werr != nil {
		_ = c.Error(werr)
	}
}

func (m *Module) configHistoryList(c *gin.Context) {
	data, err := m.svc.ConfigHistoryList(c.Request.Context(),
		c.Query("envType"), c.Query("fileId"), c.Query("phpVersion"))
	respond(c, data, err)
}

func (m *Module) configHistoryContent(c *gin.Context) {
	raw := c.Query("historyId")
	historyID, err := strconv.ParseInt(raw, 10, 64)
	if raw == "" || err != nil || historyID <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"historyId", "historyId 必填且须为正整数", "historyId is required and must be a positive integer")))
		return
	}
	data, err := m.svc.ConfigHistoryContent(c.Request.Context(),
		c.Query("envType"), c.Query("fileId"), c.Query("phpVersion"), historyID)
	respond(c, data, err)
}
