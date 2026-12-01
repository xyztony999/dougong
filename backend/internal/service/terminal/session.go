package terminal

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

// serve 是会话交互主循环（握手守卫通过 → Attach 后在连接 goroutine 上运行；
// 返回=连接终结，统一清理已由 readLoop/写泵/生命周期侧的 close 触发完成）。
func (s *Session) serve() {
	s.Conn.SetPongHandler(func() {
		// pong 即续期读截止（A-T8：读截止到点=2 次未答等价实现）。
		_ = s.Conn.SetReadDeadline(s.svc.clock().Add(s.svc.limits.PongWait))
	})
	_ = s.Conn.SetReadDeadline(s.svc.clock().Add(s.svc.limits.PongWait))
	s.readLoop()
	// 读循环退出：客户端 close/读错误已触发 close；兜底再触发一次（幂等，
	// closing 闸门保证真实原因不被覆盖）。
	s.close(ReasonSelfClose, "read loop exited")
}

// readLoop 逐帧解码与分派（I-06 帧协议完整性守卫）。
func (s *Session) readLoop() {
	for {
		raw, err := s.Conn.ReadFrame()
		if err != nil {
			if s.closing.Load() {
				return // 清理中（Kill/Conn.Close 所致）：真实断开原因已定，抑制覆盖
			}
			if wsReadTimeout(err) {
				s.close(ReasonNetworkError, "read deadline exceeded")
			} else {
				// 客户端 close 帧 / 连接层错误：按 self_close 走统一清理。
				s.close(ReasonSelfClose, fmt.Sprintf("read: %v", err))
			}
			return
		}
		if done := s.handleFrame(raw); done {
			return
		}
	}
}

// handleFrame 处理一条客户端帧；返回 true=读循环终止（协议违规断开）。
func (s *Session) handleFrame(raw []byte) bool {
	var f wsClientFrame
	if err := json.Unmarshal(raw, &f); err != nil {
		s.close(ReasonProtocolError, "frame json decode: "+err.Error())
		return true
	}
	switch f.Type {
	case FrameInput:
		data, err := base64.StdEncoding.DecodeString(f.Data)
		if err != nil {
			s.close(ReasonProtocolError, "input base64 decode: "+err.Error())
			return true
		}
		if len(data) > FrameDataLimit { // I-06：单帧解码后 >16KB
			s.close(ReasonProtocolError, "input frame exceeds 16KB limit")
			return true
		}
		if err := s.PTY.Write(data); err != nil {
			if s.closing.Load() {
				return true // 清理中：无需再触发（真实原因已定）
			}
			// 通道自行结束（v1.4 被调用方约定 6）：主机终端=PTY 已死
			//（shell 退出）self_close 语义；托管会话必须改经 ClassifyEnd
			// 归因——不得沿用 self_close 短路（容器被停止会误记为用户退出）。
			s.closeChannelEnded(err, "pty write")
			return true
		}
		s.touch(s.svc.clock())
		return false
	case FrameResize:
		if f.Cols == 0 || f.Rows == 0 || f.Cols > ResizeMax || f.Rows > ResizeMax {
			s.close(ReasonProtocolError, "resize out of range") // A-T4
			return true
		}
		if err := s.PTY.Resize(f.Cols, f.Rows); err != nil {
			slog.WarnContext(context.Background(), "terminal resize", "session", s.ID, "err", err)
		}
		s.touch(s.svc.clock())
		return false
	default: // 未知帧类型（含客户端误发服务端帧）=协议违规，I-06
		s.close(ReasonProtocolError, "unknown frame type "+f.Type)
		return true
	}
}

// ptyPump 读 PTY 输出写入环形缓冲（永不阻塞：溢出丢最旧，D-04）。
// 退出路径：Kill() 关闭 master → Read 返回错误（清理中抑制，Gate 1 I-08）
// 或通道自行结束（归因后统一清理）。
func (s *Session) ptyPump() {
	buf := make([]byte, 8192)
	for {
		n, err := s.PTY.Read(buf)
		if n > 0 {
			s.ring.write(buf[:n])
		}
		if err != nil {
			if s.closing.Load() {
				// 清理路径（时限到期/面板会话失效/协议违规/self_close）
				// Kill 关闭流造成的 EOF：会话关闭标记抑制——避免真实断开
				// 原因被 self_close 覆盖（Gate 1 I-08/v1.4 约定 6）。
				return
			}
			s.closeChannelEnded(err, "pty read")
			return
		}
	}
}

// closeChannelEnded 通道自行结束（Read 得 EOF/错误，或其后 Write 报错）：
// 主机终端=self_close（shell 退出语义）；托管会话经承载方 ClassifyEnd 归因
// （仅此路径调用一次，classifyOnce；清理路径不调用）。归因返回值取值域外按
// network_error 兜底并记运行日志（v1.5 归因框架 3）；cause 只记运行日志。
func (s *Session) closeChannelEnded(chErr error, where string) {
	if s.Hosted == nil || s.Hosted.ClassifyEnd == nil {
		s.close(ReasonSelfClose, fmt.Sprintf("%s: %v", where, chErr))
		return
	}
	reason, cause := ReasonNetworkError, ""
	s.classifyOnce.Do(func() {
		r, c := s.Hosted.ClassifyEnd(chErr)
		if classifyEndReasons[r] {
			reason = r
		} else {
			// 取值域外：按 network_error 兜底并记日志（v1.5 归因框架 3）。
			slog.Warn("terminal hosted classify end out of domain, fallback network_error",
				"session", s.ID, "reason", r)
			reason = ReasonNetworkError
		}
		cause = c
	})
	s.close(reason, cause)
}

// wsPump 排空环形缓冲输出到 WS（D-04：truncated 标记随恢复批次上线）。
// 退出路径：ring.stop()（清理第一步）或写失败（连接侧终结）。
func (s *Session) wsPump() {
	for {
		chunk, truncated := s.ring.take()
		if chunk == nil {
			return // stopped
		}
		frame := wsServerFrame{
			Type:      FrameOutput,
			Data:      base64.StdEncoding.EncodeToString(chunk),
			Truncated: truncated,
		}
		payload, err := json.Marshal(frame)
		if err != nil {
			s.close(ReasonNetworkError, "output encode: "+err.Error())
			return
		}
		if err := s.Conn.WriteFrame(payload); err != nil {
			s.close(ReasonNetworkError, "output write: "+err.Error())
			return
		}
	}
}

// close 是统一清理单点（I-02/I-07；幂等——closing 闸门保证恰好一次完整
// 清理，且为「清理路径 Kill 造成的 EOF 抑制」的会话关闭标记）：
// closed 帧 → Kill PTY 进程组（先 Kill 后 Wait，v1.4 约定 4）→ 注销会话
// （释放配额）→ closed 审计（动作码取会话 auditProfile）。
func (s *Session) close(reason, cause string) {
	if !s.closing.CompareAndSwap(false, true) {
		return // 已在清理：后续触发（含 Kill 所致 EOF）一律抑制
	}
	now := s.svc.clock()
	svc := s.svc
	slog.Info("terminal session closed", "session", s.ID, "reason", reason,
		"userId", s.UserID, "duration", now.Sub(s.CreatedAt).String(), "cause", cause)

	// 1) 停输出泵（环形缓冲置停，写泵即刻退出，避免与 closed 帧竞争写序）。
	s.ring.stop()

	// 2) closed 帧（一次性完整反馈：reason/closedAt/durationSeconds，D-05）。
	if s.Conn != nil {
		payload, err := json.Marshal(wsServerFrame{Type: FrameClosed, Data: ClosedPayload{
			Reason:          reason,
			ClosedAt:        formatTS(now),
			DurationSeconds: int64(now.Sub(s.CreatedAt).Seconds()),
		}})
		if err == nil {
			if werr := s.Conn.WriteFrame(payload); werr != nil {
				slog.Warn("terminal closed frame write", "session", s.ID, "err", werr)
			}
		}
		// 3) 关闭 WS 通道。
		if cerr := s.Conn.Close(); cerr != nil {
			slog.Debug("terminal ws close", "session", s.ID, "err", cerr)
		}
	}

	// 4) Kill PTY 进程组 + Wait 收割（先 Kill 后 Wait，v1.4 被调用方约定 4；
	//    孤儿进程回收随清理即时，D-03/I-02）；会话作用域 ctx 一并取消
	//   （exec.CommandContext 双保险）。Kill / Wait 返回非 nil 只记运行日志、
	//    不中断清理（约定 5；Wait 返回值不参与归因与审计——约定 3）。
	if s.cancelCtx != nil {
		s.cancelCtx()
	}
	svc.closeHandle(s.PTY)

	// 5) 注销会话（释放并发配额，I-05；幂等）。
	svc.registry.Remove(s.ID)

	// 6) closed 审计（恰好一条，I-07；失败=既成事实不可回滚 → 运行日志
	//    兜底不阻断清理，D-06）。source 映射：self_close=web、其余=system
	//   （含 target_gone）。动作码与对象类型取会话 auditProfile（缺省本模块
	//    码；托管会话取 HostedMeta.AuditProfile；零值档位防御性回落缺省）。
	source := SourceWeb
	if reason != ReasonSelfClose {
		source = SourceSystem
	}
	profile := s.auditProfile.normalize()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := svc.audit.Record(ctx, AuditEntry{
		ActorID:    &s.UserID,
		ActorName:  s.Username,
		Category:   CategorySecurity,
		Action:     profile.ActionClosed,
		ObjectType: profile.ObjectType,
		ObjectID:   s.ID,
		Detail: map[string]any{
			"reason": reason, "durationSeconds": int64(now.Sub(s.CreatedAt).Seconds()),
		},
		Result: ResultSuccess,
		Source: source,
	}); err != nil {
		slog.Error("terminal closed audit fallback", "action", profile.ActionClosed,
			"session", s.ID, "reason", reason, "userId", s.UserID, "err", err)
	}
}
