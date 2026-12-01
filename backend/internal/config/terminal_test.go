package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v0.7：terminal.paste_confirm_lines / terminal.paste_confirm_chars 配置键
// （api-terminal.md v1.2 §3.4 D-11）——默认值 30/4096、配置文件与环境变量
// DOUGONG_TERMINAL_PASTE_CONFIRM_* 覆盖、负数启动校验失败（非负整数
// fail-fast；0=该维度不设限合法）。
func TestTerminalPasteConfirmKeys(t *testing.T) {
	def := Defaults()
	if def.Terminal.PasteConfirmLines != 30 || def.Terminal.PasteConfirmChars != 4096 {
		t.Fatalf("defaults = %d/%d, want 30/4096",
			def.Terminal.PasteConfirmLines, def.Terminal.PasteConfirmChars)
	}

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "dougong.json")
	if err := os.WriteFile(cfgPath, []byte(`{"terminal":{"paste_confirm_lines":10,"paste_confirm_chars":2048}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Terminal.PasteConfirmLines != 10 || cfg.Terminal.PasteConfirmChars != 2048 {
		t.Fatalf("file values = %d/%d, want 10/2048",
			cfg.Terminal.PasteConfirmLines, cfg.Terminal.PasteConfirmChars)
	}

	t.Setenv("DOUGONG_TERMINAL_PASTE_CONFIRM_LINES", "5")
	t.Setenv("DOUGONG_TERMINAL_PASTE_CONFIRM_CHARS", "512")
	cfg2, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("load with env: %v", err)
	}
	if cfg2.Terminal.PasteConfirmLines != 5 || cfg2.Terminal.PasteConfirmChars != 512 {
		t.Fatalf("env values = %d/%d, want override 5/512",
			cfg2.Terminal.PasteConfirmLines, cfg2.Terminal.PasteConfirmChars)
	}

	// 0 = 该维度不设限（合法）；负数 → 启动校验失败（先清环境变量覆盖）。
	if err := os.Unsetenv("DOUGONG_TERMINAL_PASTE_CONFIRM_LINES"); err != nil {
		t.Fatal(err)
	}
	if err := os.Unsetenv("DOUGONG_TERMINAL_PASTE_CONFIRM_CHARS"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte(`{"terminal":{"paste_confirm_lines":0,"paste_confirm_chars":0}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg3, err := Load(cfgPath)
	if err != nil || cfg3.Terminal.PasteConfirmLines != 0 || cfg3.Terminal.PasteConfirmChars != 0 {
		t.Fatalf("zero values must be valid: %v %+v", err, cfg3)
	}
	if err := os.WriteFile(cfgPath, []byte(`{"terminal":{"paste_confirm_lines":-1}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(cfgPath); err == nil {
		t.Fatalf("negative paste_confirm_lines must fail validation")
	}
	if err := os.WriteFile(cfgPath, []byte(`{"terminal":{"paste_confirm_chars":-2}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(cfgPath); err == nil {
		t.Fatalf("negative paste_confirm_chars must fail validation")
	}
}

// A-T16（api-terminal.md v1.2 D-11 启动校验口径收紧）：环境变量存在但值不可
// 解析（非整数）或为负数 → 启动校验失败（不再静默回退默认值），错误信息说清
// 变量名、原始值与「应为非负整数」；空串沿本包环境变量组既有口径视为未设置
// （不覆盖配置文件值）。
func TestTerminalPasteConfirmEnvInvalidFailsFast(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "dougong.json")
	if err := os.WriteFile(cfgPath, []byte(`{"terminal":{"paste_confirm_lines":10,"paste_confirm_chars":2048}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		key  string
		val  string
	}{
		{"lines not an integer", "DOUGONG_TERMINAL_PASTE_CONFIRM_LINES", "abc"},
		{"lines negative", "DOUGONG_TERMINAL_PASTE_CONFIRM_LINES", "-1"},
		{"chars not an integer", "DOUGONG_TERMINAL_PASTE_CONFIRM_CHARS", "10x"},
		{"chars negative", "DOUGONG_TERMINAL_PASTE_CONFIRM_CHARS", "-3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.key, tc.val)
			cfg, err := Load(cfgPath)
			if err == nil {
				t.Fatalf("env %s=%q must fail startup validation, got cfg %+v", tc.key, tc.val, cfg.Terminal)
			}
			for _, want := range []string{tc.key, tc.val, "non-negative integer"} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("error %q must mention %q（变量名/原始值/应为非负整数）", err.Error(), want)
				}
			}
		})
	}

	// 空串=未设置（本包环境变量组既有口径）：配置文件值原样生效。
	t.Setenv("DOUGONG_TERMINAL_PASTE_CONFIRM_LINES", "")
	t.Setenv("DOUGONG_TERMINAL_PASTE_CONFIRM_CHARS", "")
	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("empty env must be treated as unset: %v", err)
	}
	if cfg.Terminal.PasteConfirmLines != 10 || cfg.Terminal.PasteConfirmChars != 2048 {
		t.Fatalf("empty env must keep file values 10/2048, got %d/%d",
			cfg.Terminal.PasteConfirmLines, cfg.Terminal.PasteConfirmChars)
	}
}
