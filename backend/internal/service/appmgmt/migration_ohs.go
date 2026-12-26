package appmgmt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	storeapp "github.com/dougong/dougong/backend/internal/store/appmgmt"
)

// migration_ohs.go 实现 migration 跨模块契约登记（api-app-mgmt.md 增量
// v1.10）：Node 项目接管登记 OHS（B.2-7）——把宝塔 Node 项目管理器项目登记
// 为 app-mgmt 的 Node 项目档案，接管既有 PM2 进程（不重复启动、不重装依赖）；
// 无法识别/进程不存在 → 需人工（结果如实）；幂等（同名已登记则跳过）。
// 复用既有 app 表与 AppList 读路径（零 DDL / 零迁移 / 零新枚举）；本次接管
// 创建的档案以 created_by=migration 标识，Release 仅撤销这类档案（保守不删
// 项目目录、不停既有 PM2 进程）。

const (
	appNodeAdoptActor = "migration"
	// NodeProjectAdoptionAdopted 本次登记成功。
	NodeProjectAdoptionAdopted = "adopted"
	// NodeProjectAdoptionAlreadyExists 同名 Node 项目已登记（幂等跳过）。
	NodeProjectAdoptionAlreadyExists = "already_exists"
	// NodeProjectAdoptionManual 无法自动识别/进程不存在，需人工确认。
	NodeProjectAdoptionManual = "manual"
)

// BtNodeProject 是 Node 项目接管登记载荷（B.2-7）。
type BtNodeProject struct {
	Name           string   `json:"name"`
	ProjectDir     string   `json:"projectDir"`
	NodeVersion    string   `json:"nodeVersion"`
	StartCommand   string   `json:"startCommand"`
	Port           int      `json:"port"`
	Domains        []string `json:"domains"`
	PM2ProcessName string   `json:"pm2ProcessName"`
}

// NodeProjectAdoptionResult 是 Node 项目接管登记结果。
type NodeProjectAdoptionResult struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// deriveNodeStartSpec 由宝塔项目启动方式/命令推导 app-mgmt Node 启动值对象。
// 支持：npm_script（缺省 start）与 node_file（入口文件）；其余形态需人工。
func deriveNodeStartSpec(dir, startCommand string) (string, StartSpec, bool, string) {
	raw := strings.TrimSpace(startCommand)
	lower := strings.ToLower(raw)
	switch {
	case raw == "" || raw == "unknown":
		return "", StartSpec{}, false, "宝塔项目缺少可识别的启动方式，需人工确认"
	case raw == storeapp.StartModeNpmScript || lower == "npm" || strings.HasPrefix(lower, "npm run ") || strings.HasPrefix(lower, "npm start"):
		script := "start"
		fields := strings.Fields(raw)
		if len(fields) >= 3 && fields[0] == "npm" && fields[1] == "run" {
			script = fields[2]
		} else if len(fields) == 2 && fields[0] == "npm" && fields[1] != "start" {
			script = fields[1]
		}
		return storeapp.StartModeNpmScript, StartSpec{Script: script}, true, ""
	case raw == storeapp.StartModeNodeFile || strings.HasPrefix(lower, "node "):
		file := ""
		fields := strings.Fields(raw)
		if len(fields) >= 2 && fields[0] == "node" {
			file = fields[1]
		}
		if file == "" {
			for _, cand := range []string{"server.js", "app.js", "index.js", "main.js"} {
				if st, err := os.Stat(filepath.Join(dir, cand)); err == nil && !st.IsDir() {
					file = cand
					break
				}
			}
		}
		file = filepath.ToSlash(filepath.Clean(strings.TrimSpace(file)))
		if file == "" || file == "." || strings.HasPrefix(file, "../") || isAbsAny(file) {
			return "", StartSpec{}, false, "无法识别 Node 入口文件，需人工确认启动方式"
		}
		return storeapp.StartModeNodeFile, StartSpec{File: file}, true, ""
	default:
		return "", StartSpec{}, false, "宝塔项目启动方式需人工确认后登记（仅自动接管 npm 脚本与 node 入口文件）"
	}
}

func findPM2ProcName(procs []pmxProc, p BtNodeProject) (string, bool) {
	cands := make([]string, 0, 3)
	if s := strings.TrimSpace(p.PM2ProcessName); s != "" {
		cands = append(cands, s)
	}
	if s := strings.TrimSpace(p.Name); s != "" {
		cands = append(cands, s, pm2NameFor(s))
	}
	for _, want := range cands {
		for _, proc := range procs {
			if proc.Name == want {
				return proc.Name, true
			}
		}
	}
	return "", false
}

// pmxProc 是本文件消费的最小 PM2 进程投影（避免引入 adapter/pmx 依赖到
// 服务层上方——实际由 PM2Gateway.List 返回的 pmx.Proc 字段同形转换）。
type pmxProc struct {
	Name string
}

// AdoptNodeProject 实现 B.2-7：登记既有宝塔 Node 项目为 app-mgmt Node 档案并
// 接管既有 PM2 进程（只登记不启动、不重装依赖）。
func (s *Service) AdoptNodeProject(ctx context.Context, p BtNodeProject) (NodeProjectAdoptionResult, error) {
	if cerr := ctx.Err(); cerr != nil {
		return NodeProjectAdoptionResult{}, cerr
	}
	name := strings.TrimSpace(p.Name)
	dir := strings.TrimSpace(p.ProjectDir)
	manual := func(reason string) (NodeProjectAdoptionResult, error) {
		return NodeProjectAdoptionResult{Status: NodeProjectAdoptionManual, Reason: reason}, nil
	}
	if name == "" {
		return manual("项目名称缺失，需人工确认")
	}
	if dir == "" {
		return manual("项目目录缺失，需人工确认")
	}
	if !isAbsAny(dir) {
		return manual("项目目录不是绝对路径，需人工确认")
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return manual("项目目录不存在或不可访问，需人工确认")
	}

	existing, err := s.store.App().GetByName(ctx, name)
	if err == nil {
		if appRuntime(existing) == storeapp.RuntimeNode {
			return NodeProjectAdoptionResult{Status: NodeProjectAdoptionAlreadyExists, Reason: "同名 Node 项目已登记，跳过重复接管"}, nil
		}
		return manual("同名应用已存在但不是 Node 项目，需人工确认")
	}
	if !errors.Is(err, storeapp.ErrAppNotFound) {
		return NodeProjectAdoptionResult{}, fmt.Errorf("查询应用档案失败: %w", err)
	}

	if s.pm2 == nil {
		return manual("PM2 通道未装配，无法确认既有进程，需人工处理")
	}
	procsRaw, lerr := s.pm2.List(ctx)
	if lerr != nil {
		return manual("PM2 进程列表不可用，无法确认既有进程，需人工处理")
	}
	procs := make([]pmxProc, 0, len(procsRaw))
	for _, pr := range procsRaw {
		procs = append(procs, pmxProc{Name: pr.Name})
	}
	procName, found := findPM2ProcName(procs, p)
	if !found {
		return manual("未在 PM2 进程列表中找到对应进程，需人工确认后登记")
	}

	startMode, spec, ok, why := deriveNodeStartSpec(dir, p.StartCommand)
	if !ok {
		return manual(why)
	}
	if p.Port <= 0 || p.Port > 65535 || p.Port < 1024 {
		return manual("项目监听端口缺失或不在可用范围（1024~65535），需人工确认")
	}
	specJSON, merr := json.Marshal(spec)
	if merr != nil {
		return NodeProjectAdoptionResult{}, fmt.Errorf("编码 Node 启动参数失败: %w", merr)
	}
	entry := spec.Script
	if startMode == storeapp.StartModeNodeFile {
		entry = spec.File
	}
	app := storeapp.App{
		Name:       name,
		Dir:        dir,
		Entry:      entry,
		Runtime:    storeapp.RuntimeNode,
		StartMode:  startMode,
		StartSpec:  string(specJSON),
		ListenPort: p.Port,
		UnitName:   procName,
		CreatedBy:  appNodeAdoptActor,
	}
	if _, cerr := s.store.App().Create(ctx, app); cerr != nil {
		return NodeProjectAdoptionResult{}, fmt.Errorf("登记 Node 项目档案失败: %w", cerr)
	}
	return NodeProjectAdoptionResult{Status: NodeProjectAdoptionAdopted}, nil
}

// ReleaseNodeProjectAdoption 实现 B.2-7：仅撤销本次迁移创建的项目档案（保守
// 不删项目目录、不停已确认的既有 PM2 进程；非迁移创建/不存在视为幂等成功）。
func (s *Service) ReleaseNodeProjectAdoption(ctx context.Context, name string) error {
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("撤销 Node 项目接管缺少项目名称")
	}
	existing, err := s.store.App().GetByName(ctx, name)
	if err != nil {
		if errors.Is(err, storeapp.ErrAppNotFound) {
			return nil
		}
		return fmt.Errorf("查询应用档案失败: %w", err)
	}
	if appRuntime(existing) != storeapp.RuntimeNode || existing.CreatedBy != appNodeAdoptActor {
		return nil // 既有纳管/非本次迁移创建：保守不动
	}
	if derr := s.store.App().Delete(ctx, existing.ID); derr != nil {
		return fmt.Errorf("撤销 Node 项目登记失败: %w", derr)
	}
	return nil
}

// 编译期断言：Service 实现迁移侧消费契约（B.2-7）。
var _ interface {
	AdoptNodeProject(ctx context.Context, p BtNodeProject) (NodeProjectAdoptionResult, error)
	ReleaseNodeProjectAdoption(ctx context.Context, name string) error
} = (*Service)(nil)
