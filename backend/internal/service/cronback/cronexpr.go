package cronback

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/i18n"
)

// cronexpr.go 是 CronExpr 领域服务（§4.1.1/D-03）：标准五段（分 时 日 月 周）
// 解析，支持 `*` `,` `-` `/步进`；@yearly/@monthly/@weekly/@daily/@hourly 宏
// 仅输入侧接受、写入时归一化为等价五段；预览/调度推算共用 Next 扫描。
//
// 语义对齐 vixie cron：dom 与 dow 同时受限（均非 *）时按 OR 联合匹配；
// 周域 0 与 7 均为周日。

// 宏归一化表（D-03：crontab 存五段，与系统语义一致）。
var cronMacros = map[string]string{
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
}

// fieldDomain 是各段取值域（dow 0..6，7 归一为 0）。
type fieldDomain struct {
	lo, hi int
}

var exprDomains = []fieldDomain{
	{0, 59}, // minute
	{0, 23}, // hour
	{1, 31}, // day of month
	{1, 12}, // month
	{0, 7},  // day of week（7→0 周日）
}

var fieldNames = []string{"分钟", "小时", "日", "月", "周"}

var fieldNamesEn = []string{"minute", "hour", "day", "month", "weekday"}

// cronFieldError 携带中英双语的表达式解析错误（Error 返回中文默认）。
type cronFieldError struct {
	zh, en string
}

func (e *cronFieldError) Error() string { return e.zh }

func (e *cronFieldError) text(lang string) string {
	if i18n.Normalize(lang) == i18n.LangEnUS {
		return e.en
	}
	return e.zh
}

func cronText(lang, zh, en string) string {
	if i18n.Normalize(lang) == i18n.LangEnUS {
		return en
	}
	return zh
}

// CronExpr 是解析后的五段表达式。
type CronExpr struct {
	minutes map[int]bool
	hours   map[int]bool
	doms    map[int]bool
	months  map[int]bool
	dows    map[int]bool

	domStar bool // dom 是否为 *（vixie OR 语义判定）
	dowStar bool
}

// NormalizeCronExpr 宏归一化（非宏原样返回；@reboot 等非周期宏不支持——
// 面板调度域外，校验层拒绝）。
func NormalizeCronExpr(expr string) string {
	trimmed := strings.TrimSpace(expr)
	if five, ok := cronMacros[strings.ToLower(trimmed)]; ok {
		return five
	}
	return trimmed
}

// ParseCronExpr 解析五段表达式；失败返回段位级错误清单（CB_002 data.errors[]，
// 中文默认——对外响应请经 parseCronExprLang 按请求语言选字）。
func ParseCronExpr(expr string) (*CronExpr, []string) {
	return parseCronExprLang(expr, i18n.LangZhCN)
}

// parseCronExprLang 解析五段表达式并按语言生成段位级错误清单。
func parseCronExprLang(expr, lang string) (*CronExpr, []string) {
	fields := strings.Fields(NormalizeCronExpr(expr))
	var errs []string
	if len(fields) != 5 {
		return nil, []string{cronText(lang,
			fmt.Sprintf("表达式须为五段（分 时 日 月 周），当前 %d 段", len(fields)),
			fmt.Sprintf("Expression must have 5 fields (minute hour day month weekday), got %d", len(fields)))}
	}
	sets := make([]map[int]bool, 5)
	star := make([]bool, 5)
	for i, f := range fields {
		// 仅周段把 7 折成 0。分/时/日/月的 7 是合法取值，不能跟周日混用。
		s, isStar, err := parseField(f, exprDomains[i], i == 4)
		if err != nil {
			if ce, ok := err.(*cronFieldError); ok {
				if i18n.Normalize(lang) == i18n.LangEnUS {
					errs = append(errs, fmt.Sprintf("%s field %q: %s", fieldNamesEn[i], f, ce.text(lang)))
				} else {
					errs = append(errs, fmt.Sprintf("%s段 %q: %v", fieldNames[i], f, err))
				}
			} else {
				errs = append(errs, fmt.Sprintf("%s段 %q: %v", fieldNames[i], f, err))
			}
			continue
		}
		sets[i] = s
		star[i] = isStar
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return &CronExpr{
		minutes: sets[0], hours: sets[1], doms: sets[2], months: sets[3], dows: sets[4],
		domStar: star[2], dowStar: star[4],
	}, nil
}

// parseField 解析单段：`*` `,` `-` `/步进` 组合；返回值集合与是否纯 *。
// foldDow 仅周段为 true：7 归一为周日，其它段保留 7。
func parseField(f string, d fieldDomain, foldDow bool) (map[int]bool, bool, error) {
	set := make(map[int]bool)
	step := 1
	rangePart := f
	if i := strings.IndexByte(f, '/'); i >= 0 {
		rangePart = f[:i]
		var err error
		step, err = strconv.Atoi(f[i+1:])
		if err != nil || step < 1 {
			return nil, false, &cronFieldError{"步进非法（/后须为正整数）", "invalid step (a positive integer is required after /)"}
		}
	}
	put := func(v int) {
		if foldDow {
			v = normDow(v)
		}
		set[v] = true
	}
	isStar := rangePart == "*"
	if isStar {
		for v := d.lo; v <= d.hi; v += step {
			put(v)
		}
		return set, true, nil
	}
	for _, part := range strings.Split(rangePart, ",") {
		lo, hi := 0, 0
		if j := strings.IndexByte(part, '-'); j >= 0 {
			var lerr, rerr error
			lo, lerr = strconv.Atoi(part[:j])
			hi, rerr = strconv.Atoi(part[j+1:])
			if lerr != nil || rerr != nil {
				return nil, false, &cronFieldError{"区间非法", "invalid range"}
			}
			if lo > hi {
				return nil, false, &cronFieldError{"区间起点大于终点", "range start is greater than end"}
			}
		} else {
			var perr error
			lo, perr = strconv.Atoi(part)
			if perr != nil {
				return nil, false, &cronFieldError{"非数字", "not a number"}
			}
			hi = lo
		}
		if lo < d.lo || hi > d.hi {
			return nil, false, &cronFieldError{
				fmt.Sprintf("取值越界（%d..%d）", d.lo, d.hi),
				fmt.Sprintf("value out of range (%d..%d)", d.lo, d.hi)}
		}
		for v := lo; v <= hi; v += step {
			put(v)
		}
	}
	if len(set) == 0 {
		return nil, false, &cronFieldError{"空集合", "empty set"}
	}
	return set, false, nil
}

// normDow 周域 7 归一为 0（周日，vixie 语义）。
func normDow(v int) int {
	if v == 7 {
		return 0
	}
	return v
}

// matches 判定时刻是否命中（dom/dow vixie OR 语义：两者均受限时任一命中即可）。
func (e *CronExpr) matches(t time.Time) bool {
	if !e.minutes[t.Minute()] || !e.hours[t.Hour()] || !e.months[int(t.Month())] {
		return false
	}
	domHit := e.doms[t.Day()]
	dowHit := e.dows[int(t.Weekday())]
	switch {
	case e.domStar && e.dowStar:
		return true
	case e.domStar:
		return dowHit
	case e.dowStar:
		return domHit
	default:
		return domHit || dowHit
	}
}

// nextScanLimit 扫描上限（4 年 ≈ 2.1M 分钟——覆盖月/日组合的最长空转周期；
// crontab 语义下无解表达式（如 2 月 30 日）如实返回无命中）。
const nextScanLimit = 4 * 366 * 24 * 60

// Next 返回 after 之后（不含）的下一个触发时刻（本地时区=cron 语义）；
// 无命中（超限，如 2 月 30 日）返回零值。
func (e *CronExpr) Next(after time.Time) time.Time {
	t := after.Truncate(time.Minute).Add(time.Minute)
	for i := 0; i < nextScanLimit; i++ {
		if e.matches(t) {
			return t
		}
		t = t.Add(time.Minute)
	}
	return time.Time{}
}

// NextFireStr 便捷形态：解析并返回下一触发时刻的 RFC3339 串（无命中空串）。
func NextFireStr(expr string, after time.Time) string {
	e, errs := ParseCronExpr(expr)
	if len(errs) > 0 {
		return ""
	}
	next := e.Next(after)
	if next.IsZero() {
		return ""
	}
	return next.UTC().Format(time.RFC3339)
}

// PreviewFireStrs 预览未来 n 次触发（ISO-8601 UTC，D-03）。
func PreviewFireStrs(expr string, from time.Time, n int) []string {
	e, errs := ParseCronExpr(expr)
	if len(errs) > 0 {
		return nil
	}
	out := make([]string, 0, n)
	t := from
	for len(out) < n {
		next := e.Next(t)
		if next.IsZero() {
			break
		}
		out = append(out, next.UTC().Format(time.RFC3339))
		t = next
	}
	return out
}

// 周名按下标 0=周日 … 6=周六（D-19；7 已由 normDow 归入 0，列出不重复）。
var dowNames = [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}

// DescribeCronExpr 把合法五段（含标准宏，经 ParseCronExpr 归一）说成一句中文（D-19）。
// 解析失败（含六段及以上）返回空串。全集段视同 *，不另写解析。
func DescribeCronExpr(expr string) string {
	e, errs := ParseCronExpr(expr)
	if e == nil || len(errs) > 0 {
		return ""
	}
	mins := sortedInts(e.minutes)
	hours := sortedInts(e.hours)
	doms := sortedInts(e.doms)
	months := sortedInts(e.months)
	dows := sortedInts(e.dows)

	minFull := len(mins) == 60
	hourFull := len(hours) == 24
	domFull := len(doms) == 31
	monthFull := len(months) == 12
	dowFull := len(dows) == 7

	if minFull && hourFull && domFull && monthFull && dowFull {
		return "每分钟"
	}
	// 「每 n 分钟」「每小时的第 m 分」都要求其余段不限制。
	if hourFull && domFull && monthFull && dowFull {
		if n, ok := everyNFromZero(mins, 59); ok {
			return fmt.Sprintf("每 %d 分钟", n)
		}
		if len(mins) == 1 {
			return fmt.Sprintf("每小时的第 %d 分", mins[0])
		}
	}
	// 单个分钟 + 若干整点：每天 / 每周 / 每月，月受限时句首加月份。
	if len(mins) == 1 && !hourFull {
		return describeClock(mins[0], hours, doms, months, dows, domFull, monthFull, dowFull)
	}
	return describeFields(mins, hours, doms, months, dows, minFull, hourFull, domFull, monthFull, dowFull)
}

// everyNFromZero 判断值集是否为从 0 起步、公差 n>1、且延伸越过上界的等差序列
// （与 */n 同集；末项不必等于上界，如 */15 → 0,15,30,45）。
func everyNFromZero(vals []int, hi int) (int, bool) {
	if len(vals) < 2 || vals[0] != 0 {
		return 0, false
	}
	n := vals[1] - vals[0]
	if n <= 1 {
		return 0, false
	}
	for i := 1; i < len(vals); i++ {
		if vals[i]-vals[i-1] != n {
			return 0, false
		}
	}
	if vals[len(vals)-1]+n <= hi {
		return 0, false
	}
	return n, true
}

// describeClock 单个分钟 + 受限小时的人话。日与周同时受限用 OR 句式。
// 月 + 仅日受限时写成「1 月 1 日」，避免「1 月每月 1 日」。
func describeClock(minute int, hours, doms, months, dows []int, domFull, monthFull, dowFull bool) string {
	timePart := joinInts(hours) + " 点 " + strconv.Itoa(minute) + " 分"
	var body string
	switch {
	case domFull && dowFull:
		body = "每天 " + timePart
	case domFull && !dowFull:
		body = "每" + joinWeeks(dows) + " " + timePart
	case !domFull && dowFull:
		body = "每月 " + joinInts(doms) + " 日 " + timePart
	default:
		body = "每月 " + joinInts(doms) + " 日，或" + joinWeeks(dows) + "（命中任一天即执行） " + timePart
	}
	if monthFull {
		return body
	}
	monthPart := joinInts(months) + " 月"
	if !domFull && dowFull {
		return monthPart + " " + joinInts(doms) + " 日 " + timePart
	}
	return monthPart + body
}

// describeFields 回退句式：省略不限制的段，段间用「；」，值用「、」。周用周名。
func describeFields(mins, hours, doms, months, dows []int, minFull, hourFull, domFull, monthFull, dowFull bool) string {
	var parts []string
	if !minFull {
		parts = append(parts, "分钟 "+joinInts(mins))
	}
	if !hourFull {
		parts = append(parts, "小时 "+joinInts(hours))
	}
	if !domFull {
		parts = append(parts, "日 "+joinInts(doms))
	}
	if !monthFull {
		parts = append(parts, "月 "+joinInts(months))
	}
	if !dowFull {
		parts = append(parts, "周 "+joinWeeks(dows))
	}
	return strings.Join(parts, "；")
}

func sortedInts(set map[int]bool) []int {
	out := make([]int, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

func joinInts(vals []int) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, "、")
}

func joinWeeks(vals []int) string {
	parts := make([]string, 0, len(vals))
	var seen [7]bool
	for _, v := range vals {
		v = normDow(v)
		if v < 0 || v > 6 || seen[v] {
			continue
		}
		seen[v] = true
		parts = append(parts, dowNames[v])
	}
	return strings.Join(parts, "、")
}
