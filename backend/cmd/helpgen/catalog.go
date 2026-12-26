package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// schemaVersion 是全部生成数据文件的 schemaVersion（HELP_SCHEMA_VERSION=1）。
const schemaVersion = 1

// catalog 是 docs/help/generated/error-codes.json 的权威结构
// （HelpErrorCodeCatalog，api-help.md v1.0 §3.5 / §3.6.3）。
type catalog struct {
	SchemaVersion int            `json:"schemaVersion"`
	Total         int            `json:"total"`
	Families      []string       `json:"families"`
	Entries       []catalogEntry `json:"entries"`
}

// catalogEntry 是一个错误码目录条目（HelpErrorCodeEntry）。
type catalogEntry struct {
	Code              string   `json:"code"`
	Family            string   `json:"family"`
	Module            string   `json:"module"`
	MessageZh         string   `json:"messageZh"`
	MessageEn         string   `json:"messageEn"`
	MeaningZh         string   `json:"meaningZh"`
	MeaningEn         string   `json:"meaningEn"`
	TriggerZh         string   `json:"triggerZh"`
	TriggerEn         string   `json:"triggerEn"`
	SuggestionZh      string   `json:"suggestionZh"`
	SuggestionEn      string   `json:"suggestionEn"`
	RelatedInterfaces []string `json:"relatedInterfaces"`
	Order             int      `json:"order"`
}

// bilingual 是释义里的中英双语字段对。
type bilingual struct {
	Zh string `json:"zh"`
	En string `json:"en"`
}

// metaEntry 是 docs/help/error-codes/meta.json 中单个错误码的释义元数据
// （仅允许 meaning / trigger / suggestion / relatedInterfaces 四组字段）。
type metaEntry struct {
	Meaning           bilingual
	Trigger           bilingual
	Suggestion        bilingual
	RelatedInterfaces []string
}

// buildCatalog 汇总扫描、释义、豁免与 api 文档交叉核对，产出目录与全部诊断。
func buildCatalog(opts options, registry func() []registryEntry) (*catalog, []diagnostic) {
	defs, diags := scanDefinitions(opts.backendDir)
	if len(defs) == 0 {
		// 定义扫描已失败（目录不可读/空）：直接返回扫描诊断，避免后续
		// 注册表/meta/api 核对在空集合上产生大量级联噪声。
		return &catalog{SchemaVersion: schemaVersion, Total: 0, Families: []string{}, Entries: []catalogEntry{}}, diags
	}
	if registry != nil {
		diags = append(diags, checkRegistry(defs, registry(), opts.backendDir)...)
	}
	meta, metaDiags := loadMeta(opts.metaPath, defs)
	diags = append(diags, metaDiags...)
	exemptions, exemptDiags := loadExemptions(opts.exemptPath, defs)
	diags = append(diags, exemptDiags...)
	diags = append(diags, checkAPIDocs(opts.apiDir, defs, exemptions, opts.exemptPath)...)

	records, families := sortedDefs(defs)
	entries := make([]catalogEntry, 0, len(records))
	for _, rec := range records {
		m := meta[rec.Code]
		related := m.RelatedInterfaces
		if related == nil {
			related = []string{}
		}
		entries = append(entries, catalogEntry{
			Code:              rec.Code,
			Family:            rec.Family,
			Module:            rec.Module,
			MessageZh:         rec.Zh,
			MessageEn:         rec.En,
			MeaningZh:         m.Meaning.Zh,
			MeaningEn:         m.Meaning.En,
			TriggerZh:         m.Trigger.Zh,
			TriggerEn:         m.Trigger.En,
			SuggestionZh:      m.Suggestion.Zh,
			SuggestionEn:      m.Suggestion.En,
			RelatedInterfaces: related,
			Order:             len(entries) + 1,
		})
	}
	cat := &catalog{
		SchemaVersion: schemaVersion,
		Total:         len(entries),
		Families:      families,
		Entries:       entries,
	}
	if cat.Families == nil {
		cat.Families = []string{}
	}
	return cat, diags
}

// loadMeta 读取并校验 docs/help/error-codes/meta.json，按 code 合并释义。
func loadMeta(path string, defs map[string]defRecord) (map[string]metaEntry, []diagnostic) {
	out := make(map[string]metaEntry, len(defs))
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return out, []diagnostic{{file: path, line: 1, rule: "meta-missing",
				msg: fmt.Sprintf("缺少错误码释义元数据文件（需覆盖注册表全部 %d 个错误码）", len(defs))}}
		}
		return out, []diagnostic{{file: path, line: 1, rule: "meta-read",
			msg: fmt.Sprintf("读取释义元数据失败: %v", err)}}
	}
	raw, decodeDiags := decodeJSONObject(data, path, "meta")
	if decodeDiags != nil {
		return out, decodeDiags
	}
	var diags []diagnostic
	for _, code := range sortedKeys(defs) {
		if _, ok := raw[code]; !ok {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "meta-missing",
				msg: fmt.Sprintf("缺少错误码 %s 的释义条目", code)})
		}
	}
	for _, code := range sortedRawKeys(raw) {
		if _, ok := defs[code]; !ok {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "meta-extra",
				msg: fmt.Sprintf("多余或旧名错误码 %s 不在注册表中", code)})
		}
	}
	for _, code := range sortedRawKeys(raw) {
		entry, entryDiags := parseMetaEntry(code, raw[code], path)
		diags = append(diags, entryDiags...)
		out[code] = entry
	}
	return out, diags
}

func allowedMetaField(name string) bool {
	switch name {
	case "meaning", "trigger", "suggestion", "relatedInterfaces":
		return true
	}
	return false
}

func parseMetaEntry(code string, raw json.RawMessage, path string) (metaEntry, []diagnostic) {
	var out metaEntry
	fields, objDiags := decodeRawObject(raw, "错误码 "+code+" 的释义", path, "meta-field")
	if objDiags != nil {
		return out, objDiags
	}
	var diags []diagnostic
	for _, name := range sortedRawKeys(fields) {
		if !allowedMetaField(name) {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "meta-extra-field",
				msg: fmt.Sprintf("错误码 %s 的释义含不允许的字段 %q（仅允许 meaning/trigger/suggestion/relatedInterfaces）", code, name)})
		}
	}
	parseBilingual := func(field string) bilingual {
		r, ok := fields[field]
		if !ok {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "meta-field",
				msg: fmt.Sprintf("错误码 %s 缺少字段 %s", code, field)})
			return bilingual{}
		}
		sub, subDiags := decodeRawObject(r, fmt.Sprintf("错误码 %s 的 %s", code, field), path, "meta-field")
		if subDiags != nil {
			diags = append(diags, subDiags...)
			return bilingual{}
		}
		for _, k := range sortedRawKeys(sub) {
			if k != "zh" && k != "en" {
				diags = append(diags, diagnostic{file: path, line: 1, rule: "meta-extra-field",
					msg: fmt.Sprintf("错误码 %s 的 %s 含不允许的字段 %q（仅允许 zh/en）", code, field, k)})
			}
		}
		var b bilingual
		zh, okZh := decodeJSONString(sub["zh"])
		en, okEn := decodeJSONString(sub["en"])
		if !okZh || strings.TrimSpace(zh) == "" {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "meta-value",
				msg: fmt.Sprintf("错误码 %s 的 %s.zh 缺失或为空", code, field)})
		}
		if !okEn || strings.TrimSpace(en) == "" {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "meta-value",
				msg: fmt.Sprintf("错误码 %s 的 %s.en 缺失或为空", code, field)})
		}
		b.Zh, b.En = zh, en
		return b
	}
	out.Meaning = parseBilingual("meaning")
	out.Trigger = parseBilingual("trigger")
	out.Suggestion = parseBilingual("suggestion")
	out.RelatedInterfaces = []string{}
	if r, ok := fields["relatedInterfaces"]; ok {
		trimmed := bytes.TrimSpace(r)
		if !bytes.Equal(trimmed, []byte("null")) {
			var items []json.RawMessage
			if err := json.Unmarshal(trimmed, &items); err != nil {
				diags = append(diags, diagnostic{file: path, line: 1, rule: "meta-value",
					msg: fmt.Sprintf("错误码 %s 的 relatedInterfaces 须为字符串数组", code)})
			} else {
				for i, item := range items {
					s, ok := decodeJSONString(item)
					if !ok {
						diags = append(diags, diagnostic{file: path, line: 1, rule: "meta-value",
							msg: fmt.Sprintf("错误码 %s 的 relatedInterfaces[%d] 须为字符串", code, i)})
						continue
					}
					out.RelatedInterfaces = append(out.RelatedInterfaces, s)
				}
			}
		}
	}
	return out, diags
}

// loadExemptions 读取 docs/help/error-codes/exemptions.json（缺失视为空列表），
// 校验豁免项 code 存在、reason 非空、不重复。
func loadExemptions(path string, defs map[string]defRecord) (map[string]string, []diagnostic) {
	out := make(map[string]string)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return out, nil
		}
		return out, []diagnostic{{file: path, line: 1, rule: "exemptions-read",
			msg: fmt.Sprintf("读取豁免清单失败: %v", err)}}
	}
	top, decodeDiags := decodeJSONObject(data, path, "exemptions")
	if decodeDiags != nil {
		return out, decodeDiags
	}
	var diags []diagnostic
	for _, k := range sortedRawKeys(top) {
		if k != "codes" {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "exemptions-field",
				msg: fmt.Sprintf("豁免清单含不允许的字段 %q（仅允许 codes）", k)})
		}
	}
	rawCodes, ok := top["codes"]
	if !ok {
		return out, diags
	}
	trimmedCodes := bytes.TrimSpace(rawCodes)
	if bytes.Equal(trimmedCodes, []byte("null")) {
		return out, diags
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmedCodes, &items); err != nil {
		diags = append(diags, diagnostic{file: path, line: 1, rule: "exemptions-field",
			msg: "codes 须为数组"})
		return out, diags
	}
	for i, item := range items {
		label := fmt.Sprintf("codes[%d]", i)
		fields, objDiags := decodeRawObject(item, label, path, "exemptions-field")
		if objDiags != nil {
			diags = append(diags, objDiags...)
			continue
		}
		for _, k := range sortedRawKeys(fields) {
			if k != "code" && k != "reason" {
				diags = append(diags, diagnostic{file: path, line: 1, rule: "exemptions-field",
					msg: fmt.Sprintf("%s 含不允许的字段 %q（仅允许 code/reason）", label, k)})
			}
		}
		code, _ := decodeJSONString(fields["code"])
		reason, _ := decodeJSONString(fields["reason"])
		if strings.TrimSpace(code) == "" {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "exemptions-unknown",
				msg: fmt.Sprintf("%s 缺少 code", label)})
			continue
		}
		if _, dup := out[code]; dup {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "exemptions-dup",
				msg: fmt.Sprintf("豁免清单重复登记错误码 %s", code)})
			continue
		}
		if strings.TrimSpace(reason) == "" {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "exemptions-empty-reason",
				msg: fmt.Sprintf("豁免项 %s 缺少非空 reason", code)})
		}
		if _, exists := defs[code]; !exists {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "exemptions-unknown",
				msg: fmt.Sprintf("豁免项引用未知错误码 %s", code)})
		}
		out[code] = reason
	}
	return out, diags
}

var (
	// apiSectionStartRe 匹配三级标题「### 3.4 …」（错误码/公共规范章节）。
	apiSectionStartRe = regexp.MustCompile(`^###\s+3\.4(?:\s|$)`)
	// apiSectionEndRe 匹配下一个一级/二级/三级标题。
	apiSectionEndRe = regexp.MustCompile(`^#{1,3}(?:\s|$)`)
	// apiCodeRe 提取编号码族符号与三个通用码符号。
	apiCodeRe = regexp.MustCompile(`\b(?:[A-Z][A-Z0-9]*_[0-9]{3}|RATE_LIMITED|NOT_FOUND|INTERNAL)\b`)
)

// checkAPIDocs 遍历 api-*.md 的 ### 3.4 区间：出现的符号必须在注册表目录中，
// 目录中未出现的码必须在 exemptions.json 登记（或已覆盖）。
func checkAPIDocs(apiDir string, defs map[string]defRecord, exemptions map[string]string, exemptPath string) []diagnostic {
	entries, err := os.ReadDir(apiDir)
	if err != nil {
		return []diagnostic{{file: apiDir, line: 1, rule: "api-doc-read",
			msg: fmt.Sprintf("读取 api 文档目录失败: %v", err)}}
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".md") && (strings.HasPrefix(name, "api-") || strings.HasSuffix(name, "-api.md")) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return []diagnostic{{file: apiDir, line: 1, rule: "api-doc-empty", msg: "未找到任何 api-*.md 文档"}}
	}
	var diags []diagnostic
	covered := make(map[string]bool)
	reportedUnknown := make(map[string]bool)
	for _, name := range names {
		path := filepath.Join(apiDir, name)
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "api-doc-read",
				msg: fmt.Sprintf("读取 api 文档失败: %v", readErr)})
			continue
		}
		lines := strings.Split(string(data), "\n")
		inSection := false
		foundSection := false
		for i, rawLine := range lines {
			line := strings.TrimRight(rawLine, "\r")
			if !inSection {
				if apiSectionStartRe.MatchString(line) {
					inSection = true
					foundSection = true
				}
				continue
			}
			if apiSectionEndRe.MatchString(line) {
				inSection = false
				continue
			}
			for _, sym := range apiCodeRe.FindAllString(line, -1) {
				covered[sym] = true
				if _, ok := defs[sym]; !ok && !reportedUnknown[sym] {
					reportedUnknown[sym] = true
					diags = append(diags, diagnostic{file: path, line: i + 1, rule: "api-unknown-code",
						msg: fmt.Sprintf("api 文档 §3.4 引用了不在错误码目录中的符号 %s", sym)})
				}
			}
		}
		if !foundSection {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "api-doc-section",
				msg: "未找到 ### 3.4 章节，无法完成 §3.4 错误码覆盖核对"})
		}
	}
	for _, code := range sortedKeys(defs) {
		if covered[code] {
			continue
		}
		if _, ok := exemptions[code]; ok {
			continue
		}
		diags = append(diags, diagnostic{file: exemptPath, line: 1, rule: "coverage-missing",
			msg: fmt.Sprintf("错误码 %s 未出现在任何 api-*.md §3.4 章节，且未在 exemptions.json 登记", code)})
	}
	return diags
}

// decodeJSONObject 把 JSON 文本解析为顶层对象，语法/类型/尾部错误转为诊断。
func decodeJSONObject(data []byte, path, rulePrefix string) (map[string]json.RawMessage, []diagnostic) {
	var raw map[string]json.RawMessage
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&raw); err != nil {
		return nil, []diagnostic{{file: path, line: jsonErrorLine(data, err), rule: rulePrefix + "-parse",
			msg: fmt.Sprintf("JSON 解析失败: %v", err)}}
	}
	if err := ensureJSONEOF(dec); err != nil {
		return nil, []diagnostic{{file: path, line: jsonErrorLine(data, err), rule: rulePrefix + "-parse",
			msg: fmt.Sprintf("JSON 解析失败: %v", err)}}
	}
	if raw == nil {
		return nil, []diagnostic{{file: path, line: 1, rule: rulePrefix + "-parse", msg: "顶层须为 JSON 对象"}}
	}
	return raw, nil
}

func ensureJSONEOF(dec *json.Decoder) error {
	var extra json.RawMessage
	err := dec.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return errors.New("JSON 尾部存在多余内容")
	}
	return err
}

func jsonErrorLine(data []byte, err error) int {
	var offset int64 = -1
	var synErr *json.SyntaxError
	if errors.As(err, &synErr) {
		offset = synErr.Offset
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		offset = typeErr.Offset
	}
	if offset <= 0 {
		return 1
	}
	if offset > int64(len(data)) {
		offset = int64(len(data))
	}
	return bytes.Count(data[:offset], []byte("\n")) + 1
}

func decodeRawObject(raw json.RawMessage, label, path, rule string) (map[string]json.RawMessage, []diagnostic) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return nil, []diagnostic{{file: path, line: 1, rule: rule, msg: fmt.Sprintf("%s 须为 JSON 对象", label)}}
	}
	return fields, nil
}

func decodeJSONString(raw json.RawMessage) (string, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return "", false
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return "", false
	}
	return s, true
}

func sortedRawKeys(m map[string]json.RawMessage) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// marshalCatalog 以确定性格式（2 空格缩进、LF、无时间戳、UTF-8 原文）序列化目录。
func marshalCatalog(cat *catalog) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(cat); err != nil {
		return nil, fmt.Errorf("encode error-codes catalog: %w", err)
	}
	return buf.Bytes(), nil
}

// loadCatalog 读取已提交的错误码目录（严格字段校验；不写文件）。
func loadCatalog(path string) (*catalog, []diagnostic) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, []diagnostic{{file: path, line: 1, rule: "catalog-missing",
				msg: "未找到已提交的错误码目录，请先运行 go run ./backend/cmd/helpgen export 生成"}}
		}
		return nil, []diagnostic{{file: path, line: 1, rule: "catalog-read",
			msg: fmt.Sprintf("读取错误码目录失败: %v", err)}}
	}
	var cat catalog
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cat); err != nil {
		return nil, []diagnostic{{file: path, line: jsonErrorLine(data, err), rule: "catalog-parse",
			msg: fmt.Sprintf("错误码目录 JSON 解析失败: %v", err)}}
	}
	if err := ensureJSONEOF(dec); err != nil {
		return nil, []diagnostic{{file: path, line: 1, rule: "catalog-parse",
			msg: fmt.Sprintf("错误码目录 JSON 解析失败: %v", err)}}
	}
	return &cat, nil
}

// compareCatalog 将重算目录与已提交目录逐字段比对，输出 diff 摘要诊断。
func compareCatalog(want, got *catalog, path string) []diagnostic {
	var diags []diagnostic
	if got.SchemaVersion != want.SchemaVersion {
		diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
			msg: fmt.Sprintf("schemaVersion 不一致：期望 %d，实际 %d", want.SchemaVersion, got.SchemaVersion)})
	}
	if got.Total != len(got.Entries) {
		diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
			msg: fmt.Sprintf("total=%d 与 entries 条数 %d 不一致", got.Total, len(got.Entries))})
	}
	if got.Total != want.Total {
		diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
			msg: fmt.Sprintf("total 不一致：期望 %d，实际 %d", want.Total, got.Total)})
	}
	if !slices.Equal(got.Families, want.Families) {
		diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
			msg: fmt.Sprintf("families 不一致：期望 %v，实际 %v", want.Families, got.Families)})
	}
	gotByCode := make(map[string]catalogEntry, len(got.Entries))
	for _, entry := range got.Entries {
		if _, dup := gotByCode[entry.Code]; dup {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
				msg: fmt.Sprintf("已提交目录含重复条目 %s", entry.Code)})
			continue
		}
		gotByCode[entry.Code] = entry
	}
	wantCodes := make(map[string]bool, len(want.Entries))
	for _, entry := range want.Entries {
		wantCodes[entry.Code] = true
	}
	gotCodes := make([]string, 0, len(gotByCode))
	for code := range gotByCode {
		gotCodes = append(gotCodes, code)
	}
	sort.Strings(gotCodes)
	for _, code := range gotCodes {
		if !wantCodes[code] {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
				msg: fmt.Sprintf("已提交目录含多余条目 %s", code)})
		}
	}
	for i, w := range want.Entries {
		if i >= len(got.Entries) {
			break
		}
		if got.Entries[i].Code != w.Code {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-order",
				msg: fmt.Sprintf("entries[%d] 顺序不一致：期望 %s，实际 %s", i, w.Code, got.Entries[i].Code)})
		}
	}
	for _, w := range want.Entries {
		g, ok := gotByCode[w.Code]
		if !ok {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
				msg: fmt.Sprintf("已提交目录缺少条目 %s", w.Code)})
			continue
		}
		diags = append(diags, compareEntry(w, g, path)...)
	}
	return diags
}

func compareEntry(want, got catalogEntry, path string) []diagnostic {
	var diags []diagnostic
	add := func(field, wv, gv string) {
		if wv != gv {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
				msg: fmt.Sprintf("条目 %s 字段 %s 不一致：期望 %s，实际 %s",
					want.Code, field, truncateForDiag(wv), truncateForDiag(gv))})
		}
	}
	add("family", want.Family, got.Family)
	add("module", want.Module, got.Module)
	add("messageZh", want.MessageZh, got.MessageZh)
	add("messageEn", want.MessageEn, got.MessageEn)
	add("meaningZh", want.MeaningZh, got.MeaningZh)
	add("meaningEn", want.MeaningEn, got.MeaningEn)
	add("triggerZh", want.TriggerZh, got.TriggerZh)
	add("triggerEn", want.TriggerEn, got.TriggerEn)
	add("suggestionZh", want.SuggestionZh, got.SuggestionZh)
	add("suggestionEn", want.SuggestionEn, got.SuggestionEn)
	if want.Order != got.Order {
		diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
			msg: fmt.Sprintf("条目 %s 字段 order 不一致：期望 %d，实际 %d", want.Code, want.Order, got.Order)})
	}
	if (want.RelatedInterfaces == nil) != (got.RelatedInterfaces == nil) || !slices.Equal(want.RelatedInterfaces, got.RelatedInterfaces) {
		diags = append(diags, diagnostic{file: path, line: 1, rule: "catalog-mismatch",
			msg: fmt.Sprintf("条目 %s 字段 relatedInterfaces 不一致：期望 %s，实际 %s",
				want.Code, formatList(want.RelatedInterfaces), formatList(got.RelatedInterfaces))})
	}
	return diags
}

func formatList(items []string) string {
	if items == nil {
		return "null"
	}
	data, err := json.Marshal(items)
	if err != nil {
		return fmt.Sprintf("%v", items)
	}
	return string(data)
}

func truncateForDiag(s string) string {
	const maxRunes = 60
	runes := []rune(s)
	if len(runes) > maxRunes {
		return fmt.Sprintf("%q…(共 %d 字符)", string(runes[:maxRunes]), len(runes))
	}
	return fmt.Sprintf("%q", s)
}

// writeFileAtomic 先写同目录临时文件再改名替换目标文件；失败不覆盖既有文件。
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create output directory %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".error-codes-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		// best-effort 清理：关闭/删除临时文件失败不覆盖主流程错误（调用方已返回
		// 写入 / 同步 / 改名的根因错误），残留临时文件也不影响既有输出文件。
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		// best-effort 清理临时文件；返回 close 根因错误。
		_ = os.Remove(tmpName)
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		_ = os.Remove(tmpName) // best-effort 清理临时文件；返回 chmod 根因错误。
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName) // best-effort 清理临时文件；既有输出文件保持不动。
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}
