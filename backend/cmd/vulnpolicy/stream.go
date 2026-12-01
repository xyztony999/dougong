package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ---- govulncheck -json 输出流 ----

// record 是输出流里的一条记录：同一时刻只有一个字段有值。流里还有 SBOM 与
// progress 记录，本工具用不到，解码时自然忽略。
type record struct {
	Config  *config  `json:"config,omitempty"`
	OSV     *osv     `json:"osv,omitempty"`
	Finding *finding `json:"finding,omitempty"`
}

type config struct {
	ScannerVersion string `json:"scanner_version"`
	DBLastModified string `json:"db_last_modified"`
	GoVersion      string `json:"go_version"`
}

type osv struct {
	ID      string   `json:"id"`
	Aliases []string `json:"aliases"`
	Summary string   `json:"summary"`
}

type finding struct {
	OSV          string  `json:"osv"`
	FixedVersion string  `json:"fixed_version"`
	Trace        []frame `json:"trace"`
}

type frame struct {
	Module   string    `json:"module"`
	Version  string    `json:"version"`
	Package  string    `json:"package"`
	Function string    `json:"function"`
	Receiver string    `json:"receiver"`
	Position *position `json:"position"`
}

type position struct {
	Filename string `json:"filename"`
	Line     int    `json:"line"`
}

// ---- 归并后的漏洞 ----

// level 是一条发现与「代码是否真的调用了漏洞函数」的贴近程度。
type level int

const (
	levelModule  level = iota + 1 // 只是依赖的模块有漏洞（required）
	levelPackage                  // 导入了漏洞所在的包，但没调用到漏洞函数（imported）
	levelSymbol                   // 代码可达：调用链走到了漏洞函数（called）
)

// name 是 level 在输出里的列值（ASCII，保证各列对齐）。
func (l level) name() string {
	switch l {
	case levelSymbol:
		return "called"
	case levelPackage:
		return "imported"
	default:
		return "required"
	}
}

// severity 是严重度。数值即重要程度，由低到高；零值就是「未分级」——没有查到分级的
// 漏洞不能落进任何一个已知级别，更不能因此被放行。
type severity int

const (
	sevUnknown severity = iota // 查不到分级（零值）
	sevLow
	sevMedium
	sevHigh
	sevCritical
)

func (s severity) String() string {
	switch s {
	case sevCritical:
		return "CRITICAL"
	case sevHigh:
		return "HIGH"
	case sevMedium:
		return "MEDIUM"
	case sevLow:
		return "LOW"
	}
	return "UNKNOWN"
}

// vuln 是同一漏洞在流里全部记录归并后的结果。
type vuln struct {
	id      string
	aliases []string
	summary string
	level   level
	module  string
	version string
	fixed   string
	traces  int      // 代码可达的调用链条数
	samples []string // 最多三条调用链的入口位置
	sev     severity
	sevNote string // 分级来源，例如「GHSA-…（GitHub Advisory Database）」
}

// scanResult 是一条 govulncheck 输出流解析后的全部内容。
type scanResult struct {
	cfg   *config
	osvs  map[string]osv // 漏洞编号 → 漏洞库条目（只作元数据）
	vulns map[string]*vuln
}

// parseStream 解析 govulncheck -json 的输出流。
//
// 流里的 osv 记录覆盖构建图里各模块版本命中的全部漏洞库条目（远多于代码真正涉及的），
// finding 记录才是本次扫描的结论。所以只按 finding 建条目，osv 记录仅用来补别名与摘要。
func parseStream(r io.Reader) (*scanResult, error) {
	res := &scanResult{osvs: map[string]osv{}, vulns: map[string]*vuln{}}
	dec := json.NewDecoder(r)
	seen := 0
	for dec.More() {
		var rec record
		if err := dec.Decode(&rec); err != nil {
			return nil, fmt.Errorf("解析 govulncheck 输出失败（已读 %d 条记录）：%w", seen, err)
		}
		seen++
		switch {
		case rec.Config != nil:
			res.cfg = rec.Config
		case rec.OSV != nil:
			res.osvs[rec.OSV.ID] = *rec.OSV
		case rec.Finding != nil:
			res.addFinding(rec.Finding)
		}
	}
	if res.cfg == nil {
		return nil, errors.New("输入不是 govulncheck -json 的输出（没有 config 记录），govulncheck 可能没有跑完")
	}
	for id, v := range res.vulns {
		if meta, ok := res.osvs[id]; ok {
			v.aliases, v.summary = meta.Aliases, meta.Summary
		}
	}
	return res, nil
}

func (s *scanResult) vuln(id string) *vuln {
	v := s.vulns[id]
	if v == nil {
		v = &vuln{id: id}
		s.vulns[id] = v
	}
	return v
}

// addFinding 并入一条发现，取最高发现级别。
// trace 的第 0 帧是漏洞函数，最后一帧是走进调用链的本仓代码入口。
func (s *scanResult) addFinding(f *finding) {
	if len(f.Trace) == 0 {
		return
	}
	top, entry := f.Trace[0], f.Trace[len(f.Trace)-1]
	v := s.vuln(f.OSV)
	v.module, v.version = top.Module, top.Version
	if f.FixedVersion != "" {
		v.fixed = f.FixedVersion
	}
	lv := levelModule
	switch {
	case top.Function != "":
		lv = levelSymbol
	case top.Package != "":
		lv = levelPackage
	}
	if lv > v.level {
		v.level = lv
	}
	if lv == levelSymbol {
		v.traces++
		if sample := symbolName(entry); sample != "" && !hasSample(v.samples, sample) && len(v.samples) < 3 {
			v.samples = append(v.samples, sample)
		}
	}
}

func hasSample(samples []string, s string) bool {
	for _, existing := range samples {
		if existing == s {
			return true
		}
	}
	return false
}

// symbolName 给出调用链入口的可读位置：文件:行 接收者.函数。
func symbolName(f frame) string {
	name := f.Function
	if f.Receiver != "" {
		name = f.Receiver + "." + name
	}
	if f.Position != nil && f.Position.Filename != "" {
		return fmt.Sprintf("%s:%d %s", f.Position.Filename, f.Position.Line, name)
	}
	return name
}

// ordered 返回全部漏洞，按编号升序。
func (s *scanResult) ordered() []*vuln {
	out := make([]*vuln, 0, len(s.vulns))
	for _, v := range s.vulns {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}

// ---- 严重度 ----

// advisoryRow 是 enrich 输出 TSV 里的一行：别名、严重度、CVSS 分、GitHub advisory 编号。
type advisoryRow struct {
	alias    string
	severity string
	score    float64
	ghsa     string
}

// readAdvisories 读 enrich 输出的 TSV，按别名索引。
func readAdvisories(path string) (map[string]advisoryRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows := map[string]advisoryRow{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			return nil, fmt.Errorf("%s 里有一行不是制表符分隔的「别名 严重度 …」：%s", path, line)
		}
		score, _ := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
		ghsa := ""
		if len(parts) > 3 {
			ghsa = strings.TrimSpace(parts[3])
		}
		rows[parts[0]] = advisoryRow{
			alias: parts[0], severity: strings.TrimSpace(parts[1]), score: score, ghsa: ghsa,
		}
	}
	return rows, sc.Err()
}

// applyAdvisories 按别名给每个漏洞贴上严重度；多个别名都有记录时取流里列在前面的。
func (s *scanResult) applyAdvisories(rows map[string]advisoryRow) {
	for _, v := range s.ordered() {
		for _, alias := range v.aliases {
			row, ok := rows[alias]
			if !ok {
				continue
			}
			v.sev = labelToSeverity(row.severity, row.score)
			v.sevNote = row.ghsa
			if v.sevNote == "" {
				v.sevNote = row.alias
			}
			v.sevNote += "（GitHub Advisory Database）"
			break
		}
	}
}

// labelToSeverity 把 GitHub advisory 的严重度标签换成本工具的级别；标签缺失时看 CVSS 分。
func labelToSeverity(label string, score float64) severity {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "critical":
		return sevCritical
	case "high":
		return sevHigh
	case "moderate", "medium":
		return sevMedium
	case "low":
		return sevLow
	case "":
		switch {
		case score >= 9:
			return sevCritical
		case score >= 7:
			return sevHigh
		case score >= 4:
			return sevMedium
		case score > 0:
			return sevLow
		}
	}
	return sevUnknown
}

// ---- 判定与输出 ----

// verdict 是套完口径的结论。
type verdict struct {
	scanner string
	goVer   string
	dbTime  string
	rows    []*vuln // 已排序：阻断项在前
	// 代码可达漏洞按严重度的个数。
	critical, high, unknown, medium, low int
	unknownBlocks                        bool // 未分级是否按高危阻断
	imported, required                   int  // 代码未调用的个数
}

// judge 套口径：代码可达且严重 / 高危阻断；未分级按参数；其余只报告。
func (s *scanResult) judge(unknownBlocks bool) *verdict {
	vd := &verdict{unknownBlocks: unknownBlocks}
	if s.cfg != nil {
		vd.scanner, vd.goVer, vd.dbTime = s.cfg.ScannerVersion, s.cfg.GoVersion, s.cfg.DBLastModified
	}
	for _, u := range s.ordered() {
		switch u.level {
		case levelSymbol:
			switch u.sev {
			case sevCritical:
				vd.critical++
			case sevHigh:
				vd.high++
			case sevUnknown:
				vd.unknown++
			case sevMedium:
				vd.medium++
			default:
				vd.low++
			}
		case levelPackage:
			vd.imported++
		default:
			vd.required++
		}
		vd.rows = append(vd.rows, u)
	}
	// 排序：阻断项在前；其后代码可达的在前、更严重的在前；同级的按编号。
	sort.SliceStable(vd.rows, func(i, j int) bool {
		a, b := vd.rows[i], vd.rows[j]
		switch {
		case blocks(a, unknownBlocks) != blocks(b, unknownBlocks):
			return blocks(a, unknownBlocks)
		case a.level != b.level:
			return a.level > b.level
		case a.sev != b.sev:
			return a.sev > b.sev
		}
		return false
	})
	return vd
}

// grade 是输出里「严重度 / 贴近程度」那一列：代码可达的显示严重度，其余显示贴近程度。
func (u *vuln) grade() string {
	if u.level == levelSymbol {
		return u.sev.String()
	}
	return u.level.name()
}

// summaryText 是漏洞摘要；流里没有 osv 记录时如实说明，不留空白行。
func (u *vuln) summaryText() string {
	if u.summary == "" {
		return "（流里没有这条漏洞的摘要记录）"
	}
	return u.summary
}

// blocks 报告一个漏洞是否在阻断之列。
func blocks(u *vuln, unknownBlocks bool) bool {
	if u.level != levelSymbol {
		return false
	}
	return u.sev == sevCritical || u.sev == sevHigh || (u.sev == sevUnknown && unknownBlocks)
}

// blocking 统计阻断项个数。
func (vd *verdict) blocking() int {
	n := 0
	for _, u := range vd.rows {
		if blocks(u, vd.unknownBlocks) {
			n++
		}
	}
	return n
}

// write 输出结论：逐个漏洞一行（阻断项附调用链入口），最后是汇总。
func (vd *verdict) write(w io.Writer, github bool) {
	for _, u := range vd.rows {
		mark := "report"
		if blocks(u, vd.unknownBlocks) {
			mark = "BLOCK"
		}
		fmt.Fprintf(w, "%-7s %-9s %-14s %s\n", mark, u.grade(), u.id, moduleRange(u))
		if u.sevNote != "" {
			fmt.Fprintf(w, "         分级来源 %s\n", u.sevNote)
		}
		for _, sample := range u.samples {
			fmt.Fprintf(w, "         调用链入口 %s\n", sample)
		}
		fmt.Fprintf(w, "         %s\n", u.summaryText())
		if github {
			vd.annotate(w, u, mark)
		}
	}
	fmt.Fprintf(w, "vulnpolicy: govulncheck %s，Go %s，漏洞库更新于 %s\n", emptyDash(vd.scanner), emptyDash(vd.goVer), emptyDash(vd.dbTime))
	fmt.Fprintf(w, "vulnpolicy: 代码可达 %d 个——严重 %d、高危 %d、未分级 %d、中危 %d、低危 %d；另 %d 个代码未调用（已导入 %d、仅依赖 %d），只报告\n",
		vd.critical+vd.high+vd.unknown+vd.medium+vd.low, vd.critical, vd.high, vd.unknown, vd.medium, vd.low,
		vd.imported+vd.required, vd.imported, vd.required)
	if n := vd.blocking(); n > 0 {
		fmt.Fprintf(w, "vulnpolicy: 结论：阻断（%d 个）\n", n)
		return
	}
	fmt.Fprintln(w, "vulnpolicy: 结论：通过（没有需要阻断的漏洞）")
}

// annotate 输出一条 GitHub Actions 注记（编号放在标题里，正文不重复）。
func (vd *verdict) annotate(w io.Writer, u *vuln, mark string) {
	kind := "notice"
	switch {
	case mark == "BLOCK":
		kind = "error"
	case u.level == levelSymbol:
		kind = "warning"
	}
	text := strings.TrimSpace(fmt.Sprintf("%s %s %s", u.grade(), moduleRange(u), u.summaryText()))
	fmt.Fprintf(w, "::%s title=vulnpolicy %s::%s\n", kind, u.id, sanitize(text))
}

// moduleRange 给出「模块@当前版本 → 修复版本」；没有修复版本时如实写明。
func moduleRange(u *vuln) string {
	at := u.module
	if u.version != "" {
		at += "@" + u.version
	}
	if u.fixed != "" {
		return at + " → " + u.fixed
	}
	if u.level == levelSymbol {
		return at + "（暂无修复版本）"
	}
	return at
}

// sanitize 去掉会破坏 Actions 注记语法的字符。
func sanitize(s string) string {
	s = strings.ReplaceAll(s, "::", ":")
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
}

func emptyDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
