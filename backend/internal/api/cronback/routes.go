package cronback

import (
	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	cronbacksvc "github.com/dougong/dougong/backend/internal/service/cronback"
	"github.com/gin-gonic/gin"
)

// Module 是计划任务与备份路由模块（实现 api.Module，挂载 /cron 前缀）。中间件
// 链（api §3.1，复用 account-auth）：InitGuard → AuthRequired → [GET 两角色
// 5 / GET admin 专属 1] / [POST → CsrfGuard → RequirePerm(admin) 9]。
type Module struct {
	auth *authsvc.Service
	svc  *cronbacksvc.Service
	h    *Handler
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, svc *cronbacksvc.Service) *Module {
	return &Module{auth: auth, svc: svc, h: NewHandler(svc)}
}

// Prefix 挂载前缀 /cron（api §3.1 域段）。
func (m *Module) Prefix() string { return "/cron" }

// Register 注册 24 接口（§3.3 权限矩阵 v2.4：GET 两角色 8——job/list、log/tail、
// backup-job/list、backup-job/detail〔v2.0 D-15 沿 list 权限〕、backup-run/list、
// backup-run/detail、backup-restore/list、backup-restore/detail〔v2.4〕；GET admin
// 专属 2——backup-run/download（ADR-018 禁 readonly 下载）、backup-restore/preview
// （v2.4）；POST admin+CSRF 14——job/{create,update,delete,validate,trigger} +
// backup-job/{create,update,delete,run,enable,disable〔v2.0〕} +
// backup-restore/{execute,rollback,snapshot-delete}〔v2.4〕）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	// 读组 A（GET；两角色同等——查看类，ADR-018 全可看）。
	readBoth := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermBackupView))
	readBoth.GET("/job/list", m.h.JobList)
	readBoth.GET("/log/tail", m.h.LogTail)
	readBoth.GET("/backup-job/list", m.h.BackupJobList)
	readBoth.GET("/backup-job/detail", m.h.BackupJobDetail) // v2.0（D-15 编辑回填唯一来源）
	readBoth.GET("/backup-run/list", m.h.BackupRunList)
	readBoth.GET("/backup-run/detail", m.h.BackupRunDetail)
	readBoth.GET("/backup-restore/list", m.h.RestoreList)     // v2.4
	readBoth.GET("/backup-restore/detail", m.h.RestoreDetail) // v2.4

	// 读组 B（GET；admin 专属——产物下载属数据取出，ADR-018 禁 readonly；
	// GET 只读无 CSRF，§3.3）。
	readManage := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermBackupManage))
	readManage.GET("/backup-run/download", m.h.BackupRunDownload)
	readRestore := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermBackupRestore))
	readRestore.GET("/backup-restore/preview", m.h.RestorePreview) // v2.4（敏感权限 backup.restore）

	// 写组（POST 全部 admin 专属 + CSRF，R-02）。
	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermBackupManage))
	write.POST("/job/create", m.h.JobCreate)
	write.POST("/job/update", m.h.JobUpdate)
	write.POST("/job/delete", m.h.JobDelete)
	write.POST("/job/validate", m.h.JobValidate)
	write.POST("/job/trigger", m.h.JobTrigger)
	write.POST("/backup-job/create", m.h.BackupJobCreate)
	write.POST("/backup-job/update", m.h.BackupJobUpdate)
	write.POST("/backup-job/delete", m.h.BackupJobDelete)
	write.POST("/backup-job/run", m.h.BackupJobRun)
	write.POST("/backup-job/enable", m.h.BackupJobEnable)   // v2.0（D-16 幂等启停）
	write.POST("/backup-job/disable", m.h.BackupJobDisable) // v2.0（D-16 幂等启停）
	restore := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermBackupRestore))
	restore.POST("/backup-restore/execute", m.h.RestoreExecute)                // v2.4（强确认=执行记录编号，D-21）
	restore.POST("/backup-restore/rollback", m.h.RestoreRollback)              // v2.4（强确认=还原记录编号，D-22）
	restore.POST("/backup-restore/snapshot-delete", m.h.RestoreSnapshotDelete) // v2.4
}

// 编译期断言：Module 实现 api.Module 契约。
var _ api.Module = (*Module)(nil)
