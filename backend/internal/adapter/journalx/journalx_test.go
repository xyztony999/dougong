// journalx_test.go JournalGateway 适配层回归（api-service-mgmt.md v1.1 §4.1.5
// + 4.1.4 实现约定）：命令形态（字面量参数数组、尾部/游标两种形态）、哨兵
// 五类归一、-o json 解析（MESSAGE 数字数组 → U+FFFD 不丢行）、单行截断。
// 命令执行类用例以临时脚本替身实跑（make test 在 WSL 的 Linux 语义下执行）；
// 真实 journalctl 用例在环境不可用时跳过（WSL 无 systemd journal 常态）。
package journalx

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ---- 解析（纯函数）----

// TestParseLinesMessageShapes -o json 逐行解析：字符串 MESSAGE 原样；数字数组
// MESSAGE 按字节还原、无效 UTF-8 每字节 U+FFFD（实现约定②不丢行）；游标/
// 时间戳映射；时间升序透传。
func TestParseLinesMessageShapes(t *testing.T) {
	raw := []byte(
		`{"__CURSOR":"s=a;i=1","__REALTIME_TIMESTAMP":"1735562400000000","MESSAGE":"systemd ready"}` + "\n" +
			`{"__CURSOR":"s=a;i=2","__REALTIME_TIMESTAMP":"1735562401000000","MESSAGE":[208,208,208]}` + "\n" +
			`{"__CURSOR":"s=a;i=3","__REALTIME_TIMESTAMP":"1735562402000000","MESSAGE":[208,176]}` + "\n" +
			"\n" + // 空行跳过
			`{"__CURSOR":"s=a;i=4","__REALTIME_TIMESTAMP":"garbage","MESSAGE":"no ts"}` + "\n")
	entries, err := parseLines(raw)
	if err != nil {
		t.Fatalf("parseLines: %v", err)
	}
	if len(entries) != 4 {
		t.Fatalf("entries = %d, want 4（空行不产条目、数字数组不丢行）", len(entries))
	}
	if entries[0].Message != "systemd ready" || entries[0].Cursor != "s=a;i=1" {
		t.Fatalf("entry0 = %+v", entries[0])
	}
	want := time.UnixMicro(1735562400000000).UTC()
	if !entries[0].TS.Equal(want) {
		t.Fatalf("entry0 ts = %v, want %v", entries[0].TS, want)
	}
	// [208,208,208]：208 是非续字节的孤立首字节 ×3 → 三个 U+FFFD（每字节一替）。
	if entries[1].Message != "\uFFFD\uFFFD\uFFFD" {
		t.Fatalf("entry1 message = %q, want 三个 U+FFFD", entries[1].Message)
	}
	// [208,176]：合法 UTF-8 两字节序列（а）→ 原样还原不替换。
	if entries[2].Message != "а" {
		t.Fatalf("entry2 message = %q, want 合法序列原样", entries[2].Message)
	}
	if !entries[3].TS.IsZero() {
		t.Fatalf("entry3 时间戳非法应为零值: %v", entries[3].TS)
	}
}

// TestParseLinesMalformedJSON 畸形 JSON 行 → 报错上抛（不静默丢行）。
func TestParseLinesMalformedJSON(t *testing.T) {
	if _, err := parseLines([]byte(`{"__CURSOR":` + "\n")); err == nil {
		t.Fatal("malformed line must error")
	}
}

// TestTruncateMessage 单行截断（D-10）：≤4096 原样；超限回退 UTF-8 边界、以
// 「…」结尾、总量不超上限；多字节字符不被劈开。
func TestTruncateMessage(t *testing.T) {
	if got := truncateMessage(strings.Repeat("a", LogLineMaxBytes)); len(got) != LogLineMaxBytes {
		t.Fatalf("边界长度原样保留: %d", len(got))
	}
	long := "中" + strings.Repeat("b", LogLineMaxBytes) // 首字符 3 字节
	got := truncateMessage(long)
	if len(got) > LogLineMaxBytes {
		t.Fatalf("截断后超上限: %d", len(got))
	}
	if !strings.HasSuffix(got, "…") {
		t.Fatal("截断须以…结尾")
	}
	if strings.ContainsRune(got[:len(got)-3], 0xFFFD) {
		t.Fatal("截断点劈开了多字节字符（应回退边界）")
	}
	if !strings.HasPrefix(long, strings.TrimSuffix(got, "…")) {
		t.Fatal("截断应保留前缀")
	}
}

// ---- 命令形态与哨兵归一（临时脚本替身，WSL 实跑）----

// fakeBin 建一个可执行脚本替身：把 argv 原样写入 $FAKE_ARGS_FILE，再按
// $FAKE_STDOUT/$FAKE_STDERR/$FAKE_EXIT 控制文件产出与退出码。返回网关与
// args 文件路径。
func fakeBin(t *testing.T) (*Gateway, string) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "fake-journalctl")
	script := "#!/bin/sh\n" +
		`for a in "$@"; do printf '%s\n' "$a" >> "$FAKE_ARGS_FILE"; done` + "\n" +
		`[ -f "$FAKE_STDOUT" ] && cat "$FAKE_STDOUT"` + "\n" +
		`[ -f "$FAKE_STDERR" ] && cat "$FAKE_STDERR" >&2` + "\n" +
		`if [ -f "$FAKE_EXIT" ]; then exit "$(cat "$FAKE_EXIT")"; fi` + "\n" +
		"exit 0\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake bin: %v", err)
	}
	argsFile := filepath.Join(dir, "args.txt")
	t.Setenv("FAKE_ARGS_FILE", argsFile)
	g := New(bin)
	if g.lookErr != nil {
		t.Fatalf("fake bin lookup failed: %v", g.lookErr)
	}
	return g, argsFile
}

func readArgs(t *testing.T, argsFile string) []string {
	t.Helper()
	raw, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("read args file: %v", err)
	}
	out := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if len(out) == 1 && out[0] == "" {
		return nil
	}
	return out
}

// TestReadTailCommandShape 尾部读取命令形态（D-10 字面量）：--no-pager -o json
// -u {unit} -n {lines}。
func TestReadTailCommandShape(t *testing.T) {
	g, argsFile := fakeBin(t)
	entries, err := g.Read(context.Background(), "nginx.service", "", 200)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("empty stdout → 0 entries, got %d", len(entries))
	}
	args := readArgs(t, argsFile)
	want := []string{"--no-pager", "-o", "json", "-u", "nginx.service", "-n", "200"}
	if len(args) != len(want) {
		t.Fatalf("args = %v, want %v", args, want)
	}
	for i := range want {
		if args[i] != want[i] {
			t.Fatalf("args = %v, want %v", args, want)
		}
	}
}

// TestReadCursorCommandShape 游标续读命令形态：--after-cursor={cursor}，不带
// -n——实测 journalctl 的 -n 在 --after-cursor 下取「最前 N 条」而非最新 N 条
// （--reverse 会忽略游标），读取全量新增窗口、由调用方截尾判 truncated（D-11）。
func TestReadCursorCommandShape(t *testing.T) {
	g, argsFile := fakeBin(t)
	if _, err := g.Read(context.Background(), "nginx.service", "s=a;i=1", 200); err != nil {
		t.Fatalf("Read: %v", err)
	}
	args := readArgs(t, argsFile)
	want := []string{"--no-pager", "-o", "json", "-u", "nginx.service", "--after-cursor=s=a;i=1"}
	if len(args) != len(want) {
		t.Fatalf("args = %v, want %v", args, want)
	}
	for i := range want {
		if args[i] != want[i] {
			t.Fatalf("args = %v, want %v", args, want)
		}
	}
}

// TestReadRealCursorContinuationSemantics WSL 实跑（journalctl 可用时）：以真
// 实 journal 验证尾部读取 = 最新 N 条升序、游标续读 = 游标之后全部新增升序、
// 非法游标 → ErrCursorInvalid（本机取证：2026-12-01 WSL2，journalctl 对
// --after-cursor+-n 取最前 N 条、--reverse 忽略游标——命令形态据此定型）。
func TestReadRealCursorContinuationSemantics(t *testing.T) {
	g := New("")
	if g.lookErr != nil {
		t.Skipf("本机无 journalctl，跳过实跑: %v", g.lookErr)
	}
	ctx := context.Background()
	if _, err := g.Read(ctx, "ssh.service", "", 1); err != nil {
		t.Skipf("journalctl 在本环境不可用（无 systemd journal 常态），跳过实跑: %v", err)
	}
	// 尾部读取：最新 N 条升序（无条目单元跳过形状断言）。
	tail, err := g.Read(ctx, "ssh.service", "", 3)
	if err != nil {
		t.Fatalf("tail read: %v", err)
	}
	for i := 1; i < len(tail); i++ {
		if tail[i-1].TS.After(tail[i].TS) {
			t.Fatal("tail entries not ascending")
		}
	}
	// 游标续读：以末条游标续读 → 正常返回（真实 journal 在两次读取间可能新增
	// 条目，不强制断言空集；只断言升序且无重复）。
	if len(tail) > 0 {
		last := tail[len(tail)-1].Cursor
		if last == "" {
			t.Skip("journal 条目缺游标，跳过续读段")
		}
		cont, err := g.Read(ctx, "ssh.service", last, 3)
		if err != nil {
			t.Fatalf("continuation read: %v", err)
		}
		for i := 1; i < len(cont); i++ {
			if cont[i-1].TS.After(cont[i].TS) {
				t.Fatal("continuation entries not ascending")
			}
			if cont[i].Cursor == last {
				t.Fatal("continuation 重复返回游标所在条目（应严格之后）")
			}
		}
	}
	// 非法游标 → ErrCursorInvalid（真实 stderr: Failed to seek to cursor）。
	if _, err := g.Read(ctx, "ssh.service", "s=bogus;i=1", 3); !errors.Is(err, ErrCursorInvalid) {
		t.Fatalf("err = %v, want ErrCursorInvalid", err)
	}
}

// TestReadOutputParsed 输出经 -o json 解析为条目（升序透传）。
func TestReadOutputParsed(t *testing.T) {
	dir := t.TempDir()
	stdout := filepath.Join(dir, "out.json")
	if err := os.WriteFile(stdout, []byte(
		`{"__CURSOR":"s=1;i=1","__REALTIME_TIMESTAMP":"1735562400000000","MESSAGE":"one"}`+"\n"+
			`{"__CURSOR":"s=1;i=2","__REALTIME_TIMESTAMP":"1735562401000000","MESSAGE":"two"}`+"\n"), 0o644); err != nil {
		t.Fatalf("write stdout: %v", err)
	}
	t.Setenv("FAKE_STDOUT", stdout)
	g, _ := fakeBin(t)
	entries, err := g.Read(context.Background(), "u.service", "", 10)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(entries) != 2 || entries[0].Message != "one" || entries[1].Cursor != "s=1;i=2" {
		t.Fatalf("entries = %+v", entries)
	}
	if !entries[0].TS.Before(entries[1].TS) {
		t.Fatal("entries not ascending")
	}
}

// TestReadClassifiesSentinels 哨兵归一：权限拒绝/游标失效按 stderr 判定；
// 其他非 0 退出为非哨兵错误且携带 stderr 首行摘要（api §4.1.5）。
func TestReadClassifiesSentinels(t *testing.T) {
	dir := t.TempDir()
	stderr := filepath.Join(dir, "err.txt")
	g, _ := fakeBin(t)

	cases := []struct {
		name    string
		stderr  string
		exit    string
		wantErr error
		wantMsg string // 非哨兵时的摘要子串
	}{
		{"denied", "Failed to check for authorization: Permission denied", "1", ErrDenied, ""},
		{"cursor", "Failed to seek to cursor: Invalid argument", "1", ErrCursorInvalid, ""},
		{"generic", "System has not been booted with systemd as init system", "1", nil, "System has not been booted"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(stderr, []byte(tc.stderr+"\n"), 0o644); err != nil {
				t.Fatalf("write stderr: %v", err)
			}
			if err := os.WriteFile(filepath.Join(dir, "exit.txt"), []byte(tc.exit), 0o644); err != nil {
				t.Fatalf("write exit: %v", err)
			}
			t.Setenv("FAKE_STDERR", stderr)
			t.Setenv("FAKE_EXIT", filepath.Join(dir, "exit.txt"))
			_, err := g.Read(context.Background(), "u.service", "", 10)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantMsg) {
				t.Fatalf("err = %v, want 含摘要 %q", err, tc.wantMsg)
			}
			for _, sentinel := range []error{ErrBinNotFound, ErrDenied, ErrCursorInvalid, ErrTimeout} {
				if errors.Is(err, sentinel) {
					t.Fatalf("通用失败不应映射哨兵 %v: %v", sentinel, err)
				}
			}
		})
	}
}

// TestReadBinNotFound 二进制缺失：构造期预解析 + Read 即 ErrBinNotFound。
func TestReadBinNotFound(t *testing.T) {
	g := New(filepath.Join(t.TempDir(), "no-such-journalctl"))
	if g.lookErr == nil {
		t.Fatal("LookPath 预解析应失败")
	}
	if _, err := g.Read(context.Background(), "u.service", "", 10); !errors.Is(err, ErrBinNotFound) {
		t.Fatalf("err = %v, want ErrBinNotFound", err)
	}
}

// TestReadParentCancel 请求侧取消原样上抛（非五类哨兵）。
func TestReadParentCancel(t *testing.T) {
	g, _ := fakeBin(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := g.Read(ctx, "u.service", "", 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

// TestClassifyTimeout 已到期的查询超时 → ErrTimeout（10s 真实等待不进测试：
// 直接构造到期 cctx 验证归一）。
func TestClassifyTimeout(t *testing.T) {
	cctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	time.Sleep(2 * time.Millisecond) // 确保到期
	err := classifyRunErr(errors.New("signal: killed"), cctx, context.Background(), "")
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
}

// TestRealJournalctlIfAvailable WSL 实跑（make test 语义）：journalctl 可用
// 时以真实二进制走一次尾部读取——条目解析/升序/游标非空；不可用（WSL 无
// systemd journal 常态）跳过并如实标注。
func TestRealJournalctlIfAvailable(t *testing.T) {
	g := New("")
	if g.lookErr != nil {
		t.Skipf("本机无 journalctl，跳过实跑（替身用例已覆盖命令形态与解析）: %v", g.lookErr)
	}
	if _, probeErr := g.Read(context.Background(), "sshd.service", "", 1); probeErr != nil {
		t.Skipf("journalctl 在本环境不可用（无 systemd journal 常态），跳过实跑: %v", probeErr)
	}
	entries, err := g.Read(context.Background(), "sshd.service", "", 5)
	if err != nil {
		t.Fatalf("real journalctl read: %v", err)
	}
	for i, e := range entries {
		if e.TS.IsZero() {
			t.Fatalf("entry %d 缺时间戳", i)
		}
		if i > 0 && e.TS.Before(entries[i-1].TS) {
			t.Fatal("real entries not ascending")
		}
	}
}
