package sigstorex

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 夹具来源：公开的 v0.8.0 GitHub Release 产物（dougong-linux-amd64.tar.gz 的
// Sigstore 签名包 dougong-linux-amd64.tar.gz.sigstore.json 与 sha256sums.txt；
// 公开产物，可入库）。测试离线校验：不联网、不依赖 cosign 二进制。

const (
	v080Identity = "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.8.0"
	v080Issuer   = "https://token.actions.githubusercontent.com"
	v080Digest   = "a9f931a0eee0a4d10c56b86db9232317710c6924214f407672a40c379928e9c9"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return b
}

// digestFromSums 从 sha256sums.txt 取指定资产行的摘要（验证夹具与清单自洽）。
func digestFromSums(t *testing.T, sums []byte, asset string) string {
	t.Helper()
	for _, line := range strings.Split(string(sums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == asset {
			return fields[0]
		}
	}
	t.Fatalf("asset %s not found in sha256sums fixture", asset)
	return ""
}

func TestVerifyV080ReleaseBundleOffline(t *testing.T) {
	sums := readFixture(t, "v080-sha256sums.txt")
	digest := digestFromSums(t, sums, "dougong-linux-amd64.tar.gz")
	if digest != v080Digest {
		t.Fatalf("fixture digest = %s, want %s", digest, v080Digest)
	}
	bJSON := readFixture(t, "v080-dougong-linux-amd64.tar.gz.sigstore.json")
	vf, err := New()
	if err != nil {
		t.Fatalf("new verifier (embedded trusted root): %v", err)
	}
	ctx := context.Background()

	// 正例：摘要 + 身份 + 颁发方全匹配。
	if err := vf.VerifyBlobDigest(ctx, bJSON, digest, v080Identity, v080Issuer); err != nil {
		t.Fatalf("positive verify failed: %v", err)
	}
	// 负例：摘要不符（签名覆盖的摘要 ≠ 安装包 sha256）。
	bad := "0000000000000000000000000000000000000000000000000000000000000000"
	if err := vf.VerifyBlobDigest(ctx, bJSON, bad, v080Identity, v080Issuer); err == nil {
		t.Fatal("digest mismatch must be rejected")
	}
	// 负例：身份 SAN 不符（别的仓库 / 别的 tag）。
	other := "https://github.com/other/repo/.github/workflows/release.yml@refs/tags/v0.8.0"
	if err := vf.VerifyBlobDigest(ctx, bJSON, digest, other, v080Issuer); err == nil {
		t.Fatal("identity mismatch must be rejected")
	}
	otherTag := "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.8.1"
	if err := vf.VerifyBlobDigest(ctx, bJSON, digest, otherTag, v080Issuer); err == nil {
		t.Fatal("tag identity mismatch must be rejected")
	}
	// 负例：颁发方不符。
	if err := vf.VerifyBlobDigest(ctx, bJSON, digest, v080Identity, "https://accounts.example.com"); err == nil {
		t.Fatal("issuer mismatch must be rejected")
	}
	// 负例：非法摘要 / 损坏的签名包。
	if err := vf.VerifyBlobDigest(ctx, bJSON, "zz", v080Identity, v080Issuer); err == nil {
		t.Fatal("invalid digest must be rejected")
	}
	if err := vf.VerifyBlobDigest(ctx, []byte(`{"mediaType":"bogus"}`), digest, v080Identity, v080Issuer); err == nil {
		t.Fatal("corrupted bundle must be rejected")
	}
}
