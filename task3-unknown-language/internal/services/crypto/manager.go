// Package crypto implements symmetric encryption helpers for secrets.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

// Manager encapsulates envelope encryption for credential payloads.
type Manager struct {
	key []byte
}

// NewManagerFromString builds Manager from plain or base64-encoded key string.
func NewManagerFromString(raw string) (*Manager, error) {
	if raw == "" {
		return nil, fmt.Errorf("encryption key is empty")
	}

	key := []byte(raw)
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err == nil {
		key = decoded
	}

	switch len(key) {
	case 16, 24, 32:
		return &Manager{key: key}, nil
	default:
		return nil, fmt.Errorf("unsupported key size: %d", len(key))
	}
}

// Encrypt performs AES-GCM encryption and prefixes nonce to ciphertext.
func (m *Manager) Encrypt(plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(m.key)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("nonce: %w", err)
	}
	ciphertext := gcm.Seal(nil, nonce, plain, nil)
	out := make([]byte, len(nonce)+len(ciphertext))
	copy(out, nonce)
	copy(out[len(nonce):], ciphertext)
	return out, nil
}

// Decrypt recovers plaintext assuming nonce prefix.
func (m *Manager) Decrypt(payload []byte) ([]byte, error) {
	block, err := aes.NewCipher(m.key)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}
	nonceSize := gcm.NonceSize()
	if len(payload) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce := payload[:nonceSize]
	ciphertext := payload[nonceSize:]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}
	return plain, nil
}
