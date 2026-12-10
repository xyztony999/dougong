package envpack

import (
	"regexp"
	"strconv"
	"strings"
)

// semver 形态：major.minor.patch[-预发布][+构建元数据]（SemVer 2.0；数值段不允许
// 前导零）。
var semverRe = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)

type semver struct {
	major, minor, patch int
	pre                 []string // 预发布标识段；nil=无预发布
}

// parseSemver 解析严格 semver 串；不是 semver 形态 → ok=false。
func parseSemver(v string) (semver, bool) {
	m := semverRe.FindStringSubmatch(v)
	if m == nil {
		return semver{}, false
	}
	num := func(i int) int {
		n, _ := strconv.Atoi(m[i])
		return n
	}
	sv := semver{major: num(1), minor: num(2), patch: num(3)}
	if m[4] != "" {
		sv.pre = strings.Split(m[4], ".")
	}
	return sv, true
}

// cmp 三路比较：-1（s 较旧）/ 0（相同）/ 1（s 较新）。
func (s semver) cmp(o semver) int {
	for _, p := range [][2]int{{s.major, o.major}, {s.minor, o.minor}, {s.patch, o.patch}} {
		if p[0] != p[1] {
			if p[0] < p[1] {
				return -1
			}
			return 1
		}
	}
	switch {
	case s.pre == nil && o.pre == nil:
		return 0
	case s.pre == nil:
		return 1 // 无预发布 > 有预发布
	case o.pre == nil:
		return -1
	}
	for i := 0; i < len(s.pre) && i < len(o.pre); i++ {
		if c := comparePreID(s.pre[i], o.pre[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(s.pre) < len(o.pre):
		return -1
	case len(s.pre) > len(o.pre):
		return 1
	}
	return 0
}

// comparePreID 预发布标识段比较：数值段按数值、数值段 < 字母数字段、其余按
// ASCII 序。
func comparePreID(a, b string) int {
	an, aErr := strconv.Atoi(a)
	bn, bErr := strconv.Atoi(b)
	switch {
	case aErr == nil && bErr == nil:
		switch {
		case an < bn:
			return -1
		case an > bn:
			return 1
		}
		return 0
	case aErr == nil:
		return -1
	case bErr == nil:
		return 1
	}
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// CompareSemver 按 SemVer 2.0 比较两个版本串：-1（a 较旧）/ 0（相同）/ 1（a 较新）。
// 预发布参与比较（同版本号下预发布更旧）、构建元数据忽略；任一操作数不是
// 合法 semver 形态 → ok=false（调用方 relation=null 不虚构，D-31）。
func CompareSemver(a, b string) (int, bool) {
	pa, ok := parseSemver(a)
	if !ok {
		return 0, false
	}
	pb, ok := parseSemver(b)
	if !ok {
		return 0, false
	}
	return pa.cmp(pb), true
}
