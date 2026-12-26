package servicemgmt

import (
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
)

// UnitActionGuard 统一校验链（api §4.1.4 跨接口复用规则，I-04）：unit 名称
// 形态（SVC_001）→ 存在性（SVC_003，实况经 Gateway.GetUnit）→ 类型边界
// （SVC_004）→ 两态主轴（SVC_005）；逐级返回，D-09 校验顺序。纯函数部分
// 在本文件，存在性在 service/action 编排中执行。

// guardUnitName 校验 unit 名称形态（SVC_001：官方后缀集正则，空名/畸形名
// 均非法——R-14 全部服务端校验）。
func guardUnitName(name string) *errcode.Error {
	if !unitNameRe.MatchString(name) {
		return errcode.ErrSvcInvalidUnitName
	}
	return nil
}

// guardUnitType 校验动作类型边界（SVC_004：仅 .service 可操作，I-04）。
// 须在 guardUnitName 之后调用（形态合法保证后缀在官方全集内，类型由后缀
// 归一——§4.1.1 unitType 口径）。
func guardUnitType(name string) *errcode.Error {
	if sysd.UnitTypeOf(name) != TypeService {
		return errcode.ErrSvcUnitTypeNotActionable
	}
	return nil
}

// guardToggleable 校验自启两态主轴（SVC_005：enabledState 非 enabled/disabled
// 精确两态即不可切换，⚠️A14/D-05 权威口径；A-S4）。
func guardToggleable(enabledState string) *errcode.Error {
	if enabledState != EnabledStateEnabled && enabledState != EnabledStateDisabled {
		return errcode.ErrSvcAutostartNotToggleable
	}
	return nil
}

// canOperate 服务端权威计算操作入口（I-07/D-05：unitType==service）。
func canOperate(unitType string) bool { return unitType == TypeService }

// canToggleAutostart 服务端权威计算自启切换入口（⚠️A14：canOperate ∧
// enabledState∈两态主轴；前端不自行推断）。
func canToggleAutostart(unitType, enabledState string) bool {
	return canOperate(unitType) && guardToggleable(enabledState) == nil
}

// LogReadGuard 单元级日志可见守卫（api v1.2 D-12，领域服务；LogReader 编排的
// 首道业务校验，先于存在性校验与系统日志读取——I-09）：readonly 请求单元全名
// 以 APP_UNIT_PREFIX 开头的面板托管应用单元 → AUTH_008
// （message=「权限不足」，data={reason:"app_log_admin_only"}，复用 account-auth
// 角色边界码不新增码）；admin 恒放行；按单元全名做区分大小写的前缀匹配、
// 不限类型后缀。拒绝响应与该单元是否存在、是否在运行无关（守卫先于存在性
// 校验——不暴露单元是否存在，防枚举）。角色取自会话身份（中间件已认证），
// 不自建会话解析；游标不是授权凭证——管理员期间取得的续读游标被只读角色
// 使用同样在此被拒（D-11 v1.2）。
func guardLogRead(role, name string) *errcode.Error {
	if role == RoleReadonly && strings.HasPrefix(name, AppUnitPrefix) {
		return errcode.ErrForbidden.WithData(LogGuardData{Reason: ReasonAppLogAdminOnly})
	}
	return nil
}

// canViewLogs 服务端权威计算日志入口可见性（v1.2 D-12⑥，与 guardLogRead 同
// 一口径）：admin 恒 true；readonly = 未命中前缀。list 与 detail 均随会话角色
// 计算下发，前端据此渲染「日志」页签、不自行推断、不内置前缀（D-05 同一
// 权威口径）。
func canViewLogs(role, name string) bool {
	return guardLogRead(role, name) == nil
}

// guardLogLines 校验 lines 档位（AUTH_012 field=lines：非档位值拒绝；省略由
// 调用方先归一为 LogTailDefault）。
func guardLogLines(lines int) *errcode.Error {
	for _, v := range LogTailOptions {
		if lines == v {
			return nil
		}
	}
	return errcode.ErrValidation.WithFields(errcode.Field(
		"lines", "行数只支持 200、500、1000", "Lines must be 200, 500, or 1000",
	))
}

// guardLogCursor 校验续读游标格式（AUTH_012 field=afterCursor：LOG_CURSOR_
// PATTERN 字符集与长度校验、不解析语义，D-10）。
func guardLogCursor(cursor string) *errcode.Error {
	if !logCursorRe.MatchString(cursor) {
		return errcode.ErrValidation.WithFields(errcode.Field(
			"afterCursor", "日志读取位置格式不正确，请重新加载",
			"Invalid log cursor format; please reload",
		))
	}
	return nil
}

// parseStateFilter 解析 list 的 state 过滤参数（SVC_002：逗号分隔
// service_active_state 多值，如 active,failed；空串=不过滤；任一值非法整体
// 拒绝——严格匹配不做空白宽容，R-14）。
func parseStateFilter(raw string) (map[string]bool, error) {
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	allowed := map[string]bool{
		ActiveStateActive: true, ActiveStateInactive: true, ActiveStateFailed: true,
	}
	out := make(map[string]bool, len(parts))
	for _, p := range parts {
		if !allowed[p] {
			return nil, errcode.ErrSvcInvalidStateFilter
		}
		out[p] = true
	}
	return out, nil
}
