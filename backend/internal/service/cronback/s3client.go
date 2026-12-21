package cronback

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// s3API 是对象存储的最小操作面。生产实现走 SigV4 + net/http；测试注入假实现。
type s3API interface {
	PutFile(ctx context.Context, key, path string) error
	GetToFile(ctx context.Context, key, path string) error
	Delete(ctx context.Context, key string) error
}

// s3Conn 是一次连接用的明文参数（Secret 只在内存）。
type s3Conn struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey string
	Secret    string
}

type httpS3 struct {
	conn s3Conn
	http *http.Client
	now  func() time.Time
}

func newHTTPS3(conn s3Conn) *httpS3 {
	return &httpS3{
		conn: conn,
		http: &http.Client{Timeout: 10 * time.Minute},
		now:  time.Now,
	}
}

func (c *httpS3) PutFile(ctx context.Context, key, path string) error {
	sum, size, err := hashFile(path)
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("cronback: open upload %s: %w", path, err)
	}
	defer f.Close()
	return c.do(ctx, http.MethodPut, key, f, size, sum)
}

func (c *httpS3) GetToFile(ctx context.Context, key, path string) error {
	resp, err := c.request(ctx, http.MethodGet, key, nil, 0, emptyPayloadHash)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return os.ErrNotExist
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpStatusErr("GET", key, resp)
	}
	tmp := path + ".part"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, resp.Body)
	closeErr := out.Close()
	if copyErr != nil {
		os.Remove(tmp)
		return fmt.Errorf("cronback: write download %s: %w", key, copyErr)
	}
	if closeErr != nil {
		os.Remove(tmp)
		return closeErr
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func (c *httpS3) Delete(ctx context.Context, key string) error {
	return c.do(ctx, http.MethodDelete, key, nil, 0, emptyPayloadHash)
}

// Exists 对象存在性探测（HEAD；404→false，其他非 2xx 报错）。还原预检 artifact
// 可用性判定用（D-21），避免整对象取回。
func (c *httpS3) Exists(ctx context.Context, key string) (bool, error) {
	resp, err := c.request(ctx, http.MethodHead, key, nil, 0, emptyPayloadHash)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return false, nil
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return false, httpStatusErr("HEAD", key, resp)
	}
	return true, nil
}

// 编译期：生产客户端实现存在性探测面（s3restore.go s3Exister）。
var _ s3Exister = (*httpS3)(nil)

func (c *httpS3) do(ctx context.Context, method, key string, body io.Reader, size int64, sum string) error {
	resp, err := c.request(ctx, method, key, body, size, sum)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpStatusErr(method, key, resp)
	}
	return nil
}

func (c *httpS3) request(ctx context.Context, method, key string, body io.Reader, size int64, sum string) (*http.Response, error) {
	rawURL, canon, host, err := objectLocation(c.conn.Endpoint, c.conn.Bucket, key)
	if err != nil {
		return nil, fmt.Errorf("cronback: s3 url: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, err
	}
	if size > 0 {
		req.ContentLength = size
	}
	req.Host = host
	signed := signSigV4(sigV4Input{
		Method: method, CanonicalURI: canon, Host: host, PayloadHash: sum,
		AccessKey: c.conn.AccessKey, Secret: c.conn.Secret, Region: c.conn.Region,
		Now: c.now(),
	})
	req.Header.Set("Authorization", signed.Authorization)
	req.Header.Set("x-amz-date", signed.AmzDate)
	req.Header.Set("x-amz-content-sha256", signed.PayloadHash)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cronback: s3 %s %s: %w", method, key, err)
	}
	return resp, nil
}

func httpStatusErr(method, key string, resp *http.Response) error {
	buf := make([]byte, 512)
	n, _ := io.ReadFull(resp.Body, buf)
	msg := strings.TrimSpace(string(buf[:n]))
	if msg == "" {
		msg = resp.Status
	}
	return fmt.Errorf("cronback: s3 %s %s: %s", method, key, msg)
}

func hashFile(path string) (sum string, size int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, fmt.Errorf("cronback: hash %s: %w", path, err)
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, fmt.Errorf("cronback: hash %s: %w", path, err)
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}
