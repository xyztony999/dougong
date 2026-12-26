package auth

import (
	"context"

	"github.com/dougong/dougong/backend/internal/i18n"
)

// 请求语言解析（v0.8.0，api-account-auth.md v2.7 §3.4「错误消息语言」）：
// account-auth 服务持有 panel-core 注入的语言解析器（panelsvc.Service 实现
// i18n.Resolver）；AuthRequired 在会话验证成功后调用 UserLanguage 覆盖请求
// 语言；InitCheck 调用 PanelLanguage 返回面板全局默认语言（data.lang）。
// 未注入解析器时（单模块测试/CLI）回落默认 zh-CN。

// SetLanguageResolver 注入语言解析器（main 装配：panelSvc；测试可注入替身）。
func (s *Service) SetLanguageResolver(r i18n.Resolver) { s.langResolver = r }

// LanguageResolver 返回已注入的语言解析器（供全局请求语言中间件发现）。
func (s *Service) LanguageResolver() i18n.Resolver { return s.langResolver }

// PanelLanguage 返回面板全局默认界面语言（panel_config.lang；未注入解析器
// 或取值非法时回落 zh-CN）。
func (s *Service) PanelLanguage(ctx context.Context) string {
	if s.langResolver == nil {
		return i18n.LangZhCN
	}
	return i18n.Normalize(s.langResolver.PanelLanguage(ctx))
}

// UserLanguage 返回该账号的有效界面语言：已注入解析器时取账号偏好→面板
// 全局→zh-CN；未注入时保持当前请求 context 上的语言（入口中间件已按面板
// 默认语言挂载，无中间件时即 zh-CN）。
func (s *Service) UserLanguage(ctx context.Context, userID int64) string {
	if s.langResolver == nil {
		return i18n.FromContext(ctx)
	}
	if lang := s.langResolver.UserLanguage(ctx, userID); i18n.Valid(lang) {
		return lang
	}
	return i18n.FromContext(ctx)
}
