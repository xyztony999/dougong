package monitoring

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// vault.go 是通知机密加密（api-monitoring.md v1.5 D-15，ADR-036）：AES-256-GCM，
// 密钥文件 monitoring-notify.key（面板数据目录，0600，首次使用时生成；沿
// db-cred.key / backup-s3.key 先例）。按类型一个 JSON 对象整体加密；明文只在
// 发送 / 校验的瞬间存在于内存，任何接口不回显明文或密文（I-19）。

// notifyKeyFile 通知机密密钥文件名（编译期常量，面板数据目录下）。
const notifyKeyFile = "monitoring-notify.key"

// notifyVault 是通知机密的加解密封装（进程内单例，随 Service 持有）。
type notifyVault struct {
	dir string
	mu  sync.Mutex
	key []byte
}

// newNotifyVault 构造机密保险库（dir=面板数据目录；空目录时任何加解密失败）。
func newNotifyVault(dir string) *notifyVault { return &notifyVault{dir: dir} }

// loadKey 读取或首次生成 32 字节密钥（文件 0600；内容损坏如实报错）。
func (v *notifyVault) loadKey() ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.key != nil {
		return v.key, nil
	}
	if v.dir == "" {
		return nil, errors.New("monitoring: notify vault directory is not configured")
	}
	path := filepath.Join(v.dir, notifyKeyFile)
	raw, err := os.ReadFile(path)
	if err == nil {
		if len(raw) != 32 {
			return nil, fmt.Errorf("monitoring: %s is corrupted (want 32 bytes, got %d)", notifyKeyFile, len(raw))
		}
		v.key = raw
		return v.key, nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("monitoring: read %s: %w", notifyKeyFile, err)
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("monitoring: generate notify key: %w", err)
	}
	if err := os.MkdirAll(v.dir, 0o700); err != nil {
		return nil, fmt.Errorf("monitoring: create vault dir: %w", err)
	}
	if err := os.WriteFile(path, key, 0o600); err != nil {
		return nil, fmt.Errorf("monitoring: write %s: %w", notifyKeyFile, err)
	}
	v.key = key
	return v.key, nil
}

// Seal 加密（返回 nonce || ciphertext）。
func (v *notifyVault) Seal(plain []byte) ([]byte, error) {
	key, err := v.loadKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("monitoring: aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("monitoring: aes-gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("monitoring: generate nonce: %w", err)
	}
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

// Open 解密（nonce || ciphertext → 明文）；密钥缺失 / 损坏 / 密文被篡改均报错。
func (v *notifyVault) Open(cipherText []byte) ([]byte, error) {
	key, err := v.loadKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("monitoring: aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("monitoring: aes-gcm: %w", err)
	}
	ns := gcm.NonceSize()
	if len(cipherText) < ns {
		return nil, errors.New("monitoring: notify secret ciphertext is too short")
	}
	plain, err := gcm.Open(nil, cipherText[:ns], cipherText[ns:], nil)
	if err != nil {
		return nil, errors.New("monitoring: notify secret cannot be decrypted")
	}
	return plain, nil
}
