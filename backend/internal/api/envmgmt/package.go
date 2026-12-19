package envmgmt

import (
	"github.com/dougong/dougong/internal/api/response"
	"github.com/dougong/dougong/internal/errcode"
	envsvc "github.com/dougong/dougong/internal/service/envmgmt"
	"github.com/gin-gonic/gin"
)

// v1.9 包与扩展管理传输层（api-env-mgmt.md §3.3/§4.3.4，D-27~D-32）：七个接口
// 薄壳——绑定 → service → 包络；业务逻辑一律在 service。

type packageRequest struct {
	EnvType      string   `json:"envType"`
	Manager      string   `json:"manager"`
	PackageName  string   `json:"packageName"`
	PackageNames []string `json:"packageNames"`
	Version      string   `json:"version"`
}

func (m *Module) packageList(c *gin.Context) {
	data, err := m.svc.PackageList(c.Request.Context(), c.Query("envType"), c.Query("manager"))
	respond(c, data, err)
}

func (m *Module) packageVersions(c *gin.Context) {
	data, err := m.svc.PackageVersions(c.Request.Context(),
		c.Query("envType"), c.Query("manager"), c.Query("packageName"))
	respond(c, data, err)
}

func (m *Module) packageInstall(c *gin.Context) {
	var req packageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.PackageInstall(c.Request.Context(), identity(c),
		req.EnvType, req.Manager, req.PackageName, req.Version)
	respond(c, data, err)
}

func (m *Module) packageUpgrade(c *gin.Context) {
	var req packageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.PackageUpgrade(c.Request.Context(), identity(c),
		req.EnvType, req.Manager, req.PackageName)
	respond(c, data, err)
}

func (m *Module) packageUninstall(c *gin.Context) {
	var req packageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.PackageUninstall(c.Request.Context(), identity(c),
		req.EnvType, req.Manager, req.PackageNames)
	respond(c, data, err)
}

func (m *Module) packageTaskList(c *gin.Context) {
	page := queryInt(c, "page", 1)
	pageSize := queryInt(c, "pageSize", envsvc.TaskListPageSize)
	data, err := m.svc.PackageTaskList(c.Request.Context(),
		c.Query("envType"), c.Query("manager"), c.Query("status"), page, pageSize)
	respond(c, data, err)
}

func (m *Module) packageTaskDetail(c *gin.Context) {
	taskID := queryInt(c, "taskId", 0)
	if taskID <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"taskId", "taskId 必填", "taskId is required")))
		return
	}
	data, err := m.svc.PackageTaskDetail(c.Request.Context(), int64(taskID))
	respond(c, data, err)
}
