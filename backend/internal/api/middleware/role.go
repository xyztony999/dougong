package middleware

import (
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/gin-gonic/gin"
)

// RequirePerm 权限键守卫（v2.12 D-19）：依据 Identity.Has 判定；失败返回
// AUTH_008 并在 data.missingPermission 附缺失权限键。内置 admin 通配恒真；
// readonly 持全部 16 查看键；自定义角色按权限集合判定；角色缺失失败关闭。
func RequirePerm(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := Identity(c)
		if !ok {
			response.FailWith(c, errcode.ErrUnauthenticated)
			c.Abort()
			return
		}
		if !id.Has(perm) {
			response.FailWith(c, errcode.ErrForbidden.WithData(map[string]any{
				"missingPermission": perm,
			}))
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireRole 角色边界守卫（ADR-018 RBAC，v2.12 保留兼容；业务路由改用
// RequirePerm）：当前身份角色不在允许集合内
// 返回 AUTH_008（readonly 越界/非 admin）。roles 为空表示拒绝全部（防误配）。
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		id, ok := Identity(c)
		if !ok {
			response.FailWith(c, errcode.ErrUnauthenticated)
			c.Abort()
			return
		}
		if !allowed[id.Role] {
			response.FailWith(c, errcode.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}
