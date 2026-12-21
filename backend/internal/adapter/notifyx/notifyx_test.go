package notifyx

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// 说明：HTTP 类渠道用 httptest TLS 服务器验证请求形状（地址须 https）；签名算法
// 按各平台官方文档断言；SMTP 用进程内最小 SMTP 会话替身验证 AUTH/MAIL/RCPT/DATA。

func testMsg() Message {
	return Message{
		Kind: "alert", Subject: "【斗拱面板】告警：CPU 使用率超过 90%，持续 5 分钟",
		RuleLabel: "CPU 使用率超过 90%，持续 5 分钟", Metric: "cpu", Hostname: "host.example.com",
		At: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC), Value: 95, Threshold: 90, Text: "【告警】\nCPU 使用率 95.0% 超过 90.0%",
	}
}

func tlsNotifier(t *testing.T, handler http.HandlerFunc) (*HTTPNotifier, *httptest.Server) {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	n := New()
	// 复用测试服务器信任的 Transport，但保留适配器的超时与不跟随重定向策略。
	n.Client = &http.Client{Transport: srv.Client().Transport, Timeout: SendTimeout, CheckRedirect: n.Client.CheckRedirect}
	return n, srv
}

func TestWebhookPayloadHeadersAndHTTPSOnly(t *testing.T) {
	var gotMethod, gotCT, gotAuth string
	var gotBody webhookPayload
	n, srv := tlsNotifier(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotCT = r.Method, r.Header.Get("Content-Type")
		gotAuth = r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.WriteHeader(200)
	})
	ch := Channel{Type: "webhook", Config: Config{URL: srv.URL + "/hook", Method: "POST"},
		Secret: Secret{Headers: map[string]string{"Authorization": "Bearer secret-token"}}}
	status, err := n.Send(context.Background(), ch, testMsg())
	if err != nil || status != 200 {
		t.Fatalf("webhook send = %d %v", status, err)
	}
	if gotMethod != "POST" || !strings.HasPrefix(gotCT, "application/json") || gotAuth != "Bearer secret-token" {
		t.Fatalf("request = %s %s auth=%q", gotMethod, gotCT, gotAuth)
	}
	if gotBody.Event != "alert" || gotBody.Rule != testMsg().RuleLabel || gotBody.Metric != "cpu" || gotBody.Value != 95 ||
		gotBody.Threshold != 90 || gotBody.Hostname != "host.example.com" || gotBody.Time != "2026-12-20T12:00:00Z" || gotBody.Message != testMsg().Text {
		t.Fatalf("payload = %+v", gotBody)
	}
	// 非 2xx → 失败且带状态码。
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(502) })
	if status, err := n.Send(context.Background(), ch, testMsg()); err == nil || status != 502 || !strings.Contains(err.Error(), "502") {
		t.Fatalf("webhook 502 = %d %v", status, err)
	}
	// 非 https 地址拒绝（R-14）。
	if _, err := n.Send(context.Background(), Channel{Type: "webhook", Config: Config{URL: "http://hook.example.com/x"}}, testMsg()); err == nil || !strings.Contains(err.Error(), "https") {
		t.Fatalf("http webhook err = %v", err)
	}
	// 重定向不跟随（3xx 按失败处理）。
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://elsewhere.example.com/", http.StatusFound)
	})
	if status, err := n.Send(context.Background(), ch, testMsg()); err == nil || status != http.StatusFound {
		t.Fatalf("redirect must not be followed: status=%d err=%v", status, err)
	}
}

func TestWecomAndTelegram(t *testing.T) {
	var gotBody map[string]any
	var gotPath string
	n, srv := tlsNotifier(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		if strings.HasSuffix(r.URL.Path, "/fail") {
			_, _ = w.Write([]byte(`{"errcode":93000,"errmsg":"invalid webhook url"}`))
			return
		}
		if strings.Contains(r.URL.Path, "/sendMessage") {
			_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
			return
		}
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	})
	// 企微：text 消息体 + errcode=0 成功。
	ch := Channel{Type: "wecom", Secret: Secret{WebhookURL: srv.URL + "/wecom/send"}}
	if status, err := n.Send(context.Background(), ch, testMsg()); err != nil || status != 200 {
		t.Fatalf("wecom send = %d %v", status, err)
	}
	if gotBody["msgtype"] != "text" || gotBody["text"].(map[string]any)["content"] != testMsg().Text {
		t.Fatalf("wecom body = %+v", gotBody)
	}
	// 企微 errcode!=0 → 失败。
	if _, err := n.Send(context.Background(), Channel{Type: "wecom", Secret: Secret{WebhookURL: srv.URL + "/wecom/fail"}}, testMsg()); err == nil || !strings.Contains(err.Error(), "93000") {
		t.Fatalf("wecom errcode err = %v", err)
	}
	// Telegram：地址固定为 https://api.telegram.org/bot{token}/sendMessage（单测不
	// 真实外呼）——此处只验证空令牌拒绝；请求形状（sendMessage + chat_id/text +
	// ok=true 判定）由部署验收环境对真实 Bot API 验证。
	if _, err := n.Send(context.Background(), Channel{Type: "telegram", Config: Config{ChatID: "1"}}, testMsg()); err == nil {
		t.Fatal("telegram without bot token must fail")
	}
	_ = gotPath
	_ = gotBody
}

func TestDingtalkAndFeishuSignatures(t *testing.T) {
	n := New()
	fixed := time.Unix(1766224800, 0) // 2025-12-20T10:00:00Z
	n.Now = func() time.Time { return fixed }
	var gotQuery url.Values
	var gotBody map[string]any
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		if strings.Contains(r.URL.Path, "/feishu") {
			_, _ = w.Write([]byte(`{"code":0,"msg":"success"}`))
			return
		}
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	t.Cleanup(srv.Close)
	n.Client = &http.Client{Transport: srv.Client().Transport, Timeout: SendTimeout, CheckRedirect: n.Client.CheckRedirect}

	// 钉钉：timestamp=毫秒；sign = urlencode(base64(HmacSHA256(secret, ts+"\n"+secret)))。
	dd := Channel{Type: "dingtalk", Secret: Secret{WebhookURL: srv.URL + "/dingtalk/send?access_token=abc", SignSecret: "ding-secret"}}
	if status, err := n.Send(context.Background(), dd, testMsg()); err != nil || status != 200 {
		t.Fatalf("dingtalk send = %d %v", status, err)
	}
	ts := gotQuery.Get("timestamp")
	if ts != fmt.Sprintf("%d", fixed.UnixMilli()) {
		t.Fatalf("dingtalk timestamp = %s", ts)
	}
	// 解析后的 query 值即 base64(HmacSHA256(key=secret, msg=ts+"\n"+secret))。
	mac := hmac.New(sha256.New, []byte("ding-secret"))
	mac.Write([]byte(ts + "\n" + "ding-secret"))
	wantRaw := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if gotQuery.Get("sign") != wantRaw {
		t.Fatalf("dingtalk sign = %s, want %s", gotQuery.Get("sign"), wantRaw)
	}
	if gotQuery.Get("access_token") != "abc" {
		t.Fatalf("dingtalk original query lost: %v", gotQuery)
	}
	if gotBody["msgtype"] != "text" {
		t.Fatalf("dingtalk body = %+v", gotBody)
	}

	// 飞书：body 附 timestamp（秒）与 sign = base64(HmacSHA256(key=ts+"\n"+secret, msg=""))。
	fs := Channel{Type: "feishu", Secret: Secret{WebhookURL: srv.URL + "/feishu/hook", SignSecret: "fs-secret"}}
	if status, err := n.Send(context.Background(), fs, testMsg()); err != nil || status != 200 {
		t.Fatalf("feishu send = %d %v", status, err)
	}
	fsTs, _ := gotBody["timestamp"].(string)
	if fsTs != fmt.Sprintf("%d", fixed.Unix()) {
		t.Fatalf("feishu timestamp = %v", gotBody["timestamp"])
	}
	mac2 := hmac.New(sha256.New, []byte(fsTs+"\n"+"fs-secret"))
	wantFs := base64.StdEncoding.EncodeToString(mac2.Sum(nil))
	if gotBody["sign"] != wantFs {
		t.Fatalf("feishu sign = %v, want %s", gotBody["sign"], wantFs)
	}
	if gotBody["msg_type"] != "text" || gotBody["content"].(map[string]any)["text"] != testMsg().Text {
		t.Fatalf("feishu body = %+v", gotBody)
	}
	// 飞书业务码非 0 → 失败。
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":19021,"msg":"sign match fail"}`))
	})
	if _, err := n.Send(context.Background(), Channel{Type: "feishu", Secret: Secret{WebhookURL: srv.URL + "/feishu/hook"}}, testMsg()); err == nil || !strings.Contains(err.Error(), "19021") {
		t.Fatalf("feishu code err = %v", err)
	}
}

type smtpCapture struct {
	auth  string
	from  string
	rcpts []string
	data  string
}

// handleFakeSMTP 是最小 SMTP 会话替身（EHLO / AUTH PLAIN / MAIL / RCPT / DATA / QUIT）。
func handleFakeSMTP(c net.Conn, out chan smtpCapture) {
	defer c.Close()
	r := bufio.NewReader(c)
	write := func(s string) { _, _ = fmt.Fprintf(c, "%s\r\n", s) }
	write("220 fake ESMTP ready")
	var cap smtpCapture
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.TrimSpace(line)
		upper := strings.ToUpper(cmd)
		switch {
		case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
			write("250-fake.example.com")
			write("250 AUTH PLAIN LOGIN")
		case strings.HasPrefix(upper, "AUTH PLAIN"):
			parts := strings.Fields(cmd)
			token := ""
			if len(parts) >= 3 {
				token = parts[2]
			} else {
				write("334 ")
				if l, lerr := r.ReadString('\n'); lerr == nil {
					token = strings.TrimSpace(l)
				}
			}
			if dec, derr := base64.StdEncoding.DecodeString(token); derr == nil {
				cap.auth = string(dec)
			}
			write("235 authenticated")
		case strings.HasPrefix(upper, "MAIL FROM:"):
			cap.from = cmd
			write("250 ok")
		case strings.HasPrefix(upper, "RCPT TO:"):
			cap.rcpts = append(cap.rcpts, cmd)
			write("250 ok")
		case upper == "DATA":
			write("354 end with .")
			var data strings.Builder
			for {
				l, lerr := r.ReadString('\n')
				if lerr != nil {
					return
				}
				if l == ".\r\n" || l == ".\n" {
					break
				}
				data.WriteString(l)
			}
			cap.data = data.String()
			write("250 queued")
		case upper == "QUIT":
			write("221 bye")
			out <- cap
			return
		default:
			write("250 ok")
		}
	}
}

func TestSMTPSessionPlainAuth(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	caps := make(chan smtpCapture, 4)
	go func() {
		for {
			c, aerr := ln.Accept()
			if aerr != nil {
				return
			}
			go handleFakeSMTP(c, caps)
		}
	}()
	addr := ln.Addr().(*net.TCPAddr)
	n := New()
	ch := Channel{Type: "smtp", Config: Config{
		Host: "127.0.0.1", Port: addr.Port, Encryption: "none", Username: "bot",
		From: "bot@example.com", Recipients: []string{"ops@example.com", "dev@example.com"},
	}, Secret: Secret{Password: "smtp-password-value"}}
	status, err := n.Send(context.Background(), ch, testMsg())
	if err != nil || status != 0 {
		t.Fatalf("smtp send = %d %v", status, err)
	}
	select {
	case cap := <-caps:
		if cap.auth != "\x00bot\x00smtp-password-value" {
			t.Fatalf("smtp auth = %q", cap.auth)
		}
		if !strings.Contains(cap.from, "bot@example.com") {
			t.Fatalf("smtp MAIL FROM = %q", cap.from)
		}
		if len(cap.rcpts) != 2 || !strings.Contains(cap.rcpts[0], "ops@example.com") || !strings.Contains(cap.rcpts[1], "dev@example.com") {
			t.Fatalf("smtp RCPT TO = %v", cap.rcpts)
		}
		if !strings.Contains(cap.data, "Subject: =?utf-8?") || !strings.Contains(cap.data, "Content-Type: text/plain; charset=UTF-8") ||
			!strings.Contains(cap.data, "From: bot@example.com") {
			t.Fatalf("smtp DATA headers = %q", cap.data)
		}
		if strings.Contains(cap.data, "smtp-password-value") {
			t.Fatal("smtp password must not appear in the message data")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("fake SMTP server received no session")
	}
	// starttls 要求而服务器不支持 → 如实失败。
	ch.Config.Encryption = "starttls"
	if _, err := n.Send(context.Background(), ch, testMsg()); err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("starttls unsupported err = %v", err)
	}
	// 未知渠道类型 → 错误。
	if _, err := n.Send(context.Background(), Channel{Type: "pager"}, testMsg()); err == nil {
		t.Fatal("unknown channel type must fail")
	}
}
