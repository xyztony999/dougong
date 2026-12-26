// Package errcode 是业务错误码集中定义与注册机制（共享内核：api 与 service
// 共同依赖，避免 service→api 反向依赖；backend-rules §4「或同层」条款）。
//
// 错误由 symbol（契约错误标识，如 AUTH_001）+ message（人读提示）构成，
// 可选携带 data 载荷（如 AUTH_004 的 remainingSeconds、AUTH_012 的 fields）。
//
// v0.8.0（api-account-auth.md v2.7 §3.4「错误消息语言」）：每个业务错误码
// 持有中英两份固定 message（New 第三参为英文；缺省 Empty 时英文请求回落
// 中文并记录日志）。响应封装层按请求语言调用 Localized(lang) 选字；字段校验
// FieldError 与错误 data 中面向用户的说明字段同样支持双语。
//
// 响应通道（api-account-auth.md §3.4，Gate 2 E1 修复 2026-11-14）：
// 包络 code 字段直接上线 symbol 符号串（成功恒为数值 0）；数值错误码不使用
// ——前端 http.ts 以 String(env.code) 比对 'AUTH_xxx' 符号，契约 §3.4 的
// code 列即 AUTH_001~014 符号本身。
package errcode

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/dougong/dougong/backend/internal/i18n"
)

// Error 实现标准 error 接口的业务错误；经 %w 包装后仍可被 errors.As 提取。
type Error struct {
	symbol    string
	message   string // 简体中文固定文案（默认语言）
	messageEn string // 英文固定文案（v0.8.0 双语；缺省时英文回落中文）
	data      any
}

// registry 记录经 New 定义的全部业务错误（供测试校验全部双语齐备）。
var (
	registryMu sync.Mutex
	registry   []*Error
)

// New 定义一个业务错误（各模块错误集中在自己的文件中定义，禁止 handler 裸写码）。
// messageEn 为英文固定文案（v0.8.0 双语要求：新增/修改用户可见错误文案必须同时
// 提供中英两份；为兼容外部临时构造保留可变参数形态，但业务 sentinel 一律传齐）。
func New(symbol, message string, messageEn ...string) *Error {
	en := ""
	if len(messageEn) > 0 {
		en = messageEn[0]
	}
	e := &Error{symbol: symbol, message: message, messageEn: en}
	registryMu.Lock()
	registry = append(registry, e)
	registryMu.Unlock()
	return e
}

// All 返回当前进程经 New 定义的全部业务错误（测试/审计用）。
func All() []*Error {
	registryMu.Lock()
	defer registryMu.Unlock()
	out := make([]*Error, len(registry))
	copy(out, registry)
	return out
}

// Error 实现 error 接口（含 symbol，便于日志检索；日志按默认中文，不随请求语言）。
func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.symbol, e.message)
}

// Symbol 返回契约错误标识（如 AUTH_001；响应包络 code 字段取此值）。
func (e *Error) Symbol() string { return e.symbol }

// Message 返回默认（简体中文）人读提示；响应输出请经 Localized 按请求语言选字。
func (e *Error) Message() string { return e.message }

// MessageEn 返回英文固定文案（未定义时为 ""）。
func (e *Error) MessageEn() string { return e.messageEn }

// Data 返回附加载荷（响应包络 data 字段；无则为 nil）。
func (e *Error) Data() any { return e.data }

// Localized 返回按请求语言本地化后的错误副本（不改动 sentinel 本体）：
//   - message 按语言选字（英文缺失回落中文并记录 slog.Warn）；
//   - ValidationData 的 fields[].message 按语言选字（MessageEn 缺失回落中文并记录）；
//   - 其余 data 载荷中的 i18n.Text / Localizable 按语言展开。
func (e *Error) Localized(lang string) *Error {
	if e == nil {
		return nil
	}
	ne := *e
	ne.data = localizeData(e.data, lang)
	if i18n.Normalize(lang) == i18n.LangEnUS {
		if e.messageEn != "" {
			ne.message = e.messageEn
		} else {
			slog.Warn("i18n: missing en-US error message, falling back to zh-CN",
				"symbol", e.symbol)
		}
	}
	return &ne
}

// WithData 返回携带 data 载荷的副本（sentinel 本体不可变，避免共享污染）。
func (e *Error) WithData(data any) *Error {
	ne := *e
	ne.data = data
	return &ne
}

// FieldError 是 AUTH_012 类逐字段校验错误的单项（R-14：data.fields[]）。
// Message 为中文文案（默认语言），MessageEn 为英文文案（v0.8.0 双语；
// json:"-" 不进入响应结构，响应层按请求语言选字后仍以 message 输出）。
type FieldError struct {
	Field     string `json:"field"`
	Message   string `json:"message"`
	MessageEn string `json:"-"`
}

// Field 构造中英双语的字段校验错误项。
func Field(field, zh, en string) FieldError {
	return FieldError{Field: field, Message: zh, MessageEn: en}
}

// Localized 返回按请求语言选字后的 FieldError 副本（英文缺失回落中文并记录）。
func (f FieldError) Localized(lang string) FieldError {
	if i18n.Normalize(lang) == i18n.LangEnUS {
		if f.MessageEn != "" {
			return FieldError{Field: f.Field, Message: f.MessageEn}
		}
		slog.Warn("i18n: missing en-US field message, falling back to zh-CN",
			"field", f.Field)
	}
	return FieldError{Field: f.Field, Message: f.Message}
}

// ValidationData 是校验失败错误的 data 结构：{"fields":[{field,message}]}。
type ValidationData struct {
	Fields []FieldError `json:"fields"`
}

// Localize 实现 i18n.Localizable：逐字段按语言选字。
func (d ValidationData) Localize(lang string) any {
	var fields []FieldError
	if d.Fields != nil {
		fields = make([]FieldError, len(d.Fields))
		for i, f := range d.Fields {
			fields[i] = f.Localized(lang)
		}
	}
	return ValidationData{Fields: fields}
}

// WithFields 返回附带逐字段错误列表的校验失败错误副本。
func (e *Error) WithFields(fields ...FieldError) *Error {
	return e.WithData(ValidationData{Fields: fields})
}

func localizeData(data any, lang string) any {
	if data == nil {
		return nil
	}
	switch d := data.(type) {
	case ValidationData:
		return d.Localize(lang)
	case *ValidationData:
		if d == nil {
			return nil
		}
		v := d.Localize(lang).(ValidationData)
		return &v
	default:
		return i18n.LocalizeValue(data, lang)
	}
}
