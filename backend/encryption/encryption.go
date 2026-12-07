// Package encryption encrypts and decrypts secrets, such as Plaid access
// tokens, before they are stored, using AES-256-GCM.
package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

// Cipher encrypts and decrypts with one key. Build it once at startup with New.
type Cipher struct {
	aead cipher.AEAD
}

// New returns a Cipher for a 32-byte AES-256 key.
func New(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, errors.New("encryption key must be exactly 32 bytes")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create AES cipher: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create GCM: %w", err)
	}

	return &Cipher{aead: aead}, nil
}

// Encrypt returns [nonce | encrypted bytes] for plainText.
// A new random nonce is used every time.
func (c *Cipher) Encrypt(plainText string) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}

	// Seal appends the encrypted bytes to its first argument,
	// so passing nonce there gives nonce + encrypted in one slice.
	return c.aead.Seal(nonce, nonce, []byte(plainText), nil), nil
}

// Decrypt reverses Encrypt. It fails if the bytes were changed or were
// encrypted with a different key.
func (c *Cipher) Decrypt(encrypted []byte) (string, error) {
	nonceSize := c.aead.NonceSize()
	if len(encrypted) < nonceSize {
		return "", errors.New("decrypt: data too short")
	}

	nonce, encryptedText := encrypted[:nonceSize], encrypted[nonceSize:]
	plainBytes, err := c.aead.Open(nil, nonce, encryptedText, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt: %w", err)
	}
	return string(plainBytes), nil
}
