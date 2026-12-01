// Package journalx 是系统日志只读网关适配器（api-service-mgmt.md §4.1.5
// JournalGateway 契约的实现，v0.7 C3/D-10）：journalctl 参数数组调用——
// R-08 禁 shell 拼接延伸至日志工具；sysd 包保持「dbus 唯一 systemd 交互
// 出口」的既有声明，日志读取单列本适配器。
//
// 契约类型与哨兵错误定义于本包（依赖方向 service → adapter，backend-01 §1），
// 消费方 internal/service/servicemgmt 以 JournalGateway 接口引用（接口随
// 消费者），main 装配注入（二进制路径取配置键 cron.journalctl_bin）。
// 适配层不缓存、不解析正文语义、无写路径（I-08 日志只读）。
package journalx

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// 单次查询常量（api-service-mgmt.md §3.4 业务常量，v1.1 定值；编译期常量、
// 非配置键）。
const (
	// LogQueryTimeout 单次日志查询命令超时（D-10：超时终止子进程 → ErrTimeout）。
	LogQueryTimeout = 10 * time.Second
	// LogLineMaxBytes 单行正文字节上限（D-10：超出按字节截断并回退 UTF-8
	// 边界，截断处以「…」结尾——…占 3 字节，计入上限）。
	LogLineMaxBytes = 4096
	// ellipsisBytes 截断标记「…」的字节长度。
	ellipsisBytes = 3
)

// 哨兵错误（消费方映射 SVC_009，data.reason 五类固定文案；api §4.1.5）。
var (
	// ErrBinNotFound 日志工具缺失（构造期 LookPath 预解析 + 运行期兜底）。
	ErrBinNotFound = errors.New("journalx: journalctl binary not found")
	// ErrDenied 无读取权限（systemd-journal 组/权限不足）。
	ErrDenied = errors.New("journalx: journal read permission denied")
	// ErrCursorInvalid 游标失效（journalctl 无法定位到指定游标）。
	ErrCursorInvalid = errors.New("journalx: journal cursor invalid")
	// ErrTimeout 查询超时（LogQueryTimeout 到期，子进程被终止）。
	ErrTimeout = errors.New("journalx: journal query timeout")
)

// Entry 是单条日志条目（§4.1.5 JournalEntry：时间戳取条目实时时间、正文取
// 消息字段、游标取条目游标字段）。Cursor 异常（缺失/非字符串）时为空串且
// 不作为 nextCursor 来源（4.1.4 实现约定②）。
type Entry struct {
	TS      time.Time
	Message string
	Cursor  string
}

// Gateway 是 JournalGateway 实现（进程内适配层，非 SQL）。
type Gateway struct {
	bin     string
	lookErr error // 构造期 exec.LookPath 预解析结果（nil = 可用）
}

// New 构造网关（bin 默认 "journalctl"；LookPath 预解析，缺失在调用时返回
// ErrBinNotFound 而非 exec 报错——装配期不阻断面板启动）。
func New(bin string) *Gateway {
	if bin == "" {
		bin = "journalctl"
	}
	g := &Gateway{bin: bin}
	if _, err := exec.LookPath(bin); err != nil {
		g.lookErr = err
	}
	return g
}

// Read 读取 unit 的日志条目（时间升序，单行截断 LogLineMaxBytes）：
//   - afterCursor 为空 → journalctl --no-pager -o json -u {unit} -n {limit}
//     （尾部读取：journalctl 对 -n 取「最新 limit 条」且输出升序）
//   - afterCursor 非空 → journalctl --no-pager -o json -u {unit} --after-cursor={cursor}
//     （游标续读：**不带 -n**——实测 journalctl 对 --after-cursor 组合 -n 时取
//     「游标之后最前 N 条」而非最新 N 条〔--reverse 则完全忽略游标〕，与契约
//     D-11「超出只返回最新 lines 行并置 truncated=true」相悖；故读取游标后的
//     全部新增条目（时间升序）交由调用方截尾并判 truncated。轮询窗口 2s、
//     命令超时 10s 封顶，正常窗口体量远低于响应上限）
//
// 命令为字面量参数数组（R-08）；ctx 超时/取消终止子进程；unit/cursor 由调用
// 方（LogReader）校验后才进入参数值位。
func (g *Gateway) Read(ctx context.Context, unit, afterCursor string, limit int) ([]Entry, error) {
	if g.lookErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrBinNotFound, g.lookErr)
	}
	if limit < 1 {
		limit = 1
	}
	args := []string{"--no-pager", "-o", "json", "-u", unit}
	if afterCursor == "" {
		args = append(args, "-n", strconv.Itoa(limit))
	} else {
		// 游标续读：不带 -n（实测语义见上注），全量新增条目升序输出。
		args = append(args, "--after-cursor="+afterCursor)
	}
	cctx, cancel := context.WithTimeout(ctx, LogQueryTimeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, g.bin, args...) // 字面量参数数组，禁拼接
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	if runErr != nil {
		return nil, classifyRunErr(runErr, cctx, ctx, stderr.String())
	}
	return parseLines(stdout.Bytes())
}

// classifyRunErr 归一命令失败（哨兵五类口径，api §4.1.5；诊断细节只进本层
// 错误消息，消费方仅取哨兵判定与 stderr 摘要记日志）。请求侧取消（parent
// ctx 取消）原样上抛——非五类哨兵，调用方按「意外错误」归一。
func classifyRunErr(runErr error, cctx, parent context.Context, stderr string) error {
	if errors.Is(cctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%w: exceeded %s", ErrTimeout, LogQueryTimeout)
	}
	if parent.Err() != nil {
		return parent.Err()
	}
	var execErr *exec.Error
	if errors.As(runErr, &execErr) {
		return fmt.Errorf("%w: %v", ErrBinNotFound, runErr)
	}
	low := strings.ToLower(stderr)
	switch {
	case strings.Contains(low, "permission denied") || strings.Contains(low, "access denied"):
		return fmt.Errorf("%w: %s", ErrDenied, firstLine(stderr))
	case strings.Contains(low, "cursor"):
		return fmt.Errorf("%w: %s", ErrCursorInvalid, firstLine(stderr))
	}
	// 其他非 0 退出（子进程异常退出，携带 stderr 首行摘要；非哨兵）。
	return fmt.Errorf("journalx: journalctl exited abnormally: %s", firstLine(stderr))
}

// parseLines 解析 journalctl -o json 输出（json-lines：每行一个对象）。
// MESSAGE 为数字数组（非 UTF-8 逐字节）时按字节还原、无效 UTF-8 序列每字节
// 替换 U+FFFD——不丢整行（4.1.4 实现约定②）；时间戳 __REALTIME_TIMESTAMP
// 为微秒字符串；游标 __CURSOR 为字符串。输出保持 journalctl 的时间升序。
func parseLines(raw []byte) ([]Entry, error) {
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024) // 单行上限 4 MiB（数字数组形态放大 4 倍）
	entries := make([]Entry, 0, 64)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		e, err := parseEntry(line)
		if err != nil {
			return nil, fmt.Errorf("journalx: parse journalctl output: %w", err)
		}
		entries = append(entries, e)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("journalx: read journalctl output: %w", err)
	}
	return entries, nil
}

// rawEntry 是 -o json 单行对象中面板消费的字段（其余字段不解析——面板不解析
// 正文语义，D-10）。
type rawEntry struct {
	Cursor     string          `json:"__CURSOR"`
	RealtimeTS string          `json:"__REALTIME_TIMESTAMP"`
	Message    json.RawMessage `json:"MESSAGE"`
}

func parseEntry(line []byte) (Entry, error) {
	var re rawEntry
	if err := json.Unmarshal(line, &re); err != nil {
		return Entry{}, err
	}
	e := Entry{Cursor: re.Cursor}
	if us, err := strconv.ParseInt(re.RealtimeTS, 10, 64); err == nil && us > 0 {
		e.TS = time.UnixMicro(us).UTC()
	}
	msg, merr := decodeMessage(re.Message)
	if merr != nil {
		return Entry{}, merr
	}
	e.Message = truncateMessage(msg)
	return e, nil
}

// decodeMessage 还原 MESSAGE：字符串原样；数字数组（非 UTF-8 逐字节输出）
// 按字节还原——无效 UTF-8 序列的每个字节替换为 U+FFFD（经 []rune 转换实现：
// Go 的 utf8 解码对每个无效字节产一个 U+FFFD），不丢整行（4.1.4 实现约定②）。
// 字段缺失/空 → 空串。
func decodeMessage(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", fmt.Errorf("journalx: decode MESSAGE: %w", err)
	}
	switch t := v.(type) {
	case string:
		return t, nil
	case []any:
		b := make([]byte, 0, len(t))
		for _, item := range t {
			n, ok := item.(float64)
			if !ok || n < 0 || n > 255 {
				return "", fmt.Errorf("journalx: MESSAGE byte array item invalid: %v", item)
			}
			b = append(b, byte(n))
		}
		s := string(b)
		if !utf8.Valid(b) {
			s = string([]rune(s)) // 每个无效字节 → U+FFFD；合法序列原样
		}
		return s, nil
	default:
		return "", fmt.Errorf("journalx: MESSAGE unexpected type %T", v)
	}
}

// truncateMessage 单行正文字节上限截断（D-10）：超 LogLineMaxBytes 按字节
// 截断、回退到 UTF-8 边界、以「…」结尾（标记计入上限）。
func truncateMessage(msg string) string {
	if len(msg) <= LogLineMaxBytes {
		return msg
	}
	cut := LogLineMaxBytes - ellipsisBytes
	for cut > 0 && isContinuation(msg[cut]) {
		cut--
	}
	return msg[:cut] + "…"
}

// isContinuation 判定 UTF-8 续字节（0b10xxxxxx）。
func isContinuation(b byte) bool { return b&0xC0 == 0x80 }

// firstLine 取 stderr 首行（诊断摘要；随错误进服务端日志，不进响应）。
func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 512 {
		s = s[:512]
	}
	return s
}
