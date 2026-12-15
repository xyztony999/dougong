package cronback

import (
	"strings"
	"testing"
	"time"
)

// 测试固定时区：cron 语义为本地时区，向量统一用 UTC 避免环境差异。
func at(t *testing.T, s string) time.Time {
	t.Helper()
	tv, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("parse %s: %v", s, err)
	}
	return tv.UTC()
}

func TestParseCronExprValid(t *testing.T) {
	valid := []string{
		"* * * * *",
		"0 0 * * *",
		"30 2 * * 1",
		"0 12 1 * *",
		"*/15 * * * *",
		"0 0 1 1 *",
		"5,35 8-18/2 * * 1-5",
		"0 0 * * 7",  // 7=周日（vixie 归一）
		"0 0 29 2 *", // 形态合法（无解表达式解析层面通过）
	}
	for _, expr := range valid {
		if _, errs := ParseCronExpr(expr); len(errs) > 0 {
			t.Errorf("ParseCronExpr(%q) errors = %v, want none", expr, errs)
		}
	}
}

func TestParseCronExprInvalid(t *testing.T) {
	cases := []struct {
		expr    string
		wantSeg string // 期望错误中包含的段名片段
	}{
		{"* * * *", ""},
		{"* * * * * *", ""},
		{"60 * * * *", "分钟"},
		{"* 24 * * *", "小时"},
		{"* * 0 * *", "日"},
		{"* * * 13 *", "月"},
		{"* * * * 8", "周"},
		{"*/0 * * * *", "步进"},
		{"a * * * *", "非数字"},
		{"5-1 * * * *", "区间"},
	}
	for _, tc := range cases {
		_, errs := ParseCronExpr(tc.expr)
		if len(errs) == 0 {
			t.Errorf("ParseCronExpr(%q) errors = none, want some", tc.expr)
			continue
		}
		if tc.wantSeg != "" && !strings.Contains(errs[0], tc.wantSeg) {
			t.Errorf("ParseCronExpr(%q) first error %q missing %q", tc.expr, errs[0], tc.wantSeg)
		}
	}
}

func TestNormalizeCronExprMacros(t *testing.T) {
	cases := map[string]string{
		"@yearly":     "0 0 1 1 *",
		"@monthly":    "0 0 1 * *",
		"@weekly":     "0 0 * * 0",
		"@daily":      "0 0 * * *",
		"@hourly":     "0 * * * *",
		"@DAILY":      "0 0 * * *",   // 大小写不敏感
		"*/5 * * * *": "*/5 * * * *", // 非宏原样（含两端空白裁剪）
	}
	for in, want := range cases {
		if got := NormalizeCronExpr(in); got != want {
			t.Errorf("NormalizeCronExpr(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCronExprNextVectors(t *testing.T) {
	// 2026-11-15 是周日（程序推导断言，防硬编码漂移）。
	base := at(t, "2026-11-15T08:00:00Z")
	if base.Weekday() != time.Sunday {
		t.Fatalf("vector premise broken: 2026-11-15 is %s, want Sunday", base.Weekday())
	}
	nextSunday := base.AddDate(0, 0, 7).Truncate(24 * time.Hour)
	nextMonday := base.AddDate(0, 0, 1)
	cases := []struct {
		name string
		expr string
		from string
		want time.Time
	}{
		{"每分钟", "* * * * *", "2026-11-15T08:00:30Z", at(t, "2026-11-15T08:01:00Z")},
		{"每小时整点", "0 * * * *", "2026-11-15T08:00:00Z", at(t, "2026-11-15T09:00:00Z")},
		{"每日 3:30", "30 3 * * *", "2026-11-15T03:30:00Z", at(t, "2026-11-16T03:30:00Z")},
		{"步进 15 分钟", "*/15 * * * *", "2026-11-15T08:01:00Z", at(t, "2026-11-15T08:15:00Z")},
		{"区间+列表", "5,35 8-18/2 * * 1-5", "2026-11-15T10:00:00Z", nextMonday.Truncate(24 * time.Hour).Add(8*time.Hour + 5*time.Minute)}, // 周日→周一 08:05
		{"月日组合", "0 0 1 1 *", "2026-11-15T00:00:00Z", at(t, "2027-01-01T00:00:00Z")},
		{"周日=7 归一", "0 0 * * 7", "2026-11-15T08:00:00Z", nextSunday}, // 7=0 周日，从周日 08:00 顺推下个周日 00:00
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, errs := ParseCronExpr(tc.expr)
			if len(errs) > 0 {
				t.Fatalf("parse: %v", errs)
			}
			got := e.Next(at(t, tc.from))
			if !got.Equal(tc.want) {
				t.Fatalf("Next(%s) = %s, want %s", tc.from, got.Format(time.RFC3339), tc.want.Format(time.RFC3339))
			}
		})
	}
}

func TestCronExprDomDowORSemantics(t *testing.T) {
	// vixie：dom 与 dow 均受限时 OR——「13 日 或 周五」任一命中。
	// 前提：2026-11-13 是周五（程序推导断言）。
	fri := at(t, "2026-11-13T00:00:00Z")
	if fri.Weekday() != time.Friday {
		t.Fatalf("vector premise broken: 2026-11-13 is %s, want Friday", fri.Weekday())
	}
	e, errs := ParseCronExpr("0 0 13 * 5")
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	// 纯 dow 命中日期：2026-12-04 周五非 13 日——OR 语义必须命中（AND 语义不会）。
	e2 := mustParse(t, "0 0 13 * 5")
	if n := e2.Next(at(t, "2026-12-03T00:00:00Z")); n.Day() != 4 || n.Weekday() != time.Friday {
		t.Fatalf("pure-dow OR hit failed: next = %s", n.Format(time.RFC3339))
	}
	// 纯 dom 命中日期：2026-11-13 恰为 13 日（周五）——仅 dom 受限表达式命中。
	e3 := mustParse(t, "0 0 13 * *")
	if n := e3.Next(at(t, "2026-11-12T00:00:00Z")); !n.Equal(fri) {
		t.Fatalf("dom-only next = %s, want 2026-11-13", n.Format(time.RFC3339))
	}
	_ = e
}

func mustParse(t *testing.T, expr string) *CronExpr {
	t.Helper()
	e, errs := ParseCronExpr(expr)
	if len(errs) > 0 {
		t.Fatalf("parse %q: %v", expr, errs)
	}
	return e
}

func TestCronExprUnsatisfiable(t *testing.T) {
	e, errs := ParseCronExpr("0 0 31 2 *") // 2 月 31 日不存在
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	if next := e.Next(at(t, "2026-01-01T00:00:00Z")); !next.IsZero() {
		t.Fatalf("unsatisfiable expr should be zero, got %s", next.Format(time.RFC3339))
	}
}

func TestPreviewFireStrs(t *testing.T) {
	got := PreviewFireStrs("@daily", at(t, "2026-11-15T09:00:00Z"), PreviewCount)
	if len(got) != PreviewCount {
		t.Fatalf("len = %d, want %d", len(got), PreviewCount)
	}
	wantFirst := "2026-11-16T00:00:00Z"
	if got[0] != wantFirst {
		t.Fatalf("first = %s, want %s", got[0], wantFirst)
	}
	for i := 1; i < len(got); i++ {
		if got[i] <= got[i-1] {
			t.Fatalf("not strictly increasing at %d: %s <= %s", i, got[i], got[i-1])
		}
	}
}

func TestParseCronExprSevenStaysOutsideDow(t *testing.T) {
	e := mustParse(t, "7 7 7 7 7")
	if !e.minutes[7] || e.minutes[0] {
		t.Fatalf("minute 7 folded: %v", e.minutes)
	}
	if !e.hours[7] || e.hours[0] {
		t.Fatalf("hour 7 folded: %v", e.hours)
	}
	if !e.doms[7] || e.doms[0] {
		t.Fatalf("dom 7 folded: %v", e.doms)
	}
	if !e.months[7] || e.months[0] {
		t.Fatalf("month 7 folded: %v", e.months)
	}
	if !e.dows[0] || e.dows[7] {
		t.Fatalf("dow 7 = %v, want Sunday only", e.dows)
	}
	star := mustParse(t, "* * * * *")
	if len(star.minutes) != 60 || !star.minutes[7] || len(star.hours) != 24 || !star.hours[7] ||
		len(star.doms) != 31 || !star.doms[7] || len(star.months) != 12 || !star.months[7] ||
		len(star.dows) != 7 || !star.dows[0] {
		t.Fatalf("star sets wrong: min %d hour %d dom %d mon %d dow %d",
			len(star.minutes), len(star.hours), len(star.doms), len(star.months), len(star.dows))
	}
}

func TestDescribeCronExpr(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"* * * * *", "每分钟"},
		{"*/15 * * * *", "每 15 分钟"},
		{"0,15,30,45 * * * *", "每 15 分钟"},
		{"0-30/15 * * * *", "分钟 0、15、30"},
		{"10 * * * *", "每小时的第 10 分"},
		{"7 * * * *", "每小时的第 7 分"},
		{"0 7 * * *", "每天 7 点 0 分"},
		{"0 0 7 * *", "每月 7 日 0 点 0 分"},
		{"0 0 1 7 *", "7 月 1 日 0 点 0 分"},
		{"10 4 * * *", "每天 4 点 10 分"},
		{"3 0,6,12,18 * * *", "每天 0、6、12、18 点 3 分"},
		{"3 18,0,12,6 * * *", "每天 0、6、12、18 点 3 分"},
		{"12 6 * * 1,4", "每周一、周四 6 点 12 分"},
		{"12 6 * * 4,1", "每周一、周四 6 点 12 分"},
		{"20 4 * * 0,1,2,3,4,5,6", "每天 4 点 20 分"},
		{"20 4 * * 0-7", "每天 4 点 20 分"},
		{"0 9 * * 1-5", "每周一、周二、周三、周四、周五 9 点 0 分"},
		{"0 0 1 * *", "每月 1 日 0 点 0 分"},
		{"0 0 1,15 * *", "每月 1、15 日 0 点 0 分"},
		{"@daily", "每天 0 点 0 分"},
		{"@DAILY", "每天 0 点 0 分"},
		{"@hourly", "每小时的第 0 分"},
		{"@weekly", "每周日 0 点 0 分"},
		{"@monthly", "每月 1 日 0 点 0 分"},
		{"@yearly", "1 月 1 日 0 点 0 分"},
		{"0 8 1 * 1", "每月 1 日，或周一（命中任一天即执行） 8 点 0 分"},
		{"0 8 1,15 * 1,4", "每月 1、15 日，或周一、周四（命中任一天即执行） 8 点 0 分"},
		{"0 0 1 1 *", "1 月 1 日 0 点 0 分"},
		{"0 0 1,15 6,12 *", "6、12 月 1、15 日 0 点 0 分"},
		{"30 9 * 6,12 *", "6、12 月每天 9 点 30 分"},
		{"0 9 * 3 1", "3 月每周一 9 点 0 分"},
		{"0 8 1 1 1", "1 月每月 1 日，或周一（命中任一天即执行） 8 点 0 分"},
		{"0 9 1-31 * *", "每天 9 点 0 分"},
		{"0 0 * * 7", "每周日 0 点 0 分"},
		{"0 0 * * 0,7", "每周日 0 点 0 分"},
		{"10 0-23 * * *", "每小时的第 10 分"},
		{"0-59 * * * *", "每分钟"},
		{"5,35 * * * *", "分钟 5、35"},
		{"5,35 8 * * 1-5", "分钟 5、35；小时 8；周 周一、周二、周三、周四、周五"},
		{"*/15 4 * * *", "分钟 0、15、30、45；小时 4"},
		{"10 * 1 * *", "分钟 10；日 1"},
		{"* 4 * * *", "小时 4"},
		{"* * * * 1", "周 周一"},
		{"* * * * * *", ""},
		{"0 0 * * * *", ""},
		{"61 * * * *", ""},
		{"@reboot", ""},
		{"", ""},
	}
	for _, tc := range cases {
		t.Run(tc.expr, func(t *testing.T) {
			if got := DescribeCronExpr(tc.expr); got != tc.want {
				t.Fatalf("DescribeCronExpr(%q) = %q, want %q", tc.expr, got, tc.want)
			}
		})
	}
}

func TestNormalizeLogLines(t *testing.T) {
	cases := map[string]int{
		"":       LogLinesDefault,
		"abc":    LogLinesDefault,
		"50":     50,
		"100":    100,
		"200":    200,
		"500":    500,
		"1000":   1000,
		"123":    LogLinesDefault, // 越档归默认
		"999999": LogLinesDefault,
		"-5":     LogLinesDefault, // '5' 后 '-' 在前即非数字 → 默认
	}
	for in, want := range cases {
		if got := NormalizeLogLines(in); got != want {
			t.Errorf("NormalizeLogLines(%q) = %d, want %d", in, got, want)
		}
	}
}
