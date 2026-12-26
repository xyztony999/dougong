// Package envmgmt 是环境管理（env-mgmt）模块 HTTP 传输层（23 接口薄壳：
// 绑定 → service → 包络；业务逻辑一律在 service，api-env-mgmt.md §3.1/§4.1.4）。
package envmgmt

import (
	"errors"
	"net/http"

	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	envsvc "github.com/dougong/dougong/backend/internal/service/envmgmt"
	"github.com/gin-gonic/gin"
)

// Module 是环境管理路由模块（挂载 /env 前缀）。
type Module struct {
	auth *authsvc.Service
	svc  *envsvc.Service
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, svc *envsvc.Service) *Module {
	return &Module{auth: auth, svc: svc}
}

// Prefix 挂载前缀 /env。
func (m *Module) Prefix() string { return "/env" }

// Register 注册接口（§3.3 权限矩阵：env/list·profile·config-file·versions·
// upgrade-check·task/list·task/detail 与 package/list·versions·package-task/
// list·detail 两角色（ADR-018 全可看）；env/install/uninstall/save-config-file/
// save-settings/service 与 package/install·upgrade·uninstall 全家 admin+CSRF）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	readBoth := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermEnvView))
	readBoth.GET("/env/list", m.list)
	readBoth.GET("/env/profile", m.profile)
	readBoth.GET("/env/config-file", m.configFileGet)
	readBoth.GET("/env/versions", m.versions)
	readBoth.GET("/env/upgrade-check", m.upgradeCheck)

	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermEnvManage))
	write.POST("/env/install", m.install)
	write.POST("/env/uninstall", m.uninstall)
	write.POST("/env/major-upgrade", m.majorUpgrade)
	write.POST("/env/uninstall-purge", m.uninstallPurge)
	write.POST("/env/save-config-file", m.configFileSave)
	write.POST("/env/save-settings", m.settingsSave)
	write.POST("/service/start", m.serviceOp("start"))
	write.POST("/service/stop", m.serviceOp("stop"))
	write.POST("/service/restart", m.serviceOp("restart"))
	write.POST("/service/enable", m.serviceOp("enable"))
	write.POST("/service/disable", m.serviceOp("disable"))

	readBoth.GET("/task/list", m.taskList)
	readBoth.GET("/task/detail", m.taskDetail)

	// v1.9 包与扩展管理（D-27~D-32）：清单/可用版本/包任务两角色可看（ADR-018
	// 全可看）；安装/升级/卸载 admin+CSRF。
	readBoth.GET("/package/list", m.packageList)
	readBoth.GET("/package/versions", m.packageVersions)
	readBoth.GET("/package-task/list", m.packageTaskList)
	readBoth.GET("/package-task/detail", m.packageTaskDetail)
	write.POST("/package/install", m.packageInstall)
	write.POST("/package/upgrade", m.packageUpgrade)
	write.POST("/package/uninstall", m.packageUninstall)

	// v1.11 PHP 多版本并存（D-33~D-35）：版本清单两角色可看；安装/卸载 admin+CSRF。
	readBoth.GET("/php/versions", m.phpVersions)
	write.POST("/php/install", m.phpInstall)
	write.POST("/php/uninstall", m.phpUninstall)

	// v1.12 包管理增强与配置历史（D-37~D-40）：更新检测/依赖树/配置历史两角色
	// 可看；包清单导出仅 admin（下载类，readonly → AUTH_008）。
	readBoth.GET("/package/upgrade-check", m.packageUpgradeCheck)
	readBoth.GET("/package/tree", m.packageTree)
	readBoth.GET("/config-history/list", m.configHistoryList)
	readBoth.GET("/config-history/content", m.configHistoryContent)
	adminRead := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermEnvManage))
	adminRead.GET("/package/export", m.packageExport)
}

type envRequest struct {
	EnvType    string `json:"envType"`
	Version    string `json:"version"`
	PhpVersion string `json:"phpVersion"`
}

func (m *Module) list(c *gin.Context) {
	data, err := m.svc.EnvList(c.Request.Context())
	respond(c, data, err)
}

func (m *Module) install(c *gin.Context) {
	var req envRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.Install(c.Request.Context(), identity(c), req.EnvType, req.Version)
	respond(c, data, err)
}

func (m *Module) uninstall(c *gin.Context) {
	var req envRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.Uninstall(c.Request.Context(), identity(c), req.EnvType)
	respond(c, data, err)
}

func (m *Module) majorUpgrade(c *gin.Context) {
	var req envRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.MajorUpgrade(c.Request.Context(), identity(c), req.EnvType, req.Version)
	respond(c, data, err)
}

type purgeRequest struct {
	EnvType     string `json:"envType"`
	ConfirmName string `json:"confirmName"`
}

func (m *Module) uninstallPurge(c *gin.Context) {
	var req purgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.UninstallPurge(c.Request.Context(), identity(c), req.EnvType, req.ConfirmName)
	respond(c, data, err)
}

func (m *Module) serviceOp(op string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req envRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, bindError(err))
			return
		}
		data, err := m.svc.ServiceOp(c.Request.Context(), identity(c), req.EnvType, op, req.PhpVersion)
		respond(c, data, err)
	}
}

func (m *Module) taskList(c *gin.Context) {
	envType := c.Query("envType")
	status := c.Query("status")
	page := queryInt(c, "page", 1)
	pageSize := queryInt(c, "pageSize", envsvc.TaskListPageSize)
	data, err := m.svc.TaskList(c.Request.Context(), envType, status, page, pageSize)
	respond(c, data, err)
}

func (m *Module) taskDetail(c *gin.Context) {
	taskID := queryInt(c, "taskId", 0)
	if taskID <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"taskId", "taskId 必填", "taskId is required")))
		return
	}
	data, err := m.svc.TaskDetail(c.Request.Context(), int64(taskID))
	respond(c, data, err)
}

func (m *Module) profile(c *gin.Context) {
	data, err := m.svc.EnvProfile(c.Request.Context(), c.Query("envType"), c.Query("phpVersion"))
	respond(c, data, err)
}

func (m *Module) configFileGet(c *gin.Context) {
	data, err := m.svc.ConfigFileGet(c.Request.Context(), c.Query("envType"), c.Query("fileId"), c.Query("phpVersion"))
	respond(c, data, err)
}

func (m *Module) versions(c *gin.Context) {
	data, err := m.svc.ListVersions(c.Request.Context(), c.Query("envType"))
	respond(c, data, err)
}

func (m *Module) upgradeCheck(c *gin.Context) {
	data, err := m.svc.UpgradeCheck(c.Request.Context())
	respond(c, data, err)
}

type configFileSaveRequest struct {
	EnvType    string `json:"envType"`
	FileID     string `json:"fileId"`
	Content    string `json:"content"`
	PhpVersion string `json:"phpVersion"`
}

func (m *Module) configFileSave(c *gin.Context) {
	var req configFileSaveRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, envsvc.ConfigFileBodyMaxBytes)
	if err := c.ShouldBindJSON(&req); err != nil {
		var mb *http.MaxBytesError
		if errors.As(err, &mb) {
			response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
				"body", "请求体超过大小上限", "Request body exceeds the size limit")))
			return
		}
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.ConfigFileSave(c.Request.Context(), identity(c), req.EnvType, req.FileID, req.Content, req.PhpVersion)
	respond(c, data, err)
}

type settingsSaveRequest struct {
	EnvType    string            `json:"envType"`
	Values     map[string]string `json:"values"`
	PhpVersion string            `json:"phpVersion"`
}

func (m *Module) settingsSave(c *gin.Context) {
	var req settingsSaveRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, envsvc.ConfigFileBodyMaxBytes)
	if err := c.ShouldBindJSON(&req); err != nil {
		var mb *http.MaxBytesError
		if errors.As(err, &mb) {
			response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
				"body", "请求体超过大小上限", "Request body exceeds the size limit")))
			return
		}
		response.Fail(c, bindError(err))
		return
	}
	data, err := m.svc.SettingsSave(c.Request.Context(), identity(c), req.EnvType, req.Values, req.PhpVersion)
	respond(c, data, err)
}

// 编译期断言：Module 实现 api.Module 契约。
var _ api.Module = (*Module)(nil)
