// handler_terminal.go 是容器内终端两端点（v1.3 C7，api-docker-mgmt.md §4.4.4）
// 的传输层：预检走 HTTP 包络（失败原因对用户可见，D-20）；通道走终端模块
// 握手守卫（Origin → Cookie 会话 → admin，D-23 复用 TerminalHandshakeGuard）
// → 握手内校验链 → 升级 → TerminalSessionHost.Attach（帧泵零新增）。
package dockermgmt

import (
	"errors"

	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	terminalapi "github.com/dougong/dougong/backend/internal/api/terminal"
	"github.com/dougong/dougong/backend/internal/errcode"
	terminalsvc "github.com/dougong/dougong/backend/internal/service/terminal"
	"github.com/gin-gonic/gin"
)

// TerminalCheck GET /docker/container/terminal-check（admin；DaemonGuard 前置
// DK_002）：query {containerId}。校验链与握手共用同一实现（D-20）；失败原因
// 走 HTTP 包络对用户可见；不建立会话、无审计。预检请求计入 panel-core 全局
// 访问频次（D-P24，中间件全局装配自动覆盖）。
func (h *Handler) TerminalCheck(c *gin.Context) {
	ident, ok := middleware.Identity(c)
	if !ok { // 防御双保险：AuthRequired 链路下不可达
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.TerminalCheck(c.Request.Context(), ident.UserID, c.Query("containerId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// TerminalConnect WS /docker/container/terminal-connect（admin；守卫链：
// TerminalHandshakeGuard ①Origin → ②VerifyWs → ③admin）：query {containerId}。
// 握手校验链（升级前 HTTP 语义拒绝，状态映射沿 wsStatus：DK_002→503、其余
// →400/AUTH 档）→ 容器内交互通道 → 登记受治理会话 → 升级 → Attach（阻塞至
// 会话终结）。握手请求计入全局访问频次（D-P24；升级后的帧不计）。
func (h *Handler) TerminalConnect(c *gin.Context) {
	ident, ok := middleware.WsIdentity(c)
	if !ok { // 防御双保险：守卫链路下不可达
		terminalFail(c, errcode.ErrUnauthenticated)
		return
	}
	sess, err := h.svc.TerminalConnect(c.Request.Context(), terminalsvc.WsActor{
		UserID: ident.UserID, Role: ident.Role, RawToken: ident.RawToken,
	}, c.Query("containerId"))
	if err != nil {
		terminalFail(c, err)
		return
	}
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		// 升级失败：gorilla 已写 HTTP 错误响应；对称回收已登记会话（关闭容器内
		// 交互通道 → 注销 → 释放配额 → 断开审计，I-13）。
		h.svc.TerminalAbort(c.Request.Context(), sess)
		return
	}
	// Attach（ready 首帧含 target / 帧泵 / 读循环）阻塞至会话终结；返回错误仅
	// 配额竞态路径（托管会话已登记，实际不可达——防御兜底同 terminal 先例）。
	if aerr := h.svc.TerminalAttach(c.Request.Context(), sess, terminalapi.NewGorillaConn(conn)); aerr != nil {
		terminalFail(c, aerr)
	}
}

// terminalFail 以 HTTP 状态 + 包络输出终端通道握手拒绝（升级前仍是 HTTP 语义；
// 状态映射：DK_002→503 依赖不可用语义、AUTH→401/403、TERM_001/TERM_006/
// DK_033/DK_034 及其余→400；未知错误脱敏 500）。
func terminalFail(c *gin.Context, err error) {
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		response.FailWithStatus(c, 500, errcode.ErrInternal)
		return
	}
	response.FailWithStatus(c, wsStatus(ec), ec)
}
