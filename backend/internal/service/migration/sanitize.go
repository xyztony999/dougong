package migration

import (
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// sanitize.go 是输出尾部/错误文本脱敏与截断（D-14 / I-06 / I-02）：
// 任何响应、日志、审计 detail、任务输出均不含数据库密码、证书私钥、宝塔面板
// 凭据或敏感元数据；输出尾部 ≤ OutputTailLines 行、脱敏后 `\n` 连接。

// sensitiveKeys 是脱敏行关键字（命中且出现 `=`/`:` 时对值打码）。
var sensitiveKeys = []string{
	"password", "passwd", "requirepass", "secret", "token", "apikey", "api_key",
	"private key", "private_key", "masterauth", "rootpw",
}

// sanitizeOutput 对任务输出尾部脱敏并截断至 ≤ OutputTailLines 行：私钥块
// （BEGIN/END 之间多行）整体替换为占位标记，普通行按敏感键值打码。
func sanitizeOutput(raw string) string {
	if raw == "" {
		return ""
	}
	lines := splitLines(raw)
	out := make([]string, 0, len(lines))
	inKeyBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if inKeyBlock {
			if strings.Contains(trimmed, "END") && (strings.Contains(trimmed, "PRIVATE KEY") || strings.Contains(trimmed, "RSA") || strings.Contains(trimmed, "EC")) {
				inKeyBlock = false
			}
			continue
		}
		if isPrivateKeyMarker(trimmed) {
			out = append(out, "[已脱敏的密钥内容]")
			if !(strings.Contains(trimmed, "END") && strings.Contains(trimmed, "-----")) {
				inKeyBlock = true
			}
			continue
		}
		out = append(out, sanitizeLine(line))
	}
	if len(out) > OutputTailLines {
		out = out[len(out)-OutputTailLines:]
	}
	return strings.Join(out, "\n")
}

func isPrivateKeyMarker(trimmed string) bool {
	if strings.Contains(trimmed, "PRIVATE KEY") || strings.Contains(trimmed, "BEGIN RSA") || strings.Contains(trimmed, "BEGIN EC") {
		return true
	}
	return false
}

// sanitizeLine 对单行脱敏：私钥块整行替换；敏感键值打码。
func sanitizeLine(line string) string {
	trimmed := strings.TrimSpace(line)
	if isPrivateKeyMarker(trimmed) {
		return "[已脱敏的密钥内容]"
	}
	lower := strings.ToLower(trimmed)
	for _, k := range sensitiveKeys {
		if !strings.Contains(lower, k) {
			continue
		}
		if idx := strings.IndexAny(trimmed, "=:"); idx >= 0 {
			// 保留键名与前缀，值统一打码（兼容 key=value / "password": "xxx"）。
			prefix := trimmed[:idx+1]
			return prefix + " ***"
		}
		return "[已脱敏]"
	}
	return line
}

// taskErrorText 构造任务错误文本：MIG_xxx: <中文固定消息>[: <reason>]（D-14）。
func taskErrorText(ec *errcode.Error, reason string) string {
	if ec == nil {
		return sanitizeReason(reason)
	}
	text := ec.Symbol() + ": " + ec.Message()
	if reason = strings.TrimSpace(reason); reason != "" {
		text += ": " + sanitizeReason(reason)
	}
	return text
}

// taskErrorCode 提取错误码 symbol（用于 finished 审计 detail.errorCode）。
func taskErrorCode(ec *errcode.Error) string {
	if ec == nil {
		return ""
	}
	return ec.Symbol()
}
