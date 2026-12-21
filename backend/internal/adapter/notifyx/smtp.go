package notifyx

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// smtp.go 是 SMTP 通知通道（D-17①）：标准 SMTP 会话（encryption none / starttls /
// ssl / auto）、AUTH PLAIN / LOGIN、发件人=from、收件人=recipients；密码仅在认证
// 阶段提交，不进日志与错误摘要。

// plainAuth 允许在显式选择 none/starttls 的明文连接上提交凭据（net/smtp 的
// PlainAuth 拒绝非 TLS 非本机连接；用户已显式选择加密方式，R-14）。
type plainAuth struct{ username, password string }

func (a *plainAuth) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	return "PLAIN", []byte("\x00" + a.username + "\x00" + a.password), nil
}

func (a *plainAuth) Next(_ []byte, more bool) ([]byte, error) {
	if more {
		return nil, errors.New("unexpected server challenge")
	}
	return nil, nil
}

// loginAuth 是 AUTH LOGIN 认证。
type loginAuth struct{ username, password string }

func (a *loginAuth) Start(_ *smtp.ServerInfo) (string, []byte, error) { return "LOGIN", nil, nil }

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	prompt := strings.ToLower(string(fromServer))
	switch {
	case strings.Contains(prompt, "username"):
		return []byte(a.username), nil
	case strings.Contains(prompt, "password"):
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("unexpected SMTP AUTH challenge %q", fromServer)
	}
}

func (n *HTTPNotifier) sendSMTP(ctx context.Context, ch Channel, msg Message) error {
	host := ch.Config.Host
	if host == "" || ch.Config.Port <= 0 {
		return errors.New("smtp host/port is not configured")
	}
	if len(ch.Config.Recipients) == 0 {
		return errors.New("smtp recipients are empty")
	}
	addr := net.JoinHostPort(host, strconv.Itoa(ch.Config.Port))
	enc := ch.Config.Encryption
	if enc == "" {
		enc = "starttls"
	}
	deadline := time.Now().Add(SendTimeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	dialer := &net.Dialer{Timeout: SendTimeout}
	tlsCfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	var conn net.Conn
	var err error
	if enc == "ssl" {
		dconn, derr := dialer.DialContext(ctx, "tcp", addr)
		if derr != nil {
			return derr
		}
		tconn := tls.Client(dconn, tlsCfg)
		if herr := tconn.HandshakeContext(ctx); herr != nil {
			_ = dconn.Close()
			return herr
		}
		conn = tconn
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
		if err != nil {
			return err
		}
	}
	_ = conn.SetDeadline(deadline)
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	closed := false
	defer func() {
		if !closed {
			_ = c.Close()
		}
	}()
	if enc == "starttls" || enc == "auto" {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if terr := c.StartTLS(tlsCfg); terr != nil {
				return terr
			}
		} else if enc == "starttls" {
			return errors.New("smtp server does not support STARTTLS")
		}
	}
	if ch.Config.Username != "" {
		if ok, auths := c.Extension("AUTH"); ok {
			var a smtp.Auth = &plainAuth{username: ch.Config.Username, password: ch.Secret.Password}
			if upper := strings.ToUpper(auths); !strings.Contains(upper, "PLAIN") && strings.Contains(upper, "LOGIN") {
				a = &loginAuth{username: ch.Config.Username, password: ch.Secret.Password}
			}
			if aerr := c.Auth(a); aerr != nil {
				return aerr
			}
		} else {
			return errors.New("smtp server does not support AUTH")
		}
	}
	if merr := c.Mail(ch.Config.From); merr != nil {
		return merr
	}
	for _, rcpt := range ch.Config.Recipients {
		if rerr := c.Rcpt(rcpt); rerr != nil {
			return rerr
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(buildSMTPMessage(ch.Config.From, ch.Config.Recipients, msg)); err != nil {
		_ = w.Close()
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	closed = true
	_ = c.Quit()
	return nil
}

// buildSMTPMessage 组装 RFC 5322 纯文本 UTF-8 邮件（主题按 RFC 2047 编码）。
func buildSMTPMessage(from string, recipients []string, msg Message) []byte {
	subject := msg.Subject
	if subject == "" {
		subject = msg.Text
	}
	at := msg.At
	if at.IsZero() {
		at = time.Now()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", strings.Join(recipients, ", "))
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.BEncoding.Encode("utf-8", subject))
	fmt.Fprintf(&b, "Date: %s\r\n", at.Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	text := strings.ReplaceAll(msg.Text, "\r\n", "\n")
	b.WriteString(strings.ReplaceAll(text, "\n", "\r\n"))
	b.WriteString("\r\n")
	return []byte(b.String())
}
