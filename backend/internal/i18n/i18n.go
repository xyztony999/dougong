// Package i18n 是界面语言与错误文案双语的共享内核（api-account-auth.md v2.7
// §3.4「错误消息语言」，api-panel-core.md v3.7 D-P27）：
//   - 支持语言：zh-CN（默认）/ en-US；
//   - 请求语言解析结果挂在 context 上（请求语言中间件一次判定；AuthRequired
//     在会话验证成功后按账号偏好覆盖），服务层可经 FromContext / T 读取；
//   - Text 表示一条中英双语文本，按请求语言选字，英文缺失时回落中文并记录；
//   - Resolver 由 panel-core 服务实现，供中间件与认证服务查询面板默认语言与
//     账号语言偏好；
//   - LocalizeValue 将错误 data 载荷里嵌套的 Text 按语言展开（响应封装层消费）。
//
// 不翻译：服务端日志、审计 detail、外部命令原始输出（原样透传）。
package i18n

import (
	"context"
	"encoding/json"
	"log/slog"
	"reflect"
)

// 支持的界面语言（panel_lang 枚举；api-panel-core.md §3.4 / D-P27）。
const (
	LangZhCN    = "zh-CN"
	LangEnUS    = "en-US"
	DefaultLang = LangZhCN
)

// Valid 报告 lang 是否为受支持的界面语言取值。
func Valid(lang string) bool {
	return lang == LangZhCN || lang == LangEnUS
}

// Normalize 将非法/空取值归一为默认语言 zh-CN。
func Normalize(lang string) string {
	if Valid(lang) {
		return lang
	}
	return DefaultLang
}

// Resolver 解析面板全局默认语言与账号语言偏好（panelsvc.Service 实现；
// 中间件与 account-auth 服务通过构造期注入消费）。
type Resolver interface {
	// PanelLanguage 返回面板全局默认界面语言 panel_config.lang
	// （未设置/非法/读取失败时回落 zh-CN）。
	PanelLanguage(ctx context.Context) string
	// UserLanguage 返回该账号的有效界面语言：账号偏好 user_pref panel.lang
	// （合法时）→ 面板全局 → zh-CN。
	UserLanguage(ctx context.Context, userID int64) string
}

// langKey 是 context 中请求语言的值键（未导出，避免跨包冲突）。
type langKey struct{}

// WithLanguage 将请求语言写入 context（非法值归一为 zh-CN）。
func WithLanguage(ctx context.Context, lang string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, langKey{}, Normalize(lang))
}

// FromContext 读取 context 上的请求语言（未设置/非法时回落 zh-CN）。
func FromContext(ctx context.Context) string {
	if ctx == nil {
		return DefaultLang
	}
	if v, ok := ctx.Value(langKey{}).(string); ok && Valid(v) {
		return v
	}
	return DefaultLang
}

// Text 是一条中英双语文本（Zh 为简体中文，En 为英文）。
type Text struct {
	Zh string
	En string
}

// B 构造双语文本（供错误 data 载荷中的用户说明字段使用；响应层按语言展开）。
func B(zh, en string) Text { return Text{Zh: zh, En: en} }

// For 按语言选字：中文返回 Zh；英文返回 En，缺失时回落中文并记录告警。
func (t Text) For(lang string) string {
	if Normalize(lang) == LangEnUS {
		if t.En != "" {
			return t.En
		}
		if t.Zh != "" {
			slog.Warn("i18n: missing en-US translation, falling back to zh-CN", "zh", t.Zh)
		}
		return t.Zh
	}
	if t.Zh != "" {
		return t.Zh
	}
	return t.En
}

// String 实现 fmt.Stringer（默认中文）。
func (t Text) String() string { return t.For(LangZhCN) }

// MarshalJSON 在未经 LocalizeValue 展开时输出中文文案（不暴露内部结构）。
func (t Text) MarshalJSON() ([]byte, error) { return json.Marshal(t.For(LangZhCN)) }

// T 按 ctx 上的请求语言即时选字（服务层动态原因句等构造入口）。
func T(ctx context.Context, zh, en string) string {
	return Text{Zh: zh, En: en}.For(FromContext(ctx))
}

// Localizable 是可自行按语言本地化的载荷类型（如 errcode.ValidationData）。
type Localizable interface {
	Localize(lang string) any
}

var textType = reflect.TypeOf(Text{})

// LocalizeValue 返回 v 的语言本地化副本：把嵌套在 map/slice/struct 中的
// Text 与 Localizable 替换为按 lang 选字后的值；机器字段与普通字符串原样保留。
func LocalizeValue(v any, lang string) any {
	if v == nil {
		return nil
	}
	lang = Normalize(lang)
	if l, ok := v.(Localizable); ok {
		if out := l.Localize(lang); out != nil {
			return out
		}
	}
	switch t := v.(type) {
	case Text:
		return t.For(lang)
	case *Text:
		if t == nil {
			return nil
		}
		return t.For(lang)
	}
	rv := reflect.ValueOf(v)
	out := localizeRV(rv, lang)
	if !out.IsValid() || !out.CanInterface() {
		return v
	}
	return out.Interface()
}

func localizeRV(rv reflect.Value, lang string) reflect.Value {
	if !rv.IsValid() {
		return rv
	}
	if rv.CanInterface() {
		if l, ok := rv.Interface().(Localizable); ok {
			if lv := l.Localize(lang); lv != nil {
				out := reflect.ValueOf(lv)
				if out.Type().AssignableTo(rv.Type()) {
					return out
				}
				if rv.Kind() == reflect.Pointer && out.Type().AssignableTo(rv.Type().Elem()) {
					p := reflect.New(rv.Type().Elem())
					p.Elem().Set(out)
					return p
				}
			}
		}
	}
	if rv.Type() == textType {
		if t, ok := rv.Interface().(Text); ok {
			return reflect.ValueOf(t.For(lang))
		}
	}
	switch rv.Kind() {
	case reflect.Interface:
		if rv.IsNil() {
			return rv
		}
		elem := localizeRV(rv.Elem(), lang)
		if !elem.IsValid() || !elem.Type().AssignableTo(rv.Type()) {
			if rv.Elem().Type().AssignableTo(rv.Type()) {
				elem = rv.Elem()
			} else {
				return rv
			}
		}
		out := reflect.New(rv.Type()).Elem()
		out.Set(elem)
		return out
	case reflect.Pointer:
		if rv.IsNil() {
			return rv
		}
		elem := localizeRV(rv.Elem(), lang)
		if !elem.IsValid() || !elem.Type().AssignableTo(rv.Type().Elem()) {
			return rv
		}
		out := reflect.New(rv.Type().Elem())
		out.Elem().Set(elem)
		return out
	case reflect.Map:
		if rv.IsNil() {
			return rv
		}
		out := reflect.MakeMapWithSize(rv.Type(), rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			k := iter.Key()
			v := iter.Value()
			lv := localizeRV(v, lang)
			if lv.IsValid() && lv.Type().AssignableTo(rv.Type().Elem()) {
				out.SetMapIndex(k, lv)
			} else {
				out.SetMapIndex(k, v)
			}
		}
		return out
	case reflect.Slice:
		if rv.IsNil() {
			return rv
		}
		out := reflect.MakeSlice(rv.Type(), rv.Len(), rv.Len())
		for i := 0; i < rv.Len(); i++ {
			lv := localizeRV(rv.Index(i), lang)
			if lv.IsValid() && lv.Type().AssignableTo(rv.Type().Elem()) {
				out.Index(i).Set(lv)
			} else {
				out.Index(i).Set(rv.Index(i))
			}
		}
		return out
	case reflect.Array:
		out := reflect.New(rv.Type()).Elem()
		for i := 0; i < rv.Len(); i++ {
			lv := localizeRV(rv.Index(i), lang)
			if lv.IsValid() && lv.Type().AssignableTo(rv.Type().Elem()) {
				out.Index(i).Set(lv)
			} else {
				out.Index(i).Set(rv.Index(i))
			}
		}
		return out
	case reflect.Struct:
		out := reflect.New(rv.Type()).Elem()
		out.Set(rv)
		for i := 0; i < rv.NumField(); i++ {
			sf := rv.Type().Field(i)
			if !sf.IsExported() {
				continue
			}
			fv := rv.Field(i)
			if !fv.CanInterface() {
				continue
			}
			lv := localizeRV(fv, lang)
			if !lv.IsValid() {
				continue
			}
			if lv.Type().AssignableTo(fv.Type()) {
				out.Field(i).Set(lv)
			}
		}
		return out
	default:
		return rv
	}
}
