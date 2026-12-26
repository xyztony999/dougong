package auth

import (
	"fmt"
	"regexp"

	"github.com/dougong/dougong/backend/internal/errcode"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// usernameRe 用户名字符集（I-10：非空、≤32、[a-zA-Z0-9_.-]）。
var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,32}$`)

// validateUsername 返回用户名校验错误（nil=通过）。
func validateUsername(v string) *errcode.FieldError {
	if v == "" {
		fe := errcode.Field("username", "用户名不能为空", "Username cannot be empty")
		return &fe
	}
	if len(v) > UsernameMaxLength || !usernameRe.MatchString(v) {
		fe := errcode.Field("username",
			fmt.Sprintf("用户名须为 %d 字符以内的大小写字母、数字、_.- 组合", UsernameMaxLength),
			fmt.Sprintf("Username must be at most %d characters using letters, digits, and _.-", UsernameMaxLength))
		return &fe
	}
	return nil
}

// validatePassword 返回密码校验错误（A10：≥8；bcrypt 上限 72 字节）。
func validatePassword(v string) *errcode.FieldError {
	if len(v) < PasswordMinLength {
		fe := errcode.Field("password",
			fmt.Sprintf("密码长度不能少于 %d 位", PasswordMinLength),
			fmt.Sprintf("Password must be at least %d characters", PasswordMinLength))
		return &fe
	}
	if len(v) > PasswordMaxLength {
		fe := errcode.Field("password",
			fmt.Sprintf("密码长度不能超过 %d 字节", PasswordMaxLength),
			fmt.Sprintf("Password cannot exceed %d bytes", PasswordMaxLength))
		return &fe
	}
	return nil
}

// validateRole 返回角色校验错误（panel_role 枚举）。
func validateRole(v string) *errcode.FieldError {
	if v != storeauth.RoleAdmin && v != storeauth.RoleReadonly {
		fe := errcode.Field("role", "角色必须是 admin 或 readonly", "Role must be admin or readonly")
		return &fe
	}
	return nil
}
