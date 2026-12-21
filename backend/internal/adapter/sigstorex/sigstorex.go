// Package sigstorex 是 Sigstore 签名包离线校验适配器（api-panel-core.md v3.8
// D-P30 / Gate 1 订正 W-07：经编译期依赖 sigstore-go 做离线校验）：
//   - 信任根快照（Fulcio 根证书 + Rekor 公钥，trusted_root.json）随仓库内嵌、
//     构建期打入二进制——不联网 TUF、不依赖 cosign 二进制（符合 ADR-009）；
//   - 签名包（cosign sign-blob --bundle 产出，application/vnd.dev.sigstore.bundle
//     .v0.3+json）内的签名证书链须可验证到内嵌信任根，签名证书身份须等于给定
//     SAN（release.yml 的 SIGSTORE_IDENTITY）、颁发方须等于给定 issuer
//     （SIGSTORE_ISSUER），被签名摘要 = 安装包 sha256；
//   - 时间凭证 = 签名包内 Rekor 条目的签名时间戳（observer timestamp；Fulcio
//     叶证书短时效，不按墙钟校验证书有效期）。
package sigstorex

import (
	"context"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/verify"
)

// TrustedRootJSON 是内嵌的 Sigstore 公共信任根快照（公开产物；来源：Sigstore
// 公共 TUF 仓库 trusted_root.json，快照日期 2026-12-21）。
//
//go:embed trusted_root.json
var TrustedRootJSON []byte

// Verifier 是签名包离线校验器（信任根快照在构造时解析一次）。
type Verifier struct {
	tr *root.TrustedRoot
	v  *verify.Verifier
}

// New 构造校验器（解析内嵌信任根；失败即表示内嵌快照损坏，属构建缺陷）。
func New() (*Verifier, error) {
	tr, err := root.NewTrustedRootFromJSON(TrustedRootJSON)
	if err != nil {
		return nil, fmt.Errorf("sigstorex: parse embedded trusted root: %w", err)
	}
	v, err := verify.NewVerifier(tr, verify.WithObserverTimestamps(1), verify.WithTransparencyLog(1))
	if err != nil {
		return nil, fmt.Errorf("sigstorex: new verifier: %w", err)
	}
	return &Verifier{tr: tr, v: v}, nil
}

// VerifyBlobDigest 校验签名包 bundleJSON 对「摘要 digestHex（sha256 十六进制）」
// 的签名：证书链到内嵌信任根、证书身份 == identity、颁发方 == issuer、被签名
// 摘要 == digestHex。任一项不满足返回错误（错误文本可直接作为校验失败原因）。
func (vf *Verifier) VerifyBlobDigest(ctx context.Context, bundleJSON []byte, digestHex, identity, issuer string) error {
	digest, err := hex.DecodeString(digestHex)
	if err != nil || len(digest) != 32 {
		return errors.New("sigstorex: artifact digest must be a 32-byte sha256 hex string")
	}
	if identity == "" || issuer == "" {
		return errors.New("sigstorex: certificate identity and issuer are required")
	}
	b := &bundle.Bundle{}
	if err := b.UnmarshalJSON(bundleJSON); err != nil {
		return fmt.Errorf("sigstorex: parse bundle: %w", err)
	}
	id, err := verify.NewShortCertificateIdentity(issuer, "", identity, "")
	if err != nil {
		return fmt.Errorf("sigstorex: certificate identity: %w", err)
	}
	policy := verify.NewPolicy(
		verify.WithArtifactDigest("sha256", digest),
		verify.WithCertificateIdentity(id),
	)
	if _, err := vf.v.Verify(b, policy); err != nil {
		return fmt.Errorf("sigstorex: signature verification failed: %w", err)
	}
	return nil
}

// VerifyBlobDigest 包级便捷入口（每次构造校验器；服务端应持有复用实例）。
func VerifyBlobDigest(ctx context.Context, bundleJSON []byte, digestHex, identity, issuer string) error {
	vf, err := New()
	if err != nil {
		return err
	}
	return vf.VerifyBlobDigest(ctx, bundleJSON, digestHex, identity, issuer)
}
