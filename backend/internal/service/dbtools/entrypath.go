// entrypath.go 是工具访问配置对安全入口路径的自动跟随（v0.7 D-27，A3 烘焙
// 侧；v1.9 收窄——回环地址改用不带入口前缀的规范路径，用户裁定备选落法）。
//
// 三通道（消费面收窄后）：
//
//	(a) 钩子主通道 OnEntryPathChanged（panel-core D-P21，main 装配注册）——
//	    入口变更实际只需重写 phpMyAdmin 的 SignonURL；gate 标记 span /
//	    signon.php 仅在回环地址非规范或 scheme 过期时重写（旧装机迁移）；
//	(b) 启动自愈 SelfHealEntryPath（main RecoverInFlight 同处调用）——覆盖
//	    经服务器终端命令修改入口路径后重启面板的主路径，以及既有装机回环
//	    地址的一次性迁移（v0.6.11 收口后恢复工具可用的必要步骤）；
//	(c) 惰性校正 syncEntryPathForRef（access/open、access/reopen 与 install
//	    执行链在构造 URL / 注入前执行）——不一致项即重写，失败不阻断打开。
//
// staleCheck 以磁盘实况为准（零台账，I-15）：gate 标记 span 的 proxy_pass
// 须为规范回环地址（scheme 为当前面板 TLS 态）；signon.php 回调须为规范回环
// 地址；config.inc.php SignonURL 前缀须与当前入口路径一致（唯一随入口路径
// 比对项）。任一不含（或文件读失败）即判不一致。
//
// 滞后窗口安全：迁移完成前带旧入口前缀的回环请求由提供方收口规则拒绝而非
// 放开（api-panel-core.md D-P22③，标准 404 不落入页面兜底；已随 v0.6.11
// 落码）。既有装机统一迁移＝启动自愈与首次打开/安装的惰性校正必须执行
// staleCheck 判定与回环地址重写——消除回环地址对入口路径的依赖。
//
// 并行保护：nginx 配置文件的刷新（gate/域名/TLS/本文件）共用 s.refreshMu
// 串行执行（钩子、惰性、启动自愈、域名联动共用）。
package dbtools

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/i18n"
	storedbt "github.com/dougong/dougong/backend/internal/store/dbtools"
)

// entryPathStaleReport staleCheck 结论（逐项）。
type entryPathStaleReport struct {
	gateStale    bool // gate 标记 span 回环地址非规范或 scheme 过期
	signonStale  bool // signon.php 回调非规范或 scheme 过期（phpmyadmin）
	signonURLOld bool // config.inc.php SignonURL 入口前缀过期（phpmyadmin）
}

func (r entryPathStaleReport) stale() bool {
	return r.gateStale || r.signonStale || r.signonURLOld
}

// canonicalGatePass 规范 gate 回环 proxy_pass 判定文本（D-27④：span 内须含
// proxy_pass {scheme}://127.0.0.1:{ListenPort}/dbtool/gate/verify;）。
func canonicalGatePass(pa PanelAccess) string {
	return "proxy_pass " + panelLoopbackBase(pa) + GateVerifyPath + ";"
}

// canonicalSignonVerify 规范 signon.php 回调地址（D-27④）。
func canonicalSignonVerify(pa PanelAccess) string {
	return panelLoopbackBase(pa) + SignonVerifyPath
}

// reopenPrefix 当前入口路径下的 reopen 前缀（config.inc.php 唯一随入口路径
// 比对项；EntryPath 含前导 /，关闭时为空——SignonURL 即以 /dbtool/access/
// reopen 开头。路径字符集无引号/反斜杠，phpEscape 不改变其形态）。
func reopenPrefix(pa PanelAccess) string {
	return pa.EntryPath + SignonReopenPath + "?instanceId="
}

// staleCheckForRef 逐项判定单个工具落点（以磁盘实况为准；文件读失败=判不
// 一一致——fail-closed 宁可重写；gate 标记缺失=不判 stale——注入缺失是另一
// 类故障，由运行态探测与安装链负责，staleCheck 只比对已烘焙项）。
func (s *Service) staleCheckForRef(toolType string, ref siteRef, pa PanelAccess) entryPathStaleReport {
	var rep entryPathStaleReport
	content, _, err := s.nginx.ReadFile(ref.File)
	switch {
	case err == nil:
		if hasMarker(content, markerKeyGate) && !strings.Contains(content, canonicalGatePass(pa)) {
			rep.gateStale = true
		}
	case errors.Is(err, os.ErrNotExist):
		// 落点文件已被外部移除——无可比对待同步项。
	default:
		rep.gateStale = true // 读取失败判不一致（fail-closed：宁可重写）
	}
	if toolType == storedbt.ToolPHPMyAdmin {
		dir := s.phpMyAdminDir()
		if b, err := s.deploy.ReadFile(filepath.Join(dir, "signon.php")); err != nil ||
			!strings.Contains(string(b), canonicalSignonVerify(pa)) {
			rep.signonStale = true
		}
		if b, err := s.deploy.ReadFile(filepath.Join(dir, "config.inc.php")); err != nil ||
			!strings.Contains(string(b), reopenPrefix(pa)) {
			rep.signonURLOld = true
		}
	}
	return rep
}

// syncEntryPathForRef 惰性校正通道（c）：staleCheck → 不一致项 rebake；失败
// 记日志不阻断调用方（打开/安装），已成功步骤不回滚（D-27⑦）。
func (s *Service) syncEntryPathForRef(ctx context.Context, toolType string, ref siteRef, pa PanelAccess) {
	rep := s.staleCheckForRef(toolType, ref, pa)
	if !rep.stale() {
		return
	}
	if err := s.rebakeEntryPathForRef(ctx, toolType, ref, pa, rep); err != nil {
		slog.WarnContext(ctx, "dbtools: entry path lazy rebake failed (open not blocked)",
			"file", ref.File, "err", err)
	}
}

// rebakeEntryPathForRef 按项执行重写（一致项零写入；同文件串行化——nginx
// 文件刷新互斥 s.refreshMu 与域名/TLS 对账共用；D-27⑤）。
func (s *Service) rebakeEntryPathForRef(ctx context.Context, toolType string, ref siteRef, pa PanelAccess, rep entryPathStaleReport) error {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	var firstErr error
	// (1) gate 标记 span 重写（仅当回环地址非规范或 scheme 过期）：strip 旧
	// span → 按规范回环地址重新 gateLocationInsert → ConfigApply（R-06：
	// 备份→写入→nginx -t→失败字节复原+reload）；自动落地块与既有面板域块
	// 两形态均适用，gate 为两工具共享同文件只重写一次；工具 location 注入
	// 字节与其余字节不动（D-27⑤(1)）。
	if rep.gateStale {
		if err := s.rebakeGateSpan(ctx, ref, pa); err != nil && firstErr == nil {
			firstErr = fmt.Errorf(i18n.T(ctx,
				"访问校验转发地址重写失败: %v", "Failed to rewrite gate proxy_pass address: %v"), err)
		}
	}
	// (2)(3) phpMyAdmin 专属文件整文件重渲染（非局部替换——D-25 v0.6.9 教训，
	// 走既有模板与 phpSingleQuoteBalance 回归锁）。
	if toolType == storedbt.ToolPHPMyAdmin {
		if rep.signonURLOld {
			if err := s.rewriteConfigIncPHP(ctx, ref, pa); err != nil && firstErr == nil {
				firstErr = fmt.Errorf(i18n.T(ctx,
					"phpMyAdmin 配置文件（config.inc.php）重写失败: %v",
					"Failed to rewrite phpMyAdmin config file (config.inc.php): %v"), err)
			}
		}
		if rep.signonStale {
			if err := s.rewriteSignonPHP(ctx, pa); err != nil && firstErr == nil {
				firstErr = fmt.Errorf(i18n.T(ctx,
					"phpMyAdmin 登录脚本（signon.php）重写失败: %v",
					"Failed to rewrite phpMyAdmin signon script (signon.php): %v"), err)
			}
		}
	}
	return firstErr
}

// rebakeGateSpan gate 标记 span 重写（D-27⑤(1)）：stripMarker 移除旧 span →
// ref.Index 定位 server 块 → EndOfBlockBody 按当前 PanelAccess 重新插入规范
// 回环地址形态 → ConfigApply。
func (s *Service) rebakeGateSpan(ctx context.Context, ref siteRef, pa PanelAccess) error {
	secret, err := s.ensureInternalSecret()
	if err != nil {
		return err
	}
	content, _, err := s.nginx.ReadFile(ref.File)
	if err != nil {
		return fmt.Errorf("dbtools: read gate rebake target %s: %w", ref.File, err)
	}
	stripped, _, err := stripMarker(content, markerKeyGate)
	if err != nil {
		return err
	}
	tree := nginxx.Parse(stripped)
	blocks := nginxx.ExtractServers(tree)
	if ref.Index < 0 || ref.Index >= len(blocks) {
		return fmt.Errorf("dbtools: gate rebake target server block #%d out of range (%s)", ref.Index, ref.File)
	}
	blk := blocks[ref.Index]
	indent := tree.IndentOf(blk.Node)
	at := tree.EndOfBlockBody(blk.Node)
	if err := tree.Apply(at, at, gateLocationInsert(indent, pa, secret)); err != nil {
		return fmt.Errorf("dbtools: apply gate rebake span: %w", err)
	}
	newContent, err := tree.Serialize()
	if err != nil {
		return fmt.Errorf("dbtools: serialize gate rebake: %w", err)
	}
	if err := s.pipeline.ConfigApply(ctx, ref.File, newContent, false); err != nil {
		return fmt.Errorf("dbtools: config pipeline apply (gate rebake): %w", err)
	}
	return nil
}

// rewriteConfigIncPHP config.inc.php 整文件重渲染（D-27⑤(2)：仅 phpmyadmin
// 已装且 SignonURL 前缀 ≠ 当前入口路径——以当前 PanelAccess 重渲染 SignonURL
// 并整文件重写 0644；blowfish_secret 自档案密文解密取回不变、TempDir 取当前
// 程序目录，D-26）。
func (s *Service) rewriteConfigIncPHP(ctx context.Context, ref siteRef, pa PanelAccess) error {
	a, err := s.store.Tool().GetByType(ctx, storedbt.ToolPHPMyAdmin)
	if err != nil {
		return fmt.Errorf("dbtools: get phpmyadmin archive: %w", err)
	}
	if a == nil {
		return nil // 已卸载（钩子与打开竞态）——零写入
	}
	var cj toolCredJSON
	if err := s.decryptToolCreds(a.CredCipher, &cj); err != nil {
		return err
	}
	dir := s.phpMyAdminDir()
	cfg := configIncPHP(configIncPHPParams{
		BlowfishSecret:   cj.BlowfishSecret,
		SignonScriptPath: filepath.Join(dir, "signon.php"),
		SignonURLExpr:    s.signonURLFor(ref, pa),
		TempDir:          filepath.Join(dir, "tmp"),
	})
	return s.deploy.WriteFile(filepath.Join(dir, "config.inc.php"), []byte(cfg), 0o644)
}

// rewriteSignonPHP signon.php 整文件重渲染（D-27⑤(3)：仅当回调非规范或
// scheme 过期——verifyURL 以当前 PanelAccess 重渲染；内部秘密头取
// ensureInternalSecret 既有值；https 态 curl 校验豁免同 D-25）。
func (s *Service) rewriteSignonPHP(ctx context.Context, pa PanelAccess) error {
	secret, err := s.ensureInternalSecret()
	if err != nil {
		return err
	}
	signon := signonPHP(canonicalSignonVerify(pa), secret)
	return s.deploy.WriteFile(filepath.Join(s.phpMyAdminDir(), "signon.php"), []byte(signon), 0o644)
}

// syncAllInstalledEntryPath 全部已装工具的 staleCheck→rebake（钩子与启动自愈
// 共用编排；逐工具尽力同步，失败记日志继续——D-27⑦ 已成功步骤不回滚）。
func (s *Service) syncAllInstalledEntryPath(ctx context.Context) {
	archives, err := s.store.Tool().List(ctx)
	if err != nil {
		slog.WarnContext(ctx, "dbtools: entry path sync list archives failed", "err", err)
		return
	}
	pa, err := s.panel.PanelAccess(ctx)
	if err != nil {
		slog.WarnContext(ctx, "dbtools: entry path sync panel access read failed", "err", err)
		return
	}
	for i := range archives {
		ref, rerr := parseSiteRef(archives[i].SiteRef)
		if rerr != nil {
			continue // 档案 siteRef 损坏——惰性校正无法寻址，如实跳过
		}
		rep := s.staleCheckForRef(archives[i].ToolType, ref, pa)
		if !rep.stale() {
			continue
		}
		if err := s.rebakeEntryPathForRef(ctx, archives[i].ToolType, ref, pa, rep); err != nil {
			slog.WarnContext(ctx, "dbtools: entry path rebake failed (lazy self-heal pending)",
				"tool", archives[i].ToolType, "file", ref.File, "err", err)
		}
	}
}

// OnEntryPathChanged panel-core 配置变更钩子实现（v0.7 D-P21/D-27③(a)，main
// 装配注册）：安全入口路径开启/重新生成/关闭成功后对已装工具执行 staleCheck
// →不一致项重写——v1.9 收窄后入口变更实际只需重写 phpMyAdmin 的 SignonURL；
// gate 标记 span / signon.php 仅在回环地址非规范或 scheme 过期时重写（旧装机
// 迁移）。失败不阻断配置变更（panel-core 侧 recover+slog；本侧记日志，启动
// 自愈与 open 惰性校正兜底自愈）。CLI entrypath regen|off 为独立进程不触发。
func (s *Service) OnEntryPathChanged(ctx context.Context, enabled bool, entryPath string) {
	// enabled/entryPath 为通知信息——重写以 PanelAccess 实时读为准（契约注）。
	s.syncAllInstalledEntryPath(ctx)
}

// SelfHealEntryPath 启动自愈（D-27③(b)，main RecoverInFlight 同处调用）：
// 覆盖经服务器终端命令修改入口路径后重启面板的主路径，以及既有装机回环地址
// 的一次性迁移（升级后首次启动执行；一致项零写入幂等）。
func (s *Service) SelfHealEntryPath(ctx context.Context) {
	s.syncAllInstalledEntryPath(ctx)
}

// entryPathStalePtr tool/list entryPathStale 投影（D-27⑨）：未装/落点解析
// 失败=null；已装=staleCheck 结论（回环地址待迁到规范路径 / scheme 过期 /
// SignonURL 入口前缀过期——v1.9 收窄语义）。
func (s *Service) entryPathStalePtr(toolType string, ref *siteRef, pa PanelAccess) *bool {
	if ref == nil {
		return nil
	}
	stale := s.staleCheckForRef(toolType, *ref, pa).stale()
	return &stale
}
