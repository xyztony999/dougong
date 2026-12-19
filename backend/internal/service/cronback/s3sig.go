package cronback

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

// 空请求体的 SHA256（AWS SigV4 固定值）。
const emptyPayloadHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// sigV4Input 是一次 S3 请求的签名材料。canonicalURI 已按 AWS 规则编码（斜杠保留）。
type sigV4Input struct {
	Method       string
	CanonicalURI string
	Host         string
	PayloadHash  string
	AccessKey    string
	Secret       string
	Region       string
	Now          time.Time
	Extra        map[string]string // 额外要签名的头，名称小写
}

// sigV4Result 是写到请求上的头。
type sigV4Result struct {
	Authorization string
	AmzDate       string
	PayloadHash   string
}

// signSigV4 计算 AWS Signature Version 4（服务名固定 s3）。
func signSigV4(in sigV4Input) sigV4Result {
	amz := in.Now.UTC().Format("20060102T150405Z")
	date := amz[:8]
	headers := map[string]string{
		"host":                 in.Host,
		"x-amz-content-sha256": in.PayloadHash,
		"x-amz-date":           amz,
	}
	for k, v := range in.Extra {
		headers[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	names := make([]string, 0, len(headers))
	for k := range headers {
		names = append(names, k)
	}
	sort.Strings(names)
	var canon strings.Builder
	for _, k := range names {
		canon.WriteString(k)
		canon.WriteByte(':')
		canon.WriteString(headers[k])
		canon.WriteByte('\n')
	}
	signed := strings.Join(names, ";")
	canonical := strings.Join([]string{
		in.Method,
		in.CanonicalURI,
		"",
		canon.String(),
		signed,
		in.PayloadHash,
	}, "\n")
	scope := date + "/" + in.Region + "/s3/aws4_request"
	stringToSign := "AWS4-HMAC-SHA256\n" + amz + "\n" + scope + "\n" + hexSHA256([]byte(canonical))
	key := hmacSHA256([]byte("AWS4"+in.Secret), date)
	key = hmacSHA256(key, in.Region)
	key = hmacSHA256(key, "s3")
	key = hmacSHA256(key, "aws4_request")
	sig := hex.EncodeToString(hmacSHA256(key, stringToSign))
	auth := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		in.AccessKey, scope, signed, sig)
	return sigV4Result{Authorization: auth, AmzDate: amz, PayloadHash: in.PayloadHash}
}

func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	_, _ = m.Write([]byte(data))
	return m.Sum(nil)
}

func hexSHA256(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// uriEncode 按 SigV4 编码路径。encodeSlash 为 false 时保留斜杠。
func uriEncode(s string, encodeSlash bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isUnreserved(c) || (c == '/' && !encodeSlash) {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func isUnreserved(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
		c == '-' || c == '_' || c == '.' || c == '~'
}

// objectLocation 拼出 path-style 的请求 URL 和签名用的规范 URI。
// endpoint 只到主机（可带端口），桶名在路径第一段。
func objectLocation(endpoint, bucket, key string) (rawURL, canonicalURI, host string, err error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", "", "", err
	}
	key = strings.TrimPrefix(key, "/")
	rawPath := "/" + bucket + "/" + key
	canonicalURI = uriEncode(rawPath, false)
	u.Path = rawPath
	u.RawPath = canonicalURI
	u.RawQuery = ""
	return u.String(), canonicalURI, u.Host, nil
}
