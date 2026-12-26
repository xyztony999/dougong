package middleware

import (
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/gin-gonic/gin"
)

// RequestLanguage 是全局请求语言中间件（api-account-auth.md v2.7 §3.4
// 「错误消息语言」）：入口处先按面板全局默认语言 panel_config.lang（经
// i18n.Resolver 读取，非法/读取失败回落 zh-CN）挂到请求 context；
// AuthRequired 在会话验证成功后按当前账号偏好（user_pref panel.lang）覆盖。
// 发生在身份识别之前/边缘的错误（AUTH_001/002、认证入口限流等）因此保持
// 面板默认语言；已登录后的错误（AUTH_003/008/012、业务错误等）按账号偏好。
func RequestLanguage(r i18n.Resolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := i18n.DefaultLang
		if r != nil {
			lang = i18n.Normalize(r.PanelLanguage(c.Request.Context()))
		}
		c.Request = c.Request.WithContext(i18n.WithLanguage(c.Request.Context(), lang))
		c.Next()
	}
}
