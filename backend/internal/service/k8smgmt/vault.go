package k8smgmt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
)

const kubeKeyFile = "k8s-cred.key"

// vault 加密管理员粘贴的 kubeconfig。密钥文件与 SQLite 分开，密文才入库。
type vault struct {
	key []byte
}

func openVault(dataDir string) (*vault, error) {
	path := filepath.Join(dataDir, kubeKeyFile)
	if b, err := os.ReadFile(path); err == nil {
		if len(b) != 32 {
			return nil, fmt.Errorf("k8smgmt: key file %s has %d bytes, want 32", path, len(b))
		}
		return &vault{key: b}, nil
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("k8smgmt: read key %s: %w", path, err)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("k8smgmt: generate key: %w", err)
	}
	if err := writeKeyFile(path, key); err != nil {
		return nil, err
	}
	return &vault{key: key}, nil
}

func writeKeyFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("k8smgmt: key dir %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".dougong-k8skey-*")
	if err != nil {
		return fmt.Errorf("k8smgmt: key temp: %w", err)
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return fmt.Errorf("k8smgmt: key write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("k8smgmt: key close: %w", err)
	}
	if err := os.Chmod(name, 0o600); err != nil {
		return fmt.Errorf("k8smgmt: key chmod: %w", err)
	}
	if err := os.Rename(name, path); err != nil {
		return fmt.Errorf("k8smgmt: key rename: %w", err)
	}
	return nil
}

func (v *vault) Encrypt(plaintext string) (string, error) {
	gcm, err := v.gcm()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("k8smgmt: nonce: %w", err)
	}
	out := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

func (v *vault) Decrypt(encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("k8smgmt: cipher base64: %w", err)
	}
	gcm, err := v.gcm()
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", fmt.Errorf("k8smgmt: cipher too short")
	}
	nonce, body := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, body, nil)
	if err != nil {
		return "", fmt.Errorf("k8smgmt: cipher open: %w", err)
	}
	return string(plain), nil
}

func (v *vault) gcm() (cipher.AEAD, error) {
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return nil, fmt.Errorf("k8smgmt: aes: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("k8smgmt: gcm: %w", err)
	}
	return gcm, nil
}
