// Package notifyx 是告警通知适配器（ACL；api-monitoring.md v1.5 D-17）：按
// notify_channel_type 路由到 SMTP / 通用 Webhook / 企业微信 / 钉钉 / 飞书 /
// Telegram。外部协议模型不渗透领域模型；单次超时 10s、不跟随重定向；HTTP 类
// 地址仅 https（R-14）。各预设的签名算法按平台官方文档实现：
//   - 钉钉：sign = urlencode(base64(HmacSHA256(key=signSecret, msg=timestamp+"\n"+signSecret)))，
//     以 &timestamp=..&sign=.. 附在 webhook 地址后；
//   - 飞书：sign = base64(HmacSHA256(key=timestamp+"\n"+signSecret, msg=""))，
//     以 timestamp / sign 字段随请求体提交；
//   - Telegram：POST https://api.telegram.org/bot{token}/sendMessage。
package notifyx

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// SendTimeout 单次发送超时（D-16：每次超时 10 秒）。
const SendTimeout = 10 * time.Second

// Config 是渠道非机密配置（按 type 取用子集）。
type Config struct {
	// smtp
	Host       string
	Port       int
	Encryption string // none | starttls | ssl | auto
	Username   string
	From       string
	Recipients []string
	// webhook
	URL    string
	Method string // GET | POST（缺省 POST）
	// telegram
	ChatID string
}

// Secret 是解密后的通知机密（仅发送协程内存态，用毕即弃）。
type Secret struct {
	Password   string            // smtp
	Headers    map[string]string // webhook
	WebhookURL string            // wecom / dingtalk / feishu
	SignSecret string            // dingtalk / feishu（可选）
	BotToken   string            // telegram
}

// Channel 是已解析的渠道（非机密配置 + 解密后机密）。
type Channel struct {
	Type   string
	Config Config
	Secret Secret
}

// Message 是待发送的通知消息（正文由服务侧内置模板渲染）。
type Message struct {
	Kind      string // alert | recover | test
	Subject   string
	RuleLabel string
	Metric    string
	Hostname  string
	At        time.Time
	Value     float64
	Threshold float64
	Text      string
}

// Notifier 是通知适配器契约（D-17）：按渠道类型路由；SMTP 的 httpStatus 恒 0。
type Notifier interface {
	Send(ctx context.Context, ch Channel, msg Message) (httpStatus int, err error)
}

// HTTPNotifier 是标准库实现（net/http + net/smtp）；单次超时 10s、不跟随重定向。
type HTTPNotifier struct {
	Client *http.Client
	Now    func() time.Time
}

// New 构造适配器。
func New() *HTTPNotifier {
	return &HTTPNotifier{
		Client: &http.Client{
			Timeout: SendTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse // 不跟随重定向（D-17）
			},
		},
		Now: time.Now,
	}
}

// 编译期：标准库适配器满足契约。
var _ Notifier = (*HTTPNotifier)(nil)

// Send 按渠道类型路由发送。
func (n *HTTPNotifier) Send(ctx context.Context, ch Channel, msg Message) (int, error) {
	if n.Client == nil {
		n.Client = New().Client
	}
	if n.Now == nil {
		n.Now = time.Now
	}
	switch ch.Type {
	case "smtp":
		return 0, n.sendSMTP(ctx, ch, msg)
	case "webhook":
		return n.sendWebhook(ctx, ch, msg)
	case "wecom":
		return n.sendWecom(ctx, ch, msg)
	case "dingtalk":
		return n.sendDingtalk(ctx, ch, msg)
	case "feishu":
		return n.sendFeishu(ctx, ch, msg)
	case "telegram":
		return n.sendTelegram(ctx, ch, msg)
	default:
		return 0, fmt.Errorf("unsupported notify channel type %q", ch.Type)
	}
}

// webhookPayload 是通用 Webhook 的 JSON 载荷（D-17②）。
type webhookPayload struct {
	Event     string  `json:"event"`
	Rule      string  `json:"rule"`
	Metric    string  `json:"metric"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	Hostname  string  `json:"hostname"`
	Time      string  `json:"time"`
	Message   string  `json:"message"`
}

func (n *HTTPNotifier) sendWebhook(ctx context.Context, ch Channel, msg Message) (int, error) {
	if !isHTTPS(ch.Config.URL) {
		return 0, errors.New("webhook url must start with https://")
	}
	payload := webhookPayload{
		Event: msg.Kind, Rule: msg.RuleLabel, Metric: msg.Metric, Value: msg.Value,
		Threshold: msg.Threshold, Hostname: msg.Hostname, Time: msg.At.UTC().Format(time.RFC3339), Message: msg.Text,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	method := strings.ToUpper(ch.Config.Method)
	if method == "" {
		method = http.MethodPost
	}
	var rd io.Reader
	if method != http.MethodGet {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, ch.Config.URL, rd)
	if err != nil {
		return 0, err
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range ch.Secret.Headers {
		req.Header.Set(k, v)
	}
	resp, err := n.Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("HTTP %d: %s", resp.StatusCode, snippet(raw))
	}
	return resp.StatusCode, nil
}

type textMessage struct {
	MsgType string `json:"msgtype"`
	Text    struct {
		Content string `json:"content"`
	} `json:"text"`
}

func newTextMessage(text string) textMessage {
	var m textMessage
	m.MsgType = "text"
	m.Text.Content = text
	return m
}

type wecomResp struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func (n *HTTPNotifier) sendWecom(ctx context.Context, ch Channel, msg Message) (int, error) {
	if !isHTTPS(ch.Secret.WebhookURL) {
		return 0, errors.New("wecom webhook url must start with https://")
	}
	status, raw, err := n.postJSON(ctx, ch.Secret.WebhookURL, newTextMessage(msg.Text), nil)
	if err != nil {
		return status, err
	}
	var r wecomResp
	if jerr := json.Unmarshal(raw, &r); jerr != nil {
		return status, fmt.Errorf("wecom: invalid response: %s", snippet(raw))
	}
	if status < 200 || status >= 300 || r.ErrCode != 0 {
		return status, fmt.Errorf("wecom: errcode=%d %s", r.ErrCode, r.ErrMsg)
	}
	return status, nil
}

func (n *HTTPNotifier) sendDingtalk(ctx context.Context, ch Channel, msg Message) (int, error) {
	if !isHTTPS(ch.Secret.WebhookURL) {
		return 0, errors.New("dingtalk webhook url must start with https://")
	}
	target := ch.Secret.WebhookURL
	if ch.Secret.SignSecret != "" {
		ts := strconv.FormatInt(n.Now().UnixMilli(), 10)
		sign := dingtalkSign(ts, ch.Secret.SignSecret)
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		target = target + sep + "timestamp=" + ts + "&sign=" + sign
	}
	status, raw, err := n.postJSON(ctx, target, newTextMessage(msg.Text), nil)
	if err != nil {
		return status, err
	}
	var r wecomResp
	if jerr := json.Unmarshal(raw, &r); jerr != nil {
		return status, fmt.Errorf("dingtalk: invalid response: %s", snippet(raw))
	}
	if status < 200 || status >= 300 || r.ErrCode != 0 {
		return status, fmt.Errorf("dingtalk: errcode=%d %s", r.ErrCode, r.ErrMsg)
	}
	return status, nil
}

func dingtalkSign(timestamp, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "\n" + secret))
	return url.QueryEscape(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
}

type feishuMessage struct {
	MsgType string `json:"msg_type"`
	Content struct {
		Text string `json:"text"`
	} `json:"content"`
	Timestamp string `json:"timestamp,omitempty"`
	Sign      string `json:"sign,omitempty"`
}

func (n *HTTPNotifier) sendFeishu(ctx context.Context, ch Channel, msg Message) (int, error) {
	if !isHTTPS(ch.Secret.WebhookURL) {
		return 0, errors.New("feishu webhook url must start with https://")
	}
	var body feishuMessage
	body.MsgType = "text"
	body.Content.Text = msg.Text
	if ch.Secret.SignSecret != "" {
		ts := strconv.FormatInt(n.Now().Unix(), 10)
		body.Timestamp = ts
		body.Sign = feishuSign(ts, ch.Secret.SignSecret)
	}
	status, raw, err := n.postJSON(ctx, ch.Secret.WebhookURL, body, nil)
	if err != nil {
		return status, err
	}
	var r struct {
		Code       int    `json:"code"`
		Msg        string `json:"msg"`
		StatusCode int    `json:"StatusCode"`
	}
	if jerr := json.Unmarshal(raw, &r); jerr != nil {
		return status, fmt.Errorf("feishu: invalid response: %s", snippet(raw))
	}
	code := r.Code
	if code == 0 && r.StatusCode != 0 {
		code = r.StatusCode
	}
	if status < 200 || status >= 300 || code != 0 {
		return status, fmt.Errorf("feishu: code=%d %s", code, r.Msg)
	}
	return status, nil
}

func feishuSign(timestamp, secret string) string {
	mac := hmac.New(sha256.New, []byte(timestamp+"\n"+secret))
	mac.Write([]byte{})
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func (n *HTTPNotifier) sendTelegram(ctx context.Context, ch Channel, msg Message) (int, error) {
	if ch.Secret.BotToken == "" {
		return 0, errors.New("telegram bot token is not set")
	}
	target := "https://api.telegram.org/bot" + ch.Secret.BotToken + "/sendMessage"
	payload := map[string]any{"chat_id": ch.Config.ChatID, "text": msg.Text}
	status, raw, err := n.postJSON(ctx, target, payload, nil)
	if err != nil {
		return status, err
	}
	var r struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if jerr := json.Unmarshal(raw, &r); jerr != nil {
		return status, fmt.Errorf("telegram: invalid response: %s", snippet(raw))
	}
	if status < 200 || status >= 300 || !r.OK {
		return status, fmt.Errorf("telegram: %s", strings.TrimSpace("ok=false "+r.Description))
	}
	return status, nil
}

func (n *HTTPNotifier) postJSON(ctx context.Context, target string, payload any, headers map[string]string) (int, []byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := n.Client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, raw, fmt.Errorf("HTTP %d: %s", resp.StatusCode, snippet(raw))
	}
	return resp.StatusCode, raw, nil
}

func isHTTPS(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

// snippet 响应体摘要（折叠空白并截断，用于错误摘要）。
func snippet(b []byte) string {
	s := strings.Join(strings.Fields(string(b)), " ")
	r := []rune(s)
	if len(r) > 120 {
		return string(r[:120]) + "…"
	}
	return s
}
