package envmgmt

import (
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	envsvc "github.com/dougong/dougong/backend/internal/service/envmgmt"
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
	PhpVersion   string   `json:"phpVersion"`
}

func (m *Module) packageList(c *gin.Context) {
	data, err := m.svc.PackageList(c.Request.Context(), c.Query("envType"), c.Query("manager"), c.Query("phpVersion"))
	respond(c, data, err)
}

func (m *Module) packageVersions(c *gin.Context) {
	data, err := m.svc.PackageVersions(c.Request.Context(),
		c.Query("envType"), c.Query("manager"), c.Query("packageName"), c.Query("phpVersion"))
	respond(c, data, err)
}

func (m *Module) packageInstall(c *gin.Context) {
	var req packageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	if req.PackageNames != nil {
		if req.PackageName != "" {
			respond(c, nil, errcode.ErrValidation.WithFields(errcode.Field(
				"packageNames", "不能同时提供 packageName 与 packageNames",
				"Cannot provide both packageName and packageNames")))
			return
		}
		if req.Version != "" {
			respond(c, nil, errcode.ErrValidation.WithFields(errcode.Field(
				"version", "批量操作不支持指定版本", "Batch operations do not support a specific version")))
			return
		}
		data, err := m.svc.PackageInstallBatch(c.Request.Context(), identity(c),
			req.EnvType, req.Manager, req.PackageNames, req.PhpVersion)
		respond(c, data, err)
		return
	}
	data, err := m.svc.PackageInstall(c.Request.Context(), identity(c),
		req.EnvType, req.Manager, req.PackageName, req.Version, req.PhpVersion)
	respond(c, data, err)
}

func (m *Module) packageUpgrade(c *gin.Context) {
	var req packageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	if req.PackageNames != nil {
		if req.PackageName != "" {
			respond(c, nil, errcode.ErrValidation.WithFields(errcode.Field(
				"packageNames", "不能同时提供 packageName 与 packageNames",
				"Cannot provide both packageName and packageNames")))
			return
		}
		if req.Version != "" {
			respond(c, nil, errcode.ErrValidation.WithFields(errcode.Field(
				"version", "批量操作不支持指定版本", "Batch operations do not support a specific version")))
			return
		}
		data, err := m.svc.PackageUpgradeBatch(c.Request.Context(), identity(c),
			req.EnvType, req.Manager, req.PackageNames, req.PhpVersion)
		respond(c, data, err)
		return
	}
	data, err := m.svc.PackageUpgrade(c.Request.Context(), identity(c),
		req.EnvType, req.Manager, req.PackageName, req.PhpVersion)
	respond(c, data, err)
}

func (m *Module) packageUninstall(c *gin.Context) {
	var req packageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.PackageUninstall(c.Request.Context(), identity(c),
		req.EnvType, req.Manager, req.PackageNames, req.PhpVersion)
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
