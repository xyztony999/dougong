package envmgmt

import "testing"

// v1.10 用户裁决：bun/pnpm/npm 的可用版本优先看稳定版，测试版单独列在后。
// 判定与排序都是纯函数，直接表驱动。

func TestIsNpmPrerelease(t *testing.T) {
	cases := []struct {
		v    string
		want bool
	}{
		{"5.7.0", false},
		{"1.0.0", false},
		{"10.9.9+build.7", false}, // 构建元数据不算预发布
		{"6.0.0-beta.1", true},
		{"3.0.0-rc.2", true},
		{"2.5.0-next", true},
		{"1.0.0-alpha", true},
	}
	for _, c := range cases {
		if got := isNpmPrerelease(c.v); got != c.want {
			t.Errorf("isNpmPrerelease(%q) = %v, want %v", c.v, got, c.want)
		}
	}
}

func TestStableFirst(t *testing.T) {
	// 各段内保持新→旧（输入已按发布序反转），稳定段整体在测试段前。
	got := stableFirst([]string{"7.0.0-rc.1", "6.5.0", "6.0.0-beta.2", "6.0.0-beta.1", "5.9.9", "5.0.0-dev"})
	want := []string{"6.5.0", "5.9.9", "7.0.0-rc.1", "6.0.0-beta.2", "6.0.0-beta.1", "5.0.0-dev"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d = %s, want %s（全量 %v）", i, got[i], want[i], got)
		}
	}
	// 全稳定 / 全测试的列表原样保序。
	same := []string{"2.0.0", "1.0.0"}
	if out := stableFirst(append([]string{}, same...)); out[0] != "2.0.0" || out[1] != "1.0.0" {
		t.Fatalf("全稳定被重排：%v", out)
	}
}
