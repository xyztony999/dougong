package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// enrich 子命令：查 GitHub Advisory Database，给代码可达的漏洞补严重度。

// lookupFailure 是一次没查成分级的结果。
type lookupFailure struct {
	alias  string
	reason string
}

// advisory 是 GitHub Advisory Database 的一条 advisory（只取用得到的字段）。
type advisory struct {
	GHSAID   string `json:"ghsa_id"`
	Severity string `json:"severity"`
	CVSS     *struct {
		Score float64 `json:"score"`
	} `json:"cvss"`
}

// advisoryClient 查 GitHub Advisory Database。do 是实际发请求的函数，测试里替换。
type advisoryClient struct {
	base  string
	token string
	do    func(path string) (status int, body []byte, err error)
}

// defaultAPI 返回 GitHub API 地址：显式参数 > GITHUB_API_URL 环境变量 > github.com。
func defaultAPI(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	if v := os.Getenv("GITHUB_API_URL"); v != "" {
		return v
	}
	return "https://api.github.com"
}

// newAdvisoryClient 构造走真实 HTTP 的客户端；token 为空时匿名访问（受限流约束）。
func newAdvisoryClient(base, token string) *advisoryClient {
	c := &advisoryClient{base: strings.TrimRight(base, "/"), token: token}
	httpClient := &http.Client{Timeout: 20 * time.Second}
	c.do = func(path string) (int, []byte, error) {
		req, err := http.NewRequest(http.MethodGet, c.base+path, nil)
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			return 0, nil, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return resp.StatusCode, body, err
	}
	return c
}

// byGHSA 按 GHSA 编号取 advisory。
func (c *advisoryClient) byGHSA(id string) (advisory, error) {
	status, body, err := c.do("/advisories/" + id)
	if err != nil {
		return advisory{}, err
	}
	if status != http.StatusOK {
		return advisory{}, fmt.Errorf("HTTP %d", status)
	}
	var a advisory
	if err := json.Unmarshal(body, &a); err != nil {
		return advisory{}, fmt.Errorf("响应不是 advisory JSON：%w", err)
	}
	return a, nil
}

// byCVE 按 CVE 编号找对应的 advisory（GitHub 会给多数 CVE 建一条 advisory）。
func (c *advisoryClient) byCVE(id string) (advisory, error) {
	status, body, err := c.do("/advisories?cve_id=" + id)
	if err != nil {
		return advisory{}, err
	}
	if status != http.StatusOK {
		return advisory{}, fmt.Errorf("HTTP %d", status)
	}
	var list []advisory
	if err := json.Unmarshal(body, &list); err != nil {
		return advisory{}, fmt.Errorf("响应不是 advisory 列表：%w", err)
	}
	if len(list) == 0 {
		return advisory{}, fmt.Errorf("GitHub Advisory Database 里还没有这个 CVE")
	}
	return list[0], nil
}

// enrich 给每个代码可达的漏洞查严重度。别名按 GHSA、CVE 的次序试，查到第一个为止
// （GHSA 直查最准，也最省 API 配额）；全都没查到时，把试过的别名连同原因一起返回，
// 由调用方提示——这些漏洞在 check 时按未分级处理。
func enrich(res *scanResult, c *advisoryClient) ([]advisoryRow, []lookupFailure) {
	var rows []advisoryRow
	var failed []lookupFailure
	seen := map[string]bool{}
	for _, u := range res.ordered() {
		if u.level != levelSymbol {
			continue // 只给代码可达的查；未调用的不参与阻断
		}
		aliases := append(append([]string{}, filterPrefix(u.aliases, "GHSA-")...), filterPrefix(u.aliases, "CVE-")...)
		for _, alias := range aliases {
			if seen[alias] {
				continue
			}
			seen[alias] = true
			a, err := c.lookup(alias)
			if err != nil {
				failed = append(failed, lookupFailure{alias: alias, reason: err.Error()})
				continue
			}
			score := 0.0
			if a.CVSS != nil {
				score = a.CVSS.Score
			}
			rows = append(rows, advisoryRow{alias: alias, severity: a.Severity, score: score, ghsa: a.GHSAID})
			break
		}
	}
	return rows, failed
}

// lookup 按别名形态分派查询。
func (c *advisoryClient) lookup(alias string) (advisory, error) {
	if strings.HasPrefix(alias, "GHSA-") {
		return c.byGHSA(alias)
	}
	return c.byCVE(alias)
}

// filterPrefix 取出带指定前缀的别名。
func filterPrefix(aliases []string, prefix string) []string {
	var out []string
	for _, a := range aliases {
		if strings.HasPrefix(a, prefix) {
			out = append(out, a)
		}
	}
	return out
}

// writeAdvisories 把 enrich 结果写成 TSV。
func writeAdvisories(w io.Writer, rows []advisoryRow) {
	sort.Slice(rows, func(i, j int) bool { return rows[i].alias < rows[j].alias })
	fmt.Fprintln(w, "# vulnpolicy enrich 输出：别名\t严重度\tCVSS 分\tGitHub advisory 编号")
	for _, r := range rows {
		fmt.Fprintf(w, "%s\t%s\t%g\t%s\n", r.alias, r.severity, r.score, r.ghsa)
	}
}

// runEnrich 实现 enrich 子命令。查询失败不致命：查到多少写多少，check 时缺的按未分级处理。
func runEnrich(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("enrich", flag.ContinueOnError)
	fs.SetOutput(stderr)
	in := fs.String("in", "", "govulncheck -json 的输出文件（缺省读 stdin）")
	out := fs.String("out", "", "输出 TSV（缺省写到 stdout）")
	api := fs.String("api", "", "GitHub API 地址（缺省取 GITHUB_API_URL 环境变量，再缺省 https://api.github.com）")
	if err := fs.Parse(argv); err != nil {
		return exitInputError
	}

	r, closeIn, err := openInput(*in)
	if err != nil {
		fmt.Fprintf(stderr, "vulnpolicy: %v\n", err)
		return exitInputError
	}
	defer closeIn()
	res, err := parseStream(r)
	if err != nil {
		fmt.Fprintf(stderr, "vulnpolicy: %v\n", err)
		return exitInputError
	}

	rows, failed := enrich(res, newAdvisoryClient(defaultAPI(*api), os.Getenv("GITHUB_TOKEN")))
	for _, f := range failed {
		fmt.Fprintf(stderr, "vulnpolicy: 查不到 %s 的严重度（%s），check 时按未分级处理\n", f.alias, f.reason)
	}

	if *out == "" {
		writeAdvisories(stdout, rows)
		return exitOK
	}
	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintf(stderr, "vulnpolicy: %v\n", err)
		return exitInputError
	}
	defer f.Close()
	writeAdvisories(f, rows)
	fmt.Fprintf(stderr, "vulnpolicy: 已写出 %d 条分级（%d 个别名没查到）\n", len(rows), len(failed))
	return exitOK
}
