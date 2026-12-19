package cronback

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
)

// secretVault 用 AES-256-GCM 保存对象存储访问密钥。密钥文件在面板数据目录，
// 权限 0600。明文只在上传和下载时留在内存里，不进接口、不进审计。
type secretVault struct{ key []byte }

const backupSecretKeyFile = "backup-s3.key"

func openSecretVault(dataDir string) (*secretVault, error) {
	if dataDir == "" {
		return nil, fmt.Errorf("cronback: data dir empty")
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("cronback: secret key dir: %w", err)
	}
	path := filepath.Join(dataDir, backupSecretKeyFile)
	if b, err := os.ReadFile(path); err == nil {
		if len(b) != 32 {
			return nil, fmt.Errorf("cronback: secret key file %s has %d bytes, want 32", path, len(b))
		}
		return &secretVault{key: b}, nil
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("cronback: read secret key: %w", err)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("cronback: generate secret key: %w", err)
	}
	if err := writeSecretFile(path, key); err != nil {
		return nil, err
	}
	return &secretVault{key: key}, nil
}

func writeSecretFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".dougong-backup-key-*")
	if err != nil {
		return fmt.Errorf("cronback: secret key temp: %w", err)
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return fmt.Errorf("cronback: secret key write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, 0o600); err != nil {
		return fmt.Errorf("cronback: secret key chmod: %w", err)
	}
	if err := os.Rename(name, path); err != nil {
		return fmt.Errorf("cronback: secret key rename: %w", err)
	}
	return nil
}

func (v *secretVault) seal(plaintext string) (string, error) {
	gcm, err := v.aead()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("cronback: secret nonce: %w", err)
	}
	out := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

func (v *secretVault) open(encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("cronback: secret cipher base64: %w", err)
	}
	gcm, err := v.aead()
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", fmt.Errorf("cronback: secret cipher too short")
	}
	nonce, body := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, body, nil)
	if err != nil {
		return "", fmt.Errorf("cronback: secret cipher open: %w", err)
	}
	return string(plain), nil
}

func (v *secretVault) aead() (cipher.AEAD, error) {
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return nil, fmt.Errorf("cronback: secret aes: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("cronback: secret gcm: %w", err)
	}
	return gcm, nil
}

func (s *Service) sealSecret(plain string) (string, error) {
	v, err := openSecretVault(s.dataDir)
	if err != nil {
		return "", err
	}
	return v.seal(plain)
}

func (s *Service) unsealSecret(enc string) (string, error) {
	v, err := openSecretVault(s.dataDir)
	if err != nil {
		return "", err
	}
	return v.open(enc)
}
